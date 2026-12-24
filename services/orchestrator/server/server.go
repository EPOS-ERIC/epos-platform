// Package server provides orchestrator HTTP transport wiring and server runtime.
package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/EPOS-ERIC/epos-platform/packages/go/observability"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/auth"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/chat"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/clients"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/config"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/contactrequest"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/distributionaccess"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/identity"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/mcp"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/metadatasync"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/organizations"
	portalconfigurator "github.com/EPOS-ERIC/epos-platform/services/orchestrator/portalconfigurator"
)

func Run(cfg config.Config, log *slog.Logger, scientificMetadataClient *clients.ScientificMetadata, dataAccessorClient *clients.DataAccessor, converterClient *clients.Converter, portalConfiguratorClient *clients.PortalConfigurator, authService *auth.Service, contactRequestSender contactrequest.EmailSender) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	baseLog := log
	log = log.With("component", "server")

	// Set up OpenTelemetry.
	otelShutdown, err := observability.Start(ctx, observability.Config{
		MetricsExportInterval: 5 * time.Second,
	})
	if err != nil {
		return fmt.Errorf("setup observability: %w", err)
	}
	defer func() {
		if shutdownErr := otelShutdown(context.Background()); shutdownErr != nil {
			log.Error("otel shutdown failed", "error", shutdownErr)
		}
	}()

	identitySvc := identity.NewService(baseLog, scientificMetadataClient)
	portalConfiguratorSvc := portalconfigurator.NewService(portalConfiguratorClient)
	organizationSvc := organizations.New(scientificMetadataClient, cfg.MetadataSync.Enabled)
	capabilities := domain.Capabilities{
		AuthRootURL:         cfg.Authentication.RootURL,
		EmailEnabled:        cfg.Notifications.Mailgun.Enable,
		IssueTrackerURL:     cfg.IssueTracker.ParsedURL,
		IssueTrackerOpenNew: cfg.IssueTracker.ParsedOpenNew,
		LogoURL:             cfg.Branding.LogoURL,
		LogoLightURL:        cfg.Branding.LogoLightURL,
		FaviconURL:          cfg.Branding.FaviconURL,
		MainMenu:            cfg.MainMenu,
		Policies: domain.Policies{
			Enabled: cfg.Policies.Enabled,
			Terms:   domain.PolicyDocument(cfg.Policies.Terms),
			Privacy: domain.PolicyDocument(cfg.Policies.Privacy),
			Cookies: domain.PolicyDocument(cfg.Policies.Cookies),
		},
	}
	if footer := cfg.PoweredBy; footer != nil {
		capabilities.PoweredBy = &domain.PoweredBy{Text: footer.Text, URL: footer.ParsedURL}
	}

	var worker *metadatasync.Worker
	if cfg.MetadataSync.Enabled {
		capabilities.MetadataSyncBaseURL = cfg.MetadataSync.BaseURL
		worker, err = metadatasync.NewWorker(scientificMetadataClient, cfg.MetadataSync, baseLog)
		if err != nil {
			return fmt.Errorf("configure metadata sync: %w", err)
		}

		go worker.Run(ctx)
	}

	accessService := distributionaccess.NewService(scientificMetadataClient, dataAccessorClient, converterClient)
	mcpServer := mcp.NewServer(scientificMetadataClient, organizationSvc, accessService)
	var chatService *chat.Service
	if cfg.Chat.Enabled {
		chatService, err = chat.NewService(
			cfg.Chat.BaseURL,
			cfg.Chat.Model,
			os.Getenv(cfg.Chat.APIKeyEnv),
			cfg.Chat.Timeout,
			mcpServer,
		)
		if err != nil {
			return fmt.Errorf("configure resource chat: %w", err)
		}
	}

	router := NewRouter(baseLog, identitySvc, scientificMetadataClient, contactRequestSender, accessService, converterClient, portalConfiguratorSvc, authService, cfg.Server.CORSAllowOrigin, cfg.Server.RequestTimeout, cfg.Chat.Timeout, organizationSvc, worker, chatService, mcpServer, capabilities)

	// WriteTimeout stays disabled because distribution downloads stream large responses.
	srv := &http.Server{
		BaseContext:  func(net.Listener) context.Context { return ctx },
		Addr:         cfg.Server.Listen,
		Handler:      router,
		ReadTimeout:  cfg.Server.RequestTimeout,
		WriteTimeout: 0,
		IdleTimeout:  cfg.Server.RequestTimeout,
	}

	srvErr := make(chan error, 1)
	go func() {
		log.Info("starting server", "listen", cfg.Server.Listen)
		srvErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-srvErr:
		log.Error("server failed", "error", err)
		return fmt.Errorf("listen and serve: %w", err)
	case <-ctx.Done():
		log.Info("server terminated: stopping")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("server shutdown failed", "error", err)
		return fmt.Errorf("shutdown server: %w", err)
	}

	log.Info("server shutdown complete")

	return nil
}

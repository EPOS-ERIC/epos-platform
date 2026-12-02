// Package main wires and starts the orchestrator service binary.
package main

import (
	"flag"
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/logging"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/auth"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/clients"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/config"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/contactrequest"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/notifications"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/server"
)

var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	cfgPath := flag.String("config", "/etc/orchestrator/config.yaml", "path to config file")
	flag.Parse()
	if *showVersion {
		fmt.Printf("orchestrator version %s\n", version)
		return
	}

	log := logging.New("orchestrator").With("service", "orchestrator")

	log.Info("orchestrator service started", "version", version)

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Error("error loading config", "err", err)
		panic("error loading config")
	}

	log.Debug("config loaded", "listen", cfg.Server.Listen)

	var dispatcher clients.NotificationDispatcher
	var contactRequestSender contactrequest.EmailSender
	if cfg.Notifications.Mailgun.Enable {
		mailer, mailerErr := notifications.NewMailgun(log, cfg.Notifications.Mailgun)
		if mailerErr != nil {
			log.Error("invalid Mailgun notification configuration", "error", mailerErr)
			panic("invalid Mailgun notification configuration")
		}
		dispatcher = mailer
		contactRequestSender = mailer
	}

	scientificMetadataClient, err := clients.NewScientificMetadata(
		log,
		cfg.Services.ScientificMetadata.URL,
		dispatcher,
		cfg.MetadataSync.Enabled,
	)
	if err != nil {
		log.Error("invalid scientific-metadata service configuration", "error", err)
		panic("invalid scientific-metadata service configuration")
	}

	dataAccessorClient, err := clients.NewDataAccessor(log, cfg.Services.DataAccessor.URL)
	if err != nil {
		log.Error("invalid data-accessor service configuration", "error", err)
		panic("invalid data-accessor service configuration")
	}

	converterClient, err := clients.NewConverter(log, cfg.Services.Converter.URL)
	if err != nil {
		log.Error("invalid converter service configuration", "error", err)
		panic("invalid converter service configuration")
	}

	portalConfiguratorClient, err := clients.NewPortalConfigurator(log, cfg.Services.PortalConfigurator.URL)
	if err != nil {
		log.Error("invalid portal-configurator service configuration", "error", err)
		panic("invalid portal-configurator service configuration")
	}

	authService, err := auth.NewService(log, cfg.Services.Auth.URL)
	if err != nil {
		log.Error("invalid auth service configuration", "error", err)
		panic("invalid auth service configuration")
	}

	if err := server.Run(*cfg, log, scientificMetadataClient, dataAccessorClient, converterClient, portalConfiguratorClient, authService, contactRequestSender); err != nil {
		log.Error("server failed", "error", err)
		panic("server failed")
	}
}

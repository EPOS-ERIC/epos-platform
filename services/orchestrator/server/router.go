package server

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/EPOS-ERIC/epos-platform/packages/go/observability"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/auth"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/chat"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/clients"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/contactpoints"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/contactrequest"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/converter"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/distributionaccess"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/docs"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/identity"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/mcp"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/metadatasync"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/organizations"
	portalconfigurator "github.com/EPOS-ERIC/epos-platform/services/orchestrator/portalconfigurator"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/resource"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/server/handlers"
	"github.com/go-chi/chi/v5"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func NewRouter(
	log *slog.Logger,
	identityService *identity.Service,
	scientificMetadataClient *clients.ScientificMetadata,
	contactRequestSender contactrequest.EmailSender,
	dataAccessorClient *clients.DataAccessor,
	converterClient *clients.Converter,
	portalConfiguratorService *portalconfigurator.Service,
	authService *auth.Service,
	corsAllowOrigin string,
	requestTimeout time.Duration,
	chatTimeout time.Duration,
	organizationService *organizations.Service,
	metadataSync *metadatasync.Worker,
	chatService *chat.Service,
	mcpService *mcp.Service,
	capabilities domain.Capabilities,
) http.Handler {
	log = log.With("component", "http")
	log.Info("creating HTTP handler")

	r := chi.NewRouter()

	if corsAllowOrigin != "" {
		r.Use(corsMiddleware(corsAllowOrigin))
	}
	r.Use(requestLogger(log))
	r.Use(recoverer(log))

	r.Get("/health", health)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/scalar/", http.StatusFound)
	})
	r.Get("/openapi.yaml", serveOpenAPISpec(log))
	r.Get("/scalar", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/scalar/", http.StatusMovedPermanently)
	})
	r.Get("/swagger", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/", http.StatusMovedPermanently)
	})

	r.Handle("/scalar/*", http.StripPrefix("/scalar", http.FileServer(http.FS(docs.GetScalarUI()))))
	r.Handle("/swagger/*", http.StripPrefix("/swagger", http.FileServer(http.FS(docs.GetUI()))))

	securityHandler := handlers.NewSecurityHandler(authService, identityService)
	handleError := handlers.NewErrorHandler(log)
	mcpHTTP := sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server {
		return mcpService.Server
	}, &sdk.StreamableHTTPOptions{
		Stateless:    true,
		JSONResponse: true,
		Logger:       log.With("component", "mcp"),
	})
	mcpHTTPProtected := http.NewCrossOriginProtection().Handler(requireMCPAdmin(mcpHTTP, securityHandler, handleError))

	accessService := distributionaccess.NewService(scientificMetadataClient, dataAccessorClient, converterClient)
	contactRequestService := contactrequest.New(scientificMetadataClient, contactRequestSender)
	converterService := converter.New(converterClient, scientificMetadataClient)
	resourceService := resource.New(log, scientificMetadataClient, converterService)
	generatedHandler := handlers.NewOgenHandler(
		identityService,
		scientificMetadataClient,
		portalConfiguratorService,
		accessService,
		contactRequestService,
		resourceService,
		converterService,
		log,
		organizationService,
		contactpoints.New(scientificMetadataClient, capabilities.MetadataSyncBaseURL != ""),
		metadataSync,
		chatService,
		capabilities,
	)
	generatedServer, err := orchestratorapi.NewServer(
		generatedHandler,
		securityHandler,
		orchestratorapi.WithPathPrefix("/v1"),
		orchestratorapi.WithErrorHandler(handleError),
	)
	if err != nil {
		panic(fmt.Sprintf("create generated orchestrator server: %v", err))
	}

	r.Group(func(r chi.Router) {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				timeout := requestTimeout
				if req.Method == http.MethodPost && req.URL.Path == "/v1/chat/backoffice" {
					timeout = chatTimeout
				}
				handlers.RequestTimeout(next, timeout).ServeHTTP(w, req)
			})
		})
		r.Handle("/v1/mcp", mcpHTTPProtected)
		r.Mount("/v1", generatedServer)
	})

	return observability.NewHTTPHandler(r, "/")
}

func serveOpenAPISpec(log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		if _, err := w.Write(docs.GetSpec()); err != nil {
			log.ErrorContext(r.Context(), "failed to write openapi spec", "error", err)
		}
	}
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

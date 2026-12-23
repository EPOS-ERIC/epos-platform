package handlers

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	"github.com/EPOS-ERIC/epos-platform/packages/go/observability"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/auth"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/identity"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
	"go.opentelemetry.io/otel/attribute"
)

type SecurityHandler struct {
	auth     *auth.Service
	identity *identity.Service
}

func NewSecurityHandler(authService *auth.Service, identity *identity.Service) *SecurityHandler {
	return &SecurityHandler{
		auth:     authService,
		identity: identity,
	}
}

var _ orchestratorapi.SecurityHandler = (*SecurityHandler)(nil)

func (s *SecurityHandler) HandleBearerAuth(ctx context.Context, operation orchestratorapi.OperationName, token orchestratorapi.BearerAuth) (context.Context, error) {
	ctx, err := s.authenticateBearer(ctx, operation, token.Token)
	if err != nil {
		return nil, err
	}

	// TODO: replace the global-admin gate when chat has a dedicated permission.
	if operation == orchestratorapi.ResourceChatOperation {
		return requireGlobalAdmin(ctx, "Backoffice chat requires the global ADMIN role.")
	}

	return ctx, nil
}

func (s *SecurityHandler) AuthenticateMCP(r *http.Request) (context.Context, error) {
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	token = strings.TrimSpace(token)
	if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}

	ctx, err := s.authenticateBearer(r.Context(), "", token)
	if err != nil {
		return nil, err
	}

	return requireGlobalAdmin(ctx, "MCP requires the global ADMIN role.")
}

func requireGlobalAdmin(ctx context.Context, detail string) (context.Context, error) {
	user, ok := authcontext.UserFromContext(ctx)
	if !ok || !slices.Contains(user.GlobalRoles, domain.GlobalRoleAdmin) {
		return nil, apperror.New(apperror.CodePermissionDenied, detail)
	}

	return ctx, nil
}

func (s *SecurityHandler) authenticateBearer(ctx context.Context, operation orchestratorapi.OperationName, token string) (context.Context, error) {
	// check if the provided token is a pat and if so handle it as such
	if strings.HasPrefix(token, "epos_pat_") {
		digest := sha256.Sum256([]byte(token))

		user, err := s.identity.UserForAPIToken(ctx, digest[:])
		if err != nil {
			if apperror.IsCode(err, apperror.CodeUnauthenticated) || apperror.IsCode(err, apperror.CodeNotFound) {
				return nil, apperror.Default(apperror.CodeUnauthenticated)
			}

			return nil, fmt.Errorf("authenticate API token: %w", securityFailure(err))
		}

		if user.Status == domain.UserStatusBlocked {
			return nil, apperror.Default(apperror.CodeUnauthenticated)
		}

		ctx = authenticatedContext(ctx, user, "api_token")

		// always reject token related operation for security reasons
		switch operation {
		case orchestratorapi.IssueUserAPITokenOperation,
			orchestratorapi.RotateUserAPITokenOperation,
			orchestratorapi.RevokeUserAPITokenOperation,
			orchestratorapi.RevokeSelfUserAPITokenOperation:
			return nil, apperror.Default(apperror.CodePermissionDenied)
		}

		return ctx, nil
	}

	// handle normal bearer oauth token

	identity, err := s.auth.Authenticate(ctx, token)
	if err != nil {
		if !apperror.IsCode(err, apperror.CodeUnauthenticated) {
			return nil, fmt.Errorf("authenticate bearer token: %w", securityFailure(err))
		}

		return nil, fmt.Errorf("authenticate bearer token: %w", err)
	}

	observability.SetActorID(ctx, identity.AuthIdentifier)

	user, err := s.identity.EnsureUser(ctx, domain.ActorIdentity{
		AuthIdentifier: identity.AuthIdentifier,
		Email:          identity.Email,
		GivenName:      identity.GivenName,
		FamilyName:     identity.FamilyName,
	})
	if err != nil {
		return nil, fmt.Errorf("ensure user: %w", securityFailure(err))
	}

	if user.Status == domain.UserStatusBlocked {
		return nil, apperror.Default(apperror.CodePermissionDenied)
	}

	return authenticatedContext(ctx, user, "oauth"), nil
}

// authenticatedContext records the authenticated user and credential type in request context and telemetry.
func authenticatedContext(ctx context.Context, user domain.User, credentialType string) context.Context {
	credential := attribute.String("auth.credential_type", credentialType)

	observability.SetActorID(ctx, user.ID)

	if labeler, ok := orchestratorapi.LabelerFromContext(ctx); ok {
		labeler.Add(credential)
	}

	return authcontext.WithUser(ctx, user)
}

func securityFailure(err error) error {
	if errors.Is(err, context.Canceled) {
		return err
	}

	if errors.Is(err, context.DeadlineExceeded) || apperror.IsCode(err, apperror.CodeUpstreamTimeout) {
		return apperror.Wrap(apperror.CodeUpstreamTimeout, "", err)
	}

	return apperror.Wrap(apperror.CodeUpstreamUnavailable, "", err)
}

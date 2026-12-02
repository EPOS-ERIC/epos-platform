package handlers

import (
	"context"
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
)

func (h *ogenHandler) IssueUserAPIToken(ctx context.Context) (*orchestratorapi.UserAPITokenHeaders, error) {
	return h.issueUserAPIToken(ctx, false)
}

func (h *ogenHandler) RotateUserAPIToken(ctx context.Context) (*orchestratorapi.UserAPITokenHeaders, error) {
	return h.issueUserAPIToken(ctx, true)
}

func (h *ogenHandler) issueUserAPIToken(ctx context.Context, rotate bool) (*orchestratorapi.UserAPITokenHeaders, error) {
	actor, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}

	token, err := h.scientificMetadataClient.IssueUserAPIToken(ctx, actor, rotate)
	if err != nil {
		return nil, fmt.Errorf("issue user API token: %w", err)
	}

	return &orchestratorapi.UserAPITokenHeaders{
		CacheControl: orchestratorapi.PrepareDistributionOKCacheControlNoStore,
		Response:     orchestratorapi.UserAPIToken{Token: token},
	}, nil
}

func (h *ogenHandler) RevokeUserAPIToken(ctx context.Context, params orchestratorapi.RevokeUserAPITokenParams) error {
	actor, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}

	if err := h.scientificMetadataClient.RevokeUserAPIToken(ctx, actor, params.UserId); err != nil {
		return fmt.Errorf("revoke user API token: %w", err)
	}

	return nil
}

func (h *ogenHandler) RevokeSelfUserAPIToken(ctx context.Context) error {
	actor, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}

	return h.RevokeUserAPIToken(ctx, orchestratorapi.RevokeUserAPITokenParams{UserId: actor})
}

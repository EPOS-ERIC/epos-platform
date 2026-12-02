package handlers

import (
	"context"

	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
)

func (h *ogenHandler) RequestResourceContact(ctx context.Context, request *orchestratorapi.ContactRequestMessage, params orchestratorapi.RequestResourceContactParams) (orchestratorapi.RequestResourceContactRes, error) {
	actorID, _ := authcontext.ActorID(ctx)
	if err := h.contactRequest.RequestResource(ctx, actorID, domain.ResourceType(params.ResourceType), params.ID, request.Message); err != nil {
		return nil, err
	}

	return &orchestratorapi.RequestResourceContactNoContent{}, nil
}

func (h *ogenHandler) RequestDistributionContact(ctx context.Context, request *orchestratorapi.ContactRequestMessage, params orchestratorapi.RequestDistributionContactParams) (orchestratorapi.RequestDistributionContactRes, error) {
	actorID, _ := authcontext.ActorID(ctx)
	if err := h.contactRequest.RequestDistribution(ctx, actorID, params.DistributionId, request.Message); err != nil {
		return nil, err
	}

	return &orchestratorapi.RequestDistributionContactNoContent{}, nil
}

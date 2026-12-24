package handlers

import (
	"context"

	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/distributionapi"
)

func (h *ogenHandler) AccessDistribution(ctx context.Context, request orchestratorapi.DistributionAccessRequest, params orchestratorapi.AccessDistributionParams) (*orchestratorapi.AccessDistribution2XXStatusCode, error) {
	input, err := distributionapi.FromAPIDistributionAccess(request, params.DistributionId)
	if err != nil {
		return nil, err
	}

	actorID, _ := authcontext.ActorID(ctx)

	result, err := h.distributionAccess.Access(ctx, actorID, input)
	if err != nil {
		return nil, err
	}

	result, err = h.prepareRetrievalResponse(ctx, result)
	if err != nil {
		return nil, err
	}

	response := &orchestratorapi.AccessDistribution2XXStatusCode{StatusCode: result.StatusCode}
	if result.Body != nil {
		response.Response.Data = result.Body
	}

	return response, nil
}

func (h *ogenHandler) PrepareDistribution(ctx context.Context, request orchestratorapi.DistributionPrepareRequest, params orchestratorapi.PrepareDistributionParams) (*orchestratorapi.PrepareDistributionOKHeaders, error) {
	input, err := distributionapi.FromAPIDistributionPrepare(request, params.DistributionId)
	if err != nil {
		return nil, err
	}

	actorID, _ := authcontext.ActorID(ctx)

	prepared, err := h.distributionAccess.Prepare(ctx, actorID, input)
	if err != nil {
		return nil, err
	}

	response, err := distributionapi.ToAPIPreparedDistributionRequest(prepared)
	if err != nil {
		return nil, err
	}

	return &orchestratorapi.PrepareDistributionOKHeaders{
		CacheControl: orchestratorapi.PrepareDistributionOKCacheControlNoStore,
		Response:     response,
	}, nil
}

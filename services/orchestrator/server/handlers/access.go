package handlers

import (
	"context"

	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
)

func (h *ogenHandler) AccessDistribution(ctx context.Context, request orchestratorapi.DistributionAccessRequest, params orchestratorapi.AccessDistributionParams) (*orchestratorapi.AccessDistribution2XXStatusCode, error) {
	input, err := fromAPIDistributionAccess(request, params.DistributionId, params.OutputFormat, params.ConversionID)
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

func (h *ogenHandler) PrepareDistribution(ctx context.Context, request orchestratorapi.DistributionAccessRequest, params orchestratorapi.PrepareDistributionParams) (*orchestratorapi.PrepareDistributionOKHeaders, error) {
	input, err := fromAPIDistributionAccess(request, params.DistributionId, params.OutputFormat, params.ConversionID)
	if err != nil {
		return nil, err
	}

	actorID, _ := authcontext.ActorID(ctx)

	prepared, err := h.distributionAccess.Prepare(ctx, actorID, input)
	if err != nil {
		return nil, err
	}

	response, err := toAPIPreparedDistributionRequest(prepared)
	if err != nil {
		return nil, err
	}

	return &orchestratorapi.PrepareDistributionOKHeaders{
		CacheControl: orchestratorapi.PrepareDistributionOKCacheControlNoStore,
		Response:     response,
	}, nil
}

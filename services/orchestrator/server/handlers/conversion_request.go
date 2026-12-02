package handlers

import (
	"context"

	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
)

func (h *ogenHandler) RequestDistributionConversion(ctx context.Context, request *orchestratorapi.RequestDistributionConversionReq, params orchestratorapi.RequestDistributionConversionParams) error {
	actorID, _ := authcontext.ActorID(ctx)
	return h.scientificMetadataClient.RequestConversion(ctx, actorID, toProtoConversionRequest(request, params.DistributionId))
}

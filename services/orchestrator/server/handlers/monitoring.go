package handlers

import (
	"context"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
)

func (h *ogenHandler) ListMonitoringDistributions(ctx context.Context) ([]orchestratorapi.MonitoringConcept, error) {
	actorID, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}

	response, err := h.scientificMetadataClient.ListMonitoringDistributions(ctx, actorID)
	if err != nil {
		return nil, err
	}

	concepts, err := toAPIMonitoringConcepts(response.GetConcepts())
	if err != nil {
		return nil, err
	}

	return concepts, nil
}

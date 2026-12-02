package handlers

import (
	"context"
	"fmt"

	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
)

func (h *ogenHandler) DiscoverResources(ctx context.Context, q orchestratorapi.DiscoverResourcesParams) ([]orchestratorapi.DiscoveryItem, error) {
	actor, _ := authcontext.ActorID(ctx)
	request, err := toProtoSearchResourcesRequest(q)
	if err != nil {
		return nil, err
	}
	response, err := h.scientificMetadataClient.SearchResources(ctx, actor, request)
	if err != nil {
		return nil, fmt.Errorf("search resources: %w", err)
	}
	if response == nil {
		return []orchestratorapi.DiscoveryItem{}, nil
	}

	out := make([]orchestratorapi.DiscoveryItem, 0, len(response.Items))
	for _, item := range response.Items {
		mapped, err := toAPIDiscovery(item)
		if err != nil {
			return nil, err
		}
		out = append(out, mapped)
	}
	return out, nil
}

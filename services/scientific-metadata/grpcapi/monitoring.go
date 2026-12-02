package grpcapi

import (
	"context"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
)

func (s *ResourceServer) ListMonitoringDistributions(ctx context.Context, _ *scientificmetadatav1.ListMonitoringDistributionsRequest) (*scientificmetadatav1.ListMonitoringDistributionsResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}

	concepts, err := s.datasets.MonitoringDistributions(ctx, actor)
	if err != nil {
		return nil, err
	}

	return &scientificmetadatav1.ListMonitoringDistributionsResponse{
		Concepts: toProtoMonitoringConcepts(concepts),
	}, nil
}

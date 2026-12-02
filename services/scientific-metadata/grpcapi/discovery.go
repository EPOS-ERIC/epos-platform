package grpcapi

import (
	"context"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/discovery"
)

type DiscoveryServer struct {
	scientificmetadatav1.UnimplementedDiscoveryServiceServer
	discovery *discovery.Service
}

func NewDiscovery(discovery *discovery.Service) *DiscoveryServer {
	return &DiscoveryServer{discovery: discovery}
}

func (s *DiscoveryServer) SearchResources(ctx context.Context, request *scientificmetadatav1.SearchResourcesRequest) (*scientificmetadatav1.SearchResourcesResponse, error) {
	if request == nil {
		return nil, apperror.New(apperror.CodeValidationFailed, "discovery request is required") //nolint:wrapcheck
	}

	actor, err := optionalActorFromContext(ctx)
	if err != nil {
		return nil, err
	}
	filter, err := toDomainDiscoveryFilter(request)
	if err != nil {
		return nil, err
	}

	items, err := s.discovery.Search(ctx, actor, filter)
	if err != nil {
		return nil, err
	}

	response, err := toProtoDiscoveryResponse(items)
	if err != nil {
		return nil, err
	}
	return response, nil
}

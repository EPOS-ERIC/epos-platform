package clients

import (
	"context"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"google.golang.org/grpc/metadata"
)

func (c *ScientificMetadata) SearchResources(ctx context.Context, actorID string, request *scientificmetadatav1.SearchResourcesRequest) (*scientificmetadatav1.SearchResourcesResponse, error) {
	if actorID != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	}

	response, err := c.discovery.SearchResources(ctx, request)
	if err != nil {
		return nil, c.wrapError(ctx, "search scientific-metadata resources", err)
	}
	return response, nil
}

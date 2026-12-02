package clients

import (
	"context"
	"fmt"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"google.golang.org/grpc/metadata"
)

func (c *ScientificMetadata) CreateGroup(ctx context.Context, actorID string, request *scientificmetadatav1.CreateGroupRequest) (*scientificmetadatav1.CreateGroupResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.groups.CreateGroup(ctx, request)
	if err != nil {
		return nil, c.wrapError(ctx, "create scientific-metadata group", err)
	}
	return response, nil
}

func (c *ScientificMetadata) ReplaceGroup(ctx context.Context, actorID string, request *scientificmetadatav1.ReplaceGroupRequest) (*scientificmetadatav1.ReplaceGroupResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.groups.ReplaceGroup(ctx, request)
	if err != nil {
		return nil, c.wrapError(ctx, "replace scientific-metadata group", err)
	}
	return response, nil
}

func (c *ScientificMetadata) DeleteGroup(ctx context.Context, actorID string, request *scientificmetadatav1.DeleteGroupRequest) (*scientificmetadatav1.DeleteGroupResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.groups.DeleteGroup(ctx, request)
	if err != nil {
		return nil, c.wrapError(ctx, "delete scientific-metadata group", err)
	}
	return response, nil
}

func (c *ScientificMetadata) ListGroupMemberships(ctx context.Context, actorID string, request *scientificmetadatav1.ListGroupMembershipsRequest) (*scientificmetadatav1.ListGroupMembershipsResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.access.ListGroupMemberships(ctx, request)
	if err != nil {
		return nil, c.wrapError(ctx, "list memberships", err)
	}
	return response, nil
}

func (c *ScientificMetadata) ListCategories(ctx context.Context, request *scientificmetadatav1.ListCategoriesRequest) (*scientificmetadatav1.ListCategoriesResponse, error) {
	response, err := c.categories.ListCategories(ctx, request)
	if err != nil {
		return nil, c.wrapError(ctx, "list scientific-metadata categories", err)
	}
	return response, nil
}

func (c *ScientificMetadata) GetCategory(ctx context.Context, request *scientificmetadatav1.GetCategoryRequest) (*scientificmetadatav1.GetCategoryResponse, error) {
	response, err := c.categories.GetCategory(ctx, request)
	if err != nil {
		return nil, c.wrapError(ctx, "get scientific-metadata category", err)
	}
	if response == nil || response.Category == nil {
		return nil, fmt.Errorf("decode scientific-metadata category: response is empty")
	}
	return response, nil
}

func (c *ScientificMetadata) CreateCategory(ctx context.Context, actorID string, request *scientificmetadatav1.CreateCategoryRequest) (*scientificmetadatav1.CreateCategoryResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.categories.CreateCategory(ctx, request)
	if err != nil {
		return nil, c.wrapError(ctx, "create scientific-metadata category", err)
	}
	return response, nil
}

func (c *ScientificMetadata) ReplaceCategory(ctx context.Context, actorID string, request *scientificmetadatav1.ReplaceCategoryRequest) (*scientificmetadatav1.ReplaceCategoryResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.categories.ReplaceCategory(ctx, request)
	if err != nil {
		return nil, c.wrapError(ctx, "replace scientific-metadata category", err)
	}
	return response, nil
}

func (c *ScientificMetadata) DeleteCategory(ctx context.Context, actorID string, request *scientificmetadatav1.DeleteCategoryRequest) (*scientificmetadatav1.DeleteCategoryResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.categories.DeleteCategory(ctx, request)
	if err != nil {
		return nil, c.wrapError(ctx, "delete scientific-metadata category", err)
	}
	return response, nil
}

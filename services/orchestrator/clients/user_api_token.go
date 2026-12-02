package clients

import (
	"context"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"google.golang.org/grpc/metadata"
)

func (c *ScientificMetadata) IssueUserAPIToken(ctx context.Context, actorID string, rotate bool) (string, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	if rotate {
		response, err := c.users.RotateUserAPIToken(ctx, &scientificmetadatav1.RotateUserAPITokenRequest{})
		if err != nil {
			return "", c.wrapError(ctx, "issue or rotate user API token", err)
		}

		return response.GetToken(), nil
	}

	response, err := c.users.IssueUserAPIToken(ctx, &scientificmetadatav1.IssueUserAPITokenRequest{})
	if err != nil {
		return "", c.wrapError(ctx, "issue or rotate user API token", err)
	}

	return response.GetToken(), nil
}

func (c *ScientificMetadata) RevokeUserAPIToken(ctx context.Context, actorID, userID string) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)

	_, err := c.users.RevokeUserAPIToken(ctx, &scientificmetadatav1.RevokeUserAPITokenRequest{UserId: userID})
	if err != nil {
		return c.wrapError(ctx, "revoke user API token", err)
	}

	return nil
}

func (c *ScientificMetadata) ValidateUserAPIToken(ctx context.Context, digest []byte) (string, error) {
	response, err := c.users.ValidateUserAPIToken(ctx, &scientificmetadatav1.ValidateUserAPITokenRequest{Digest: digest})
	if err != nil {
		return "", c.wrapError(ctx, "validate user API token", err)
	}

	return response.GetUserId(), nil
}

package grpcapi

import (
	"context"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
)

func (u *UserServer) IssueUserAPIToken(ctx context.Context, _ *scientificmetadatav1.IssueUserAPITokenRequest) (*scientificmetadatav1.IssueUserAPITokenResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}

	token, err := u.users.IssueAPIToken(ctx, actor, false)
	if err != nil {
		return nil, err
	}

	return &scientificmetadatav1.IssueUserAPITokenResponse{Token: token}, nil
}

func (u *UserServer) RotateUserAPIToken(ctx context.Context, _ *scientificmetadatav1.RotateUserAPITokenRequest) (*scientificmetadatav1.RotateUserAPITokenResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}

	token, err := u.users.IssueAPIToken(ctx, actor, true)
	if err != nil {
		return nil, err
	}

	return &scientificmetadatav1.RotateUserAPITokenResponse{Token: token}, nil
}

func (u *UserServer) RevokeUserAPIToken(ctx context.Context, request *scientificmetadatav1.RevokeUserAPITokenRequest) (*scientificmetadatav1.RevokeUserAPITokenResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if err := u.users.RevokeAPIToken(ctx, actor, request.GetUserId()); err != nil {
		return nil, err
	}

	return &scientificmetadatav1.RevokeUserAPITokenResponse{}, nil
}

func (u *UserServer) ValidateUserAPIToken(ctx context.Context, request *scientificmetadatav1.ValidateUserAPITokenRequest) (*scientificmetadatav1.ValidateUserAPITokenResponse, error) {
	userID, err := u.users.FindUserByTokenDigest(ctx, request.GetDigest())
	if err != nil {
		return nil, err
	}

	return &scientificmetadatav1.ValidateUserAPITokenResponse{UserId: userID}, nil
}

package grpcapi

import (
	"context"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/domain"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/users"
)

type IdentityServer struct {
	scientificmetadatav1.UnimplementedIdentityServiceServer
	users *users.Service
}

func NewIdentity(users *users.Service) *IdentityServer {
	return &IdentityServer{
		users: users,
	}
}

func (i *IdentityServer) ProvisionUser(ctx context.Context, req *scientificmetadatav1.ProvisionUserRequest) (*scientificmetadatav1.ProvisionUserResponse, error) {
	claims := domain.UserClaims{
		ID:         req.GetId(),
		Email:      req.GetEmail(),
		GivenName:  req.GetGivenName(),
		FamilyName: req.GetFamilyName(),
	}
	if err := claims.Normalize(); err != nil {
		return nil, err
	}

	user, err := i.users.Create(ctx, claims)
	if err != nil {
		return nil, err
	}

	return &scientificmetadatav1.ProvisionUserResponse{
		Id:         user.ID,
		Email:      user.Email,
		GivenName:  user.GivenName,
		FamilyName: user.FamilyName,
	}, nil
}

package grpcapi

import (
	"context"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/authz"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/domain"
)

type AuthorizationServer struct {
	scientificmetadatav1.UnimplementedAuthorizationServiceServer
	authorizer *authz.Authorizer
}

func NewAuthorization(authorizer *authz.Authorizer) *AuthorizationServer {
	return &AuthorizationServer{authorizer: authorizer}
}

func (s *AuthorizationServer) ListPermissions(ctx context.Context, _ *scientificmetadatav1.ListPermissionsRequest) (*scientificmetadatav1.ListPermissionsResponse, error) {
	permissions, err := s.authorizer.ListPermissions(ctx)
	if err != nil {
		return nil, err
	}

	result, err := mapSliceErr(permissions, toProtoPermission)
	if err != nil {
		return nil, err
	}

	return &scientificmetadatav1.ListPermissionsResponse{Permissions: result}, nil
}

func toProtoPermission(value domain.Permission) (*scientificmetadatav1.Permission, error) {
	scope, err := toProtoPermissionScope(value.Scope)
	if err != nil {
		return nil, err
	}

	return &scientificmetadatav1.Permission{
		Key:         value.Key,
		Label:       value.Label,
		Description: value.Description,
		Scope:       scope,
	}, nil
}

func toProtoPermissionScope(value domain.PermissionScope) (scientificmetadatav1.PermissionScope, error) {
	switch value {
	case domain.PermissionScopeGlobal:
		return scientificmetadatav1.PermissionScope_PERMISSION_SCOPE_GLOBAL, nil
	case domain.PermissionScopeGroup:
		return scientificmetadatav1.PermissionScope_PERMISSION_SCOPE_GROUP, nil
	default:
		return 0, apperror.Default(apperror.CodeValidationFailed)
	}
}

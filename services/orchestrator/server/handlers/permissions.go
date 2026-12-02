package handlers

import (
	"context"
	"fmt"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
)

func (h *ogenHandler) ListPermissions(ctx context.Context) ([]orchestratorapi.Permission, error) {
	response, err := h.scientificMetadataClient.ListPermissions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list permissions: %w", err)
	}
	if response == nil {
		return nil, fmt.Errorf("list permissions: response is empty")
	}

	permissions := make([]orchestratorapi.Permission, len(response.GetPermissions()))
	for i, permission := range response.GetPermissions() {
		permissions[i], err = fromProtoPermission(permission)
		if err != nil {
			return nil, err
		}
	}

	return permissions, nil
}

func fromProtoPermission(value *scientificmetadatav1.Permission) (orchestratorapi.Permission, error) {
	if value == nil {
		return orchestratorapi.Permission{}, fmt.Errorf("list permissions: response contains nil permission")
	}

	scope, err := fromProtoPermissionScope(value.GetScope())
	if err != nil {
		return orchestratorapi.Permission{}, err
	}

	return orchestratorapi.Permission{
		Key:         value.GetKey(),
		Label:       value.GetLabel(),
		Description: value.GetDescription(),
		Scope:       scope,
	}, nil
}

func fromProtoPermissionScope(value scientificmetadatav1.PermissionScope) (orchestratorapi.PermissionScope, error) {
	switch value {
	case scientificmetadatav1.PermissionScope_PERMISSION_SCOPE_GLOBAL:
		return orchestratorapi.PermissionScopeGLOBAL, nil
	case scientificmetadatav1.PermissionScope_PERMISSION_SCOPE_GROUP:
		return orchestratorapi.PermissionScopeGROUP, nil
	default:
		return "", fmt.Errorf("scientific-metadata returned unknown permission scope: %v", value)
	}
}

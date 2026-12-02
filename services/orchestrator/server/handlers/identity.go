package handlers

import (
	"context"
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
)

func (h *ogenHandler) ListUsers(ctx context.Context) ([]orchestratorapi.UserListItem, error) {
	actor, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	response, err := h.scientificMetadataClient.ListUsers(ctx, actor)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	if response == nil {
		return nil, fmt.Errorf("list users: response is empty")
	}

	out := make([]orchestratorapi.UserListItem, len(response.GetUsers()))
	for i, user := range response.GetUsers() {
		out[i], err = toAPIUserListItem(user)
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func toAPIUserListItem(user *scientificmetadatav1.UserListItem) (orchestratorapi.UserListItem, error) {
	if user == nil {
		return orchestratorapi.UserListItem{}, fmt.Errorf("list users: response contains nil user")
	}

	status, err := toAPIUserStatus(user.GetStatus())
	if err != nil {
		return orchestratorapi.UserListItem{}, err
	}
	globalRoles, err := toAPIGlobalRoles(user.GetGlobalRoles())
	if err != nil {
		return orchestratorapi.UserListItem{}, err
	}
	globalGrantedPermissions, err := toAPIProtoGlobalPermissions(user.GetGlobalGrantedPermissions())
	if err != nil {
		return orchestratorapi.UserListItem{}, err
	}
	globalRolePermissions, err := toAPIProtoGlobalPermissions(user.GetGlobalRolePermissions())
	if err != nil {
		return orchestratorapi.UserListItem{}, err
	}

	return orchestratorapi.UserListItem{
		ID:                       user.GetId(),
		Email:                    user.GetEmail(),
		GivenName:                user.GetGivenName(),
		FamilyName:               user.GetFamilyName(),
		Status:                   status,
		GlobalRoles:              globalRoles,
		GlobalGrantedPermissions: globalGrantedPermissions,
		GlobalRolePermissions:    globalRolePermissions,
		CreatedAt:                user.GetCreatedAt().AsTime(),
		UpdatedAt:                user.GetUpdatedAt().AsTime(),
	}, nil
}

func toProtoGlobalRole(value orchestratorapi.GlobalRole) (scientificmetadatav1.GlobalRole, error) {
	switch value {
	case orchestratorapi.GlobalRoleADMIN:
		return scientificmetadatav1.GlobalRole_GLOBAL_ROLE_ADMIN, nil
	default:
		return 0, fmt.Errorf("invalid global role %q", value)
	}
}

func toAPIUserStatus(value scientificmetadatav1.UserStatus) (orchestratorapi.UserStatus, error) {
	switch value {
	case scientificmetadatav1.UserStatus_USER_STATUS_ACTIVE:
		return orchestratorapi.UserStatus("ACTIVE"), nil
	case scientificmetadatav1.UserStatus_USER_STATUS_BLOCKED:
		return orchestratorapi.UserStatus("BLOCKED"), nil
	default:
		return "", fmt.Errorf("scientific-metadata returned unknown user status: %v", value)
	}
}

func toAPIGlobalRoles(values []scientificmetadatav1.GlobalRole) ([]string, error) {
	roles := make([]string, len(values))
	for i, value := range values {
		switch value {
		case scientificmetadatav1.GlobalRole_GLOBAL_ROLE_ADMIN:
			roles[i] = "ADMIN"
		default:
			return nil, fmt.Errorf("scientific-metadata returned unknown global role: %v", value)
		}
	}
	return roles, nil
}

func toAPIGlobalPermissions(values []domain.GlobalPermission) ([]orchestratorapi.GlobalPermission, error) {
	permissions := make([]orchestratorapi.GlobalPermission, len(values))
	for i, value := range values {
		permission := orchestratorapi.GlobalPermission(value)
		if err := permission.Validate(); err != nil {
			return nil, fmt.Errorf("scientific-metadata returned unknown global permission %q: %w", value, err)
		}
		permissions[i] = permission
	}
	return permissions, nil
}

func toAPIProtoGlobalPermissions(values []scientificmetadatav1.GlobalPermission) ([]orchestratorapi.GlobalPermission, error) {
	permissions := make([]orchestratorapi.GlobalPermission, len(values))
	for i, value := range values {
		var permission orchestratorapi.GlobalPermission
		switch value {
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_MEMBERSHIP_MANAGE:
			permission = orchestratorapi.GlobalPermissionGlobalMembershipManage
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_ROLE_MANAGE:
			permission = orchestratorapi.GlobalPermissionGlobalRoleManage
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_PERMISSION_MANAGE:
			permission = orchestratorapi.GlobalPermissionGlobalPermissionManage
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_ADMIN_MANAGE:
			permission = orchestratorapi.GlobalPermissionGlobalAdminManage
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_USER_BLOCK:
			permission = orchestratorapi.GlobalPermissionGlobalUserBlock
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_READ:
			permission = orchestratorapi.GlobalPermissionGlobalResourceRead
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_USER_API_TOKEN_REVOKE:
			permission = orchestratorapi.GlobalPermissionGlobalUserAPITokenRevoke
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_NOTIFICATION_MANAGE:
			permission = orchestratorapi.GlobalPermissionGlobalNotificationManage
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_ORGANIZATION_MANAGE:
			permission = orchestratorapi.GlobalPermissionGlobalOrganizationManage
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_CONTACT_POINT_MANAGE:
			permission = orchestratorapi.GlobalPermissionGlobalContactPointManage
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_GROUP_MANAGE:
			permission = orchestratorapi.GlobalPermissionGlobalGroupManage
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_CONCEPT_MANAGE:
			permission = orchestratorapi.GlobalPermissionGlobalConceptManage
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_CREATE:
			permission = orchestratorapi.GlobalPermissionGlobalResourceCreate
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_EDIT:
			permission = orchestratorapi.GlobalPermissionGlobalResourceEdit
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_SUBMIT:
			permission = orchestratorapi.GlobalPermissionGlobalResourceSubmit
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_WITHDRAW:
			permission = orchestratorapi.GlobalPermissionGlobalResourceWithdraw
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_REOPEN:
			permission = orchestratorapi.GlobalPermissionGlobalResourceReopen
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_DISCARD:
			permission = orchestratorapi.GlobalPermissionGlobalResourceDiscard
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_REJECT:
			permission = orchestratorapi.GlobalPermissionGlobalResourceReject
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_PUBLISH:
			permission = orchestratorapi.GlobalPermissionGlobalResourcePublish
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_UNPUBLISH:
			permission = orchestratorapi.GlobalPermissionGlobalResourceUnpublish
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_CATEGORY_MANAGE:
			permission = orchestratorapi.GlobalPermissionGlobalCategoryManage
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_CONFIGURATION_MANAGE:
			permission = orchestratorapi.GlobalPermissionGlobalConfigurationManage
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_CONVERTER_MANAGE:
			permission = orchestratorapi.GlobalPermissionGlobalConverterManage
		case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_MONITORING_READ:
			permission = orchestratorapi.GlobalPermissionGlobalMonitoringRead
		default:
			return nil, fmt.Errorf("scientific-metadata returned unknown global permission: %v", value)
		}
		permissions[i] = permission
	}
	return permissions, nil
}

func toAPIUser(v domain.User) (orchestratorapi.User, error) {
	roles := make([]string, len(v.GlobalRoles))
	for i := range v.GlobalRoles {
		roles[i] = string(v.GlobalRoles[i])
	}
	globalGrantedPermissions, err := toAPIGlobalPermissions(v.GlobalGrantedPermissions)
	if err != nil {
		return orchestratorapi.User{}, err
	}
	globalRolePermissions, err := toAPIGlobalPermissions(v.GlobalRolePermissions)
	if err != nil {
		return orchestratorapi.User{}, err
	}
	r := orchestratorapi.User{
		ID:                       v.ID,
		Email:                    v.Email,
		GivenName:                v.GivenName,
		FamilyName:               v.FamilyName,
		Status:                   orchestratorapi.UserStatus(v.Status),
		GlobalRoles:              roles,
		GlobalGrantedPermissions: globalGrantedPermissions,
		GlobalRolePermissions:    globalRolePermissions,
		BlockReason:              toAPINilString(v.BlockReason),
		CreatedAt:                v.CreatedAt,
		UpdatedAt:                v.UpdatedAt,
	}
	for _, m := range v.Memberships {
		grantedPermissions, err := toAPIGroupPermissions(m.GrantedPermissions)
		if err != nil {
			return orchestratorapi.User{}, err
		}
		rolePermissions, err := toAPIGroupPermissions(m.RolePermissions)
		if err != nil {
			return orchestratorapi.User{}, err
		}
		membership := orchestratorapi.UserMembershipSummary{
			Group: orchestratorapi.Reference{
				ID:   m.Group.ID,
				Name: m.Group.Name,
			},
			Status:             orchestratorapi.MembershipStatus(m.Status),
			GrantedPermissions: grantedPermissions,
			RolePermissions:    rolePermissions,
			CreatedAt:          m.CreatedAt,
			UpdatedAt:          m.UpdatedAt,
		}
		for _, role := range m.Roles {
			mapped, err := toAPIMembershipRole(role)
			if err != nil {
				return orchestratorapi.User{}, err
			}
			membership.Roles = append(membership.Roles, mapped)
		}
		for _, request := range m.RoleRequests {
			mapped, err := toAPIRoleRequest(request)
			if err != nil {
				return orchestratorapi.User{}, err
			}
			membership.RoleRequests = append(membership.RoleRequests, mapped)
		}
		r.Memberships = append(r.Memberships, membership)
	}
	return r, nil
}

func (h *ogenHandler) GetUser(ctx context.Context, p orchestratorapi.GetUserParams) (*orchestratorapi.User, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	v, err := h.identity.GetUser(ctx, a, p.ID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	r, err := toAPIUser(v)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (h *ogenHandler) GrantGlobalPermission(ctx context.Context, p orchestratorapi.GrantGlobalPermissionParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	permission, err := domain.NewGlobalPermission(string(p.Permission))
	if err != nil {
		return fmt.Errorf("map global permission: %w", err)
	}
	if err := h.scientificMetadataClient.GrantGlobalPermission(ctx, a, p.ID, permission); err != nil {
		return fmt.Errorf("grant global permission: %w", err)
	}
	return nil
}

func (h *ogenHandler) RevokeGlobalPermission(ctx context.Context, p orchestratorapi.RevokeGlobalPermissionParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	permission, err := domain.NewGlobalPermission(string(p.Permission))
	if err != nil {
		return fmt.Errorf("map global permission: %w", err)
	}
	if err := h.scientificMetadataClient.RevokeGlobalPermission(ctx, a, p.ID, permission); err != nil {
		return fmt.Errorf("revoke global permission: %w", err)
	}
	return nil
}

func (h *ogenHandler) AssignGlobalRole(ctx context.Context, p orchestratorapi.AssignGlobalRoleParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	role, err := toProtoGlobalRole(p.Role)
	if err != nil {
		return err
	}
	if err := h.scientificMetadataClient.AssignGlobalRole(ctx, a, p.ID, role); err != nil {
		return fmt.Errorf("assign global role: %w", err)
	}
	return nil
}

func (h *ogenHandler) RemoveGlobalRole(ctx context.Context, p orchestratorapi.RemoveGlobalRoleParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	role, err := toProtoGlobalRole(p.Role)
	if err != nil {
		return err
	}
	if err := h.scientificMetadataClient.RemoveGlobalRole(ctx, a, p.ID, role); err != nil {
		return fmt.Errorf("remove global role: %w", err)
	}
	return nil
}

func (h *ogenHandler) BlockUser(ctx context.Context, q *orchestratorapi.BlockUserRequest, p orchestratorapi.BlockUserParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	if err := h.scientificMetadataClient.BlockUser(ctx, a, p.ID, q.Reason); err != nil {
		return fmt.Errorf("block user: %w", err)
	}
	return nil
}

func (h *ogenHandler) UnblockUser(ctx context.Context, p orchestratorapi.UnblockUserParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	if err := h.scientificMetadataClient.UnblockUser(ctx, a, p.ID); err != nil {
		return fmt.Errorf("unblock user: %w", err)
	}
	return nil
}

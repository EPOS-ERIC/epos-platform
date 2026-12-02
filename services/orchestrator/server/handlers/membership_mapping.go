package handlers

import (
	"fmt"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
)

func toProtoMembershipRole(value orchestratorapi.CreateMembershipRequestRolesItem) (scientificmetadatav1.GroupRole, error) {
	switch value {
	case orchestratorapi.CreateMembershipRequestRolesItemEDITOR:
		return scientificmetadatav1.GroupRole_GROUP_ROLE_EDITOR, nil
	case orchestratorapi.CreateMembershipRequestRolesItemREVIEWER:
		return scientificmetadatav1.GroupRole_GROUP_ROLE_REVIEWER, nil
	default:
		return 0, fmt.Errorf("invalid membership role %q", value)
	}
}

func toProtoGroupRole(value orchestratorapi.GroupRole) (scientificmetadatav1.GroupRole, error) {
	switch value {
	case orchestratorapi.GroupRoleEDITOR:
		return scientificmetadatav1.GroupRole_GROUP_ROLE_EDITOR, nil
	case orchestratorapi.GroupRoleREVIEWER:
		return scientificmetadatav1.GroupRole_GROUP_ROLE_REVIEWER, nil
	case orchestratorapi.GroupRoleGROUPADMIN:
		return scientificmetadatav1.GroupRole_GROUP_ROLE_ADMIN, nil
	default:
		return 0, fmt.Errorf("invalid group role %q", value)
	}
}

func toProtoRoleRequestRole(value orchestratorapi.CreateRoleRequestRole) (scientificmetadatav1.GroupRole, error) {
	switch value {
	case orchestratorapi.CreateRoleRequestRoleEDITOR:
		return scientificmetadatav1.GroupRole_GROUP_ROLE_EDITOR, nil
	case orchestratorapi.CreateRoleRequestRoleREVIEWER:
		return scientificmetadatav1.GroupRole_GROUP_ROLE_REVIEWER, nil
	default:
		return 0, fmt.Errorf("invalid role request role %q", value)
	}
}

func toProtoDecision(value orchestratorapi.Decision) (scientificmetadatav1.Decision, error) {
	switch value {
	case orchestratorapi.DecisionAccept:
		return scientificmetadatav1.Decision_DECISION_ACCEPT, nil
	case orchestratorapi.DecisionReject:
		return scientificmetadatav1.Decision_DECISION_REJECT, nil
	default:
		return 0, fmt.Errorf("invalid decision %q", value)
	}
}

func toAPIProtoGroupMembership(value *scientificmetadatav1.GroupMembership) (orchestratorapi.GroupMembership, error) {
	if value == nil || value.User == nil {
		return orchestratorapi.GroupMembership{}, fmt.Errorf("decode membership: response is empty")
	}
	status, err := toAPIMembershipStatus(value.Status)
	if err != nil {
		return orchestratorapi.GroupMembership{}, err
	}
	grantedPermissions, err := toAPIProtoGroupPermissions(value.GrantedPermissions)
	if err != nil {
		return orchestratorapi.GroupMembership{}, err
	}
	rolePermissions, err := toAPIProtoGroupPermissions(value.RolePermissions)
	if err != nil {
		return orchestratorapi.GroupMembership{}, err
	}
	result := orchestratorapi.GroupMembership{User: orchestratorapi.MembershipUser{ID: value.User.Id, GivenName: value.User.GivenName, FamilyName: value.User.FamilyName, Email: value.User.Email}, Status: status, GrantedPermissions: grantedPermissions, RolePermissions: rolePermissions}
	for _, role := range value.Roles {
		mapped, err := toAPIGroupMembershipRole(role)
		if err != nil {
			return orchestratorapi.GroupMembership{}, err
		}
		result.Roles = append(result.Roles, mapped)
	}
	for _, request := range value.RoleRequests {
		id, err := parseUUID("membership.role_request.id", request.Id)
		if err != nil {
			return orchestratorapi.GroupMembership{}, err
		}
		role, err := toAPIRoleRequestRole(request.GroupRole)
		if err != nil {
			return orchestratorapi.GroupMembership{}, err
		}
		status, err := toAPIRoleRequestStatus(request.Status)
		if err != nil {
			return orchestratorapi.GroupMembership{}, err
		}
		result.RoleRequests = append(result.RoleRequests, orchestratorapi.RoleRequest{ID: id, Role: role, Status: status, RequestedAt: request.RequestedAt.AsTime()})
	}
	if value.CreatedAt != nil {
		result.CreatedAt = value.CreatedAt.AsTime()
	}
	if value.UpdatedAt != nil {
		result.UpdatedAt = value.UpdatedAt.AsTime()
	}
	return result, nil
}

func toAPIGroupPermissions(values []domain.GroupPermission) ([]orchestratorapi.GroupPermission, error) {
	permissions := make([]orchestratorapi.GroupPermission, len(values))
	for i, value := range values {
		permission := orchestratorapi.GroupPermission(value)
		if err := permission.Validate(); err != nil {
			return nil, fmt.Errorf("scientific-metadata returned unknown group permission %q: %w", value, err)
		}
		permissions[i] = permission
	}
	return permissions, nil
}

func toAPIProtoGroupPermissions(values []scientificmetadatav1.GroupPermission) ([]orchestratorapi.GroupPermission, error) {
	permissions := make([]orchestratorapi.GroupPermission, len(values))
	for i, value := range values {
		var permission orchestratorapi.GroupPermission
		switch value {
		case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_CREATE:
			permission = orchestratorapi.GroupPermissionGroupResourceCreate
		case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_EDIT:
			permission = orchestratorapi.GroupPermissionGroupResourceEdit
		case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_SUBMIT:
			permission = orchestratorapi.GroupPermissionGroupResourceSubmit
		case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_WITHDRAW:
			permission = orchestratorapi.GroupPermissionGroupResourceWithdraw
		case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_REOPEN:
			permission = orchestratorapi.GroupPermissionGroupResourceReopen
		case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_DISCARD:
			permission = orchestratorapi.GroupPermissionGroupResourceDiscard
		case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_REJECT:
			permission = orchestratorapi.GroupPermissionGroupResourceReject
		case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_PUBLISH:
			permission = orchestratorapi.GroupPermissionGroupResourcePublish
		case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_UNPUBLISH:
			permission = orchestratorapi.GroupPermissionGroupResourceUnpublish
		case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_MEMBERSHIP_MANAGE:
			permission = orchestratorapi.GroupPermissionGroupMembershipManage
		case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_ROLE_MANAGE:
			permission = orchestratorapi.GroupPermissionGroupRoleManage
		case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_PERMISSION_MANAGE:
			permission = orchestratorapi.GroupPermissionGroupPermissionManage
		case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_NOTIFICATION_MANAGE:
			permission = orchestratorapi.GroupPermissionGroupNotificationManage
		case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_CATEGORY_MANAGE:
			permission = orchestratorapi.GroupPermissionGroupCategoryManage
		default:
			return nil, fmt.Errorf("scientific-metadata returned unknown group permission: %v", value)
		}
		permissions[i] = permission
	}
	return permissions, nil
}

func toAPIMembershipRole(value domain.GroupRole) (orchestratorapi.MembershipRole, error) {
	switch value {
	case domain.GroupRoleEditor:
		return orchestratorapi.MembershipRoleEDITOR, nil
	case domain.GroupRoleReviewer:
		return orchestratorapi.MembershipRoleREVIEWER, nil
	case domain.GroupRoleAdmin:
		return orchestratorapi.MembershipRoleGROUPADMIN, nil
	default:
		return "", fmt.Errorf("unsupported membership role: %s", value)
	}
}

func toAPIGroupMembershipRole(value scientificmetadatav1.GroupRole) (orchestratorapi.MembershipRole, error) {
	switch value {
	case scientificmetadatav1.GroupRole_GROUP_ROLE_EDITOR:
		return orchestratorapi.MembershipRoleEDITOR, nil
	case scientificmetadatav1.GroupRole_GROUP_ROLE_REVIEWER:
		return orchestratorapi.MembershipRoleREVIEWER, nil
	case scientificmetadatav1.GroupRole_GROUP_ROLE_ADMIN:
		return orchestratorapi.MembershipRoleGROUPADMIN, nil
	default:
		return "", fmt.Errorf("unsupported membership role: %s", value.String())
	}
}

func toAPIMembershipStatus(value scientificmetadatav1.MembershipStatus) (orchestratorapi.MembershipStatus, error) {
	switch value {
	case scientificmetadatav1.MembershipStatus_MEMBERSHIP_STATUS_PENDING:
		return orchestratorapi.MembershipStatusPENDING, nil
	case scientificmetadatav1.MembershipStatus_MEMBERSHIP_STATUS_ACTIVE:
		return orchestratorapi.MembershipStatusACTIVE, nil
	case scientificmetadatav1.MembershipStatus_MEMBERSHIP_STATUS_REJECTED:
		return orchestratorapi.MembershipStatusREJECTED, nil
	default:
		return "", fmt.Errorf("unsupported membership status: %s", value.String())
	}
}

func toAPIRoleRequest(v domain.RoleRequest) (orchestratorapi.RoleRequest, error) {
	id, err := parseUUID("role_request.id", v.ID)
	if err != nil {
		return orchestratorapi.RoleRequest{}, err
	}
	return orchestratorapi.RoleRequest{
		ID:          id,
		Role:        orchestratorapi.RoleRequestRole(v.Role),
		Status:      orchestratorapi.RoleRequestStatus(v.Status),
		RequestedAt: v.RequestedAt,
	}, nil
}

func toAPIProtoRoleRequest(v *scientificmetadatav1.RoleRequest) (orchestratorapi.RoleRequest, error) {
	if v == nil {
		return orchestratorapi.RoleRequest{}, fmt.Errorf("decode role request: response is empty")
	}
	id, err := parseUUID("role_request.id", v.Id)
	if err != nil {
		return orchestratorapi.RoleRequest{}, err
	}
	role, err := toAPIRoleRequestRole(v.GroupRole)
	if err != nil {
		return orchestratorapi.RoleRequest{}, err
	}
	status, err := toAPIRoleRequestStatus(v.Status)
	if err != nil {
		return orchestratorapi.RoleRequest{}, err
	}
	return orchestratorapi.RoleRequest{ID: id, Role: role, Status: status, RequestedAt: v.RequestedAt.AsTime()}, nil
}

func toAPIRoleRequestRole(value scientificmetadatav1.GroupRole) (orchestratorapi.RoleRequestRole, error) {
	switch value {
	case scientificmetadatav1.GroupRole_GROUP_ROLE_EDITOR:
		return orchestratorapi.RoleRequestRoleEDITOR, nil
	case scientificmetadatav1.GroupRole_GROUP_ROLE_REVIEWER:
		return orchestratorapi.RoleRequestRoleREVIEWER, nil
	case scientificmetadatav1.GroupRole_GROUP_ROLE_ADMIN:
	default:
	}
	return "", fmt.Errorf("unsupported role request role: %s", value.String())
}

func toAPIRoleRequestStatus(value scientificmetadatav1.RoleRequestStatus) (orchestratorapi.RoleRequestStatus, error) {
	switch value {
	case scientificmetadatav1.RoleRequestStatus_ROLE_REQUEST_STATUS_PENDING:
		return orchestratorapi.RoleRequestStatusPENDING, nil
	case scientificmetadatav1.RoleRequestStatus_ROLE_REQUEST_STATUS_ACCEPTED:
		return orchestratorapi.RoleRequestStatusACCEPTED, nil
	case scientificmetadatav1.RoleRequestStatus_ROLE_REQUEST_STATUS_REJECTED:
		return orchestratorapi.RoleRequestStatusREJECTED, nil
	default:
		return "", fmt.Errorf("unsupported role request status: %s", value.String())
	}
}

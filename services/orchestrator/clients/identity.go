package clients

import (
	"context"
	"fmt"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	"google.golang.org/grpc/metadata"
)

func (c *ScientificMetadata) ProvisionUser(ctx context.Context, identity domain.ActorIdentity) error {
	_, err := c.identity.ProvisionUser(ctx, &scientificmetadatav1.ProvisionUserRequest{
		Id:         identity.AuthIdentifier,
		Email:      identity.Email,
		GivenName:  identity.GivenName,
		FamilyName: identity.FamilyName,
	})
	if err != nil {
		return c.wrapError(ctx, "provision scientific-metadata user", err)
	}

	return nil
}

func (c *ScientificMetadata) GetUser(ctx context.Context, actorID, id string) (domain.User, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	user, err := c.users.GetUser(ctx, &scientificmetadatav1.GetUserRequest{UserId: id})
	if err != nil {
		return domain.User{}, c.wrapError(ctx, "get scientific-metadata user", err)
	}

	status, err := fromProtoUserStatus(user.Status)
	if err != nil {
		return domain.User{}, fmt.Errorf("map user status: %w", err)
	}

	globalRoles, err := mapSliceErr(user.GlobalRoles, fromProtoGlobalRole)
	if err != nil {
		return domain.User{}, err
	}

	globalGrantedPermissions, err := mapSliceErr(user.GlobalGrantedPermissions, fromProtoGlobalPermission)
	if err != nil {
		return domain.User{}, err
	}

	globalRolePermissions, err := mapSliceErr(user.GlobalRolePermissions, fromProtoGlobalPermission)
	if err != nil {
		return domain.User{}, err
	}

	memberships, err := mapSliceErr(user.Memberships, c.mapMembership)
	if err != nil {
		return domain.User{}, err
	}

	return domain.User{
		ID:                       user.Id,
		Email:                    user.Email,
		GivenName:                user.GivenName,
		FamilyName:               user.FamilyName,
		Status:                   status,
		BlockReason:              user.BlockReason,
		GlobalRoles:              globalRoles,
		GlobalGrantedPermissions: globalGrantedPermissions,
		GlobalRolePermissions:    globalRolePermissions,
		CreatedAt:                user.GetCreatedAt().AsTime(),
		UpdatedAt:                user.GetUpdatedAt().AsTime(),
		Memberships:              memberships,
	}, nil
}

func (c *ScientificMetadata) mapMembership(membership *scientificmetadatav1.UserMembership) (domain.Membership, error) {
	status, err := fromProtoMembershipStatus(membership.Status)
	if err != nil {
		return domain.Membership{}, fmt.Errorf("map membership status: %w", err)
	}

	groupRoles, err := mapSliceErr(membership.GroupRoles, fromProtoGroupRole)
	if err != nil {
		return domain.Membership{}, err
	}

	roleRequests, err := mapSliceErr(membership.RoleRequests, c.mapRoleRequest)
	if err != nil {
		return domain.Membership{}, err
	}

	grantedPermissions, err := mapSliceErr(membership.GrantedPermissions, fromProtoGroupPermission)
	if err != nil {
		return domain.Membership{}, err
	}

	rolePermissions, err := mapSliceErr(membership.RolePermissions, fromProtoGroupPermission)
	if err != nil {
		return domain.Membership{}, err
	}

	return domain.Membership{
		Group: domain.GroupSummary{
			ID:   membership.Group.Id,
			Name: membership.Group.Name,
		},
		Roles:              groupRoles,
		Status:             status,
		GrantedPermissions: grantedPermissions,
		RolePermissions:    rolePermissions,
		RoleRequests:       roleRequests,
		CreatedAt:          membership.GetCreatedAt().AsTime(),
		UpdatedAt:          membership.GetUpdatedAt().AsTime(),
	}, nil
}

func (c *ScientificMetadata) mapRoleRequest(request *scientificmetadatav1.RoleRequest) (domain.RoleRequest, error) {
	status, err := fromProtoRoleRequestStatus(request.Status)
	if err != nil {
		return domain.RoleRequest{}, fmt.Errorf("map role request status: %w", err)
	}
	role, err := fromProtoGroupRole(request.GroupRole)
	if err != nil {
		return domain.RoleRequest{}, fmt.Errorf("map role request role: %w", err)
	}
	return domain.RoleRequest{
		ID:          request.Id,
		Role:        role,
		Status:      status,
		RequestedAt: request.GetRequestedAt().AsTime(),
	}, nil
}

func fromProtoUserStatus(value scientificmetadatav1.UserStatus) (domain.UserStatus, error) {
	switch value {
	case scientificmetadatav1.UserStatus_USER_STATUS_ACTIVE:
		return domain.UserStatusActive, nil
	case scientificmetadatav1.UserStatus_USER_STATUS_BLOCKED:
		return domain.UserStatusBlocked, nil
	default:
		return "", fmt.Errorf("scientific-metadata returned unknown user status: %v", value)
	}
}

func fromProtoGlobalRole(value scientificmetadatav1.GlobalRole) (domain.GlobalRole, error) {
	switch value {
	case scientificmetadatav1.GlobalRole_GLOBAL_ROLE_ADMIN:
		return domain.GlobalRoleAdmin, nil
	default:
		return "", fmt.Errorf("scientific-metadata returned unknown global role: %v", value)
	}
}

//nolint:dupl // Bidirectional enum mapping intentionally mirrors protobuf values.
func toProtoGlobalPermission(value domain.GlobalPermission) (scientificmetadatav1.GlobalPermission, error) {
	switch value {
	case domain.GlobalPermissionMembershipManage:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_MEMBERSHIP_MANAGE, nil
	case domain.GlobalPermissionRoleManage:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_ROLE_MANAGE, nil
	case domain.GlobalPermissionPermissionManage:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_PERMISSION_MANAGE, nil
	case domain.GlobalPermissionAdminManage:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_ADMIN_MANAGE, nil
	case domain.GlobalPermissionUserBlock:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_USER_BLOCK, nil
	case domain.GlobalPermissionResourceRead:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_READ, nil
	case domain.GlobalPermissionUserAPITokenRevoke:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_USER_API_TOKEN_REVOKE, nil
	case domain.GlobalPermissionNotificationManage:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_NOTIFICATION_MANAGE, nil
	case domain.GlobalPermissionOrganizationManage:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_ORGANIZATION_MANAGE, nil
	case domain.GlobalPermissionContactPointManage:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_CONTACT_POINT_MANAGE, nil
	case domain.GlobalPermissionGroupManage:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_GROUP_MANAGE, nil
	case domain.GlobalPermissionConceptManage:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_CONCEPT_MANAGE, nil
	case domain.GlobalPermissionResourceCreate:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_CREATE, nil
	case domain.GlobalPermissionResourceEdit:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_EDIT, nil
	case domain.GlobalPermissionResourceSubmit:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_SUBMIT, nil
	case domain.GlobalPermissionResourceWithdraw:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_WITHDRAW, nil
	case domain.GlobalPermissionResourceReopen:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_REOPEN, nil
	case domain.GlobalPermissionResourceDiscard:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_DISCARD, nil
	case domain.GlobalPermissionResourceReject:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_REJECT, nil
	case domain.GlobalPermissionResourcePublish:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_PUBLISH, nil
	case domain.GlobalPermissionResourceUnpublish:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_UNPUBLISH, nil
	case domain.GlobalPermissionCategoryManage:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_CATEGORY_MANAGE, nil
	case domain.GlobalPermissionConfigurationManage:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_CONFIGURATION_MANAGE, nil
	case domain.GlobalPermissionConverterManage:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_CONVERTER_MANAGE, nil
	case domain.GlobalPermissionMonitoringRead:
		return scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_MONITORING_READ, nil
	default:
		return 0, fmt.Errorf("invalid global permission %q", value)
	}
}

//nolint:dupl // Bidirectional enum mapping intentionally mirrors protobuf values.
func fromProtoGlobalPermission(value scientificmetadatav1.GlobalPermission) (domain.GlobalPermission, error) {
	switch value {
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_MEMBERSHIP_MANAGE:
		return domain.GlobalPermissionMembershipManage, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_ROLE_MANAGE:
		return domain.GlobalPermissionRoleManage, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_PERMISSION_MANAGE:
		return domain.GlobalPermissionPermissionManage, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_ADMIN_MANAGE:
		return domain.GlobalPermissionAdminManage, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_USER_BLOCK:
		return domain.GlobalPermissionUserBlock, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_READ:
		return domain.GlobalPermissionResourceRead, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_USER_API_TOKEN_REVOKE:
		return domain.GlobalPermissionUserAPITokenRevoke, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_NOTIFICATION_MANAGE:
		return domain.GlobalPermissionNotificationManage, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_ORGANIZATION_MANAGE:
		return domain.GlobalPermissionOrganizationManage, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_CONTACT_POINT_MANAGE:
		return domain.GlobalPermissionContactPointManage, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_GROUP_MANAGE:
		return domain.GlobalPermissionGroupManage, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_CONCEPT_MANAGE:
		return domain.GlobalPermissionConceptManage, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_CREATE:
		return domain.GlobalPermissionResourceCreate, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_EDIT:
		return domain.GlobalPermissionResourceEdit, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_SUBMIT:
		return domain.GlobalPermissionResourceSubmit, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_WITHDRAW:
		return domain.GlobalPermissionResourceWithdraw, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_REOPEN:
		return domain.GlobalPermissionResourceReopen, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_DISCARD:
		return domain.GlobalPermissionResourceDiscard, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_REJECT:
		return domain.GlobalPermissionResourceReject, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_PUBLISH:
		return domain.GlobalPermissionResourcePublish, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_RESOURCE_UNPUBLISH:
		return domain.GlobalPermissionResourceUnpublish, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_CATEGORY_MANAGE:
		return domain.GlobalPermissionCategoryManage, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_CONFIGURATION_MANAGE:
		return domain.GlobalPermissionConfigurationManage, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_CONVERTER_MANAGE:
		return domain.GlobalPermissionConverterManage, nil
	case scientificmetadatav1.GlobalPermission_GLOBAL_PERMISSION_MONITORING_READ:
		return domain.GlobalPermissionMonitoringRead, nil
	default:
		return "", fmt.Errorf("scientific-metadata returned unknown global permission: %v", value)
	}
}

func fromProtoGroupRole(value scientificmetadatav1.GroupRole) (domain.GroupRole, error) {
	switch value {
	case scientificmetadatav1.GroupRole_GROUP_ROLE_EDITOR:
		return domain.GroupRoleEditor, nil
	case scientificmetadatav1.GroupRole_GROUP_ROLE_REVIEWER:
		return domain.GroupRoleReviewer, nil
	case scientificmetadatav1.GroupRole_GROUP_ROLE_ADMIN:
		return domain.GroupRoleAdmin, nil
	default:
		return "", fmt.Errorf("scientific-metadata returned unknown group role: %v", value)
	}
}

//nolint:dupl // Bidirectional enum mapping intentionally mirrors protobuf values.
func toProtoGroupPermission(value domain.GroupPermission) (scientificmetadatav1.GroupPermission, error) {
	switch value {
	case domain.GroupPermissionResourceCreate:
		return scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_CREATE, nil
	case domain.GroupPermissionResourceEdit:
		return scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_EDIT, nil
	case domain.GroupPermissionResourceSubmit:
		return scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_SUBMIT, nil
	case domain.GroupPermissionResourceWithdraw:
		return scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_WITHDRAW, nil
	case domain.GroupPermissionResourceReopen:
		return scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_REOPEN, nil
	case domain.GroupPermissionResourceDiscard:
		return scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_DISCARD, nil
	case domain.GroupPermissionResourceReject:
		return scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_REJECT, nil
	case domain.GroupPermissionResourcePublish:
		return scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_PUBLISH, nil
	case domain.GroupPermissionResourceUnpublish:
		return scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_UNPUBLISH, nil
	case domain.GroupPermissionMembershipManage:
		return scientificmetadatav1.GroupPermission_GROUP_PERMISSION_MEMBERSHIP_MANAGE, nil
	case domain.GroupPermissionRoleManage:
		return scientificmetadatav1.GroupPermission_GROUP_PERMISSION_ROLE_MANAGE, nil
	case domain.GroupPermissionPermissionManage:
		return scientificmetadatav1.GroupPermission_GROUP_PERMISSION_PERMISSION_MANAGE, nil
	case domain.GroupPermissionNotificationManage:
		return scientificmetadatav1.GroupPermission_GROUP_PERMISSION_NOTIFICATION_MANAGE, nil
	case domain.GroupPermissionCategoryManage:
		return scientificmetadatav1.GroupPermission_GROUP_PERMISSION_CATEGORY_MANAGE, nil
	default:
		return 0, fmt.Errorf("invalid group permission %q", value)
	}
}

//nolint:dupl // Bidirectional enum mapping intentionally mirrors protobuf values.
func fromProtoGroupPermission(value scientificmetadatav1.GroupPermission) (domain.GroupPermission, error) {
	switch value {
	case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_CREATE:
		return domain.GroupPermissionResourceCreate, nil
	case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_EDIT:
		return domain.GroupPermissionResourceEdit, nil
	case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_SUBMIT:
		return domain.GroupPermissionResourceSubmit, nil
	case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_WITHDRAW:
		return domain.GroupPermissionResourceWithdraw, nil
	case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_REOPEN:
		return domain.GroupPermissionResourceReopen, nil
	case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_DISCARD:
		return domain.GroupPermissionResourceDiscard, nil
	case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_REJECT:
		return domain.GroupPermissionResourceReject, nil
	case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_PUBLISH:
		return domain.GroupPermissionResourcePublish, nil
	case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_RESOURCE_UNPUBLISH:
		return domain.GroupPermissionResourceUnpublish, nil
	case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_MEMBERSHIP_MANAGE:
		return domain.GroupPermissionMembershipManage, nil
	case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_ROLE_MANAGE:
		return domain.GroupPermissionRoleManage, nil
	case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_PERMISSION_MANAGE:
		return domain.GroupPermissionPermissionManage, nil
	case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_NOTIFICATION_MANAGE:
		return domain.GroupPermissionNotificationManage, nil
	case scientificmetadatav1.GroupPermission_GROUP_PERMISSION_CATEGORY_MANAGE:
		return domain.GroupPermissionCategoryManage, nil
	default:
		return "", fmt.Errorf("scientific-metadata returned unknown group permission: %v", value)
	}
}

func fromProtoMembershipStatus(value scientificmetadatav1.MembershipStatus) (domain.MembershipStatus, error) {
	switch value {
	case scientificmetadatav1.MembershipStatus_MEMBERSHIP_STATUS_PENDING:
		return domain.MembershipStatusPending, nil
	case scientificmetadatav1.MembershipStatus_MEMBERSHIP_STATUS_ACTIVE:
		return domain.MembershipStatusActive, nil
	case scientificmetadatav1.MembershipStatus_MEMBERSHIP_STATUS_REJECTED:
		return domain.MembershipStatusRejected, nil
	default:
		return "", fmt.Errorf("scientific-metadata returned unknown membership status: %v", value)
	}
}

func fromProtoRoleRequestStatus(value scientificmetadatav1.RoleRequestStatus) (domain.RoleRequestStatus, error) {
	switch value {
	case scientificmetadatav1.RoleRequestStatus_ROLE_REQUEST_STATUS_PENDING:
		return domain.RoleRequestStatusPending, nil
	case scientificmetadatav1.RoleRequestStatus_ROLE_REQUEST_STATUS_ACCEPTED:
		return domain.RoleRequestStatusAccepted, nil
	case scientificmetadatav1.RoleRequestStatus_ROLE_REQUEST_STATUS_REJECTED:
		return domain.RoleRequestStatusRejected, nil
	default:
		return "", fmt.Errorf("scientific-metadata returned unknown role request status: %v", value)
	}
}

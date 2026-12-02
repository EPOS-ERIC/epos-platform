package grpcapi

import (
	"context"
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/domain"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/users"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const actorMetadataKey = "x-epos-user-id"

type UserServer struct {
	scientificmetadatav1.UnimplementedUserServiceServer
	users *users.Service
}

func NewUser(users *users.Service) *UserServer {
	return &UserServer{
		users: users,
	}
}

func (u *UserServer) GetUser(ctx context.Context, request *scientificmetadatav1.GetUserRequest) (*scientificmetadatav1.GetUserResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}

	user, err := u.users.GetByID(ctx, actor, request.UserId)
	if err != nil {
		return nil, err
	}

	userStatus, err := toProtoUserStatus(user.Status)
	if err != nil {
		return nil, err
	}

	globalRoles, err := mapSliceErr(user.GlobalRoles, toProtoGlobalRole)
	if err != nil {
		return nil, err
	}
	globalGrantedPermissions, err := mapSliceErr(user.GlobalGrantedPermissions, toProtoGlobalPermission)
	if err != nil {
		return nil, err
	}
	globalRolePermissions, err := mapSliceErr(user.GlobalRolePermissions, toProtoGlobalPermission)
	if err != nil {
		return nil, err
	}

	memberships, err := mapSliceErr(user.Memberships, toProtoMembership)
	if err != nil {
		return nil, err
	}

	return &scientificmetadatav1.GetUserResponse{
		Id:                       user.ID,
		Email:                    user.Email,
		GivenName:                user.GivenName,
		FamilyName:               user.FamilyName,
		Status:                   userStatus,
		GlobalRoles:              globalRoles,
		GlobalGrantedPermissions: globalGrantedPermissions,
		GlobalRolePermissions:    globalRolePermissions,
		BlockReason:              user.BlockReason,
		CreatedAt:                timestamppb.New(user.CreatedAt),
		UpdatedAt:                timestamppb.New(user.UpdatedAt),
		Memberships:              memberships,
	}, nil
}

func (u *UserServer) ListUsers(ctx context.Context, _ *scientificmetadatav1.ListUsersRequest) (*scientificmetadatav1.ListUsersResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}

	users, err := u.users.List(ctx, actor)
	if err != nil {
		return nil, err
	}

	result, err := mapSliceErr(users, toProtoUserListItem)
	if err != nil {
		return nil, err
	}

	return &scientificmetadatav1.ListUsersResponse{Users: result}, nil
}

func (u *UserServer) GrantGlobalPermission(ctx context.Context, request *scientificmetadatav1.GrantGlobalPermissionRequest) (*scientificmetadatav1.GrantGlobalPermissionResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}
	permission, err := toDomainGlobalPermission(request.GetPermission())
	if err != nil {
		return nil, err
	}

	notifications, err := u.users.GrantGlobalPermission(ctx, actor, request.GetUserId(), permission)
	if err != nil {
		return nil, err
	}

	protoNotifications, err := mapSliceErr(notifications, toProtoNotification)
	if err != nil {
		return nil, err
	}

	return &scientificmetadatav1.GrantGlobalPermissionResponse{Notifications: protoNotifications}, nil
}

func (u *UserServer) RevokeGlobalPermission(ctx context.Context, request *scientificmetadatav1.RevokeGlobalPermissionRequest) (*scientificmetadatav1.RevokeGlobalPermissionResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}
	permission, err := toDomainGlobalPermission(request.GetPermission())
	if err != nil {
		return nil, err
	}

	if err := u.users.RevokeGlobalPermission(ctx, actor, request.GetUserId(), permission); err != nil {
		return nil, err
	}

	return &scientificmetadatav1.RevokeGlobalPermissionResponse{}, nil
}

func (u *UserServer) AssignGlobalRole(ctx context.Context, request *scientificmetadatav1.AssignGlobalRoleRequest) (*scientificmetadatav1.AssignGlobalRoleResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}

	role, err := toDomainGlobalRole(request.GetRole())
	if err != nil {
		return nil, err
	}

	notifications, err := u.users.AssignGlobalRole(ctx, actor, request.GetUserId(), string(role))
	if err != nil {
		return nil, err
	}

	protoNotifications, err := mapSliceErr(notifications, toProtoNotification)
	if err != nil {
		return nil, err
	}

	return &scientificmetadatav1.AssignGlobalRoleResponse{Notifications: protoNotifications}, nil
}

func (u *UserServer) RemoveGlobalRole(ctx context.Context, request *scientificmetadatav1.RemoveGlobalRoleRequest) (*scientificmetadatav1.RemoveGlobalRoleResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}

	role, err := toDomainGlobalRole(request.GetRole())
	if err != nil {
		return nil, err
	}

	if err := u.users.RemoveGlobalRole(ctx, actor, request.GetUserId(), string(role)); err != nil {
		return nil, err
	}

	return &scientificmetadatav1.RemoveGlobalRoleResponse{}, nil
}

func (u *UserServer) BlockUser(ctx context.Context, request *scientificmetadatav1.BlockUserRequest) (*scientificmetadatav1.BlockUserResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if err := u.users.BlockUser(ctx, actor, request.GetUserId(), request.GetReason()); err != nil {
		return nil, err
	}

	return &scientificmetadatav1.BlockUserResponse{}, nil
}

func (u *UserServer) UnblockUser(ctx context.Context, request *scientificmetadatav1.UnblockUserRequest) (*scientificmetadatav1.UnblockUserResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if err := u.users.UnblockUser(ctx, actor, request.GetUserId()); err != nil {
		return nil, err
	}

	return &scientificmetadatav1.UnblockUserResponse{}, nil
}

func actorFromContext(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", apperror.New(apperror.CodeUnauthenticated, "actor required")
	}

	values := md.Get(actorMetadataKey)
	if len(values) != 1 {
		return "", apperror.New(apperror.CodeUnauthenticated, "actor required")
	}

	actor, err := domain.NormalizeActor(values[0])
	if err != nil {
		return "", apperror.New(apperror.CodeValidationFailed, "invalid actor")
	}

	return actor, nil
}

func toProtoUserListItem(value domain.UserSummary) (*scientificmetadatav1.UserListItem, error) {
	status, err := toProtoUserStatus(value.Status)
	if err != nil {
		return nil, err
	}

	globalRoles, err := mapSliceErr(value.GlobalRoles, toProtoGlobalRole)
	if err != nil {
		return nil, err
	}
	globalGrantedPermissions, err := mapSliceErr(value.GlobalGrantedPermissions, toProtoGlobalPermission)
	if err != nil {
		return nil, err
	}
	globalRolePermissions, err := mapSliceErr(value.GlobalRolePermissions, toProtoGlobalPermission)
	if err != nil {
		return nil, err
	}

	return &scientificmetadatav1.UserListItem{
		Id:                       value.ID,
		Email:                    value.Email,
		GivenName:                value.GivenName,
		FamilyName:               value.FamilyName,
		Status:                   status,
		GlobalRoles:              globalRoles,
		GlobalGrantedPermissions: globalGrantedPermissions,
		GlobalRolePermissions:    globalRolePermissions,
		CreatedAt:                timestamppb.New(value.CreatedAt),
		UpdatedAt:                timestamppb.New(value.UpdatedAt),
	}, nil
}

func toProtoMembership(value domain.Membership) (*scientificmetadatav1.UserMembership, error) {
	roles, err := mapSliceErr(value.Roles, toProtoGroupRole)
	if err != nil {
		return nil, err
	}

	status, err := toProtoMembershipStatus(value.Status)
	if err != nil {
		return nil, err
	}

	roleRequests, err := mapSliceErr(value.RoleRequests, toProtoRoleRequest)
	if err != nil {
		return nil, err
	}

	grantedPermissions, err := mapSliceErr(value.GrantedPermissions, toProtoGroupPermission)
	if err != nil {
		return nil, err
	}
	rolePermissions, err := mapSliceErr(value.RolePermissions, toProtoGroupPermission)
	if err != nil {
		return nil, err
	}

	return &scientificmetadatav1.UserMembership{
		Group: &scientificmetadatav1.EntityReference{
			Id:   value.Group.ID.String(),
			Name: value.Group.Name,
		},
		GroupRoles:         roles,
		Status:             status,
		GrantedPermissions: grantedPermissions,
		RolePermissions:    rolePermissions,
		RoleRequests:       roleRequests,
		CreatedAt:          timestamppb.New(value.CreatedAt),
		UpdatedAt:          timestamppb.New(value.UpdatedAt),
	}, nil
}

func toProtoRoleRequest(value domain.RoleRequest) (*scientificmetadatav1.RoleRequest, error) {
	role, err := toProtoGroupRole(value.Role)
	if err != nil {
		return nil, err
	}

	status, err := toProtoRoleRequestStatus(value.Status)
	if err != nil {
		return nil, err
	}

	return &scientificmetadatav1.RoleRequest{
		Id:          value.ID.String(),
		GroupRole:   role,
		Status:      status,
		RequestedAt: timestamppb.New(value.RequestedAt),
	}, nil
}

// TODO: split this file/package correctly, we don't want all these mapping functions in the same file

func toProtoRoleRequestStatus(value domain.RoleRequestStatus) (scientificmetadatav1.RoleRequestStatus, error) {
	switch value {
	case domain.RoleRequestPending:
		return scientificmetadatav1.RoleRequestStatus_ROLE_REQUEST_STATUS_PENDING, nil
	case domain.RoleRequestAccepted:
		return scientificmetadatav1.RoleRequestStatus_ROLE_REQUEST_STATUS_ACCEPTED, nil
	case domain.RoleRequestRejected:
		return scientificmetadatav1.RoleRequestStatus_ROLE_REQUEST_STATUS_REJECTED, nil
	default:
		return 0, fmt.Errorf("unknown role request status: %q", value)
	}
}

func toProtoGroupRole(value domain.GroupRole) (scientificmetadatav1.GroupRole, error) {
	switch value {
	case domain.GroupRoleEditor:
		return scientificmetadatav1.GroupRole_GROUP_ROLE_EDITOR, nil
	case domain.GroupRoleReviewer:
		return scientificmetadatav1.GroupRole_GROUP_ROLE_REVIEWER, nil
	case domain.GroupRoleAdmin:
		return scientificmetadatav1.GroupRole_GROUP_ROLE_ADMIN, nil
	default:
		return 0, fmt.Errorf("unknown group role: %q", value)
	}
}

func toProtoMembershipStatus(value domain.MembershipStatus) (scientificmetadatav1.MembershipStatus, error) {
	switch value {
	case domain.MembershipPending:
		return scientificmetadatav1.MembershipStatus_MEMBERSHIP_STATUS_PENDING, nil
	case domain.MembershipActive:
		return scientificmetadatav1.MembershipStatus_MEMBERSHIP_STATUS_ACTIVE, nil
	case domain.MembershipRejected:
		return scientificmetadatav1.MembershipStatus_MEMBERSHIP_STATUS_REJECTED, nil
	default:
		return 0, fmt.Errorf("unknown membership status: %q", value)
	}
}

func toProtoUserStatus(value domain.UserStatus) (scientificmetadatav1.UserStatus, error) {
	switch value {
	case domain.UserStatusActive:
		return scientificmetadatav1.UserStatus_USER_STATUS_ACTIVE, nil
	case domain.UserStatusBlocked:
		return scientificmetadatav1.UserStatus_USER_STATUS_BLOCKED, nil
	default:
		return 0, fmt.Errorf("unknown user status: %q", value)
	}
}

func toProtoGlobalRole(value domain.GlobalRole) (scientificmetadatav1.GlobalRole, error) {
	switch value {
	case domain.GlobalRoleAdmin:
		return scientificmetadatav1.GlobalRole_GLOBAL_ROLE_ADMIN, nil
	default:
		return 0, fmt.Errorf("unknown global role: %q", value)
	}
}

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
		return 0, fmt.Errorf("unknown global permission: %q", value)
	}
}

func toDomainGlobalPermission(value scientificmetadatav1.GlobalPermission) (domain.GlobalPermission, error) {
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
		return "", apperror.Default(apperror.CodeValidationFailed)
	}
}

func toDomainGlobalRole(value scientificmetadatav1.GlobalRole) (domain.GlobalRole, error) {
	switch value {
	case scientificmetadatav1.GlobalRole_GLOBAL_ROLE_ADMIN:
		return domain.GlobalRoleAdmin, nil
	default:
		return "", apperror.Default(apperror.CodeValidationFailed)
	}
}

func mapSliceErr[T, K any](values []T, f func(T) (K, error)) ([]K, error) {
	if values == nil {
		return nil, nil
	}
	result := make([]K, len(values))
	for i, value := range values {
		mapped, err := f(value)
		if err != nil {
			return nil, err
		}
		result[i] = mapped
	}
	return result, nil
}

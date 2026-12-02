// Package clients provides outbound service clients for the orchestrator.
package clients

import (
	"context"
	"fmt"
	"log/slog"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

// TODO: clean up this package, create a sub package scientificmetadata and in there split the grpc functions into logical files

type ScientificMetadata struct {
	resolveSyncedOrganizations bool

	log             *slog.Logger
	authorization   scientificmetadatav1.AuthorizationServiceClient
	users           scientificmetadatav1.UserServiceClient
	groups          scientificmetadatav1.GroupServiceClient
	concepts        scientificmetadatav1.ConceptServiceClient
	categories      scientificmetadatav1.CategoryServiceClient
	contactPoints   scientificmetadatav1.ContactPointServiceClient
	organizations   scientificmetadatav1.OrganizationServiceClient
	metadataSync    scientificmetadatav1.MetadataSyncServiceClient
	access          scientificmetadatav1.GroupAccessServiceClient
	resources       scientificmetadatav1.ResourceServiceClient
	discovery       scientificmetadatav1.DiscoveryServiceClient
	import_         scientificmetadatav1.ImportServiceClient
	identity        scientificmetadatav1.IdentityServiceClient
	notifications   scientificmetadatav1.NotificationServiceClient
	contactRequests scientificmetadatav1.ContactRequestServiceClient
}

type NotificationDispatcher interface {
	Dispatch(context.Context, []domain.Notification)
}

const actorMetadataKey = "x-epos-user-id"

func NewScientificMetadata(log *slog.Logger, baseURL string, dispatcher NotificationDispatcher, resolveSyncedOrganizations bool) (*ScientificMetadata, error) {
	conn, err := grpc.NewClient(
		baseURL,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
		// intercept every response, if there are any notifications, dispatch them
		grpc.WithUnaryInterceptor(notificationInterceptor(log, dispatcher)),
	)
	if err != nil {
		return nil, fmt.Errorf("create scientific-metadata gRPC client: %w", err)
	}

	client := &ScientificMetadata{
		resolveSyncedOrganizations: resolveSyncedOrganizations,

		log:             log,
		authorization:   scientificmetadatav1.NewAuthorizationServiceClient(conn),
		users:           scientificmetadatav1.NewUserServiceClient(conn),
		groups:          scientificmetadatav1.NewGroupServiceClient(conn),
		concepts:        scientificmetadatav1.NewConceptServiceClient(conn),
		categories:      scientificmetadatav1.NewCategoryServiceClient(conn),
		contactPoints:   scientificmetadatav1.NewContactPointServiceClient(conn),
		organizations:   scientificmetadatav1.NewOrganizationServiceClient(conn),
		metadataSync:    scientificmetadatav1.NewMetadataSyncServiceClient(conn),
		access:          scientificmetadatav1.NewGroupAccessServiceClient(conn),
		resources:       scientificmetadatav1.NewResourceServiceClient(conn),
		discovery:       scientificmetadatav1.NewDiscoveryServiceClient(conn),
		import_:         scientificmetadatav1.NewImportServiceClient(conn),
		identity:        scientificmetadatav1.NewIdentityServiceClient(conn),
		notifications:   scientificmetadatav1.NewNotificationServiceClient(conn),
		contactRequests: scientificmetadatav1.NewContactRequestServiceClient(conn),
	}

	return client, nil
}

func (c *ScientificMetadata) wrapError(ctx context.Context, operation string, err error) error {
	return wrapRPCError(c.log, ctx, "scientific-metadata", operation, err)
}

func (c *ScientificMetadata) ListGroups(ctx context.Context, request *scientificmetadatav1.ListGroupsRequest) (*scientificmetadatav1.ListGroupsResponse, error) {
	response, err := c.groups.ListGroups(ctx, request)
	if err != nil {
		return nil, c.wrapError(ctx, "list scientific-metadata groups", err)
	}

	return response, nil
}

func (c *ScientificMetadata) ListPermissions(ctx context.Context) (*scientificmetadatav1.ListPermissionsResponse, error) {
	response, err := c.authorization.ListPermissions(ctx, &scientificmetadatav1.ListPermissionsRequest{})
	if err != nil {
		return nil, c.wrapError(ctx, "list scientific-metadata permissions", err)
	}

	return response, nil
}

func (c *ScientificMetadata) ListUsers(ctx context.Context, actorID string) (*scientificmetadatav1.ListUsersResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	users, err := c.users.ListUsers(ctx, &scientificmetadatav1.ListUsersRequest{})
	if err != nil {
		return nil, c.wrapError(ctx, "list scientific-metadata users", err)
	}

	return users, nil
}

func (c *ScientificMetadata) GetGroup(ctx context.Context, request *scientificmetadatav1.GetGroupRequest) (*scientificmetadatav1.GetGroupResponse, error) {
	response, err := c.groups.GetGroup(ctx, request)
	if err != nil {
		return nil, c.wrapError(ctx, "get scientific-metadata group", err)
	}

	if response == nil || response.Group == nil {
		return nil, fmt.Errorf("decode scientific-metadata group: response is empty")
	}

	return response, nil
}

func (c *ScientificMetadata) WithdrawMembershipRequest(ctx context.Context, groupID, actorID string) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	_, err := c.access.WithdrawMembership(ctx, &scientificmetadatav1.WithdrawMembershipRequest{
		GroupId: groupID,
	})
	if err != nil {
		return c.wrapError(ctx, "withdraw membership", err)
	}
	return nil
}

func (c *ScientificMetadata) RequestMembership(ctx context.Context, groupID, actorID string, roles []scientificmetadatav1.GroupRole) (*scientificmetadatav1.RequestMembershipResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)

	response, err := c.access.RequestMembership(ctx, &scientificmetadatav1.RequestMembershipRequest{
		GroupId: groupID,
		Roles:   roles,
	})
	if err != nil {
		return nil, c.wrapError(ctx, "request membership", err)
	}

	return response, nil
}

func (c *ScientificMetadata) DecideMembership(ctx context.Context, groupID, userID string, decision scientificmetadatav1.Decision, actorID string) (*scientificmetadatav1.DecideMembershipResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)

	response, err := c.access.DecideMembership(ctx, &scientificmetadatav1.DecideMembershipRequest{
		GroupId:  groupID,
		UserId:   userID,
		Decision: decision,
	})
	if err != nil {
		return nil, c.wrapError(ctx, "decide membership", err)
	}

	return response, nil
}

func (c *ScientificMetadata) RevokeMembership(ctx context.Context, groupID, userID, actorID string) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	_, err := c.access.RevokeMembership(ctx, &scientificmetadatav1.RevokeMembershipRequest{
		GroupId: groupID,
		UserId:  userID,
	})
	if err != nil {
		return c.wrapError(ctx, "revoke membership", err)
	}
	return nil
}

func (c *ScientificMetadata) RequestRole(ctx context.Context, groupID string, role scientificmetadatav1.GroupRole, actorID string) (*scientificmetadatav1.RequestRoleResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.access.RequestRole(ctx, &scientificmetadatav1.RequestRoleRequest{
		GroupId: groupID,
		Role:    role,
	})
	if err != nil {
		return nil, c.wrapError(ctx, "request role", err)
	}
	return response, nil
}

func (c *ScientificMetadata) DecideRoleRequest(ctx context.Context, groupID, requestID string, decision scientificmetadatav1.Decision, actorID string) (*scientificmetadatav1.DecideRoleRequestResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.access.DecideRoleRequest(ctx, &scientificmetadatav1.DecideRoleRequestRequest{
		GroupId:   groupID,
		RequestId: requestID,
		Decision:  decision,
	})
	if err != nil {
		return nil, c.wrapError(ctx, "decide role request", err)
	}
	return response, nil
}

func (c *ScientificMetadata) WithdrawRoleRequest(ctx context.Context, groupID, requestID, actorID string) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	_, err := c.access.WithdrawRoleRequest(ctx, &scientificmetadatav1.WithdrawRoleRequestRequest{
		GroupId:   groupID,
		RequestId: requestID,
	})
	if err != nil {
		return c.wrapError(ctx, "withdraw role request", err)
	}
	return nil
}

func (c *ScientificMetadata) AssignGroupRole(ctx context.Context, groupID, userID string, role scientificmetadatav1.GroupRole, actorID string) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	_, err := c.access.AssignRole(ctx, &scientificmetadatav1.AssignRoleRequest{
		GroupId: groupID,
		UserId:  userID,
		Role:    role,
	})
	if err != nil {
		return c.wrapError(ctx, "assign role", err)
	}
	return nil
}

func (c *ScientificMetadata) RemoveGroupRole(ctx context.Context, groupID, userID string, role scientificmetadatav1.GroupRole, actorID string) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	_, err := c.access.RemoveRole(ctx, &scientificmetadatav1.RemoveRoleRequest{
		GroupId: groupID,
		UserId:  userID,
		Role:    role,
	})
	if err != nil {
		return c.wrapError(ctx, "remove role", err)
	}
	return nil
}

func (c *ScientificMetadata) GrantGroupPermission(ctx context.Context, groupID, userID string, permission domain.GroupPermission, actorID string) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	permissionValue, err := toProtoGroupPermission(permission)
	if err != nil {
		return err
	}
	_, err = c.access.GrantPermission(ctx, &scientificmetadatav1.GrantPermissionRequest{
		GroupId:    groupID,
		UserId:     userID,
		Permission: permissionValue,
	})
	if err != nil {
		return c.wrapError(ctx, "grant permission", err)
	}
	return nil
}

func (c *ScientificMetadata) RevokeGroupPermission(ctx context.Context, groupID, userID string, permission domain.GroupPermission, actorID string) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	permissionValue, err := toProtoGroupPermission(permission)
	if err != nil {
		return err
	}
	_, err = c.access.RevokePermission(ctx, &scientificmetadatav1.RevokePermissionRequest{
		GroupId:    groupID,
		UserId:     userID,
		Permission: permissionValue,
	})
	if err != nil {
		return c.wrapError(ctx, "revoke permission", err)
	}
	return nil
}

func (c *ScientificMetadata) RevokeGlobalPermission(ctx context.Context, actorID, userID string, permission domain.GlobalPermission) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	permissionValue, err := toProtoGlobalPermission(permission)
	if err != nil {
		return err
	}
	_, err = c.users.RevokeGlobalPermission(ctx, &scientificmetadatav1.RevokeGlobalPermissionRequest{
		UserId:     userID,
		Permission: permissionValue,
	})
	if err != nil {
		return c.wrapError(ctx, "revoke scientific-metadata global permission", err)
	}
	return nil
}

func (c *ScientificMetadata) GrantGlobalPermission(ctx context.Context, actorID, userID string, permission domain.GlobalPermission) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	permissionValue, err := toProtoGlobalPermission(permission)
	if err != nil {
		return err
	}
	_, err = c.users.GrantGlobalPermission(ctx, &scientificmetadatav1.GrantGlobalPermissionRequest{
		UserId:     userID,
		Permission: permissionValue,
	})
	if err != nil {
		return c.wrapError(ctx, "grant scientific-metadata global permission", err)
	}
	return nil
}

func (c *ScientificMetadata) AssignGlobalRole(ctx context.Context, actorID, userID string, role scientificmetadatav1.GlobalRole) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	_, err := c.users.AssignGlobalRole(ctx, &scientificmetadatav1.AssignGlobalRoleRequest{
		UserId: userID,
		Role:   role,
	})
	if err != nil {
		return c.wrapError(ctx, "assign scientific-metadata global role", err)
	}
	return nil
}

func (c *ScientificMetadata) RemoveGlobalRole(ctx context.Context, actorID, userID string, role scientificmetadatav1.GlobalRole) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	_, err := c.users.RemoveGlobalRole(ctx, &scientificmetadatav1.RemoveGlobalRoleRequest{
		UserId: userID,
		Role:   role,
	})
	if err != nil {
		return c.wrapError(ctx, "remove scientific-metadata global role", err)
	}
	return nil
}

func (c *ScientificMetadata) BlockUser(ctx context.Context, actorID, userID, reason string) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	_, err := c.users.BlockUser(ctx, &scientificmetadatav1.BlockUserRequest{
		UserId: userID,
		Reason: reason,
	})
	if err != nil {
		return c.wrapError(ctx, "block scientific-metadata user", err)
	}
	return nil
}

func (c *ScientificMetadata) UnblockUser(ctx context.Context, actorID, userID string) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	_, err := c.users.UnblockUser(ctx, &scientificmetadatav1.UnblockUserRequest{
		UserId: userID,
	})
	if err != nil {
		return c.wrapError(ctx, "unblock scientific-metadata user", err)
	}
	return nil
}

func (c *ScientificMetadata) ImportTurtle(ctx context.Context, actorID string, data []byte) (*scientificmetadatav1.ImportTurtleResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.import_.ImportTurtle(ctx, &scientificmetadatav1.ImportTurtleRequest{
		Turtle:                     data,
		ResolveSyncedOrganizations: c.resolveSyncedOrganizations,
	})
	if err != nil {
		return nil, c.wrapError(ctx, "import scientific-metadata Turtle", err)
	}
	return response, nil
}

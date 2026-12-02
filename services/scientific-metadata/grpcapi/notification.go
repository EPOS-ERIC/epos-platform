package grpcapi

import (
	"context"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/domain"
	notificationservice "github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/notifications"
	"github.com/google/uuid"
)

type NotificationServer struct {
	scientificmetadatav1.UnimplementedNotificationServiceServer
	notifications *notificationservice.Service
}

func NewNotification(service *notificationservice.Service) *NotificationServer {
	return &NotificationServer{notifications: service}
}

func (s *NotificationServer) ListNotificationTopics(ctx context.Context, _ *scientificmetadatav1.ListNotificationTopicsRequest) (*scientificmetadatav1.ListNotificationTopicsResponse, error) {
	topics, err := s.notifications.ListTopics(ctx)
	if err != nil {
		return nil, err
	}
	values, err := mapSliceErr(topics, toProtoNotificationTopic)
	if err != nil {
		return nil, err
	}
	return &scientificmetadatav1.ListNotificationTopicsResponse{Topics: values}, nil
}

func (s *NotificationServer) ListNotificationSubscriptions(ctx context.Context, request *scientificmetadatav1.ListNotificationSubscriptionsRequest) (*scientificmetadatav1.ListNotificationSubscriptionsResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if request.GetUserId() == "" {
		return nil, apperror.New(apperror.CodeValidationFailed, "user id is required")
	}
	subscriptions, err := s.notifications.ListSubscriptions(ctx, actor, request.GetUserId())
	if err != nil {
		return nil, err
	}
	values, err := mapSliceErr(subscriptions, toProtoNotificationSubscription)
	if err != nil {
		return nil, err
	}
	return &scientificmetadatav1.ListNotificationSubscriptionsResponse{Subscriptions: values}, nil
}

func (s *NotificationServer) SubscribeNotification(ctx context.Context, request *scientificmetadatav1.SubscribeNotificationRequest) (*scientificmetadatav1.SubscribeNotificationResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}
	groupID, err := optionalNotificationGroupID(request.GetGroupId())
	if err != nil {
		return nil, err
	}
	if request.GetUserId() == "" {
		return nil, apperror.New(apperror.CodeValidationFailed, "user id is required")
	}
	topicKey, err := toDomainNotificationTopicKey(request.GetTopicKey())
	if err != nil {
		return nil, err
	}
	subscription, err := s.notifications.Subscribe(ctx, actor, request.GetUserId(), groupID, topicKey, toDomainNotificationChannel(request.GetChannel()))
	if err != nil {
		return nil, err
	}
	value, err := toProtoNotificationSubscription(subscription)
	if err != nil {
		return nil, err
	}
	return &scientificmetadatav1.SubscribeNotificationResponse{Subscription: value}, nil
}

func (s *NotificationServer) UnsubscribeNotification(ctx context.Context, request *scientificmetadatav1.UnsubscribeNotificationRequest) (*scientificmetadatav1.UnsubscribeNotificationResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}
	groupID, err := optionalNotificationGroupID(request.GetGroupId())
	if err != nil {
		return nil, err
	}
	if request.GetUserId() == "" {
		return nil, apperror.New(apperror.CodeValidationFailed, "user id is required")
	}
	topicKey, err := toDomainNotificationTopicKey(request.GetTopicKey())
	if err != nil {
		return nil, err
	}
	if err := s.notifications.Unsubscribe(ctx, actor, request.GetUserId(), groupID, topicKey, toDomainNotificationChannel(request.GetChannel())); err != nil {
		return nil, err
	}
	return &scientificmetadatav1.UnsubscribeNotificationResponse{}, nil
}

func toProtoNotificationTopic(value domain.NotificationTopic) (*scientificmetadatav1.NotificationTopic, error) {
	scope, err := toProtoNotificationScope(value.Scope)
	if err != nil {
		return nil, err
	}
	key, err := toProtoNotificationTopicKey(value.Key)
	if err != nil {
		return nil, err
	}
	return &scientificmetadatav1.NotificationTopic{
		Key:                 key,
		Label:               value.Label,
		Description:         value.Description,
		Scope:               scope,
		RequiredPermissions: value.RequiredPermissions,
	}, nil
}

func toProtoNotificationSubscription(value domain.NotificationSubscription) (*scientificmetadatav1.NotificationSubscription, error) {
	channel, err := toProtoNotificationChannel(value.Channel)
	if err != nil {
		return nil, err
	}
	topicKey, err := toProtoNotificationTopicKey(value.TopicKey)
	if err != nil {
		return nil, err
	}
	result := &scientificmetadatav1.NotificationSubscription{
		UserId:   value.UserID,
		TopicKey: topicKey,
		Channel:  channel,
	}
	if value.GroupID != nil {
		result.GroupId = value.GroupID.String()
	}
	return result, nil
}

func toProtoNotificationScope(value domain.NotificationScope) (scientificmetadatav1.NotificationScope, error) {
	switch value {
	case domain.NotificationScopeDirect:
		return scientificmetadatav1.NotificationScope_NOTIFICATION_SCOPE_DIRECT, nil
	case domain.NotificationScopeGroup:
		return scientificmetadatav1.NotificationScope_NOTIFICATION_SCOPE_GROUP, nil
	case domain.NotificationScopeGlobal:
		return scientificmetadatav1.NotificationScope_NOTIFICATION_SCOPE_GLOBAL, nil
	default:
		return 0, apperror.Default(apperror.CodeInternal)
	}
}

func toDomainNotificationChannel(value scientificmetadatav1.NotificationChannel) domain.NotificationChannel {
	if value == scientificmetadatav1.NotificationChannel_NOTIFICATION_CHANNEL_EMAIL {
		return domain.NotificationChannelEmail
	}
	return ""
}

func toDomainNotificationTopicKey(value scientificmetadatav1.NotificationTopicKey) (domain.NotificationTopicKey, error) {
	switch value {
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GROUP_MEMBERSHIP_REQUESTED:
		return domain.NotificationTopicGroupMembershipRequested, nil
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_MEMBERSHIP_REQUESTED:
		return domain.NotificationTopicGlobalMembershipRequested, nil
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GROUP_ROLE_REQUEST_REQUESTED:
		return domain.NotificationTopicGroupRoleRequestRequested, nil
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_ROLE_REQUEST_REQUESTED:
		return domain.NotificationTopicGlobalRoleRequestRequested, nil
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GROUP_RESOURCE_SUBMITTED:
		return domain.NotificationTopicGroupResourceSubmitted, nil
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GROUP_RESOURCE_PUBLISHED:
		return domain.NotificationTopicGroupResourcePublished, nil
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_RESOURCE_SUBMITTED:
		return domain.NotificationTopicGlobalResourceSubmitted, nil
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_RESOURCE_PUBLISHED:
		return domain.NotificationTopicGlobalResourcePublished, nil
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_CONVERSION_REQUESTED:
		return domain.NotificationTopicGlobalConversionRequested, nil
	default:
		return "", apperror.New(apperror.CodeValidationFailed, "invalid notification topic key")
	}
}

func toProtoNotificationTopicKey(value domain.NotificationTopicKey) (scientificmetadatav1.NotificationTopicKey, error) {
	switch value {
	case domain.NotificationTopicGroupMembershipRequested:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GROUP_MEMBERSHIP_REQUESTED, nil
	case domain.NotificationTopicGlobalMembershipRequested:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_MEMBERSHIP_REQUESTED, nil
	case domain.NotificationTopicGroupRoleRequestRequested:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GROUP_ROLE_REQUEST_REQUESTED, nil
	case domain.NotificationTopicGlobalRoleRequestRequested:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_ROLE_REQUEST_REQUESTED, nil
	case domain.NotificationTopicGroupResourceSubmitted:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GROUP_RESOURCE_SUBMITTED, nil
	case domain.NotificationTopicGroupResourcePublished:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GROUP_RESOURCE_PUBLISHED, nil
	case domain.NotificationTopicGlobalResourceSubmitted:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_RESOURCE_SUBMITTED, nil
	case domain.NotificationTopicGlobalResourcePublished:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_RESOURCE_PUBLISHED, nil
	case domain.NotificationTopicGlobalConversionRequested:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_CONVERSION_REQUESTED, nil
	case domain.NotificationTopicDirectMembershipAccepted,
		domain.NotificationTopicDirectMembershipRejected,
		domain.NotificationTopicDirectRoleRequestAccepted,
		domain.NotificationTopicDirectRoleRequestRejected,
		domain.NotificationTopicDirectRoleAssigned,
		domain.NotificationTopicDirectPermissionAssigned,
		domain.NotificationTopicDirectResourcePublished,
		domain.NotificationTopicDirectResourceRejected,
		domain.NotificationTopicDirectResourceUnpublished:
		return 0, apperror.Default(apperror.CodeInternal)
	default:
		return 0, apperror.Default(apperror.CodeInternal)
	}
}

func optionalNotificationGroupID(value string) (*uuid.UUID, error) {
	if value == "" {
		return nil, nil
	}
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return nil, apperror.New(apperror.CodeValidationFailed, "invalid group id")
	}
	return &id, nil
}

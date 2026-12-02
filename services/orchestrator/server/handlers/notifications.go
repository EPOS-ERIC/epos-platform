package handlers

import (
	"context"
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
)

func (h *ogenHandler) ListNotificationTopics(ctx context.Context) ([]orchestratorapi.NotificationTopic, error) {
	response, err := h.scientificMetadataClient.ListNotificationTopics(ctx)
	if err != nil {
		return nil, fmt.Errorf("list notification topics: %w", err)
	}
	if response == nil {
		return nil, fmt.Errorf("list notification topics: response is empty")
	}
	result := make([]orchestratorapi.NotificationTopic, len(response.GetTopics()))
	for i, topic := range response.GetTopics() {
		result[i], err = fromProtoNotificationTopic(topic)
		if err != nil {
			return nil, fmt.Errorf("map notification topic at index %d: %w", i, err)
		}
	}
	return result, nil
}

func (h *ogenHandler) ListUserNotificationSubscriptions(ctx context.Context, params orchestratorapi.ListUserNotificationSubscriptionsParams) ([]orchestratorapi.NotificationSubscription, error) {
	actor, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	target := notificationUserID(params.UserId, actor)
	response, err := h.scientificMetadataClient.ListNotificationSubscriptions(ctx, target, actor)
	if err != nil {
		return nil, fmt.Errorf("list notification subscriptions: %w", err)
	}
	if response == nil {
		return nil, fmt.Errorf("list notification subscriptions: response is empty")
	}
	result := make([]orchestratorapi.NotificationSubscription, len(response.GetSubscriptions()))
	for i, subscription := range response.GetSubscriptions() {
		result[i], err = fromProtoNotificationSubscription(subscription)
		if err != nil {
			return nil, fmt.Errorf("map notification subscription at index %d: %w", i, err)
		}
	}
	return result, nil
}

func (h *ogenHandler) SubscribeUserNotification(ctx context.Context, params orchestratorapi.SubscribeUserNotificationParams) error {
	actor, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	topicKey, err := toProtoGlobalNotificationTopicKey(params.TopicKey)
	if err != nil {
		return fmt.Errorf("map global notification topic: %w", err)
	}
	if err := h.scientificMetadataClient.SubscribeNotification(ctx, notificationUserID(params.UserId, actor), "", topicKey, actor); err != nil {
		return fmt.Errorf("subscribe notification: %w", err)
	}
	return nil
}

func (h *ogenHandler) UnsubscribeUserNotification(ctx context.Context, params orchestratorapi.UnsubscribeUserNotificationParams) error {
	actor, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	topicKey, err := toProtoGlobalNotificationTopicKey(params.TopicKey)
	if err != nil {
		return fmt.Errorf("map global notification topic: %w", err)
	}
	if err := h.scientificMetadataClient.UnsubscribeNotification(ctx, notificationUserID(params.UserId, actor), "", topicKey, actor); err != nil {
		return fmt.Errorf("unsubscribe notification: %w", err)
	}
	return nil
}

func (h *ogenHandler) SubscribeGroupUserNotification(ctx context.Context, params orchestratorapi.SubscribeGroupUserNotificationParams) error {
	actor, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	topicKey, err := toProtoGroupNotificationTopicKey(params.TopicKey)
	if err != nil {
		return fmt.Errorf("map group notification topic: %w", err)
	}
	if err := h.scientificMetadataClient.SubscribeNotification(ctx, notificationUserID(params.UserId, actor), params.GroupId.String(), topicKey, actor); err != nil {
		return fmt.Errorf("subscribe group notification: %w", err)
	}
	return nil
}

func (h *ogenHandler) UnsubscribeGroupUserNotification(ctx context.Context, params orchestratorapi.UnsubscribeGroupUserNotificationParams) error {
	actor, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	topicKey, err := toProtoGroupNotificationTopicKey(params.TopicKey)
	if err != nil {
		return fmt.Errorf("map group notification topic: %w", err)
	}
	if err := h.scientificMetadataClient.UnsubscribeNotification(ctx, notificationUserID(params.UserId, actor), params.GroupId.String(), topicKey, actor); err != nil {
		return fmt.Errorf("unsubscribe group notification: %w", err)
	}
	return nil
}

func notificationUserID(value, actor string) string {
	if value == "self" {
		return actor
	}
	return value
}

func toProtoGlobalNotificationTopicKey(value orchestratorapi.GlobalNotificationTopicKey) (scientificmetadatav1.NotificationTopicKey, error) {
	switch value {
	case orchestratorapi.GlobalNotificationTopicKeyGlobalMembershipRequested:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_MEMBERSHIP_REQUESTED, nil
	case orchestratorapi.GlobalNotificationTopicKeyGlobalRoleRequestRequested:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_ROLE_REQUEST_REQUESTED, nil
	case orchestratorapi.GlobalNotificationTopicKeyGlobalResourceSubmitted:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_RESOURCE_SUBMITTED, nil
	case orchestratorapi.GlobalNotificationTopicKeyGlobalResourcePublished:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_RESOURCE_PUBLISHED, nil
	case orchestratorapi.GlobalNotificationTopicKeyGlobalConversionRequested:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_CONVERSION_REQUESTED, nil
	default:
		return 0, fmt.Errorf("unknown global notification topic key: %q", value)
	}
}

func toProtoGroupNotificationTopicKey(value orchestratorapi.GroupNotificationTopicKey) (scientificmetadatav1.NotificationTopicKey, error) {
	switch value {
	case orchestratorapi.GroupNotificationTopicKeyGroupMembershipRequested:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GROUP_MEMBERSHIP_REQUESTED, nil
	case orchestratorapi.GroupNotificationTopicKeyGroupRoleRequestRequested:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GROUP_ROLE_REQUEST_REQUESTED, nil
	case orchestratorapi.GroupNotificationTopicKeyGroupResourceSubmitted:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GROUP_RESOURCE_SUBMITTED, nil
	case orchestratorapi.GroupNotificationTopicKeyGroupResourcePublished:
		return scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GROUP_RESOURCE_PUBLISHED, nil
	default:
		return 0, fmt.Errorf("unknown group notification topic key: %q", value)
	}
}

func fromProtoNotificationTopicKey(value scientificmetadatav1.NotificationTopicKey) (orchestratorapi.NotificationTopicKey, error) {
	switch value {
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GROUP_MEMBERSHIP_REQUESTED:
		return orchestratorapi.NotificationTopicKeyGroupMembershipRequested, nil
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_MEMBERSHIP_REQUESTED:
		return orchestratorapi.NotificationTopicKeyGlobalMembershipRequested, nil
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GROUP_ROLE_REQUEST_REQUESTED:
		return orchestratorapi.NotificationTopicKeyGroupRoleRequestRequested, nil
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_ROLE_REQUEST_REQUESTED:
		return orchestratorapi.NotificationTopicKeyGlobalRoleRequestRequested, nil
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GROUP_RESOURCE_SUBMITTED:
		return orchestratorapi.NotificationTopicKeyGroupResourceSubmitted, nil
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GROUP_RESOURCE_PUBLISHED:
		return orchestratorapi.NotificationTopicKeyGroupResourcePublished, nil
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_RESOURCE_SUBMITTED:
		return orchestratorapi.NotificationTopicKeyGlobalResourceSubmitted, nil
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_RESOURCE_PUBLISHED:
		return orchestratorapi.NotificationTopicKeyGlobalResourcePublished, nil
	case scientificmetadatav1.NotificationTopicKey_NOTIFICATION_TOPIC_KEY_GLOBAL_CONVERSION_REQUESTED:
		return orchestratorapi.NotificationTopicKeyGlobalConversionRequested, nil
	default:
		return "", fmt.Errorf("scientific-metadata returned unknown notification topic key %s", value.String())
	}
}

func fromProtoNotificationTopic(value *scientificmetadatav1.NotificationTopic) (orchestratorapi.NotificationTopic, error) {
	if value == nil {
		return orchestratorapi.NotificationTopic{}, fmt.Errorf("decode notification topic: response contains nil topic")
	}
	scope, err := fromProtoNotificationScope(value.GetScope())
	if err != nil {
		return orchestratorapi.NotificationTopic{}, err
	}
	key, err := fromProtoNotificationTopicKey(value.GetKey())
	if err != nil {
		return orchestratorapi.NotificationTopic{}, fmt.Errorf("decode notification topic key: %w", err)
	}
	return orchestratorapi.NotificationTopic{
		Key:                 key,
		Label:               value.GetLabel(),
		Description:         value.GetDescription(),
		Scope:               scope,
		RequiredPermissions: value.GetRequiredPermissions(),
	}, nil
}

func fromProtoNotificationSubscription(value *scientificmetadatav1.NotificationSubscription) (orchestratorapi.NotificationSubscription, error) {
	if value == nil {
		return orchestratorapi.NotificationSubscription{}, fmt.Errorf("decode notification subscription: response contains nil subscription")
	}
	channel, err := fromProtoNotificationChannel(value.GetChannel())
	if err != nil {
		return orchestratorapi.NotificationSubscription{}, err
	}
	topicKey, err := fromProtoNotificationTopicKey(value.GetTopicKey())
	if err != nil {
		return orchestratorapi.NotificationSubscription{}, fmt.Errorf("decode notification subscription topic key: %w", err)
	}
	result := orchestratorapi.NotificationSubscription{
		UserID:   value.GetUserId(),
		TopicKey: topicKey,
		Channel:  channel,
	}
	if value.GetGroupId() != "" {
		groupID, err := parseUUID("notification.group_id", value.GetGroupId())
		if err != nil {
			return orchestratorapi.NotificationSubscription{}, err
		}
		result.GroupID = orchestratorapi.NewOptUUID(groupID)
	}
	return result, nil
}

func fromProtoNotificationScope(value scientificmetadatav1.NotificationScope) (orchestratorapi.NotificationScope, error) {
	switch value {
	case scientificmetadatav1.NotificationScope_NOTIFICATION_SCOPE_GROUP:
		return orchestratorapi.NotificationScopeGROUP, nil
	case scientificmetadatav1.NotificationScope_NOTIFICATION_SCOPE_GLOBAL:
		return orchestratorapi.NotificationScopeGLOBAL, nil
	case scientificmetadatav1.NotificationScope_NOTIFICATION_SCOPE_DIRECT:
	default:
	}
	return "", fmt.Errorf("unsupported notification scope: %v", value)
}

func fromProtoNotificationChannel(value scientificmetadatav1.NotificationChannel) (orchestratorapi.NotificationChannel, error) {
	if value == scientificmetadatav1.NotificationChannel_NOTIFICATION_CHANNEL_EMAIL {
		return orchestratorapi.NotificationChannelEMAIL, nil
	}
	return "", fmt.Errorf("scientific-metadata returned unknown notification channel: %v", value)
}

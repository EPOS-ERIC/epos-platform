package clients

import (
	"context"
	"fmt"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	"google.golang.org/grpc/metadata"
)

func (c *ScientificMetadata) ListNotificationTopics(ctx context.Context) (*scientificmetadatav1.ListNotificationTopicsResponse, error) {
	response, err := c.notifications.ListNotificationTopics(ctx, &scientificmetadatav1.ListNotificationTopicsRequest{})
	if err != nil {
		return nil, c.wrapError(ctx, "list notification topics", err)
	}
	return response, nil
}

func (c *ScientificMetadata) ListNotificationSubscriptions(ctx context.Context, userID, actorID string) (*scientificmetadatav1.ListNotificationSubscriptionsResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.notifications.ListNotificationSubscriptions(ctx, &scientificmetadatav1.ListNotificationSubscriptionsRequest{UserId: userID})
	if err != nil {
		return nil, c.wrapError(ctx, "list notification subscriptions", err)
	}
	return response, nil
}

func (c *ScientificMetadata) SubscribeNotification(ctx context.Context, userID, groupID string, topicKey scientificmetadatav1.NotificationTopicKey, actorID string) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	_, err := c.notifications.SubscribeNotification(ctx, &scientificmetadatav1.SubscribeNotificationRequest{
		UserId:   userID,
		GroupId:  groupID,
		TopicKey: topicKey,
		Channel:  scientificmetadatav1.NotificationChannel_NOTIFICATION_CHANNEL_EMAIL,
	})
	if err != nil {
		return c.wrapError(ctx, "subscribe notification", err)
	}
	return nil
}

func (c *ScientificMetadata) UnsubscribeNotification(ctx context.Context, userID, groupID string, topicKey scientificmetadatav1.NotificationTopicKey, actorID string) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	_, err := c.notifications.UnsubscribeNotification(ctx, &scientificmetadatav1.UnsubscribeNotificationRequest{
		UserId:   userID,
		GroupId:  groupID,
		TopicKey: topicKey,
		Channel:  scientificmetadatav1.NotificationChannel_NOTIFICATION_CHANNEL_EMAIL,
	})
	if err != nil {
		return c.wrapError(ctx, "unsubscribe notification", err)
	}
	return nil
}

func fromProtoNotification(value *scientificmetadatav1.Notification) (domain.Notification, error) {
	if value == nil {
		return domain.Notification{}, fmt.Errorf("notification is nil")
	}

	eventKind := value.GetEventKind()
	switch eventKind {
	case scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_MEMBERSHIP_REQUESTED,
		scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_MEMBERSHIP_ACCEPTED,
		scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_MEMBERSHIP_REJECTED,
		scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_ROLE_REQUEST_REQUESTED,
		scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_ROLE_REQUEST_ACCEPTED,
		scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_ROLE_REQUEST_REJECTED,
		scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_ROLE_ASSIGNED,
		scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_PERMISSION_ASSIGNED,
		scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_RESOURCE_SUBMITTED,
		scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_RESOURCE_PUBLISHED,
		scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_RESOURCE_REJECTED,
		scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_RESOURCE_UNPUBLISHED,
		scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_CONVERSION_REQUESTED:
	default:
		return domain.Notification{}, fmt.Errorf("unsupported notification event kind: %q", eventKind)
	}

	if value.GetChannel() != scientificmetadatav1.NotificationChannel_NOTIFICATION_CHANNEL_EMAIL {
		return domain.Notification{}, fmt.Errorf("unsupported notification channel: %q", value.GetChannel())
	}
	if value.GetTargetEmail() == "" {
		return domain.Notification{}, fmt.Errorf("notification target email is empty")
	}
	if value.GetSubject() == "" {
		return domain.Notification{}, fmt.Errorf("notification subject is empty")
	}
	if value.GetBody() == "" {
		return domain.Notification{}, fmt.Errorf("notification body is empty")
	}

	return domain.Notification{
		EventKind:   eventKind.String(),
		Channel:     domain.NotificationChannelEmail,
		TargetEmail: value.GetTargetEmail(),
		Subject:     value.GetSubject(),
		Body:        value.GetBody(),
	}, nil
}

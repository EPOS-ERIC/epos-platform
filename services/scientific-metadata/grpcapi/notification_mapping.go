package grpcapi

import (
	"fmt"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/domain"
)

func toProtoNotification(value domain.Notification) (*scientificmetadatav1.Notification, error) {
	eventKind, err := toProtoNotificationEventKind(value.EventKind)
	if err != nil {
		return nil, err
	}

	channel, err := toProtoNotificationChannel(value.Channel)
	if err != nil {
		return nil, err
	}

	result := &scientificmetadatav1.Notification{
		EventKind:    eventKind,
		TargetUserId: value.TargetUserID,
		TargetEmail:  value.TargetEmail,
		Subject:      value.Subject,
		Body:         value.Body,
		Channel:      channel,
	}
	return result, nil
}

//nolint:dupl // Notification enum conversion intentionally uses explicit one-to-one mappings.
func toProtoNotificationEventKind(value domain.NotificationEventKind) (scientificmetadatav1.NotificationEventKind, error) {
	switch value {
	case domain.NotificationEventMembershipRequested:
		return scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_MEMBERSHIP_REQUESTED, nil
	case domain.NotificationEventMembershipAccepted:
		return scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_MEMBERSHIP_ACCEPTED, nil
	case domain.NotificationEventMembershipRejected:
		return scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_MEMBERSHIP_REJECTED, nil
	case domain.NotificationEventRoleRequested:
		return scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_ROLE_REQUEST_REQUESTED, nil
	case domain.NotificationEventRoleRequestAccepted:
		return scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_ROLE_REQUEST_ACCEPTED, nil
	case domain.NotificationEventRoleRequestRejected:
		return scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_ROLE_REQUEST_REJECTED, nil
	case domain.NotificationEventRoleAssigned:
		return scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_ROLE_ASSIGNED, nil
	case domain.NotificationEventPermissionAssigned:
		return scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_PERMISSION_ASSIGNED, nil
	case domain.NotificationEventResourceSubmitted:
		return scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_RESOURCE_SUBMITTED, nil
	case domain.NotificationEventResourcePublished:
		return scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_RESOURCE_PUBLISHED, nil
	case domain.NotificationEventResourceRejected:
		return scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_RESOURCE_REJECTED, nil
	case domain.NotificationEventResourceUnpublished:
		return scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_RESOURCE_UNPUBLISHED, nil
	case domain.NotificationEventConversionRequested:
		return scientificmetadatav1.NotificationEventKind_NOTIFICATION_EVENT_KIND_CONVERSION_REQUESTED, nil
	default:
		return 0, fmt.Errorf("unknown notification event kind: %q", value)
	}
}

func toProtoNotificationChannel(value domain.NotificationChannel) (scientificmetadatav1.NotificationChannel, error) {
	switch value {
	case domain.NotificationChannelEmail:
		return scientificmetadatav1.NotificationChannel_NOTIFICATION_CHANNEL_EMAIL, nil
	default:
		return 0, fmt.Errorf("unknown notification channel: %q", value)
	}
}

package models

import (
	"time"

	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// Notification is the content record — one per event, shared across all recipients.
// Payload carries routing intent for the frontend under the Action field.
//
// GORM tags are present on these domain models because notifications map 1:1 to their
// DB tables with no transformation needed (§13 of design.md).
type Notification struct {
	ID                 string              `json:"id" gorm:"primaryKey;column:id;type:uuid"`
	NotificationType   string              `json:"notificationType" gorm:"column:notification_type"`
	Title              string              `json:"title" gorm:"column:title"`
	Body               string              `json:"body" gorm:"column:body"`
	Payload            NotificationPayload `json:"payload" gorm:"column:payload;type:jsonb;serializer:json"`
	ImageURL           string              `json:"imageUrl,omitempty" gorm:"column:image_url"`
	TargetResourceID   string              `json:"targetResourceId,omitempty" gorm:"column:target_resource_id"`
	TargetResourceType string              `json:"targetResourceType,omitempty" gorm:"column:target_resource_type"`
	Voided             bool                `json:"voided" gorm:"column:voided"`
	CreatedAt          time.Time           `json:"createdAt" gorm:"column:created_at;autoCreateTime"`
}

func (Notification) TableName() string { return "notifications" }

// NotificationPayload is the jsonb payload column on notifications.
// Action is the only reserved key — all routing intent is expressed through NotificationAction.
type NotificationPayload struct {
	Action *NotificationAction `json:"action,omitempty"`
}

// NotificationAction describes a frontend navigation or other UI intent.
// Modules that need custom routing define their own typed helper functions
// returning *NotificationAction — see modules/<module>/messaging/notifications.go.
type NotificationAction struct {
	ActionType string         `json:"actionType"`
	Module     string         `json:"module"`
	Params     map[string]any `json:"params,omitempty"`
}

// NotificationTarget is the per-recipient fan-out record.
// PersonID covers both staff (with user accounts) and patients (who may not have one).
type NotificationTarget struct {
	ID             string     `json:"id" gorm:"primaryKey;column:id;type:uuid"`
	NotificationID string     `json:"notificationId" gorm:"column:notification_id"`
	PersonID       string     `json:"personId" gorm:"column:person_id"`
	IsRead         bool       `json:"isRead" gorm:"column:is_read"`
	ReadAt         *time.Time `json:"readAt,omitempty" gorm:"column:read_at"`
	CreatedAt      time.Time  `json:"createdAt" gorm:"column:created_at;autoCreateTime"`
	Voided         bool       `json:"voided" gorm:"column:voided"`
}

func (NotificationTarget) TableName() string { return "notification_targets" }

// NotificationDelivery records one dispatch attempt for a given channel.
// Channel, Provider, and Status are open-ended text — the vocabulary extends
// without schema migrations (e.g. adding a new SMS provider needs no ALTER TABLE).
type NotificationDelivery struct {
	ID                   string         `json:"id" gorm:"primaryKey;column:id;type:uuid"`
	NotificationTargetID string         `json:"notificationTargetId" gorm:"column:notification_target_id"`
	Channel              string         `json:"channel" gorm:"column:channel"`
	Provider             string         `json:"provider" gorm:"column:provider"`
	Status               string         `json:"status" gorm:"column:status"`
	SentAt               *time.Time     `json:"sentAt,omitempty" gorm:"column:sent_at"`
	DeliveredAt          *time.Time     `json:"deliveredAt,omitempty" gorm:"column:delivered_at"`
	FailedAt             *time.Time     `json:"failedAt,omitempty" gorm:"column:failed_at"`
	FailureReason        string         `json:"failureReason,omitempty" gorm:"column:failure_reason"`
	Payload              map[string]any `json:"payload" gorm:"column:payload;type:jsonb;serializer:json"`
	CreatedAt            time.Time      `json:"createdAt" gorm:"column:created_at;autoCreateTime"`
}

func (NotificationDelivery) TableName() string { return "notification_deliveries" }

// PushNotificationData stores an Expo push token for a single device session.
// One person may have many rows — one per device currently logged in.
type PushNotificationData struct {
	ID         string    `json:"id" gorm:"primaryKey;column:id;type:uuid"`
	PersonID   string    `json:"personId" gorm:"column:person_id"`
	PushToken  string    `json:"pushToken" gorm:"column:push_token"`
	DeviceID   string    `json:"deviceId,omitempty" gorm:"column:device_id"`
	DeviceName string    `json:"deviceName,omitempty" gorm:"column:device_name"`
	Provider   string    `json:"provider" gorm:"column:provider"`
	CreatedAt  time.Time `json:"createdAt" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt  time.Time `json:"updatedAt" gorm:"column:updated_at;autoUpdateTime"`
}

func (PushNotificationData) TableName() string { return "push_notification_data" }

// InboxItem is one notification as its recipient sees it — the shared
// notifications row joined to that person's own notification_targets row
// (read state is per recipient). ID is the target id, which is what
// mark-as-read addresses.
type InboxItem struct {
	ID                 string              `json:"id" gorm:"column:id"`
	NotificationID     string              `json:"notificationId" gorm:"column:notification_id"`
	NotificationType   string              `json:"notificationType" gorm:"column:notification_type"`
	Title              string              `json:"title" gorm:"column:title"`
	Body               string              `json:"body" gorm:"column:body"`
	Payload            NotificationPayload `json:"payload" gorm:"column:payload;serializer:json"`
	ImageURL           string              `json:"imageUrl,omitempty" gorm:"column:image_url"`
	TargetResourceID   string              `json:"targetResourceId,omitempty" gorm:"column:target_resource_id"`
	TargetResourceType string              `json:"targetResourceType,omitempty" gorm:"column:target_resource_type"`
	IsRead             bool                `json:"isRead" gorm:"column:is_read"`
	ReadAt             *time.Time          `json:"readAt,omitempty" gorm:"column:read_at"`
	CreatedAt          time.Time           `json:"createdAt" gorm:"column:created_at"`
}

var InboxSortOptions = []listquery.SortOption{
	{Field: "created_at", Type: listquery.FieldTypeDate, Label: "Received"},
}

var InboxFilterOptions = []listquery.FilterOption{
	{Field: "unread", Type: listquery.FieldTypeBool, Label: "Unread only"},
	{Field: "type", Type: listquery.FieldTypeString, Label: "Notification type"},
}

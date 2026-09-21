package messaging

import "github.com/tabibumrs/tabibu-server/modules/notifications/models"

// Recipient identifies one person who should receive the notification.
// Email and Phone are provided by the publishing module from its own domain data.
// Push tokens are resolved internally by the notifications module from push_notification_data.
type Recipient struct {
	PersonID string `json:"person_id"`
	Email    string `json:"email,omitempty"`
	Phone    string `json:"phone,omitempty"`
}

// NotificationRequest is the payload published on TopicNotificationRequest.
// Any module that needs a persistent, tracked notification publishes this event.
// Channels controls which transports are attempted: "push", "email", "sms".
type NotificationRequest struct {
	Type               string                     `json:"type"`
	Title              string                     `json:"title"`
	Body               string                     `json:"body"`
	Payload            models.NotificationPayload `json:"payload"`
	ImageURL           string                     `json:"image_url,omitempty"`
	TargetResourceID   string                     `json:"target_resource_id,omitempty"`
	TargetResourceType string                     `json:"target_resource_type,omitempty"`
	Recipients         []Recipient                `json:"recipients"`
	Channels           []string                   `json:"channels"`
}

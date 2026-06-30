package messaging

const (
	// TopicNotificationRequest is published by any module that needs to create a
	// persistent, tracked notification. Transient notifications (OTPs, welcome emails)
	// bypass this topic and call notify.*Sender directly.
	TopicNotificationRequest = "notifications.send"

	// GroupNotificationHandler is the consumer group for the notifications module's
	// own subscription to TopicNotificationRequest.
	GroupNotificationHandler = "notifications-handler"
)

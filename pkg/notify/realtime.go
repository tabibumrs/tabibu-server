package notify

import "context"

// ActionPayload is the wire-format twin of
// modules/notifications/models.NotificationAction — deliberately redefined
// here rather than imported (pkg/ must not depend up into modules/, §3/§4 of
// design.md). Lives at this level (not pkg/notify/realtime) because
// pkg/notify/realtime already imports pkg/notify for RealtimeSender/
// RealtimeMessage — defining it there too would create an import cycle.
// Carries navigation intent: which frontend module/screen to open and the
// params it needs — not just "here's a record id," but "here's how to
// actually get to it."
type ActionPayload struct {
	ActionType string         `json:"actionType"`
	Module     string         `json:"module"`
	Params     map[string]any `json:"params,omitempty"`
}

// RealtimeMessage is a payload delivered over an active WebSocket connection —
// the realtime channel's equivalent of PushMessage/EmailMessage/SMSMessage.
type RealtimeMessage struct {
	Title  string
	Body   string
	Action *ActionPayload // nil when the notification carries no navigation intent
	Data   map[string]any
}

// RealtimeSender delivers a message to a connected client, keyed by person_id
// (the same identifier notification_targets/push_notification_data already
// use — see design.md §15 "Identity"). Send returns an error if the recipient
// has no open connection; callers should check IsConnected first to decide
// whether to fall back to another channel (e.g. push).
type RealtimeSender interface {
	Send(ctx context.Context, personID string, msg RealtimeMessage) error
	IsConnected(personID string) bool
}

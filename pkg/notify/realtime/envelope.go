package realtime

import (
	"encoding/json"

	"github.com/tabibumrs/tabibu-server/pkg/notify"
)

// Envelope is the wire format for every message sent over a realtime
// WebSocket connection, in either direction — one JSON object per frame.
// Mirrors the {type, data} convention pkg/extension/message.go already uses
// for extension IPC, so the shape is consistent across the whole server.
type Envelope struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}

const (
	// Outbound (server → client)
	TypeNotification = "notification"
	TypeUpdate       = "update"
	TypeAuditLog     = "audit_log"

	// Inbound (client → server) — no real handler yet. The connection's read
	// loop already parses inbound frames as Envelope (see handler.go) rather
	// than discarding them, so a future client→server type (e.g. user-to-user
	// messaging) can be added without a wire-protocol change.
	TypePing = "ping"
)

// NotificationPayload is the Data payload for TypeNotification — mirrors a
// notification_targets row closely enough for the client to render it
// without a follow-up fetch. Action carries the same tap-through navigation
// intent the DB row's NotificationAction already carries.
type NotificationPayload struct {
	Title  string                `json:"title"`
	Body   string                `json:"body"`
	Action *notify.ActionPayload `json:"action,omitempty"`
	Data   map[string]any        `json:"data,omitempty"`
}

// UpdatePayload is the Data payload for TypeUpdate — the generic "this
// changed" signal any module can publish via RegisterBroadcastTopic (see
// topics.go). Publishing modules are expected to shape their broker message
// payload this way; the hub forwards it verbatim, it does not reshape it.
//
// Action is CRUD-shaped ("created"|"updated"|"voided" — voided, not
// "deleted", matching this codebase's soft-delete vocabulary elsewhere).
// Params identifies the record in whatever vocabulary the publishing module
// defines (e.g. {"encounter_id": "..."}) — no raw table/column name is ever
// exposed to the client. Navigate is optional: set it when the update is
// worth surfacing to a user who isn't currently looking at the affected
// screen (e.g. a toast with a "view" action); most updates for a screen the
// user is already on can leave it nil and just patch/refetch in place.
type UpdatePayload struct {
	Module   string                `json:"module"`
	Action   string                `json:"action"`
	Params   map[string]any        `json:"params,omitempty"`
	Navigate *notify.ActionPayload `json:"navigate,omitempty"`
	Data     json.RawMessage       `json:"data,omitempty"`
}

// AuditLogPayload is the Data payload for TypeAuditLog. Reserved for when
// pkg/audit exists (see topics.go's reserved registration) — no writer
// publishes this shape yet.
type AuditLogPayload struct {
	Module      string          `json:"module"`
	Action      string          `json:"action"`
	Params      map[string]any  `json:"params,omitempty"`
	PerformedBy string          `json:"performed_by,omitempty"`
	Data        json.RawMessage `json:"data,omitempty"`
}

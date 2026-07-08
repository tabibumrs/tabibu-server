package extension

import "encoding/json"

// MessageType identifies the kind of a JSON-RPC message on the stdio channel.
type MessageType string

const (
	// Runtime → extension (written to child stdin)
	MsgEvent        MessageType = "event"
	MsgActionInvoke MessageType = "action_invoke"
	MsgConfigUpdate MessageType = "config_update"
	MsgShutdown     MessageType = "shutdown"

	// Extension → runtime (read from child stdout)
	MsgServiceReq MessageType = "service_req"
	MsgServiceRes MessageType = "service_res"
	MsgActionRes  MessageType = "action_res"
	MsgHeartbeat  MessageType = "heartbeat"
	MsgDrainDone  MessageType = "drain_done"
)

// RuntimeMessage is sent from the Extension Runtime to an extension process
// via the child's stdin. Each message is a single JSON line (NDJSON).
type RuntimeMessage struct {
	// ID correlates requests with responses. Omit for fire-and-forget messages.
	ID   string          `json:"id,omitempty"`
	Type MessageType     `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}

// ExtensionMessage is sent from an extension process to the Extension Runtime
// via the child's stdout. Each message is a single JSON line (NDJSON).
type ExtensionMessage struct {
	ID   string          `json:"id,omitempty"`
	Type MessageType     `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}

// EventPayload carries a broker event routed by the runtime to the extension.
type EventPayload struct {
	Name    string          `json:"name"`
	Payload json.RawMessage `json:"payload"`
}

// ActionInvokePayload carries an action invocation from the runtime.
type ActionInvokePayload struct {
	Action string          `json:"action"`
	Input  json.RawMessage `json:"input"`
}

// ActionResPayload is the extension's response to an action invocation.
type ActionResPayload struct {
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data,omitempty"`
	Error string          `json:"error,omitempty"`
}

// ServiceReqPayload is an extension requesting a domain service call.
type ServiceReqPayload struct {
	Service string          `json:"service"`
	Method  string          `json:"method"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// ServiceResPayload is the runtime's response to a domain service request.
type ServiceResPayload struct {
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data,omitempty"`
	Error string          `json:"error,omitempty"`
}

// ShutdownPayload tells the extension to drain within the given grace window.
type ShutdownPayload struct {
	GraceSeconds int `json:"grace_seconds"`
}

// ConfigUpdatePayload delivers an updated extension config map to the extension.
type ConfigUpdatePayload struct {
	Config json.RawMessage `json:"config"`
}

// HeartbeatPayload confirms the extension process is alive.
type HeartbeatPayload struct {
	PID int `json:"pid"`
}

package realtime

import (
	"context"
	"log"
	"sync"

	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/pkg/broker"
)

// BroadcastTopic describes one topic to fan out over the realtime channel —
// see RegisterBroadcastTopics.
type BroadcastTopic struct {
	Topic string

	// RequiredPrivileges gates who receives this topic's broadcasts — AND
	// semantics, a connection must hold every one (same convention as the
	// extension module's required_privileges, design.md §20). Empty (or a
	// slice containing only "") allows any authenticated connection.
	RequiredPrivileges []string

	// ResourceTable is optional ("" to skip): when set, the Hub additionally
	// enforces per-record ACL (restricted_resources/resource_access_grants)
	// via ResourceChecker.CanAccessResource before delivering, using the
	// broker message's Key as the resource id — so a publishing module must
	// set broker.Message.Key to the record's id (as modules/patients/messaging
	// does). Without this, a broadcast only respects role-level privilege; a
	// record an admin has individually restricted would otherwise still
	// reach everyone who merely holds RequiredPrivileges, the same gap
	// GET /:resource/:id's own CanAccessResource check exists to close.
	ResourceTable string

	// EnvelopeType is optional — defaults to TypeUpdate (envelope.go) if left
	// "". Set it to a different registered type (e.g. TypeAuditLog) when a
	// topic's broadcasts should be framed differently on the wire so the
	// client can distinguish them from an ordinary update — see the admin
	// module's audit-log registration for the one topic that does this today.
	EnvelopeType string
}

var (
	registryMu sync.Mutex
	registry   []BroadcastTopic
)

// RegisterBroadcastTopics declares that events already published on one or
// more topics via the normal pkg/broker (design.md §5 — modules own their
// own topics) should additionally be fanned out over the realtime channel.
// Call once, typically from the owning module's New() — pass every topic the
// module wants to broadcast in a single call rather than one call per topic
// (e.g. the admin module registering updates for users, departments, and
// roles together). This is the only registration entry point — even a
// module with just one topic calls this with a single-element list, so
// there's one API to learn rather than a singular/plural pair that can drift
// out of sync (as happened when EnvelopeType was added). No new publish-side
// API either way — a module keeps calling broker.Publish exactly as it
// already does.
//
// Published payloads on a registered topic are expected to already be
// UpdatePayload-shaped JSON (envelope.go: module, action, params, an
// optional navigate hint, and data — never a raw table/row identifier) —
// the hub forwards msg.Payload verbatim, it does not reshape it.
func RegisterBroadcastTopics(topics ...BroadcastTopic) {
	registryMu.Lock()
	defer registryMu.Unlock()
	for _, t := range topics {
		if t.EnvelopeType == "" {
			t.EnvelopeType = TypeUpdate
		}
		registerLocked(t)
	}
}

// registerLocked appends t to the registry, skipping a duplicate Topic.
// Callers must hold registryMu.
func registerLocked(t BroadcastTopic) {
	for _, existing := range registry {
		if existing.Topic == t.Topic {
			return
		}
	}
	registry = append(registry, t)
}

// Subscribe subscribes the hub to every topic registered via
// RegisterBroadcastTopics. Call once at startup, after every module has had
// the chance to register during its own construction — mirrors
// pkg/extension/runtime.go's subscribeEvents.
func (h *Hub) Subscribe(ctx context.Context, b broker.Broker) {
	registryMu.Lock()
	topics := append([]BroadcastTopic(nil), registry...)
	registryMu.Unlock()

	for _, t := range topics {
		topic := t
		err := broker.SubscribeWithRetry(ctx, b, topic.Topic, "realtime.hub", func(msgCtx context.Context, msg broker.Message) error {
			h.broadcastFiltered(msgCtx, Envelope{Type: topic.EnvelopeType, Data: msg.Payload}, func(fCtx context.Context, c *Conn) bool {
				if !c.hasPrivileges(topic.RequiredPrivileges) {
					return false
				}
				if topic.ResourceTable == "" {
					return true
				}
				can, err := h.rbac.CanAccessResource(fCtx, c.userID, c.roleID, c.superAdmin, topic.ResourceTable, string(msg.Key))
				if err != nil {
					logger.Error("realtime hub: check resource access: " + err.Error())
					return false // fail closed
				}
				return can
			})
			return nil
		})
		if err != nil {
			logger.Error("realtime hub: subscribe " + topic.Topic + ": " + err.Error())
			continue
		}
		log.Println("realtime hub: subscribed to " + topic.Topic)
	}
}

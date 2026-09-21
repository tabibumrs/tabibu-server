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

	// ResourceTable is optional ("" to skip): when set, the Hub also enforces
	// per-record ACL via ResourceChecker.CanAccessResource, using the broker
	// message's Key as the resource id (publisher must set broker.Message.Key
	// accordingly) — without it, a broadcast only respects role-level
	// privilege, missing the per-record restrictions GET /:resource/:id's
	// own check closes.
	ResourceTable string

	// EnvelopeType is optional, defaulting to TypeUpdate (envelope.go); set it
	// (e.g. TypeAuditLog) when a topic's broadcasts need distinct wire
	// framing — see the admin module's audit-log registration.
	EnvelopeType string
}

var (
	registryMu sync.Mutex
	registry   []BroadcastTopic
)

// RegisterBroadcastTopics fans events already published via pkg/broker out
// over the realtime channel too. Call once, typically from the owning
// module's New(), passing every topic in one call — the only registration
// entry point, so there's no singular/plural API pair to drift out of sync.
//
// Payloads must already be UpdatePayload-shaped JSON (envelope.go); the hub
// forwards msg.Payload verbatim without reshaping it.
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

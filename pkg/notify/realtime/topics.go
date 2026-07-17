package realtime

import (
	"context"
	"sync"

	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/pkg/broker"
)

// broadcastTopic pairs a broker topic with the privilege required to receive
// it over the realtime channel, the envelope type it's delivered as, and
// (optionally) the resource table it's about for per-record ACL enforcement.
type broadcastTopic struct {
	topic         string
	privilege     string
	envelopeType  string
	resourceTable string
}

var (
	registryMu sync.Mutex
	registry   []broadcastTopic
)

// RegisterBroadcastTopic declares that events already published on topic via
// the normal pkg/broker (design.md §5 — modules own their own topics) should
// additionally be fanned out over the realtime channel, to every connected
// person whose privileges include requiredPrivilege (pass "" to allow any
// authenticated connection). Call once, typically from the owning module's
// New()/RegisterSubscriptions(). No new publish-side API — the module keeps
// calling broker.Publish exactly as it already does.
//
// resourceTable is optional (pass "" to skip): when set, the Hub additionally
// enforces per-record ACL (restricted_resources/resource_access_grants) via
// ResourceChecker.CanAccessResource before delivering, using the broker
// message's Key as the resource id — so a publishing module must set
// broker.Message.Key to the record's id (as modules/patients/messaging does).
// Without this, a broadcast only respects role-level privilege; a record an
// admin has individually restricted would otherwise still reach everyone who
// merely holds requiredPrivilege, the same gap GET /:resource/:id's own
// CanAccessResource check exists to close.
//
// Published payloads on a registered topic are expected to already be
// UpdatePayload-shaped JSON (envelope.go: module, action, params, an
// optional navigate hint, and data — never a raw table/row identifier) —
// the hub forwards msg.Payload verbatim, it does not reshape it.
func RegisterBroadcastTopic(topic, requiredPrivilege, resourceTable string) {
	registryMu.Lock()
	defer registryMu.Unlock()
	for _, t := range registry {
		if t.topic == topic {
			return
		}
	}
	registry = append(registry, broadcastTopic{
		topic:         topic,
		privilege:     requiredPrivilege,
		envelopeType:  TypeUpdate,
		resourceTable: resourceTable,
	})
}

func init() {
	// Reserved for when pkg/audit exists (design.md §15 item 4 — audit-log
	// writing is not implemented yet, tracked separately in docs/roadmap.md
	// Phase 4). Registering the topic now costs nothing: it's inert until a
	// real writer starts calling broker.Publish("audit.logged", ...), at
	// which point it's already wired through to the realtime channel with no
	// further server-side change needed. No resourceTable — audit log rows
	// aren't individually restrictable.
	registryMu.Lock()
	registry = append(registry, broadcastTopic{topic: "audit.logged", privilege: "admin:audit:view", envelopeType: TypeAuditLog})
	registryMu.Unlock()
}

// Subscribe subscribes the hub to every topic registered via
// RegisterBroadcastTopic (plus the reserved audit-log topic above). Call once
// at startup, after every module has had the chance to register during its
// own construction — mirrors pkg/extension/runtime.go's subscribeEvents.
//
// Each topic is subscribed via broker.SubscribeWithRetry (staggered backoff,
// not a single attempt) so a broker that's still coming up at boot doesn't
// take a topic down permanently. If a topic still fails after every retry,
// that's logged and the loop moves on to the next topic rather than aborting
// — realtime broadcast for one topic being unavailable is a degraded-feature
// situation (falls back silently to no live updates for that topic), not a
// reason to fail server startup, hence no error return here.
func (h *Hub) Subscribe(ctx context.Context, b broker.Broker) {
	registryMu.Lock()
	topics := append([]broadcastTopic(nil), registry...)
	registryMu.Unlock()

	for _, t := range topics {
		topic := t
		err := broker.SubscribeWithRetry(ctx, b, topic.topic, "realtime.hub", func(msgCtx context.Context, msg broker.Message) error {
			h.broadcastFiltered(msgCtx, Envelope{Type: topic.envelopeType, Data: msg.Payload}, func(fCtx context.Context, c *Conn) bool {
				if !c.hasPrivilege(topic.privilege) {
					return false
				}
				if topic.resourceTable == "" {
					return true
				}
				can, err := h.rbac.CanAccessResource(fCtx, c.userID, c.roleID, c.superAdmin, topic.resourceTable, string(msg.Key))
				if err != nil {
					logger.Error("realtime hub: check resource access: " + err.Error())
					return false // fail closed
				}
				return can
			})
			return nil
		})
		if err != nil {
			logger.Error("realtime hub: subscribe " + topic.topic + ": " + err.Error())
			continue
		}
		logger.Info("realtime hub: subscribed to " + topic.topic)
	}
}

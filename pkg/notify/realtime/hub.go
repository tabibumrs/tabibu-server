// Package realtime is the WebSocket connection registry and broadcast layer
// backing Tabibu's realtime channel (design.md §15). Pine's own websocket
// package (github.com/BryanMwangi/pine/websocket) provides a single-connection
// upgrade helper and file-tailing utilities, but no multi-client hub — that
// piece lives here, structurally modeled on pkg/extension/supervisor.go's
// `conns sync.Map` + connFor() pattern.
package realtime

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/tabibumrs/tabibu-server/pkg/notify"
)

// ResourceChecker is the minimal per-record ACL contract the Hub needs to
// enforce restricted_resources/resource_access_grants on a broadcast — kept
// local (rather than importing modules.RBACChecker or pkg/rbac.Checker
// directly) so this package's only dependency is a structural match on
// pkg/rbac.Checker.CanAccessResource's signature. pkg/rbac itself already
// short-circuits cheaply for the common case (an unrestricted resource is
// one indexed lookup, not a join), so calling this per-connection per-
// message is inexpensive for topics that opt in.
type ResourceChecker interface {
	CanAccessResource(ctx context.Context, userID string, roleID int, isSuperAdmin bool, table, id string) (bool, error)
}

// Hub is the connection registry for the realtime WebSocket channel. One Hub
// is constructed per server process (cmd/server.go) and shared by every
// module that needs to push a realtime message — via the narrow
// notify.RealtimeSender interface for point-to-point sends (notifications),
// or RegisterBroadcastTopic (topics.go) for privilege-filtered fan-out.
//
// Keyed by person_id, not user_id — see design.md's Identity note. This is
// the same identifier notification_targets/push_notification_data already
// use, so notification dispatch needs no extra DB lookup to call
// IsConnected/Send.
type Hub struct {
	conns sync.Map // personID (string) -> *connSet
	rbac  ResourceChecker
}

// connSet holds every connection currently open for one person — more than
// one is possible (multiple devices/tabs signed into the same account).
type connSet struct {
	mu    sync.Mutex
	conns map[*Conn]struct{}
}

func NewHub(rbac ResourceChecker) *Hub {
	return &Hub{rbac: rbac}
}

var _ notify.RealtimeSender = (*Hub)(nil)

// register adds a connection to the hub under personID. Called by handler.go
// once the WebSocket upgrade and auth have succeeded.
func (h *Hub) register(personID string, c *Conn) {
	v, _ := h.conns.LoadOrStore(personID, &connSet{conns: make(map[*Conn]struct{})})
	set := v.(*connSet)
	set.mu.Lock()
	set.conns[c] = struct{}{}
	set.mu.Unlock()
}

// unregister removes a connection. If it was the last one for personID, the
// entry is removed from the hub entirely so IsConnected reflects reality.
func (h *Hub) unregister(personID string, c *Conn) {
	v, ok := h.conns.Load(personID)
	if !ok {
		return
	}
	set := v.(*connSet)
	set.mu.Lock()
	delete(set.conns, c)
	empty := len(set.conns) == 0
	set.mu.Unlock()
	if empty {
		h.conns.Delete(personID)
	}
}

// IsConnected reports whether personID has at least one open connection.
func (h *Hub) IsConnected(personID string) bool {
	_, ok := h.conns.Load(personID)
	return ok
}

// Send delivers msg to every open connection for personID as a
// type:"notification" envelope. Returns an error when personID has no open
// connection — callers (e.g. the notifications module's dispatch()) should
// check IsConnected first rather than relying on this error for control flow.
func (h *Hub) Send(_ context.Context, personID string, msg notify.RealtimeMessage) error {
	v, ok := h.conns.Load(personID)
	if !ok {
		return fmt.Errorf("realtime: send: %s has no open connection", personID)
	}
	payload, err := json.Marshal(NotificationPayload{Title: msg.Title, Body: msg.Body, Data: msg.Data})
	if err != nil {
		return fmt.Errorf("realtime: send: marshal payload: %w", err)
	}
	h.deliver(v.(*connSet), Envelope{Type: TypeNotification, Data: payload})
	return nil
}

// deliver writes env to every connection in set. A write failure is left for
// that connection's own read loop to notice and clean up via unregister —
// deliver does not itself remove connections, to avoid mutating set while
// iterating a snapshot of it.
func (h *Hub) deliver(set *connSet, env Envelope) {
	set.mu.Lock()
	targets := make([]*Conn, 0, len(set.conns))
	for c := range set.conns {
		targets = append(targets, c)
	}
	set.mu.Unlock()

	for _, c := range targets {
		_ = c.send(env)
	}
}

// broadcastFiltered delivers env to every connected person whose connection
// satisfies keep — used by topics.go for privilege- (and optionally
// per-record-ACL-) gated broadcast fan-out. keep takes ctx because the
// per-record ACL check (topics.go) needs to make a live DB call, not just
// evaluate cached connection state.
func (h *Hub) broadcastFiltered(ctx context.Context, env Envelope, keep func(ctx context.Context, c *Conn) bool) {
	h.conns.Range(func(_, v any) bool {
		set := v.(*connSet)
		set.mu.Lock()
		conns := make([]*Conn, 0, len(set.conns))
		for c := range set.conns {
			conns = append(conns, c)
		}
		set.mu.Unlock()

		targets := make([]*Conn, 0, len(conns))
		for _, c := range conns {
			if keep(ctx, c) {
				targets = append(targets, c)
			}
		}
		for _, c := range targets {
			_ = c.send(env)
		}
		return true
	})
}

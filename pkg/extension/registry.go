package extension

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
)

// ActionMeta describes a single action contributed by an extension.
type ActionMeta struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// ViewMeta describes an extension-contributed view (reserved for Phase 5).
type ViewMeta struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

// Capabilities is the RBAC-filtered capability set returned to a client.
// Actions is keyed by context string (e.g. "billing.bill") → action list.
type Capabilities struct {
	Actions map[string][]ActionMeta `json:"actions"`
	Views   []ViewMeta              `json:"views"`
}

// registeredExtension holds a running extension's manifest and DB row.
type registeredExtension struct {
	manifest  Manifest
	privReqs  []string // RequiredPrivileges from DB (all must be held by the caller)
}

// Registry holds the in-memory capability set populated when each extension
// sends its first heartbeat. It is safe for concurrent use.
type Registry struct {
	mu         sync.RWMutex
	extensions map[string]registeredExtension // name → registration
}

func newRegistry() *Registry {
	return &Registry{extensions: make(map[string]registeredExtension)}
}

// register stores a running extension's manifest and privilege requirements.
func (r *Registry) register(name string, mf Manifest, privReqs []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.extensions[name] = registeredExtension{manifest: mf, privReqs: privReqs}
}

// unregister removes a stopped extension from the registry.
func (r *Registry) unregister(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.extensions, name)
}

// GetCapabilities returns capabilities the caller has access to, filtered by
// the provided privilege set. Pass nil to allow all privileges (super admin).
func (r *Registry) GetCapabilities(_ context.Context, privileges []string) Capabilities {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Build privilege set for O(1) lookup. nil = super admin (all allowed).
	var privSet map[string]bool
	if privileges != nil {
		privSet = make(map[string]bool, len(privileges))
		for _, p := range privileges {
			privSet[p] = true
		}
	}

	caps := Capabilities{
		Actions: make(map[string][]ActionMeta),
		Views:   []ViewMeta{},
	}
	for _, reg := range r.extensions {
		if privSet != nil {
			allowed := true
			for _, p := range reg.privReqs {
				if !privSet[p] {
					allowed = false
					break
				}
			}
			if !allowed {
				continue // caller is missing at least one required privilege
			}
		}
		for _, action := range reg.manifest.Contributes.Actions {
			ctx := action.Context
			if ctx == "" {
				ctx = "global"
			}
			caps.Actions[ctx] = append(caps.Actions[ctx], ActionMeta{
				ID:    action.ID,
				Label: action.Label,
			})
		}
	}
	return caps
}

// ActionPrivileges returns the required privilege set for the extension that owns
// actionID. Returns (nil, false) when no registered extension owns the action.
// Returns (nil, true) when the owning extension has no required privileges.
func (r *Registry) ActionPrivileges(actionID string) ([]string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, reg := range r.extensions {
		for _, action := range reg.manifest.Contributes.Actions {
			if action.ID == actionID {
				return reg.privReqs, true
			}
		}
	}
	return nil, false
}

// ownerOf returns the extension name that owns a given action ID.
func (r *Registry) ownerOf(actionID string) (string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for name, reg := range r.extensions {
		for _, action := range reg.manifest.Contributes.Actions {
			if action.ID == actionID {
				return name, true
			}
		}
	}
	return "", false
}

// InvokeAction sends an action_invoke message to the owning extension and
// waits for the correlated action_res. Returns an error if the action is
// unknown or the extension is not running.
func (r *Registry) InvokeAction(ctx context.Context, actionID string, input json.RawMessage, sup *supervisor) (json.RawMessage, error) {
	name, ok := r.ownerOf(actionID)
	if !ok {
		return nil, fmt.Errorf("action %q not registered by any extension", actionID)
	}

	conn, ok := sup.connFor(name)
	if !ok {
		return nil, fmt.Errorf("extension %q is not running", name)
	}

	payload, _ := json.Marshal(ActionInvokePayload{Action: actionID, Input: input})
	resp, err := conn.Call(ctx, RuntimeMessage{
		Type: MsgActionInvoke,
		Data: payload,
	})
	if err != nil {
		return nil, fmt.Errorf("action %q: %w", actionID, err)
	}

	var res ActionResPayload
	if err := json.Unmarshal(resp.Data, &res); err != nil {
		return nil, fmt.Errorf("action %q: decode response: %w", actionID, err)
	}
	if !res.OK {
		return nil, fmt.Errorf("action %q failed: %s", actionID, res.Error)
	}
	return res.Data, nil
}

// subscribeTopics returns all event topics this extension should receive.
func subscribeTopics(mf Manifest) []string {
	seen := make(map[string]struct{})
	var out []string
	for _, t := range mf.Extension.Events.Subscribe {
		if _, ok := seen[t]; !ok {
			seen[t] = struct{}{}
			out = append(out, t)
		}
	}
	for _, e := range mf.Contributes.Events {
		if _, ok := seen[e.Subscribe]; !ok {
			seen[e.Subscribe] = struct{}{}
			out = append(out, e.Subscribe)
		}
	}
	return out
}

package messaging

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/tabibumrs/tabibu-server/modules/admin/models"
	"github.com/tabibumrs/tabibu-server/pkg/broker"
	"github.com/tabibumrs/tabibu-server/pkg/notify/realtime"
)

type Manager struct {
	broker broker.Broker
}

func New(b broker.Broker) *Manager {
	return &Manager{broker: b}
}

func (m *Manager) PublishUserCreated(ctx context.Context, u models.User) error {
	return m.publishUserUpdate(ctx, "created", u)
}

func (m *Manager) PublishUserUpdated(ctx context.Context, u models.User) error {
	return m.publishUserUpdate(ctx, "updated", u)
}

// PublishUserRetired only needs the id — the row is gone from the client's
// point of view, there's no fresh state to embed in Data.
func (m *Manager) PublishUserRetired(ctx context.Context, id string) error {
	return m.publishUserUpdate(ctx, "retired", models.User{ID: id})
}

// publishUserUpdate publishes a realtime.UpdatePayload on TopicUserUpdates.
// u.Redact() strips PasswordHash and account-lockout state before
// marshaling Data — see models.User.Redact's doc comment; a broadcast is
// exactly the kind of "any User headed for a client" call site it exists
// for. Module is "users", not "admin" — see design.md §22's worked example
// for why this pass keys realtime domains by resource, not by backend
// module.
func (m *Manager) publishUserUpdate(ctx context.Context, action string, u models.User) error {
	u.Redact()
	data, err := json.Marshal(u)
	if err != nil {
		return err
	}
	update := realtime.UpdatePayload{
		Module: "users",
		Action: action,
		Params: map[string]any{"user_id": u.ID},
		Data:   data,
	}
	payload, err := json.Marshal(update)
	if err != nil {
		return err
	}
	return m.broker.Publish(ctx, broker.Message{
		Topic:   TopicUserUpdates,
		Key:     []byte(u.ID), // ACL resource id — must match the record's actual id in resourceTable "users"
		Payload: payload,
	})
}

func (m *Manager) PublishRoleCreated(ctx context.Context, r models.Role) error {
	return m.publishRoleUpdate(ctx, "created", r)
}

func (m *Manager) PublishRoleUpdated(ctx context.Context, r models.Role) error {
	return m.publishRoleUpdate(ctx, "updated", r)
}

func (m *Manager) PublishRoleRetired(ctx context.Context, id int) error {
	return m.publishRoleUpdate(ctx, "retired", models.Role{ID: id})
}

// publishRoleUpdate publishes a realtime.UpdatePayload on TopicRoleUpdates.
// Role has no field as sensitive as User.PasswordHash, so Data marshals it
// directly — no redaction step needed.
func (m *Manager) publishRoleUpdate(ctx context.Context, action string, r models.Role) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	idStr := strconv.Itoa(r.ID)
	update := realtime.UpdatePayload{
		Module: "roles",
		Action: action,
		Params: map[string]any{"role_id": r.ID},
		Data:   data,
	}
	payload, err := json.Marshal(update)
	if err != nil {
		return err
	}
	return m.broker.Publish(ctx, broker.Message{
		Topic:   TopicRoleUpdates,
		Key:     []byte(idStr), // ACL resource id — must match the record's actual id in resourceTable "roles"
		Payload: payload,
	})
}

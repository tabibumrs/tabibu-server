package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/modules/inventory/models"
	"github.com/tabibumrs/tabibu-server/modules/inventory/repo"
	"github.com/tabibumrs/tabibu-server/pkg/broker"
)

// DispenseDecrementer is the minimal inventory-repo capability this
// package's own consumer needs — not the full repo.Repository interface,
// same narrowing convention as patients/messaging's PatientGetter.
type DispenseDecrementer interface {
	ApplyDispenseDecrement(ctx context.Context, dispenseID string) error
}

// DispenseRecordedEvent is the payload published on TopicDispenseRecorded —
// owned by this module, the publisher.
type DispenseRecordedEvent struct {
	Dispense models.InventoryDispense `json:"dispense"`
}

type Manager struct {
	broker broker.Broker
	repo   DispenseDecrementer
}

func New(repo DispenseDecrementer, b broker.Broker) *Manager {
	return &Manager{broker: b, repo: repo}
}

// Subscribe wires the real, immediately-consumed decrement handler — unlike
// orders' still-dormant onNewOrder, this consumer is the actual mechanism
// that applies a dispense's stock effect.
func (m *Manager) Subscribe(ctx context.Context, b broker.Broker) error {
	return broker.SubscribeWithRetry(ctx, b, TopicDispenseRecorded, GroupInventoryDecrementHandler, m.onDispenseRecorded)
}

func (m *Manager) onDispenseRecorded(ctx context.Context, msg broker.Message) error {
	var evt DispenseRecordedEvent
	if err := json.Unmarshal(msg.Payload, &evt); err != nil {
		return fmt.Errorf("inventory: unmarshal dispense recorded: %w", err)
	}
	err := m.repo.ApplyDispenseDecrement(ctx, evt.Dispense.ID)
	if errors.Is(err, repo.ErrInsufficientStock) {
		// Retrying an insufficient-stock failure forever can't fix it — it's
		// a data problem needing staff attention (a correction via
		// AdjustStock), not a transient error. Logged, not retried, same
		// "return nil for expected non-failure conditions" convention
		// cron jobs already use in this codebase.
		logger.Error(fmt.Sprintf("inventory: dispense %s: insufficient stock, not retrying", evt.Dispense.ID))
		return nil
	}
	return err
}

// PublishDispenseRecorded is called inline from CreateDispense's handler
// after a successful write — never fails the request on a broker error.
func (m *Manager) PublishDispenseRecorded(ctx context.Context, d models.InventoryDispense) error {
	payload, err := json.Marshal(DispenseRecordedEvent{Dispense: d})
	if err != nil {
		return err
	}
	return m.broker.Publish(ctx, broker.Message{
		Topic:   TopicDispenseRecorded,
		Key:     []byte(d.InventoryItemID),
		Payload: payload,
	})
}

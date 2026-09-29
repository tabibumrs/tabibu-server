package messaging

import (
	"context"
	"encoding/json"

	"github.com/tabibumrs/tabibu-server/modules/billing/models"
	"github.com/tabibumrs/tabibu-server/pkg/broker"
)

// PaymentInitiatedEvent/PaymentSettledEvent are owned by this module, the
// publisher, per design.md §5.
type PaymentInitiatedEvent struct {
	Transaction models.Transaction `json:"transaction"`
}

type PaymentSettledEvent struct {
	Payment models.Payment `json:"payment"`
}

// Manager is publish-only this phase — no Subscribe, no consumer. billing
// doesn't implement module.SubscribingModule at all (nothing to register)
// rather than registering a no-op subscriber the way orders currently does.
type Manager struct {
	broker broker.Broker
}

func New(b broker.Broker) *Manager {
	return &Manager{broker: b}
}

func (m *Manager) PublishPaymentInitiated(ctx context.Context, t models.Transaction) error {
	payload, err := json.Marshal(PaymentInitiatedEvent{Transaction: t})
	if err != nil {
		return err
	}
	return m.broker.Publish(ctx, broker.Message{
		Topic:   TopicPaymentInitiated,
		Key:     []byte(t.TargetResourceID),
		Payload: payload,
	})
}

func (m *Manager) PublishPaymentSettled(ctx context.Context, p models.Payment) error {
	payload, err := json.Marshal(PaymentSettledEvent{Payment: p})
	if err != nil {
		return err
	}
	return m.broker.Publish(ctx, broker.Message{
		Topic:   TopicPaymentSettled,
		Key:     []byte(p.TargetResourceID),
		Payload: payload,
	})
}

package messaging

import (
	"context"
	"encoding/json"

	"github.com/tabibumrs/tabibu-server/modules/orders/models"
	"github.com/tabibumrs/tabibu-server/pkg/broker"
)

// OrderCreatedEvent is the payload published on TopicNewOrder — owned by
// this module, the publisher, per design.md §5.
type OrderCreatedEvent struct {
	Order models.Order `json:"order"`
}

type Manager struct {
	broker broker.Broker
}

func New(b broker.Broker) *Manager {
	return &Manager{broker: b}
}

// Subscribe wires this module's own (currently no-op) consumer to its own
// topic — scaffolding for future pharmacy/lab consumers, not consumed by
// anything yet.
func (m *Manager) Subscribe(ctx context.Context, b broker.Broker) error {
	return broker.SubscribeWithRetry(ctx, b, TopicNewOrder, GroupOrdersHandler, m.onNewOrder)
}

func (m *Manager) onNewOrder(ctx context.Context, msg broker.Message) error {
	// orders acts here as the module expands — e.g. notify pharmacy/lab
	// consumers once they exist. Still a no-op consumer of its own topic.
	return nil
}

// PublishOrderCreated is called inline from CreateOrder's handler after a
// successful write — never fails the request on a broker error, matching
// patients/messaging's PublishPatientRegistered call site.
func (m *Manager) PublishOrderCreated(ctx context.Context, o models.Order) error {
	payload, err := json.Marshal(OrderCreatedEvent{Order: o})
	if err != nil {
		return err
	}
	return m.broker.Publish(ctx, broker.Message{
		Topic:   TopicNewOrder,
		Key:     []byte(o.PatientID),
		Payload: payload,
	})
}

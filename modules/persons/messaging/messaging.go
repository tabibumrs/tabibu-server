package messaging

import (
	"context"
	"encoding/json"

	"github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/pkg/broker"
)

type Manager struct {
	broker broker.Broker
}

func New(b broker.Broker) *Manager {
	return &Manager{broker: b}
}

// PublishPersonUpdated publishes a PersonUpdatedEvent on TopicPersonUpdates
// unconditionally — every successful person update, regardless of whether
// this person is also a patient/user/anything else. Cheap (one broker
// message), and keeps persons from ever needing to know which other
// modules care.
func (m *Manager) PublishPersonUpdated(ctx context.Context, p models.Person) error {
	payload, err := json.Marshal(PersonUpdatedEvent{Action: "updated", Person: p})
	if err != nil {
		return err
	}
	return m.broker.Publish(ctx, broker.Message{
		Topic:   TopicPersonUpdates,
		Key:     []byte(p.ID),
		Payload: payload,
	})
}

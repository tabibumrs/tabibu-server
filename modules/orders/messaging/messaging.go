package messaging

import (
	"context"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker"
)

type Manager struct{}

func New() *Manager { return &Manager{} }

func (m *Manager) Subscribe(ctx context.Context, b broker.Broker) error {
	return b.Subscribe(ctx, TopicNewOrder, GroupOrdersHandler, m.onNewOrder)
}

func (m *Manager) onNewOrder(ctx context.Context, msg broker.Message) error {
	// orders acts here as the module expands — e.g. create order, assign
	// dispensing team, notify pharmacy.
	return nil
}

package offline

import (
	"context"
	"encoding/json"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/google/uuid"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/netstatus"
)

const topicBroker = "offline_broker"

// BrokerQueue wraps a real broker.Broker with offline resilience for Publish.
// Subscribe and Close always delegate to the real broker.
type BrokerQueue struct {
	queue   *Queue
	real    broker.Broker
	monitor *netstatus.Monitor
}

var _ broker.Broker = (*BrokerQueue)(nil)

func NewBrokerQueue(q *Queue, real broker.Broker, mon *netstatus.Monitor) *BrokerQueue {
	bq := &BrokerQueue{queue: q, real: real, monitor: mon}
	q.Register("offline_broker_handler", topicBroker, bq.handle)
	return bq
}

type offlineBrokerPayload struct {
	Topic   string            `json:"topic"`
	Key     []byte            `json:"key,omitempty"`
	Payload []byte            `json:"payload"`
	Headers map[string]string `json:"headers,omitempty"`
}

func (bq *BrokerQueue) Publish(ctx context.Context, msg broker.Message) error {
	if !bq.queue.IsDrained(topicBroker) || !bq.monitor.IsOnline() {
		return bq.enqueue(msg)
	}
	if err := bq.real.Publish(ctx, msg); err != nil {
		if !bq.monitor.IsOnline() {
			return bq.enqueue(msg)
		}
		return err
	}
	return nil
}

func (bq *BrokerQueue) Subscribe(ctx context.Context, topic, group string, handlers ...broker.Handler) error {
	return bq.real.Subscribe(ctx, topic, group, handlers...)
}

func (bq *BrokerQueue) Close() error {
	return bq.real.Close()
}

func (bq *BrokerQueue) enqueue(msg broker.Message) error {
	b, err := json.Marshal(offlineBrokerPayload{
		Topic: msg.Topic, Key: msg.Key, Payload: msg.Payload, Headers: msg.Headers,
	})
	if err != nil {
		return err
	}
	return bq.queue.Publish(topicBroker, message.NewMessage(uuid.New().String(), b))
}

func (bq *BrokerQueue) handle(msg *message.Message) error {
	if !bq.monitor.IsOnline() {
		return ErrOffline
	}
	var p offlineBrokerPayload
	if err := json.Unmarshal(msg.Payload, &p); err != nil {
		return err
	}
	return bq.real.Publish(context.Background(), broker.Message{
		Topic: p.Topic, Key: p.Key, Payload: p.Payload, Headers: p.Headers,
	})
}

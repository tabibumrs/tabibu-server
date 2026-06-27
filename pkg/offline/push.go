package offline

import (
	"context"
	"encoding/json"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/google/uuid"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/netstatus"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify"
)

const topicPush = "offline_push"

type PushQueue struct {
	queue   *Queue
	real    notify.PushSender
	monitor *netstatus.Monitor
}

var _ notify.PushSender = (*PushQueue)(nil)

func NewPushQueue(q *Queue, real notify.PushSender, mon *netstatus.Monitor) *PushQueue {
	pq := &PushQueue{queue: q, real: real, monitor: mon}
	q.Register("offline_push_handler", topicPush, pq.handle)
	return pq
}

type offlinePushPayload struct {
	Token string         `json:"token"`
	Title string         `json:"title"`
	Body  string         `json:"body"`
	Data  map[string]any `json:"data,omitempty"`
}

func (pq *PushQueue) Send(ctx context.Context, msg notify.PushMessage) error {
	if !pq.queue.IsDrained(topicPush) || !pq.monitor.IsOnline() {
		return pq.enqueue(msg)
	}
	if err := pq.real.Send(ctx, msg); err != nil {
		if !pq.monitor.IsOnline() {
			return pq.enqueue(msg)
		}
		return err
	}
	return nil
}

func (pq *PushQueue) enqueue(msg notify.PushMessage) error {
	b, err := json.Marshal(offlinePushPayload{
		Token: msg.Token, Title: msg.Title, Body: msg.Body, Data: msg.Data,
	})
	if err != nil {
		return err
	}
	return pq.queue.Publish(topicPush, message.NewMessage(uuid.New().String(), b))
}

func (pq *PushQueue) handle(msg *message.Message) error {
	if !pq.monitor.IsOnline() {
		return ErrOffline
	}
	var p offlinePushPayload
	if err := json.Unmarshal(msg.Payload, &p); err != nil {
		return err
	}
	return pq.real.Send(context.Background(), notify.PushMessage{
		Token: p.Token, Title: p.Title, Body: p.Body, Data: p.Data,
	})
}

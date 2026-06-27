package offline

import (
	"context"
	"encoding/json"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/google/uuid"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/netstatus"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify"
)

const topicSMS = "offline_sms"

type SMSQueue struct {
	queue   *Queue
	real    notify.SMSSender
	monitor *netstatus.Monitor
}

var _ notify.SMSSender = (*SMSQueue)(nil)

func NewSMSQueue(q *Queue, real notify.SMSSender, mon *netstatus.Monitor) *SMSQueue {
	sq := &SMSQueue{queue: q, real: real, monitor: mon}
	q.Register("offline_sms_handler", topicSMS, sq.handle)
	return sq
}

type offlineSMSPayload struct {
	Number string `json:"number"`
	Body   string `json:"body"`
}

func (sq *SMSQueue) Send(ctx context.Context, msg notify.SMSMessage) error {
	if !sq.queue.IsDrained(topicSMS) || !sq.monitor.IsOnline() {
		return sq.enqueue(msg)
	}
	if err := sq.real.Send(ctx, msg); err != nil {
		if !sq.monitor.IsOnline() {
			return sq.enqueue(msg)
		}
		return err
	}
	return nil
}

func (sq *SMSQueue) enqueue(msg notify.SMSMessage) error {
	b, err := json.Marshal(offlineSMSPayload{Number: msg.Number, Body: msg.Body})
	if err != nil {
		return err
	}
	return sq.queue.Publish(topicSMS, message.NewMessage(uuid.New().String(), b))
}

func (sq *SMSQueue) handle(msg *message.Message) error {
	if !sq.monitor.IsOnline() {
		return ErrOffline
	}
	var p offlineSMSPayload
	if err := json.Unmarshal(msg.Payload, &p); err != nil {
		return err
	}
	return sq.real.Send(context.Background(), notify.SMSMessage{Number: p.Number, Body: p.Body})
}

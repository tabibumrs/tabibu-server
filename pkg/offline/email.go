package offline

import (
	"context"
	"encoding/json"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/google/uuid"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/netstatus"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify"
)

const topicEmail = "offline_email"

// EmailQueue wraps a real notify.EmailSender with offline resilience.
// It implements notify.EmailSender and is returned by email provider New() functions.
type EmailQueue struct {
	queue   *Queue
	real    notify.EmailSender
	monitor *netstatus.Monitor
}

var _ notify.EmailSender = (*EmailQueue)(nil)

func NewEmailQueue(q *Queue, real notify.EmailSender, mon *netstatus.Monitor) *EmailQueue {
	eq := &EmailQueue{queue: q, real: real, monitor: mon}
	q.Register("offline_email_handler", topicEmail, eq.handle)
	return eq
}

type offlineEmailPayload struct {
	To       []string `json:"to"`
	CC       []string `json:"cc,omitempty"`
	BCC      []string `json:"bcc,omitempty"`
	Subject  string   `json:"subject"`
	HTMLBody string   `json:"html_body,omitempty"`
	TextBody string   `json:"text_body,omitempty"`
}

func (eq *EmailQueue) Send(ctx context.Context, msg notify.EmailMessage) error {
	if !eq.queue.IsDrained(topicEmail) || !eq.monitor.IsOnline() {
		return eq.enqueue(msg)
	}
	if err := eq.real.Send(ctx, msg); err != nil {
		if !eq.monitor.IsOnline() {
			return eq.enqueue(msg)
		}
		return err
	}
	return nil
}

func (eq *EmailQueue) enqueue(msg notify.EmailMessage) error {
	b, err := json.Marshal(offlineEmailPayload{
		To: msg.To, CC: msg.CC, BCC: msg.BCC,
		Subject: msg.Subject, HTMLBody: msg.HTMLBody, TextBody: msg.TextBody,
	})
	if err != nil {
		return err
	}
	return eq.queue.Publish(topicEmail, message.NewMessage(uuid.New().String(), b))
}

func (eq *EmailQueue) handle(msg *message.Message) error {
	if !eq.monitor.IsOnline() {
		return ErrOffline
	}
	var p offlineEmailPayload
	if err := json.Unmarshal(msg.Payload, &p); err != nil {
		return err
	}
	return eq.real.Send(context.Background(), notify.EmailMessage{
		To: p.To, CC: p.CC, BCC: p.BCC,
		Subject: p.Subject, HTMLBody: p.HTMLBody, TextBody: p.TextBody,
	})
}

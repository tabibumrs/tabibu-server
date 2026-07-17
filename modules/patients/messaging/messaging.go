package messaging

import (
	"context"
	"encoding/json"

	"github.com/tabibumrs/tabibu-server/modules/patients/models"
	"github.com/tabibumrs/tabibu-server/pkg/broker"
	"github.com/tabibumrs/tabibu-server/pkg/notify/realtime"

	notifmsg "github.com/tabibumrs/tabibu-server/modules/notifications/messaging"
)

type Manager struct {
	broker broker.Broker
}

func New(b broker.Broker) *Manager {
	return &Manager{broker: b}
}

// PublishPatientRegistered publishes a NotificationRequest on
// notifmsg.TopicNotificationRequest (welcome email/SMS — owned and dispatched
// by the notifications module, not sent directly here; design.md §13) and
// separately publishes a realtime UpdatePayload on TopicPatientUpdates so any
// connected client with patients:read can refresh its registry list live
// (design.md §22 item 2). Called by the handler after a successful DB write —
// both publishes are sub-millisecond so they run inline.
func (m *Manager) PublishPatientRegistered(ctx context.Context, p models.Patient) error {
	var phone, email string
	if p.Person.PrimaryPhone != nil {
		phone = *p.Person.PrimaryPhone
	}
	if p.Person.Email != nil {
		email = *p.Person.Email
	}
	name := p.Person.GivenName + " " + p.Person.FamilyName

	req := notifmsg.NotificationRequest{
		Type:  "patient.registered",
		Title: "Welcome to Tabibu, " + p.Person.GivenName,
		Body:  "Dear " + name + ", your registration is complete.",
		Recipients: []notifmsg.Recipient{
			{PersonID: p.ID, Email: email, Phone: phone},
		},
		Channels: []string{"email", "sms"},
	}
	payload, err := json.Marshal(req)
	if err != nil {
		return err
	}
	if err := m.broker.Publish(ctx, broker.Message{
		Topic:   notifmsg.TopicNotificationRequest,
		Key:     []byte(p.ID),
		Payload: payload,
	}); err != nil {
		return err
	}

	return m.publishUpdate(ctx, "created", p)
}

// publishUpdate publishes a realtime.UpdatePayload on TopicPatientUpdates,
// embedding the full patient (Person included) in Data so a connected client
// never needs a follow-up GET /patients/:id just to render this — the patient
// record is small and models.Patient/personsmodels.Person already carry the
// same json tags the REST API returns.
//
// This is safe to send in full because RegisterBroadcastTopic (patients.go)
// declared resourceTable "patients" for this topic — the Hub re-checks
// CanAccessResource per recipient before delivery, the same per-record ACL
// GET /patients/:id itself enforces, so an individually-restricted patient's
// data never reaches someone without an explicit grant even though the
// payload here has no awareness of restriction itself.
//
// No Navigate hint on this first concrete example — a new registration reads
// as "refresh your list," not "you must go look at this now"; add one later
// if a real toast-with-navigate use case needs it (design.md §22 item 2).
func (m *Manager) publishUpdate(ctx context.Context, action string, p models.Patient) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	update := realtime.UpdatePayload{
		Module: "patients",
		Action: action,
		Params: map[string]any{"patient_id": p.ID},
		Data:   data,
	}
	payload, err := json.Marshal(update)
	if err != nil {
		return err
	}
	return m.broker.Publish(ctx, broker.Message{
		Topic:   TopicPatientUpdates,
		Key:     []byte(p.ID), // ACL resource id — must match the record's actual id in resourceTable "patients"
		Payload: payload,
	})
}

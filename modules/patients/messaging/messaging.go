package messaging

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/patients/models"
	"github.com/tabibumrs/tabibu-server/pkg/broker"
	"github.com/tabibumrs/tabibu-server/pkg/notify/realtime"

	notifmsg "github.com/tabibumrs/tabibu-server/modules/notifications/messaging"
	personsmsg "github.com/tabibumrs/tabibu-server/modules/persons/messaging"
)

// PatientGetter is the minimal patients-repo capability this package's
// persons-update subscriber needs — resolving a person id to the patient it
// also identifies (Patient.ID == Person.ID by construction), without
// depending on the full repo.Repository interface.
type PatientGetter interface {
	GetPatient(ctx context.Context, id string) (models.Patient, error)
}

type Manager struct {
	broker   broker.Broker
	patients PatientGetter
}

func New(patients PatientGetter, b broker.Broker) *Manager {
	return &Manager{broker: b, patients: patients}
}

// Subscribe consumes persons.updates so a patient's demographics stay
// realtime-live even when edited via a path that only touches the linked
// Person row, not PUT /patients/:id (see patients.go's RegisterSubscriptions).
func (m *Manager) Subscribe(ctx context.Context, b broker.Broker) error {
	return broker.SubscribeWithRetry(ctx, b, personsmsg.TopicPersonUpdates, GroupPersonUpdateHandler, m.onPersonUpdated)
}

func (m *Manager) onPersonUpdated(ctx context.Context, msg broker.Message) error {
	var evt personsmsg.PersonUpdatedEvent
	if err := json.Unmarshal(msg.Payload, &evt); err != nil {
		return fmt.Errorf("patients: unmarshal person update: %w", err)
	}
	// evt.Person is the fresh row, but the Patient-only fields (blood_group,
	// allergy_status, ...) still only exist patients-side — re-fetch by id
	// rather than trying to assemble a Patient from the Person payload alone.
	patient, err := m.patients.GetPatient(ctx, evt.Person.ID)
	if err != nil {
		return nil // not a patient — expected for most person updates (e.g. next-of-kin edits), not an error
	}
	return m.publishUpdate(ctx, "updated", patient)
}

// PublishPatientRegistered publishes a NotificationRequest (welcome
// email/SMS, dispatched by the notifications module, not here) and a
// realtime UpdatePayload on TopicPatientUpdates so connected clients can
// refresh their registry list live. Called inline after a successful DB
// write — both publishes are sub-millisecond.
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

// PublishPatientUpdated publishes a realtime UpdatePayload (action:
// "updated") on TopicPatientUpdates — same shape/ACL as
// PublishPatientRegistered's own realtime publish, no notification request
// since an edit isn't a welcome-email-worthy event.
func (m *Manager) PublishPatientUpdated(ctx context.Context, p models.Patient) error {
	return m.publishUpdate(ctx, "updated", p)
}

// PublishPatientVoided publishes a realtime UpdatePayload (action: "voided")
// on TopicPatientUpdates — p is the pre-void snapshot (see
// repo.VoidPatient's own doc comment for why).
func (m *Manager) PublishPatientVoided(ctx context.Context, p models.Patient) error {
	return m.publishUpdate(ctx, "voided", p)
}

// publishUpdate publishes a realtime.UpdatePayload on TopicPatientUpdates,
// embedding the full patient in Data so clients never need a follow-up GET.
// Safe to send in full because RegisterBroadcastTopic (patients.go) set
// resourceTable "patients" — the Hub re-checks CanAccessResource per
// recipient before delivery, same as GET /patients/:id itself.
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

package messaging

import (
	"context"
	"encoding/json"
	"time"

	"github.com/BryanMwangi/pine/logger"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/models"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify"
)

type Manager struct {
	broker broker.Broker
	email  notify.EmailSender
	sms    notify.SMSSender
}

func New(b broker.Broker, email notify.EmailSender, sms notify.SMSSender) *Manager {
	return &Manager{broker: b, email: email, sms: sms}
}

// PublishPatientRegistered serialises the patient into a PatientRegisteredEvent and
// publishes it on TopicPatientRegistered. Called by the handler after a successful
// DB write — broker.Publish is sub-millisecond so it runs inline.
func (m *Manager) PublishPatientRegistered(ctx context.Context, p models.Patient) error {
	var phone, email string
	if p.Person.PrimaryPhone != nil {
		phone = *p.Person.PrimaryPhone
	}
	if p.Person.Email != nil {
		email = *p.Person.Email
	}

	event := PatientRegisteredEvent{
		PatientID:    p.ID,
		GivenName:    p.Person.GivenName,
		FamilyName:   p.Person.FamilyName,
		Phone:        phone,
		Email:        email,
		RegisteredAt: time.Now().UTC(),
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return m.broker.Publish(ctx, broker.Message{
		Topic:   TopicPatientRegistered,
		Key:     []byte(p.ID),
		Payload: payload,
	})
}

// Subscribe registers the internal consumer on the broker. Called once at startup
// by Module.RegisterSubscriptions. The ctx lifetime controls the consumer goroutine.
func (m *Manager) Subscribe(ctx context.Context, b broker.Broker) error {
	return b.Subscribe(ctx, TopicPatientRegistered, GroupPatientNotifications, m.onPatientRegistered)
}

func (m *Manager) onPatientRegistered(ctx context.Context, msg broker.Message) error {
	var event PatientRegisteredEvent
	if err := json.Unmarshal(msg.Payload, &event); err != nil {
		return err
	}

	name := event.GivenName + " " + event.FamilyName

	if event.Email != "" {
		if m.email != nil {
			if err := m.email.Send(ctx, notify.EmailMessage{
				To:       []string{event.Email},
				Subject:  "Welcome to Tabibu, " + event.GivenName,
				HTMLBody: "<p>Dear " + name + ", your registration is complete.</p>",
				TextBody: "Dear " + name + ", your registration is complete.",
			}); err != nil {
				logger.Error("patients: welcome email: ", err.Error())
			}
		}
	}

	if event.Phone != "" {
		if m.sms != nil {
			if err := m.sms.Send(ctx, notify.SMSMessage{
				Number: event.Phone,
				Body:   "Welcome to Tabibu, " + event.GivenName + ". Your registration is complete.",
			}); err != nil {
				logger.Error("patients: welcome sms: ", err.Error())
			}
		}
	}

	return nil
}

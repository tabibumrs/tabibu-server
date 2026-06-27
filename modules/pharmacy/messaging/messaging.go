package messaging

import (
	"context"
	"encoding/json"

	"github.com/BryanMwangi/pine/logger"
	patientmsg "github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/messaging"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker"
)

type Manager struct{}

func New() *Manager { return &Manager{} }

// Subscribe registers pharmacy's consumer on the patients.registered topic.
// GroupPharmacyPatients is distinct from GroupPatientNotifications — pharmacy
// receives every event independently (fan-out, not competing consumers).
func (m *Manager) Subscribe(ctx context.Context, b broker.Broker) error {
	return b.Subscribe(ctx, patientmsg.TopicPatientRegistered, GroupPharmacyPatients, m.onPatientRegistered)
}

func (m *Manager) onPatientRegistered(ctx context.Context, msg broker.Message) error {
	var event patientmsg.PatientRegisteredEvent
	if err := json.Unmarshal(msg.Payload, &event); err != nil {
		return err
	}

	logger.Info("pharmacy: received patient.registered for patient ", event.PatientID)
	// pharmacy acts here as the module expands — e.g. create medication profile,
	// assign default formulary, notify dispensing team.
	return nil
}

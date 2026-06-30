package messaging

import (
	notifmodels "github.com/Nexus-Labs-254/Tabibu-Server/modules/notifications/models"
	notifutils "github.com/Nexus-Labs-254/Tabibu-Server/modules/notifications/utils"
)

func EncounterAction(patientID, encounterID string) *notifmodels.NotificationAction {
	return notifutils.NavigateTo("encounters", map[string]any{
		"patient_id":   patientID,
		"encounter_id": encounterID,
	})
}

func AppointmentAction(appointmentID string) *notifmodels.NotificationAction {
	return notifutils.NavigateTo("appointments", map[string]any{
		"appointment_id": appointmentID,
	})
}

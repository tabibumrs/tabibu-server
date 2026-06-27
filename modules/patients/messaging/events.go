package messaging

import "time"

// PatientRegisteredEvent is the payload published on TopicPatientRegistered.
// Subscribers unmarshal this type — it carries only what downstream consumers need.
type PatientRegisteredEvent struct {
	PatientID    string    `json:"patient_id"`
	GivenName    string    `json:"given_name"`
	FamilyName   string    `json:"family_name"`
	Phone        string    `json:"primary_phone"`
	Email        string    `json:"email"`
	RegisteredAt time.Time `json:"registered_at"`
}

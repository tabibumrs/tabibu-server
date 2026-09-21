package messaging

const (
	// TopicPatientUpdates carries realtime.UpdatePayload-shaped JSON; action
	// is discriminated inside the payload (e.g. "created") so new patient
	// events reuse this topic instead of minting one per action. Welcome
	// email/SMS goes through the notifications module's own topic, not this one.
	TopicPatientUpdates = "patients.updates"

	// GroupPersonUpdateHandler is the consumer group for this module's own
	// subscription to the persons module's TopicPersonUpdates — see
	// Manager.Subscribe/onPersonUpdated.
	GroupPersonUpdateHandler = "patients-person-update-handler"
)

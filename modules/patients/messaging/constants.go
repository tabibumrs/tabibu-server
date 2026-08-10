package messaging

const (
	// TopicPatientUpdates carries realtime.UpdatePayload-shaped JSON for the
	// generic realtime channel (design.md §22). Action is discriminated
	// inside the payload (e.g. "created"), so future patient-related
	// realtime events reuse this same topic rather than minting a new one
	// per action. Welcome email/SMS no longer goes through this module's own
	// topic — PublishPatientRegistered publishes a NotificationRequest on
	// the notifications module's own topic instead (design.md §13).
	TopicPatientUpdates = "patients.updates"

	// GroupPersonUpdateHandler is the consumer group for this module's own
	// subscription to the persons module's TopicPersonUpdates — see
	// Manager.Subscribe/onPersonUpdated.
	GroupPersonUpdateHandler = "patients-person-update-handler"
)

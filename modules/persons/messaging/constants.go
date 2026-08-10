package messaging

const (
	// TopicPersonUpdates carries PersonUpdatedEvent-shaped JSON, published on
	// every successful PUT /persons/:id. persons has no awareness of which
	// other modules subscribe or why (design.md §5) — a module that cares
	// whether a given person is also one of its own records (e.g. patients,
	// later users) subscribes to this topic itself and does its own cheap
	// lookup, rather than persons ever depending on those modules.
	TopicPersonUpdates = "persons.updates"
)

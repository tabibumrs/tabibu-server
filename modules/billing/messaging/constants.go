package messaging

const (
	// TopicPaymentInitiated is published for every RecordPayment call,
	// cash or not — a future MPesa/card/SHA extension subscribes to this
	// via its manifest's Events.Subscribe (pkg/extension's runtime already
	// forwards matching broker messages into a subscribing extension
	// process). No consumer exists yet this phase.
	TopicPaymentInitiated = "billing.payment.initiated"

	// TopicPaymentSettled is published only when a transaction actually
	// settles (the cash path, this phase).
	TopicPaymentSettled = "billing.payment.settled"
)

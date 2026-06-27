package broker

import "context"

// Message is the envelope passed between publisher and subscriber.
// Key is used for partitioning (Kafka) or routing (RabbitMQ).
type Message struct {
	Topic   string
	Key     []byte
	Payload []byte
	Headers map[string]string
}

// Handler processes an inbound message. A non-nil error signals that the
// message should be nacked / retried, depending on the provider's policy.
type Handler func(ctx context.Context, msg Message) error

// Broker is the provider-agnostic pub/sub interface.
// Subscribe is non-blocking — it starts consumption in the background and
// returns immediately. The caller is responsible for cancelling ctx to stop it.
//
// handlers are executed sequentially for each message. The message is acked
// only if every handler returns nil. If any handler returns an error the
// message is nacked / the offset is not committed, triggering a retry.
// Handlers within the same group share a single queue copy (competing consumers).
// Independent groups each receive their own copy (fan-out).
type Broker interface {
	Publish(ctx context.Context, msg Message) error
	Subscribe(ctx context.Context, topic string, group string, handlers ...Handler) error
	Close() error
}

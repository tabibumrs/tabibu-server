package rabbitmq

import (
	"context"
	"fmt"

	"github.com/BryanMwangi/pine/logger"
	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker"
)

const (
	exchange    = "tabibu"
	dlqExchange = "tabibu.dlq"
	retryHeader = "x-retry-count"
)

type Broker struct {
	conn       *amqp.Connection
	channel    *amqp.Channel
	maxRetries int
}

func New(url string, maxRetries int) (*Broker, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("rabbitmq: dial: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("rabbitmq: open channel: %w", err)
	}

	if err := ch.ExchangeDeclare(exchange, "topic", true, false, false, false, nil); err != nil {
		conn.Close()
		return nil, fmt.Errorf("rabbitmq: declare exchange: %w", err)
	}

	// DLQ exchange captures messages that have exhausted their retry budget.
	if err := ch.ExchangeDeclare(dlqExchange, "topic", true, false, false, false, nil); err != nil {
		conn.Close()
		return nil, fmt.Errorf("rabbitmq: declare dlq exchange: %w", err)
	}

	return &Broker{conn: conn, channel: ch, maxRetries: maxRetries}, nil
}

func (b *Broker) Publish(ctx context.Context, msg broker.Message) error {
	headers := make(amqp.Table, len(msg.Headers))
	for k, v := range msg.Headers {
		headers[k] = v
	}

	return b.channel.PublishWithContext(ctx, exchange, msg.Topic, false, false, amqp.Publishing{
		ContentType:  "application/octet-stream",
		DeliveryMode: amqp.Persistent,
		Headers:      headers,
		Body:         msg.Payload,
	})
}

// Subscribe binds a queue named "<group>.<topic>" to the exchange and starts
// consuming in a background goroutine. Cancel ctx to stop.
// On handler failure the message is republished with an incremented x-retry-count
// header and the original is acked (controlled retry). Once the count reaches
// maxRetries the message is nacked without requeue — the DLQ exchange captures it.
func (b *Broker) Subscribe(ctx context.Context, topic, group string, handlers ...broker.Handler) error {
	queueName := group + "." + topic

	q, err := b.channel.QueueDeclare(queueName, true, false, false, false, amqp.Table{
		"x-dead-letter-exchange": dlqExchange,
	})
	if err != nil {
		return fmt.Errorf("rabbitmq: declare queue: %w", err)
	}

	if err := b.channel.QueueBind(q.Name, topic, exchange, false, nil); err != nil {
		return fmt.Errorf("rabbitmq: bind queue: %w", err)
	}

	deliveries, err := b.channel.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("rabbitmq: consume: %w", err)
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case d, ok := <-deliveries:
				if !ok {
					return
				}

				count := retryCount(d.Headers)

				headers := make(map[string]string, len(d.Headers))
				for k, v := range d.Headers {
					if s, ok := v.(string); ok {
						headers[k] = s
					}
				}
				msg := broker.Message{
					Topic:   topic,
					Payload: d.Body,
					Headers: headers,
				}

				failed := false
				for _, h := range handlers {
					if err := h(ctx, msg); err != nil {
						failed = true
						break
					}
				}

				if !failed {
					d.Ack(false)
					continue
				}

				if count >= b.maxRetries {
					// Retry budget exhausted — route to DLQ and stop requeuing.
					logger.Error("rabbitmq: dead-lettering after max retries: topic=", topic, " group=", group)
					d.Nack(false, false)
					continue
				}

				// Republish with an incremented retry count, then ack the original.
				// This keeps the retry count visible in the message header and avoids
				// the broker's own requeue (which resets the dead-letter path).
				newHeaders := make(amqp.Table, len(d.Headers)+1)
				for k, v := range d.Headers {
					newHeaders[k] = v
				}
				newHeaders[retryHeader] = int32(count + 1)

				if err := b.channel.PublishWithContext(ctx, exchange, topic, false, false, amqp.Publishing{
					ContentType:  "application/octet-stream",
					DeliveryMode: amqp.Persistent,
					Headers:      newHeaders,
					Body:         d.Body,
				}); err != nil {
					logger.Error("rabbitmq: failed to republish for retry: ", err.Error())
				}
				d.Ack(false)
			}
		}
	}()

	return nil
}

func (b *Broker) Close() error {
	if err := b.channel.Close(); err != nil {
		return err
	}
	return b.conn.Close()
}

func retryCount(headers amqp.Table) int {
	v, ok := headers[retryHeader]
	if !ok {
		return 0
	}
	if count, ok := v.(int32); ok {
		return int(count)
	}
	return 0
}

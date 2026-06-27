package rabbitmq

import (
	"context"
	"fmt"

	"github.com/BryanMwangi/pine/logger"
	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/netstatus"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/offline"
)

const (
	exchange    = "tabibu"
	dlqExchange = "tabibu.dlq"
	retryHeader = "x-retry-count"
)

type rabbitBroker struct {
	conn       *amqp.Connection
	channel    *amqp.Channel
	maxRetries int
}

var _ broker.Broker = (*rabbitBroker)(nil)

// New returns a broker.Broker backed by RabbitMQ. If q and mon are both non-nil
// the Publish path is wrapped in an offline queue that buffers messages to SQLite
// when connectivity is lost. Subscribe and Close always delegate directly.
func New(url string, maxRetries int, q *offline.Queue, mon *netstatus.Monitor) (broker.Broker, error) {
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

	if err := ch.ExchangeDeclare(dlqExchange, "topic", true, false, false, false, nil); err != nil {
		conn.Close()
		return nil, fmt.Errorf("rabbitmq: declare dlq exchange: %w", err)
	}

	b := &rabbitBroker{conn: conn, channel: ch, maxRetries: maxRetries}
	if q != nil && mon != nil {
		return offline.NewBrokerQueue(q, b, mon), nil
	}
	return b, nil
}

func (b *rabbitBroker) Publish(ctx context.Context, msg broker.Message) error {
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

func (b *rabbitBroker) Subscribe(ctx context.Context, topic, group string, handlers ...broker.Handler) error {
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
					logger.Error("rabbitmq: dead-lettering after max retries: topic=", topic, " group=", group)
					d.Nack(false, false)
					continue
				}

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

func (b *rabbitBroker) Close() error {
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

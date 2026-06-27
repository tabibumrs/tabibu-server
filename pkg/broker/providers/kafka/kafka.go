package kafka

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/BryanMwangi/pine/logger"
	kafkago "github.com/segmentio/kafka-go"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker"
)

type Broker struct {
	brokers    []string
	writer     *kafkago.Writer
	maxRetries int
}

func New(url string, maxRetries int) *Broker {
	addrs := strings.Split(url, ",")
	return &Broker{
		brokers:    addrs,
		maxRetries: maxRetries,
		writer: &kafkago.Writer{
			Addr:     kafkago.TCP(addrs...),
			Balancer: &kafkago.LeastBytes{},
		},
	}
}

func (b *Broker) Publish(ctx context.Context, msg broker.Message) error {
	headers := make([]kafkago.Header, 0, len(msg.Headers))
	for k, v := range msg.Headers {
		headers = append(headers, kafkago.Header{Key: k, Value: []byte(v)})
	}

	return b.writer.WriteMessages(ctx, kafkago.Message{
		Topic:   msg.Topic,
		Key:     msg.Key,
		Value:   msg.Payload,
		Headers: headers,
	})
}

// Subscribe creates a consumer group reader for the topic and starts consuming
// in a background goroutine. Cancel ctx to stop.
// Offsets are committed via FetchMessage + CommitMessages so the offset only
// advances when every handler succeeds. After maxRetries the message is
// committed (skipped) and forwarded to a "<topic>.dlq" topic so it is not lost.
func (b *Broker) Subscribe(ctx context.Context, topic, group string, handlers ...broker.Handler) error {
	r := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers: b.brokers,
		Topic:   topic,
		GroupID: group,
	})

	// Track per-message failure counts for the lifetime of this consumer.
	// Key: "partition:offset". Resets on process restart — acceptable for
	// the current use case; use a persistent store for stricter guarantees.
	var failures sync.Map

	go func() {
		defer r.Close()
		for {
			m, err := r.FetchMessage(ctx)
			if err != nil {
				return
			}

			key := fmt.Sprintf("%d:%d", m.Partition, m.Offset)

			headers := make(map[string]string, len(m.Headers))
			for _, h := range m.Headers {
				headers[h.Key] = string(h.Value)
			}
			msg := broker.Message{
				Topic:   m.Topic,
				Key:     m.Key,
				Payload: m.Value,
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
				r.CommitMessages(ctx, m)
				failures.Delete(key)
				continue
			}

			count := 0
			if v, ok := failures.Load(key); ok {
				count = v.(int)
			}

			if count >= b.maxRetries {
				// Commit to advance past the poison message, then forward to DLQ topic.
				r.CommitMessages(ctx, m)
				failures.Delete(key)
				logger.Error("kafka: dead-lettering after max retries: topic=", topic, " group=", group)
				_ = b.writer.WriteMessages(ctx, kafkago.Message{
					Topic: topic + ".dlq",
					Key:   m.Key,
					Value: m.Value,
				})
				continue
			}

			failures.Store(key, count+1)
			// Offset not committed — broker re-delivers on next fetch.
		}
	}()

	return nil
}

func (b *Broker) Close() error {
	return b.writer.Close()
}

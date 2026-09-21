package kafka

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/BryanMwangi/pine/logger"
	kafkago "github.com/segmentio/kafka-go"

	"github.com/tabibumrs/tabibu-server/pkg/broker"
	"github.com/tabibumrs/tabibu-server/pkg/netstatus"
	"github.com/tabibumrs/tabibu-server/pkg/offline"
)

type kafkaBroker struct {
	brokers    []string
	writer     *kafkago.Writer
	maxRetries int
}

var _ broker.Broker = (*kafkaBroker)(nil)

// New returns a broker.Broker backed by Kafka. If q and mon are both non-nil
// the Publish path is wrapped in an offline queue that buffers messages to SQLite
// when connectivity is lost. Subscribe and Close always delegate directly.
func New(url string, maxRetries int, q *offline.Queue, mon *netstatus.Monitor) broker.Broker {
	addrs := strings.Split(url, ",")
	b := &kafkaBroker{
		brokers:    addrs,
		maxRetries: maxRetries,
		writer: &kafkago.Writer{
			Addr:     kafkago.TCP(addrs...),
			Balancer: &kafkago.LeastBytes{},
		},
	}
	if q != nil && mon != nil {
		return offline.NewBrokerQueue(q, b, mon)
	}
	return b
}

func (b *kafkaBroker) Publish(ctx context.Context, msg broker.Message) error {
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

func (b *kafkaBroker) Subscribe(ctx context.Context, topic, group string, handlers ...broker.Handler) error {
	r := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers: b.brokers,
		Topic:   topic,
		GroupID: group,
	})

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
				r.CommitMessages(ctx, m)
				failures.Delete(key)
				logger.Error("kafka: dead-lettering after max retries: topic=", topic, " group=", group)
				if err := b.writer.WriteMessages(ctx, kafkago.Message{
					Topic: topic + ".dlq",
					Key:   m.Key,
					Value: m.Value,
				}); err != nil {
					logger.Error("kafka: dlq write failed, message lost: topic=", topic, " group=", group, " err=", err)
				}
				continue
			}

			failures.Store(key, count+1)
		}
	}()

	return nil
}

func (b *kafkaBroker) Close() error {
	return b.writer.Close()
}

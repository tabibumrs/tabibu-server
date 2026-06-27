package watermillsqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	wmsqlitemodernc "github.com/ThreeDotsLabs/watermill-sqlite/wmsqlitemodernc"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/google/uuid"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker"
)

type sqliteBroker struct {
	pub message.Publisher
	db  *sql.DB
}

var _ broker.Broker = (*sqliteBroker)(nil)

// New returns a broker.Broker backed by the shared SQLite connection.
// Intended for single-server deployments that don't need a separate broker service.
// Offline wrapping is not applied — SQLite is always local and never "offline".
func New(db *sql.DB) (broker.Broker, error) {
	pub, err := wmsqlitemodernc.NewPublisher(db, wmsqlitemodernc.PublisherOptions{
		InitializeSchema: true,
	})
	if err != nil {
		return nil, fmt.Errorf("watermillsqlite: publisher: %w", err)
	}
	return &sqliteBroker{pub: pub, db: db}, nil
}

func (b *sqliteBroker) Publish(_ context.Context, msg broker.Message) error {
	payload, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return b.pub.Publish(msg.Topic, message.NewMessage(uuid.New().String(), payload))
}

func (b *sqliteBroker) Subscribe(ctx context.Context, topic, group string, handlers ...broker.Handler) error {
	sub, err := wmsqlitemodernc.NewSubscriber(b.db, wmsqlitemodernc.SubscriberOptions{
		InitializeSchema:     true,
		ConsumerGroupMatcher: wmsqlitemodernc.NewStaticConsumerGroupMatcher(group),
	})
	if err != nil {
		return fmt.Errorf("watermillsqlite: subscriber(%s/%s): %w", topic, group, err)
	}

	msgs, err := sub.Subscribe(ctx, topic)
	if err != nil {
		return fmt.Errorf("watermillsqlite: subscribe(%s/%s): %w", topic, group, err)
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-msgs:
				if !ok {
					return
				}
				var bmsg broker.Message
				if err := json.Unmarshal(msg.Payload, &bmsg); err != nil {
					msg.Nack()
					continue
				}
				failed := false
				for _, h := range handlers {
					if err := h(ctx, bmsg); err != nil {
						failed = true
						break
					}
				}
				if failed {
					msg.Nack()
				} else {
					msg.Ack()
				}
			}
		}
	}()

	return nil
}

func (b *sqliteBroker) Close() error {
	return b.pub.Close()
}

package offline

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	wmsqlitemodernc "github.com/ThreeDotsLabs/watermill-sqlite/wmsqlitemodernc"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
)

const topicPoison = "offline_poison"

// ErrOffline is returned by queue handlers when the network is unavailable.
// It is intentionally excluded from retry counting and poison-queue routing:
// the message stays in the queue indefinitely until connectivity is restored,
// and only real delivery failures (provider errors) count toward MaxRetries.
var ErrOffline = errors.New("offline")

// Queue is the shared watermill-sqlite bus. It is constructed from the
// always-present db.DB.SQLite connection so it shares the same file as the
// local caching layer. Each provider registers its own handler via Register().
type Queue struct {
	db        *sql.DB
	publisher message.Publisher
	sub       message.Subscriber
	router    *message.Router
}

func New(sqliteDB *sql.DB, maxRetries int, retryInterval time.Duration) (*Queue, error) {
	pub, err := wmsqlitemodernc.NewPublisher(sqliteDB, wmsqlitemodernc.PublisherOptions{
		InitializeSchema: true,
	})
	if err != nil {
		return nil, fmt.Errorf("offline: publisher: %w", err)
	}

	sub, err := wmsqlitemodernc.NewSubscriber(sqliteDB, wmsqlitemodernc.SubscriberOptions{
		InitializeSchema: true,
	})
	if err != nil {
		return nil, fmt.Errorf("offline: subscriber: %w", err)
	}

	router, err := message.NewRouter(message.RouterConfig{}, watermill.NopLogger{})
	if err != nil {
		return nil, fmt.Errorf("offline: router: %w", err)
	}

	// ErrOffline is excluded from both retry counting and poison-queue routing.
	// The message bounces back to the SQLite queue and is re-delivered once the
	// subscriber's PollInterval fires again. Only real provider errors (e.g.
	// Twilio 400, S3 403) consume the retry budget and eventually poison-queue.
	isOffline := func(err error) bool { return errors.Is(err, ErrOffline) }

	poisonMW, err := middleware.PoisonQueueWithFilter(pub, topicPoison, func(err error) bool {
		return !isOffline(err)
	})
	if err != nil {
		return nil, fmt.Errorf("offline: poison queue middleware: %w", err)
	}

	router.AddMiddleware(
		middleware.Retry{
			MaxRetries:      maxRetries,
			InitialInterval: retryInterval,
			MaxInterval:     30 * time.Minute,
			Multiplier:      2.0,
			ShouldRetry: func(p middleware.RetryParams) bool {
				return !isOffline(p.Err)
			},
		}.Middleware,
		poisonMW,
	)

	return &Queue{
		db:        sqliteDB,
		publisher: pub,
		sub:       sub,
		router:    router,
	}, nil
}

// Register adds a handler for a topic. Called by each New*Queue function when
// the respective provider is initialised with offline support.
func (q *Queue) Register(name, topic string, handler message.NoPublishHandlerFunc) {
	q.router.AddConsumerHandler(name, topic, q.sub, handler)
}

// Publish enqueues a message to a topic.
func (q *Queue) Publish(topic string, msg *message.Message) error {
	return q.publisher.Publish(topic, msg)
}

// IsDrained reports whether the topic has no unconsumed messages.
// Used before routing a new call directly to the real provider, to ensure
// FIFO ordering is preserved across the offline → online transition.
func (q *Queue) IsDrained(topic string) bool {
	tableName := "watermill_" + topic
	offsetsTable := "watermill_offsets_" + topic
	var count int
	err := q.db.QueryRow(fmt.Sprintf(
		`SELECT COUNT(*) FROM '%s' WHERE "offset" > `+
			`(SELECT COALESCE(MAX(offset_acked), 0) FROM '%s' WHERE consumer_group = 'default')`,
		tableName, offsetsTable,
	)).Scan(&count)
	if err != nil {
		// table doesn't exist yet — nothing queued
		return true
	}
	return count == 0
}

// Run starts the watermill router. Blocks until ctx is cancelled.
func (q *Queue) Run(ctx context.Context) error {
	return q.router.Run(ctx)
}

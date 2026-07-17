package broker

import (
	"context"
	"fmt"
	"time"

	"github.com/BryanMwangi/pine/logger"
)

const (
	subscribeMaxAttempts = 3
	subscribeBaseBackoff = 5 * time.Second
	subscribeBackoffMult = 3 // staggered: attempts land at 5s, then 15s after
	// the first failure. Runs once at startup (RegisterSubscriptions, called
	// synchronously before the HTTP server starts listening), so this still
	// keeps total worst-case delay to well under a minute.
)

// SubscribeWithRetry calls b.Subscribe up to subscribeMaxAttempts times with
// staggered backoff between attempts, so a broker that isn't reachable yet at
// startup (e.g. still coming up in the same docker-compose) doesn't take the
// whole server down — callers should log (not panic) if every attempt still
// fails; see modules/patients and modules/notifications RegisterSubscriptions
// for the caller-side convention.
func SubscribeWithRetry(ctx context.Context, b Broker, topic, group string, handlers ...Handler) error {
	backoff := subscribeBaseBackoff
	var lastErr error
	for attempt := 1; attempt <= subscribeMaxAttempts; attempt++ {
		lastErr = b.Subscribe(ctx, topic, group, handlers...)
		if lastErr == nil {
			return nil
		}
		if attempt == subscribeMaxAttempts {
			break
		}
		logger.Warning(fmt.Sprintf("broker: subscribe %q (attempt %d/%d) failed: %v — retrying in %s",
			topic, attempt, subscribeMaxAttempts, lastErr, backoff))
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}
		backoff *= subscribeBackoffMult
	}
	return fmt.Errorf("broker: subscribe %q: giving up after %d attempts: %w", topic, subscribeMaxAttempts, lastErr)
}

package middlewares

import (
	"log/slog"
	"math"
	"time"

	"github.com/BryanMwangi/pine"
)

// RequestLogger writes one structured JSON log line per request to log,
// via the canonical post-next() pattern (Pine's own
// Examples/MiddlewareExample/main.go): status/content-type are only known
// once the handler chain has finished. Deliberately excludes request/response
// body and headers — those are exactly where PHI or bearer tokens would leak
// into logs, and the roadmap requires "never log PHI".
func RequestLogger(log *slog.Logger) pine.Middleware {
	return func(next pine.Handler) pine.Handler {
		return func(c *pine.Ctx) error {
			path := c.Request.URL.Path
			if path == "/health" || path == "/metrics" {
				return next(c)
			}

			start := time.Now()
			err := next(c)

			userID := ""
			if claims, ok := CurrentUser(c); ok {
				userID = claims.UserID
			}

			log.Info("request",
				"method", c.Method,
				"path", path,
				"status", c.Response.StatusCode(),
				"latency_ms", math.Round(time.Since(start).Seconds()*1000*1000)/1000,
				"user_id", userID,
				"request_id", CurrentRequestID(c),
			)

			return err
		}
	}
}

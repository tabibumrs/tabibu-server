package middlewares

import (
	"github.com/BryanMwangi/pine"
	"github.com/google/uuid"
)

const requestIDKey = "request_id"

// RequestIDHeader is the header inbound requests may set to propagate an
// existing request ID (e.g. from a reverse proxy) and the header the
// response always carries back.
const RequestIDHeader = "X-Request-ID"

// RequestID stashes a request ID via Ctx.Locals for downstream middleware
// (RequestLogger, Metrics) and handlers to read — same storage mechanism
// Authenticate already uses for claims (see auth_middleware.go). An inbound
// X-Request-ID is respected rather than always overwritten.
func RequestID() pine.Middleware {
	return func(next pine.Handler) pine.Handler {
		return func(c *pine.Ctx) error {
			id := c.Header(RequestIDHeader)
			if id == "" {
				id = uuid.New().String()
			}
			c.Locals(requestIDKey, id)
			c.Set(RequestIDHeader, id)
			return next(c)
		}
	}
}

// CurrentRequestID reads the ID set by RequestID.
func CurrentRequestID(c *pine.Ctx) string {
	id, _ := c.Locals(requestIDKey).(string)
	return id
}

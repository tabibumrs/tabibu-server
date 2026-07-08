package middlewares

import (
	"strconv"
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/metrics"
)

// Metrics records request duration and count into the Prometheus vectors
// exposed at /metrics. Kept separate from RequestLogger (single
// responsibility) even though both use the same post-next() pattern.
func Metrics() pine.Middleware {
	return func(next pine.Handler) pine.Handler {
		return func(c *pine.Ctx) error {
			path := c.Request.URL.Path
			if path == "/health" || path == "/metrics" {
				return next(c)
			}

			start := time.Now()
			err := next(c)

			route := metrics.NormalizeRoute(path)
			status := strconv.Itoa(c.Response.StatusCode())
			elapsed := time.Since(start).Seconds()

			metrics.RequestDuration.WithLabelValues(c.Method, route, status).Observe(elapsed)
			metrics.RequestsTotal.WithLabelValues(c.Method, route, status).Inc()

			return err
		}
	}
}

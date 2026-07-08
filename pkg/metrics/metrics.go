// Package metrics exposes Prometheus collectors for HTTP requests and DB
// query durations. It requires no external Prometheus server — /metrics
// (wired in cmd/server.go) just serves the standard text-exposition format;
// scraping it is optional.
package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"gorm.io/gorm"
)

var (
	RequestDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name: "tabibu_http_request_duration_seconds",
		Help: "HTTP request latency in seconds.",
	}, []string{"method", "route", "status"})

	RequestsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "tabibu_http_requests_total",
		Help: "Total HTTP requests processed.",
	}, []string{"method", "route", "status"})

	DBQueryDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name: "tabibu_db_query_duration_seconds",
		Help: "GORM query latency in seconds.",
	}, []string{"operation", "table"})
)

func init() {
	prometheus.MustRegister(RequestDuration, RequestsTotal, DBQueryDuration)
}

const startKey = "metrics:start"

// RegisterGORMCallbacks wires DBQueryDuration into every GORM operation via
// the standard Before/After callback hooks — no repo-file changes needed.
func RegisterGORMCallbacks(db *gorm.DB) {
	before := func(d *gorm.DB) { d.InstanceSet(startKey, time.Now()) }
	after := func(op string) func(*gorm.DB) {
		return func(d *gorm.DB) {
			v, ok := d.InstanceGet(startKey)
			if !ok {
				return
			}
			start, ok := v.(time.Time)
			if !ok {
				return
			}
			DBQueryDuration.WithLabelValues(op, d.Statement.Table).Observe(time.Since(start).Seconds())
		}
	}

	// db.Callback().Create()/.Query()/etc. return an unexported *gorm
	// processor type, so each operation is wired inline rather than through
	// a shared helper parameterized on that type.
	_ = db.Callback().Create().Before("gorm:create").Register("metrics:before_create", before)
	_ = db.Callback().Create().After("gorm:create").Register("metrics:after_create", after("create"))

	_ = db.Callback().Query().Before("gorm:query").Register("metrics:before_query", before)
	_ = db.Callback().Query().After("gorm:query").Register("metrics:after_query", after("query"))

	_ = db.Callback().Update().Before("gorm:update").Register("metrics:before_update", before)
	_ = db.Callback().Update().After("gorm:update").Register("metrics:after_update", after("update"))

	_ = db.Callback().Delete().Before("gorm:delete").Register("metrics:before_delete", before)
	_ = db.Callback().Delete().After("gorm:delete").Register("metrics:after_delete", after("delete"))

	_ = db.Callback().Row().Before("gorm:row").Register("metrics:before_row", before)
	_ = db.Callback().Row().After("gorm:row").Register("metrics:after_row", after("row"))

	_ = db.Callback().Raw().Before("gorm:raw").Register("metrics:before_raw", before)
	_ = db.Callback().Raw().After("gorm:raw").Register("metrics:after_raw", after("raw"))
}

package metrics

import (
	"math"
	"sort"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

// Snapshot is the compact view of server health the admin Resources
// dashboard renders — computed here from the Prometheus registry (plus the
// host reading) so the app never parses the text exposition format.
type Snapshot struct {
	Time     time.Time `json:"t"`
	Host     Host      `json:"host"`
	Process  Process   `json:"process"`
	Database Database  `json:"database"`
	HTTP     HTTP      `json:"http"`
}

type Process struct {
	// CPUPct is this process's share of the whole machine (all cores).
	CPUPct     float64   `json:"cpu_pct"`
	RSS        float64   `json:"rss"`
	Heap       float64   `json:"heap"`
	Goroutines float64   `json:"goroutines"`
	OpenFDs    float64   `json:"open_fds"`
	MaxFDs     float64   `json:"max_fds"`
	StartedAt  time.Time `json:"started_at"`
}

type Database struct {
	Up         bool        `json:"up"`
	Open       float64     `json:"open"`
	InUse      float64     `json:"in_use"`
	Idle       float64     `json:"idle"`
	MaxOpen    float64     `json:"max_open"`
	WaitCount  float64     `json:"wait_count"`
	WaitMs     float64     `json:"wait_ms"`
	QueryP95Ms float64     `json:"query_p95_ms"`
	SlowTables []SlowTable `json:"slow_tables,omitempty"`
}

type SlowTable struct {
	Table string  `json:"table"`
	Op    string  `json:"op"`
	P95Ms float64 `json:"p95_ms"`
	Count uint64  `json:"count"`
}

type HTTP struct {
	// RPM, ErrorPct and P95Ms cover a rolling window (the last minute, see
	// sampler.go) so a 1 s sample rate doesn't turn them into noise; P95Ms
	// falls back to the since-start figure when no request arrived in it.
	RPM        float64     `json:"rpm"`
	ErrorPct   float64     `json:"error_pct"`
	P95Ms      float64     `json:"p95_ms"`
	SlowRoutes []SlowRoute `json:"slow_routes,omitempty"`
}

type SlowRoute struct {
	Method string  `json:"method"`
	Route  string  `json:"route"`
	P95Ms  float64 `json:"p95_ms"`
	Count  uint64  `json:"count"`
	Errors uint64  `json:"errors"`
}

// histogram is cumulative bucket counts keyed by upper bound, plus a total
// count — enough to estimate a quantile and to diff two readings.
type histogram struct {
	bounds []float64
	counts []uint64
	total  uint64
}

func (h *histogram) add(m *dto.Histogram) {
	if h.bounds == nil {
		for _, b := range m.GetBucket() {
			h.bounds = append(h.bounds, b.GetUpperBound())
		}
		h.counts = make([]uint64, len(h.bounds))
	}
	for i, b := range m.GetBucket() {
		if i < len(h.counts) {
			h.counts[i] += b.GetCumulativeCount()
		}
	}
	h.total += m.GetSampleCount()
}

// minus returns h − prev (the observations between two readings).
func (h histogram) minus(prev histogram) histogram {
	if len(prev.counts) != len(h.counts) {
		return h
	}
	out := histogram{bounds: h.bounds, counts: make([]uint64, len(h.counts)), total: h.total - prev.total}
	for i := range h.counts {
		out.counts[i] = h.counts[i] - prev.counts[i]
	}
	return out
}

// quantileMs estimates the q-quantile in milliseconds by linear
// interpolation within the bucket that crosses it — the same approach as
// PromQL's histogram_quantile.
func (h histogram) quantileMs(q float64) float64 {
	if h.total == 0 || len(h.bounds) == 0 {
		return 0
	}
	rank := q * float64(h.total)
	lower, lowerCount := 0.0, uint64(0)
	for i, upper := range h.bounds {
		c := h.counts[i]
		if float64(c) >= rank {
			if math.IsInf(upper, 1) {
				return lower * 1000
			}
			inBucket := float64(c - lowerCount)
			if inBucket == 0 {
				return upper * 1000
			}
			frac := (rank - float64(lowerCount)) / inBucket
			return (lower + (upper-lower)*frac) * 1000
		}
		lower, lowerCount = upper, c
	}
	return lower * 1000
}

// reading is one raw pass over the registry, kept between samples so rates
// and per-interval quantiles can be computed as differences.
type reading struct {
	at          time.Time
	requests    uint64
	errors      uint64
	httpHist    histogram
	dbHist      histogram
	processCPU  float64
	routes      map[string]*routeAgg
	tables      map[string]*histogram
	snapshotRaw Snapshot
}

type routeAgg struct {
	method, route string
	hist          histogram
	errors        uint64
}

func labels(m *dto.Metric) map[string]string {
	out := make(map[string]string, len(m.GetLabel()))
	for _, l := range m.GetLabel() {
		out[l.GetName()] = l.GetValue()
	}
	return out
}

func gaugeOrCounter(m *dto.Metric) float64 {
	if g := m.GetGauge(); g != nil {
		return g.GetValue()
	}
	if c := m.GetCounter(); c != nil {
		return c.GetValue()
	}
	return 0
}

// read gathers the default registry once.
func read(g prometheus.Gatherer) reading {
	r := reading{at: time.Now(), routes: map[string]*routeAgg{}, tables: map[string]*histogram{}}
	families, err := g.Gather()
	if err != nil {
		return r
	}
	s := &r.snapshotRaw
	for _, f := range families {
		name := f.GetName()
		for _, m := range f.GetMetric() {
			switch name {
			case "tabibu_http_requests_total":
				n := uint64(m.GetCounter().GetValue())
				r.requests += n
				if strings.HasPrefix(labels(m)["status"], "5") {
					r.errors += n
				}
			case "tabibu_http_request_duration_seconds":
				l := labels(m)
				r.httpHist.add(m.GetHistogram())
				key := l["method"] + " " + l["route"]
				agg, ok := r.routes[key]
				if !ok {
					agg = &routeAgg{method: l["method"], route: l["route"]}
					r.routes[key] = agg
				}
				agg.hist.add(m.GetHistogram())
				if strings.HasPrefix(l["status"], "5") {
					agg.errors += m.GetHistogram().GetSampleCount()
				}
			case "tabibu_db_query_duration_seconds":
				l := labels(m)
				r.dbHist.add(m.GetHistogram())
				key := l["operation"] + " " + l["table"]
				h, ok := r.tables[key]
				if !ok {
					h = &histogram{}
					r.tables[key] = h
				}
				h.add(m.GetHistogram())
			case "go_sql_open_connections":
				s.Database.Open = gaugeOrCounter(m)
			case "go_sql_in_use_connections":
				s.Database.InUse = gaugeOrCounter(m)
			case "go_sql_idle_connections":
				s.Database.Idle = gaugeOrCounter(m)
			case "go_sql_max_open_connections":
				s.Database.MaxOpen = gaugeOrCounter(m)
			case "go_sql_wait_count_total":
				s.Database.WaitCount = gaugeOrCounter(m)
			case "go_sql_wait_duration_seconds_total":
				s.Database.WaitMs = gaugeOrCounter(m) * 1000
			case "process_cpu_seconds_total":
				r.processCPU = gaugeOrCounter(m)
			case "process_resident_memory_bytes":
				s.Process.RSS = gaugeOrCounter(m)
			case "go_memstats_heap_alloc_bytes":
				s.Process.Heap = gaugeOrCounter(m)
			case "go_goroutines":
				s.Process.Goroutines = gaugeOrCounter(m)
			case "process_open_fds":
				s.Process.OpenFDs = gaugeOrCounter(m)
			case "process_max_fds":
				s.Process.MaxFDs = gaugeOrCounter(m)
			case "process_start_time_seconds":
				sec := gaugeOrCounter(m)
				s.Process.StartedAt = time.Unix(int64(sec), 0)
			}
		}
	}
	return r
}

// summarize turns the current reading into a Snapshot. prev is the
// previous sample (process CPU % is per sample, so it tracks the host CPU
// figure beside it); win is the oldest reading in the rolling window, which
// the traffic and query figures are measured against. withLists adds the
// slow-route/slow-table rankings, which the sampler only sends once a minute.
func summarize(cur, prev, win reading, host Host, withLists bool) Snapshot {
	s := cur.snapshotRaw
	s.Time = cur.at
	s.Host = host

	if elapsed := cur.at.Sub(prev.at).Seconds(); !prev.at.IsZero() && elapsed > 0 && host.Cores > 0 {
		s.Process.CPUPct = (cur.processCPU - prev.processCPU) / elapsed / float64(host.Cores) * 100
	}
	if elapsed := cur.at.Sub(win.at).Seconds(); !win.at.IsZero() && elapsed > 0 {
		reqDelta := cur.requests - win.requests
		s.HTTP.RPM = float64(reqDelta) / elapsed * 60
		if reqDelta > 0 {
			s.HTTP.ErrorPct = float64(cur.errors-win.errors) / float64(reqDelta) * 100
		}
		if window := cur.httpHist.minus(win.httpHist); window.total > 0 {
			s.HTTP.P95Ms = window.quantileMs(0.95)
		}
		if dbWindow := cur.dbHist.minus(win.dbHist); dbWindow.total > 0 {
			s.Database.QueryP95Ms = dbWindow.quantileMs(0.95)
		}
	}
	if s.HTTP.P95Ms == 0 {
		s.HTTP.P95Ms = cur.httpHist.quantileMs(0.95)
	}
	if s.Database.QueryP95Ms == 0 {
		s.Database.QueryP95Ms = cur.dbHist.quantileMs(0.95)
	}

	if withLists {
		s.HTTP.SlowRoutes = slowRoutes(cur.routes, 5)
		s.Database.SlowTables = slowTables(cur.tables, 3)
	}
	return s
}

func slowRoutes(routes map[string]*routeAgg, n int) []SlowRoute {
	out := make([]SlowRoute, 0, len(routes))
	for _, a := range routes {
		if a.hist.total == 0 {
			continue
		}
		out = append(out, SlowRoute{
			Method: a.method,
			Route:  a.route,
			P95Ms:  a.hist.quantileMs(0.95),
			Count:  a.hist.total,
			Errors: a.errors,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].P95Ms > out[j].P95Ms })
	if len(out) > n {
		out = out[:n]
	}
	return out
}

func slowTables(tables map[string]*histogram, n int) []SlowTable {
	out := make([]SlowTable, 0, len(tables))
	for key, h := range tables {
		if h.total == 0 {
			continue
		}
		op, table, _ := strings.Cut(key, " ")
		if table == "" {
			continue
		}
		out = append(out, SlowTable{Table: table, Op: op, P95Ms: h.quantileMs(0.95), Count: h.total})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].P95Ms > out[j].P95Ms })
	if len(out) > n {
		out = out[:n]
	}
	return out
}

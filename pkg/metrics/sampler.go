package metrics

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// The sampler ticks every second so the dashboard's live figures (CPU,
// memory, traffic) feel live; the slower things ride on every n-th tick.
const (
	// HistoryLen is how many chart points the sampler remembers — one every
	// historyEvery ticks, so 60 × 10 s ≈ 10 minutes for the sparklines and
	// traffic chart without redrawing 600 points a second.
	HistoryLen   = 60
	historyEvery = 10
	// pingEvery spaces out the database round trip — reachability doesn't
	// need a per-second check.
	pingEvery = 10
	// listsEvery: the slow-route/slow-table rankings, once a minute.
	listsEvery = 60
	// windowLen is how many past readings the rolling traffic/query figures
	// are measured over (≈ 1 minute), so they don't jitter at 1 s.
	windowLen = 60
)

// Point is one sample in the history the dashboard charts.
type Point struct {
	T   time.Time `json:"t"`
	CPU float64   `json:"cpu"`
	Mem float64   `json:"mem"`
	RPM float64   `json:"rpm"`
	P95 float64   `json:"p95"`
}

// Sampler takes one reading every interval and fans it out to every
// subscriber (one per open admin metrics socket). Reference-counted: it
// only runs while at least one subscriber exists, so an idle server with no
// admin watching does no sampling at all, and ten admins watching cost the
// same as one. The history buffer survives a stop, so a quick reconnect
// still gets a filled chart.
type Sampler struct {
	interval time.Duration
	gatherer prometheus.Gatherer
	mu       sync.Mutex
	subs     map[int]chan []byte
	nextSub  int
	cancel   context.CancelFunc
	last     Snapshot
	lists    Snapshot // last snapshot carrying the slow lists
	history  []Point
	prev     reading
	window   []reading // oldest first; light copies (no per-route/table maps)
	dbUp     bool
	tick     int
	pinger   func(context.Context) error
}

// Live is the process-wide sampler the admin metrics socket uses.
var Live = NewSampler(time.Second, prometheus.DefaultGatherer)

func NewSampler(interval time.Duration, g prometheus.Gatherer) *Sampler {
	return &Sampler{interval: interval, gatherer: g, subs: map[int]chan []byte{}}
}

// SetDBPinger gives the sampler a way to report whether the database
// answers (Database.Up) — set once from cmd/server.go.
func (s *Sampler) SetDBPinger(fn func(context.Context) error) {
	s.mu.Lock()
	s.pinger = fn
	s.mu.Unlock()
}

// Subscribe registers a subscriber, starting the sampler if it's the first.
// It returns the latest snapshot (with slow lists), the history so far, a
// channel of encoded `tick` messages, and an unsubscribe func that stops
// the sampler once the last subscriber leaves.
func (s *Sampler) Subscribe() (Snapshot, []Point, <-chan []byte, func()) {
	s.mu.Lock()
	if s.cancel == nil {
		// Take a reading now so the first snapshot isn't empty, then keep
		// sampling on the interval.
		s.sampleLocked(true, true, true)
		ctx, cancel := context.WithCancel(context.Background())
		s.cancel = cancel
		go s.run(ctx)
	}
	ch := make(chan []byte, 4)
	id := s.nextSub
	s.nextSub++
	s.subs[id] = ch

	snap := s.last
	snap.HTTP.SlowRoutes = s.lists.HTTP.SlowRoutes
	snap.Database.SlowTables = s.lists.Database.SlowTables
	history := append([]Point(nil), s.history...)
	s.mu.Unlock()

	return snap, history, ch, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if _, ok := s.subs[id]; !ok {
			return
		}
		delete(s.subs, id)
		close(ch)
		if len(s.subs) == 0 && s.cancel != nil {
			s.cancel()
			s.cancel = nil
		}
	}
}

func (s *Sampler) run(ctx context.Context) {
	t := time.NewTicker(s.interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.mu.Lock()
			s.tick++
			snap, point := s.sampleLocked(
				s.tick%listsEvery == 0, s.tick%pingEvery == 0, s.tick%historyEvery == 0,
			)
			// point is set only on ticks that add to the chart history, so
			// clients append exactly what a later snapshot would hold.
			msg, err := json.Marshal(struct {
				Type  string   `json:"type"`
				Data  Snapshot `json:"data"`
				Point *Point   `json:"point,omitempty"`
			}{"tick", snap, point})
			if err == nil {
				for _, ch := range s.subs {
					// A socket that isn't keeping up skips a tick rather
					// than stalling every other subscriber.
					select {
					case ch <- msg:
					default:
					}
				}
			}
			s.mu.Unlock()
		}
	}
}

// sampleLocked takes one reading and records it, returning the history
// point it added (nil unless withHistory). Caller holds s.mu. The host read
// and the occasional DB ping are both quick (a few ms), so holding the lock
// across them is fine.
func (s *Sampler) sampleLocked(withLists, withPing, withHistory bool) (Snapshot, *Point) {
	ctx, cancel := context.WithTimeout(context.Background(), 900*time.Millisecond)
	defer cancel()

	cur := read(s.gatherer)
	// After a stop the window is stale; measure from the fresh start instead.
	if len(s.window) > 0 && cur.at.Sub(s.window[len(s.window)-1].at) > 3*s.interval {
		s.window = nil
		s.prev = reading{}
	}
	win := cur
	if len(s.window) > 0 {
		win = s.window[0]
	}
	snap := summarize(cur, s.prev, win, readHost(ctx), withLists)
	if withPing {
		s.dbUp = s.pinger == nil || s.pinger(ctx) == nil
	}
	snap.Database.Up = s.dbUp
	s.prev = cur

	light := cur
	light.routes, light.tables = nil, nil
	s.window = append(s.window, light)
	if len(s.window) > windowLen {
		s.window = s.window[len(s.window)-windowLen:]
	}
	s.last = snap
	if withLists {
		s.lists = snap
	}
	if !withHistory {
		return snap, nil
	}

	memPct := 0.0
	if snap.Host.MemTotal > 0 {
		memPct = float64(snap.Host.MemUsed) / float64(snap.Host.MemTotal) * 100
	}
	point := Point{
		T: snap.Time, CPU: snap.Host.CPUPct, Mem: memPct, RPM: snap.HTTP.RPM, P95: snap.HTTP.P95Ms,
	}
	s.history = append(s.history, point)
	if len(s.history) > HistoryLen {
		s.history = s.history[len(s.history)-HistoryLen:]
	}
	return snap, &point
}

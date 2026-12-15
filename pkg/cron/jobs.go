package cron

import (
	"sort"
	"sync"
	"time"

	"github.com/tabibumrs/tabibu-server/pkg/enums"
)

// JobState is one background job's live state — kept in memory only (backup
// outcomes are already persisted in backup_records), so it resets on
// restart, which is fine for a live view.
type JobState struct {
	Name                string          `json:"name"`
	Status              enums.JobStatus `json:"status"`
	IntervalMs          int64           `json:"interval_ms"`
	LastStarted         *time.Time      `json:"last_started,omitempty"`
	LastFinished        *time.Time      `json:"last_finished,omitempty"`
	LastDurationMs      int64           `json:"last_duration_ms"`
	NextRun             *time.Time      `json:"next_run,omitempty"`
	LastError           *string         `json:"last_error,omitempty"`
	Runs                int             `json:"runs"`
	Failures            int             `json:"failures"`
	ConsecutiveFailures int             `json:"consecutive_failures"`
}

// Registry tracks every job registered with a Runner and notifies
// subscribers on each start/finish. A mutex-guarded map: a handful of jobs,
// no eviction wanted.
type Registry struct {
	mu        sync.Mutex
	jobs      map[string]*JobState
	intervals map[string]time.Duration
	subs      map[int]func(JobState)
	nextSub   int
}

// Jobs is the process-wide registry Runner writes to.
var Jobs = &Registry{
	jobs:      map[string]*JobState{},
	intervals: map[string]time.Duration{},
	subs:      map[int]func(JobState){},
}

func (r *Registry) add(name string, interval time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.intervals[name] = interval
	r.jobs[name] = &JobState{Name: name, Status: enums.JobStatusIdle, IntervalMs: interval.Milliseconds()}
}

func (r *Registry) started(name string) {
	now := time.Now()
	r.update(name, func(s *JobState) {
		s.Status = enums.JobStatusRunning
		s.LastStarted = &now
		s.NextRun = nil
	})
}

func (r *Registry) finished(name string, took time.Duration, err error) {
	now := time.Now()
	r.update(name, func(s *JobState) {
		s.Runs++
		s.LastFinished = &now
		s.LastDurationMs = took.Milliseconds()
		if err != nil {
			msg := err.Error()
			s.LastError = &msg
			s.Failures++
			s.ConsecutiveFailures++
			s.Status = enums.JobStatusFailed
			// Pine removes a job after retryAttempts consecutive failures
			// and never runs it again.
			if s.ConsecutiveFailures >= retryAttempts {
				s.Status = enums.JobStatusStopped
				return
			}
		} else {
			s.ConsecutiveFailures = 0
			s.Status = enums.JobStatusIdle
		}
		next := now.Add(r.intervals[name])
		s.NextRun = &next
	})
}

// update applies fn under the lock, then notifies subscribers outside it so
// a slow subscriber can't stall the job itself.
func (r *Registry) update(name string, fn func(*JobState)) {
	r.mu.Lock()
	s, ok := r.jobs[name]
	if !ok {
		r.mu.Unlock()
		return
	}
	fn(s)
	snapshot := *s
	subs := make([]func(JobState), 0, len(r.subs))
	for _, sub := range r.subs {
		subs = append(subs, sub)
	}
	r.mu.Unlock()
	for _, sub := range subs {
		sub(snapshot)
	}
}

// Snapshot returns every job's current state, sorted by name.
func (r *Registry) Snapshot() []JobState {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]JobState, 0, len(r.jobs))
	for _, s := range r.jobs {
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Subscribe calls fn with a job's new state on every start and finish until
// the returned func is called. fn must not block — it runs on the job's own
// goroutine.
func (r *Registry) Subscribe(fn func(JobState)) (unsubscribe func()) {
	r.mu.Lock()
	id := r.nextSub
	r.nextSub++
	r.subs[id] = fn
	r.mu.Unlock()
	return func() {
		r.mu.Lock()
		delete(r.subs, id)
		r.mu.Unlock()
	}
}

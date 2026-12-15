package cron

import (
	"time"

	pinecron "github.com/BryanMwangi/pine/cron"
)

// retryAttempts is Pine's own give-up point for a failing job (see New):
// after this many consecutive failures Pine removes the job, which the job
// registry reports as "stopped".
const retryAttempts = 15

// defaultInterval is how long a job declared without a Time sleeps between
// runs — an hour rather than Pine's own 5-minute default, so a job whose
// interval was forgotten doesn't run too often. Given to Pine through its
// BackgroundTimeout config option, so the tracked next-run time matches.
const defaultInterval = 1 * time.Hour

// Runner is the single start point for all background Pine cron jobs.
// Modules register their jobs via RegisterJobs; cmd.go calls Start once.
// Every job is tracked in Jobs (jobs.go) under the name it's registered
// with, so its live state can be observed.
type Runner struct {
	c *pinecron.Cron
}

func New() *Runner {
	return &Runner{
		c: pinecron.New(pinecron.Config{
			RestartOnError:    true,
			RetryAttempts:     retryAttempts,
			BackgroundTimeout: defaultInterval,
		}),
	}
}

// Register adds a job to the runner under a human-readable name (shown on
// the admin Resources dashboard). Must be called before Start — Pine
// snapshots the job list at start time; jobs added after are ignored.
func (r *Runner) Register(name string, job pinecron.Job) {
	interval := job.Time
	if interval <= 0 {
		interval = defaultInterval
	}
	Jobs.add(name, interval)
	fn := job.Fn
	r.c.AddJobs(pinecron.Job{
		Time: job.Time,
		Fn: func() error {
			Jobs.started(name)
			start := time.Now()
			err := fn()
			Jobs.finished(name, time.Since(start), err)
			return err
		},
	})
}

// Start launches all registered jobs in background goroutines. Call once,
// after all Register calls have completed.
func (r *Runner) Start() {
	r.c.Start()
}

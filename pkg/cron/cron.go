package cron

import pinecron "github.com/BryanMwangi/pine/cron"

// Runner is the single start point for all background Pine cron jobs.
// Modules register their jobs via RegisterJobs; cmd.go calls Start once.
type Runner struct {
	c *pinecron.Cron
}

func New() *Runner {
	return &Runner{
		c: pinecron.New(pinecron.Config{
			RestartOnError: true,
			RetryAttempts:  15,
		}),
	}
}

// Register adds jobs to the runner. Must be called before Start —
// Pine snapshots the job list at start time; jobs added after are ignored.
func (r *Runner) Register(jobs ...pinecron.Job) {
	r.c.AddJobs(jobs...)
}

// Start launches all registered jobs in background goroutines. Call once,
// after all RegisterJobs calls have completed.
func (r *Runner) Start() {
	r.c.Start()
}

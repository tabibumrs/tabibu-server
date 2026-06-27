package netstatus

import (
	"context"
	"sync/atomic"

	netstat "github.com/iamcalledrob/netstatus"
)

// Monitor wraps the platform-native network monitor with a simple IsOnline check.
type Monitor struct {
	online atomic.Bool
}

func New() *Monitor {
	return &Monitor{}
}

// Start subscribes to platform network events and blocks until ctx is cancelled.
// Run this in a goroutine: go netmon.Start(ctx).
func (m *Monitor) Start(ctx context.Context) error {
	mon := netstat.StartMonitor(ctx)
	m.online.Store(mon.Current(ctx).Available)
	mon.OnChange(func(s netstat.Status) {
		m.online.Store(s.Available)
	})
	<-ctx.Done()
	return ctx.Err()
}

// IsOnline returns the most recent known connectivity state.
func (m *Monitor) IsOnline() bool {
	return m.online.Load()
}

package metrics

import (
	"context"
	"os"
	"runtime"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
)

// Host is the machine the server runs on — not just this process. Read on
// demand by the admin metrics socket's sampler only; deliberately never
// registered on the public /metrics endpoint, so host details stay behind
// the admin:system:view privilege.
type Host struct {
	CPUPct    float64 `json:"cpu_pct"`
	Cores     int     `json:"cores"`
	MemUsed   uint64  `json:"mem_used"`
	MemTotal  uint64  `json:"mem_total"`
	DiskUsed  uint64  `json:"disk_used"`
	DiskTotal uint64  `json:"disk_total"`
	// Load1 is the 1-minute load average; 0 where the OS doesn't report one.
	Load1 float64 `json:"load1"`
}

// readHost samples the host. CPU is gopsutil's non-blocking
// cpu.Percent(0): usage since the previous call, so the first reading after
// start is against boot and every later one covers one sampler interval.
// Disk is the volume holding the server's working directory, where its
// database file, logs and local storage live by default.
func readHost(ctx context.Context) Host {
	h := Host{Cores: runtime.NumCPU()}
	if pct, err := cpu.PercentWithContext(ctx, 0, false); err == nil && len(pct) > 0 {
		h.CPUPct = pct[0]
	}
	if vm, err := mem.VirtualMemoryWithContext(ctx); err == nil {
		h.MemUsed, h.MemTotal = vm.Used, vm.Total
	}
	dir, err := os.Getwd()
	if err != nil {
		dir = "/"
	}
	if du, err := disk.UsageWithContext(ctx, dir); err == nil {
		h.DiskUsed, h.DiskTotal = du.Used, du.Total
	}
	if avg, err := load.AvgWithContext(ctx); err == nil {
		h.Load1 = avg.Load1
	}
	return h
}

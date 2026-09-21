package cron

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	pinecron "github.com/BryanMwangi/pine/cron"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/pkg/logging"
)

// LogBackupJob returns a Pine cron Job that copies tabibu-server.log and
// tabibu-access.log to "<Dir>/logs/" in the ObjectStore, truncates each
// working file in place, then sweeps backups past the retention window.
// Only registered by admin.Module.RegisterJobs when backup.log_backup_enabled
// is true.
func (m *Manager) LogBackupJob(interval time.Duration) pinecron.Job {
	return pinecron.Job{Fn: m.runLogBackup, Time: interval}
}

func (m *Manager) runLogBackup() error {
	ctx := context.Background()
	m.backupAndTruncateLog(ctx, logging.ServerLogFilename)
	m.backupAndTruncateLog(ctx, logging.AccessLogFilename)
	m.sweepOldBackups(ctx, "log")
	return nil
}

// backupAndTruncateLog copies filename's contents to the ObjectStore, then
// truncates the working file to 0 bytes in place ("copytruncate") — safe
// because both loggers hold a long-lived O_APPEND handle that re-seeks to
// EOF on every write, so truncating in place (not renaming, which the
// handle would keep writing past) lets a fresh file grow under the same
// handle — the same strategy logrotate uses for apps it can't signal to
// reopen. Accepted tradeoff: a write landing between the stat and truncate
// is lost, a well-known copytruncate race, fine for operational (non-audit)
// logs.
func (m *Manager) backupAndTruncateLog(ctx context.Context, filename string) {
	path := filepath.Join(m.logDir, filename)
	info, err := os.Stat(path)
	if err != nil {
		if !os.IsNotExist(err) {
			logger.Error(fmt.Sprintf("admin: log backup: stat %s: %v", filename, err))
		}
		return
	}
	if info.Size() == 0 {
		return
	}

	f, err := os.Open(path)
	if err != nil {
		logger.Error(fmt.Sprintf("admin: log backup: open %s: %v", filename, err))
		return
	}
	defer f.Close()

	size := info.Size()
	key := fmt.Sprintf("%s/logs/%s-%s", m.cfg.Dir, time.Now().UTC().Format(time.RFC3339), filename)
	// Bounded to the size stat'd above — not read-to-EOF — so a concurrent
	// write landing after the stat isn't half-captured into this backup.
	putErr := m.store.Put(ctx, key, io.LimitReader(f, size), size, "text/plain")
	if putErr != nil {
		logger.Error(fmt.Sprintf("admin: log backup: store %s: %v", filename, putErr))
		m.recordBackup(ctx, "log", key, size, putErr)
		return
	}

	if err := os.Truncate(path, 0); err != nil {
		logger.Error(fmt.Sprintf("admin: log backup: truncate %s: %v", filename, err))
	}
	m.recordBackup(ctx, "log", key, size, nil)
}

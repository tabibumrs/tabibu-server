package cron

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"

	pinecron "github.com/BryanMwangi/pine/cron"
	"github.com/BryanMwangi/pine/logger"
)

// DBBackupJob returns a Pine cron Job that dumps the configured Postgres
// database via pg_dump and stores it under "<Dir>/db/" in the ObjectStore,
// then sweeps backups past the retention window. Only registered by
// admin.Module.RegisterJobs when backup.db_backup_enabled is true.
func (m *Manager) DBBackupJob(interval time.Duration) pinecron.Job {
	return pinecron.Job{Fn: m.runDBBackup, Time: interval}
}

func (m *Manager) runDBBackup() error {
	ctx := context.Background()

	// pg_dump writes to a real file, not a pipe — ObjectStore.Put needs a
	// known size upfront, which a streaming subprocess can't provide
	// without buffering somewhere first.
	tmp, err := os.CreateTemp("", "tabibu-db-backup-*.dump")
	if err != nil {
		logger.Error(fmt.Sprintf("admin: db backup: create temp file: %v", err))
		return nil
	}
	tmpPath := tmp.Name()
	tmp.Close()
	defer os.Remove(tmpPath)

	// -Fc: custom format — compressed, restorable via pg_restore. PgDumpPath
	// is passed straight to exec.Command: a bare name (the default,
	// "pg_dump") resolves via $PATH; an absolute/relative path is used
	// as-is — no separate lookup step is needed either way.
	cmd := exec.CommandContext(ctx, m.cfg.PgDumpPath, "-Fc", m.dbURL, "-f", tmpPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		// A misconfigured/missing pg_dump shouldn't churn the cron retry
		// loop forever (design.md §15) — log clearly and return nil.
		logger.Error(fmt.Sprintf("admin: db backup: pg_dump failed: %v: %s", err, string(out)))
		return nil
	}

	info, err := os.Stat(tmpPath)
	if err != nil {
		logger.Error(fmt.Sprintf("admin: db backup: stat dump file: %v", err))
		return nil
	}

	f, err := os.Open(tmpPath)
	if err != nil {
		logger.Error(fmt.Sprintf("admin: db backup: open dump file: %v", err))
		return nil
	}
	defer f.Close()

	key := fmt.Sprintf("%s/db/%s.dump", m.cfg.Dir, time.Now().UTC().Format(time.RFC3339))
	putErr := m.store.Put(ctx, key, f, info.Size(), "application/octet-stream")
	if putErr != nil {
		logger.Error(fmt.Sprintf("admin: db backup: store dump: %v", putErr))
	}
	m.recordBackup(ctx, "db", key, info.Size(), putErr)
	m.sweepOldBackups(ctx, "db")
	return nil
}

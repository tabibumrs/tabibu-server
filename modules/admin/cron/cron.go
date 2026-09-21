package cron

import (
	"context"
	"fmt"
	"time"

	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/config"
	"github.com/tabibumrs/tabibu-server/modules/admin/models"
	"github.com/tabibumrs/tabibu-server/modules/admin/repo"
	"github.com/tabibumrs/tabibu-server/pkg/storage"
)

// Manager holds the shared dependencies for the admin module's backup cron
// jobs (DBBackupJob, LogBackupJob) — construction plus the retention-sweep
// logic common to both live here; the per-kind backup logic lives in
// db_backup.go/log_cleanup.go.
type Manager struct {
	repo   repo.Repository
	store  storage.ObjectStore
	dbURL  string
	logDir string
	cfg    config.BackupConfig
}

// New constructs a Manager. dbURL and logDir are borrowed scalars from other
// config sections (config.DBConfig.URL, config.ServerConfig.LogLocation) —
// each already serves other purposes, so they stay separate parameters
// rather than being duplicated into cfg (design.md §10, "Module
// configuration — never duplicate a config section").
func New(r repo.Repository, store storage.ObjectStore, dbURL, logDir string, cfg config.BackupConfig) *Manager {
	return &Manager{repo: r, store: store, dbURL: dbURL, logDir: logDir, cfg: cfg}
}

// recordBackup writes a manifest row for a just-attempted backup. recErr, if
// non-nil, marks the row failed — a failed attempt is still worth recording
// so operators can see gaps in backup history.
func (m *Manager) recordBackup(ctx context.Context, kind, key string, size int64, recErr error) {
	rec := models.BackupRecord{
		Kind:      kind,
		Key:       key,
		SizeBytes: size,
		Status:    "ok",
	}
	if recErr != nil {
		rec.Status = "failed"
		msg := recErr.Error()
		rec.Error = &msg
	}
	if _, err := m.repo.CreateBackupRecord(ctx, rec); err != nil {
		logger.Error(fmt.Sprintf("admin: backup: record %s backup: %v", kind, err))
	}
}

// sweepOldBackups deletes backups of the given kind older than
// cfg.RetentionDays — both the ObjectStore object and its manifest row.
// Failures are logged and skipped per-row rather than aborting the sweep, so
// one bad row doesn't block cleanup of the rest.
func (m *Manager) sweepOldBackups(ctx context.Context, kind string) {
	cutoff := time.Now().AddDate(0, 0, -m.cfg.RetentionDays)
	old, err := m.repo.ListOldBackupRecords(ctx, kind, cutoff)
	if err != nil {
		logger.Error(fmt.Sprintf("admin: backup: sweep %s: list old records: %v", kind, err))
		return
	}
	for _, rec := range old {
		if err := m.store.Delete(ctx, rec.Key); err != nil {
			logger.Error(fmt.Sprintf("admin: backup: sweep %s: delete object %s: %v", kind, rec.Key, err))
			continue
		}
		if err := m.repo.DeleteBackupRecord(ctx, rec.ID); err != nil {
			logger.Error(fmt.Sprintf("admin: backup: sweep %s: delete record %d: %v", kind, rec.ID, err))
		}
	}
}

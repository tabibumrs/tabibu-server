package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/tabibumrs/tabibu-server/modules/admin/models"
)

// CreateBackupRecord inserts a manifest row for a backup just written to the
// ObjectStore. Called for both successful and failed runs (Status/Error
// distinguish the two) — a failed attempt is still worth recording so
// operators can see gaps in backup history.
func (r *Repo) CreateBackupRecord(ctx context.Context, rec models.BackupRecord) (models.BackupRecord, error) {
	if err := r.db.WithContext(ctx).Create(&rec).Error; err != nil {
		return models.BackupRecord{}, fmt.Errorf("admin: create backup record: %w", err)
	}
	return rec, nil
}

// ListOldBackupRecords returns rows of the given kind created before
// olderThan — the retention sweep's candidate set for deletion.
func (r *Repo) ListOldBackupRecords(ctx context.Context, kind string, olderThan time.Time) ([]models.BackupRecord, error) {
	var recs []models.BackupRecord
	err := r.db.WithContext(ctx).
		Where("kind = ? AND created_at < ?", kind, olderThan).
		Find(&recs).Error
	if err != nil {
		return nil, fmt.Errorf("admin: list old backup records: %w", err)
	}
	return recs, nil
}

// DeleteBackupRecord removes a manifest row — called after the
// corresponding ObjectStore object has already been deleted by the
// retention sweep.
func (r *Repo) DeleteBackupRecord(ctx context.Context, id int64) error {
	if err := r.db.WithContext(ctx).Delete(&models.BackupRecord{}, id).Error; err != nil {
		return fmt.Errorf("admin: delete backup record: %w", err)
	}
	return nil
}

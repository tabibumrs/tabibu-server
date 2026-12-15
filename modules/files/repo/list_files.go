package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/files/models"
)

func (r *Repo) ListFiles(ctx context.Context, table, resourceID, kind string) ([]models.File, error) {
	q := r.db.WithContext(ctx).
		Where("resource_table = ? AND resource_id = ? AND NOT voided", table, resourceID)
	if kind != "" {
		q = q.Where("kind = ?", kind)
	}
	var out []models.File
	if err := q.Order("kind, " + listOrder).Find(&out).Error; err != nil {
		return nil, fmt.Errorf("files: list: %w", err)
	}
	for i := range out {
		fill(&out[i])
	}
	return out, nil
}

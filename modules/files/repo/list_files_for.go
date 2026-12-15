package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/files/models"
)

func (r *Repo) ListFilesFor(ctx context.Context, table string, ids []string, kind string, primaryOnly bool) (map[string][]models.File, error) {
	out := make(map[string][]models.File, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	q := r.db.WithContext(ctx).
		Where("resource_table = ? AND resource_id IN ? AND NOT voided", table, ids)
	if kind != "" {
		q = q.Where("kind = ?", kind)
	}
	if primaryOnly {
		q = q.Select("DISTINCT ON (resource_id) *")
	}
	var rows []models.File
	if err := q.Order("resource_id, " + listOrder).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("files: list for: %w", err)
	}
	for _, f := range rows {
		fill(&f)
		out[f.ResourceID] = append(out[f.ResourceID], f)
	}
	return out, nil
}

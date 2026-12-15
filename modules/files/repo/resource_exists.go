package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/files/registry"
)

// ResourceExists checks the owning row. Only registered tables are queried,
// so the quoted table name is never raw caller input.
func (r *Repo) ResourceExists(ctx context.Context, table, id string) (bool, error) {
	if _, ok := registry.Lookup(table); !ok {
		return false, nil
	}
	var n int64
	err := r.db.WithContext(ctx).Table(fmt.Sprintf("%q", table)).
		Where("id::text = ?", id).Count(&n).Error
	if err != nil {
		return false, fmt.Errorf("files: resource exists: %w", err)
	}
	return n > 0, nil
}

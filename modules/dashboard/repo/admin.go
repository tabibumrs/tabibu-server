package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/tabibumrs/tabibu-server/modules/dashboard/models"
)

func (r *Repo) AdminSection(ctx context.Context, rg models.Range, now time.Time) (models.AdminSection, error) {
	var out models.AdminSection
	var s struct {
		Active float64 `gorm:"column:active"`
		Locked float64 `gorm:"column:locked"`
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FILTER (WHERE is_active) AS active,
		       COUNT(*) FILTER (WHERE locked_until IS NOT NULL AND locked_until > ?) AS locked
		FROM users WHERE retired = false`, now).Scan(&s).Error
	if err != nil {
		return out, fmt.Errorf("dashboard: admin: %w", err)
	}
	out.ActiveUsers = models.Metric{Value: s.Active}
	out.Locked = models.Metric{Value: s.Locked}
	return out, nil
}

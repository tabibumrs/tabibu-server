package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/dashboard/models"
	"gorm.io/gorm"
)

func (r *Repo) VisitsSection(ctx context.Context, rg models.Range) (models.VisitsSection, error) {
	var out models.VisitsSection
	visits := func() *gorm.DB { return r.db.Table("visits").Where("voided = false") }

	started, prevStarted, err := r.perDay(ctx, rg, visits, "date_started", "COUNT(*)")
	if err != nil {
		return out, fmt.Errorf("dashboard: visits: started: %w", err)
	}
	out.Started = models.Metric{Value: sum(started), Change: change(sum(started), prevStarted), Series: started}

	var active int64
	if err := visits().WithContext(ctx).Where("status = 'active'").Count(&active).Error; err != nil {
		return out, fmt.Errorf("dashboard: visits: active: %w", err)
	}
	out.Active = models.Metric{Value: float64(active), Series: started}

	err = r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(d.name, 'Unassigned') AS name, COUNT(*) AS value
		FROM visits v LEFT JOIN departments d ON d.id = v.department_id
		WHERE v.voided = false AND v.date_started >= ? AND v.date_started < ?
		GROUP BY 1 ORDER BY 2 DESC LIMIT 8`, rg.From, rg.To).Scan(&out.ByDepartment).Error
	if err != nil {
		return out, fmt.Errorf("dashboard: visits: by department: %w", err)
	}
	return out, nil
}

package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/dashboard/models"
	"gorm.io/gorm"
)

// labDepartment matches the department(s) a lab order is routed to.
const labDepartment = `(d.department_group ILIKE '%lab%' OR d.name ILIKE '%lab%')`

func (r *Repo) OrdersSection(ctx context.Context, rg models.Range) (models.OrdersSection, error) {
	var out models.OrdersSection
	pendingQ := func() *gorm.DB {
		return r.db.Table("orders").Where("voided = false AND status IN ('ordered','pending_payment','in_progress')")
	}
	placed, prevPlaced, err := r.perDay(ctx, rg, func() *gorm.DB { return r.db.Table("orders").Where("voided = false") }, "date_activated", "COUNT(*)")
	if err != nil {
		return out, fmt.Errorf("dashboard: orders: placed: %w", err)
	}
	var pending, lab int64
	if err := pendingQ().WithContext(ctx).Count(&pending).Error; err != nil {
		return out, fmt.Errorf("dashboard: orders: pending: %w", err)
	}
	err = r.db.WithContext(ctx).Table("orders o").
		Joins("JOIN departments d ON d.id = o.department_id").
		Where("o.voided = false AND o.status IN ('ordered','pending_payment','in_progress') AND " + labDepartment).
		Count(&lab).Error
	if err != nil {
		return out, fmt.Errorf("dashboard: orders: lab: %w", err)
	}
	out.Pending = models.Metric{Value: float64(pending), Series: placed, Change: change(sum(placed), prevPlaced)}
	out.LabPending = models.Metric{Value: float64(lab)}
	err = r.db.WithContext(ctx).Raw(`
		SELECT status::text AS name, COUNT(*) AS value FROM orders
		WHERE voided = false AND date_activated >= ? AND date_activated < ?
		GROUP BY 1 ORDER BY 2 DESC`, rg.From, rg.To).Scan(&out.ByStatus).Error
	if err != nil {
		return out, fmt.Errorf("dashboard: orders: by status: %w", err)
	}
	return out, nil
}

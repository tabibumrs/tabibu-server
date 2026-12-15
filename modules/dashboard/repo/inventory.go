package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/tabibumrs/tabibu-server/modules/dashboard/models"
)

func (r *Repo) InventorySection(ctx context.Context, rg models.Range, now time.Time) (models.InventorySection, error) {
	var out models.InventorySection
	var s struct {
		Items    float64 `gorm:"column:items"`
		LowStock float64 `gorm:"column:low_stock"`
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) AS items,
		       COUNT(*) FILTER (WHERE reorder_level IS NOT NULL AND current_quantity <= reorder_level) AS low_stock
		FROM inventory_items WHERE retired = false AND is_active = true`).Scan(&s).Error
	if err != nil {
		return out, fmt.Errorf("dashboard: inventory: %w", err)
	}
	var expiring float64
	err = r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM inventory_batches
		WHERE quantity > 0 AND expiry_date IS NOT NULL AND expiry_date < ?`, now.AddDate(0, 0, 30)).Scan(&expiring).Error
	if err != nil {
		return out, fmt.Errorf("dashboard: inventory: expiring: %w", err)
	}
	out.Items = models.Metric{Value: s.Items}
	out.LowStock = models.Metric{Value: s.LowStock}
	out.Expiring = models.Metric{Value: expiring}
	return out, nil
}

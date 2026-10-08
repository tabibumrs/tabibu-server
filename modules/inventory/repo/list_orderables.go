package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/inventory/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var orderableSortColumns = map[string]string{
	"code": "code",
}

// ListOrderables backs the create-order form's service-catalog async-select.
func (r *Repo) ListOrderables(ctx context.Context, filters models.ListOrderablesFilters, p listquery.Params) (listquery.Page[models.Orderable], error) {
	q := r.db.WithContext(ctx).Model(&models.Orderable{}).Where("retired = false")

	if filters.Query != "" {
		q = q.Where("code ILIKE ?", "%"+filters.Query+"%")
	}
	if filters.DepartmentID != 0 {
		q = q.Where("department_id = ?", filters.DepartmentID)
	}
	if filters.IsActive != nil {
		q = q.Where("is_active = ?", *filters.IsActive)
	}

	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.Orderable]{}, fmt.Errorf("inventory: list orderables: count: %w", err)
	}

	var orderables []models.Orderable
	err := q.Session(&gorm.Session{}).
		Order(p.OrderClause(orderableSortColumns, "code")).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&orderables).Error
	if err != nil {
		return listquery.Page[models.Orderable]{}, fmt.Errorf("inventory: list orderables: %w", err)
	}
	return listquery.NewPage(orderables, total, p, models.OrderableSortOptions, models.ListOrderablesFilterOptions), nil
}

func (r *Repo) GetOrderable(ctx context.Context, id int64) (models.Orderable, error) {
	var orderable models.Orderable
	if err := r.db.WithContext(ctx).Where("id = ? AND retired = false", id).First(&orderable).Error; err != nil {
		return models.Orderable{}, fmt.Errorf("inventory: get orderable: %w", ErrOrderableNotFound)
	}
	return orderable, nil
}

package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/billing/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var billSortColumns = map[string]string{
	"created_at": "created_at",
}

func (r *Repo) ListBills(ctx context.Context, filters models.ListBillsFilters, p listquery.Params) (listquery.Page[models.Bill], error) {
	q := r.db.WithContext(ctx).Model(&models.Bill{}).Where("voided = false")

	if filters.Query != "" {
		q = q.Where("bill_number ILIKE ?", "%"+filters.Query+"%")
	}
	if filters.PatientID != "" {
		q = q.Where("patient_id = ?", filters.PatientID)
	}
	if filters.Status != "" {
		q = q.Where("status = ?", filters.Status)
	}
	if filters.VisitID != 0 {
		q = q.Where("visit_id = ?", filters.VisitID)
	}

	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.Bill]{}, fmt.Errorf("billing: list bills: count: %w", err)
	}

	sortColumn := billSortColumns[p.Sort]
	var bills []models.Bill
	err := q.Session(&gorm.Session{}).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&bills).Error
	if err != nil {
		return listquery.Page[models.Bill]{}, fmt.Errorf("billing: list bills: %w", err)
	}
	return listquery.NewPage(bills, total, p, models.BillSortOptions, models.ListBillsFilterOptions), nil
}

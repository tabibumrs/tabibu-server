package repo

import (
	"context"
	"fmt"
	"slices"

	"github.com/tabibumrs/tabibu-server/modules/orders/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var orderSortColumns = map[string]string{
	"date_activated": "date_activated",
}

// ListOrders serves "all orders" and every scoped variant (a patient's
// orders, one encounter's orders, one department's orders) via the same
// filter set — department_id is the one segmentation mechanism this module
// builds; there is deliberately no derived "kind" classification (concept
// classes vary per hospital install and can't be relied on).
//
// includeNames "patient" resolves each order's patient into
// page.Included["patient"][patientID] (same shape as visits' include), so
// a worklist shows names without a separately fetched patients list.
func (r *Repo) ListOrders(ctx context.Context, filters models.ListOrdersFilters, p listquery.Params, includeNames []string) (listquery.Page[models.Order], error) {
	page, err := r.listOrdersPage(ctx, filters, p)
	if err != nil {
		return page, err
	}
	page.Options.Includes = models.ListOrdersIncludeOptions
	if len(page.Data) == 0 || !slices.Contains(includeNames, "patient") {
		return page, nil
	}
	seen := map[string]bool{}
	ids := make([]string, 0, len(page.Data))
	for _, o := range page.Data {
		if !seen[o.PatientID] {
			seen[o.PatientID] = true
			ids = append(ids, o.PatientID)
		}
	}
	patients, err := r.patients.GetPatientsByIDs(ctx, ids)
	if err != nil {
		return listquery.Page[models.Order]{}, fmt.Errorf("orders: list orders: include patient: %w", err)
	}
	vals := make(map[string]any, len(patients))
	for _, pt := range patients {
		vals[pt.ID] = pt
	}
	page.Included = map[string]map[string]any{"patient": vals}
	return page, nil
}

func (r *Repo) listOrdersPage(ctx context.Context, filters models.ListOrdersFilters, p listquery.Params) (listquery.Page[models.Order], error) {
	q := r.db.WithContext(ctx).Model(&models.Order{}).Where("voided = false")

	if filters.Query != "" {
		like := "%" + filters.Query + "%"
		q = q.Where("order_number ILIKE ? OR instructions ILIKE ?", like, like)
	}
	if filters.PatientID != "" {
		q = q.Where("patient_id = ?", filters.PatientID)
	}
	if filters.EncounterID != 0 {
		q = q.Where("encounter_id = ?", filters.EncounterID)
	}
	if filters.DepartmentID != 0 {
		q = q.Where("department_id = ?", filters.DepartmentID)
	}
	if filters.StationID != 0 {
		q = q.Where("station_id = ?", filters.StationID)
	}
	if filters.Status != "" {
		q = q.Where("status = ?", filters.Status)
	}
	if filters.PaymentStatus != "" {
		q = q.Where("payment_status = ?", filters.PaymentStatus)
	}
	if filters.HasDrugOrder != nil {
		if *filters.HasDrugOrder {
			q = q.Where("EXISTS (SELECT 1 FROM drug_orders WHERE drug_orders.id = orders.id)")
		} else {
			q = q.Where("NOT EXISTS (SELECT 1 FROM drug_orders WHERE drug_orders.id = orders.id)")
		}
	}

	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.Order]{}, fmt.Errorf("orders: list orders: count: %w", err)
	}

	var orders []models.Order
	err := q.Session(&gorm.Session{}).
		Order(p.OrderClause(orderSortColumns, "date_activated")).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&orders).Error
	if err != nil {
		return listquery.Page[models.Order]{}, fmt.Errorf("orders: list orders: %w", err)
	}
	return listquery.NewPage(orders, total, p, models.OrderSortOptions, models.ListOrdersFilterOptions), nil
}

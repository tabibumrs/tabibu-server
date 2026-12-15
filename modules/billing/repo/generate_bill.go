package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/tabibumrs/tabibu-server/modules/billing/models"
	ordersmodels "github.com/tabibumrs/tabibu-server/modules/orders/models"
	visitsmodels "github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

// GenerateBill resolves every non-voided order across every encounter in
// req.VisitID and turns them into one bill + one bill_item per order.
// Billing owns bill generation, calling into orders.Service/visits.Service
// as read-only dependencies — never the reverse.
func (r *Repo) GenerateBill(ctx context.Context, claims auth.Claims, req models.GenerateBillRequest) (models.BillWithItems, error) {
	visit, err := r.visits.GetVisit(ctx, req.VisitID)
	if err != nil {
		return models.BillWithItems{}, fmt.Errorf("billing: generate bill: %w", ErrVisitNotFound)
	}

	var existing int64
	if err := r.db.WithContext(ctx).Model(&models.Bill{}).
		Where("visit_id = ? AND voided = false", req.VisitID).Count(&existing).Error; err != nil {
		return models.BillWithItems{}, fmt.Errorf("billing: generate bill: %w", err)
	}
	if existing > 0 {
		return models.BillWithItems{}, fmt.Errorf("billing: generate bill: %w", ErrBillAlreadyExists)
	}

	encounters, err := r.visits.ListEncounters(ctx, visitsmodels.ListEncountersFilters{VisitID: req.VisitID}, listquery.Params{Page: 1, PerPage: listquery.MaxPerPage, Sort: "encounter_datetime", Order: listquery.OrderDesc})
	if err != nil {
		return models.BillWithItems{}, fmt.Errorf("billing: generate bill: list encounters: %w", err)
	}

	var allOrders []ordersmodels.Order
	for _, enc := range encounters.Data {
		page, err := r.orders.ListOrders(ctx, ordersmodels.ListOrdersFilters{EncounterID: enc.ID}, listquery.Params{Page: 1, PerPage: listquery.MaxPerPage, Sort: "date_activated", Order: listquery.OrderDesc}, nil)
		if err != nil {
			return models.BillWithItems{}, fmt.Errorf("billing: generate bill: list orders: %w", err)
		}
		allOrders = append(allOrders, page.Data...)
	}

	billNumber, err := r.nextBillNumber(ctx)
	if err != nil {
		return models.BillWithItems{}, fmt.Errorf("billing: generate bill: %w", err)
	}

	bill := models.Bill{
		BillNumber: billNumber,
		PatientID:  visit.PatientID,
		VisitID:    req.VisitID,
		Status:     enums.BillStatusOpen,
	}
	var items []models.BillItem
	for _, o := range allOrders {
		unitPrice := 0.0
		if o.UnitPrice != nil {
			unitPrice = *o.UnitPrice
		}
		description := "Order"
		if o.Instructions != nil && *o.Instructions != "" {
			description = *o.Instructions
		}
		items = append(items, models.BillItem{
			OrderID:     &o.ID,
			Description: description,
			Quantity:    1,
			UnitPrice:   unitPrice,
			Subtotal:    unitPrice,
			Total:       unitPrice,
		})
		bill.TotalAmount += unitPrice
	}

	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&bill).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].BillID = bill.ID
		}
		if len(items) > 0 {
			if err := tx.Create(&items).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return models.BillWithItems{}, fmt.Errorf("billing: generate bill: %w", err)
	}
	return models.BillWithItems{Bill: bill, Items: items}, nil
}

// nextBillNumber generates a simple per-year human-readable invoice number
// (e.g. INV-2026-00001) — no existing counter/sequence pattern exists
// elsewhere in this codebase to reuse (order_number is nullable and never
// currently generated).
func (r *Repo) nextBillNumber(ctx context.Context) (string, error) {
	year := time.Now().Year()
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.Bill{}).
		Where("bill_number LIKE ?", fmt.Sprintf("INV-%d-%%", year)).Count(&count).Error; err != nil {
		return "", err
	}
	return fmt.Sprintf("INV-%d-%05d", year, count+1), nil
}

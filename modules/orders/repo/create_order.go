package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/orders/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"gorm.io/gorm"
)

// CreateOrder validates the patient and encounter exist before inserting.
// When req.OrderableID is set, the orderable's current price is locked into
// the new order's UnitPrice ("price locked in at the time of ordering" —
// later orderable price changes never retroactively affect an already-placed
// order). When req.DrugOrder is set, a matching drug_orders row is inserted
// in the same transaction, sharing the new order's id — drug_orders has no
// primary-key default of its own; it is a 1:1 extension of orders.id
// (OpenMRS's DrugOrder-extends-Order pattern).
func (r *Repo) CreateOrder(ctx context.Context, claims auth.Claims, req models.CreateOrderRequest) (models.Order, error) {
	if _, err := r.patients.GetPatient(ctx, req.PatientID); err != nil {
		return models.Order{}, fmt.Errorf("orders: create order: %w", ErrPatientNotFound)
	}
	if _, err := r.visits.GetEncounter(ctx, req.EncounterID); err != nil {
		return models.Order{}, fmt.Errorf("orders: create order: %w", ErrEncounterNotFound)
	}

	var unitPrice *float64
	if req.OrderableID != nil {
		var orderable models.Orderable
		if err := r.db.WithContext(ctx).Where("id = ? AND retired = false", *req.OrderableID).First(&orderable).Error; err != nil {
			return models.Order{}, fmt.Errorf("orders: create order: %w", ErrOrderableNotFound)
		}
		unitPrice = &orderable.Price
	}

	if req.DrugOrder != nil && req.DrugOrder.DrugID != nil {
		var drug models.Drug
		if err := r.db.WithContext(ctx).Where("id = ? AND is_active = true", *req.DrugOrder.DrugID).First(&drug).Error; err != nil {
			return models.Order{}, fmt.Errorf("orders: create order: %w", ErrDrugNotFound)
		}
	}

	careSetting := req.CareSetting
	if careSetting == "" {
		careSetting = enums.CareSettingOutpatient
	}
	priority := req.Priority
	if priority == "" {
		priority = enums.TriagePriorityNotUrgent
	}

	order := models.Order{
		OrderableID:          req.OrderableID,
		ConceptID:            req.ConceptID,
		DepartmentID:         req.DepartmentID,
		PatientID:            req.PatientID,
		EncounterID:          req.EncounterID,
		OrdererStaffID:       claims.UserID,
		CareSetting:          careSetting,
		Priority:             priority,
		Status:               enums.OrderStatusOrdered,
		PaymentStatus:        enums.PaymentStatusUnpaid,
		UnitPrice:            unitPrice,
		Instructions:         req.Instructions,
		OrderReasonConceptID: req.OrderReasonConceptID,
		ScheduledDate:        req.ScheduledDate,
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		if req.DrugOrder != nil {
			drugOrder := models.DrugOrder{
				ID:                 order.ID,
				DrugID:             req.DrugOrder.DrugID,
				DrugNonCoded:       req.DrugOrder.DrugNonCoded,
				Dose:               req.DrugOrder.Dose,
				DoseUnitConceptID:  req.DrugOrder.DoseUnitConceptID,
				DoseRouteConceptID: req.DrugOrder.DoseRouteConceptID,
				Frequency:          req.DrugOrder.Frequency,
				Duration:           req.DrugOrder.Duration,
				DurationUnits:      req.DrugOrder.DurationUnits,
				Quantity:           req.DrugOrder.Quantity,
				QuantityUnits:      req.DrugOrder.QuantityUnits,
				NumRefills:         req.DrugOrder.NumRefills,
				AsNeeded:           req.DrugOrder.AsNeeded,
				DosingInstructions: req.DrugOrder.DosingInstructions,
			}
			if err := tx.Create(&drugOrder).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return models.Order{}, fmt.Errorf("orders: create order: %w", err)
	}
	return order, nil
}

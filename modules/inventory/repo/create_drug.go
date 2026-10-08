package repo

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/tabibumrs/tabibu-server/modules/inventory/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"gorm.io/gorm"
)

// CreateDrug catalogs a drug on its own, with no stock yet — for cataloging
// a drug into the formulary before any inventory_items row exists for it.
// The common case (a new drug alongside its initial stock) goes through
// CreateInventoryItem's inline Drug field instead, which shares insertDrug
// below rather than duplicating the insert.
func (r *Repo) CreateDrug(ctx context.Context, claims auth.Claims, req models.CreateDrugRequest) (models.Drug, error) {
	var drug models.Drug
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		d, err := insertDrug(tx, req)
		if err != nil {
			return err
		}
		drug = d
		return nil
	})
	if err != nil {
		return models.Drug{}, fmt.Errorf("inventory: create drug: %w", err)
	}
	return drug, nil
}

// insertDrug is the one place that builds a drugs row — shared by the
// standalone CreateDrug above and CreateInventoryItem's one-swoop path.
func insertDrug(tx *gorm.DB, req models.CreateDrugRequest) (models.Drug, error) {
	drug := models.Drug{
		ID:               uuid.NewString(),
		ConceptID:        req.ConceptID,
		GenericName:      req.GenericName,
		Strength:         req.Strength,
		DosageForm:       req.DosageForm,
		TherapeuticClass: req.TherapeuticClass,
		ScheduleClass:    req.ScheduleClass,
		IsControlled:     req.IsControlled,
		IsActive:         true,
	}
	if err := tx.Create(&drug).Error; err != nil {
		return models.Drug{}, err
	}
	return drug, nil
}

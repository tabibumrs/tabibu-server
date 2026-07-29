package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
)

// CreateVisit validates the patient exists via patients.Service before
// inserting. PaymentType, when supplied, records which payment method the
// visit intends to use. CareSetting is never taken from the caller — it's
// copied from the resolved visit type's own CareSetting (migration 000015),
// so a visit typed "Inpatient" is actually recorded as care_setting =
// inpatient instead of always defaulting to outpatient.
func (r *Repo) CreateVisit(ctx context.Context, claims auth.Claims, req models.CreateVisitRequest) (models.Visit, error) {
	if _, err := r.patients.GetPatient(ctx, req.PatientID); err != nil {
		return models.Visit{}, fmt.Errorf("visits: create visit: %w", ErrPatientNotFound)
	}

	var vt models.VisitType
	if req.VisitTypeID == 0 {
		if err := r.db.WithContext(ctx).Where("name = ? AND retired = false", "Outpatient").First(&vt).Error; err != nil {
			return models.Visit{}, fmt.Errorf("visits: resolve default visit type: %w", err)
		}
	} else {
		if err := r.db.WithContext(ctx).Where("id = ? AND retired = false", req.VisitTypeID).First(&vt).Error; err != nil {
			return models.Visit{}, fmt.Errorf("visits: create visit: %w", ErrVisitTypeNotFound)
		}
	}

	visit := models.Visit{
		PatientID:    req.PatientID,
		VisitTypeID:  vt.ID,
		CareSetting:  vt.CareSetting,
		Status:       enums.VisitStatusActive,
		DepartmentID: req.DepartmentID,
		PaymentType:  req.PaymentType,
		CreatedBy:    &claims.UserID,
	}
	if err := r.db.WithContext(ctx).Create(&visit).Error; err != nil {
		return models.Visit{}, fmt.Errorf("visits: create visit: %w", err)
	}
	return visit, nil
}

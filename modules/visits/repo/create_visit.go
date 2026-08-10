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

	active, err := r.HasActiveVisit(ctx, req.PatientID)
	if err != nil {
		return models.Visit{}, fmt.Errorf("visits: create visit: %w", err)
	}
	if active {
		return models.Visit{}, fmt.Errorf("visits: create visit: %w", ErrPatientHasActiveVisit)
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

// HasActiveVisit reports whether patientID currently has a non-voided visit
// whose status is active — checked up front by CreateVisit so a patient
// never ends up in two active visits at once.
func (r *Repo) HasActiveVisit(ctx context.Context, patientID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Visit{}).
		Where("patient_id = ? AND status = ? AND voided = false", patientID, enums.VisitStatusActive).
		Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("visits: check active visit: %w", err)
	}
	return count > 0, nil
}

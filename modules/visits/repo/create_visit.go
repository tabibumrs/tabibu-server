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
// visit intends to use.
func (r *Repo) CreateVisit(ctx context.Context, claims auth.Claims, req models.CreateVisitRequest) (models.Visit, error) {
	if _, err := r.patients.GetPatient(ctx, req.PatientID); err != nil {
		return models.Visit{}, fmt.Errorf("visits: create visit: %w", ErrPatientNotFound)
	}

	visitTypeID := req.VisitTypeID
	if visitTypeID == 0 {
		var vt models.VisitType
		if err := r.db.WithContext(ctx).Where("name = ? AND retired = false", "Outpatient").First(&vt).Error; err != nil {
			return models.Visit{}, fmt.Errorf("visits: resolve default visit type: %w", err)
		}
		visitTypeID = vt.ID
	}

	visit := models.Visit{
		PatientID:    req.PatientID,
		VisitTypeID:  visitTypeID,
		CareSetting:  enums.CareSettingOutpatient,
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

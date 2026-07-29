package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
)

// CreateEncounter confirms the visit exists and copies PatientID from it —
// the caller never supplies patient_id directly, eliminating patient/visit
// mismatches by construction.
func (r *Repo) CreateEncounter(ctx context.Context, claims auth.Claims, visitID int64, req models.CreateEncounterRequest) (models.Encounter, error) {
	visit, err := r.GetVisit(ctx, visitID)
	if err != nil {
		return models.Encounter{}, fmt.Errorf("visits: create encounter: %w", ErrVisitNotFound)
	}

	encounterTypeID := req.EncounterTypeID
	if encounterTypeID == 0 {
		var et models.EncounterType
		if err := r.db.WithContext(ctx).Where("name = ? AND retired = false", "Triage").First(&et).Error; err != nil {
			return models.Encounter{}, fmt.Errorf("visits: resolve default encounter type: %w", err)
		}
		encounterTypeID = et.ID
	}

	enc := models.Encounter{
		VisitID:         visitID,
		PatientID:       visit.PatientID,
		EncounterTypeID: encounterTypeID,
		DepartmentID:    req.DepartmentID,
		StationID:       req.StationID,
		Status:          enums.EncounterStatusOpen,
		ChiefComplaint:  req.ChiefComplaint,
		Summary:         req.Summary,
		CreatedBy:       &claims.UserID,
	}
	if err := r.db.WithContext(ctx).Create(&enc).Error; err != nil {
		return models.Encounter{}, fmt.Errorf("visits: create encounter: %w", err)
	}
	return enc, nil
}

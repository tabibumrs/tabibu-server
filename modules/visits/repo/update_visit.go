package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
)

// UpdateVisit applies only the fields req sets, then re-fetches the row. If
// VisitTypeID changes, CareSetting is re-derived from the newly-resolved
// visit type, same as CreateVisit does at creation time.
func (r *Repo) UpdateVisit(ctx context.Context, id int64, req models.UpdateVisitRequest) (models.Visit, error) {
	updates := map[string]any{}
	if req.VisitTypeID != nil {
		var vt models.VisitType
		if err := r.db.WithContext(ctx).Where("id = ? AND retired = false", *req.VisitTypeID).First(&vt).Error; err != nil {
			return models.Visit{}, fmt.Errorf("visits: update visit: %w", ErrVisitTypeNotFound)
		}
		updates["visit_type_id"] = vt.ID
		updates["care_setting"] = vt.CareSetting
	}
	if req.DepartmentID != nil {
		updates["department_id"] = *req.DepartmentID
	}
	if req.PaymentType != nil {
		updates["payment_type"] = *req.PaymentType
	}
	if req.Status != nil {
		// Only a currently-active visit can be closed through this route —
		// fetch first so "doesn't exist" and "not active" get distinct,
		// correct errors instead of a silent no-op update.
		var current models.Visit
		if err := r.db.WithContext(ctx).Where("id = ? AND voided = false", id).First(&current).Error; err != nil {
			return models.Visit{}, fmt.Errorf("visits: update visit: %w", ErrVisitNotFound)
		}
		if current.Status != enums.VisitStatusActive {
			return models.Visit{}, fmt.Errorf("visits: update visit: %w", ErrVisitNotActive)
		}
		updates["status"] = *req.Status
		updates["date_stopped"] = time.Now()
	}

	var existing models.Visit
	if len(updates) == 0 {
		if err := r.db.WithContext(ctx).Where("id = ? AND voided = false", id).First(&existing).Error; err != nil {
			return models.Visit{}, ErrVisitNotFound
		}
		return existing, nil
	}

	result := r.db.WithContext(ctx).Model(&models.Visit{}).
		Where("id = ? AND voided = false", id).
		Updates(updates)
	if result.Error != nil {
		return models.Visit{}, fmt.Errorf("visits: update visit: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return models.Visit{}, ErrVisitNotFound
	}

	// The queue is deliberately ephemeral (see patients.Repo.
	// DeleteQueueEntriesForVisit's own doc comment) — a closed visit has
	// nothing left to wait for, so its queue entries are deleted, not
	// marked done. Best-effort: a failed delete here doesn't roll back the
	// status change already committed above (same accepted cross-module,
	// non-transactional tradeoff as patients.Register/persons.
	// MatchOrCreatePerson elsewhere in this codebase) — logged by the
	// caller if it matters, not retried.
	if req.Status != nil && *req.Status == enums.VisitStatusClosed {
		if err := r.patients.DeleteQueueEntriesForVisit(ctx, id); err != nil {
			return models.Visit{}, fmt.Errorf("visits: update visit: delete queue entries: %w", err)
		}
	}

	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&existing).Error; err != nil {
		return models.Visit{}, fmt.Errorf("visits: update visit: refetch: %w", err)
	}
	return existing, nil
}

// UpdateEncounter applies only the fields req sets, then re-fetches the row.
func (r *Repo) UpdateEncounter(ctx context.Context, id int64, req models.UpdateEncounterRequest) (models.Encounter, error) {
	updates := map[string]any{}
	if req.EncounterTypeID != nil {
		updates["encounter_type_id"] = *req.EncounterTypeID
	}
	if req.DepartmentID != nil {
		updates["department_id"] = *req.DepartmentID
	}
	if req.StationID != nil {
		updates["station_id"] = *req.StationID
	}
	if req.ChiefComplaint != nil {
		updates["chief_complaint"] = *req.ChiefComplaint
	}
	if req.Summary != nil {
		updates["summary"] = *req.Summary
	}

	var existing models.Encounter
	if len(updates) == 0 {
		if err := r.db.WithContext(ctx).Where("id = ? AND voided = false", id).First(&existing).Error; err != nil {
			return models.Encounter{}, ErrEncounterNotFound
		}
		return existing, nil
	}

	result := r.db.WithContext(ctx).Model(&models.Encounter{}).
		Where("id = ? AND voided = false", id).
		Updates(updates)
	if result.Error != nil {
		return models.Encounter{}, fmt.Errorf("visits: update encounter: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return models.Encounter{}, ErrEncounterNotFound
	}
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&existing).Error; err != nil {
		return models.Encounter{}, fmt.Errorf("visits: update encounter: refetch: %w", err)
	}
	return existing, nil
}

package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/tabibumrs/tabibu-server/modules/clinical/models"
)

// UpdateAllergy applies only the fields req sets, then re-fetches the row
// with its concept names resolved. The allergen/reaction/category are
// deliberately not editable here — see models.UpdateAllergyRequest's doc
// comment.
func (r *Repo) UpdateAllergy(ctx context.Context, id int64, req models.UpdateAllergyRequest) (models.AllergyEntry, error) {
	updates := map[string]any{}
	if req.ClinicalStatus != nil {
		updates["clinical_status"] = *req.ClinicalStatus
	}
	if req.Severity != nil {
		updates["severity"] = *req.Severity
	}
	if req.Comment != nil {
		updates["comment"] = *req.Comment
	}
	if len(updates) > 0 {
		result := r.db.WithContext(ctx).Model(&models.PatientAllergy{}).
			Where("id = ? AND voided = false", id).
			Updates(updates)
		if result.Error != nil {
			return models.AllergyEntry{}, fmt.Errorf("clinical: update allergy: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return models.AllergyEntry{}, ErrAllergyNotFound
		}
	}
	return r.GetAllergy(ctx, id)
}

// VoidAllergy soft-deletes an allergy row — same voided/voided_by/
// date_voided/void_reason quartet as patients.Repo.VoidPatient.
func (r *Repo) VoidAllergy(ctx context.Context, id int64, voidedBy, reason string) error {
	result := r.db.WithContext(ctx).Model(&models.PatientAllergy{}).
		Where("id = ? AND voided = false", id).
		Updates(map[string]any{
			"voided": true, "voided_by": voidedBy, "date_voided": time.Now(), "void_reason": reason,
		})
	if result.Error != nil {
		return fmt.Errorf("clinical: void allergy: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrAllergyNotFound
	}
	return nil
}

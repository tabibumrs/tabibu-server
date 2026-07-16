package repo

import (
	"context"
	"fmt"
	"time"
)

// VoidPatient soft-deletes a patient row. RowsAffected == 0 means the row
// either doesn't exist or was already voided — both surface as
// ErrPatientNotFound rather than a generic success, since a second void on
// an already-voided row should 404, not silently succeed.
func (r *Repo) VoidPatient(ctx context.Context, id, voidedBy, reason string) error {
	result := r.db.WithContext(ctx).Table("patients").
		Where("id = ? AND voided = false", id).
		Updates(map[string]interface{}{
			"voided": true, "voided_by": voidedBy, "date_voided": time.Now(), "void_reason": reason,
		})
	if result.Error != nil {
		return fmt.Errorf("patients: void patient: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrPatientNotFound
	}
	return nil
}

// VoidPatientIdentifier soft-deletes a single identifier row. patient_identifiers
// has no voided_by/date_voided/void_reason columns — only voided itself.
func (r *Repo) VoidPatientIdentifier(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Table("patient_identifiers").
		Where("id = ? AND voided = false", id).
		Update("voided", true)
	if result.Error != nil {
		return fmt.Errorf("patients: void identifier: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrIdentifierNotFound
	}
	return nil
}

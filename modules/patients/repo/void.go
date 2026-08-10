package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/tabibumrs/tabibu-server/modules/patients/models"
)

// VoidPatient soft-deletes a patient row. Fetches the patient first (while
// it's still voided = false) so the caller has a full record to publish a
// realtime "voided" update with — the returned patient is the pre-void
// snapshot, not re-fetched after, since the realtime envelope's own
// action:"voided" is what tells a client to remove it, not a `voided` field
// on the payload. RowsAffected == 0 on the update means the row was voided
// by a concurrent request between the fetch and the update — also
// ErrPatientNotFound, since a second void should 404, not silently succeed.
func (r *Repo) VoidPatient(ctx context.Context, id, voidedBy, reason string) (models.Patient, error) {
	// GetPatient wraps its own not-found as a raw gorm error, not the
	// ErrPatientNotFound sentinel (matching GetPatient's own handler, which
	// maps any error from it straight to CodePatientNotFound) — normalize
	// here too so the delete handler's errors.Is(ErrPatientNotFound) check
	// still matches.
	patient, err := r.GetPatient(ctx, id)
	if err != nil {
		return models.Patient{}, ErrPatientNotFound
	}

	result := r.db.WithContext(ctx).Table("patients").
		Where("id = ? AND voided = false", id).
		Updates(map[string]interface{}{
			"voided": true, "voided_by": voidedBy, "date_voided": time.Now(), "void_reason": reason,
		})
	if result.Error != nil {
		return models.Patient{}, fmt.Errorf("patients: void patient: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return models.Patient{}, ErrPatientNotFound
	}
	return patient, nil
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

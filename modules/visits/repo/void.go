package repo

import (
	"context"
	"fmt"
	"time"
)

// VoidVisit soft-deletes a visit row. RowsAffected == 0 means the row either
// doesn't exist or was already voided — both surface as ErrVisitNotFound
// rather than a generic success, since a second void on an already-voided
// row should 404, not silently succeed.
func (r *Repo) VoidVisit(ctx context.Context, id int64, voidedBy, reason string) error {
	result := r.db.WithContext(ctx).Table("visits").
		Where("id = ? AND voided = false", id).
		Updates(map[string]interface{}{
			"voided": true, "voided_by": voidedBy, "date_voided": time.Now(), "void_reason": reason,
		})
	if result.Error != nil {
		return fmt.Errorf("visits: void visit: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrVisitNotFound
	}
	return nil
}

// VoidEncounter soft-deletes an encounter row.
func (r *Repo) VoidEncounter(ctx context.Context, id int64, voidedBy, reason string) error {
	result := r.db.WithContext(ctx).Table("encounters").
		Where("id = ? AND voided = false", id).
		Updates(map[string]interface{}{
			"voided": true, "voided_by": voidedBy, "date_voided": time.Now(), "void_reason": reason,
		})
	if result.Error != nil {
		return fmt.Errorf("visits: void encounter: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrEncounterNotFound
	}
	return nil
}

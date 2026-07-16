package repo

import (
	"context"
	"fmt"
	"time"
)

// VoidPerson soft-deletes a person row. RowsAffected == 0 means the row
// either doesn't exist or was already voided — both surface as
// ErrPersonNotFound rather than a generic success, since a second void on
// an already-voided row should 404, not silently succeed.
func (r *Repo) VoidPerson(ctx context.Context, id, voidedBy, reason string) error {
	result := r.db.WithContext(ctx).Table("persons").
		Where("id = ? AND voided = false", id).
		Updates(map[string]interface{}{
			"voided": true, "voided_by": voidedBy, "date_voided": time.Now(), "void_reason": reason,
		})
	if result.Error != nil {
		return fmt.Errorf("persons: void person: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrPersonNotFound
	}
	return nil
}

// VoidPersonAddress soft-deletes a single address row. person_addresses has
// no voided_by/date_voided/void_reason columns — only voided itself.
func (r *Repo) VoidPersonAddress(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Table("person_addresses").
		Where("id = ? AND voided = false", id).
		Update("voided", true)
	if result.Error != nil {
		return fmt.Errorf("persons: void address: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrAddressNotFound
	}
	return nil
}

// VoidPersonAttribute soft-deletes a single attribute row. person_attributes
// has no voided_by/date_voided/void_reason columns — only voided itself.
func (r *Repo) VoidPersonAttribute(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Table("person_attributes").
		Where("id = ? AND voided = false", id).
		Update("voided", true)
	if result.Error != nil {
		return fmt.Errorf("persons: void attribute: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrAttributeNotFound
	}
	return nil
}

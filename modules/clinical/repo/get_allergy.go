package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/clinical/models"
	"gorm.io/gorm"
)

// GetAllergy re-reads one allergy row with its allergen/reaction concept
// names resolved.
func (r *Repo) GetAllergy(ctx context.Context, id int64) (models.AllergyEntry, error) {
	var a models.PatientAllergy
	err := r.db.WithContext(ctx).Where("id = ? AND voided = false", id).First(&a).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.AllergyEntry{}, ErrAllergyNotFound
		}
		return models.AllergyEntry{}, fmt.Errorf("clinical: get allergy: %w", err)
	}

	names, err := r.allergyConceptNamesByID(ctx, []int64{a.ID})
	if err != nil {
		return models.AllergyEntry{}, err
	}
	return toAllergyEntry(a, names[a.ID]), nil
}

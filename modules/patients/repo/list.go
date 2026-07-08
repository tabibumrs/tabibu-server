package repo

import (
	"context"
	"fmt"
	"strings"

	personsmodels "github.com/Nexus-Labs-254/Tabibu-Server/modules/persons/models"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/models"
)

func (r *Repo) ListPatients(ctx context.Context, query string) ([]models.Patient, error) {
	q := r.db.WithContext(ctx).
		Preload("Person").
		Where("patients.voided = false")

	if query != "" {
		like := "%" + strings.ToLower(query) + "%"
		sub := r.db.Model(&personsmodels.Person{}).
			Where("LOWER(given_name) LIKE ? OR LOWER(family_name) LIKE ?", like, like).
			Select("id")
		q = q.Where("patients.id IN (?)", sub)
	}

	var patients []models.Patient
	if err := q.Find(&patients).Error; err != nil {
		return nil, fmt.Errorf("patients: list: %w", err)
	}
	return patients, nil
}

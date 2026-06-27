package repo

import (
	"context"
	"fmt"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/models"
)

func (r *Repo) GetPatient(ctx context.Context, id string) (models.Patient, error) {
	var p patientModel
	err := r.db.WithContext(ctx).
		Preload("Person").
		Where("patients.id = ? AND patients.voided = false", id).
		First(&p).Error
	if err != nil {
		return models.Patient{}, fmt.Errorf("patients: get: %w", err)
	}
	return toPatient(p, p.Person), nil
}

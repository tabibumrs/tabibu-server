package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (r *Repo) Register(ctx context.Context, req models.RegisterRequest) (models.Patient, error) {
	id := uuid.New().String()

	var birthdate *time.Time
	if req.Birthdate != "" {
		t, err := time.Parse("2006-01-02", req.Birthdate)
		if err != nil {
			return models.Patient{}, fmt.Errorf("patients: register: %w", err)
		}
		birthdate = &t
	}

	var bloodGroup *string
	if req.BloodGroup != "" {
		bloodGroup = &req.BloodGroup
	}

	person := personModel{
		ID:         id,
		GivenName:  req.GivenName,
		MiddleName: req.MiddleName,
		FamilyName: req.FamilyName,
		Salutation: req.Salutation,
		Sex:        req.Sex,
		Birthdate:  birthdate,
		Phone:      req.Phone,
		AltPhone:   req.AltPhone,
		Email:      req.Email,
	}
	patient := patientModel{
		ID:         id,
		BloodGroup: bloodGroup,
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&person).Error; err != nil {
			return fmt.Errorf("patients: register: insert person: %w", err)
		}
		// Omit("Person") prevents GORM from re-inserting the association row
		if err := tx.Omit("Person").Create(&patient).Error; err != nil {
			return fmt.Errorf("patients: register: insert patient: %w", err)
		}
		return nil
	})
	if err != nil {
		return models.Patient{}, err
	}

	return toPatient(patient, person), nil
}

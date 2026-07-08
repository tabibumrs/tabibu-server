package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/models"
	personsmodels "github.com/Nexus-Labs-254/Tabibu-Server/modules/persons/models"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/auth"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (r *Repo) Register(ctx context.Context, claims auth.Claims, req models.RegisterRequest) (models.Patient, error) {
	id := uuid.New().String()

	var birthdate *time.Time
	if req.Birthdate != "" {
		t, err := time.Parse("2006-01-02", req.Birthdate)
		if err != nil {
			return models.Patient{}, fmt.Errorf("patients: register: %w", err)
		}
		birthdate = &t
	}

	var primaryPhone, altPhone, email *string
	if req.Phone != "" {
		primaryPhone = &req.Phone
	}
	if req.AltPhone != "" {
		altPhone = &req.AltPhone
	}
	if req.Email != "" {
		email = &req.Email
	}

	patient := models.Patient{
		ID:            id,
		BloodGroup:    req.BloodGroup,
		AllergyStatus: req.AllergyStatus,
		CreatedBy:     &claims.UserID,
		Person: personsmodels.Person{
			ID:                 id,
			GivenName:          req.GivenName,
			MiddleName:         req.MiddleName,
			FamilyName:         req.FamilyName,
			Salutation:         req.Salutation,
			Sex:                req.Sex,
			Birthdate:          birthdate,
			BirthdateEstimated: req.BirthdateEstimated,
			PrimaryPhone:       primaryPhone,
			AltPhone:           altPhone,
			Email:              email,
			CreatedBy:          &claims.UserID,
		},
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&patient.Person).Error; err != nil {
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

	return patient, nil
}

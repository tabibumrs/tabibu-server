package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/tabibumrs/tabibu-server/modules/patients/models"
	personsrepo "github.com/tabibumrs/tabibu-server/modules/persons/repo"
)

// UpdatePatient applies only the fields req sets. Patient-owned fields
// (BloodGroup/AllergyStatus) are written directly; person-owned fields are
// forwarded to persons.Service.UpdatePerson — patients doesn't touch the
// persons table directly, same as admin's UpdateUser. As with
// Register/CreateUserWithPerson, the two writes can't share one DB
// transaction across the module boundary; that's the accepted tradeoff.
func (r *Repo) UpdatePatient(ctx context.Context, id string, req models.UpdatePatientRequest) (models.Patient, error) {
	patientUpdates := map[string]any{}
	if req.BloodGroup != nil {
		patientUpdates["blood_group"] = *req.BloodGroup
	}
	if req.AllergyStatus != nil {
		patientUpdates["allergy_status"] = *req.AllergyStatus
	}
	if len(patientUpdates) > 0 {
		result := r.db.WithContext(ctx).Table("patients").
			Where("id = ? AND voided = false", id).
			Updates(patientUpdates)
		if result.Error != nil {
			return models.Patient{}, fmt.Errorf("patients: update: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return models.Patient{}, ErrPatientNotFound
		}
	}

	personFieldsSet := req.GivenName != nil || req.MiddleName != nil || req.FamilyName != nil ||
		req.Salutation != nil || req.Sex != nil || req.Birthdate != nil || req.BirthdateEstimated != nil ||
		req.Email != nil || req.Phone != nil || req.AltPhone != nil
	if personFieldsSet {
		personReq := personsrepo.UpdatePersonRequest{
			GivenName:          req.GivenName,
			MiddleName:         req.MiddleName,
			FamilyName:         req.FamilyName,
			Salutation:         req.Salutation,
			Sex:                req.Sex,
			BirthdateEstimated: req.BirthdateEstimated,
			Email:              req.Email,
			PrimaryPhone:       req.Phone,
			AltPhone:           req.AltPhone,
		}
		if req.Birthdate != nil {
			t, err := time.Parse("2006-01-02", *req.Birthdate)
			if err != nil {
				return models.Patient{}, fmt.Errorf("patients: update: parse birthdate: %w", err)
			}
			personReq.Birthdate = &t
		}
		if _, err := r.persons.UpdatePerson(ctx, id, personReq); err != nil {
			return models.Patient{}, err
		}
	}

	return r.GetPatient(ctx, id)
}

package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/tabibumrs/tabibu-server/modules/patients/models"
	personsmodels "github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"gorm.io/gorm"
)

func (r *Repo) Register(ctx context.Context, claims auth.Claims, req models.RegisterRequest) (models.Patient, error) {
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

	person := personsmodels.Person{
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
	}

	// Match on given_name/family_name/sex always, plus whichever of
	// primary_phone/birthdate is actually available (preferring phone) —
	// the same real patient registered twice (e.g. reception retried after
	// a network error, or the patient was already on file as a next-of-kin/
	// contact) should resolve to one Person row, not a duplicate.
	matchOn := map[string]any{
		"given_name":  req.GivenName,
		"family_name": req.FamilyName,
		"sex":         req.Sex,
	}
	if primaryPhone != nil {
		matchOn["primary_phone"] = *primaryPhone
	} else if birthdate != nil {
		matchOn["birthdate"] = *birthdate
	}

	// persons.MatchOrCreatePerson owns the persons table (and its own
	// email-uniqueness check) — patients never writes to it directly. This
	// can no longer join the patient insert below in one DB transaction (a
	// cross-module Service call can't join a caller's GORM transaction,
	// same tradeoff admin.CreateUserWithPerson/UpdateUser already accept) —
	// a patient-insert failure right after a successful person-match/create
	// is the unlikely edge case traded for a clean module boundary.
	createdPerson, err := r.persons.MatchOrCreatePerson(ctx, person, matchOn)
	if err != nil {
		return models.Patient{}, fmt.Errorf("patients: register: match or create person: %w", err)
	}

	// Patient.ID is always Person.ID (see models.Patient's own doc comment)
	// — if the match above found an existing person who's already a
	// patient, inserting a second patients row with that same id would
	// violate its primary key. Returning the existing patient instead makes
	// Register idempotent for a genuine re-registration, rather than
	// erroring on a constraint violation.
	if existing, err := r.GetPatient(ctx, createdPerson.ID); err == nil {
		return existing, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Patient{}, fmt.Errorf("patients: register: check existing patient: %w", err)
	}

	patient := models.Patient{
		ID:            createdPerson.ID,
		BloodGroup:    req.BloodGroup,
		AllergyStatus: req.AllergyStatus,
		CreatedBy:     &claims.UserID,
		Person:        createdPerson,
	}
	// Omit("Person") prevents GORM from re-inserting the association row
	// persons.MatchOrCreatePerson just matched or created.
	if err := r.db.WithContext(ctx).Omit("Person").Create(&patient).Error; err != nil {
		return models.Patient{}, fmt.Errorf("patients: register: insert patient: %w", err)
	}

	return patient, nil
}

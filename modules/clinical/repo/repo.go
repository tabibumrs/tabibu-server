package repo

import (
	"context"
	"errors"

	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/modules/clinical/models"
	"github.com/tabibumrs/tabibu-server/modules/concepts"
	"github.com/tabibumrs/tabibu-server/modules/visits"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

type Repository interface {
	RecordVitals(ctx context.Context, claims auth.Claims, encounterID int64, req models.RecordVitalsRequest) (models.VitalsResult, error)
	GetVitals(ctx context.Context, encounterID int64) (models.VitalsResult, error)
	ListVitals(ctx context.Context, filters models.ListVitalsFilters, p listquery.Params) (listquery.Page[models.PatientVitalsEntry], error)

	RecordAllergy(ctx context.Context, claims auth.Claims, patientID string, req models.RecordAllergyRequest) (models.AllergyEntry, error)
	GetAllergy(ctx context.Context, id int64) (models.AllergyEntry, error)
	ListAllergies(ctx context.Context, patientID string, p listquery.Params) (listquery.Page[models.AllergyEntry], error)
	UpdateAllergy(ctx context.Context, id int64, req models.UpdateAllergyRequest) (models.AllergyEntry, error)
	VoidAllergy(ctx context.Context, id int64, voidedBy, reason string) error
}

// ErrEncounterNotFound is returned by RecordVitals/GetVitals when the target
// encounter doesn't exist.
var ErrEncounterNotFound = errors.New("clinical: encounter not found")

// ErrConceptNotFound is returned when an ObservationEntry.ConceptUUID
// doesn't resolve to any concept.
var ErrConceptNotFound = errors.New("clinical: concept not found")

// ErrConceptNotInSet is returned when a resolved concept isn't a current
// member of the target concept set (e.g. Vital Signs) — the enforcement
// mechanism that keeps this endpoint concept-driven: only concepts an
// admin has explicitly added to the set are recordable here.
var ErrConceptNotInSet = errors.New("clinical: concept is not a member of the required set")

// ErrAllergyNotFound is returned by GetAllergy/UpdateAllergy/VoidAllergy
// when the target patient_allergies row doesn't exist (or is already
// voided).
var ErrAllergyNotFound = errors.New("clinical: allergy not found")

var _ Repository = (*Repo)(nil)

type Repo struct {
	db       *gorm.DB
	concepts concepts.Service
	visits   visits.Service
}

func New(d *db.DB, conceptsService concepts.Service, visitsService visits.Service) *Repo {
	return &Repo{db: d.ORM, concepts: conceptsService, visits: visitsService}
}

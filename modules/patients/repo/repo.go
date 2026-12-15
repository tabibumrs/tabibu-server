package repo

import (
	"context"
	"errors"

	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/modules/patients/models"
	"github.com/tabibumrs/tabibu-server/modules/persons"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

// Repository is the single source of truth for patient data operations.
// Service in the patients package is a direct alias of this interface,
// so any method added here is automatically part of the cross-module contract.
type Repository interface {
	Register(ctx context.Context, claims auth.Claims, req models.RegisterRequest) (models.Patient, error)
	GetPatient(ctx context.Context, id string) (models.Patient, error)
	// includeNames requests bulk-resolved ?include= data (see
	// models.ListPatientsIncludeOptions) — nil/empty is the common case,
	// runs no differently than before this field existed. Non-empty wraps
	// the query and the include resolution in one transaction (see
	// list_patients.go's own doc comment).
	ListPatients(ctx context.Context, filters models.ListFilters, p listquery.Params, includeNames []string) (listquery.Page[models.Patient], error)
	FindPatientIDs(ctx context.Context, filters models.ListFilters) ([]string, error)
	GetPatientsByIDs(ctx context.Context, ids []string) ([]models.Patient, error)
	UpdatePatient(ctx context.Context, id string, req models.UpdatePatientRequest) (models.Patient, error)
	VoidPatient(ctx context.Context, id, voidedBy, reason string) (models.Patient, error)

	CreatePatientIdentifier(ctx context.Context, patientID string, req models.CreateIdentifierRequest) (models.PatientIdentifier, error)
	ListPatientIdentifiers(ctx context.Context, patientID string, p listquery.Params) (listquery.Page[models.PatientIdentifier], error)
	UpdateIdentifier(ctx context.Context, id int64, req models.UpdateIdentifierRequest) (models.PatientIdentifier, error)
	VoidPatientIdentifier(ctx context.Context, id int64) error
	ListIdentifierTypes(ctx context.Context, filters models.ListIdentifierTypesFilters, p listquery.Params) (listquery.Page[models.PatientIdentifierType], error)

	CreateQueueEntry(ctx context.Context, patientID string, visitID int64, service string, departmentID *int64, priority enums.TriagePriority) (models.PatientQueue, error)
	ListQueueEntries(ctx context.Context, filters models.ListQueueFilters, p listquery.Params, includeNames []string) (listquery.Page[models.PatientQueue], error)
	UpdateQueueEntry(ctx context.Context, id int64, req models.UpdateQueueEntryRequest) (models.PatientQueue, error)
	DeleteQueueEntriesForVisit(ctx context.Context, visitID int64) error
}

// ErrUnknownIdentifierType is returned when an identifier_type name doesn't
// match any seeded patient_identifier_types row.
var ErrUnknownIdentifierType = errors.New("patients: unknown identifier type")

// ErrPatientNotFound is returned by VoidPatient when the target row doesn't
// exist or is already voided.
var ErrPatientNotFound = errors.New("patients: patient not found")

// ErrIdentifierNotFound is returned by VoidPatientIdentifier when the target
// row doesn't exist or is already voided.
var ErrIdentifierNotFound = errors.New("patients: identifier not found")

// ErrQueueEntryNotFound is returned by UpdateQueueEntry when the target row
// doesn't exist.
var ErrQueueEntryNotFound = errors.New("patients: queue entry not found")

var _ Repository = (*Repo)(nil) // compile-time: Repo must implement Repository

type Repo struct {
	db      *gorm.DB
	persons persons.Service
}

func New(d *db.DB, personsService persons.Service) *Repo {
	return &Repo{db: d.ORM, persons: personsService}
}

package repo

import (
	"context"
	"errors"

	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/modules/patients/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

// Repository is the single source of truth for patient data operations.
// Service in the patients package is a direct alias of this interface,
// so any method added here is automatically part of the cross-module contract.
type Repository interface {
	Register(ctx context.Context, claims auth.Claims, req models.RegisterRequest) (models.Patient, error)
	GetPatient(ctx context.Context, id string) (models.Patient, error)
	ListPatients(ctx context.Context, filters models.ListFilters, p listquery.Params) (listquery.Page[models.Patient], error)
	VoidPatient(ctx context.Context, id, voidedBy, reason string) error

	CreatePatientIdentifier(ctx context.Context, patientID, identifierTypeName, identifier string, preferred bool) (models.PatientIdentifier, error)
	ListPatientIdentifiers(ctx context.Context, patientID string, p listquery.Params) (listquery.Page[models.PatientIdentifier], error)
	VoidPatientIdentifier(ctx context.Context, id int64) error

	CreateQueueEntry(ctx context.Context, patientID string, visitID int64, service string, departmentID *int64) (models.PatientQueue, error)
	ListQueueEntriesForPatient(ctx context.Context, patientID string, p listquery.Params) (listquery.Page[models.PatientQueue], error)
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

var _ Repository = (*Repo)(nil) // compile-time: Repo must implement Repository

type Repo struct {
	db *gorm.DB
}

func New(d *db.DB) *Repo {
	return &Repo{db: d.ORM}
}

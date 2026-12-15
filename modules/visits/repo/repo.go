package repo

import (
	"context"
	"errors"

	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/modules/concepts"
	"github.com/tabibumrs/tabibu-server/modules/patients"
	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

type Repository interface {
	CreateVisit(ctx context.Context, claims auth.Claims, req models.CreateVisitRequest) (models.Visit, error)
	HasActiveVisit(ctx context.Context, patientID string) (bool, error)
	GetVisit(ctx context.Context, id int64) (models.Visit, error)
	ListVisits(ctx context.Context, filters models.ListVisitsFilters, p listquery.Params, includeNames []string) (listquery.Page[models.Visit], error)
	ListVisitTypes(ctx context.Context, filters models.ListVisitTypesFilters, p listquery.Params) (listquery.Page[models.VisitType], error)
	UpdateVisit(ctx context.Context, id int64, req models.UpdateVisitRequest) (models.Visit, error)
	VoidVisit(ctx context.Context, id int64, voidedBy, reason string) error

	CreateEncounter(ctx context.Context, claims auth.Claims, visitID int64, req models.CreateEncounterRequest) (models.Encounter, error)
	GetEncounter(ctx context.Context, id int64) (models.Encounter, error)
	ListEncounters(ctx context.Context, filters models.ListEncountersFilters, p listquery.Params) (listquery.Page[models.Encounter], error)
	UpdateEncounter(ctx context.Context, id int64, req models.UpdateEncounterRequest) (models.Encounter, error)
	VoidEncounter(ctx context.Context, id int64, voidedBy, reason string) error
	ListEncounterTypes(ctx context.Context, filters models.ListEncounterTypesFilters, p listquery.Params) (listquery.Page[models.EncounterType], error)
	GetEncounterType(ctx context.Context, id int) (models.EncounterType, error)
	CreateEncounterType(ctx context.Context, name, description string) (models.EncounterType, error)
	UpdateEncounterType(ctx context.Context, id int, req models.UpdateEncounterTypeRequest) (models.EncounterType, error)
	RetireEncounterType(ctx context.Context, id int) error

	CreateEncounterDiagnosis(ctx context.Context, claims auth.Claims, encounterID int64, req models.CreateEncounterDiagnosisRequest) (models.EncounterDiagnosisEntry, error)
	ListEncounterDiagnoses(ctx context.Context, encounterID int64) ([]models.EncounterDiagnosisEntry, error)
	ListPatientDiagnoses(ctx context.Context, patientID string, p listquery.Params) (listquery.Page[models.EncounterDiagnosisEntry], error)
	UpdateEncounterDiagnosis(ctx context.Context, id int64, req models.UpdateEncounterDiagnosisRequest) (models.EncounterDiagnosisEntry, error)
	VoidEncounterDiagnosis(ctx context.Context, id int64) error

	ListEncounterRoles(ctx context.Context, filters models.ListEncounterRolesFilters, p listquery.Params) (listquery.Page[models.EncounterRole], error)
	CreateEncounterRole(ctx context.Context, name string) (models.EncounterRole, error)
	AddEncounterProvider(ctx context.Context, encounterID int64, req models.AddEncounterProviderRequest) (models.EncounterProviderEntry, error)
	ListEncounterProviders(ctx context.Context, encounterID int64) ([]models.EncounterProviderEntry, error)
	RemoveEncounterProvider(ctx context.Context, id int64) error

	CreateAppointment(ctx context.Context, claims auth.Claims, req models.CreateAppointmentRequest) (models.Appointment, error)
	GetAppointment(ctx context.Context, id int64) (models.Appointment, error)
	ListAppointments(ctx context.Context, filters models.ListAppointmentsFilters, p listquery.Params, includeNames []string) (listquery.Page[models.Appointment], error)
	UpdateAppointment(ctx context.Context, id int64, req models.UpdateAppointmentRequest) (models.Appointment, error)
	VoidAppointment(ctx context.Context, id int64) error
	// CheckInAppointment marks the appointment ongoing and opens a visit for
	// its patient in its department (or reuses the patient's active visit).
	CheckInAppointment(ctx context.Context, claims auth.Claims, id int64) (models.Appointment, models.Visit, error)
}

// ErrPatientNotFound is returned by CreateVisit when req.PatientID doesn't
// resolve via patients.Service — kept as a sentinel so the handler can map
// it to apierr.CodePatientNotFound without this package importing gorm's
// ErrRecordNotFound through a dependency it doesn't own.
var ErrPatientNotFound = errors.New("visits: patient not found")

// ErrVisitNotFound is returned by CreateEncounter when the target visit
// doesn't exist, and by VoidVisit when the target row doesn't exist or is
// already voided.
var ErrVisitNotFound = errors.New("visits: visit not found")

// ErrEncounterNotFound is returned by VoidEncounter when the target row
// doesn't exist or is already voided.
var ErrEncounterNotFound = errors.New("visits: encounter not found")

// ErrVisitTypeNotFound is returned by CreateVisit when an explicit
// visit_type_id doesn't resolve to a non-retired visit_types row.
var ErrVisitTypeNotFound = errors.New("visits: visit type not found")

// ErrPatientHasActiveVisit is returned by CreateVisit when req.PatientID
// already has a non-voided visit whose status is active — a patient can
// only be in one active visit at a time.
var ErrPatientHasActiveVisit = errors.New("visits: patient already has an active visit")

// ErrVisitNotActive is returned by UpdateVisit when req.Status is set but
// the target visit's current status isn't active — only an active visit can
// be closed through this route.
var ErrVisitNotActive = errors.New("visits: visit is not active")

// ErrEncounterTypeNameTaken is returned by CreateEncounterType/
// UpdateEncounterType when name would otherwise violate the DB's
// UNIQUE(encounter_types.name) constraint.
var ErrEncounterTypeNameTaken = errors.New("visits: encounter type name already taken")

// ErrEncounterTypeNotFound is returned by UpdateEncounterType/
// RetireEncounterType when the target row doesn't exist or is already
// retired.
var ErrEncounterTypeNotFound = errors.New("visits: encounter type not found")

// ErrConceptNotFound is returned by CreateEncounterDiagnosis when a
// DiagnosisConceptUUID doesn't resolve to any concept.
var ErrConceptNotFound = errors.New("visits: concept not found")

// ErrDiagnosisNotFound is returned by VoidEncounterDiagnosis when the
// target row doesn't exist or is already voided.
var ErrDiagnosisNotFound = errors.New("visits: diagnosis not found")

// ErrEncounterRoleNotFound is returned by AddEncounterProvider when
// req.EncounterRoleID doesn't resolve to a non-retired encounter_roles row.
var ErrEncounterRoleNotFound = errors.New("visits: encounter role not found")

// ErrEncounterProviderNotFound is returned by RemoveEncounterProvider when
// the target row doesn't exist or is already voided.
var ErrEncounterProviderNotFound = errors.New("visits: encounter provider not found")

// ErrAppointmentNotFound is returned when the target appointment doesn't
// exist or is voided.
var ErrAppointmentNotFound = errors.New("visits: appointment not found")

// ErrAppointmentClosed is returned when an update or check-in targets an
// appointment already completed or cancelled.
var ErrAppointmentClosed = errors.New("visits: appointment already completed or cancelled")

var _ Repository = (*Repo)(nil)

type Repo struct {
	db       *gorm.DB
	patients patients.Service
	concepts concepts.Service
}

func New(d *db.DB, patientsService patients.Service, conceptsService concepts.Service) *Repo {
	return &Repo{db: d.ORM, patients: patientsService, concepts: conceptsService}
}

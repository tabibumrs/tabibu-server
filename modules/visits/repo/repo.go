package repo

import (
	"context"
	"errors"

	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/modules/patients"
	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

type Repository interface {
	CreateVisit(ctx context.Context, claims auth.Claims, req models.CreateVisitRequest) (models.Visit, error)
	GetVisit(ctx context.Context, id int64) (models.Visit, error)
	ListVisitsForPatient(ctx context.Context, patientID string, p listquery.Params) (listquery.Page[models.Visit], error)
	VoidVisit(ctx context.Context, id int64, voidedBy, reason string) error

	CreateEncounter(ctx context.Context, claims auth.Claims, visitID int64, req models.CreateEncounterRequest) (models.Encounter, error)
	GetEncounter(ctx context.Context, id int64) (models.Encounter, error)
	VoidEncounter(ctx context.Context, id int64, voidedBy, reason string) error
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

var _ Repository = (*Repo)(nil)

type Repo struct {
	db       *gorm.DB
	patients patients.Service
}

func New(d *db.DB, patientsService patients.Service) *Repo {
	return &Repo{db: d.ORM, patients: patientsService}
}

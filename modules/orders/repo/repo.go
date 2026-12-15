package repo

import (
	"context"
	"errors"

	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/modules/concepts"
	"github.com/tabibumrs/tabibu-server/modules/inventory"
	"github.com/tabibumrs/tabibu-server/modules/orders/models"
	"github.com/tabibumrs/tabibu-server/modules/patients"
	"github.com/tabibumrs/tabibu-server/modules/visits"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

type Repository interface {
	CreateOrder(ctx context.Context, claims auth.Claims, req models.CreateOrderRequest) (models.Order, error)
	// GetOrder eager-loads the order's DrugOrder when present — order
	// details are static once created, so callers fetch in full upfront
	// rather than lazily.
	GetOrder(ctx context.Context, id int64) (models.Order, error)
	ListOrders(ctx context.Context, filters models.ListOrdersFilters, p listquery.Params, includeNames []string) (listquery.Page[models.Order], error)
	UpdateOrder(ctx context.Context, id int64, req models.UpdateOrderRequest) (models.Order, error)
	VoidOrder(ctx context.Context, id int64, voidedBy, reason string) error
}

// ErrPatientNotFound is returned by CreateOrder when req.PatientID doesn't
// resolve via patients.Service.
var ErrPatientNotFound = errors.New("orders: patient not found")

// ErrEncounterNotFound is returned by CreateOrder when req.EncounterID
// doesn't resolve via visits.Service.
var ErrEncounterNotFound = errors.New("orders: encounter not found")

// ErrOrderableNotFound is returned by CreateOrder when req.OrderableID is
// set but doesn't resolve via inventory.Service (translated from
// inventory's own lookup failure — kept as orders' own sentinel, not
// re-exported from inventory, so orders' error vocabulary stays
// self-contained per design.md §1).
var ErrOrderableNotFound = errors.New("orders: orderable not found")

// ErrOrderNotFound is returned by GetOrder/UpdateOrder when the target row
// doesn't exist or is voided, and by VoidOrder when the target row doesn't
// exist or is already voided.
var ErrOrderNotFound = errors.New("orders: order not found")

// ErrDrugNotFound is returned by CreateOrder when req.DrugOrder.DrugID is
// set but doesn't resolve to an active drug via inventory.Service
// (translated the same way as ErrOrderableNotFound above).
var ErrDrugNotFound = errors.New("orders: drug not found")

var _ Repository = (*Repo)(nil)

type Repo struct {
	db        *gorm.DB
	patients  patients.Service
	visits    visits.Service
	concepts  concepts.Service
	inventory inventory.Service
}

func New(d *db.DB, patientsService patients.Service, visitsService visits.Service, conceptsService concepts.Service, inventoryService inventory.Service) *Repo {
	return &Repo{db: d.ORM, patients: patientsService, visits: visitsService, concepts: conceptsService, inventory: inventoryService}
}

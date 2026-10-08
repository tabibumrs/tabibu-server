package repo

import (
	"context"
	"errors"

	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/modules/inventory/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

type Repository interface {
	CreateInventoryItem(ctx context.Context, claims auth.Claims, req models.CreateInventoryItemRequest) (models.InventoryItem, error)
	ListInventoryItems(ctx context.Context, filters models.ListInventoryItemsFilters, p listquery.Params) (listquery.Page[models.InventoryItem], error)
	// GetInventoryItem eager-loads batches and recent movements — the
	// detail screen shows everything at once.
	GetInventoryItem(ctx context.Context, id string) (models.InventoryItemWithStock, error)
	// GetInventoryItemByDrugID backs orders.CreateOrder's stock lookup for a
	// drug order — ok is false (not an error) when no inventory item links
	// to this drug yet.
	GetInventoryItemByDrugID(ctx context.Context, drugID string) (models.InventoryItem, bool, error)
	CreateBatch(ctx context.Context, claims auth.Claims, req models.CreateBatchRequest) (models.InventoryBatch, error)
	AdjustStock(ctx context.Context, claims auth.Claims, req models.AdjustStockRequest) error
	// CreateDispense records the dispense only — it does not touch stock.
	CreateDispense(ctx context.Context, claims auth.Claims, req models.CreateDispenseRequest) (models.InventoryDispense, error)
	// ApplyDispenseDecrement is called by the async consumer, idempotent
	// via the dispense row's own processed_at marker.
	ApplyDispenseDecrement(ctx context.Context, dispenseID string) error

	// Catalog — moved from orders.Service (orders depends on
	// inventory.Service for these now, not the other way around).
	ListOrderables(ctx context.Context, filters models.ListOrderablesFilters, p listquery.Params) (listquery.Page[models.Orderable], error)
	GetOrderable(ctx context.Context, id int64) (models.Orderable, error)
	CreateOrderable(ctx context.Context, claims auth.Claims, req models.CreateOrderableRequest) (models.Orderable, error)
	ListDrugs(ctx context.Context, filters models.ListDrugsFilters, p listquery.Params) (listquery.Page[models.Drug], error)
	GetDrug(ctx context.Context, id string) (models.Drug, error)
	CreateDrug(ctx context.Context, claims auth.Claims, req models.CreateDrugRequest) (models.Drug, error)
}

var ErrInventoryItemNotFound = errors.New("inventory: inventory item not found")
var ErrDuplicateItemCode = errors.New("inventory: item code already in use")
var ErrInsufficientStock = errors.New("inventory: insufficient stock")
var ErrOrderNotFound = errors.New("inventory: order not found")
var ErrOrderableNotFound = errors.New("inventory: orderable not found")
var ErrDuplicateOrderableCode = errors.New("inventory: orderable code already in use")
var ErrDrugNotFound = errors.New("inventory: drug not found")
var ErrDrugOrDrugIDRequired = errors.New("inventory: a drug-category item needs either drug_id or drug")

var _ Repository = (*Repo)(nil)

type Repo struct {
	db *gorm.DB
}

func New(d *db.DB) *Repo {
	return &Repo{db: d.ORM}
}

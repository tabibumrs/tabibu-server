package repo

import (
	"context"
	"errors"

	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/modules/inventory/models"
	"github.com/tabibumrs/tabibu-server/modules/orders"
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
	CreateBatch(ctx context.Context, claims auth.Claims, req models.CreateBatchRequest) (models.InventoryBatch, error)
	AdjustStock(ctx context.Context, claims auth.Claims, req models.AdjustStockRequest) error
	// CreateDispense records the dispense only — it does not touch stock.
	CreateDispense(ctx context.Context, claims auth.Claims, req models.CreateDispenseRequest) (models.InventoryDispense, error)
	// ApplyDispenseDecrement is called by the async consumer, idempotent
	// via the dispense row's own processed_at marker.
	ApplyDispenseDecrement(ctx context.Context, dispenseID string) error
}

var ErrInventoryItemNotFound = errors.New("inventory: inventory item not found")
var ErrDuplicateItemCode = errors.New("inventory: item code already in use")
var ErrInsufficientStock = errors.New("inventory: insufficient stock")
var ErrOrderNotFound = errors.New("inventory: order not found")

var _ Repository = (*Repo)(nil)

type Repo struct {
	db     *gorm.DB
	orders orders.Service
}

func New(d *db.DB, ordersService orders.Service) *Repo {
	return &Repo{db: d.ORM, orders: ordersService}
}

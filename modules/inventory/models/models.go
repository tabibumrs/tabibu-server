package models

import (
	"time"

	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// GORM tags are present on these domain models because each one maps 1:1 to its
// DB table with no transformation needed (§13 of design.md).

type InventoryItem struct {
	ID              string   `json:"id" gorm:"primaryKey;column:id;type:uuid"`
	DepartmentID    int64    `json:"department_id" gorm:"column:department_id"`
	ConceptID       *int     `json:"concept_id,omitempty" gorm:"column:concept_id"`
	DrugID          *string  `json:"drug_id,omitempty" gorm:"column:drug_id;type:uuid"`
	ItemName        string   `json:"item_name" gorm:"column:item_name"`
	ItemCode        string   `json:"item_code" gorm:"column:item_code"`
	UnitOfMeasure   *string  `json:"unit_of_measure,omitempty" gorm:"column:unit_of_measure"`
	CurrentQuantity float64  `json:"current_quantity" gorm:"column:current_quantity"`
	ReorderLevel    *float64 `json:"reorder_level,omitempty" gorm:"column:reorder_level"`
	// Category distinguishes drug/supply/equipment stock — backs the
	// inventory screen's Drugs/Supplies/Equipment tabs (a real column,
	// added deliberately rather than derived, since nothing else in the
	// schema cleanly separates "supply" from "equipment").
	Category  string     `json:"category" gorm:"column:category"`
	IsActive  bool       `json:"is_active" gorm:"column:is_active"`
	CreatedAt time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt *time.Time `json:"updated_at,omitempty" gorm:"column:updated_at;autoUpdateTime"`
	Retired   bool       `json:"retired" gorm:"column:retired"`
}

func (InventoryItem) TableName() string { return "inventory_items" }

type InventoryItemAttributeType struct {
	ID             int                `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	Name           string             `json:"name" gorm:"column:name"`
	Description    *string            `json:"description,omitempty" gorm:"column:description"`
	DepartmentID   *int64             `json:"department_id,omitempty" gorm:"column:department_id"`
	ConceptClassID *int               `json:"concept_class_id,omitempty" gorm:"column:concept_class_id"`
	Datatype       enums.AttrDatatype `json:"datatype" gorm:"column:datatype"`
	ConceptID      *int               `json:"concept_id,omitempty" gorm:"column:concept_id"`
	Required       bool               `json:"required" gorm:"column:required"`
	SortWeight     int                `json:"sort_weight" gorm:"column:sort_weight"`
	Retired        bool               `json:"retired" gorm:"column:retired"`
}

func (InventoryItemAttributeType) TableName() string { return "inventory_item_attribute_types" }

type InventoryItemAttribute struct {
	ID              int64  `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	InventoryItemID string `json:"inventory_item_id" gorm:"column:inventory_item_id;type:uuid"`
	AttributeTypeID int    `json:"attribute_type_id" gorm:"column:attribute_type_id"`
	ValueReference  string `json:"value_reference" gorm:"column:value_reference"`
}

func (InventoryItemAttribute) TableName() string { return "inventory_item_attributes" }

type InventoryBatch struct {
	ID              string     `json:"id" gorm:"primaryKey;column:id;type:uuid"`
	InventoryItemID string     `json:"inventory_item_id" gorm:"column:inventory_item_id;type:uuid"`
	BatchNumber     string     `json:"batch_number" gorm:"column:batch_number"`
	ExpiryDate      *time.Time `json:"expiry_date,omitempty" gorm:"column:expiry_date"`
	Quantity        float64    `json:"quantity" gorm:"column:quantity"`
	CreatedAt       time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
}

func (InventoryBatch) TableName() string { return "inventory_batches" }

type InventoryMovement struct {
	ID              string    `json:"id" gorm:"primaryKey;column:id;type:uuid"`
	InventoryItemID string    `json:"inventory_item_id" gorm:"column:inventory_item_id;type:uuid"`
	BatchID         *string   `json:"batch_id,omitempty" gorm:"column:batch_id;type:uuid"`
	DepartmentID    *int64    `json:"department_id,omitempty" gorm:"column:department_id"`
	MovementType    string    `json:"movement_type" gorm:"column:movement_type"`
	Quantity        float64   `json:"quantity" gorm:"column:quantity"`
	PerformedBy     *string   `json:"performed_by,omitempty" gorm:"column:performed_by;type:uuid"`
	Notes           *string   `json:"notes,omitempty" gorm:"column:notes"`
	CreatedAt       time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
}

func (InventoryMovement) TableName() string { return "inventory_movements" }

// InventoryDispense moved here from modules/orders/models — the write it
// represents (decrement current_quantity, insert a movement row) is an
// inventory action referencing an order, not an orders action; orders never
// imports inventory. ProcessedAt is the idempotency claim for the async
// decrement consumer (see repo.ApplyDispenseDecrement): nil until the
// consumer has applied this dispense's stock effect, set exactly once via a
// conditional UPDATE ... WHERE processed_at IS NULL — no separate claims
// table needed, this row already is the intent record.
type InventoryDispense struct {
	ID              string     `json:"id" gorm:"primaryKey;column:id;type:uuid"`
	InventoryItemID string     `json:"inventory_item_id" gorm:"column:inventory_item_id;type:uuid"`
	BatchID         *string    `json:"batch_id,omitempty" gorm:"column:batch_id;type:uuid"`
	DepartmentID    int64      `json:"department_id" gorm:"column:department_id"`
	PatientID       string     `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	OrderID         *int64     `json:"order_id,omitempty" gorm:"column:order_id"`
	DrugOrderID     *int64     `json:"drug_order_id,omitempty" gorm:"column:drug_order_id"`
	Quantity        float64    `json:"quantity" gorm:"column:quantity"`
	DispensedBy     *string    `json:"dispensed_by,omitempty" gorm:"column:dispensed_by;type:uuid"`
	DispensedAt     time.Time  `json:"dispensed_at" gorm:"column:dispensed_at;autoCreateTime"`
	Notes           *string    `json:"notes,omitempty" gorm:"column:notes"`
	ProcessedAt     *time.Time `json:"processed_at,omitempty" gorm:"column:processed_at"`
}

func (InventoryDispense) TableName() string { return "inventory_dispenses" }

// Orderable, OrderableAttributeType, OrderableAttribute, Drug moved here
// from modules/orders/models — inventory now owns the full catalog
// (what exists, pricing, codes) as well as stock; orders references these
// only by id and depends on inventory.Service for catalog lookups (orders
// never imports inventory, matching the InventoryDispense precedent above).

type Orderable struct {
	ID           int64      `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	ConceptID    int        `json:"concept_id" gorm:"column:concept_id"`
	DepartmentID int64      `json:"department_id" gorm:"column:department_id"`
	Code         string     `json:"code" gorm:"column:code"`
	Price        float64    `json:"price" gorm:"column:price"`
	Quantity     float64    `json:"quantity" gorm:"column:quantity"`
	IsPanel      bool       `json:"is_panel" gorm:"column:is_panel"`
	IsActive     bool       `json:"is_active" gorm:"column:is_active"`
	CreatedAt    time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    *time.Time `json:"updated_at,omitempty" gorm:"column:updated_at;autoUpdateTime"`
	Retired      bool       `json:"retired" gorm:"column:retired"`
	// InventoryItemID optionally links an equipment/service orderable (e.g.
	// "MRI scan") to its backing InventoryItem (e.g. "MRI machine") — any
	// category, not equipment-only. Catalog link only: no reservation or
	// availability-toggle logic: that's explicit future work.
	InventoryItemID *string `json:"inventory_item_id,omitempty" gorm:"column:inventory_item_id;type:uuid"`
}

func (Orderable) TableName() string { return "orderables" }

type OrderableAttributeType struct {
	ID             int                `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	Name           string             `json:"name" gorm:"column:name"`
	Description    *string            `json:"description,omitempty" gorm:"column:description"`
	DepartmentID   *int64             `json:"department_id,omitempty" gorm:"column:department_id"`
	ConceptClassID *int               `json:"concept_class_id,omitempty" gorm:"column:concept_class_id"`
	Datatype       enums.AttrDatatype `json:"datatype" gorm:"column:datatype"`
	ConceptID      *int               `json:"concept_id,omitempty" gorm:"column:concept_id"`
	Required       bool               `json:"required" gorm:"column:required"`
	SortWeight     int                `json:"sort_weight" gorm:"column:sort_weight"`
	Retired        bool               `json:"retired" gorm:"column:retired"`
}

func (OrderableAttributeType) TableName() string { return "orderable_attribute_types" }

type OrderableAttribute struct {
	ID              int64  `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	OrderableID     int64  `json:"orderable_id" gorm:"column:orderable_id"`
	AttributeTypeID int    `json:"attribute_type_id" gorm:"column:attribute_type_id"`
	ValueReference  string `json:"value_reference" gorm:"column:value_reference"`
}

func (OrderableAttribute) TableName() string { return "orderable_attributes" }

type Drug struct {
	ID               string  `json:"id" gorm:"primaryKey;column:id;type:uuid"`
	ConceptID        int     `json:"concept_id" gorm:"column:concept_id"`
	GenericName      string  `json:"generic_name" gorm:"column:generic_name"`
	Strength         *string `json:"strength,omitempty" gorm:"column:strength"`
	DosageForm       *string `json:"dosage_form,omitempty" gorm:"column:dosage_form"`
	TherapeuticClass *string `json:"therapeutic_class,omitempty" gorm:"column:therapeutic_class"`
	ScheduleClass    *string `json:"schedule_class,omitempty" gorm:"column:schedule_class"`
	IsControlled     bool    `json:"is_controlled" gorm:"column:is_controlled"`
	IsActive         bool    `json:"is_active" gorm:"column:is_active"`
}

func (Drug) TableName() string { return "drugs" }

var ListOrderablesFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by code"},
	{Field: "department_id", Type: listquery.FieldTypeInt, Label: "Filter by department id"},
	{Field: "is_active", Type: listquery.FieldTypeBool, Label: "Filter by active status"},
}

type ListOrderablesFilters struct {
	Query        string
	DepartmentID int64
	IsActive     *bool
}

var OrderableSortOptions = []listquery.SortOption{
	{Field: "code", Type: listquery.FieldTypeString, Label: "Code"},
}

var ListDrugsFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by generic name"},
	{Field: "is_active", Type: listquery.FieldTypeBool, Label: "Filter by active status"},
}

type ListDrugsFilters struct {
	Query    string
	IsActive *bool
}

var DrugSortOptions = []listquery.SortOption{
	{Field: "generic_name", Type: listquery.FieldTypeString, Label: "Generic name"},
}

// CreateDrugRequest catalogs a drug — on its own (no stock yet) via
// POST /inventory/drugs, or inline as part of CreateInventoryItemRequest.Drug
// when a drug-category item is created in one step.
type CreateDrugRequest struct {
	ConceptID        int     `json:"concept_id" pine:"required"`
	GenericName      string  `json:"generic_name" pine:"required"`
	Strength         *string `json:"strength,omitempty"`
	DosageForm       *string `json:"dosage_form,omitempty"`
	TherapeuticClass *string `json:"therapeutic_class,omitempty"`
	ScheduleClass    *string `json:"schedule_class,omitempty"`
	IsControlled     bool    `json:"is_controlled,omitempty"`
}

// CreateOrderableRequest. InventoryItemID is validated to exist (any
// category) when set — see repo.CreateOrderable.
type CreateOrderableRequest struct {
	ConceptID       int     `json:"concept_id" pine:"required"`
	DepartmentID    int64   `json:"department_id" pine:"required"`
	Code            string  `json:"code" pine:"required"`
	Price           float64 `json:"price" pine:"required"`
	Quantity        float64 `json:"quantity,omitempty"`
	IsPanel         bool    `json:"is_panel,omitempty"`
	InventoryItemID *string `json:"inventory_item_id,omitempty"`
}

// InventoryItemWithStock is GetInventoryItem's response shape — eager-loads
// batches and recent movements in one call so the detail screen can display
// everything at once, per the stakes involved (a hospital's stock ledger,
// not a place to summarize away detail).
type InventoryItemWithStock struct {
	InventoryItem
	Batches         []InventoryBatch    `json:"batches"`
	RecentMovements []InventoryMovement `json:"recent_movements"`
}

var InventoryItemSortOptions = []listquery.SortOption{
	{Field: "item_name", Type: listquery.FieldTypeString, Label: "Item name"},
}

type ListInventoryItemsFilters struct {
	Query        string
	DepartmentID int64
	Category     string
	DrugID       string
}

var ListInventoryItemsFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by item name or code"},
	{Field: "department_id", Type: listquery.FieldTypeInt, Label: "Filter by department id"},
	{Field: "category", Type: listquery.FieldTypeString, Label: "Filter by category (drug, supply, equipment)"},
	{Field: "drug_id", Type: listquery.FieldTypeUUID, Label: "Filter to the inventory item linked to this drug"},
}

// CreateInventoryItemRequest. ReorderLevel is required (not merely
// nullable at the DB level) — a hospital's stock ledger should never lack a
// low-stock threshold. InitialQuantity, when > 0, seeds real stock through
// the same batch+movement path a later restock would use (see
// repo.CreateInventoryItem) — current_quantity is never written directly,
// so the audit trail is complete from an item's very first unit.
type CreateInventoryItemRequest struct {
	ItemName           string     `json:"item_name" pine:"required"`
	ItemCode           string     `json:"item_code" pine:"required"`
	DepartmentID       int64      `json:"department_id" pine:"required"`
	Category           string     `json:"category" pine:"required"`
	ConceptID          *int       `json:"concept_id,omitempty"`
	DrugID             *string    `json:"drug_id,omitempty"`
	UnitOfMeasure      *string    `json:"unit_of_measure,omitempty"`
	ReorderLevel       float64    `json:"reorder_level" pine:"required"`
	InitialQuantity    float64    `json:"initial_quantity,omitempty"`
	InitialBatchNumber *string    `json:"initial_batch_number,omitempty"`
	InitialExpiryDate  *time.Time `json:"initial_expiry_date,omitempty"`
	// Drug creates the Drug row in the same request when Category == "drug"
	// and DrugID is nil — the one-swoop path (see repo.CreateInventoryItem).
	// When DrugID is set instead, Drug is ignored — linking an existing drug.
	Drug *CreateDrugRequest `json:"drug,omitempty"`
}

// CreateBatchRequest receives new stock into an existing item (e.g. a fresh
// shipment) — always via a real batch + a "receipt" movement row, never a
// bare current_quantity write.
type CreateBatchRequest struct {
	InventoryItemID string     `json:"inventory_item_id" pine:"required"`
	BatchNumber     string     `json:"batch_number" pine:"required"`
	Quantity        float64    `json:"quantity" pine:"required"`
	ExpiryDate      *time.Time `json:"expiry_date,omitempty"`
}

// AdjustStockRequest is a manual correction (breakage, expiry write-off,
// physical count reconciliation) — Reason is always required given the
// stakes involved; Delta can be negative.
type AdjustStockRequest struct {
	InventoryItemID string  `json:"inventory_item_id" pine:"required"`
	BatchID         *string `json:"batch_id,omitempty"`
	Delta           float64 `json:"delta" pine:"required"`
	Reason          string  `json:"reason" pine:"required"`
}

// CreateDispenseRequest records a dispense synchronously — the stock effect
// (current_quantity decrement + movement row) is applied asynchronously,
// see repo.ApplyDispenseDecrement.
type CreateDispenseRequest struct {
	InventoryItemID string  `json:"inventory_item_id" pine:"required"`
	BatchID         *string `json:"batch_id,omitempty"`
	DepartmentID    int64   `json:"department_id" pine:"required"`
	PatientID       string  `json:"patient_id" pine:"required"`
	OrderID         *int64  `json:"order_id,omitempty"`
	DrugOrderID     *int64  `json:"drug_order_id,omitempty"`
	Quantity        float64 `json:"quantity" pine:"required"`
	Notes           *string `json:"notes,omitempty"`
}

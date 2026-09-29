package models

import (
	"time"

	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// GORM tags are present on these domain models because each one maps 1:1 to its
// DB table with no transformation needed (§13 of design.md).

type Order struct {
	ID                    int64                `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	OrderableID           *int64               `json:"orderable_id,omitempty" gorm:"column:orderable_id"`
	ConceptID             int                  `json:"concept_id" gorm:"column:concept_id"`
	DepartmentID          int64                `json:"department_id" gorm:"column:department_id"`
	PatientID             string               `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	EncounterID           int64                `json:"encounter_id" gorm:"column:encounter_id"`
	OrderGroupID          *int64               `json:"order_group_id,omitempty" gorm:"column:order_group_id"`
	OrdererStaffID        string               `json:"orderer_staff_id" gorm:"column:orderer_staff_id;type:uuid"`
	OrderNumber           *string              `json:"order_number,omitempty" gorm:"column:order_number"`
	CareSetting           enums.CareSetting    `json:"care_setting" gorm:"column:care_setting"`
	Priority              enums.TriagePriority `json:"priority" gorm:"column:priority"`
	Status                enums.OrderStatus    `json:"status" gorm:"column:status"`
	PaymentStatus         enums.PaymentStatus  `json:"payment_status" gorm:"column:payment_status"`
	UnitPrice             *float64             `json:"unit_price,omitempty" gorm:"column:unit_price"`
	Instructions          *string              `json:"instructions,omitempty" gorm:"column:instructions"`
	OrderReasonConceptID  *int                 `json:"order_reason_concept_id,omitempty" gorm:"column:order_reason_concept_id"`
	FulfillingEncounterID *int64               `json:"fulfilling_encounter_id,omitempty" gorm:"column:fulfilling_encounter_id"`
	FulfilledBy           *string              `json:"fulfilled_by,omitempty" gorm:"column:fulfilled_by;type:uuid"`
	DateActivated         time.Time            `json:"date_activated" gorm:"column:date_activated;autoCreateTime"`
	ScheduledDate         *time.Time           `json:"scheduled_date,omitempty" gorm:"column:scheduled_date"`
	DateFulfilled         *time.Time           `json:"date_fulfilled,omitempty" gorm:"column:date_fulfilled"`
	DateStopped           *time.Time           `json:"date_stopped,omitempty" gorm:"column:date_stopped"`
	PreviousOrderID       *int64               `json:"previous_order_id,omitempty" gorm:"column:previous_order_id"`
	CreatedAt             time.Time            `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	Voided                bool                 `json:"voided" gorm:"column:voided"`
	VoidedBy              *string              `json:"voided_by,omitempty" gorm:"column:voided_by;type:uuid"`
	DateVoided            *time.Time           `json:"date_voided,omitempty" gorm:"column:date_voided"`
	VoidReason            *string              `json:"void_reason,omitempty" gorm:"column:void_reason"`

	// DrugOrder is populated by GetOrder when this order has a matching
	// drug_orders row (never by ListOrders — keeps list queries lean).
	// gorm:"-" — not a real column, filled in manually after the base fetch.
	DrugOrder *DrugOrder `json:"drug_order,omitempty" gorm:"-"`
}

func (Order) TableName() string { return "orders" }

type OrderAttributeType struct {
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

func (OrderAttributeType) TableName() string { return "order_attribute_types" }

type OrderGroup struct {
	ID          int64     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	PatientID   string    `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	EncounterID *int64    `json:"encounter_id,omitempty" gorm:"column:encounter_id"`
	SetName     *string   `json:"set_name,omitempty" gorm:"column:set_name"`
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	Voided      bool      `json:"voided" gorm:"column:voided"`
}

func (OrderGroup) TableName() string { return "order_groups" }

type OrderAttribute struct {
	ID              int64  `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	OrderID         int64  `json:"order_id" gorm:"column:order_id"`
	AttributeTypeID int    `json:"attribute_type_id" gorm:"column:attribute_type_id"`
	ValueReference  string `json:"value_reference" gorm:"column:value_reference"`
	Voided          bool   `json:"voided" gorm:"column:voided"`
}

func (OrderAttribute) TableName() string { return "order_attributes" }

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

type DrugOrder struct {
	ID                 int64    `json:"id" gorm:"primaryKey;column:id"`
	DrugID             *string  `json:"drug_id,omitempty" gorm:"column:drug_id;type:uuid"`
	DrugNonCoded       *string  `json:"drug_non_coded,omitempty" gorm:"column:drug_non_coded"`
	Dose               *float64 `json:"dose,omitempty" gorm:"column:dose"`
	DoseUnitConceptID  *int     `json:"dose_unit_concept_id,omitempty" gorm:"column:dose_unit_concept_id"`
	DoseRouteConceptID *int     `json:"dose_route_concept_id,omitempty" gorm:"column:dose_route_concept_id"`
	Frequency          *string  `json:"frequency,omitempty" gorm:"column:frequency"`
	Duration           *int     `json:"duration,omitempty" gorm:"column:duration"`
	DurationUnits      *int     `json:"duration_units,omitempty" gorm:"column:duration_units"`
	Quantity           *float64 `json:"quantity,omitempty" gorm:"column:quantity"`
	QuantityUnits      *int     `json:"quantity_units,omitempty" gorm:"column:quantity_units"`
	NumRefills         *int     `json:"num_refills,omitempty" gorm:"column:num_refills"`
	AsNeeded           bool     `json:"as_needed" gorm:"column:as_needed"`
	DosingInstructions *string  `json:"dosing_instructions,omitempty" gorm:"column:dosing_instructions"`
}

func (DrugOrder) TableName() string { return "drug_orders" }

// InventoryDispense moved to modules/inventory/models — the write it
// represents (decrement stock, insert a movement row) is an inventory
// action referencing an order, not an orders action. orders never imports
// inventory.

var OrderSortOptions = []listquery.SortOption{
	{Field: "date_activated", Type: listquery.FieldTypeDate, Label: "Date ordered"},
}

// ListOrdersFilters is ListOrders' filter set — kept next to the sibling
// ListOrdersFilterOptions so a new Where(...) clause in the repo query has
// an obvious local reminder to update it too. HasDrugOrder lets a future
// department screen (pharmacy) fetch only drug orders independently of any
// concept-class classification — see design.md-adjacent plan notes: orders
// segment by department_id, never by a derived "kind".
type ListOrdersFilters struct {
	Query         string
	PatientID     string
	EncounterID   int64
	DepartmentID  int64
	Status        enums.OrderStatus
	PaymentStatus enums.PaymentStatus
	HasDrugOrder  *bool
}

var ListOrdersFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by order number, instructions, or service name"},
	{Field: "patient_id", Type: listquery.FieldTypeUUID, Label: "Filter by patient id"},
	{Field: "encounter_id", Type: listquery.FieldTypeInt, Label: "Filter by encounter id"},
	{Field: "department_id", Type: listquery.FieldTypeInt, Label: "Filter by department id"},
	{Field: "status", Type: listquery.FieldTypeEnum, EnumName: "order_status", Label: "Filter by order status"},
	{Field: "payment_status", Type: listquery.FieldTypeEnum, EnumName: "payment_status", Label: "Filter by payment status"},
	{Field: "has_drug_order", Type: listquery.FieldTypeBool, Label: "Filter to drug orders only (or exclude them)"},
}

// CreateDrugOrderRequest carries every drug_orders column — captured in
// full at creation time (not a minimal subset) so a future pharmacy
// department screen has everything it needs to dispense against, without
// any backend rework.
type CreateDrugOrderRequest struct {
	DrugID             *string  `json:"drug_id,omitempty"`
	DrugNonCoded       *string  `json:"drug_non_coded,omitempty"`
	Dose               *float64 `json:"dose,omitempty"`
	DoseUnitConceptID  *int     `json:"dose_unit_concept_id,omitempty"`
	DoseRouteConceptID *int     `json:"dose_route_concept_id,omitempty"`
	Frequency          *string  `json:"frequency,omitempty"`
	Duration           *int     `json:"duration,omitempty"`
	DurationUnits      *int     `json:"duration_units,omitempty"`
	Quantity           *float64 `json:"quantity,omitempty"`
	QuantityUnits      *int     `json:"quantity_units,omitempty"`
	NumRefills         *int     `json:"num_refills,omitempty"`
	AsNeeded           bool     `json:"as_needed,omitempty"`
	DosingInstructions *string  `json:"dosing_instructions,omitempty"`
}

// CreateOrderRequest builds a plain order, or — when DrugOrder is set — a
// drug order sharing the same id (see repo.CreateOrder). OrderableID, when
// set, locks the new order's UnitPrice from the resolved orderable's price
// at creation time.
type CreateOrderRequest struct {
	PatientID            string                  `json:"patient_id" pine:"required"`
	EncounterID          int64                   `json:"encounter_id" pine:"required"`
	OrderableID          *int64                  `json:"orderable_id,omitempty"`
	ConceptID            int                     `json:"concept_id"`
	DepartmentID         int64                   `json:"department_id" pine:"required"`
	CareSetting          enums.CareSetting       `json:"care_setting,omitempty"`
	Priority             enums.TriagePriority    `json:"priority,omitempty"`
	Instructions         *string                 `json:"instructions,omitempty"`
	OrderReasonConceptID *int                    `json:"order_reason_concept_id,omitempty"`
	ScheduledDate        *time.Time              `json:"scheduled_date,omitempty"`
	DrugOrder            *CreateDrugOrderRequest `json:"drug_order,omitempty"`
}

// UpdateOrderRequest carries a partial update — nil fields are left
// unchanged.
type UpdateOrderRequest struct {
	Status        *enums.OrderStatus `json:"status,omitempty"`
	Instructions  *string            `json:"instructions,omitempty"`
	DateFulfilled *time.Time         `json:"date_fulfilled,omitempty"`
}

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

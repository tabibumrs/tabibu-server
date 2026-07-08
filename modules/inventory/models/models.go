package models

import (
	"time"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/enums"
)

// GORM tags are present on these domain models because each one maps 1:1 to its
// DB table with no transformation needed (§13 of design.md).

type InventoryItem struct {
	ID              string     `json:"id" gorm:"primaryKey;column:id;type:uuid"`
	DepartmentID    int64      `json:"department_id" gorm:"column:department_id"`
	ConceptID       *int       `json:"concept_id,omitempty" gorm:"column:concept_id"`
	DrugID          *string    `json:"drug_id,omitempty" gorm:"column:drug_id;type:uuid"`
	ItemName        string     `json:"item_name" gorm:"column:item_name"`
	ItemCode        string     `json:"item_code" gorm:"column:item_code"`
	UnitOfMeasure   *string    `json:"unit_of_measure,omitempty" gorm:"column:unit_of_measure"`
	CurrentQuantity float64    `json:"current_quantity" gorm:"column:current_quantity"`
	ReorderLevel    *float64   `json:"reorder_level,omitempty" gorm:"column:reorder_level"`
	IsActive        bool       `json:"is_active" gorm:"column:is_active"`
	CreatedAt       time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       *time.Time `json:"updated_at,omitempty" gorm:"column:updated_at;autoUpdateTime"`
	Retired         bool       `json:"retired" gorm:"column:retired"`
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

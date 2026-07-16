package models

import (
	"time"

	"github.com/tabibumrs/tabibu-server/pkg/enums"
)

// GORM tags are present on these domain models because each one maps 1:1 to its
// DB table with no transformation needed (§13 of design.md).

type FormDefinition struct {
	ID              int        `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	Name            string     `json:"name" gorm:"column:name"`
	Version         string     `json:"version" gorm:"column:version"`
	ConceptType     *int       `json:"concept_type,omitempty" gorm:"column:concept_type"`
	DepartmentID    *int64     `json:"department_id,omitempty" gorm:"column:department_id"`
	EncounterTypeID *int       `json:"encounter_type_id,omitempty" gorm:"column:encounter_type_id"`
	Description     *string    `json:"description,omitempty" gorm:"column:description"`
	Published       bool       `json:"published" gorm:"column:published"`
	CreatedAt       time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       *time.Time `json:"updated_at,omitempty" gorm:"column:updated_at;autoUpdateTime"`
	Retired         bool       `json:"retired" gorm:"column:retired"`
}

func (FormDefinition) TableName() string { return "form_definitions" }

type FormField struct {
	ID            int     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	FormID        int     `json:"form_id" gorm:"column:form_id"`
	ParentFieldID *int    `json:"parent_field_id,omitempty" gorm:"column:parent_field_id"`
	FieldType     string  `json:"field_type" gorm:"column:field_type"`
	ConceptID     *int    `json:"concept_id,omitempty" gorm:"column:concept_id"`
	SourceTable   *string `json:"source_table,omitempty" gorm:"column:source_table"`
	SourceColumn  *string `json:"source_column,omitempty" gorm:"column:source_column"`
	SignerRole    *string `json:"signer_role,omitempty" gorm:"column:signer_role"`
	SignerLabel   *string `json:"signer_label,omitempty" gorm:"column:signer_label"`
	LabelOverride *string `json:"label_override,omitempty" gorm:"column:label_override"`
	Required      bool    `json:"required" gorm:"column:required"`
	SortWeight    int     `json:"sort_weight" gorm:"column:sort_weight"`
	Section       *string `json:"section,omitempty" gorm:"column:section"`
	DefaultValue  *string `json:"default_value,omitempty" gorm:"column:default_value"`
	Retired       bool    `json:"retired" gorm:"column:retired"`
}

func (FormField) TableName() string { return "form_fields" }

type FormSubmission struct {
	ID               int64            `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	FormID           int              `json:"form_id" gorm:"column:form_id"`
	PatientID        string           `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	EncounterID      *int64           `json:"encounter_id,omitempty" gorm:"column:encounter_id"`
	Status           enums.FormStatus `json:"status" gorm:"column:status"`
	SubmittedBy      *string          `json:"submitted_by,omitempty" gorm:"column:submitted_by;type:uuid"`
	SubmittedAt      *time.Time       `json:"submitted_at,omitempty" gorm:"column:submitted_at"`
	PhysicallySigned bool             `json:"physically_signed" gorm:"column:physically_signed"`
	PhysicalSignedBy *string          `json:"physical_signed_by,omitempty" gorm:"column:physical_signed_by"`
	PhysicalSignedAt *time.Time       `json:"physical_signed_at,omitempty" gorm:"column:physical_signed_at"`
	CreatedAt        time.Time        `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	Voided           bool             `json:"voided" gorm:"column:voided"`
	VoidedBy         *string          `json:"voided_by,omitempty" gorm:"column:voided_by;type:uuid"`
	DateVoided       *time.Time       `json:"date_voided,omitempty" gorm:"column:date_voided"`
	VoidReason       *string          `json:"void_reason,omitempty" gorm:"column:void_reason"`
}

func (FormSubmission) TableName() string { return "form_submissions" }

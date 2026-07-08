package models

import (
	"time"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/enums"
)

// GORM tags are present on these domain models because each one maps 1:1 to its
// DB table with no transformation needed (§13 of design.md).

type Concept struct {
	ID             int        `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	UUID           string     `json:"uuid" gorm:"column:uuid;type:uuid"`
	ConceptClassID int        `json:"concept_class_id" gorm:"column:concept_class_id"`
	DatatypeID     int        `json:"datatype_id" gorm:"column:datatype_id"`
	IsSet          bool       `json:"is_set" gorm:"column:is_set"`
	Version        *string    `json:"version,omitempty" gorm:"column:version"`
	CreatedAt      time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt      *time.Time `json:"updated_at,omitempty" gorm:"column:updated_at;autoUpdateTime"`
	Retired        bool       `json:"retired" gorm:"column:retired"`
	RetiredBy      *string    `json:"retired_by,omitempty" gorm:"column:retired_by;type:uuid"`
	RetireReason   *string    `json:"retire_reason,omitempty" gorm:"column:retire_reason"`
}

func (Concept) TableName() string { return "concepts" }

type ConceptClass struct {
	ID          int     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	Name        string  `json:"name" gorm:"column:name"`
	Description *string `json:"description,omitempty" gorm:"column:description"`
	Retired     bool    `json:"retired" gorm:"column:retired"`
}

func (ConceptClass) TableName() string { return "concept_classes" }

type ConceptDatatype struct {
	ID   int    `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	Name string `json:"name" gorm:"column:name"`
}

func (ConceptDatatype) TableName() string { return "concept_datatypes" }

type ConceptName struct {
	ID              int     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	ConceptID       int     `json:"concept_id" gorm:"column:concept_id"`
	Name            string  `json:"name" gorm:"column:name"`
	Locale          string  `json:"locale" gorm:"column:locale"`
	LocalePreferred bool    `json:"locale_preferred" gorm:"column:locale_preferred"`
	NameType        *string `json:"name_type,omitempty" gorm:"column:name_type"`
	Voided          bool    `json:"voided" gorm:"column:voided"`
}

func (ConceptName) TableName() string { return "concept_names" }

type ConceptDescription struct {
	ID          int    `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	ConceptID   int    `json:"concept_id" gorm:"column:concept_id"`
	Description string `json:"description" gorm:"column:description"`
	Locale      string `json:"locale" gorm:"column:locale"`
	Voided      bool   `json:"voided" gorm:"column:voided"`
}

func (ConceptDescription) TableName() string { return "concept_descriptions" }

type ConceptAnswer struct {
	ID            int `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	ConceptID     int `json:"concept_id" gorm:"column:concept_id"`
	AnswerConcept int `json:"answer_concept" gorm:"column:answer_concept"`
	SortWeight    int `json:"sort_weight" gorm:"column:sort_weight"`
}

func (ConceptAnswer) TableName() string { return "concept_answers" }

type ConceptSet struct {
	ID            int `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	SetConcept    int `json:"set_concept" gorm:"column:set_concept"`
	MemberConcept int `json:"member_concept" gorm:"column:member_concept"`
	SortWeight    int `json:"sort_weight" gorm:"column:sort_weight"`
}

func (ConceptSet) TableName() string { return "concept_sets" }

type ConceptNumeric struct {
	ID               int      `json:"id" gorm:"primaryKey;column:id"`
	HiAbsolute       *float64 `json:"hi_absolute,omitempty" gorm:"column:hi_absolute"`
	HiCritical       *float64 `json:"hi_critical,omitempty" gorm:"column:hi_critical"`
	HiNormal         *float64 `json:"hi_normal,omitempty" gorm:"column:hi_normal"`
	LowNormal        *float64 `json:"low_normal,omitempty" gorm:"column:low_normal"`
	LowCritical      *float64 `json:"low_critical,omitempty" gorm:"column:low_critical"`
	LowAbsolute      *float64 `json:"low_absolute,omitempty" gorm:"column:low_absolute"`
	Units            *string  `json:"units,omitempty" gorm:"column:units"`
	AllowDecimal     bool     `json:"allow_decimal" gorm:"column:allow_decimal"`
	DisplayPrecision *int     `json:"display_precision,omitempty" gorm:"column:display_precision"`
}

func (ConceptNumeric) TableName() string { return "concept_numerics" }

type ConceptReferenceSource struct {
	ID            int     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	Name          string  `json:"name" gorm:"column:name"`
	Description   *string `json:"description,omitempty" gorm:"column:description"`
	FhirSystemURI *string `json:"fhir_system_uri,omitempty" gorm:"column:fhir_system_uri"`
	Retired       bool    `json:"retired" gorm:"column:retired"`
}

func (ConceptReferenceSource) TableName() string { return "concept_reference_sources" }

type ConceptReferenceTerm struct {
	ID              int     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	ConceptSourceID int     `json:"concept_source_id" gorm:"column:concept_source_id"`
	Code            string  `json:"code" gorm:"column:code"`
	Name            *string `json:"name,omitempty" gorm:"column:name"`
	Retired         bool    `json:"retired" gorm:"column:retired"`
}

func (ConceptReferenceTerm) TableName() string { return "concept_reference_terms" }

type ConceptReferenceMap struct {
	ID                     int                  `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	ConceptID              int                  `json:"concept_id" gorm:"column:concept_id"`
	ConceptReferenceTermID int                  `json:"concept_reference_term_id" gorm:"column:concept_reference_term_id"`
	MapType                enums.ConceptMapType `json:"map_type" gorm:"column:map_type"`
}

func (ConceptReferenceMap) TableName() string { return "concept_reference_maps" }

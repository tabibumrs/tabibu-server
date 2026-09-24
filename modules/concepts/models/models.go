package models

import (
	"time"

	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// GORM tags are present on these domain models because each one maps 1:1 to its
// DB table with no transformation needed (§13 of design.md).

type Concept struct {
	ID             int        `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	UUID           string     `json:"uuid" gorm:"column:uuid;type:text"`
	ConceptClassID int        `json:"concept_class_id" gorm:"column:concept_class_id"`
	DatatypeID     int        `json:"datatype_id" gorm:"column:datatype_id"`
	IsSet          bool       `json:"is_set" gorm:"column:is_set"`
	Version        *string    `json:"version,omitempty" gorm:"column:version"`
	CreatedAt      time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	CreatedBy      *string    `json:"created_by,omitempty" gorm:"column:created_by;type:uuid"`
	UpdatedAt      *time.Time `json:"updated_at,omitempty" gorm:"column:updated_at;autoUpdateTime"`
	UpdatedBy      *string    `json:"updated_by,omitempty" gorm:"column:updated_by;type:uuid"`
	Retired        bool       `json:"retired" gorm:"column:retired"`
	RetiredBy      *string    `json:"retired_by,omitempty" gorm:"column:retired_by;type:uuid"`
	RetireReason   *string    `json:"retire_reason,omitempty" gorm:"column:retire_reason"`
}

func (Concept) TableName() string { return "concepts" }

// ConceptListItem is ListConcepts' row shape — a read projection joining
// concepts/concept_names (preferred)/concept_classes/concept_datatypes, for
// browsing/searching the dictionary in a management UI. Not a table mapping.
type ConceptListItem struct {
	ID         int    `json:"id"`
	UUID       string `json:"uuid"`
	Name       string `json:"name"`
	ClassID    int    `json:"class_id"`
	ClassName  string `json:"class_name"`
	DatatypeID int    `json:"datatype_id"`
	Datatype   string `json:"datatype"`
	IsSet      bool   `json:"is_set"`
	Retired    bool   `json:"retired"`
}

// ListConceptsFilters is ListConcepts' filter set — kept next to the sibling
// ListConceptsSortOptions/ListConceptsFilterOptions declarations so a new
// Where(...) clause in repo.listConceptsQuery has an obvious local reminder
// to update them too.
type ListConceptsFilters struct {
	Query          string
	ClassID        int
	DatatypeID     int
	IncludeRetired bool
}

var ListConceptsSortOptions = []listquery.SortOption{
	{Field: "name", Type: listquery.FieldTypeString, Label: "Preferred name"},
	{Field: "created_at", Type: listquery.FieldTypeDate, Label: "Creation date"},
}

var ListConceptsFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by name"},
	{Field: "class_id", Type: listquery.FieldTypeInt, Label: "Filter by concept class id"},
	{Field: "datatype_id", Type: listquery.FieldTypeInt, Label: "Filter by datatype id"},
	{Field: "include_retired", Type: listquery.FieldTypeBool, Label: "Include retired concepts (excluded by default)"},
}

// ConceptRef is a minimal {id, uuid, preferred name} projection — for other
// modules that hold an internal concept id (an allergen, a diagnosis, a
// condition, a document type) and need it displayed, without each
// duplicating the concepts/concept_names join themselves. Deliberately
// lighter than ConceptListItem, which also carries class/datatype for a
// concept-browsing UI these callers don't need.
type ConceptRef struct {
	ID   int    `json:"id"`
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

// ConceptSetMember is one member of a concept set (e.g. the "Vital Signs"
// ConvSet), as returned by the set-discovery endpoint — not a table mapping,
// a read projection joining concepts/concept_names/concept_datatypes/
// concept_numerics. This is what lets a client discover "what's currently in
// this set, with what units/ranges" at request time instead of either side
// hardcoding the member list.
type ConceptSetMember struct {
	UUID         string   `json:"uuid"`
	Name         string   `json:"name"`
	Datatype     string   `json:"datatype"`
	Units        *string  `json:"units,omitempty"`
	LowAbsolute  *float64 `json:"low_absolute,omitempty"`
	LowCritical  *float64 `json:"low_critical,omitempty"`
	LowNormal    *float64 `json:"low_normal,omitempty"`
	HiNormal     *float64 `json:"hi_normal,omitempty"`
	HiCritical   *float64 `json:"hi_critical,omitempty"`
	HiAbsolute   *float64 `json:"hi_absolute,omitempty"`
	AllowDecimal bool     `json:"allow_decimal"`
	SortWeight   int      `json:"sort_weight"`
}

type ConceptClass struct {
	ID          int     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	Name        string  `json:"name" gorm:"column:name"`
	Description *string `json:"description,omitempty" gorm:"column:description"`
	Retired     bool    `json:"retired" gorm:"column:retired"`
}

func (ConceptClass) TableName() string { return "concept_classes" }

// ListConceptClassesFilters is ListConceptClasses' filter set.
type ListConceptClassesFilters struct {
	Query          string
	IncludeRetired bool
}

var ListConceptClassesSortOptions = []listquery.SortOption{
	{Field: "name", Type: listquery.FieldTypeString, Label: "Class name"},
}

var ListConceptClassesFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by name or description"},
	{Field: "include_retired", Type: listquery.FieldTypeBool, Label: "Include retired classes (excluded by default)"},
}

type ConceptDatatype struct {
	ID   int    `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	Name string `json:"name" gorm:"column:name"`
}

func (ConceptDatatype) TableName() string { return "concept_datatypes" }

// ConceptDatatype has no voided/retired column — a small, fixed catalog
// (Numeric, Coded, Text, ...) that's never soft-deleted, confirmed against
// tabibu_schema.sql — so ListConceptDatatypes takes no filters, pagination/
// sort only.
var ListConceptDatatypesSortOptions = []listquery.SortOption{
	{Field: "name", Type: listquery.FieldTypeString, Label: "Datatype name"},
}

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

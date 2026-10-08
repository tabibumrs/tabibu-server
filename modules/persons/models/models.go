package models

import (
	"time"

	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// GORM tags are present on these domain models because each one maps 1:1 to its
// DB table with no transformation needed (§13 of design.md).

type Person struct {
	ID                 string     `json:"id" gorm:"primaryKey;column:id;type:uuid"`
	Sex                enums.Sex  `json:"sex" gorm:"column:sex"`
	Salutation         string     `json:"salutation,omitempty" gorm:"column:salutation"`
	GivenName          string     `json:"given_name,omitempty" gorm:"column:given_name"`
	MiddleName         string     `json:"middle_name,omitempty" gorm:"column:middle_name"`
	FamilyName         string     `json:"family_name,omitempty" gorm:"column:family_name"`
	Birthdate          *time.Time `json:"birthdate,omitempty" gorm:"column:birthdate"`
	BirthdateEstimated bool       `json:"birthdate_estimated" gorm:"column:birthdate_estimated"`
	Dead               bool       `json:"dead" gorm:"column:dead"`
	DeathDate          *time.Time `json:"death_date,omitempty" gorm:"column:death_date"`
	CauseOfDeath       *int       `json:"cause_of_death,omitempty" gorm:"column:cause_of_death"`
	PrimaryPhone       *string    `json:"primary_phone,omitempty" gorm:"column:primary_phone"`
	AltPhone           *string    `json:"alt_phone,omitempty" gorm:"column:alt_phone"`
	Email              *string    `json:"email,omitempty" gorm:"column:email"`
	PhotoURL           *string    `json:"photo_url,omitempty" gorm:"column:photo_url"`
	CreatedAt          time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	CreatedBy          *string    `json:"created_by,omitempty" gorm:"column:created_by;type:uuid"`
	UpdatedAt          *time.Time `json:"updated_at,omitempty" gorm:"column:updated_at;autoUpdateTime"`
	UpdatedBy          *string    `json:"updated_by,omitempty" gorm:"column:updated_by;type:uuid"`
	Voided             bool       `json:"voided" gorm:"column:voided"`
	VoidedBy           *string    `json:"voided_by,omitempty" gorm:"column:voided_by;type:uuid"`
	DateVoided         *time.Time `json:"date_voided,omitempty" gorm:"column:date_voided"`
	VoidReason         *string    `json:"void_reason,omitempty" gorm:"column:void_reason"`
}

func (Person) TableName() string { return "persons" }

// ListFilters is ListPersons' filter set — kept next to the sibling
// ListSortOptions/ListFilterOptions declarations so a new Where(...) clause
// in repo.ListPersons has an obvious local reminder to update them too.
type ListFilters struct {
	Query string
}

var ListSortOptions = []listquery.SortOption{
	{Field: "created_at", Type: listquery.FieldTypeDate, Label: "Registration date"},
}

var ListFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by name, email, or phone"},
}

type PersonAddress struct {
	ID           int64    `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	PersonID     string   `json:"person_id" gorm:"column:person_id;type:uuid"`
	Preferred    bool     `json:"preferred" gorm:"column:preferred"`
	AddressLine1 *string  `json:"address_line_1,omitempty" gorm:"column:address_line_1"`
	AddressLine2 *string  `json:"address_line_2,omitempty" gorm:"column:address_line_2"`
	Village      *string  `json:"village,omitempty" gorm:"column:village"`
	SubLocation  *string  `json:"sub_location,omitempty" gorm:"column:sub_location"`
	Location     *string  `json:"location,omitempty" gorm:"column:location"`
	Ward         *string  `json:"ward,omitempty" gorm:"column:ward"`
	SubCounty    *string  `json:"sub_county,omitempty" gorm:"column:sub_county"`
	County       *string  `json:"county,omitempty" gorm:"column:county"`
	City         *string  `json:"city,omitempty" gorm:"column:city"`
	PostalCode   *string  `json:"postal_code,omitempty" gorm:"column:postal_code"`
	Country      string   `json:"country" gorm:"column:country"`
	Latitude     *float64 `json:"latitude,omitempty" gorm:"column:latitude"`
	Longitude    *float64 `json:"longitude,omitempty" gorm:"column:longitude"`
	Voided       bool     `json:"voided" gorm:"column:voided"`
}

func (PersonAddress) TableName() string { return "person_addresses" }

var PersonAddressSortOptions = []listquery.SortOption{
	{Field: "id", Type: listquery.FieldTypeInt, Label: "Creation order"},
}

// UpdateAddressRequest carries a partial update — nil fields are left
// unchanged.
type UpdateAddressRequest struct {
	Preferred    *bool
	AddressLine1 *string
	AddressLine2 *string
	Village      *string
	SubLocation  *string
	Location     *string
	Ward         *string
	SubCounty    *string
	County       *string
	City         *string
	PostalCode   *string
	Country      *string
	Latitude     *float64
	Longitude    *float64
}

type PersonAttribute struct {
	ID              int64  `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	PersonID        string `json:"person_id" gorm:"column:person_id;type:uuid"`
	AttributeTypeID int    `json:"attribute_type_id" gorm:"column:attribute_type_id"`
	ValueReference  string `json:"value_reference" gorm:"column:value_reference"`
	Voided          bool   `json:"voided" gorm:"column:voided"`
}

func (PersonAttribute) TableName() string { return "person_attributes" }

var PersonAttributeSortOptions = []listquery.SortOption{
	{Field: "id", Type: listquery.FieldTypeInt, Label: "Creation order"},
}

// UpdateAttributeRequest carries a partial update — nil fields are left
// unchanged. Only Value is editable; attribute_type_id is fixed at creation
// (changing which attribute a value belongs to isn't a real "edit", it's a
// different attribute — void and re-create for that case).
type UpdateAttributeRequest struct {
	Value *string
}

type PersonAttributeType struct {
	ID            int                `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	Name          string             `json:"name" gorm:"column:name"`
	Description   *string            `json:"description,omitempty" gorm:"column:description"`
	Datatype      enums.AttrDatatype `json:"datatype" gorm:"column:datatype"`
	ConceptDomain *int               `json:"concept_domain,omitempty" gorm:"column:concept_domain"`
	SortWeight    int                `json:"sort_weight" gorm:"column:sort_weight"`
	Retired       bool               `json:"retired" gorm:"column:retired"`
}

func (PersonAttributeType) TableName() string { return "person_attribute_types" }

// ListAttributeTypesFilters is ListAttributeTypes' filter set.
type ListAttributeTypesFilters struct {
	Query          string
	IncludeRetired bool
}

// SortWeight (not name) is the default sort — it exists specifically so a
// UI dynamically building a registration form can render attribute-capture
// fields in the order a hospital configured them, not alphabetically.
var ListAttributeTypesSortOptions = []listquery.SortOption{
	{Field: "sort_weight", Type: listquery.FieldTypeInt, Label: "Display order"},
	{Field: "name", Type: listquery.FieldTypeString, Label: "Attribute name"},
}

var ListAttributeTypesFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by name or description"},
	{Field: "include_retired", Type: listquery.FieldTypeBool, Label: "Include retired attribute types (excluded by default)"},
}

// CreateAttributeTypeRequest declares a new capturable person attribute
// (e.g. "occupation") — CreatePersonAttribute already resolves any name in
// this catalog dynamically, so adding one here needs zero other backend
// changes. Lets each hospital configure what it wants captured during
// registration/the patient journey.
type CreateAttributeTypeRequest struct {
	Name        string
	Description string
	Datatype    enums.AttrDatatype
	SortWeight  int
}

// UpdateAttributeTypeRequest carries a partial update — nil fields are left
// unchanged.
type UpdateAttributeTypeRequest struct {
	Name        *string
	Description *string
	Datatype    *enums.AttrDatatype
	SortWeight  *int
}

type Relationship struct {
	ID                 int64  `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	PersonA            string `json:"person_a" gorm:"column:person_a;type:uuid"`
	PersonB            string `json:"person_b" gorm:"column:person_b;type:uuid"`
	RelationshipTypeID int    `json:"relationship_type_id" gorm:"column:relationship_type_id"`
	IsEmergencyContact bool   `json:"is_emergency_contact" gorm:"column:is_emergency_contact"`
	IsNextOfKin        bool   `json:"is_next_of_kin" gorm:"column:is_next_of_kin"`
	Voided             bool   `json:"voided" gorm:"column:voided"`
}

func (Relationship) TableName() string { return "relationships" }

type RelationshipType struct {
	ID          int     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	AIsToB      string  `json:"a_is_to_b" gorm:"column:a_is_to_b"`
	BIsToA      string  `json:"b_is_to_a" gorm:"column:b_is_to_a"`
	Description *string `json:"description,omitempty" gorm:"column:description"`
	Retired     bool    `json:"retired" gorm:"column:retired"`
}

func (RelationshipType) TableName() string { return "relationship_types" }

// ListRelationshipTypesFilters is ListRelationshipTypes' filter set.
type ListRelationshipTypesFilters struct {
	Query          string
	IncludeRetired bool
}

var ListRelationshipTypesSortOptions = []listquery.SortOption{
	{Field: "a_is_to_b", Type: listquery.FieldTypeString, Label: "Relationship name"},
}

var ListRelationshipTypesFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by relationship name or description"},
	{Field: "include_retired", Type: listquery.FieldTypeBool, Label: "Include retired relationship types (excluded by default)"},
}

// CreateRelationshipTypeRequest declares a new relationship type — e.g. a
// hospital-specific label beyond the seeded Next of Kin/Spouse/Daughter/
// Son/Other set. AIsToB is the unique key (e.g. "Daughter"); BIsToA is the
// reciprocal label from the other person's perspective (e.g. "Parent").
type CreateRelationshipTypeRequest struct {
	AIsToB      string
	BIsToA      string
	Description string
}

// UpdateRelationshipTypeRequest carries a partial update — nil fields are
// left unchanged.
type UpdateRelationshipTypeRequest struct {
	AIsToB      *string
	BIsToA      *string
	Description *string
}

// NextOfKinRequest creates both the kin's own Person row and a Relationship
// linking them to an existing person in one call — see repo.CreateNextOfKin.
// RelationshipTypeID omitted defaults to the seeded "Next of Kin" type; Sex
// omitted defaults to enums.SexUnknown, though supplying it sharpens
// MatchOrCreatePerson's dedup match beyond sex=unknown alone.
type NextOfKinRequest struct {
	GivenName          string     `json:"given_name"    pine:"required"`
	FamilyName         string     `json:"family_name"   pine:"required"`
	PrimaryPhone       string     `json:"primary_phone" pine:"required"`
	IsEmergencyContact bool       `json:"is_emergency_contact"`
	RelationshipTypeID *int       `json:"relationship_type_id,omitempty"`
	Sex                *enums.Sex `json:"sex,omitempty"`
}

type NextOfKinResult struct {
	Person       Person       `json:"person"`
	Relationship Relationship `json:"relationship"`
}

// UpdateRelationshipRequest carries a partial update; only
// IsEmergencyContact/RelationshipTypeID are editable here — the kin's own
// name/phone are Person fields, edited via PUT /persons/:id instead.
type UpdateRelationshipRequest struct {
	IsEmergencyContact *bool
	RelationshipTypeID *int
}

// RelationshipWithPerson is a cross-table projection: a Relationship joined
// with the *other* person's summary fields — whichever of person_a/person_b
// isn't the one the caller asked about (see repo.ListRelationships'
// "direction" argument). Mirrors modules/admin/repo.UserWithPerson's own
// embed-plus-joined-columns shape.
type RelationshipWithPerson struct {
	Relationship
	OtherPersonID   string  `json:"other_person_id" gorm:"column:other_person_id"`
	OtherGivenName  string  `json:"other_given_name,omitempty" gorm:"column:other_given_name"`
	OtherFamilyName string  `json:"other_family_name,omitempty" gorm:"column:other_family_name"`
	OtherPhotoURL   *string `json:"other_photo_url,omitempty" gorm:"column:other_photo_url"`
}

var RelationshipsSortOptions = []listquery.SortOption{
	{Field: "id", Type: listquery.FieldTypeInt, Label: "Creation order"},
}

package models

import (
	"time"

	personsmodels "github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

type Patient struct {
	ID            string               `json:"id" gorm:"primaryKey;column:id;type:uuid"`
	BloodGroup    *enums.BloodGroup    `json:"blood_group,omitempty" gorm:"column:blood_group"`
	AllergyStatus string               `json:"allergy_status" gorm:"column:allergy_status"`
	CreatedAt     time.Time            `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	CreatedBy     *string              `json:"created_by,omitempty" gorm:"column:created_by;type:uuid"`
	Voided        bool                 `json:"voided" gorm:"column:voided"`
	VoidedBy      *string              `json:"voided_by,omitempty" gorm:"column:voided_by;type:uuid"`
	DateVoided    *time.Time           `json:"date_voided,omitempty" gorm:"column:date_voided"`
	VoidReason    *string              `json:"void_reason,omitempty" gorm:"column:void_reason"`
	Person        personsmodels.Person `json:"person" gorm:"foreignKey:ID;references:ID"`
}

func (Patient) TableName() string { return "patients" }

// ListFilters is ListPatients' filter set — kept next to the sibling
// ListSortOptions/ListFilterOptions declarations below so a new Where(...)
// clause in repo.ListPatients has an obvious local reminder to update them too.
//
// VisitTypeID/DepartmentID/VisitStatus/CareSetting mirror
// visits.ListVisitsFilters' own visit-side fields exactly (same field
// names/enum types) — a frontend that already fetched GET /visits/types
// and GET /enums on startup can pass the same ids/enum values here to turn
// this into "all in-patients", "all outpatients in department X", etc.,
// with zero extra backend surface. Resolved via a plain subquery against
// the visits table (this file already does the same thing against persons/
// patient_identifiers for Query/Identifier above) — patients/repo imports
// only visits/models for the table shape, never visits/repo or
// visits.Service, so there's no cross-module write dependency and no
// import cycle (visits/models itself doesn't import patients).
type ListFilters struct {
	Query      string
	Identifier string
	// IdentifierType optionally scopes Identifier to one
	// patient_identifier_types.name (e.g. "National ID"), instead of
	// matching across every type.
	IdentifierType string
	// IncludeVoided includes voided patient rows — excluded by default,
	// same convention as every other List* filter's IncludeRetired flag
	// (§21 of design.md).
	IncludeVoided bool

	VisitTypeID  int
	DepartmentID int64
	VisitStatus  enums.VisitStatus
	CareSetting  enums.CareSetting
}

var ListSortOptions = []listquery.SortOption{
	{Field: "created_at", Type: listquery.FieldTypeDate, Label: "Registration date"},
}

var ListFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by name or phone"},
	{Field: "identifier", Type: listquery.FieldTypeString, Label: "Search by National ID/Passport/Birth Certificate number"},
	{Field: "identifier_type", Type: listquery.FieldTypeString, Label: "Filter identifier search by type (e.g. National ID, Passport, Birth Certificate)"},
	{Field: "include_voided", Type: listquery.FieldTypeBool, Label: "Include voided patients (excluded by default)"},
	{Field: "visit_type_id", Type: listquery.FieldTypeInt, Label: "Only patients with a visit of this visit type id (e.g. Inpatient/Outpatient)"},
	{Field: "department_id", Type: listquery.FieldTypeInt, Label: "Only patients with a visit in this department"},
	{Field: "visit_status", Type: listquery.FieldTypeEnum, EnumName: "visit_status", Label: "Only patients with a visit in this status"},
	{Field: "care_setting", Type: listquery.FieldTypeEnum, EnumName: "care_setting", Label: "Only patients with a visit in this care setting"},
}

// ListPatientsIncludeOptions declares which ?include= names GET /patients
// supports — same discovery convention as ListSortOptions/ListFilterOptions
// above, exposed via options.includes in the list response. See
// repo.Repo.ListPatientsWithIncludes for how each declared name here is
// actually resolved.
var ListPatientsIncludeOptions = []listquery.IncludeOption{
	{Name: "active_visit", Label: "Patient's current active visit, if any"},
}

type RegisterRequest struct {
	GivenName          string            `json:"given_name"          pine:"required"`
	MiddleName         string            `json:"middle_name"`
	FamilyName         string            `json:"family_name"         pine:"required"`
	Salutation         string            `json:"salutation"`
	Sex                enums.Sex         `json:"sex"                 pine:"required"`
	Birthdate          string            `json:"birthdate"`
	BirthdateEstimated bool              `json:"birthdate_estimated"`
	BloodGroup         *enums.BloodGroup `json:"blood_group"`
	AllergyStatus      string            `json:"allergy_status"`
	Phone              string            `json:"primary_phone"`
	AltPhone           string            `json:"alt_phone"`
	Email              string            `json:"email"`
}

// UpdatePatientRequest carries a partial update — nil fields are left
// unchanged. Covers both patient-owned fields (BloodGroup/AllergyStatus,
// applied directly) and person-owned fields (forwarded to
// persons.Service.UpdatePerson — patients doesn't touch the persons table
// directly, same as admin's UpdateUser).
type UpdatePatientRequest struct {
	BloodGroup    *enums.BloodGroup
	AllergyStatus *string

	GivenName          *string
	MiddleName         *string
	FamilyName         *string
	Salutation         *string
	Sex                *enums.Sex
	Birthdate          *string
	BirthdateEstimated *bool
	Phone              *string
	AltPhone           *string
	Email              *string
}

type PatientIdentifierType struct {
	ID          int     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	Name        string  `json:"name" gorm:"column:name"`
	Description *string `json:"description,omitempty" gorm:"column:description"`
	SystemURI   *string `json:"system_uri,omitempty" gorm:"column:system_uri"`
	FormatRegex *string `json:"format_regex,omitempty" gorm:"column:format_regex"`
	Required    bool    `json:"required" gorm:"column:required"`
	Retired     bool    `json:"retired" gorm:"column:retired"`
}

func (PatientIdentifierType) TableName() string { return "patient_identifier_types" }

// ListIdentifierTypesFilters mirrors modules/visits' ListVisitTypesFilters —
// PatientIdentifierType has the identical id/name/description/retired shape
// as VisitType, the closest existing precedent for a small retired-flag
// lookup table.
type ListIdentifierTypesFilters struct {
	Query          string
	IncludeRetired bool
}

var ListIdentifierTypesSortOptions = []listquery.SortOption{
	{Field: "name", Type: listquery.FieldTypeString, Label: "Identifier type name"},
}

var ListIdentifierTypesFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by name or description"},
	{Field: "include_retired", Type: listquery.FieldTypeBool, Label: "Include retired identifier types (excluded by default)"},
}

type PatientIdentifier struct {
	ID               int64      `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	PatientID        string     `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	IdentifierTypeID int        `json:"identifier_type_id" gorm:"column:identifier_type_id"`
	Identifier       string     `json:"identifier" gorm:"column:identifier"`
	IssuingCountry   *string    `json:"issuing_country,omitempty" gorm:"column:issuing_country"`
	Expiry           *time.Time `json:"expiry,omitempty" gorm:"column:expiry"`
	Preferred        bool       `json:"preferred" gorm:"column:preferred"`
	Voided           bool       `json:"voided" gorm:"column:voided"`
}

func (PatientIdentifier) TableName() string { return "patient_identifiers" }

var PatientIdentifierSortOptions = []listquery.SortOption{
	{Field: "id", Type: listquery.FieldTypeInt, Label: "Creation order"},
}

// CreateIdentifierRequest mirrors NextOfKinRequest's pattern (a proper
// named struct, not loose positional params) — IdentifierType is resolved
// by name against the patient_identifier_types catalog.
type CreateIdentifierRequest struct {
	IdentifierType string
	Identifier     string
	Preferred      bool
}

// UpdateIdentifierRequest is CreateIdentifierRequest's partial-update
// counterpart — same fields, all optional; nil fields are left unchanged.
type UpdateIdentifierRequest struct {
	IdentifierType *string
	Identifier     *string
	Preferred      *bool
}

type PatientCondition struct {
	ID                int64                 `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	PatientID         string                `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	ConditionConcept  *int                  `json:"condition_concept,omitempty" gorm:"column:condition_concept"`
	ConditionNonCoded *string               `json:"condition_non_coded,omitempty" gorm:"column:condition_non_coded"`
	Category          *string               `json:"category,omitempty" gorm:"column:category"`
	ClinicalStatus    enums.ConditionStatus `json:"clinical_status" gorm:"column:clinical_status"`
	Laterality        enums.Laterality      `json:"laterality" gorm:"column:laterality"`
	Severity          *enums.Severity       `json:"severity,omitempty" gorm:"column:severity"`
	OnsetDate         *time.Time            `json:"onset_date,omitempty" gorm:"column:onset_date"`
	EndDate           *time.Time            `json:"end_date,omitempty" gorm:"column:end_date"`
	AdditionalDetail  *string               `json:"additional_detail,omitempty" gorm:"column:additional_detail"`
	EncounterID       *int64                `json:"encounter_id,omitempty" gorm:"column:encounter_id"`
	CreatedAt         time.Time             `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	CreatedBy         *string               `json:"created_by,omitempty" gorm:"column:created_by;type:uuid"`
	Voided            bool                  `json:"voided" gorm:"column:voided"`
}

func (PatientCondition) TableName() string { return "patient_conditions" }

type PatientQueue struct {
	ID           int64                `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	VisitID      int64                `json:"visit_id" gorm:"column:visit_id"`
	DepartmentID *int64               `json:"department_id,omitempty" gorm:"column:department_id"`
	PatientID    string               `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	Service      string               `json:"service" gorm:"column:service"`
	Priority     enums.TriagePriority `json:"priority" gorm:"column:priority"`
	Rank         *float64             `json:"rank,omitempty" gorm:"column:rank"`
	TicketNumber *string              `json:"ticket_number,omitempty" gorm:"column:ticket_number"`
	ExpiresAt    *time.Time           `json:"expires_at,omitempty" gorm:"column:expires_at"`
	CreatedAt    time.Time            `json:"created_at" gorm:"column:created_at;autoCreateTime"`
}

func (PatientQueue) TableName() string { return "patient_queues" }

var PatientQueueSortOptions = []listquery.SortOption{
	{Field: "created_at", Type: listquery.FieldTypeDate, Label: "Queued at"},
}

// ListQueueFilters is ListQueueEntries' filter set — kept next to the
// sibling ListQueueFilterOptions declaration so a new Where(...) clause in
// repo.ListQueueEntries has an obvious local reminder to update it too.
// PatientID is what makes this one method serve both "one patient's own
// queue history" and "everyone currently queued" (unfiltered) — same
// pattern as clinical's ListVitalsFilters.
type ListQueueFilters struct {
	PatientID    string
	DepartmentID int64
	Priority     enums.TriagePriority
}

var ListQueueFilterOptions = []listquery.FilterOption{
	{Field: "patient_id", Type: listquery.FieldTypeUUID, Label: "Filter by patient id"},
	{Field: "department_id", Type: listquery.FieldTypeInt, Label: "Filter by department id"},
	{Field: "priority", Type: listquery.FieldTypeEnum, EnumName: "triage_priority", Label: "Filter by triage priority"},
}

// UpdateQueueEntryRequest carries a partial update — nil fields are left
// unchanged. Covers journey §2c's deferred "triage-priority re-assignment"
// case, plus department/service re-routing for the same reason a visit's
// department can change after check-in.
type UpdateQueueEntryRequest struct {
	Service      *string
	DepartmentID *int64
	Priority     *enums.TriagePriority
}

type PatientDevice struct {
	ID             int64            `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	PatientID      string           `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	DepartmentID   int64            `json:"department_id" gorm:"column:department_id"`
	CareEpisodeID  *int64           `json:"care_episode_id,omitempty" gorm:"column:care_episode_id"`
	EncounterID    *int64           `json:"encounter_id,omitempty" gorm:"column:encounter_id"`
	DeviceConcept  *int             `json:"device_concept,omitempty" gorm:"column:device_concept"`
	DeviceCategory *string          `json:"device_category,omitempty" gorm:"column:device_category"`
	Laterality     enums.Laterality `json:"laterality" gorm:"column:laterality"`
	Measurements   *string          `json:"measurements,omitempty" gorm:"column:measurements"`
	Materials      *string          `json:"materials,omitempty" gorm:"column:materials"`
	FabricatedBy   *string          `json:"fabricated_by,omitempty" gorm:"column:fabricated_by;type:uuid"`
	MeasuredAt     *time.Time       `json:"measured_at,omitempty" gorm:"column:measured_at"`
	FittedAt       *time.Time       `json:"fitted_at,omitempty" gorm:"column:fitted_at"`
	DispensedAt    *time.Time       `json:"dispensed_at,omitempty" gorm:"column:dispensed_at"`
	Cost           *float64         `json:"cost,omitempty" gorm:"column:cost"`
	PayerCovered   bool             `json:"payer_covered" gorm:"column:payer_covered"`
	ReviewDue      *time.Time       `json:"review_due,omitempty" gorm:"column:review_due"`
	ReplacementDue *time.Time       `json:"replacement_due,omitempty" gorm:"column:replacement_due"`
	Status         string           `json:"status" gorm:"column:status"`
	Notes          *string          `json:"notes,omitempty" gorm:"column:notes"`
	CreatedAt      time.Time        `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	CreatedBy      *string          `json:"created_by,omitempty" gorm:"column:created_by;type:uuid"`
	Voided         bool             `json:"voided" gorm:"column:voided"`
}

func (PatientDevice) TableName() string { return "patient_devices" }

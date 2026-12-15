package models

import (
	"time"

	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// GORM tags are present on these domain models because each one maps 1:1 to its
// DB table with no transformation needed (§13 of design.md).

type Visit struct {
	ID           int64              `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	PatientID    string             `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	VisitTypeID  int                `json:"visit_type_id" gorm:"column:visit_type_id"`
	CareSetting  enums.CareSetting  `json:"care_setting" gorm:"column:care_setting"`
	Status       enums.VisitStatus  `json:"status" gorm:"column:status"`
	DepartmentID *int64             `json:"department_id,omitempty" gorm:"column:department_id"`
	PaymentType  *enums.PaymentType `json:"payment_type,omitempty" gorm:"column:payment_type"`
	DateStarted  time.Time          `json:"date_started" gorm:"column:date_started;autoCreateTime"`
	DateStopped  *time.Time         `json:"date_stopped,omitempty" gorm:"column:date_stopped"`
	CreatedAt    time.Time          `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	CreatedBy    *string            `json:"created_by,omitempty" gorm:"column:created_by;type:uuid"`
	Voided       bool               `json:"voided" gorm:"column:voided"`
	VoidedBy     *string            `json:"voided_by,omitempty" gorm:"column:voided_by;type:uuid"`
	DateVoided   *time.Time         `json:"date_voided,omitempty" gorm:"column:date_voided"`
	VoidReason   *string            `json:"void_reason,omitempty" gorm:"column:void_reason"`
}

func (Visit) TableName() string { return "visits" }

var VisitSortOptions = []listquery.SortOption{
	{Field: "date_started", Type: listquery.FieldTypeDate, Label: "Visit start date"},
}

// ListVisitsFilters is ListVisits' filter set — kept next to the sibling
// ListVisitsFilterOptions declaration so a new Where(...) clause in
// repo.listVisitsQuery has an obvious local reminder to update it too.
// PatientID alone covers "list visits for a patient"; PatientQuery/
// PatientIdentifier(Type) are resolved via patients.Service.FindPatientIDs
// rather than a raw join from this module.
type ListVisitsFilters struct {
	Query                 string
	PatientID             string
	PatientIdentifier     string
	PatientIdentifierType string
	VisitTypeID           int
	VisitTypeName         string
	DepartmentID          int64
	Status                enums.VisitStatus
	CareSetting           enums.CareSetting
}

// ListVisitsIncludeOptions declares which ?include= names GET /visits
// supports, exposed via options.includes — mirrors modules/patients'
// active_visit include exactly (see repo.Repo.resolveIncludes).
var ListVisitsIncludeOptions = []listquery.IncludeOption{
	{Name: "patient", Label: "The visit's patient, with core demographics"},
}

var ListVisitsFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by patient name or phone"},
	{Field: "patient_id", Type: listquery.FieldTypeUUID, Label: "Exact patient id"},
	{Field: "patient_identifier", Type: listquery.FieldTypeString, Label: "Search by patient identifier number"},
	{Field: "patient_identifier_type", Type: listquery.FieldTypeString, Label: "Filter patient_identifier search by type (e.g. National ID, Passport, Birth Certificate)"},
	{Field: "visit_type_id", Type: listquery.FieldTypeInt, Label: "Filter by visit type id"},
	{Field: "visit_type", Type: listquery.FieldTypeString, Label: "Filter by visit type name (e.g. Outpatient) — prefer visit_type_id when the id is already known"},
	{Field: "department_id", Type: listquery.FieldTypeInt, Label: "Filter by department id"},
	{Field: "status", Type: listquery.FieldTypeEnum, EnumName: "visit_status", Label: "Filter by visit status"},
	{Field: "care_setting", Type: listquery.FieldTypeEnum, EnumName: "care_setting", Label: "Filter by care setting"},
}

// CreateVisitRequest accepts payment_type as an optional field noting which
// payment method the visit intends to use — billing computation (amounts,
// insurance verification, receipts) is still a separate, deferred feature.
type CreateVisitRequest struct {
	PatientID    string             `json:"patient_id" pine:"required"`
	VisitTypeID  int                `json:"visit_type_id,omitempty"` // optional; defaults to the seeded "Outpatient" type
	DepartmentID *int64             `json:"department_id,omitempty"`
	PaymentType  *enums.PaymentType `json:"payment_type,omitempty"`
}

type CreateEncounterRequest struct {
	EncounterTypeID int     `json:"encounter_type_id,omitempty"` // optional; defaults to the seeded "Triage" type
	DepartmentID    *int64  `json:"department_id,omitempty"`
	StationID       *int64  `json:"station_id,omitempty"`
	ChiefComplaint  *string `json:"chief_complaint,omitempty"`
	Summary         *string `json:"summary,omitempty"`
}

// UpdateVisitRequest carries a partial update — nil fields are left
// unchanged. If VisitTypeID changes, CareSetting is re-derived from the
// newly-resolved visit type, same as CreateVisit does at creation time —
// a visit re-typed from Outpatient to Inpatient shouldn't keep its old
// care_setting. Status, when set, is only ever honored as an active→closed
// transition — see Repo.UpdateVisit.
type UpdateVisitRequest struct {
	VisitTypeID  *int
	DepartmentID *int64
	PaymentType  *enums.PaymentType
	Status       *enums.VisitStatus
}

// UpdateEncounterRequest carries a partial update — nil fields are left
// unchanged.
type UpdateEncounterRequest struct {
	EncounterTypeID *int
	DepartmentID    *int64
	StationID       *int64
	ChiefComplaint  *string
	Summary         *string
}

type VisitType struct {
	ID          int               `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	Name        string            `json:"name" gorm:"column:name"`
	Description *string           `json:"description,omitempty" gorm:"column:description"`
	CareSetting enums.CareSetting `json:"care_setting" gorm:"column:care_setting"`
	Retired     bool              `json:"retired" gorm:"column:retired"`
}

func (VisitType) TableName() string { return "visit_types" }

// ListVisitTypesFilters mirrors modules/concepts' ListConceptClassesFilters —
// VisitType has the identical id/name/description/retired shape as
// ConceptClass, the closest existing precedent for a small retired-flag
// lookup table.
type ListVisitTypesFilters struct {
	Query          string
	IncludeRetired bool
}

var ListVisitTypesSortOptions = []listquery.SortOption{
	{Field: "name", Type: listquery.FieldTypeString, Label: "Visit type name"},
}

var ListVisitTypesFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by name or description"},
	{Field: "include_retired", Type: listquery.FieldTypeBool, Label: "Include retired visit types (excluded by default)"},
}

type Encounter struct {
	ID                int64                 `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	VisitID           int64                 `json:"visit_id" gorm:"column:visit_id"`
	PatientID         string                `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	EncounterTypeID   int                   `json:"encounter_type_id" gorm:"column:encounter_type_id"`
	DepartmentID      *int64                `json:"department_id,omitempty" gorm:"column:department_id"`
	StationID         *int64                `json:"station_id,omitempty" gorm:"column:station_id"`
	Status            enums.EncounterStatus `json:"status" gorm:"column:status"`
	EncounterDatetime time.Time             `json:"encounter_datetime" gorm:"column:encounter_datetime;autoCreateTime"`
	EndedAt           *time.Time            `json:"ended_at,omitempty" gorm:"column:ended_at"`
	ChiefComplaint    *string               `json:"chief_complaint,omitempty" gorm:"column:chief_complaint"`
	Summary           *string               `json:"summary,omitempty" gorm:"column:summary"`
	CreatedAt         time.Time             `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	CreatedBy         *string               `json:"created_by,omitempty" gorm:"column:created_by;type:uuid"`
	Voided            bool                  `json:"voided" gorm:"column:voided"`
	VoidedBy          *string               `json:"voided_by,omitempty" gorm:"column:voided_by;type:uuid"`
	DateVoided        *time.Time            `json:"date_voided,omitempty" gorm:"column:date_voided"`
	VoidReason        *string               `json:"void_reason,omitempty" gorm:"column:void_reason"`
}

func (Encounter) TableName() string { return "encounters" }

var EncounterSortOptions = []listquery.SortOption{
	{Field: "encounter_datetime", Type: listquery.FieldTypeDate, Label: "Encounter date/time"},
}

// ListEncountersFilters — PatientID alone covers "list encounters for a
// patient" (see Encounter's own PatientID doc comment for why no join is
// needed). Kept next to ListEncountersFilterOptions so a new Where(...) in
// repo.listEncountersQuery has an obvious local reminder to update it too.
type ListEncountersFilters struct {
	PatientID       string
	VisitID         int64
	EncounterTypeID int
	DepartmentID    int64
	Status          enums.EncounterStatus
}

var ListEncountersFilterOptions = []listquery.FilterOption{
	{Field: "patient_id", Type: listquery.FieldTypeUUID, Label: "Exact patient id"},
	{Field: "visit_id", Type: listquery.FieldTypeInt, Label: "Filter by visit id"},
	{Field: "encounter_type_id", Type: listquery.FieldTypeInt, Label: "Filter by encounter type id"},
	{Field: "department_id", Type: listquery.FieldTypeInt, Label: "Filter by department id"},
	{Field: "status", Type: listquery.FieldTypeEnum, EnumName: "encounter_status", Label: "Filter by encounter status"},
}

type EncounterType struct {
	ID          int     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	Name        string  `json:"name" gorm:"column:name"`
	Description *string `json:"description,omitempty" gorm:"column:description"`
	Retired     bool    `json:"retired" gorm:"column:retired"`
}

func (EncounterType) TableName() string { return "encounter_types" }

// ListEncounterTypesFilters mirrors ListVisitTypesFilters — EncounterType
// has the identical id/name/description/retired shape.
type ListEncounterTypesFilters struct {
	Query          string
	IncludeRetired bool
}

var ListEncounterTypesSortOptions = []listquery.SortOption{
	{Field: "name", Type: listquery.FieldTypeString, Label: "Encounter type name"},
}

var ListEncounterTypesFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by name or description"},
	{Field: "include_retired", Type: listquery.FieldTypeBool, Label: "Include retired encounter types (excluded by default)"},
}

// UpdateEncounterTypeRequest carries a partial update — nil fields are left
// unchanged.
type UpdateEncounterTypeRequest struct {
	Name        *string
	Description *string
}

type EncounterRole struct {
	ID      int    `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	Name    string `json:"name" gorm:"column:name"`
	Retired bool   `json:"retired" gorm:"column:retired"`
}

func (EncounterRole) TableName() string { return "encounter_roles" }

type EncounterProvider struct {
	ID              int64  `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	EncounterID     int64  `json:"encounter_id" gorm:"column:encounter_id"`
	StaffID         string `json:"staff_id" gorm:"column:staff_id;type:uuid"`
	EncounterRoleID int    `json:"encounter_role_id" gorm:"column:encounter_role_id"`
	Voided          bool   `json:"voided" gorm:"column:voided"`
}

func (EncounterProvider) TableName() string { return "encounter_provider" }

type EncounterDiagnosis struct {
	ID                int64           `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	EncounterID       int64           `json:"encounter_id" gorm:"column:encounter_id"`
	PatientID         string          `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	ConditionID       *int64          `json:"condition_id,omitempty" gorm:"column:condition_id"`
	DiagnosisConcept  *int            `json:"diagnosis_concept,omitempty" gorm:"column:diagnosis_concept"`
	DiagnosisNonCoded *string         `json:"diagnosis_non_coded,omitempty" gorm:"column:diagnosis_non_coded"`
	Certainty         enums.Certainty `json:"certainty" gorm:"column:certainty"`
	Rank              string          `json:"rank" gorm:"column:rank"`
	Severity          *enums.Severity `json:"severity,omitempty" gorm:"column:severity"`
	DiagnosedBy       *string         `json:"diagnosed_by,omitempty" gorm:"column:diagnosed_by;type:uuid"`
	DiagnosedAt       time.Time       `json:"diagnosed_at" gorm:"column:diagnosed_at;autoCreateTime"`
	CreatedAt         time.Time       `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	Voided            bool            `json:"voided" gorm:"column:voided"`
}

func (EncounterDiagnosis) TableName() string { return "encounter_diagnosis" }

type Appointment struct {
	ID            int64                   `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	PatientID     string                  `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	DepartmentID  int64                   `json:"department_id" gorm:"column:department_id"`
	StaffID       *string                 `json:"staff_id,omitempty" gorm:"column:staff_id;type:uuid"`
	ScheduledAt   time.Time               `json:"scheduled_at" gorm:"column:scheduled_at"`
	DurationMins  int                     `json:"duration_mins" gorm:"column:duration_mins"`
	Status        enums.AppointmentStatus `json:"status" gorm:"column:status"`
	BookingOrigin *string                 `json:"booking_origin,omitempty" gorm:"column:booking_origin"`
	CreatedAt     time.Time               `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	CreatedBy     *string                 `json:"created_by,omitempty" gorm:"column:created_by;type:uuid"`
	Voided        bool                    `json:"voided" gorm:"column:voided"`
}

func (Appointment) TableName() string { return "appointments" }

// CreateAppointmentRequest books a patient into a department's diary.
// StaffID is optional (any clinician in the department); DurationMins
// defaults to 30 (the schema default).
type CreateAppointmentRequest struct {
	PatientID     string    `json:"patient_id"`
	DepartmentID  int64     `json:"department_id"`
	StaffID       *string   `json:"staff_id,omitempty"`
	ScheduledAt   time.Time `json:"scheduled_at"`
	DurationMins  int       `json:"duration_mins,omitempty"`
	BookingOrigin *string   `json:"booking_origin,omitempty"`
}

// UpdateAppointmentRequest carries a partial update — nil fields are left
// unchanged. Moving ScheduledAt on a scheduled appointment marks it
// rescheduled; Status may move to cancelled or completed directly (check-in
// is its own route, since it also opens a visit).
type UpdateAppointmentRequest struct {
	DepartmentID *int64                   `json:"department_id,omitempty"`
	StaffID      *string                  `json:"staff_id,omitempty"`
	ScheduledAt  *time.Time               `json:"scheduled_at,omitempty"`
	DurationMins *int                     `json:"duration_mins,omitempty"`
	Status       *enums.AppointmentStatus `json:"status,omitempty"`
}

// ListAppointmentsFilters — From/To bound scheduled_at (inclusive start,
// exclusive end), which is how a Day/Week/Month calendar asks for its range.
type ListAppointmentsFilters struct {
	PatientID    string
	DepartmentID int64
	StaffID      string
	Status       enums.AppointmentStatus
	From         *time.Time
	To           *time.Time
}

var AppointmentSortOptions = []listquery.SortOption{
	{Field: "scheduled_at", Type: listquery.FieldTypeDate, Label: "Scheduled for"},
	{Field: "created_at", Type: listquery.FieldTypeDate, Label: "Booked at"},
}

var ListAppointmentsFilterOptions = []listquery.FilterOption{
	{Field: "patient_id", Type: listquery.FieldTypeUUID, Label: "Exact patient id"},
	{Field: "department_id", Type: listquery.FieldTypeInt, Label: "Department"},
	{Field: "staff_id", Type: listquery.FieldTypeUUID, Label: "Clinician"},
	{Field: "status", Type: listquery.FieldTypeEnum, EnumName: "appointment_status", Label: "Status"},
	{Field: "from", Type: listquery.FieldTypeDate, Label: "Scheduled from"},
	{Field: "to", Type: listquery.FieldTypeDate, Label: "Scheduled before"},
}

var ListAppointmentsIncludeOptions = []listquery.IncludeOption{
	{Name: "patient", Label: "The appointment's patient, with core demographics"},
}

type CareEpisode struct {
	ID               int64      `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	PatientID        string     `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	ConditionConcept *int       `json:"condition_concept,omitempty" gorm:"column:condition_concept"`
	EpisodeNumber    *string    `json:"episode_number,omitempty" gorm:"column:episode_number"`
	Status           string     `json:"status" gorm:"column:status"`
	TreatmentGoal    *string    `json:"treatment_goal,omitempty" gorm:"column:treatment_goal"`
	CarePlan         *string    `json:"care_plan,omitempty" gorm:"column:care_plan"`
	LeadStaffID      *string    `json:"lead_staff_id,omitempty" gorm:"column:lead_staff_id;type:uuid"`
	DepartmentID     *int64     `json:"department_id,omitempty" gorm:"column:department_id"`
	StartedAt        *time.Time `json:"started_at,omitempty" gorm:"column:started_at"`
	TargetCompletion *time.Time `json:"target_completion,omitempty" gorm:"column:target_completion"`
	CompletedAt      *time.Time `json:"completed_at,omitempty" gorm:"column:completed_at"`
	OutcomeSummary   *string    `json:"outcome_summary,omitempty" gorm:"column:outcome_summary"`
	ConditionID      *int64     `json:"condition_id,omitempty" gorm:"column:condition_id"`
	CreatedAt        time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	Voided           bool       `json:"voided" gorm:"column:voided"`
}

func (CareEpisode) TableName() string { return "care_episode" }

type Admission struct {
	ID            int64             `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	PatientID     string            `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	VisitID       *int64            `json:"visit_id,omitempty" gorm:"column:visit_id"`
	WardID        int64             `json:"ward_id" gorm:"column:ward_id"`
	BedID         *int64            `json:"bed_id,omitempty" gorm:"column:bed_id"`
	DiagnosisID   *int64            `json:"diagnosis_id,omitempty" gorm:"column:diagnosis_id"`
	AdmissionDate time.Time         `json:"admission_date" gorm:"column:admission_date;autoCreateTime"`
	DischargeDate *time.Time        `json:"discharge_date,omitempty" gorm:"column:discharge_date"`
	Discharged    bool              `json:"discharged" gorm:"column:discharged"`
	AdmittedBy    *string           `json:"admitted_by,omitempty" gorm:"column:admitted_by;type:uuid"`
	PaymentType   enums.PaymentType `json:"payment_type" gorm:"column:payment_type"`
	CreatedAt     time.Time         `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	Voided        bool              `json:"voided" gorm:"column:voided"`
}

func (Admission) TableName() string { return "admissions" }

type Ward struct {
	ID           int64  `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	Name         string `json:"name" gorm:"column:name"`
	DepartmentID int64  `json:"department_id" gorm:"column:department_id"`
	BedCount     int    `json:"bed_count" gorm:"column:bed_count"`
	Retired      bool   `json:"retired" gorm:"column:retired"`
}

func (Ward) TableName() string { return "wards" }

type Bed struct {
	ID         int64   `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	WardID     int64   `json:"ward_id" gorm:"column:ward_id"`
	BedNumber  string  `json:"bed_number" gorm:"column:bed_number"`
	BedType    *string `json:"bed_type,omitempty" gorm:"column:bed_type"`
	IsOccupied bool    `json:"is_occupied" gorm:"column:is_occupied"`
}

func (Bed) TableName() string { return "beds" }

type Visitor struct {
	ID                 string    `json:"id" gorm:"primaryKey;column:id;type:uuid"`
	AdmissionID        int64     `json:"admission_id" gorm:"column:admission_id"`
	Name               string    `json:"name" gorm:"column:name"`
	RelationshipTypeID *int      `json:"relationship_type_id,omitempty" gorm:"column:relationship_type_id"`
	PhoneNumber        *string   `json:"phone_number,omitempty" gorm:"column:phone_number"`
	Email              *string   `json:"email,omitempty" gorm:"column:email"`
	IdentifierTypeID   *int      `json:"identifier_type_id,omitempty" gorm:"column:identifier_type_id"`
	IdentifierNumber   *string   `json:"identifier_number,omitempty" gorm:"column:identifier_number"`
	CreatedAt          time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
}

func (Visitor) TableName() string { return "visitors" }

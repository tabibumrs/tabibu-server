package models

import (
	"time"

	"github.com/tabibumrs/tabibu-server/pkg/enums"
)

// GORM tags are present on these domain models because each one maps 1:1 to its
// DB table with no transformation needed (§13 of design.md).

type Obs struct {
	ID               int64                    `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	PatientID        string                   `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	EncounterID      *int64                   `json:"encounter_id,omitempty" gorm:"column:encounter_id"`
	OrderID          *int64                   `json:"order_id,omitempty" gorm:"column:order_id"`
	SpecimenID       *int64                   `json:"specimen_id,omitempty" gorm:"column:specimen_id"`
	CareEpisodeID    *int64                   `json:"care_episode_id,omitempty" gorm:"column:care_episode_id"`
	ConceptID        int                      `json:"concept_id" gorm:"column:concept_id"`
	ObsDatetime      time.Time                `json:"obs_datetime" gorm:"column:obs_datetime;autoCreateTime"`
	ObsGroupID       *int64                   `json:"obs_group_id,omitempty" gorm:"column:obs_group_id"`
	ValueNumeric     *float64                 `json:"value_numeric,omitempty" gorm:"column:value_numeric"`
	ValueCoded       *int                     `json:"value_coded,omitempty" gorm:"column:value_coded"`
	ValueText        *string                  `json:"value_text,omitempty" gorm:"column:value_text"`
	ValueDatetime    *time.Time               `json:"value_datetime,omitempty" gorm:"column:value_datetime"`
	ValueBoolean     *bool                    `json:"value_boolean,omitempty" gorm:"column:value_boolean"`
	ValueComplex     *string                  `json:"value_complex,omitempty" gorm:"column:value_complex"`
	ValueUnits       *string                  `json:"value_units,omitempty" gorm:"column:value_units"`
	ReferenceRange   *string                  `json:"reference_range,omitempty" gorm:"column:reference_range"`
	BodySite         *enums.Laterality        `json:"body_site,omitempty" gorm:"column:body_site"`
	Status           enums.ObsStatus          `json:"status" gorm:"column:status"`
	Interpretation   *enums.ObsInterpretation `json:"interpretation,omitempty" gorm:"column:interpretation"`
	IsCritical       bool                     `json:"is_critical" gorm:"column:is_critical"`
	Comments         *string                  `json:"comments,omitempty" gorm:"column:comments"`
	ReportedBy       *string                  `json:"reported_by,omitempty" gorm:"column:reported_by;type:uuid"`
	ReportedAt       *time.Time               `json:"reported_at,omitempty" gorm:"column:reported_at"`
	VerifiedBy       *string                  `json:"verified_by,omitempty" gorm:"column:verified_by;type:uuid"`
	VerifiedAt       *time.Time               `json:"verified_at,omitempty" gorm:"column:verified_at"`
	CreatedAt        time.Time                `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	CreatedBy        *string                  `json:"created_by,omitempty" gorm:"column:created_by;type:uuid"`
	Voided           bool                     `json:"voided" gorm:"column:voided"`
	VoidedBy         *string                  `json:"voided_by,omitempty" gorm:"column:voided_by;type:uuid"`
	DateVoided       *time.Time               `json:"date_voided,omitempty" gorm:"column:date_voided"`
	VoidReason       *string                  `json:"void_reason,omitempty" gorm:"column:void_reason"`
	PreviousVersion  *int64                   `json:"previous_version,omitempty" gorm:"column:previous_version"`
	FormSubmissionID *int64                   `json:"form_submission_id,omitempty" gorm:"column:form_submission_id"`
	FormFieldID      *int                     `json:"form_field_id,omitempty" gorm:"column:form_field_id"`
	SignerPersonID   *string                  `json:"signer_person_id,omitempty" gorm:"column:signer_person_id;type:uuid"`
}

func (Obs) TableName() string { return "obs" }

type Specimen struct {
	ID              int64      `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	OrderID         int64      `json:"order_id" gorm:"column:order_id"`
	SpecimenNumber  string     `json:"specimen_number" gorm:"column:specimen_number"`
	SpecimenType    string     `json:"specimen_type" gorm:"column:specimen_type"`
	CollectedAt     *time.Time `json:"collected_at,omitempty" gorm:"column:collected_at"`
	CollectedBy     *string    `json:"collected_by,omitempty" gorm:"column:collected_by;type:uuid"`
	IsRejected      bool       `json:"is_rejected" gorm:"column:is_rejected"`
	RejectionReason *string    `json:"rejection_reason,omitempty" gorm:"column:rejection_reason"`
	CreatedAt       time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	Voided          bool       `json:"voided" gorm:"column:voided"`
}

func (Specimen) TableName() string { return "specimens" }

type ClinicalDocument struct {
	ID             int64           `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	ConceptType    int             `json:"concept_type" gorm:"column:concept_type"`
	PatientID      string          `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	EncounterID    *int64          `json:"encounter_id,omitempty" gorm:"column:encounter_id"`
	OrderID        *int64          `json:"order_id,omitempty" gorm:"column:order_id"`
	DepartmentID   *int64          `json:"department_id,omitempty" gorm:"column:department_id"`
	AuthorID       string          `json:"author_id" gorm:"column:author_id;type:uuid"`
	Title          *string         `json:"title,omitempty" gorm:"column:title"`
	Body           string          `json:"body" gorm:"column:body"`
	Recommendation *string         `json:"recommendation,omitempty" gorm:"column:recommendation"`
	Status         enums.ObsStatus `json:"status" gorm:"column:status"`
	CreatedAt      time.Time       `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt      *time.Time      `json:"updated_at,omitempty" gorm:"column:updated_at;autoUpdateTime"`
	Voided         bool            `json:"voided" gorm:"column:voided"`
	VoidedBy       *string         `json:"voided_by,omitempty" gorm:"column:voided_by;type:uuid"`
	DateVoided     *time.Time      `json:"date_voided,omitempty" gorm:"column:date_voided"`
	VoidReason     *string         `json:"void_reason,omitempty" gorm:"column:void_reason"`
}

func (ClinicalDocument) TableName() string { return "clinical_documents" }

type ClinicalDocumentTemplate struct {
	ID           int    `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	TemplateName string `json:"template_name" gorm:"column:template_name"`
	ConceptType  int    `json:"concept_type" gorm:"column:concept_type"`
	BodyTemplate string `json:"body_template" gorm:"column:body_template"`
	Retired      bool   `json:"retired" gorm:"column:retired"`
}

func (ClinicalDocumentTemplate) TableName() string { return "clinical_document_templates" }

type ImagingStudy struct {
	ID               int64      `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	OrderID          int64      `json:"order_id" gorm:"column:order_id"`
	StudyInstanceUID string     `json:"study_instance_uid" gorm:"column:study_instance_uid"`
	AccessionNumber  *string    `json:"accession_number,omitempty" gorm:"column:accession_number"`
	StudyDescription *string    `json:"study_description,omitempty" gorm:"column:study_description"`
	SeriesCount      *int       `json:"series_count,omitempty" gorm:"column:series_count"`
	InstanceCount    *int       `json:"instance_count,omitempty" gorm:"column:instance_count"`
	PerformedAt      *time.Time `json:"performed_at,omitempty" gorm:"column:performed_at"`
	PacsViewerURL    *string    `json:"pacs_viewer_url,omitempty" gorm:"column:pacs_viewer_url"`
	CreatedAt        time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
}

func (ImagingStudy) TableName() string { return "imaging_studies" }

type ClinicalProcedure struct {
	ID               int64            `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	PatientID        string           `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	DepartmentID     int64            `json:"department_id" gorm:"column:department_id"`
	CareEpisodeID    *int64           `json:"care_episode_id,omitempty" gorm:"column:care_episode_id"`
	EncounterID      *int64           `json:"encounter_id,omitempty" gorm:"column:encounter_id"`
	ProcedureConcept *int             `json:"procedure_concept,omitempty" gorm:"column:procedure_concept"`
	ProcedureName    string           `json:"procedure_name" gorm:"column:procedure_name"`
	StageNumber      int16            `json:"stage_number" gorm:"column:stage_number"`
	StagesPlanned    *int16           `json:"stages_planned,omitempty" gorm:"column:stages_planned"`
	Laterality       enums.Laterality `json:"laterality" gorm:"column:laterality"`
	Status           string           `json:"status" gorm:"column:status"`
	ScheduledFor     *time.Time       `json:"scheduled_for,omitempty" gorm:"column:scheduled_for"`
	PerformedAt      *time.Time       `json:"performed_at,omitempty" gorm:"column:performed_at"`
	SurgeonID        *string          `json:"surgeon_id,omitempty" gorm:"column:surgeon_id;type:uuid"`
	AssistantID      *string          `json:"assistant_id,omitempty" gorm:"column:assistant_id;type:uuid"`
	AnaesthetistID   *string          `json:"anaesthetist_id,omitempty" gorm:"column:anaesthetist_id;type:uuid"`
	AnaesthesiaType  *string          `json:"anaesthesia_type,omitempty" gorm:"column:anaesthesia_type"`
	Theatre          *string          `json:"theatre,omitempty" gorm:"column:theatre"`
	DurationMins     *int             `json:"duration_mins,omitempty" gorm:"column:duration_mins"`
	ImplantsUsed     *string          `json:"implants_used,omitempty" gorm:"column:implants_used"`
	OperativeNotes   *string          `json:"operative_notes,omitempty" gorm:"column:operative_notes"`
	Complications    *string          `json:"complications,omitempty" gorm:"column:complications"`
	CreatedAt        time.Time        `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	Voided           bool             `json:"voided" gorm:"column:voided"`
}

func (ClinicalProcedure) TableName() string { return "clinical_procedures" }

type ClinicalSession struct {
	ID                 int64      `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	PatientID          string     `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	DepartmentID       int64      `json:"department_id" gorm:"column:department_id"`
	CareEpisodeID      *int64     `json:"care_episode_id,omitempty" gorm:"column:care_episode_id"`
	EncounterID        *int64     `json:"encounter_id,omitempty" gorm:"column:encounter_id"`
	Discipline         string     `json:"discipline" gorm:"column:discipline"`
	TherapistID        string     `json:"therapist_id" gorm:"column:therapist_id;type:uuid"`
	SessionDate        time.Time  `json:"session_date" gorm:"column:session_date"`
	DurationMins       *int       `json:"duration_mins,omitempty" gorm:"column:duration_mins"`
	SessionGoals       *string    `json:"session_goals,omitempty" gorm:"column:session_goals"`
	Activities         *string    `json:"activities,omitempty" gorm:"column:activities"`
	Modalities         *string    `json:"modalities,omitempty" gorm:"column:modalities"`
	CaregiverEducation *string    `json:"caregiver_education,omitempty" gorm:"column:caregiver_education"`
	PainPre            *int16     `json:"pain_pre,omitempty" gorm:"column:pain_pre"`
	PainPost           *int16     `json:"pain_post,omitempty" gorm:"column:pain_post"`
	ProgressNotes      *string    `json:"progress_notes,omitempty" gorm:"column:progress_notes"`
	NextSession        *time.Time `json:"next_session,omitempty" gorm:"column:next_session"`
	CreatedAt          time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	Voided             bool       `json:"voided" gorm:"column:voided"`
}

func (ClinicalSession) TableName() string { return "clinical_sessions" }

// PatientAllergy is the raw persistence row — AllergenConcept/ReactionConcept
// are internal concept ids, not client-facing; AllergyEntry (in
// allergy_concepts.go) is the resolved-name shape every handler actually
// returns.
type PatientAllergy struct {
	ID               int64                 `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	PatientID        string                `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	EncounterID      *int64                `json:"encounter_id,omitempty" gorm:"column:encounter_id"`
	Category         enums.AllergyCategory `json:"category" gorm:"column:category"`
	AllergenConcept  *int                  `json:"allergen_concept,omitempty" gorm:"column:allergen_concept"`
	AllergenNonCoded *string               `json:"allergen_non_coded,omitempty" gorm:"column:allergen_non_coded"`
	ReactionConcept  *int                  `json:"reaction_concept,omitempty" gorm:"column:reaction_concept"`
	ReactionNonCoded *string               `json:"reaction_non_coded,omitempty" gorm:"column:reaction_non_coded"`
	Severity         *enums.Severity       `json:"severity,omitempty" gorm:"column:severity"`
	ClinicalStatus   enums.ConditionStatus `json:"clinical_status" gorm:"column:clinical_status"`
	OnsetDate        *time.Time            `json:"onset_date,omitempty" gorm:"column:onset_date"`
	Comment          *string               `json:"comment,omitempty" gorm:"column:comment"`
	CreatedAt        time.Time             `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	CreatedBy        *string               `json:"created_by,omitempty" gorm:"column:created_by;type:uuid"`
	Voided           bool                  `json:"voided" gorm:"column:voided"`
	VoidedBy         *string               `json:"voided_by,omitempty" gorm:"column:voided_by;type:uuid"`
	DateVoided       *time.Time            `json:"date_voided,omitempty" gorm:"column:date_voided"`
	VoidReason       *string               `json:"void_reason,omitempty" gorm:"column:void_reason"`
}

func (PatientAllergy) TableName() string { return "patient_allergies" }

// PatientCondition is the raw persistence row — moved here from
// modules/patients/models (dead, unreferenced there) since condition capture
// is clinical data, not patient identity data, same reasoning that already
// put vitals/allergies here. ConditionConcept is an internal concept id, not
// client-facing; PatientConditionEntry (condition_requests.go) is the
// resolved-name shape every handler actually returns.
type PatientCondition struct {
	ID                int64                 `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	PatientID         string                `json:"patient_id" gorm:"column:patient_id;type:uuid"`
	ConditionConcept  *int                  `json:"condition_concept,omitempty" gorm:"column:condition_concept"`
	ConditionNonCoded *string               `json:"condition_non_coded,omitempty" gorm:"column:condition_non_coded"`
	CategoryConcept   *int                  `json:"category_concept,omitempty" gorm:"column:category_concept"`
	CategoryNonCoded  *string               `json:"category_non_coded,omitempty" gorm:"column:category_non_coded"`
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

package models

import (
	"time"

	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// CreatePatientConditionRequest is the POST /patients/:id/conditions body.
// Exactly one of ConditionConceptUUID/ConditionNonCoded must be set
// (enforced by the handler, mirroring patient_conditions' own CHECK
// constraint) — same coded-or-free-text pattern as clinical's allergies and
// visits' encounter diagnoses.
type CreatePatientConditionRequest struct {
	ConditionConceptUUID *string `json:"condition_concept_uuid,omitempty"`
	ConditionNonCoded    *string `json:"condition_non_coded,omitempty"`
	// CategoryConceptUUID/CategoryNonCoded are an optional coded-or-free-text
	// pair, same duality as the condition itself — but unlike it, neither
	// half is required (a condition can go uncategorized).
	CategoryConceptUUID *string                `json:"category_concept_uuid,omitempty"`
	CategoryNonCoded    *string                `json:"category_non_coded,omitempty"`
	ClinicalStatus      *enums.ConditionStatus `json:"clinical_status,omitempty"` // defaults "active", matching the column default
	Laterality          *enums.Laterality      `json:"laterality,omitempty"`      // defaults "not_applicable", matching the column default
	Severity            *enums.Severity        `json:"severity,omitempty"`
	OnsetDate           *string                `json:"onset_date,omitempty"`
	AdditionalDetail    *string                `json:"additional_detail,omitempty"`
	EncounterID         *int64                 `json:"encounter_id,omitempty"`
}

// UpdatePatientConditionRequest carries a partial update — nil fields are
// left unchanged. Reclassifying the condition/category/laterality isn't
// supported here (void and re-record instead, same as allergies) — only the
// fields that legitimately change after the fact: clinical status
// (e.g. active → resolved), end date, and additional detail.
type UpdatePatientConditionRequest struct {
	ClinicalStatus   *enums.ConditionStatus `json:"clinical_status,omitempty"`
	EndDate          *string                `json:"end_date,omitempty"`
	AdditionalDetail *string                `json:"additional_detail,omitempty"`
}

// PatientConditionEntry is one condition in the API response —
// PatientCondition plus the condition concept name resolved, same
// enrichment pattern as clinical's AllergyEntry.
type PatientConditionEntry struct {
	ID                   int64                 `json:"id"`
	PatientID            string                `json:"patient_id"`
	EncounterID          *int64                `json:"encounter_id,omitempty"`
	ConditionConceptUUID *string               `json:"condition_concept_uuid,omitempty"`
	ConditionName        *string               `json:"condition_name,omitempty"`
	ConditionNonCoded    *string               `json:"condition_non_coded,omitempty"`
	CategoryConceptUUID  *string               `json:"category_concept_uuid,omitempty"`
	CategoryName         *string               `json:"category_name,omitempty"`
	CategoryNonCoded     *string               `json:"category_non_coded,omitempty"`
	ClinicalStatus       enums.ConditionStatus `json:"clinical_status"`
	Laterality           enums.Laterality      `json:"laterality"`
	Severity             *enums.Severity       `json:"severity,omitempty"`
	OnsetDate            *time.Time            `json:"onset_date,omitempty"`
	EndDate              *time.Time            `json:"end_date,omitempty"`
	AdditionalDetail     *string               `json:"additional_detail,omitempty"`
	CreatedAt            time.Time             `json:"created_at"`
	CreatedBy            *string               `json:"created_by,omitempty"`
}

var PatientConditionsSortOptions = []listquery.SortOption{
	{Field: "onset_date", Type: listquery.FieldTypeDate, Label: "Onset date"},
	{Field: "created_at", Type: listquery.FieldTypeDate, Label: "Recorded at"},
}

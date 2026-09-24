package models

import (
	"time"

	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// CreateEncounterDiagnosisRequest is the POST /encounters/:id/diagnoses
// body. Exactly one of DiagnosisConceptUUID/DiagnosisNonCoded must be set
// (enforced by the handler, mirroring encounter_diagnosis' own CHECK
// constraint) — same coded-or-free-text pattern as clinical's allergies.
type CreateEncounterDiagnosisRequest struct {
	DiagnosisConceptUUID *string         `json:"diagnosis_concept_uuid,omitempty"`
	DiagnosisNonCoded    *string         `json:"diagnosis_non_coded,omitempty"`
	Certainty            enums.Certainty `json:"certainty,omitempty"` // defaults to "provisional", matching the column default
	Rank                 string          `json:"rank,omitempty"`      // defaults to "primary", matching the column default
	Severity             *enums.Severity `json:"severity,omitempty"`
}

// EncounterDiagnosisEntry is the response shape — DiagnosisConcept resolved
// to a name, same enrichment pattern as clinical's AllergyEntry.
type EncounterDiagnosisEntry struct {
	ID                   int64           `json:"id"`
	EncounterID          int64           `json:"encounter_id"`
	PatientID            string          `json:"patient_id"`
	DiagnosisConceptUUID *string         `json:"diagnosis_concept_uuid,omitempty"`
	DiagnosisName        *string         `json:"diagnosis_name,omitempty"`
	DiagnosisNonCoded    *string         `json:"diagnosis_non_coded,omitempty"`
	Certainty            enums.Certainty `json:"certainty"`
	Rank                 string          `json:"rank"`
	Severity             *enums.Severity `json:"severity,omitempty"`
	DiagnosedBy          *string         `json:"diagnosed_by,omitempty"`
	DiagnosedAt          time.Time       `json:"diagnosed_at"`
	CreatedAt            time.Time       `json:"created_at"`
}

var EncounterDiagnosesSortOptions = []listquery.SortOption{
	{Field: "diagnosed_at", Type: listquery.FieldTypeDate, Label: "Diagnosed at"},
}

// UpdateEncounterDiagnosisRequest carries a partial update — nil leaves it
// unchanged. Reclassifying the condition/rank/severity isn't supported here
// (void and re-record instead, same as clinical's allergies/conditions) —
// only Certainty legitimately progresses after the fact (provisional →
// confirmed).
type UpdateEncounterDiagnosisRequest struct {
	Certainty *enums.Certainty `json:"certainty,omitempty"`
}

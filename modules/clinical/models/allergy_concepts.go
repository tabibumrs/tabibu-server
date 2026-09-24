package models

import (
	"time"

	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// Concept-set UUIDs that power the allergen/reaction pickers — real CIEL
// concepts from OpenMRS's own Reference Application dictionary (verified
// against OCL: api.openconceptlab.org/orgs/CIEL/sources/CIEL), same
// mechanism as ConceptUUIDVitalSignsSet in vitals_concepts.go: pure data
// (concepts + concept_sets rows), discoverable via GET
// /concepts/sets/:uuid/members and extensible with zero code changes.
//
// Unlike vitals, membership isn't enforced server-side here — allergen and
// reaction always accept free text too (AllergenNonCoded/ReactionNonCoded on
// RecordAllergyRequest), so these sets exist purely to power a searchable
// suggestion list, not a validation gate. "other" category has no matching
// CIEL set — free text only for that category.
const (
	ConceptUUIDCommonDrugAllergensSet          = "162552AAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	ConceptUUIDCommonFoodAllergensSet          = "162553AAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	ConceptUUIDCommonEnvironmentalAllergensSet = "162554AAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	ConceptUUIDAllergicReactionsSet            = "162555AAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
)

// RecordAllergyRequest is the POST /patients/:id/allergies body. Exactly one
// of AllergenConceptUUID/AllergenNonCoded must be set (enforced by the
// handler, mirroring patient_allergies' own CHECK constraint) — the same
// coded-or-free-text pair applies to the reaction, but neither half of it is
// required.
type RecordAllergyRequest struct {
	Category            enums.AllergyCategory `json:"category" pine:"required"`
	AllergenConceptUUID *string               `json:"allergen_concept_uuid,omitempty"`
	AllergenNonCoded    *string               `json:"allergen_non_coded,omitempty"`
	ReactionConceptUUID *string               `json:"reaction_concept_uuid,omitempty"`
	ReactionNonCoded    *string               `json:"reaction_non_coded,omitempty"`
	Severity            *enums.Severity       `json:"severity,omitempty"`
	OnsetDate           *string               `json:"onset_date,omitempty"`
	Comment             *string               `json:"comment,omitempty"`
	EncounterID         *int64                `json:"encounter_id,omitempty"`
}

// UpdateAllergyRequest carries a partial update — nil fields are left
// unchanged. Reclassifying the allergen/reaction/category isn't supported
// here (void and re-record instead, same as every other voided-history
// entity in this schema) — only the fields that legitimately change after
// the fact: clinical status, severity, and comment.
type UpdateAllergyRequest struct {
	ClinicalStatus *enums.ConditionStatus `json:"clinical_status,omitempty"`
	Severity       *enums.Severity        `json:"severity,omitempty"`
	Comment        *string                `json:"comment,omitempty"`
}

// AllergyEntry is one allergy in the API response — PatientAllergy plus the
// allergen/reaction concept names resolved, the same enrichment GetVitals
// does for its obs children.
type AllergyEntry struct {
	ID                  int64                 `json:"id"`
	PatientID           string                `json:"patient_id"`
	EncounterID         *int64                `json:"encounter_id,omitempty"`
	Category            enums.AllergyCategory `json:"category"`
	AllergenConceptUUID *string               `json:"allergen_concept_uuid,omitempty"`
	AllergenName        *string               `json:"allergen_name,omitempty"`
	AllergenNonCoded    *string               `json:"allergen_non_coded,omitempty"`
	ReactionConceptUUID *string               `json:"reaction_concept_uuid,omitempty"`
	ReactionName        *string               `json:"reaction_name,omitempty"`
	ReactionNonCoded    *string               `json:"reaction_non_coded,omitempty"`
	Severity            *enums.Severity       `json:"severity,omitempty"`
	ClinicalStatus      enums.ConditionStatus `json:"clinical_status"`
	OnsetDate           *time.Time            `json:"onset_date,omitempty"`
	Comment             *string               `json:"comment,omitempty"`
	CreatedAt           time.Time             `json:"created_at"`
	CreatedBy           *string               `json:"created_by,omitempty"`
}

var AllergiesSortOptions = []listquery.SortOption{
	{Field: "created_at", Type: listquery.FieldTypeDate, Label: "Recorded at"},
}

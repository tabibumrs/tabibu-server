package models

import (
	"time"

	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// CreateClinicalDocumentRequest is the POST /patients/:id/documents body.
// Unlike allergies/conditions/diagnoses, ConceptTypeUUID is always required
// — clinical_documents.concept_type has no free-text alternative in the
// schema (NOT NULL, no sibling *_non_coded column).
type CreateClinicalDocumentRequest struct {
	ConceptTypeUUID string  `json:"concept_type_uuid" pine:"required"`
	Body            string  `json:"body" pine:"required"`
	EncounterID     *int64  `json:"encounter_id,omitempty"`
	OrderID         *int64  `json:"order_id,omitempty"`
	DepartmentID    *int64  `json:"department_id,omitempty"`
	Title           *string `json:"title,omitempty"`
	Recommendation  *string `json:"recommendation,omitempty"`
}

// UpdateClinicalDocumentRequest carries a partial update — nil fields are
// left unchanged. ConceptType/encounter/order/department aren't
// reclassifiable here (void and re-record instead) — only the document's
// own content and its review status change after the fact.
type UpdateClinicalDocumentRequest struct {
	Title          *string          `json:"title,omitempty"`
	Body           *string          `json:"body,omitempty"`
	Recommendation *string          `json:"recommendation,omitempty"`
	Status         *enums.ObsStatus `json:"status,omitempty"`
}

// ClinicalDocumentEntry is the response shape — ConceptType resolved to a
// name, same enrichment pattern as clinical's AllergyEntry.
type ClinicalDocumentEntry struct {
	ID              int64           `json:"id"`
	PatientID       string          `json:"patient_id"`
	EncounterID     *int64          `json:"encounter_id,omitempty"`
	OrderID         *int64          `json:"order_id,omitempty"`
	DepartmentID    *int64          `json:"department_id,omitempty"`
	AuthorID        string          `json:"author_id"`
	ConceptTypeUUID string          `json:"concept_type_uuid"`
	ConceptTypeName string          `json:"concept_type_name,omitempty"`
	Title           *string         `json:"title,omitempty"`
	Body            string          `json:"body"`
	Recommendation  *string         `json:"recommendation,omitempty"`
	Status          enums.ObsStatus `json:"status"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       *time.Time      `json:"updated_at,omitempty"`
}

var ClinicalDocumentsSortOptions = []listquery.SortOption{
	{Field: "created_at", Type: listquery.FieldTypeDate, Label: "Recorded at"},
}

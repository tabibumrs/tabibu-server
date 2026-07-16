package models

// ConceptUUIDVitalSignsSet is the one hardcoded concept reference this
// feature needs — the "Vital Signs" ConvSet (a real, globally-recognized
// CIEL concept, seeded by migration 000010). Every individual vital inside
// it is pure data (concepts + concept_numerics + concept_sets rows),
// discoverable via GET /concepts/sets/:uuid/members and extensible with
// zero code changes — a hospital adding a vital it needs later is a data
// change, not a redeploy.
const ConceptUUIDVitalSignsSet = "1114AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

// ObservationEntry is one concept/value pair — no named per-vital fields.
// Comment is optional per-observation context (e.g. "re-checked after
// patient calmed down").
type ObservationEntry struct {
	ConceptUUID string  `json:"concept_uuid" pine:"required"`
	Value       float64 `json:"value"`
	Comment     *string `json:"comment,omitempty"`
}

// RecordVitalsRequest is the POST /encounters/:id/vitals body. Comment is
// an optional overall note for the whole vitals-taking event (a handoff
// note, not tied to any single reading), stored on the parent obs-group row.
type RecordVitalsRequest struct {
	Observations []ObservationEntry `json:"observations" pine:"required"`
	Comment      *string            `json:"comment,omitempty"`
}

// VitalObs is one recorded vital in the response — mirrors ObservationEntry
// rather than named fields, for the same reason.
type VitalObs struct {
	ConceptUUID    string  `json:"concept_uuid"`
	Name           string  `json:"name"`
	ValueNumeric   float64 `json:"value_numeric"`
	Units          string  `json:"units,omitempty"`
	ReferenceRange string  `json:"reference_range,omitempty"`
	Interpretation *string `json:"interpretation,omitempty"`
	IsCritical     bool    `json:"is_critical"`
	Comment        *string `json:"comment,omitempty"`
}

type VitalsResult struct {
	ObsGroupID int64      `json:"obs_group_id"`
	Comment    *string    `json:"comment,omitempty"`
	Vitals     []VitalObs `json:"vitals"`
}

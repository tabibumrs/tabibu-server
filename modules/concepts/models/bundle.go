package models

import "github.com/tabibumrs/tabibu-server/pkg/enums"

// Bundle types are the wire shape of the Concept Gateway's
// GET /hospitals/{id}/bundle response. Deliberately distinct from the
// domain models above: every cross-reference here is a plain name/uuid
// string, never a resolved integer FK — resolution happens in repo/seed.go
// at upsert time, not here. The same structs double as the request body
// shape for POST /concepts/seed/<table> ({"rows": [...]}), since both
// directions use identical JSON field names.
//
// concept_collections (a {concept_uuid, collection_id} join) is
// deliberately not declared on Bundle — Tabibu has no table for it and
// doesn't ingest it; encoding/json silently drops unrecognized JSON keys on
// unmarshal, so omitting the field is sufficient.

type BundleResponse struct {
	Bundle Bundle `json:"bundle"`
}

type Bundle struct {
	Concepts                []BundleConcept                `json:"concepts"`
	ConceptNames            []BundleConceptName             `json:"concept_names"`
	ConceptDescriptions     []BundleConceptDescription      `json:"concept_descriptions"`
	ConceptAnswers          []BundleConceptAnswer           `json:"concept_answers"`
	ConceptSets             []BundleConceptSet              `json:"concept_sets"`
	ConceptNumerics         []BundleConceptNumeric          `json:"concept_numerics"`
	ConceptReferenceSources []BundleConceptReferenceSource  `json:"concept_reference_sources"`
	ConceptReferenceTerms   []BundleConceptReferenceTerm    `json:"concept_reference_terms"`
	ConceptReferenceMaps    []BundleConceptReferenceMap     `json:"concept_reference_maps"`
	ConceptClasses          []BundleConceptClass            `json:"concept_classes"`
	ConceptDatatypes        []BundleConceptDatatype         `json:"concept_datatypes"`
	// Collections is pass-through only — forwarded verbatim into the
	// bundle-applied confirmation request, never persisted. See doc comment above.
	Collections   []BundleCollection `json:"collections"`
	GeneratedAt   string             `json:"generatedAt"`
	SchemaVersion string             `json:"schemaVersion"`
}

type BundleConceptClass struct {
	Name string `json:"name"`
}

type BundleConceptDatatype struct {
	Name string `json:"name"`
}

type BundleConcept struct {
	UUID         string  `json:"uuid"`
	ConceptClass string  `json:"concept_class"`
	Datatype     string  `json:"datatype"`
	IsSet        bool    `json:"is_set"`
	Version      string  `json:"version"`
	Retired      bool    `json:"retired"`
	RetireReason *string `json:"retire_reason"`
}

type BundleConceptName struct {
	ConceptUUID     string  `json:"concept_uuid"`
	Name            string  `json:"name"`
	Locale          string  `json:"locale"`
	LocalePreferred bool    `json:"locale_preferred"`
	NameType        *string `json:"name_type"`
	Voided          bool    `json:"voided"`
}

type BundleConceptDescription struct {
	ConceptUUID string `json:"concept_uuid"`
	Description string `json:"description"`
	Locale      string `json:"locale"`
	Voided      bool   `json:"voided"`
}

type BundleConceptAnswer struct {
	ConceptUUID       string `json:"concept_uuid"`
	AnswerConceptUUID string `json:"answer_concept_uuid"`
	SortWeight        int    `json:"sort_weight"`
}

type BundleConceptSet struct {
	SetConceptUUID    string `json:"set_concept_uuid"`
	MemberConceptUUID string `json:"member_concept_uuid"`
	SortWeight        int    `json:"sort_weight"`
}

type BundleConceptNumeric struct {
	ConceptUUID      string   `json:"concept_uuid"`
	HiAbsolute       *float64 `json:"hi_absolute"`
	HiCritical       *float64 `json:"hi_critical"`
	HiNormal         *float64 `json:"hi_normal"`
	LowNormal        *float64 `json:"low_normal"`
	LowCritical      *float64 `json:"low_critical"`
	LowAbsolute      *float64 `json:"low_absolute"`
	Units            *string  `json:"units"`
	AllowDecimal     bool     `json:"allow_decimal"`
	DisplayPrecision *int     `json:"display_precision"`
}

type BundleConceptReferenceSource struct {
	Name string `json:"name"`
}

type BundleConceptReferenceTerm struct {
	SourceName string  `json:"source_name"`
	Code       string  `json:"code"`
	Name       *string `json:"name"`
	Retired    bool    `json:"retired"`
}

type BundleConceptReferenceMap struct {
	ConceptUUID string               `json:"concept_uuid"`
	SourceName  string               `json:"source_name"`
	TermCode    string               `json:"term_code"`
	MapType     enums.ConceptMapType `json:"map_type"`
}

// BundleCollection is the top-level bundle.collections entry — literally
// just {id, version}. Carried in memory from fetch through to the
// bundle-applied confirmation POST; never written to a DB table.
type BundleCollection struct {
	ID      string `json:"id"`
	Version string `json:"version"`
}

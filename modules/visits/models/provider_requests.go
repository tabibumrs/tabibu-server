package models

import "github.com/tabibumrs/tabibu-server/pkg/listquery"

// ListEncounterRolesFilters mirrors ListEncounterTypesFilters — EncounterRole
// has the identical id/name/retired shape.
type ListEncounterRolesFilters struct {
	Query          string
	IncludeRetired bool
}

var EncounterRoleSortOptions = []listquery.SortOption{
	{Field: "name", Type: listquery.FieldTypeString, Label: "Role name"},
}

var ListEncounterRolesFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by name"},
	{Field: "include_retired", Type: listquery.FieldTypeBool, Label: "Include retired roles (excluded by default)"},
}

// AddEncounterProviderRequest is the POST /encounters/:id/providers body.
type AddEncounterProviderRequest struct {
	StaffID         string `json:"staff_id" pine:"required"`
	EncounterRoleID int    `json:"encounter_role_id" pine:"required"`
}

// EncounterProviderEntry is the response shape — EncounterRoleID resolved to
// a name (RoleName). StaffID is left unresolved to a display name here —
// that would need a cross-module dependency on admin/persons this module
// doesn't otherwise need; callers already holding a staff/user list can
// resolve it client-side.
type EncounterProviderEntry struct {
	ID              int64  `json:"id"`
	EncounterID     int64  `json:"encounter_id"`
	StaffID         string `json:"staff_id"`
	EncounterRoleID int    `json:"encounter_role_id"`
	RoleName        string `json:"role_name,omitempty"`
}

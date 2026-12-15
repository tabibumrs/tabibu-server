package repo

import (
	"github.com/tabibumrs/tabibu-server/modules/admin/models"
	personsrepo "github.com/tabibumrs/tabibu-server/modules/persons/repo"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// UserWithPerson is a cross-table projection: users joined with persons.
// Used for listing and getting users with their display names and email.
type UserWithPerson struct {
	models.User
	GivenName  string  `json:"given_name" gorm:"column:given_name"`
	FamilyName string  `json:"family_name" gorm:"column:family_name"`
	Email      *string `json:"email,omitempty" gorm:"column:email"`
	PhotoURL   *string `json:"photo_url,omitempty" gorm:"column:photo_url"`
}

// ListUsersFilters is ListUsers' filter set — kept next to the sibling
// ListUsersSortOptions/ListUsersFilterOptions declarations so a new
// Where(...) clause in listUsersQuery has an obvious local reminder to
// update them too.
type ListUsersFilters struct {
	Query          string
	RoleID         int
	IncludeRetired bool
	// PersonID narrows to the user (if any) linked to a specific person —
	// e.g. "is this person also a user account", from persons/[id]'s own
	// detail screen.
	PersonID string
}

var ListUsersSortOptions = []listquery.SortOption{
	{Field: "created_at", Type: listquery.FieldTypeDate, Label: "Account creation date"},
	{Field: "username", Type: listquery.FieldTypeString, Label: "Username"},
}

var ListUsersFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: listquery.FieldTypeString, Label: "Search by name, username, or email"},
	{Field: "role", Type: listquery.FieldTypeInt, Label: "Filter by role id"},
	{Field: "include_retired", Type: listquery.FieldTypeBool, Label: "Include retired users"},
	{Field: "person_id", Type: listquery.FieldTypeUUID, Label: "Filter by linked person id"},
}

// CreateUserWithPersonRequest holds all fields needed to create a person
// record and a linked user in a single atomic transaction.
type CreateUserWithPersonRequest struct {
	GivenName    string
	FamilyName   string
	Salutation   string
	Sex          enums.Sex
	Email        string
	PrimaryPhone string
	Username     string
	Password     string
	RoleID       int
	DepartmentID int64
}

// UpdateUserRequest carries a partial update — nil fields are left
// unchanged. Never includes PasswordHash; that stays ResetPassword's job
// alone, and never PersonID, which is an identity link, not an editable
// attribute. Person reuses modules/persons/repo's own request type — that
// module owns person-field editing, admin just forwards to it (see
// Repo.persons/SetPersons).
type UpdateUserRequest struct {
	Username     *string
	RoleID       *int
	DepartmentID *int64
	Specialty    *int
	Person       *personsrepo.UpdatePersonRequest
}

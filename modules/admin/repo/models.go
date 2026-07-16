package repo

import (
	"github.com/tabibumrs/tabibu-server/modules/admin/models"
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
}

// ListUsersFilters is ListUsers' filter set — kept next to the sibling
// ListUsersSortOptions/ListUsersFilterOptions declarations so a new
// Where(...) clause in listUsersQuery has an obvious local reminder to
// update them too.
type ListUsersFilters struct {
	Query  string
	RoleID int
}

var ListUsersSortOptions = []listquery.SortOption{
	{Field: "created_at", Label: "Account creation date"},
	{Field: "username", Label: "Username"},
}

var ListUsersFilterOptions = []listquery.FilterOption{
	{Field: "query", Type: "string", Label: "Search by name, username, or email"},
	{Field: "role", Type: "int", Label: "Filter by role id"},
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

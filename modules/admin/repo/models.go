package repo

import (
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/admin/models"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/enums"
)

// UserWithPerson is a cross-table projection: users joined with persons.
// Used for listing and getting users with their display names and email.
type UserWithPerson struct {
	models.User
	GivenName  string  `json:"given_name" gorm:"column:given_name"`
	FamilyName string  `json:"family_name" gorm:"column:family_name"`
	Email      *string `json:"email,omitempty" gorm:"column:email"`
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

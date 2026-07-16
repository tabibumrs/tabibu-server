package repo

import (
	"context"

	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/modules/admin/models"
	personModels "github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

// Repository is intentionally thin — every method here is a single DB
// operation. Policy decisions (privilege evaluation, super_admin bypass,
// restricted+grant composition) live in pkg/rbac, not here.
type Repository interface {
	Authenticate(ctx context.Context, username, password string) (models.User, personModels.Person, error)
	GetAccount(ctx context.Context, id string) (models.User, personModels.Person, error)
	CreateUser(ctx context.Context, claims auth.Claims, personID, username, password string, roleID int, departmentID int64) (models.User, error)
	GetUser(ctx context.Context, id string) (models.User, error)
	GetUserByEmail(ctx context.Context, email string) (models.User, error)
	GetUserByUsername(ctx context.Context, username string) (models.User, error)
	ListUsers(ctx context.Context, filters ListUsersFilters, p listquery.Params) (listquery.Page[UserWithPerson], error)
	CreateUserWithPerson(ctx context.Context, claims auth.Claims, req CreateUserWithPersonRequest) (models.User, error)
	ResetPassword(ctx context.Context, userID, currentPassword, newPassword string, bypass bool) error
	SetUserActive(ctx context.Context, userID string, active bool) error
	ResetLoginFailures(ctx context.Context, userID string) error

	CreateRole(ctx context.Context, name, group, description string) (models.Role, error)
	ListRoles(ctx context.Context, p listquery.Params) (listquery.Page[models.Role], error)
	GetRole(ctx context.Context, id int) (models.Role, error)

	GetRolePrivileges(ctx context.Context, roleID int) ([]string, error)
	ListAllPrivileges(ctx context.Context) ([]string, error)
	GrantPrivileges(ctx context.Context, roleID int, privileges []string) error
	RevokePrivileges(ctx context.Context, roleID int, privileges []string) error

	IsResourceRestricted(ctx context.Context, table, id string) (bool, error)
	HasResourceGrant(ctx context.Context, table, id, userID string) (bool, error)
	RestrictResource(ctx context.Context, table, id, restrictedBy string) error
	UnrestrictResource(ctx context.Context, table, id string) error
	GrantResourceAccess(ctx context.Context, table, id, userID, grantedBy string) error
	RevokeResourceAccess(ctx context.Context, table, id, userID string) error
}

var _ Repository = (*Repo)(nil)

type Repo struct {
	db *gorm.DB
}

func New(d *db.DB) *Repo {
	return &Repo{db: d.ORM}
}

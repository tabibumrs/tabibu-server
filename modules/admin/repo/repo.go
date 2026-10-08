package repo

import (
	"context"
	"time"

	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/modules/admin/models"
	personspkg "github.com/tabibumrs/tabibu-server/modules/persons"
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
	GetUser(ctx context.Context, filters GetUserFilters) (models.User, error)
	ListUsers(ctx context.Context, filters ListUsersFilters, p listquery.Params) (listquery.Page[UserWithPerson], error)
	CreateUserWithPerson(ctx context.Context, claims auth.Claims, req CreateUserWithPersonRequest) (models.User, error)
	ResetPassword(ctx context.Context, userID, currentPassword, newPassword string, bypass bool) error
	SetUserActive(ctx context.Context, userID string, active bool) error
	ResetLoginFailures(ctx context.Context, userID string) error
	UpdateUser(ctx context.Context, id string, req UpdateUserRequest) (models.User, personModels.Person, error)
	RetireUser(ctx context.Context, id, retiredBy, reason string) error
	UsernameExists(ctx context.Context, username, excludeUserID string) (bool, error)
	EmailExists(ctx context.Context, email, excludeUserID string) (bool, error)

	CreateRole(ctx context.Context, name, group, description string) (models.Role, error)
	ListRoles(ctx context.Context, p listquery.Params) (listquery.Page[models.Role], error)
	GetRole(ctx context.Context, id int) (models.Role, error)
	UpdateRole(ctx context.Context, id int, req UpdateRoleRequest) (models.Role, error)
	RetireRole(ctx context.Context, id int, retiredBy, reason string) error
	RoleNameExists(ctx context.Context, name string, excludeRoleID int) (bool, error)

	HasRolePrivilege(ctx context.Context, roleID int, priv string) (bool, error)
	ListRolePrivileges(ctx context.Context, roleID int) ([]string, error)
	ListAllPrivileges(ctx context.Context) ([]string, error)
	GrantPrivileges(ctx context.Context, roleID int, privileges []string) error
	RevokePrivileges(ctx context.Context, roleID int, privileges []string) error

	ListDepartments(ctx context.Context, filters ListDepartmentsFilters, p listquery.Params) (listquery.Page[models.Department], error)
	GetDepartment(ctx context.Context, id int64) (models.Department, error)
	CreateDepartment(ctx context.Context, claims auth.Claims, req CreateDepartmentRequest) (models.Department, error)
	UpdateDepartment(ctx context.Context, id int64, req UpdateDepartmentRequest) (models.Department, error)
	RetireDepartment(ctx context.Context, id int64) error

	GetInstallation(ctx context.Context) (models.Installation, error)
	UpdateInstallation(ctx context.Context, req UpdateInstallationRequest) (models.Installation, error)

	IsResourceRestricted(ctx context.Context, table, id string) (bool, error)
	HasResourceGrant(ctx context.Context, table, id, userID string) (bool, error)
	RestrictResource(ctx context.Context, table, id, restrictedBy string) error
	UnrestrictResource(ctx context.Context, table, id string) error
	GrantResourceAccess(ctx context.Context, table, id, userID, grantedBy string) error
	RevokeResourceAccess(ctx context.Context, table, id, userID string) error

	CreateBackupRecord(ctx context.Context, rec models.BackupRecord) (models.BackupRecord, error)
	ListOldBackupRecords(ctx context.Context, kind string, olderThan time.Time) ([]models.BackupRecord, error)
	DeleteBackupRecord(ctx context.Context, id int64) error
}

var _ Repository = (*Repo)(nil)

type Repo struct {
	db      *gorm.DB
	persons personspkg.Service
}

func New(d *db.DB, persons personspkg.Service) *Repo {
	return &Repo{db: d.ORM, persons: persons}
}

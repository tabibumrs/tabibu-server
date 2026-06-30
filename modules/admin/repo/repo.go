package repo

import (
	"context"

	"github.com/Nexus-Labs-254/Tabibu-Server/db"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/admin/models"
	"gorm.io/gorm"
)

// Repository is intentionally thin — every method here is a single DB
// operation. Policy decisions (privilege evaluation, super_admin bypass,
// restricted+grant composition) live in pkg/rbac, not here.
type Repository interface {
	Authenticate(ctx context.Context, username, password string) (models.User, string, error)
	CreateUser(ctx context.Context, personID, username, password string, roleID int, departmentID int64) (models.User, error)

	GetRolePrivileges(ctx context.Context, roleID int) ([]string, error)
	GrantPrivilege(ctx context.Context, roleID int, privilege string) error
	RevokePrivilege(ctx context.Context, roleID int, privilege string) error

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

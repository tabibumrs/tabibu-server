package repo

import (
	"context"
	"encoding/json"

	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/modules/extensions/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

// Repository is the single source of truth for all extension DB operations.
type Repository interface {
	ListExtensions(ctx context.Context, filters models.ListFilters, p listquery.Params) (listquery.Page[models.Extension], error)
	GetExtension(ctx context.Context, name string) (models.Extension, error)
	CreateExtension(ctx context.Context, ext models.Extension) (models.Extension, error)
	RegisterIfAbsent(ctx context.Context, ext models.Extension) (models.Extension, bool, error)
	UpdateExtensionConfig(ctx context.Context, name string, config json.RawMessage) error
	SetExtensionEnabled(ctx context.Context, name string, enabled bool) error
	SetExtensionStatus(ctx context.Context, name string, status string) error
	UpdateExtensionVersion(ctx context.Context, name, version string) error
	DeleteExtension(ctx context.Context, name string) error
}

// Repo is the concrete GORM implementation of Repository.
type Repo struct{ db *gorm.DB }

var _ Repository = (*Repo)(nil)

func New(d *db.DB) *Repo { return &Repo{db: d.ORM} }

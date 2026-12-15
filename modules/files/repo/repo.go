package repo

import (
	"context"
	"errors"
	"io"

	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/modules/files/models"
	"github.com/tabibumrs/tabibu-server/modules/files/registry"
	"github.com/tabibumrs/tabibu-server/pkg/storage"
	"gorm.io/gorm"
)

type Repository interface {
	// ListFiles returns a resource's live files, primary first within each
	// kind. kind "" means every kind.
	ListFiles(ctx context.Context, table, resourceID, kind string) ([]models.File, error)
	// ListFilesFor bulk-loads files for many resources of one table — what a
	// list endpoint's ?include=images uses. primaryOnly keeps at most one
	// per resource (its primary, else its first). Keyed by resource id.
	ListFilesFor(ctx context.Context, table string, ids []string, kind string, primaryOnly bool) (map[string][]models.File, error)
	GetFile(ctx context.Context, id string) (models.File, error)
	ResourceExists(ctx context.Context, table, id string) (bool, error)
	// UploadFile stores the bytes in the ObjectStore and records the row.
	// A Single upload voids the resource's previous file of that kind and
	// runs the resource's OnSingleSet hook in the same transaction; the
	// first live file of a kind becomes its primary.
	UploadFile(ctx context.Context, f models.NewFile) (models.File, error)
	UpdateFile(ctx context.Context, id string, req models.UpdateFileRequest) (models.File, error)
	// DeleteFile voids the row, promotes the next file of its kind if it was
	// primary, clears a single kind's hook mirror, and removes the object.
	DeleteFile(ctx context.Context, id string) error
	OpenFile(ctx context.Context, f models.File) (io.ReadCloser, error)
}

// ErrFileNotFound is returned when the target file doesn't exist or is
// voided — the handler maps it to apierr.CodeFileNotFound.
var ErrFileNotFound = errors.New("files: file not found")

type Repo struct {
	db    *gorm.DB
	store storage.ObjectStore
}

var _ Repository = (*Repo)(nil)

func New(database *db.DB, store storage.ObjectStore) *Repo {
	return &Repo{db: database.ORM, store: store}
}

const listOrder = "is_primary DESC, display_order ASC, created_at ASC"

// fill sets the derived fields every returned File carries.
func fill(f *models.File) {
	f.URL = registry.ContentURL(f.ID)
	f.IsImage = registry.IsImage(f.ContentType)
}

func sameKind(tx *gorm.DB, table, resourceID, kind string) *gorm.DB {
	return tx.Model(&models.File{}).Where(
		"resource_table = ? AND resource_id = ? AND kind = ? AND NOT voided",
		table, resourceID, kind,
	)
}

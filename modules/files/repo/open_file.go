package repo

import (
	"context"
	"io"

	"github.com/tabibumrs/tabibu-server/modules/files/models"
)

func (r *Repo) OpenFile(ctx context.Context, f models.File) (io.ReadCloser, error) {
	return r.store.Get(ctx, f.ObjectKey)
}

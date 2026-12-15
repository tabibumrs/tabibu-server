package handlers

import (
	"slices"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/files"
	"github.com/tabibumrs/tabibu-server/modules/inventory/messaging"
	"github.com/tabibumrs/tabibu-server/modules/inventory/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

type Handler struct {
	apierr.Responder
	repo      repo.Repository
	messaging *messaging.Manager
	files     files.Service
}

func New(r repo.Repository, msg *messaging.Manager, f files.Service) *Handler {
	return &Handler{repo: r, messaging: msg, files: f}
}

// catalogIncludes are the ?include= names every catalog list supports.
var catalogIncludes = []listquery.IncludeOption{
	{Name: "images", Label: "Each record's primary photo"},
}

// includeImages resolves ?include=images for one list page: each record's
// primary gallery photo, keyed by id under page.Included["images"]. table is
// the files registry name the records were registered under.
func includeImages[T any](h *Handler, c *pine.Ctx, page *listquery.Page[T], table string, id func(T) string) error {
	page.Options.Includes = catalogIncludes
	if h.files == nil || len(page.Data) == 0 || !slices.Contains(listquery.ParseIncludes(c), "images") {
		return nil
	}
	ids := make([]string, len(page.Data))
	for i, row := range page.Data {
		ids[i] = id(row)
	}
	byID, err := h.files.ListFilesFor(c.Context(), table, ids, "gallery", true)
	if err != nil {
		return err
	}
	vals := make(map[string]any, len(byID))
	for rid, f := range byID {
		vals[rid] = f[0]
	}
	if page.Included == nil {
		page.Included = map[string]map[string]any{}
	}
	page.Included["images"] = vals
	return nil
}

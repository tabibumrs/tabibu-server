package handlers

import (
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/files/registry"
	"github.com/tabibumrs/tabibu-server/modules/files/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// ListResources handles GET /files/resources — which tables accept which
// kinds, so a client knows what it may upload where.
func (h *Handler) ListResources(c *pine.Ctx) error {
	return c.JSON(listquery.NewData(registry.Registered()))
}

// ListFiles handles GET /files?resource_table=&resource_id=&kind=.
func (h *Handler) ListFiles(c *pine.Ctx) error {
	table, id := c.Query("resource_table"), c.Query("resource_id")
	if table == "" || id == "" {
		return h.Error(c, apierr.CodeFileResourceRequired)
	}
	if _, ok := h.authorize(c, table, read); !ok {
		return nil
	}
	files, err := h.repo.ListFiles(c.Context(), table, id, c.Query("kind"))
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(listquery.NewData(files))
}

// GetFile handles GET /files/:id — the metadata.
func (h *Handler) GetFile(c *pine.Ctx) error {
	f, err := h.repo.GetFile(c.Context(), c.Params("id"))
	if errors.Is(err, repo.ErrFileNotFound) {
		return h.Error(c, apierr.CodeFileNotFound)
	}
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	if _, ok := h.authorize(c, f.ResourceTable, read); !ok {
		return nil
	}
	return c.JSON(listquery.NewData(f))
}

// GetFileContent handles GET /files/:id/content — streams the bytes. The
// URL is stable (it's what persons.photo_url points at), so the response is
// cacheable privately: a replaced avatar gets a new file id, not new bytes.
func (h *Handler) GetFileContent(c *pine.Ctx) error {
	f, err := h.repo.GetFile(c.Context(), c.Params("id"))
	if errors.Is(err, repo.ErrFileNotFound) {
		return h.Error(c, apierr.CodeFileNotFound)
	}
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	if _, ok := h.authorize(c, f.ResourceTable, read); !ok {
		return nil
	}
	rc, err := h.repo.OpenFile(c.Context(), f)
	if err != nil {
		return h.Error(c, apierr.CodeFileNotFound, err)
	}
	defer rc.Close()

	header := c.Response.Header()
	header.Set("Content-Type", f.ContentType)
	header.Set("Cache-Control", "private, max-age=31536000, immutable")
	disposition := "inline"
	if f.FileName != nil {
		disposition += "; filename=" + strconv.Quote(*f.FileName)
	}
	header.Set("Content-Disposition", disposition)
	// Local storage hands back the file itself — let ServeContent do ranges.
	if file, ok := rc.(*os.File); ok {
		return c.StreamFile(file.Name())
	}
	w := c.Response.Unwrap()
	w.WriteHeader(http.StatusOK)
	_, err = io.Copy(w, rc)
	return err
}

package handlers

import (
	"bytes"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/files/models"
	"github.com/tabibumrs/tabibu-server/modules/files/registry"
	"github.com/tabibumrs/tabibu-server/modules/files/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// UploadFile handles POST /files (multipart). Validation happens here, at the
// handler boundary: the resource and kind against the registry, the bytes'
// sniffed type against the kind's Accept. The repo only persists.
func (h *Handler) UploadFile(c *pine.Ctx) error {
	table := c.MultipartFormValue("resource_table")
	id := c.MultipartFormValue("resource_id")
	if table == "" || id == "" {
		return h.Error(c, apierr.CodeFileResourceRequired)
	}
	res, ok := h.authorize(c, table, write)
	if !ok {
		return nil
	}
	kind := c.MultipartFormValue("kind")
	if kind == "" {
		kind = res.DefaultKind()
	}
	spec, ok := res.Kinds[kind]
	if !ok {
		return h.Error(c, apierr.CodeFileKindNotAllowed)
	}

	file, header, err := c.FormFile("file")
	if err != nil {
		return h.Error(c, apierr.CodeFileRequired)
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	contentType, ext, ok := registry.ResolveType(data, header.Header.Get("Content-Type"), spec.Accept)
	if !ok {
		return h.Error(c, apierr.CodeFileTypeUnsupported)
	}

	exists, err := h.repo.ResourceExists(c.Context(), table, id)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	if !exists {
		return h.Error(c, apierr.CodeFileResourceNotFound)
	}

	in := models.NewFile{
		ResourceTable: table,
		ResourceID:    id,
		Kind:          kind,
		Single:        spec.Cardinality == registry.One,
		FileName:      header.Filename,
		Caption:       c.MultipartFormValue("caption"),
		IsPrimary:     c.MultipartFormValue("is_primary") == "true",
		ContentType:   contentType,
		Ext:           ext,
		Data:          data,
	}
	if claims, ok := middlewares.CurrentUser(c); ok && !claims.IsExtension() {
		in.UploadedBy = claims.UserID
	}
	if registry.IsImage(contentType) {
		if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
			w, hgt := cfg.Width, cfg.Height
			in.Width, in.Height = &w, &hgt
		}
	}

	f, err := h.repo.UploadFile(c.Context(), in)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(listquery.NewData(f))
}

// UpdateFile handles PUT /files/:id — caption, file name, order, primary.
func (h *Handler) UpdateFile(c *pine.Ctx) error {
	id := c.Params("id")
	f, err := h.repo.GetFile(c.Context(), id)
	if errors.Is(err, repo.ErrFileNotFound) {
		return h.Error(c, apierr.CodeFileNotFound)
	}
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	if _, ok := h.authorize(c, f.ResourceTable, write); !ok {
		return nil
	}
	var req models.UpdateFileRequest
	if err := c.BindJSON(&req); err != nil {
		return h.Error(c, apierr.CodeInvalidJSONBody)
	}
	updated, err := h.repo.UpdateFile(c.Context(), id, req)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(listquery.NewData(updated))
}

// DeleteFile handles DELETE /files/:id.
func (h *Handler) DeleteFile(c *pine.Ctx) error {
	id := c.Params("id")
	f, err := h.repo.GetFile(c.Context(), id)
	if errors.Is(err, repo.ErrFileNotFound) {
		return h.Error(c, apierr.CodeFileNotFound)
	}
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	if _, ok := h.authorize(c, f.ResourceTable, write); !ok {
		return nil
	}
	if err := h.repo.DeleteFile(c.Context(), id); err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}

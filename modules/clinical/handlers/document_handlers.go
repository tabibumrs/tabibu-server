package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/clinical/models"
	"github.com/tabibumrs/tabibu-server/modules/clinical/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// CreateClinicalDocument handles POST /patients/:id/documents.
func (h *Handler) CreateClinicalDocument(c *pine.Ctx) error {
	patientID := c.Params("id")
	if patientID == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(models.CreateClinicalDocumentRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.ConceptTypeUUID == "" {
		return h.Error(c, apierr.CodeDocumentConceptTypeRequired)
	}
	if req.Body == "" {
		return h.Error(c, apierr.CodeDocumentBodyRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	entry, err := h.repo.CreateClinicalDocument(c.Context(), claims, patientID, *req)
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrConceptNotFound):
			return h.Error(c, apierr.CodeConceptNotFound)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}
	return c.Status(http.StatusCreated).JSON(entry)
}

// GetClinicalDocument handles GET /documents/:id.
func (h *Handler) GetClinicalDocument(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}

	entry, err := h.repo.GetClinicalDocument(c.Context(), id)
	if err != nil {
		if errors.Is(err, repo.ErrDocumentNotFound) {
			return h.Error(c, apierr.CodeDocumentNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(listquery.NewData(entry))
}

// ListClinicalDocuments handles GET /patients/:id/documents.
func (h *Handler) ListClinicalDocuments(c *pine.Ctx) error {
	patientID := c.Params("id")
	if patientID == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	p, err := listquery.ParseParams(c, []string{"created_at"}, "created_at", listquery.OrderDesc)
	if err != nil {
		return err
	}
	page, err := h.repo.ListClinicalDocuments(c.Context(), patientID, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

// UpdateClinicalDocument handles PUT /documents/:id.
func (h *Handler) UpdateClinicalDocument(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(models.UpdateClinicalDocumentRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	entry, err := h.repo.UpdateClinicalDocument(c.Context(), id, *req)
	if err != nil {
		if errors.Is(err, repo.ErrDocumentNotFound) {
			return h.Error(c, apierr.CodeDocumentNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(listquery.NewData(entry))
}

// VoidClinicalDocument handles DELETE /documents/:id.
func (h *Handler) VoidClinicalDocument(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	claims, ok := middlewares.CurrentUser(c)
	if !ok {
		return h.Error(c, apierr.CodeUnauthenticated)
	}
	reason := c.Query("reason")

	if err := h.repo.VoidClinicalDocument(c.Context(), id, claims.UserID, reason); err != nil {
		if errors.Is(err, repo.ErrDocumentNotFound) {
			return h.Error(c, apierr.CodeDocumentNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}

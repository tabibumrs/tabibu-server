package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/patients/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

type createIdentifierRequest struct {
	IdentifierType string `json:"identifier_type"`
	Identifier     string `json:"identifier"`
	Preferred      bool   `json:"preferred"`
}

// CreateIdentifier handles POST /patients/:id/identifiers — journey §1b ID
// number (National ID / Passport / Birth Certificate).
func (h *Handler) CreateIdentifier(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(createIdentifierRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.IdentifierType == "" || req.Identifier == "" {
		return h.Error(c, apierr.CodeIdentifierFieldsRequired)
	}

	created, err := h.repo.CreatePatientIdentifier(c.Context(), id, req.IdentifierType, req.Identifier, req.Preferred)
	if err != nil {
		if errors.Is(err, repo.ErrUnknownIdentifierType) {
			return apierr.Respond(c, http.StatusBadRequest, string(apierr.CodeInvalidRequest), err.Error())
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(created)
}

func (h *Handler) ListIdentifiers(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	p, err := listquery.ParseParams(c, []string{"id"}, "id", listquery.OrderAsc)
	if err != nil {
		return err
	}
	page, err := h.repo.ListPatientIdentifiers(c.Context(), id, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

// VoidIdentifier handles DELETE /patients/:id/identifiers/:identifierId.
func (h *Handler) VoidIdentifier(c *pine.Ctx) error {
	identifierID, err := strconv.ParseInt(c.Params("identifierId"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if err := h.repo.VoidPatientIdentifier(c.Context(), identifierID); err != nil {
		if errors.Is(err, repo.ErrIdentifierNotFound) {
			return h.Error(c, apierr.CodeIdentifierNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}

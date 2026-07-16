package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/persons/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

type createAttributeRequest struct {
	AttributeType string `json:"attribute_type"`
	Value         string `json:"value"`
}

// CreateAttribute handles POST /persons/:id/attributes — a generic EAV
// route (e.g. {"attribute_type": "preferred_language", "value": "sw"}), not
// language-specific, so any future attribute type reuses it for free.
func (h *Handler) CreateAttribute(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if _, err := h.repo.GetPerson(c.Context(), id); err != nil {
		return h.Error(c, apierr.CodePersonNotFound)
	}

	req := new(createAttributeRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.AttributeType == "" || req.Value == "" {
		return h.Error(c, apierr.CodeAttributeTypeAndValueRequired)
	}

	attr, err := h.repo.CreatePersonAttribute(c.Context(), id, req.AttributeType, req.Value)
	if err != nil {
		if errors.Is(err, repo.ErrUnknownAttributeType) {
			return apierr.Respond(c, http.StatusBadRequest, string(apierr.CodeInvalidRequest), err.Error())
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(attr)
}

func (h *Handler) ListAttributes(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	p, err := listquery.ParseParams(c, []string{"id"}, "id", listquery.OrderAsc)
	if err != nil {
		return err
	}
	page, err := h.repo.ListPersonAttributes(c.Context(), id, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

// VoidAttribute handles DELETE /persons/:id/attributes/:attributeId.
func (h *Handler) VoidAttribute(c *pine.Ctx) error {
	attributeID, err := strconv.ParseInt(c.Params("attributeId"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if err := h.repo.VoidPersonAttribute(c.Context(), attributeID); err != nil {
		if errors.Is(err, repo.ErrAttributeNotFound) {
			return h.Error(c, apierr.CodeAttributeNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}

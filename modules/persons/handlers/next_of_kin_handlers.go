package handlers

import (
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

// CreateNextOfKin handles POST /persons/:id/next-of-kin — one call creates
// both the kin's own Person row and a Relationship linking them, per the
// journey doc treating "next of kin: name+phone" as one form section.
func (h *Handler) CreateNextOfKin(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if _, err := h.repo.GetPerson(c.Context(), id); err != nil {
		return h.Error(c, apierr.CodePersonNotFound)
	}

	req := new(models.NextOfKinRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.GivenName == "" || req.FamilyName == "" || req.Phone == "" {
		return h.Error(c, apierr.CodeNextOfKinFieldsRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	result, err := h.repo.CreateNextOfKin(c.Context(), claims, id, *req)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(result)
}

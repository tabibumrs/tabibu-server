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

// RecordAllergy handles POST /patients/:id/allergies.
func (h *Handler) RecordAllergy(c *pine.Ctx) error {
	patientID := c.Params("id")
	if patientID == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(models.RecordAllergyRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if (req.AllergenConceptUUID == nil || *req.AllergenConceptUUID == "") &&
		(req.AllergenNonCoded == nil || *req.AllergenNonCoded == "") {
		return h.Error(c, apierr.CodeAllergenRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	entry, err := h.repo.RecordAllergy(c.Context(), claims, patientID, *req)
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

// ListAllergies handles GET /patients/:id/allergies.
func (h *Handler) ListAllergies(c *pine.Ctx) error {
	patientID := c.Params("id")
	if patientID == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	p, err := listquery.ParseParams(c, []string{"created_at"}, "created_at", listquery.OrderDesc)
	if err != nil {
		return err
	}
	page, err := h.repo.ListAllergies(c.Context(), patientID, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

// UpdateAllergy handles PUT /allergies/:id.
func (h *Handler) UpdateAllergy(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(models.UpdateAllergyRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	entry, err := h.repo.UpdateAllergy(c.Context(), id, *req)
	if err != nil {
		if errors.Is(err, repo.ErrAllergyNotFound) {
			return h.Error(c, apierr.CodeAllergyNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(listquery.NewData(entry))
}

// VoidAllergy handles DELETE /allergies/:id.
func (h *Handler) VoidAllergy(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	claims, ok := middlewares.CurrentUser(c)
	if !ok {
		return h.Error(c, apierr.CodeUnauthenticated)
	}
	reason := c.Query("reason")

	if err := h.repo.VoidAllergy(c.Context(), id, claims.UserID, reason); err != nil {
		if errors.Is(err, repo.ErrAllergyNotFound) {
			return h.Error(c, apierr.CodeAllergyNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}

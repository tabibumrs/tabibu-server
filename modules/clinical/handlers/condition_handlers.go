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

// RecordCondition handles POST /patients/:id/conditions.
func (h *Handler) RecordCondition(c *pine.Ctx) error {
	patientID := c.Params("id")
	if patientID == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(models.CreatePatientConditionRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if (req.ConditionConceptUUID == nil || *req.ConditionConceptUUID == "") &&
		(req.ConditionNonCoded == nil || *req.ConditionNonCoded == "") {
		return h.Error(c, apierr.CodeConditionConceptRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	entry, err := h.repo.CreatePatientCondition(c.Context(), claims, patientID, *req)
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

// ListPatientConditions handles GET /patients/:id/conditions.
func (h *Handler) ListPatientConditions(c *pine.Ctx) error {
	patientID := c.Params("id")
	if patientID == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	p, err := listquery.ParseParams(c, []string{"onset_date", "created_at"}, "created_at", listquery.OrderDesc)
	if err != nil {
		return err
	}
	page, err := h.repo.ListPatientConditions(c.Context(), patientID, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

// UpdatePatientCondition handles PUT /conditions/:id.
func (h *Handler) UpdatePatientCondition(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(models.UpdatePatientConditionRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	entry, err := h.repo.UpdatePatientCondition(c.Context(), id, *req)
	if err != nil {
		if errors.Is(err, repo.ErrConditionNotFound) {
			return h.Error(c, apierr.CodeConditionNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(listquery.NewData(entry))
}

// VoidPatientCondition handles DELETE /conditions/:id.
func (h *Handler) VoidPatientCondition(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}

	if err := h.repo.VoidPatientCondition(c.Context(), id); err != nil {
		if errors.Is(err, repo.ErrConditionNotFound) {
			return h.Error(c, apierr.CodeConditionNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}

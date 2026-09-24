package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/modules/visits/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

// CreateEncounterDiagnosis handles POST /encounters/:id/diagnoses.
func (h *Handler) CreateEncounterDiagnosis(c *pine.Ctx) error {
	encounterID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(models.CreateEncounterDiagnosisRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if (req.DiagnosisConceptUUID == nil || *req.DiagnosisConceptUUID == "") &&
		(req.DiagnosisNonCoded == nil || *req.DiagnosisNonCoded == "") {
		return h.Error(c, apierr.CodeDiagnosisConceptRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	entry, err := h.repo.CreateEncounterDiagnosis(c.Context(), claims, encounterID, *req)
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrEncounterNotFound):
			return h.Error(c, apierr.CodeEncounterNotFound)
		case errors.Is(err, repo.ErrConceptNotFound):
			return h.Error(c, apierr.CodeConceptNotFound)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}
	return c.Status(http.StatusCreated).JSON(entry)
}

// ListEncounterDiagnoses handles GET /encounters/:id/diagnoses.
func (h *Handler) ListEncounterDiagnoses(c *pine.Ctx) error {
	encounterID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	entries, err := h.repo.ListEncounterDiagnoses(c.Context(), encounterID)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(entries)
}

// VoidEncounterDiagnosis handles DELETE /diagnoses/:id.
func (h *Handler) VoidEncounterDiagnosis(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if err := h.repo.VoidEncounterDiagnosis(c.Context(), id); err != nil {
		if errors.Is(err, repo.ErrDiagnosisNotFound) {
			return h.Error(c, apierr.CodeDiagnosisNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}

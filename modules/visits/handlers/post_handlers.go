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

func (h *Handler) CreateVisit(c *pine.Ctx) error {
	req := new(models.CreateVisitRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.PatientID == "" {
		return h.Error(c, apierr.CodePatientIDRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	visit, err := h.repo.CreateVisit(c.Context(), claims, *req)
	if err != nil {
		if errors.Is(err, repo.ErrPatientNotFound) {
			return h.Error(c, apierr.CodePatientNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(visit)
}

func (h *Handler) CreateEncounter(c *pine.Ctx) error {
	visitID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(models.CreateEncounterRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	claims, _ := middlewares.CurrentUser(c)
	enc, err := h.repo.CreateEncounter(c.Context(), claims, visitID, *req)
	if err != nil {
		if errors.Is(err, repo.ErrVisitNotFound) {
			return h.Error(c, apierr.CodeVisitNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(enc)
}

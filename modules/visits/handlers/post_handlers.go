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
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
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
		switch {
		case errors.Is(err, repo.ErrPatientNotFound):
			return h.Error(c, apierr.CodePatientNotFound)
		case errors.Is(err, repo.ErrVisitTypeNotFound):
			return h.Error(c, apierr.CodeVisitTypeNotFound)
		case errors.Is(err, repo.ErrPatientHasActiveVisit):
			return h.Error(c, apierr.CodePatientHasActiveVisit)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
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

type createEncounterTypeRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// CreateEncounterType handles POST /encounters/types — lets a hospital
// declare a new encounter type (e.g. "Doctor Consultation", "Discharge")
// with zero other backend changes; CreateEncounter already resolves
// encounter_type_id against this catalog dynamically.
func (h *Handler) CreateEncounterType(c *pine.Ctx) error {
	req := new(createEncounterTypeRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.Name == "" {
		return h.Error(c, apierr.CodeNameRequired)
	}

	encType, err := h.repo.CreateEncounterType(c.Context(), req.Name, req.Description)
	if err != nil {
		if errors.Is(err, repo.ErrEncounterTypeNameTaken) {
			return h.Error(c, apierr.CodeEncounterTypeNameTaken)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(encType)
}

type updateEncounterTypeRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

// UpdateEncounterType handles PUT /encounters/types/:id.
func (h *Handler) UpdateEncounterType(c *pine.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	req := new(updateEncounterTypeRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	encType, err := h.repo.UpdateEncounterType(c.Context(), id, models.UpdateEncounterTypeRequest{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrEncounterTypeNotFound):
			return h.Error(c, apierr.CodeEncounterTypeNotFound)
		case errors.Is(err, repo.ErrEncounterTypeNameTaken):
			return h.Error(c, apierr.CodeEncounterTypeNameTaken)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}
	return c.JSON(listquery.NewData(encType))
}

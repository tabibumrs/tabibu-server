package handlers

import (
	"errors"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/modules/visits/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

type updateVisitRequest struct {
	VisitTypeID  *int    `json:"visit_type_id"`
	DepartmentID *int64  `json:"department_id"`
	PaymentType  *string `json:"payment_type"`
	Status       *string `json:"status"`
}

// UpdateVisit handles PUT /visits/:id.
func (h *Handler) UpdateVisit(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(updateVisitRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	updateReq := models.UpdateVisitRequest{
		VisitTypeID:  req.VisitTypeID,
		DepartmentID: req.DepartmentID,
	}
	if req.PaymentType != nil {
		pt := enums.PaymentType(*req.PaymentType)
		updateReq.PaymentType = &pt
	}
	if req.Status != nil {
		st := enums.VisitStatus(*req.Status)
		updateReq.Status = &st
	}

	visit, err := h.repo.UpdateVisit(c.Context(), id, updateReq)
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrVisitTypeNotFound):
			return h.Error(c, apierr.CodeVisitTypeNotFound)
		case errors.Is(err, repo.ErrVisitNotFound):
			return h.Error(c, apierr.CodeVisitNotFound)
		case errors.Is(err, repo.ErrVisitNotActive):
			return h.Error(c, apierr.CodeVisitNotActive)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}
	return c.JSON(listquery.NewData(visit))
}

type updateEncounterRequest struct {
	EncounterTypeID *int    `json:"encounter_type_id"`
	DepartmentID    *int64  `json:"department_id"`
	StationID       *int64  `json:"station_id"`
	ChiefComplaint  *string `json:"chief_complaint"`
	Summary         *string `json:"summary"`
}

// UpdateEncounter handles PUT /encounters/:id.
func (h *Handler) UpdateEncounter(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(updateEncounterRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	enc, err := h.repo.UpdateEncounter(c.Context(), id, models.UpdateEncounterRequest{
		EncounterTypeID: req.EncounterTypeID,
		DepartmentID:    req.DepartmentID,
		StationID:       req.StationID,
		ChiefComplaint:  req.ChiefComplaint,
		Summary:         req.Summary,
	})
	if err != nil {
		if errors.Is(err, repo.ErrEncounterNotFound) {
			return h.Error(c, apierr.CodeEncounterNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(listquery.NewData(enc))
}

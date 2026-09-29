package handlers

import (
	"errors"
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/orders/models"
	"github.com/tabibumrs/tabibu-server/modules/orders/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

func (h *Handler) CreateOrder(c *pine.Ctx) error {
	req := new(models.CreateOrderRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.PatientID == "" {
		return h.Error(c, apierr.CodePatientIDRequired)
	}
	if req.EncounterID == 0 {
		return h.Error(c, apierr.CodeEncounterIDRequired)
	}
	if req.DepartmentID == 0 {
		return h.Error(c, apierr.CodeDepartmentIDRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	order, err := h.repo.CreateOrder(c.Context(), claims, *req)
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrPatientNotFound):
			return h.Error(c, apierr.CodePatientNotFound)
		case errors.Is(err, repo.ErrEncounterNotFound):
			return h.Error(c, apierr.CodeEncounterNotFound)
		case errors.Is(err, repo.ErrOrderableNotFound):
			return h.Error(c, apierr.CodeOrderableNotFound)
		case errors.Is(err, repo.ErrDrugNotFound):
			return h.Error(c, apierr.CodeDrugNotFound)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}
	if err := h.messaging.PublishOrderCreated(c.Context(), order); err != nil {
		logger.Error("orders: failed to publish order created: " + err.Error())
	}
	return c.Status(http.StatusCreated).JSON(order)
}

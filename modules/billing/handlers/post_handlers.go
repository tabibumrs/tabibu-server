package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/billing/models"
	"github.com/tabibumrs/tabibu-server/modules/billing/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

func (h *Handler) GenerateBill(c *pine.Ctx) error {
	req := new(models.GenerateBillRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.VisitID == 0 {
		return h.Error(c, apierr.CodeVisitIDRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	bill, err := h.repo.GenerateBill(c.Context(), claims, *req)
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrVisitNotFound):
			return h.Error(c, apierr.CodeVisitNotFound)
		case errors.Is(err, repo.ErrBillAlreadyExists):
			return h.Error(c, apierr.CodeBillAlreadyExists)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}
	return c.Status(http.StatusCreated).JSON(bill)
}

func (h *Handler) RecordPayment(c *pine.Ctx) error {
	billID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	req := new(models.CreatePaymentRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.Provider == "" {
		return h.Error(c, apierr.CodeProviderRequired)
	}
	if req.Amount <= 0 {
		return h.Error(c, apierr.CodeAmountRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	resp, err := h.repo.RecordPayment(c.Context(), claims, billID, *req)
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrBillNotFound):
			return h.Error(c, apierr.CodeBillNotFound)
		case errors.Is(err, repo.ErrProviderNotSupported):
			return h.Error(c, apierr.CodeProviderNotSupported)
		case errors.Is(err, repo.ErrOverpayment):
			return h.Error(c, apierr.CodeOverpayment)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}

	if err := h.messaging.PublishPaymentInitiated(c.Context(), resp.Transaction); err != nil {
		logger.Error("billing: failed to publish payment initiated: " + err.Error())
	}
	if resp.Payment != nil {
		if err := h.messaging.PublishPaymentSettled(c.Context(), *resp.Payment); err != nil {
			logger.Error("billing: failed to publish payment settled: " + err.Error())
		}
		return c.Status(http.StatusCreated).JSON(resp)
	}
	// Left pending — no completion consumer exists yet this phase; a 202
	// tells the caller "accepted, not yet settled" honestly rather than
	// implying either success or failure.
	return c.Status(http.StatusAccepted).JSON(resp)
}

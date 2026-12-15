package handlers

import (
	"errors"
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/inventory/models"
	"github.com/tabibumrs/tabibu-server/modules/inventory/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

func (h *Handler) CreateInventoryItem(c *pine.Ctx) error {
	req := new(models.CreateInventoryItemRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.ItemName == "" || req.ItemCode == "" {
		return h.Error(c, apierr.CodeItemNameAndCodeRequired)
	}
	if req.DepartmentID == 0 {
		return h.Error(c, apierr.CodeDepartmentIDRequired)
	}
	if req.ReorderLevel <= 0 {
		return h.Error(c, apierr.CodeReorderLevelRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	item, err := h.repo.CreateInventoryItem(c.Context(), claims, *req)
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrDuplicateItemCode):
			return h.Error(c, apierr.CodeDuplicateItemCode)
		case errors.Is(err, repo.ErrDrugOrDrugIDRequired):
			return h.Error(c, apierr.CodeDrugOrDrugIDRequired)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}
	return c.Status(http.StatusCreated).JSON(item)
}

func (h *Handler) CreateDrug(c *pine.Ctx) error {
	req := new(models.CreateDrugRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.ConceptID == 0 || req.GenericName == "" {
		return h.Error(c, apierr.CodeGenericNameRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	drug, err := h.repo.CreateDrug(c.Context(), claims, *req)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(drug)
}

func (h *Handler) CreateOrderable(c *pine.Ctx) error {
	req := new(models.CreateOrderableRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	// A zero price is legitimate — vaccines and ARVs are free at the point
	// of care; only a negative one is rejected.
	if req.ConceptID == 0 || req.DepartmentID == 0 || req.Code == "" || req.Price < 0 {
		return h.Error(c, apierr.CodeOrderableCodeRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	orderable, err := h.repo.CreateOrderable(c.Context(), claims, *req)
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrInventoryItemNotFound):
			return h.Error(c, apierr.CodeInventoryItemNotFound)
		case errors.Is(err, repo.ErrDuplicateOrderableCode):
			return h.Error(c, apierr.CodeDuplicateOrderableCode)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}
	return c.Status(http.StatusCreated).JSON(orderable)
}

func (h *Handler) CreateBatch(c *pine.Ctx) error {
	req := new(models.CreateBatchRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	req.InventoryItemID = c.Params("id")
	if req.InventoryItemID == "" {
		return h.Error(c, apierr.CodeInventoryItemIDRequired)
	}
	if req.BatchNumber == "" || req.Quantity <= 0 {
		return h.Error(c, apierr.CodeBatchNumberAndQuantityRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	batch, err := h.repo.CreateBatch(c.Context(), claims, *req)
	if err != nil {
		if errors.Is(err, repo.ErrInventoryItemNotFound) {
			return h.Error(c, apierr.CodeInventoryItemNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(batch)
}

func (h *Handler) AdjustStock(c *pine.Ctx) error {
	req := new(models.AdjustStockRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	req.InventoryItemID = c.Params("id")
	if req.InventoryItemID == "" {
		return h.Error(c, apierr.CodeInventoryItemIDRequired)
	}
	if req.Reason == "" {
		return h.Error(c, apierr.CodeReasonRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	err := h.repo.AdjustStock(c.Context(), claims, *req)
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrInventoryItemNotFound):
			return h.Error(c, apierr.CodeInventoryItemNotFound)
		case errors.Is(err, repo.ErrInsufficientStock):
			return h.Error(c, apierr.CodeInsufficientStock)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}
	return c.SendStatus(http.StatusNoContent)
}

func (h *Handler) CreateDispense(c *pine.Ctx) error {
	req := new(models.CreateDispenseRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.InventoryItemID == "" {
		return h.Error(c, apierr.CodeInventoryItemIDRequired)
	}
	if req.PatientID == "" {
		return h.Error(c, apierr.CodePatientIDRequired)
	}
	if req.DepartmentID == 0 {
		return h.Error(c, apierr.CodeDepartmentIDRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	dispense, err := h.repo.CreateDispense(c.Context(), claims, *req)
	if err != nil {
		if errors.Is(err, repo.ErrOrderNotFound) {
			return h.Error(c, apierr.CodeOrderNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	// The stock effect is applied asynchronously — see
	// messaging.Manager.onDispenseRecorded — so multiple app instances
	// never race on the same current_quantity row.
	if err := h.messaging.PublishDispenseRecorded(c.Context(), dispense); err != nil {
		logger.Error("inventory: failed to publish dispense recorded: " + err.Error())
	}
	return c.Status(http.StatusCreated).JSON(dispense)
}

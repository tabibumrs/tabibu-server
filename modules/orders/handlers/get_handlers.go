package handlers

import (
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/orders/models"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

func (h *Handler) GetOrder(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	order, err := h.repo.GetOrder(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodeOrderNotFound)
	}
	return c.JSON(listquery.NewData(order))
}

// ListOrders serves "all orders" and every scoped variant — every query
// param is optional and they combine freely. Segmented by department_id,
// never by a derived "kind" (see models.ListOrdersFilters' own doc comment).
func (h *Handler) ListOrders(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"date_activated"}, "date_activated", listquery.OrderDesc)
	if err != nil {
		return err
	}

	filters := models.ListOrdersFilters{
		Query:     c.Query("query"),
		PatientID: c.Query("patient_id"),
	}
	if v := c.Query("encounter_id"); v != "" {
		if n, err := listquery.ParseUintQuery(v); err == nil {
			filters.EncounterID = int64(n)
		}
	}
	if v := c.Query("department_id"); v != "" {
		if n, err := listquery.ParseUintQuery(v); err == nil {
			filters.DepartmentID = int64(n)
		}
	}
	if v := c.Query("status"); v != "" {
		filters.Status = enums.OrderStatus(v)
	}
	if v := c.Query("payment_status"); v != "" {
		filters.PaymentStatus = enums.PaymentStatus(v)
	}
	if v := c.Query("has_drug_order"); v != "" {
		b := v == "true"
		filters.HasDrugOrder = &b
	}

	page, err := h.repo.ListOrders(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

func (h *Handler) ListOrderables(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"code"}, "code", listquery.OrderAsc)
	if err != nil {
		return err
	}
	filters := models.ListOrderablesFilters{Query: c.Query("query")}
	if v := c.Query("department_id"); v != "" {
		if n, err := listquery.ParseUintQuery(v); err == nil {
			filters.DepartmentID = int64(n)
		}
	}
	if v := c.Query("is_active"); v != "" {
		b := v == "true"
		filters.IsActive = &b
	}
	page, err := h.repo.ListOrderables(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

func (h *Handler) ListDrugs(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"generic_name"}, "generic_name", listquery.OrderAsc)
	if err != nil {
		return err
	}
	filters := models.ListDrugsFilters{Query: c.Query("query")}
	if v := c.Query("is_active"); v != "" {
		b := v == "true"
		filters.IsActive = &b
	}
	page, err := h.repo.ListDrugs(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

func (h *Handler) GetDrug(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	drug, err := h.repo.GetDrug(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodeDrugNotFound)
	}
	return c.JSON(listquery.NewData(drug))
}

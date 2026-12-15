package handlers

import (
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/inventory/models"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

func (h *Handler) GetInventoryItem(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	item, err := h.repo.GetInventoryItem(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodeInventoryItemNotFound)
	}
	return c.JSON(listquery.NewData(item))
}

// ListInventoryItems serves "all items" and every scoped variant (by
// department, by category) — every query param is optional.
func (h *Handler) ListInventoryItems(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"item_name"}, "item_name", listquery.OrderAsc)
	if err != nil {
		return err
	}
	filters := models.ListInventoryItemsFilters{
		Query:    c.Query("query"),
		Category: c.Query("category"),
		DrugID:   c.Query("drug_id"),
	}
	if v := c.Query("department_id"); v != "" {
		if n, err := listquery.ParseUintQuery(v); err == nil {
			filters.DepartmentID = int64(n)
		}
	}
	page, err := h.repo.ListInventoryItems(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	if err := includeImages(h, c, &page, "inventory_items", func(r models.InventoryItem) string { return r.ID }); err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

// ListOrderables/GetOrderable, ListDrugs/GetDrug moved here from
// modules/orders/handlers — inventory now owns the full catalog.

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
	if err := includeImages(h, c, &page, "orderables", func(r models.Orderable) string { return strconv.FormatInt(r.ID, 10) }); err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

func (h *Handler) GetOrderable(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	orderable, err := h.repo.GetOrderable(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodeOrderableNotFound)
	}
	return c.JSON(listquery.NewData(orderable))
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
	if err := includeImages(h, c, &page, "drugs", func(r models.Drug) string { return r.ID }); err != nil {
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

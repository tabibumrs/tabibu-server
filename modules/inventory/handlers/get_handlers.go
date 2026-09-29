package handlers

import (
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
	return c.JSON(page)
}

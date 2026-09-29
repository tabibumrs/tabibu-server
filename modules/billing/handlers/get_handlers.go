package handlers

import (
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/billing/models"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

func (h *Handler) GetBill(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	bill, err := h.repo.GetBill(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodeBillNotFound)
	}
	return c.JSON(listquery.NewData(bill))
}

// ListBills serves "all bills" and every scoped variant — every query param
// is optional.
func (h *Handler) ListBills(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"created_at"}, "created_at", listquery.OrderDesc)
	if err != nil {
		return err
	}
	filters := models.ListBillsFilters{
		Query:     c.Query("query"),
		PatientID: c.Query("patient_id"),
	}
	if v := c.Query("status"); v != "" {
		filters.Status = enums.BillStatus(v)
	}
	if v := c.Query("visit_id"); v != "" {
		if n, err := listquery.ParseUintQuery(v); err == nil {
			filters.VisitID = int64(n)
		}
	}
	page, err := h.repo.ListBills(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

func (h *Handler) GetBillingSummary(c *pine.Ctx) error {
	summary, err := h.repo.GetBillingSummary(c.Context())
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(summary)
}

func (h *Handler) ListProviders(c *pine.Ctx) error {
	providers, err := h.repo.ListProviders(c.Context())
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(providers)
}

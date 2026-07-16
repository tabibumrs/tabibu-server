package handlers

import (
	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// ListSetMembers handles GET /concepts/sets/:uuid/members — returns the
// current members of the given concept set (e.g. the "Vital Signs" ConvSet),
// so a client can discover what's recordable at request time instead of
// either side hardcoding the list.
func (h *Handler) ListSetMembers(c *pine.Ctx) error {
	uuid := c.Params("uuid")
	if uuid == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	p, err := listquery.ParseParams(c, []string{"sort_weight"}, "sort_weight", listquery.OrderAsc)
	if err != nil {
		return err
	}
	page, err := h.repo.ListConceptSetMembers(c.Context(), uuid, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

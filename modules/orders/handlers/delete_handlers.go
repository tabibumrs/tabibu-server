package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/orders/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

// VoidOrder handles DELETE /orders/:id.
func (h *Handler) VoidOrder(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	claims, ok := middlewares.CurrentUser(c)
	if !ok {
		return h.Error(c, apierr.CodeUnauthenticated)
	}
	reason := c.Query("reason")

	if err := h.repo.VoidOrder(c.Context(), id, claims.UserID, reason); err != nil {
		if errors.Is(err, repo.ErrOrderNotFound) {
			return h.Error(c, apierr.CodeOrderNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}

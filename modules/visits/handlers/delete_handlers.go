package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/visits/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

// VoidVisit handles DELETE /visits/:id.
func (h *Handler) VoidVisit(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	claims, ok := middlewares.CurrentUser(c)
	if !ok {
		return h.Error(c, apierr.CodeUnauthenticated)
	}
	reason := c.Query("reason")

	if err := h.repo.VoidVisit(c.Context(), id, claims.UserID, reason); err != nil {
		if errors.Is(err, repo.ErrVisitNotFound) {
			return h.Error(c, apierr.CodeVisitNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}

// VoidEncounter handles DELETE /encounters/:id.
func (h *Handler) VoidEncounter(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	claims, ok := middlewares.CurrentUser(c)
	if !ok {
		return h.Error(c, apierr.CodeUnauthenticated)
	}
	reason := c.Query("reason")

	if err := h.repo.VoidEncounter(c.Context(), id, claims.UserID, reason); err != nil {
		if errors.Is(err, repo.ErrEncounterNotFound) {
			return h.Error(c, apierr.CodeEncounterNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}

// RetireEncounterType handles DELETE /encounters/types/:id.
func (h *Handler) RetireEncounterType(c *pine.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if err := h.repo.RetireEncounterType(c.Context(), id); err != nil {
		if errors.Is(err, repo.ErrEncounterTypeNotFound) {
			return h.Error(c, apierr.CodeEncounterTypeNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}

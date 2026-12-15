package handlers

import (
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// inboxOwner is the signed-in person whose inbox this is. Extensions and
// accounts with no person have no inbox.
func (h *Handler) inboxOwner(c *pine.Ctx) (string, bool) {
	claims, ok := middlewares.CurrentUser(c)
	if !ok || claims.PersonID == "" || claims.IsExtension() {
		_ = h.Error(c, apierr.CodeNoInbox)
		return "", false
	}
	return claims.PersonID, true
}

// ListInbox handles GET /notifications?unread=true&type= — the caller's own
// notifications, newest first.
func (h *Handler) ListInbox(c *pine.Ctx) error {
	personID, ok := h.inboxOwner(c)
	if !ok {
		return nil
	}
	p, err := listquery.ParseParams(c, []string{"created_at"}, "created_at", listquery.OrderDesc)
	if err != nil {
		return err
	}
	page, err := h.repo.ListInbox(c.Context(), personID, c.Query("unread") == "true", c.Query("type"), p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

// UnreadCount handles GET /notifications/unread-count — the badge figure.
func (h *Handler) UnreadCount(c *pine.Ctx) error {
	personID, ok := h.inboxOwner(c)
	if !ok {
		return nil
	}
	n, err := h.repo.CountUnread(c.Context(), personID)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(listquery.NewData(map[string]int64{"unread": n}))
}

// MarkRead handles PUT /notifications/:id/read (:id is the inbox item id).
func (h *Handler) MarkRead(c *pine.Ctx) error {
	personID, ok := h.inboxOwner(c)
	if !ok {
		return nil
	}
	found, err := h.repo.MarkRead(c.Context(), personID, c.Params("id"))
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	if !found {
		return h.Error(c, apierr.CodeNotificationNotFound)
	}
	return c.SendStatus(http.StatusNoContent)
}

// MarkAllRead handles PUT /notifications/read-all.
func (h *Handler) MarkAllRead(c *pine.Ctx) error {
	personID, ok := h.inboxOwner(c)
	if !ok {
		return nil
	}
	n, err := h.repo.MarkAllRead(c.Context(), personID)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(listquery.NewData(map[string]int64{"marked": n}))
}

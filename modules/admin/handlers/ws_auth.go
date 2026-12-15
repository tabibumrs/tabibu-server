package handlers

import (
	"net/http"
	"strings"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/websocket"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
)

// authorizeWS is the manual auth both admin observability sockets
// (metrics, logs) run before upgrading. The standard admin middleware only
// reads the Authorization header/cookie, and a browser can't set headers on
// a WebSocket handshake, so the token arrives as ?token= instead. Checking
// before the upgrade means a rejected caller gets a clean HTTP error rather
// than upgrade-then-close (mirrors pkg/notify/realtime.Handler). Returns nil
// when the caller may proceed; otherwise the error response has already
// been written and should be returned as-is.
func (h *Handler) authorizeWS(c *pine.Ctx, privilege string) error {
	tok := c.Query("token")
	if tok == "" {
		tok = strings.TrimPrefix(c.Header("Authorization"), "Bearer ")
	}
	if tok == "" {
		return apierr.Error(c, apierr.CodeTokenRequired)
	}
	claims, err := auth.ParseToken(tok, h.jwtSecret)
	if err != nil || claims.IsExtension() {
		return apierr.Error(c, apierr.CodeInvalidToken)
	}
	if claims.IsSuperAdmin {
		return nil
	}
	ok, err := h.rbac.HasPrivilege(c.Context(), claims.RoleID, privilege)
	if err != nil {
		return apierr.Error(c, apierr.CodeInternal, err)
	}
	if !ok {
		return apierr.Error(c, apierr.CodeForbidden)
	}
	return nil
}

// tokenAuthedWS is the upgrade config for sockets guarded by authorizeWS.
// The JWT is checked before the upgrade and no cookie is involved, so the
// browser's Origin adds nothing. Gorilla's default same-host check would
// otherwise reject the web app, which runs on a different port/host than the
// API (mirrors pkg/notify/realtime.Handler).
var tokenAuthedWS = websocket.Config{
	CheckOrigin: func(*http.Request) bool { return true },
}

package realtime

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/websocket"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
)

// Handler returns the WebSocket route handler for
// GET /v1/notifications/realtime/ws (design.md §15).
//
// Auth is via ?token= (a browser can't set headers on the WS handshake),
// falling back to Authorization: Bearer; validated with the normal app JWT
// *before* the upgrade so an unauthenticated caller gets a clean HTTP error
// instead of upgrade-then-close.
//
// Privileges are cached once at connect so broadcast filtering (topics.go)
// skips a DB hit per message — a role change takes effect only on reconnect.
func Handler(h *Hub, rbac module.RBACChecker, jwtSecret string) pine.Handler {
	return func(c *pine.Ctx) error {
		tok := c.Query("token")
		if tok == "" {
			tok = strings.TrimPrefix(c.Header("Authorization"), "Bearer ")
		}
		if tok == "" {
			return apierr.Error(c, apierr.CodeTokenRequired)
		}
		claims, err := auth.ParseToken(tok, jwtSecret)
		if err != nil || claims.IsExtension() || claims.PersonID == "" {
			return apierr.Error(c, apierr.CodeInvalidToken)
		}

		var privileges []string
		if !claims.IsSuperAdmin {
			privileges, err = rbac.ListPrivileges(c.Context(), claims.RoleID)
			if err != nil {
				return apierr.Error(c, apierr.CodeInternal, err)
			}
		}

		wsHandler := websocket.New(func(conn *websocket.Conn, _ *pine.Ctx) {
			rc := newConn(conn.Conn, claims.PersonID, claims.UserID, claims.RoleID, claims.IsSuperAdmin, privileges)
			h.register(claims.PersonID, rc)
			defer h.unregister(claims.PersonID, rc)
			runConnection(rc)
		}, websocket.Config{
			// We already validated the token, so we can auto-accept origins
			CheckOrigin: func(r *http.Request) bool { return true },
		})
		return wsHandler(c)
	}
}

// runConnection owns the connection until it closes, running a keepalive
// ping ticker plus a blocking read loop that parses inbound Envelopes.
// Unknown/unhandled types are ignored rather than erroring, so the wire
// protocol can grow new client->server types without breaking old clients.
func runConnection(c *Conn) {
	done := make(chan struct{})
	defer close(done)

	_ = c.ws.SetReadDeadline(time.Now().Add(pongWait))
	c.ws.SetPongHandler(func(string) error {
		return c.ws.SetReadDeadline(time.Now().Add(pongWait))
	})

	go func() {
		ticker := time.NewTicker(pingInterval)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				if err := c.ping(); err != nil {
					return
				}
			}
		}
	}()

	for {
		_, data, err := c.ws.ReadMessage()
		if err != nil {
			return
		}
		var env Envelope
		if json.Unmarshal(data, &env) != nil {
			continue // malformed frame — ignore rather than drop the connection
		}
		// No inbound envelope types are recognized yet.
	}
}

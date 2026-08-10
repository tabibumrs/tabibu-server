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

// Handler returns the Pine route handler for the primary realtime WebSocket
// endpoint (design.md §15) — mounted by the notifications module at
// GET /v1/notifications/realtime/ws. Built on Pine's own websocket.New, the
// same upgrade primitive used elsewhere in this codebase.
//
// Auth is via ?token= — a browser cannot set headers on a WS handshake, the
// same constraint and pattern already used by the extension module's
// ProxyUI/LogsWS — falling back to Authorization: Bearer for clients that
// can set it. Validated with the normal app JWT (auth.ParseToken), not an
// extension token, and resolved *before* the WebSocket upgrade happens
// (websocket.New's returned handler is called directly here rather than
// registered as the route itself) so an unauthenticated caller gets a clean
// HTTP error instead of an upgrade immediately followed by a close.
//
// The connection registers under claims.PersonID, and caches claims.RoleID's
// resolved privilege list once at connect time so privilege-filtered
// broadcast (topics.go) never hits the DB per message — a role's privileges
// changing mid-session take effect on reconnect, the same staleness window
// the HTTP JWT itself already has.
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

// runConnection owns the connection until it closes: a background ping
// ticker for keepalive, and a blocking read loop that both detects
// disconnects (gorilla dispatches pong control frames transparently during
// ReadMessage) and parses inbound frames as Envelope. No inbound type is
// handled yet — see envelope.go's TypePing — unknown/unrecognized types are
// ignored rather than treated as an error, so the wire protocol can grow a
// real client→server type later without breaking older clients.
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

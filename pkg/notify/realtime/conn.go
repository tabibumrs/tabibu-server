package realtime

import (
	"encoding/json"
	"slices"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait = 10 * time.Second
	pongWait  = 60 * time.Second
	// pingInterval is comfortably inside pongWait so a client that's still
	// alive always has time to respond before the read deadline expires.
	pingInterval = (pongWait * 9) / 10
)

// Conn wraps a single realtime WebSocket connection. One Conn is created per
// upgraded socket (handler.go) and registered on the Hub under the caller's
// PersonID. UserID/RoleID/superAdmin/privileges are resolved once at connect
// time and cached here — a role's privileges changing mid-session take
// effect on reconnect, the same staleness window the HTTP JWT itself already
// has. UserID (distinct from PersonID — see design.md's Identity note) is
// carried only for per-record ACL checks (topics.go's resourceTable), which
// need the same identifier resource_access_grants.user_id is keyed by.
type Conn struct {
	ws         *websocket.Conn
	personID   string
	userID     string
	roleID     int
	superAdmin bool
	privileges []string

	mu sync.Mutex // guards writes — gorilla allows only one concurrent writer
}

func newConn(ws *websocket.Conn, personID, userID string, roleID int, superAdmin bool, privileges []string) *Conn {
	return &Conn{ws: ws, personID: personID, userID: userID, roleID: roleID, superAdmin: superAdmin, privileges: privileges}
}

// hasPrivileges reports whether this connection may receive a broadcast
// gated by privs — AND semantics, the connection must hold every one (same
// convention as the extension module's required_privileges, design.md §20).
// Always true for a super admin or an empty (ungated) privs.
func (c *Conn) hasPrivileges(privs []string) bool {
	if c.superAdmin {
		return true
	}
	for _, p := range privs {
		if p != "" && !slices.Contains(c.privileges, p) {
			return false
		}
	}
	return true
}

// send writes one envelope frame. Safe for concurrent use.
func (c *Conn) send(env Envelope) error {
	data, err := json.Marshal(env)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.ws.SetWriteDeadline(time.Now().Add(writeWait))
	return c.ws.WriteMessage(websocket.TextMessage, data)
}

// ping sends a WebSocket control-frame ping. Safe for concurrent use.
func (c *Conn) ping() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.ws.SetWriteDeadline(time.Now().Add(writeWait))
	return c.ws.WriteMessage(websocket.PingMessage, nil)
}

package handlers

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/websocket"
	gorillaws "github.com/gorilla/websocket"
	"github.com/tabibumrs/tabibu-server/modules/admin/privileges"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
)

// maxLogTailBytes matches Pine's own websocket.WatchFile tail cap — the
// initial chunk sent when a connection opens or switches files is bounded to
// this many trailing bytes so a multi-GB log doesn't get sent in one frame.
const maxLogTailBytes = 5 * 1024 * 1024

// logFiles maps the client-facing "file" selector to the actual filename on
// disk under logLocation. The client can never supply an arbitrary path —
// only one of these two keys is ever read from.
var logFiles = map[string]string{
	"server": "tabibu-server.log", // Pine's own unstructured logger (logger.Init in cmd/server.go)
	"access": "tabibu-access.log", // structured JSON request log (pkg/logging)
}

// logsWatcher owns one admin logs-ws connection, switchable between
// tabibu-server.log and tabibu-access.log on the same socket. Pine's
// websocket.WatchFile can't support this — it consumes every inbound frame
// itself, so a client control message would never reach handler code — so
// this type owns the connection's reader instead and streams via
// websocket.Watch directly.
type logsWatcher struct {
	conn   *websocket.Conn
	logDir string

	mu      sync.Mutex
	current string // "server" or "access" — always a valid logFiles key
	offset  int64  // read offset into the currently selected file
}

func newLogsWatcher(conn *websocket.Conn, logDir string) *logsWatcher {
	return &logsWatcher{conn: conn, logDir: logDir, current: "server"}
}

// LogsWS streams tabibu-server.log/tabibu-access.log to an admin over one
// WebSocket connection, switchable via {"file": "server"|"access"}.
// GET /v1/admin/logs/ws?token=<jwt>.
//
// Bypasses the standard admin middleware (which only reads the Authorization
// header/cookie, not a query param) since a browser can't set headers on a
// WS handshake — does its own ?token= auth + admin:logs:view check before
// the upgrade, so a rejected caller gets a clean HTTP error instead of
// upgrade-then-close (mirrors pkg/notify/realtime.Handler).
func (h *Handler) LogsWS(c *pine.Ctx) error {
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
	if !claims.IsSuperAdmin {
		ok, err := h.rbac.HasPrivilege(c.Context(), claims.RoleID, privileges.ViewLogs)
		if err != nil {
			return apierr.Error(c, apierr.CodeInternal, err)
		}
		if !ok {
			return apierr.Error(c, apierr.CodeForbidden)
		}
	}

	wsHandler := websocket.New(func(conn *websocket.Conn, _ *pine.Ctx) {
		lw := newLogsWatcher(conn, h.logLocation)
		lw.sendInitialTail()

		done := make(chan struct{})
		go lw.readControlMessages(done)

		_ = websocket.Watch(h.logLocation, done, lw.onFileChanged)
	})
	return wsHandler(c)
}

// readControlMessages is this connection's one reader: parses inbound
// {"file": "server"|"access"} frames, switches the streamed file and
// resends its tail (matching WatchFile's on-connect UX). Unrecognized or
// malformed frames are ignored. Closing done also stops websocket.Watch,
// since both share the same channel.
func (lw *logsWatcher) readControlMessages(done chan struct{}) {
	defer close(done)
	for {
		_, data, err := lw.conn.Conn.ReadMessage()
		if err != nil {
			return
		}
		var msg struct {
			File string `json:"file"`
		}
		if json.Unmarshal(data, &msg) != nil {
			continue
		}
		if _, ok := logFiles[msg.File]; !ok {
			continue
		}
		lw.mu.Lock()
		lw.current = msg.File
		lw.offset = 0
		lw.mu.Unlock()
		lw.sendInitialTail()
	}
}

// onFileChanged is websocket.Watch's callback, fired for every write/create/
// rename event anywhere under logDir. It's a no-op unless absPath's basename
// matches the currently selected file, so writes to the other log file never
// leak through.
func (lw *logsWatcher) onFileChanged(absPath string) {
	lw.mu.Lock()
	want := logFiles[lw.current]
	lw.mu.Unlock()
	if filepath.Base(absPath) != want {
		return
	}
	lw.streamNewBytes()
}

// sendInitialTail sends up to maxLogTailBytes from the tail of the currently
// selected file — mirrors WatchFile's own on-connect behavior. A no-op if
// the file doesn't exist yet (e.g. tabibu-access.log before the first
// request has been logged).
func (lw *logsWatcher) sendInitialTail() {
	lw.mu.Lock()
	path := filepath.Join(lw.logDir, logFiles[lw.current])
	lw.mu.Unlock()

	info, err := os.Stat(path)
	if err != nil {
		return
	}
	var offset int64
	if info.Size() > int64(maxLogTailBytes) {
		offset = info.Size() - int64(maxLogTailBytes)
	}
	data, newOffset, err := readFrom(path, offset)
	if err != nil {
		return
	}
	lw.mu.Lock()
	lw.offset = newOffset
	lw.mu.Unlock()
	if len(data) > 0 {
		_ = lw.conn.Conn.WriteMessage(gorillaws.TextMessage, data)
	}
}

// streamNewBytes sends whatever has been appended to the currently selected
// file since the last read.
func (lw *logsWatcher) streamNewBytes() {
	lw.mu.Lock()
	path := filepath.Join(lw.logDir, logFiles[lw.current])
	offset := lw.offset
	lw.mu.Unlock()

	data, newOffset, err := readFrom(path, offset)
	if err != nil || len(data) == 0 {
		return
	}
	lw.mu.Lock()
	lw.offset = newOffset
	lw.mu.Unlock()
	_ = lw.conn.Conn.WriteMessage(gorillaws.TextMessage, data)
}

// readFrom opens path, seeks to offset, reads all available bytes, and
// closes the file before returning — equivalent to Pine's own unexported
// websocket.readFrom (websocket/file.go), reimplemented here since it isn't
// exported.
func readFrom(path string, offset int64) ([]byte, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, offset, err
	}
	defer f.Close()

	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return nil, offset, err
	}

	buf := make([]byte, 32*1024)
	n, err := f.Read(buf)
	if err != nil && err != io.EOF {
		return nil, offset, err
	}
	return buf[:n], offset + int64(n), nil
}

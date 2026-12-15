package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/websocket"
	gorillaws "github.com/gorilla/websocket"
	"github.com/tabibumrs/tabibu-server/modules/admin/privileges"
)

// maxLogTailBytes bounds the initial chunk sent when a connection opens or
// switches files. The viewer only keeps the last 500 lines, and 256 KiB is
// comfortably more than that for either log, so the rest would be parsed
// just to be dropped.
const maxLogTailBytes = 256 * 1024

// maxLogFrameBytes caps one streamed frame; a burst of appends bigger than
// this goes out as several frames rather than one huge one.
const maxLogFrameBytes = 1024 * 1024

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

func newLogsWatcher(conn *websocket.Conn, logDir, file string) *logsWatcher {
	if _, ok := logFiles[file]; !ok {
		file = "server"
	}
	return &logsWatcher{conn: conn, logDir: logDir, current: file}
}

// LogsWS streams tabibu-server.log/tabibu-access.log to an admin over one
// WebSocket connection, switchable via {"file": "server"|"access"}.
// GET /v1/admin/metrics/logs/ws?token=<jwt>[&file=server|access] — file
// picks the starting log (default server), so a client reconnecting while
// on the access log gets that tail first rather than the server log's.
//
// Bypasses the standard admin middleware (which only reads the Authorization
// header/cookie, not a query param) since a browser can't set headers on a
// WS handshake — does its own ?token= auth + admin:logs:view check before
// the upgrade, so a rejected caller gets a clean HTTP error instead of
// upgrade-then-close (mirrors pkg/notify/realtime.Handler).
func (h *Handler) LogsWS(c *pine.Ctx) error {
	if err := h.authorizeWS(c, privileges.ViewLogs); err != nil {
		return err
	}

	file := c.Query("file")
	wsHandler := websocket.New(func(conn *websocket.Conn, _ *pine.Ctx) {
		lw := newLogsWatcher(conn, h.logLocation, file)
		lw.sendInitialTail()

		done := make(chan struct{})
		go lw.readControlMessages(done)

		_ = websocket.Watch(h.logLocation, done, lw.onFileChanged)
	}, tokenAuthedWS)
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
	data, newOffset, err := readFrom(path, offset, maxLogTailBytes)
	if err != nil {
		return
	}
	// Starting mid-file almost always lands mid-line; drop that fragment
	// so the client never parses half a line as a whole one.
	if offset > 0 {
		if i := bytes.IndexByte(data, '\n'); i >= 0 {
			data = data[i+1:]
		}
	}
	lw.mu.Lock()
	lw.offset = newOffset
	lw.mu.Unlock()
	if len(data) > 0 {
		_ = lw.conn.Conn.WriteMessage(gorillaws.TextMessage, data)
	}
}

// streamNewBytes sends everything appended to the currently selected file
// since the last read, in frames of at most maxLogFrameBytes. A file that
// shrank (truncated or rotated) is re-read from its start.
func (lw *logsWatcher) streamNewBytes() {
	lw.mu.Lock()
	path := filepath.Join(lw.logDir, logFiles[lw.current])
	offset := lw.offset
	lw.mu.Unlock()

	if info, err := os.Stat(path); err == nil && info.Size() < offset {
		offset = 0
	}
	for {
		data, newOffset, err := readFrom(path, offset, maxLogFrameBytes)
		if err != nil || len(data) == 0 {
			return
		}
		offset = newOffset
		lw.mu.Lock()
		lw.offset = newOffset
		lw.mu.Unlock()
		if lw.conn.Conn.WriteMessage(gorillaws.TextMessage, data) != nil {
			return
		}
		if len(data) < maxLogFrameBytes {
			return
		}
	}
}

// readFrom opens path, seeks to offset and reads up to limit bytes (all of
// them, not just one Read's worth — a single Read stops at its buffer size,
// which left the viewer stuck on old lines), closing the file before
// returning.
func readFrom(path string, offset int64, limit int) ([]byte, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, offset, err
	}
	defer f.Close()

	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return nil, offset, err
	}

	data, err := io.ReadAll(io.LimitReader(f, int64(limit)))
	if err != nil {
		return nil, offset, err
	}
	return data, offset + int64(len(data)), nil
}

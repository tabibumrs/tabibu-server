// Package logging provides the structured, machine-parseable request log
// used by middlewares.RequestLogger. It is deliberately separate from
// Pine's own file-based logger (github.com/BryanMwangi/pine/logger, which
// writes tabibu-server.log) — different format, different purpose: this is
// a JSON access log meant to be piped into jq / a log aggregator, not a
// general server-events log.
package logging

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

const (
	// ServerLogFilename is Pine's own unstructured server-events log
	// (github.com/BryanMwangi/pine/logger) — not opened by this package,
	// but named here so every consumer that needs both log filenames
	// (cmd/server.go's logger.Init call, the admin module's log backup
	// cron job) shares one source of truth instead of duplicating the
	// literal.
	ServerLogFilename = "tabibu-server.log"
	// AccessLogFilename is the JSON access log this package opens in New.
	AccessLogFilename = "tabibu-access.log"
)

// New opens (creating if absent) <logDir>/tabibu-access.log and returns a
// JSON slog.Logger writing to it, plus the underlying file so the caller can
// close it during graceful shutdown.
func New(logDir string) (*slog.Logger, io.Closer, error) {
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return nil, nil, fmt.Errorf("logging: create log directory: %w", err)
	}

	f, err := os.OpenFile(filepath.Join(logDir, AccessLogFilename), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, nil, fmt.Errorf("logging: open access log: %w", err)
	}

	return slog.New(slog.NewJSONHandler(f, nil)), f, nil
}

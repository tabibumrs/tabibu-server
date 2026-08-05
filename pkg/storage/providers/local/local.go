package localstore

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tabibumrs/tabibu-server/pkg/storage"
)

type store struct {
	root string
	// baseURL is this server's own address (e.g. "http://localhost:8080") —
	// URL() builds links against it. Trailing slash trimmed at construction.
	baseURL string
}

var _ storage.ObjectStore = (*store)(nil)

// New returns an ObjectStore backed by the local filesystem. baseURL is this
// server's own externally-reachable address (config.ServerConfig.PublicBaseURL) —
// used by URL() to build a real, fetchable link served back by cmd/server.go's
// /storage/* route, instead of a bare filesystem path.
func New(root, baseURL string) (storage.ObjectStore, error) {
	if root == "" {
		root = "./storage"
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("local storage: resolve root: %w", err)
	}
	if err := os.MkdirAll(absRoot, 0755); err != nil {
		return nil, fmt.Errorf("local storage: create root: %w", err)
	}
	return &store{root: absRoot, baseURL: strings.TrimSuffix(baseURL, "/")}, nil
}

func (s *store) Put(_ context.Context, key string, r io.Reader, _ int64, _ string) error {
	path, err := s.resolvePath(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("local storage: mkdir %q: %w", filepath.Dir(path), err)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("local storage: create %q: %w", path, err)
	}
	defer f.Close()
	if _, err := io.Copy(f, r); err != nil {
		return fmt.Errorf("local storage: write %q: %w", path, err)
	}
	return nil
}

func (s *store) Get(_ context.Context, key string) (io.ReadCloser, error) {
	path, err := s.resolvePath(key)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("local storage: open %q: %w", path, err)
	}
	return f, nil
}

func (s *store) Delete(_ context.Context, key string) error {
	path, err := s.resolvePath(key)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("local storage: delete %q: %w", path, err)
	}
	return nil
}

// URL returns this server's own /storage/<key> route as an absolute URL —
// matching cfg.Storage.LocalStorageDir's own default of "./storage/", so the
// URL path mirrors the on-disk root. Unlike minio/s3 (whose URL() returns a
// presigned, time-limited link — ttl is honored there), local files are
// protected by the same session auth as the rest of the API (see
// cmd/server.go's /storage/* route) rather than by expiry, so ttl is
// accepted but unused here — kept for interface parity, not because it does
// anything for this provider.
func (s *store) URL(_ context.Context, key string, _ time.Duration) (string, error) {
	if _, err := s.resolvePath(key); err != nil { // reuses the existing traversal guard
		return "", err
	}
	segments := strings.Split(key, "/")
	for i, seg := range segments {
		segments[i] = url.PathEscape(seg)
	}
	return s.baseURL + "/storage/" + strings.Join(segments, "/"), nil
}

func (s *store) resolvePath(key string) (string, error) {
	cleaned := filepath.Clean("/" + key)
	cleaned = filepath.Clean("." + cleaned)
	path := filepath.Join(s.root, cleaned)
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("local storage: resolve %q: %w", key, err)
	}
	rel, err := filepath.Rel(s.root, absPath)
	if err != nil {
		return "", fmt.Errorf("local storage: rel %q: %w", key, err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("local storage: invalid key %q escapes root", key)
	}
	return absPath, nil
}

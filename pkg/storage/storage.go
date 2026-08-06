package storage

import (
	"context"
	"io"
	"net/url"
	"strings"
	"time"
)

type ObjectStore interface {
	Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
	URL(ctx context.Context, key string, ttl time.Duration) (string, error)
}

// BuildURL joins baseURL and key into an absolute URL, percent-escaping each
// path segment individually — not the whole key, which would also escape the
// "/" separators and break multi-segment keys (e.g. "patients/<id>/photo.jpg").
// Shared by any provider that serves a plain URL against a known base: a CDN
// in front of minio/s3, or this server's own /storage/* route for local
// storage.
func BuildURL(baseURL, key string) string {
	segments := strings.Split(key, "/")
	for i, seg := range segments {
		segments[i] = url.PathEscape(seg)
	}
	return strings.TrimSuffix(baseURL, "/") + "/" + strings.Join(segments, "/")
}

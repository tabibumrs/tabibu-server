package miniostore

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/tabibumrs/tabibu-server/pkg/netstatus"
	"github.com/tabibumrs/tabibu-server/pkg/offline"
	"github.com/tabibumrs/tabibu-server/pkg/storage"
	"github.com/tabibumrs/tabibu-server/utils"
)

type store struct {
	client *minio.Client
	bucket string
	// cdnBaseURL, when set, makes URL() return a CDN link instead of a
	// presigned one — see New's doc comment.
	cdnBaseURL string
}

var _ storage.ObjectStore = (*store)(nil)

// New returns an ObjectStore backed by MinIO. If q, mon, and tempDir are provided
// the store is wrapped in an offline queue that buffers uploads locally when
// connectivity is lost. cdnBaseURL is optional (config.StorageConfig.CDNBaseURL)
// — when set, URL() returns a link against it instead of presigning; leave
// blank to keep presigned URLs.
func New(endpoint, accessKey, secretKey, bucket string, useSSL bool, cdnBaseURL string, q *offline.Queue, mon *netstatus.Monitor, tempDir string) (storage.ObjectStore, error) {
	if cdnBaseURL != "" && !utils.IsValidHTTPURL(cdnBaseURL) {
		return nil, fmt.Errorf("minio: cdn_base_url %q is not a valid http(s) URL", cdnBaseURL)
	}

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("minio: init client: %w", err)
	}
	s := &store{client: client, bucket: bucket, cdnBaseURL: cdnBaseURL}
	if q != nil && mon != nil {
		return offline.NewStoreQueue(q, s, mon, tempDir), nil
	}
	return s, nil
}

func (s *store) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	_, err := s.client.PutObject(ctx, s.bucket, key, r, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return fmt.Errorf("minio: put %q: %w", key, err)
	}
	return nil
}

func (s *store) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	obj, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("minio: get %q: %w", key, err)
	}
	return obj, nil
}

func (s *store) Delete(ctx context.Context, key string) error {
	err := s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("minio: delete %q: %w", key, err)
	}
	return nil
}

func (s *store) URL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	if s.cdnBaseURL != "" {
		return storage.BuildURL(s.cdnBaseURL, key), nil
	}
	u, err := s.client.PresignedGetObject(ctx, s.bucket, key, ttl, nil)
	if err != nil {
		return "", fmt.Errorf("minio: presign %q: %w", key, err)
	}
	return u.String(), nil
}

package s3store

import (
	"context"
	"fmt"
	"io"
	"time"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/tabibumrs/tabibu-server/pkg/netstatus"
	"github.com/tabibumrs/tabibu-server/pkg/offline"
	"github.com/tabibumrs/tabibu-server/pkg/storage"
	"github.com/tabibumrs/tabibu-server/utils"
)

type store struct {
	client  *s3.Client
	presign *s3.PresignClient
	bucket  string
	// cdnBaseURL, when set, makes URL() return a CDN link instead of a
	// presigned one — see New's doc comment.
	cdnBaseURL string
}

var _ storage.ObjectStore = (*store)(nil)

// New returns an ObjectStore backed by AWS S3. If accessKey and secretKey are
// both non-empty, static credentials are used; otherwise the default AWS chain
// applies. If q, mon, and tempDir are provided the store is wrapped in an offline
// queue that buffers uploads locally when connectivity is lost. cdnBaseURL is
// optional (config.StorageConfig.CDNBaseURL) — when set, URL() returns a link
// against it instead of presigning; leave blank to keep presigned URLs.
func New(ctx context.Context, region, bucket, accessKey, secretKey, cdnBaseURL string, q *offline.Queue, mon *netstatus.Monitor, tempDir string) (storage.ObjectStore, error) {
	if cdnBaseURL != "" && !utils.IsValidHTTPURL(cdnBaseURL) {
		return nil, fmt.Errorf("s3: cdn_base_url %q is not a valid http(s) URL", cdnBaseURL)
	}

	opts := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(region),
	}
	if accessKey != "" && secretKey != "" {
		opts = append(opts, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(accessKey, secretKey, ""),
		))
	}

	cfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("s3: load config: %w", err)
	}

	client := s3.NewFromConfig(cfg)
	s := &store{
		client:     client,
		presign:    s3.NewPresignClient(client),
		bucket:     bucket,
		cdnBaseURL: cdnBaseURL,
	}
	if q != nil && mon != nil {
		return offline.NewStoreQueue(q, s, mon, tempDir), nil
	}
	return s, nil
}

func (s *store) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        &s.bucket,
		Key:           &key,
		Body:          r,
		ContentLength: &size,
		ContentType:   &contentType,
	})
	if err != nil {
		return fmt.Errorf("s3: put %q: %w", key, err)
	}
	return nil
}

func (s *store) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: &s.bucket,
		Key:    &key,
	})
	if err != nil {
		return nil, fmt.Errorf("s3: get %q: %w", key, err)
	}
	return out.Body, nil
}

func (s *store) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: &s.bucket,
		Key:    &key,
	})
	if err != nil {
		return fmt.Errorf("s3: delete %q: %w", key, err)
	}
	return nil
}

func (s *store) URL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	if s.cdnBaseURL != "" {
		return storage.BuildURL(s.cdnBaseURL, key), nil
	}
	req, err := s.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: &s.bucket,
		Key:    &key,
	}, s3.WithPresignExpires(ttl))
	if err != nil {
		return "", fmt.Errorf("s3: presign %q: %w", key, err)
	}
	return req.URL, nil
}

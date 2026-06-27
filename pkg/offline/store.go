package offline

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/google/uuid"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/netstatus"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/storage"
)

const topicStore = "offline_storage"

// StoreQueue wraps a real storage.ObjectStore with offline resilience for Put.
// When offline, Put writes bytes to a local temp file and queues the upload.
// Get, Delete, and URL always delegate to the real store.
type StoreQueue struct {
	queue   *Queue
	real    storage.ObjectStore
	monitor *netstatus.Monitor
	tempDir string
}

var _ storage.ObjectStore = (*StoreQueue)(nil)

func NewStoreQueue(q *Queue, real storage.ObjectStore, mon *netstatus.Monitor, tempDir string) *StoreQueue {
	sq := &StoreQueue{queue: q, real: real, monitor: mon, tempDir: tempDir}
	q.Register("offline_storage_handler", topicStore, sq.handle)
	return sq
}

type offlineStorePayload struct {
	Key         string `json:"key"`
	LocalPath   string `json:"local_path"`
	Size        int64  `json:"size"`
	ContentType string `json:"content_type"`
}

func (sq *StoreQueue) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	if !sq.queue.IsDrained(topicStore) || !sq.monitor.IsOnline() {
		return sq.buffer(key, r, size, contentType)
	}
	if err := sq.real.Put(ctx, key, r, size, contentType); err != nil {
		if !sq.monitor.IsOnline() {
			// Reader already consumed — can't buffer. Caller must retry.
			return fmt.Errorf("went offline mid-upload: %w", err)
		}
		return err
	}
	return nil
}

func (sq *StoreQueue) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	return sq.real.Get(ctx, key)
}

func (sq *StoreQueue) Delete(ctx context.Context, key string) error {
	return sq.real.Delete(ctx, key)
}

func (sq *StoreQueue) URL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	return sq.real.URL(ctx, key, ttl)
}

func (sq *StoreQueue) buffer(key string, r io.Reader, size int64, contentType string) error {
	if err := os.MkdirAll(sq.tempDir, 0755); err != nil {
		return fmt.Errorf("offline store: mkdir: %w", err)
	}
	localPath := filepath.Join(sq.tempDir, uuid.New().String()+"_"+filepath.Base(key))
	f, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("offline store: create temp file: %w", err)
	}
	written, err := io.Copy(f, r)
	f.Close()
	if err != nil {
		os.Remove(localPath)
		return fmt.Errorf("offline store: write temp file: %w", err)
	}
	if size > 0 && written != size {
		os.Remove(localPath)
		return fmt.Errorf("offline store: wrote %d bytes, expected %d", written, size)
	}

	b, err := json.Marshal(offlineStorePayload{
		Key: key, LocalPath: localPath, Size: written, ContentType: contentType,
	})
	if err != nil {
		os.Remove(localPath)
		return err
	}
	if err := sq.queue.Publish(topicStore, message.NewMessage(uuid.New().String(), b)); err != nil {
		os.Remove(localPath)
		return err
	}
	return nil
}

func (sq *StoreQueue) handle(msg *message.Message) error {
	if !sq.monitor.IsOnline() {
		return ErrOffline
	}
	var p offlineStorePayload
	if err := json.Unmarshal(msg.Payload, &p); err != nil {
		return err
	}
	f, err := os.Open(p.LocalPath)
	if err != nil {
		return fmt.Errorf("offline store: open buffer: %w", err)
	}
	defer f.Close()
	if err := sq.real.Put(context.Background(), p.Key, f, p.Size, p.ContentType); err != nil {
		return err
	}
	os.Remove(p.LocalPath)
	return nil
}

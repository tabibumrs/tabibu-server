package localstore

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLocalStorePutGetDeleteAndURL(t *testing.T) {
	root := t.TempDir()
	store, err := New(root, "http://localhost:8080")
	if err != nil {
		t.Fatalf("new local store: %v", err)
	}

	ctx := context.Background()
	key := "reports/lab/result.txt"
	content := []byte("tabibu local storage")

	if err := store.Put(ctx, key, bytes.NewReader(content), int64(len(content)), "text/plain"); err != nil {
		t.Fatalf("put: %v", err)
	}

	gotURL, err := store.URL(ctx, key, time.Minute)
	if err != nil {
		t.Fatalf("url: %v", err)
	}
	wantURL := "http://localhost:8080/storage/reports/lab/result.txt"
	if gotURL != wantURL {
		t.Fatalf("expected %q, got %q", wantURL, gotURL)
	}

	r, err := store.Get(ctx, key)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer r.Close()

	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(got) != string(content) {
		t.Fatalf("expected %q, got %q", content, got)
	}

	if err := store.Delete(ctx, key); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, key)); !os.IsNotExist(err) {
		t.Fatalf("expected file to be deleted, stat err=%v", err)
	}
}

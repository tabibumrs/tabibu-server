package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDevModeReadsDotEnvIntoDatabaseURL(t *testing.T) {
	tmpDir := t.TempDir()

	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("get wd: %v", err)
	}
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("chdir temp dir: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(oldWD)
	})

	const envValue = "postgres://user:pass@localhost:5432/tabibu?sslmode=disable"
	if err := os.WriteFile(filepath.Join(tmpDir, ".env"), []byte("DB_URL="+envValue+"\n"), 0600); err != nil {
		t.Fatalf("write .env: %v", err)
	}

	original, hadOriginal := os.LookupEnv("DB_URL")
	if hadOriginal {
		if err := os.Unsetenv("DB_URL"); err != nil {
			t.Fatalf("unset DB_URL: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Setenv("DB_URL", original)
		})
	}

	cfg := Load("", true)

	if cfg.DB.URL != envValue {
		t.Fatalf("expected DB_URL %q, got %q", envValue, cfg.DB.URL)
	}
}

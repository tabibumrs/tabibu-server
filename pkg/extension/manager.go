package extension

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/Nexus-Labs-254/Tabibu-Server/config"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/extension/models"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/extension/repo"
)

// Manager handles install and uninstall of .tabibu extension packages.
// It is the single code path used by both the CLI and the supervisor's
// missing-binary recovery logic.
type Manager struct {
	cfg  config.ExtensionConfig
	repo repo.Repository
}

func NewManager(cfg config.ExtensionConfig, r repo.Repository) *Manager {
	return &Manager{cfg: cfg, repo: r}
}

// Install installs an extension from a local .tabibu file or by name from the
// configured registry. When source is empty or the binary is missing on disk,
// Install resolves the latest version from the registry.
//
//   - source is a file path  → install from that local .tabibu archive
//   - source is a name only  → download from cfg.RegistryURL
//   - source is empty        → also download from registry (recovery path)
func (m *Manager) Install(ctx context.Context, source string) error {
	var packageData []byte
	var err error

	if isLocalPath(source) {
		packageData, err = os.ReadFile(source)
		if err != nil {
			return fmt.Errorf("extension install: read %s: %w", source, err)
		}
	} else {
		// source is either a name or empty; name is resolved from the archive
		// after download. The registry endpoint returns the latest .tabibu file.
		name := source
		packageData, err = m.downloadFromRegistry(ctx, name)
		if err != nil {
			return fmt.Errorf("extension install: download %q: %w", name, err)
		}
	}

	return m.installPackage(ctx, packageData)
}

// Uninstall stops (via the runtime) and removes an extension from disk and DB.
// Callers must call runtime.Stop before Uninstall, or pass a context that
// carries the stop signal; Uninstall itself only handles disk + DB cleanup.
func (m *Manager) Uninstall(ctx context.Context, name string) error {
	dir := filepath.Join(m.cfg.DataDir, "extensions", name)
	if err := os.RemoveAll(dir); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("extension uninstall: remove %s: %w", dir, err)
	}
	return m.repo.DeleteExtension(ctx, name)
}

// ExtensionDir returns the installation directory for a named extension.
func (m *Manager) ExtensionDir(name string) string {
	return filepath.Join(m.cfg.DataDir, "extensions", name)
}

func (m *Manager) installPackage(ctx context.Context, data []byte) error {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("open package: %w", err)
	}

	// Verify signature before extracting any files.
	if m.cfg.RegistryPublicKey != "" {
		if err := verifyPackage(zr, m.cfg.RegistryPublicKey); err != nil {
			return fmt.Errorf("extension install: signature: %w", err)
		}
	}

	mf, err := readManifest(zr)
	if err != nil {
		return fmt.Errorf("extension install: manifest: %w", err)
	}
	if mf.Extension.Name == "" {
		return fmt.Errorf("extension install: manifest missing extension.name")
	}

	destDir := filepath.Join(m.cfg.DataDir, "extensions", mf.Extension.Name)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return fmt.Errorf("extension install: mkdir %s: %w", destDir, err)
	}

	if err := extractZip(zr, destDir); err != nil {
		return fmt.Errorf("extension install: extract: %w", err)
	}

	// Make the platform binary executable and create a canonical symlink.
	platformBin := filepath.Join(destDir, "bin", mf.BinaryName(runtime.GOOS, runtime.GOARCH))
	if err := os.Chmod(platformBin, 0o755); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("extension install: chmod %s: %w", platformBin, err)
	}

	symlink := filepath.Join(destDir, mf.DefaultBinaryPath())
	_ = os.Remove(symlink) // remove stale symlink; ignore error
	if err := os.Symlink(platformBin, symlink); err != nil {
		return fmt.Errorf("extension install: symlink: %w", err)
	}

	// Upsert DB record.
	return m.upsertExtension(ctx, mf)
}

func (m *Manager) upsertExtension(ctx context.Context, mf Manifest) error {
	e := mf.Extension

	var reqPriv *string
	if e.Privileges.Required != "" {
		s := e.Privileges.Required
		reqPriv = &s
	}

	var subscribeEvents json.RawMessage
	events := collectSubscribeEvents(mf)
	if len(events) > 0 {
		b, _ := json.Marshal(events)
		subscribeEvents = b
	} else {
		subscribeEvents = json.RawMessage(`[]`)
	}

	var uiPort *int
	if e.UI.HasUI && e.UI.DevPort > 0 {
		p := e.UI.DevPort
		uiPort = &p
	}

	ext := models.Extension{
		Name:              e.Name,
		Version:           e.Version,
		Description:       e.Description,
		Author:            e.Author,
		Category:          e.Category,
		RequiredPrivilege: reqPriv,
		HasUI:             e.UI.HasUI,
		UIPort:            uiPort,
		StopGracePeriod:   mf.GracePeriod(),
		SubscribeEvents:   subscribeEvents,
		Config:            json.RawMessage(`{}`),
		BinaryPath:        mf.DefaultBinaryPath(),
		InstalledAt:       time.Now(),
		Status:            "installed",
		IsEnabled:         true,
	}

	existing, err := m.repo.GetExtension(ctx, e.Name)
	if err == nil && existing.Version != e.Version {
		// Extension exists — update version and binary path.
		return m.repo.UpdateExtensionVersion(ctx, e.Name, e.Version)
	}
	_, _, err = m.repo.RegisterIfAbsent(ctx, ext)
	return err
}

func (m *Manager) downloadFromRegistry(ctx context.Context, name string) ([]byte, error) {
	if m.cfg.RegistryURL == "" {
		return nil, fmt.Errorf("registry_url not configured")
	}
	url := m.cfg.RegistryURL + "/api/v1/extensions/" + name + "/package"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("registry returned %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func isLocalPath(source string) bool {
	return strings.Contains(source, string(filepath.Separator)) ||
		strings.HasSuffix(source, ".tabibu") ||
		strings.HasPrefix(source, ".") ||
		strings.HasPrefix(source, "/")
}

func readManifest(zr *zip.Reader) (Manifest, error) {
	for _, f := range zr.File {
		if f.Name != "manifest.toml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return Manifest{}, err
		}
		defer rc.Close()
		data, err := io.ReadAll(rc)
		if err != nil {
			return Manifest{}, err
		}
		var mf Manifest
		if _, err := toml.Decode(string(data), &mf); err != nil {
			return Manifest{}, err
		}
		return mf, nil
	}
	return Manifest{}, fmt.Errorf("manifest.toml not found in package")
}

func verifyPackage(zr *zip.Reader, pubKeyB64 string) error {
	raw, err := base64.StdEncoding.DecodeString(pubKeyB64)
	if err != nil {
		return fmt.Errorf("decode public key: %w", err)
	}
	if len(raw) != ed25519.PublicKeySize {
		return fmt.Errorf("public key must be %d bytes", ed25519.PublicKeySize)
	}
	pubKey := ed25519.PublicKey(raw)

	// Read manifest.toml bytes for hashing.
	var manifestBytes []byte
	var sigBytes []byte

	for _, f := range zr.File {
		switch f.Name {
		case "manifest.toml":
			rc, err := f.Open()
			if err != nil {
				return err
			}
			manifestBytes, err = io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return err
			}
		case "signature.sig":
			rc, err := f.Open()
			if err != nil {
				return err
			}
			encoded, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return err
			}
			sigBytes, err = base64.StdEncoding.DecodeString(strings.TrimSpace(string(encoded)))
			if err != nil {
				return fmt.Errorf("decode signature: %w", err)
			}
		}
	}

	if len(manifestBytes) == 0 {
		return fmt.Errorf("manifest.toml not found")
	}
	if len(sigBytes) == 0 {
		return fmt.Errorf("signature.sig not found")
	}

	hash := sha256.Sum256(manifestBytes)
	if !ed25519.Verify(pubKey, hash[:], sigBytes) {
		return fmt.Errorf("signature verification failed")
	}
	return nil
}

func extractZip(zr *zip.Reader, destDir string) error {
	for _, f := range zr.File {
		if f.Name == "signature.sig" {
			continue // not needed on disk after verification
		}
		dest := filepath.Join(destDir, filepath.Clean(f.Name))
		// Guard against zip-slip attacks.
		if !strings.HasPrefix(dest, filepath.Clean(destDir)+string(os.PathSeparator)) && dest != filepath.Clean(destDir) {
			return fmt.Errorf("illegal path in package: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(dest)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, rc) //nolint:gosec
		out.Close()
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func collectSubscribeEvents(mf Manifest) []string {
	seen := make(map[string]struct{})
	var out []string
	for _, e := range mf.Extension.Events.Subscribe {
		if _, ok := seen[e]; !ok {
			seen[e] = struct{}{}
			out = append(out, e)
		}
	}
	for _, e := range mf.Contributes.Events {
		if _, ok := seen[e.Subscribe]; !ok {
			seen[e.Subscribe] = struct{}{}
			out = append(out, e.Subscribe)
		}
	}
	return out
}

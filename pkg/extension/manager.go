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

// maxExtractedFileBytes is the per-file decompressed size limit during extraction.
// A zip entry that decompresses beyond this limit is rejected to prevent zip bombs.
const maxExtractedFileBytes = 500 * 1024 * 1024 // 500 MB

// Manager handles install and uninstall of .tabibu extension packages.
// It is the single code path used by both the CLI and the supervisor's
// missing-binary recovery logic.
type Manager struct {
	cfg  config.ExtensionConfig
	repo repo.Repository
}

func NewManager(cfg config.ExtensionConfig, r repo.Repository) *Manager {
	if cfg.RegistryURL != "" && cfg.RegistryPublicKey == "" {
		panic("extension: registry_url is configured but registry_public_key is missing — unsigned packages would be accepted from the registry")
	}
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

	// Verify signature and collect per-file expected hashes before extracting.
	var hashes map[string]string
	if m.cfg.RegistryPublicKey != "" {
		var verifyErr error
		hashes, verifyErr = verifyPackage(zr, m.cfg.RegistryPublicKey)
		if verifyErr != nil {
			return fmt.Errorf("extension install: signature: %w", verifyErr)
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

	if err := extractZip(zr, destDir, hashes); err != nil {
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

	reqPrivs := e.Privileges.Required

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
		Name:               e.Name,
		Version:            e.Version,
		Description:        e.Description,
		Author:             e.Author,
		Category:           e.Category,
		RequiredPrivileges: reqPrivs,
		HasUI:              e.UI.HasUI,
		UIPort:             uiPort,
		StopGracePeriod:    mf.GracePeriod(),
		SubscribeEvents:    subscribeEvents,
		Config:             json.RawMessage(`{}`),
		BinaryPath:         mf.DefaultBinaryPath(),
		InstalledAt:        time.Now(),
		Status:             "installed",
		IsEnabled:          true,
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

// verifyPackage verifies the Ed25519 signature over SHA256SUMS and returns
// the parsed filename→hexhash map for per-file integrity checks during extraction.
// The signature covers SHA256(SHA256SUMS bytes), so every listed file is
// transitively authenticated by the package publisher's private key.
func verifyPackage(zr *zip.Reader, pubKeyB64 string) (map[string]string, error) {
	raw, err := base64.StdEncoding.DecodeString(pubKeyB64)
	if err != nil {
		return nil, fmt.Errorf("decode public key: %w", err)
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("public key must be %d bytes", ed25519.PublicKeySize)
	}
	pubKey := ed25519.PublicKey(raw)

	var sumsBytes []byte
	var sigBytes []byte

	for _, f := range zr.File {
		switch f.Name {
		case "SHA256SUMS":
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			sumsBytes, err = io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return nil, err
			}
		case "signature.sig":
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			encoded, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return nil, err
			}
			sigBytes, err = base64.StdEncoding.DecodeString(strings.TrimSpace(string(encoded)))
			if err != nil {
				return nil, fmt.Errorf("decode signature: %w", err)
			}
		}
	}

	if len(sumsBytes) == 0 {
		return nil, fmt.Errorf("SHA256SUMS not found in package")
	}
	if len(sigBytes) == 0 {
		return nil, fmt.Errorf("signature.sig not found in package")
	}

	hash := sha256.Sum256(sumsBytes)
	if !ed25519.Verify(pubKey, hash[:], sigBytes) {
		return nil, fmt.Errorf("signature verification failed")
	}
	return parseSHA256Sums(sumsBytes), nil
}

// parseSHA256Sums parses a SHA256SUMS file (sha256sum -b format) into a
// filename → lowercase hex-hash map.
func parseSHA256Sums(data []byte) map[string]string {
	hashes := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Format is "<hexhash>  <filename>" (two spaces).
		parts := strings.SplitN(line, "  ", 2)
		if len(parts) == 2 {
			hashes[strings.TrimSpace(parts[1])] = strings.ToLower(strings.TrimSpace(parts[0]))
		}
	}
	return hashes
}

// extractZip extracts all regular files from zr into destDir.
// hashes maps archive path → expected lowercase hex SHA-256; when non-nil,
// each extracted file's hash is verified before the write is committed.
// Pass nil to skip hash verification (dev installs with no public key configured).
func extractZip(zr *zip.Reader, destDir string, hashes map[string]string) error {
	cleanDest := filepath.Clean(destDir) + string(os.PathSeparator)
	for _, f := range zr.File {
		// Skip package metadata files — they are not written to disk.
		if f.Name == "signature.sig" || f.Name == "SHA256SUMS" {
			continue
		}
		dest := filepath.Join(destDir, filepath.Clean(f.Name))
		// Guard against zip-slip attacks.
		if !strings.HasPrefix(dest, cleanDest) && dest != filepath.Clean(destDir) {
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

		hasher := sha256.New()
		lr := &io.LimitedReader{R: rc, N: maxExtractedFileBytes + 1}
		_, err = io.Copy(out, io.TeeReader(lr, hasher))
		out.Close()
		rc.Close()

		if lr.N == 0 {
			_ = os.Remove(dest)
			return fmt.Errorf("file %s exceeds maximum allowed size (%d bytes)", f.Name, maxExtractedFileBytes)
		}
		if err != nil {
			return err
		}
		if hashes != nil {
			expected, listed := hashes[f.Name]
			if !listed {
				_ = os.Remove(dest)
				return fmt.Errorf("file %s is not listed in SHA256SUMS", f.Name)
			}
			if got := fmt.Sprintf("%x", hasher.Sum(nil)); got != expected {
				_ = os.Remove(dest)
				return fmt.Errorf("file %s: SHA-256 mismatch (want %s, got %s)", f.Name, expected, got)
			}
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

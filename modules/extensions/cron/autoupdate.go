package cron

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	pinecron "github.com/BryanMwangi/pine/cron"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/modules/extensions/models"
	"github.com/tabibumrs/tabibu-server/modules/extensions/repo"
	pkgextension "github.com/tabibumrs/tabibu-server/pkg/extension"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// UpdaterConfig is the subset of extension.Config needed by the auto-updater.
type UpdaterConfig struct {
	RegistryURL       string
	RegistryPublicKey string // base64-encoded Ed25519 public key; empty = skip signature check
	AutoUpdate        bool
	DevMode           bool
}

// AutoUpdateJob returns a Pine cron Job that checks the registry for new
// extension versions every interval and reinstalls + restarts any that changed.
// In dev mode, when auto-update is disabled, or when RegistryURL is empty the
// job is a no-op.
func AutoUpdateJob(r repo.Repository, cfg UpdaterConfig, runtime pkgextension.ExtensionRuntime, interval time.Duration) pinecron.Job {
	if cfg.DevMode || !cfg.AutoUpdate || cfg.RegistryURL == "" || runtime == nil {
		return pinecron.Job{
			Fn:   func() error { return nil },
			Time: interval,
		}
	}
	u := &autoUpdater{repo: r, cfg: cfg, runtime: runtime}
	return pinecron.Job{
		Fn:   u.run,
		Time: interval,
	}
}

type autoUpdater struct {
	repo    repo.Repository
	cfg     UpdaterConfig
	runtime pkgextension.ExtensionRuntime
}

// registryRelease is the JSON shape returned by
// GET <registry>/api/v1/extensions/:name/latest
type registryRelease struct {
	Name         string `json:"name"`
	Version      string `json:"version"`
	ManifestHash string `json:"manifest_hash"`
	Signature    string `json:"signature"` // base64-encoded Ed25519 sig over manifest_hash
}

func (u *autoUpdater) run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// A cron sweep, not a client-facing page — pull the whole set (capped at
	// MaxPerPage) rather than the default page size, or an installation with
	// more than one default page of extensions would silently skip checking
	// the later ones for updates.
	page, err := u.repo.ListExtensions(ctx, models.ListFilters{EnabledOnly: true},
		listquery.Params{Page: listquery.DefaultPage, PerPage: listquery.MaxPerPage, Sort: "name", Order: listquery.OrderAsc})
	if err != nil {
		return fmt.Errorf("auto-update: list extensions: %w", err)
	}

	pubKey, err := u.parsePublicKey()
	if err != nil {
		return fmt.Errorf("auto-update: parse public key: %w", err)
	}

	logger.Info(fmt.Sprintf("auto-update: checking %d extensions for updates", len(page.Data)))
	for _, ext := range page.Data {
		if !ext.AutoUpdate {
			continue
		}

		release, err := u.fetchLatest(ctx, ext.Name)
		if err != nil {
			logger.Error(fmt.Sprintf("auto-update: %s: fetch latest: %v", ext.Name, err))
			continue
		}
		if release.Version == ext.Version {
			continue // already current
		}

		if pubKey != nil {
			if err := u.verifySignature(pubKey, release); err != nil {
				logger.Error(fmt.Sprintf("auto-update: %s: signature invalid — skipping: %v", ext.Name, err))
				continue
			}
		}

		// Stop → install new version from registry → start.
		_ = u.runtime.Stop(ctx, ext.Name)

		if err := u.runtime.Install(ctx, ext.Name); err != nil {
			logger.Error(fmt.Sprintf("auto-update: %s: install failed: %v", ext.Name, err))
			// Try to restart the old binary so the extension is not left dead.
			_ = u.runtime.Start(ctx, ext.Name)
			continue
		}

		if err := u.runtime.Start(ctx, ext.Name); err != nil {
			logger.Error(fmt.Sprintf("auto-update: %s: start failed after update: %v", ext.Name, err))
			continue
		}

		if err := u.repo.UpdateExtensionVersion(ctx, ext.Name, release.Version); err != nil {
			logger.Error(fmt.Sprintf("auto-update: %s: version update failed: %v", ext.Name, err))
		}
		logger.Info(fmt.Sprintf("auto-update: %s updated %s → %s", ext.Name, ext.Version, release.Version))
	}
	return nil
}

func (u *autoUpdater) fetchLatest(ctx context.Context, name string) (*registryRelease, error) {
	url := fmt.Sprintf("%s/api/v1/extensions/%s/latest", u.cfg.RegistryURL, name)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("not in registry")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("registry returned %d", resp.StatusCode)
	}
	var r registryRelease
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (u *autoUpdater) parsePublicKey() (ed25519.PublicKey, error) {
	if u.cfg.RegistryPublicKey == "" {
		return nil, nil // signature check disabled
	}
	raw, err := base64.StdEncoding.DecodeString(u.cfg.RegistryPublicKey)
	if err != nil {
		return nil, fmt.Errorf("decode public key: %w", err)
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("public key must be %d bytes, got %d", ed25519.PublicKeySize, len(raw))
	}
	return ed25519.PublicKey(raw), nil
}

func (u *autoUpdater) verifySignature(pubKey ed25519.PublicKey, r *registryRelease) error {
	sig, err := base64.StdEncoding.DecodeString(r.Signature)
	if err != nil {
		return fmt.Errorf("decode signature: %w", err)
	}
	if !ed25519.Verify(pubKey, []byte(r.ManifestHash), sig) {
		return fmt.Errorf("signature verification failed")
	}
	return nil
}

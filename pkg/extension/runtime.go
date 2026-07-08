package extension

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/BryanMwangi/pine/logger"
	"github.com/BurntSushi/toml"
	"github.com/Nexus-Labs-254/Tabibu-Server/config"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/extension/repo"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/auth"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker"
)

// ExtensionRuntime is the interface exposed to the extension HTTP module
// and CLI handlers so they can manage individual extensions after performing
// their own privilege checks.
type ExtensionRuntime interface {
	StartAll(ctx context.Context) error
	StopAll(ctx context.Context)
	Start(ctx context.Context, name string) error
	Stop(ctx context.Context, name string) error
	Install(ctx context.Context, source string) error
	// PortFor returns the EXT_HTTP_PORT allocated for a running extension.
	// Returns (0, false) when the extension is not currently running.
	PortFor(name string) (int, bool)
	// GetCapabilities returns RBAC-filtered capabilities from all running extensions.
	GetCapabilities(ctx context.Context, privileges []string) Capabilities
	// InvokeAction routes an action invocation to the owning extension and returns
	// the result. Returns an error if no extension owns the action ID.
	InvokeAction(ctx context.Context, actionID string, input json.RawMessage) (json.RawMessage, error)
	// PushConfigUpdate sends the updated config to a running extension's stdin.
	// If the extension is not currently running the call is a no-op (the extension
	// will read the new config from the DB on next startup).
	PushConfigUpdate(ctx context.Context, name string, cfg json.RawMessage) error
	// ExtJWTSecret returns the ephemeral HS256 secret used to sign and validate
	// extension WebView JWTs (GET /extensions/:name/token). Generated fresh on
	// each server start; never written to disk. Extensions receive it via
	// EXT_JWT_SECRET injected into their process environment.
	ExtJWTSecret() string
	// ExtAPIKeyOwner returns the extension name that owns the given API key,
	// and reports whether it is a currently-active per-spawn key. Used by the
	// AuthenticateExtAPIKey inline middleware on POST /extensions/:name/token.
	ExtAPIKeyOwner(key string) (string, bool)
	// ActionPrivileges returns the required privilege set for the extension that
	// owns actionID. Returns (nil, false) when no registered extension owns it.
	ActionPrivileges(ctx context.Context, actionID string) ([]string, bool)
}

// ExtensionStatus summarises the live state of an extension process.
type ExtensionStatus struct {
	Name    string `json:"name"`
	Running bool   `json:"running"`
	Port    int    `json:"port,omitempty"`
}

// Deps are the dependencies injected into the Runtime at construction time.
type Deps struct {
	Repo       repo.Repository
	Cfg        config.ExtensionConfig
	Patients   patients.Service
	Broker     broker.Broker
	ServerPort string // e.g. "3080" — extensions always connect via localhost
}

// Runtime is the concrete in-process Extension Runtime.
// It owns the supervisor (process lifecycle), service proxy (domain calls),
// capability registry, and event routing.
type Runtime struct {
	sup           *supervisor
	proxy         *ServiceProxy
	registry      *Registry
	broker        broker.Broker
	cfg           config.ExtensionConfig
	extJWTSecret  string // ephemeral secret for WebView JWTs; injected into extension envs

	// seenExtensions tracks extensions that have had their post-start setup
	// (capability registration + broker subscriptions) performed. Using
	// LoadOrStore to make the first-heartbeat setup idempotent.
	seenExtensions sync.Map
}

var _ ExtensionRuntime = (*Runtime)(nil)

// New constructs a Runtime. Call StartAll after the server is listening.
func New(deps Deps) *Runtime {
	mgr := NewManager(deps.Cfg, deps.Repo)
	proxy := NewServiceProxy(deps.Patients)
	reg := newRegistry()

	extSecret, err := auth.GenerateExtSecret()
	if err != nil {
		panic("extension runtime: cannot generate ext JWT secret: " + err.Error())
	}

	port := deps.ServerPort
	if port == "" {
		port = "8080"
	}
	serverURL := "http://localhost:" + port

	r := &Runtime{
		proxy:        proxy,
		registry:     reg,
		broker:       deps.Broker,
		cfg:          deps.Cfg,
		extJWTSecret: extSecret,
	}

	r.sup = newSupervisor(deps.Cfg, deps.Repo, mgr, func(name string, msg ExtensionMessage) {
		switch msg.Type {
		case MsgServiceReq:
			var req ServiceReqPayload
			if err := json.Unmarshal(msg.Data, &req); err != nil {
				logger.Error(fmt.Sprintf("extension runtime: %s: bad service_req: %v", name, err))
				return
			}
			conn, ok := r.sup.connFor(name)
			if !ok {
				return
			}
			data, err := proxy.Dispatch(context.Background(), req)
			var res ServiceResPayload
			if err != nil {
				res = ServiceResPayload{OK: false, Error: err.Error()}
			} else {
				res = ServiceResPayload{OK: true, Data: data}
			}
			payload, _ := json.Marshal(res)
			_ = conn.Send(RuntimeMessage{
				ID:   msg.ID,
				Type: MsgServiceRes,
				Data: payload,
			})

		case MsgHeartbeat:
			// On first heartbeat: register capabilities and subscribe to events.
			r.onFirstHeartbeat(name)

		case MsgDrainDone:
			logger.Info(fmt.Sprintf("extension runtime: %s: drain complete", name))
		}
	}, extSecret, serverURL)

	return r
}

// manifestFor locates and parses the manifest for any extension — dev or
// installed. Dev extensions store their source dir in supervisor.devDirs;
// installed extensions keep their manifest in the standard data directory.
func (r *Runtime) manifestFor(name string) (Manifest, error) {
	if dir, ok := r.sup.devDirs.Load(name); ok {
		data, err := os.ReadFile(filepath.Join(dir.(string), "manifest.toml"))
		if err != nil {
			return Manifest{}, fmt.Errorf("dev manifest: %w", err)
		}
		var mf Manifest
		_, err = toml.Decode(string(data), &mf)
		return mf, err
	}
	data, err := os.ReadFile(filepath.Join(r.cfg.DataDir, "extensions", name, "manifest.toml"))
	if err != nil {
		return Manifest{}, err
	}
	var mf Manifest
	_, err = toml.Decode(string(data), &mf)
	return mf, err
}

// onFirstHeartbeat is called once per extension (idempotent via seenExtensions).
// It reads the manifest, registers capabilities in the Registry, and
// subscribes to the extension's declared broker topics (Phase 4).
// Works for both installed and dev extensions.
func (r *Runtime) onFirstHeartbeat(name string) {
	if _, seen := r.seenExtensions.LoadOrStore(name, true); seen {
		return
	}

	mf, err := r.manifestFor(name)
	if err != nil {
		logger.Error(fmt.Sprintf("extension runtime: %s: read manifest: %v", name, err))
		return
	}

	// Prefer RequiredPrivileges stored in DB; fall back to the manifest for
	// dev extensions that are not persisted to the database.
	var privReqs []string
	if ext, err := r.sup.repo.GetExtension(context.Background(), name); err == nil {
		privReqs = ext.RequiredPrivileges
	} else {
		privReqs = mf.Extension.Privileges.Required
	}

	r.registry.register(name, mf, privReqs)
	logger.Info(fmt.Sprintf("extension runtime: %s: capabilities registered", name))

	// Phase 4: subscribe to broker events declared in the manifest.
	if r.broker != nil {
		r.subscribeEvents(name, mf)
	}
}

// subscribeEvents subscribes the broker to every topic declared in the manifest
// and routes incoming events to the extension's stdin.
func (r *Runtime) subscribeEvents(extName string, mf Manifest) {
	topics := subscribeTopics(mf)
	for _, topic := range topics {
		err := r.broker.Subscribe(context.Background(), topic, "ext."+extName,
			func(ctx context.Context, msg broker.Message) error {
				conn, ok := r.sup.connFor(extName)
				if !ok {
					return nil // extension stopped; silently drop
				}
				payload, _ := json.Marshal(EventPayload{
					Name:    msg.Topic,
					Payload: json.RawMessage(msg.Payload),
				})
				return conn.Send(RuntimeMessage{Type: MsgEvent, Data: payload})
			},
		)
		if err != nil {
			logger.Error(fmt.Sprintf("extension runtime: %s: subscribe %s: %v", extName, topic, err))
		} else {
			logger.Info(fmt.Sprintf("extension runtime: %s: subscribed to %s", extName, topic))
		}
	}
}

// StartAll starts all enabled extensions. Dev extensions (from DevPaths) are
// started first; they are ephemeral and not persisted to the database. DB-registered
// extensions are started after. Call this once after the HTTP server is listening.
func (r *Runtime) StartAll(ctx context.Context) error {
	for _, dir := range r.cfg.DevPaths {
		if err := r.sup.startDev(ctx, dir); err != nil {
			logger.Error("extension runtime: dev start: " + err.Error())
		}
	}
	r.sup.startAll(ctx)
	return nil
}

// StopAll sends a graceful shutdown signal to every running extension and
// waits up to their grace period for drain acknowledgement.
func (r *Runtime) StopAll(ctx context.Context) {
	r.sup.stopAll(ctx)
}

// Start spawns a single extension by name. Returns an error if the extension
// is not registered in the DB (security gate) or the binary cannot be found
// and reinstallation fails.
func (r *Runtime) Start(ctx context.Context, name string) error {
	ext, err := r.sup.repo.GetExtension(ctx, name)
	if err != nil {
		return fmt.Errorf("extension runtime: start %q: not found in DB", name)
	}
	return r.sup.start(ctx, ext)
}

// Stop sends a graceful shutdown to a single named extension and unregisters
// its capabilities from the Registry.
func (r *Runtime) Stop(ctx context.Context, name string) error {
	r.sup.stop(ctx, name)
	r.registry.unregister(name)
	r.seenExtensions.Delete(name) // allow re-registration on next Start
	return nil
}

// Install installs an extension from a local .tabibu package path or by name
// from the configured registry. After install, Start must be called separately
// to spawn the process.
func (r *Runtime) Install(ctx context.Context, source string) error {
	return r.sup.manager.Install(ctx, source)
}

// PortFor returns the EXT_HTTP_PORT allocated for a running extension.
func (r *Runtime) PortFor(name string) (int, bool) {
	return r.sup.portFor(name)
}

// GetCapabilities returns RBAC-filtered capabilities from all running extensions.
func (r *Runtime) GetCapabilities(ctx context.Context, privileges []string) Capabilities {
	return r.registry.GetCapabilities(ctx, privileges)
}

// InvokeAction routes an action invocation to the owning extension.
func (r *Runtime) InvokeAction(ctx context.Context, actionID string, input json.RawMessage) (json.RawMessage, error) {
	return r.registry.InvokeAction(ctx, actionID, input, r.sup)
}

// PushConfigUpdate sends the updated config map to the running extension's stdin.
// No-op if the extension is not currently running.
func (r *Runtime) PushConfigUpdate(_ context.Context, name string, cfg json.RawMessage) error {
	conn, ok := r.sup.connFor(name)
	if !ok {
		return nil
	}
	payload, _ := json.Marshal(ConfigUpdatePayload{Config: cfg})
	return conn.Send(RuntimeMessage{Type: MsgConfigUpdate, Data: payload})
}

// ExtJWTSecret returns the ephemeral HS256 secret for signing extension WebView
// JWTs. Generated once at construction; never persisted to disk or config.
func (r *Runtime) ExtJWTSecret() string { return r.extJWTSecret }

// ExtAPIKeyOwner returns the extension name that owns the given per-spawn API key.
func (r *Runtime) ExtAPIKeyOwner(key string) (string, bool) { return r.sup.extAPIKeyOwner(key) }

// ActionPrivileges returns the required privilege set for the extension that owns actionID.
func (r *Runtime) ActionPrivileges(_ context.Context, actionID string) ([]string, bool) {
	return r.registry.ActionPrivileges(actionID)
}

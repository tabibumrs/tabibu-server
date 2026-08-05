package extension

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/BryanMwangi/pine/logger"
	"github.com/BurntSushi/toml"
	"github.com/tabibumrs/tabibu-server/config"
	"github.com/tabibumrs/tabibu-server/modules/extensions/models"
	"github.com/tabibumrs/tabibu-server/modules/extensions/repo"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

const (
	backoffBase    = 2 * time.Second
	backoffMax     = 2 * time.Minute
	backoffFactor  = 2
	portRangeStart = 19000 // extension HTTP ports are allocated from this base
)

// supervisor owns the process lifecycle for all running extensions.
type supervisor struct {
	cfg       config.ExtensionConfig
	repo      repo.Repository
	manager   *Manager
	handler   msgHandler
	jwtSecret string // ephemeral WebView JWT secret, injected as EXT_JWT_SECRET
	serverURL string // http://localhost:<port>, injected as EXT_SERVER_URL

	conns     sync.Map // name → *Conn
	ports     sync.Map // name → int
	extKeys   sync.Map // API key → ext name; populated per-spawn, removed on exit
	nextPort  int
	portMu    sync.Mutex
	cancelFns sync.Map // name → context.CancelFunc
	devDirs   sync.Map // name → source dir  (dev extensions only; not persisted to DB)
}

// generateExtAPIKey creates a 32-byte random API key, registers it in
// s.extKeys, and returns it. The caller injects it into the child process's
// environment as EXT_API_KEY — no file is written.
func (s *supervisor) generateExtAPIKey(extName string) string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		logger.Error(fmt.Sprintf("extension supervisor: %s: generate api key: %v", extName, err))
		return ""
	}
	key := hex.EncodeToString(b)
	s.extKeys.Store(key, extName)
	return key
}

// extAPIKeyOwner returns the extension name that owns key, if it is a currently-registered
// extension API key. The second return is false when the key is unknown or revoked.
func (s *supervisor) extAPIKeyOwner(key string) (string, bool) {
	v, ok := s.extKeys.Load(key)
	if !ok {
		return "", false
	}
	return v.(string), true
}

// msgHandler processes unsolicited messages from an extension (events,
// heartbeats, service requests). Wired by the runtime in Phase 1d.
type msgHandler func(name string, msg ExtensionMessage)

func newSupervisor(cfg config.ExtensionConfig, r repo.Repository, m *Manager, h msgHandler, jwtSecret, serverURL string) *supervisor {
	return &supervisor{
		cfg:       cfg,
		repo:      r,
		manager:   m,
		handler:   h,
		jwtSecret: jwtSecret,
		serverURL: serverURL,
		nextPort:  portRangeStart,
	}
}

// startAll starts all enabled extensions found in the DB.
func (s *supervisor) startAll(ctx context.Context) {
	// Internal startup sweep, not a client-facing page — pull the whole set
	// (capped at MaxPerPage) rather than the default page size, or an
	// installation with more than one default page of extensions would
	// silently skip starting the later ones.
	page, err := s.repo.ListExtensions(ctx, models.ListFilters{EnabledOnly: true},
		listquery.Params{Page: listquery.DefaultPage, PerPage: listquery.MaxPerPage, Sort: "name", Order: listquery.OrderAsc})
	if err != nil {
		logger.Error("extension supervisor: list extensions: " + err.Error())
		return
	}
	for _, ext := range page.Data {
		go func(e models.Extension) {
			if err := s.start(ctx, e); err != nil {
				logger.Error(fmt.Sprintf("extension supervisor: %s: start: %v", e.Name, err))
			}
		}(ext)
	}
}

// stopAll sends a graceful shutdown to every running extension and waits until
// each one has exited (conn removed) or the 35-second deadline is reached.
// Returns immediately when no extensions are running.
func (s *supervisor) stopAll(ctx context.Context) {
	var names []string
	s.conns.Range(func(key, _ any) bool {
		name := key.(string)
		names = append(names, name)
		s.sendShutdown(name, 30)
		return true
	})
	if len(names) == 0 {
		return
	}

	deadline := time.NewTimer(35 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-deadline.C:
			return
		case <-ticker.C:
			allStopped := true
			for _, name := range names {
				if _, running := s.conns.Load(name); running {
					allStopped = false
					break
				}
			}
			if allStopped {
				return
			}
		}
	}
}

// start spawns a single extension process. It reinstalls the binary from the
// registry if the binary is missing on disk (security gate: only extensions in
// the DB can run).
func (s *supervisor) start(ctx context.Context, ext models.Extension) error {
	binary := filepath.Join(s.cfg.DataDir, "extensions", ext.Name, ext.BinaryPath)
	if _, err := os.Stat(binary); os.IsNotExist(err) {
		logger.Info(fmt.Sprintf("extension supervisor: %s: binary missing, reinstalling", ext.Name))
		if err := s.manager.Install(ctx, ext.Name); err != nil {
			logger.Error(fmt.Sprintf("extension supervisor: %s: reinstall: %v", ext.Name, err))
			return fmt.Errorf("reinstall: %w", err)
		}
	}

	childCtx, cancel := context.WithCancel(ctx)
	s.cancelFns.Store(ext.Name, cancel)

	go s.spawn(childCtx, ext, binary)
	return nil
}

// stop sends shutdown to a single extension and removes its Conn.
func (s *supervisor) stop(ctx context.Context, name string) {
	gracePeriod := 30
	if conn, ok := s.connFor(name); ok {
		s.sendShutdown(name, gracePeriod)
		// Give the extension its grace period before force-killing.
		select {
		case <-ctx.Done():
		case <-time.After(time.Duration(gracePeriod+5) * time.Second):
		}
		_ = conn
	}
	if cancel, ok := s.cancelFns.Load(name); ok {
		cancel.(context.CancelFunc)()
		s.cancelFns.Delete(name)
	}
	s.conns.Delete(name)
	s.ports.Delete(name)
}

// startDev spawns a dev extension directly from its source directory without
// writing anything to the database. The source dir must contain a manifest.toml
// and a compiled binary at the path declared in [runtime].binary.
// Dev extensions are ephemeral: they are not visible to ListExtensions and
// disappear when the server stops.
func (s *supervisor) startDev(ctx context.Context, dir string) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("extension supervisor: dev: resolve path %s: %w", dir, err)
	}

	data, err := os.ReadFile(filepath.Join(abs, "manifest.toml"))
	if err != nil {
		return fmt.Errorf("extension supervisor: dev: read manifest in %s: %w", abs, err)
	}
	var mf Manifest
	if _, err := toml.Decode(string(data), &mf); err != nil {
		return fmt.Errorf("extension supervisor: dev: parse manifest in %s: %w", abs, err)
	}
	if mf.Extension.Name == "" {
		return fmt.Errorf("extension supervisor: dev: %s: extension.name is required", abs)
	}

	name := mf.Extension.Name
	s.devDirs.Store(name, abs) // so onFirstHeartbeat can locate the manifest

	// Build an in-memory extension record — just enough for spawn's env setup.
	ext := models.Extension{
		Name:            name,
		StopGracePeriod: mf.GracePeriod(),
	}

	binaryRel := mf.Runtime.Binary
	if binaryRel == "" {
		binaryRel = filepath.Join("bin", name)
	}
	binary := filepath.Join(abs, binaryRel)

	childCtx, cancel := context.WithCancel(ctx)
	s.cancelFns.Store(name, cancel)
	go s.spawn(childCtx, ext, binary)

	logger.Info(fmt.Sprintf("extension supervisor: dev %s started from %s", name, abs))
	return nil
}

// spawn runs the extension binary and restarts it with exponential backoff on
// unexpected exit. It exits when ctx is cancelled (i.e. the extension is stopped).
func (s *supervisor) spawn(ctx context.Context, ext models.Extension, binary string) {
	backoff := backoffBase
	for {
		if ctx.Err() != nil {
			return
		}

		port := s.allocatePort(ext.Name)
		logWriter := s.logWriter(ext.Name)
		dataDir := filepath.Join(s.cfg.DataDir, "extensions", ext.Name)
		_ = os.MkdirAll(dataDir, 0o750)

		// Fresh API key per spawn — revoked when the process exits.
		apiKey := s.generateExtAPIKey(ext.Name)

		cmd := exec.CommandContext(ctx, binary)
		_, isDev := s.devDirs.Load(ext.Name)
		cmd.Env = []string{
			"EXT_NAME=" + ext.Name,
			"EXT_HTTP_PORT=" + strconv.Itoa(port),
			"EXT_DATA_DIR=" + dataDir,
			"EXT_DEV=" + boolEnv(isDev),
			"EXT_JWT_SECRET=" + s.jwtSecret,
			"EXT_SERVER_URL=" + s.serverURL,
			"EXT_API_KEY=" + apiKey,
		}

		stdin, err := cmd.StdinPipe()
		if err != nil {
			logger.Error(fmt.Sprintf("extension supervisor: %s: stdin pipe: %v", ext.Name, err))
			s.extKeys.Delete(apiKey)
			return
		}
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			logger.Error(fmt.Sprintf("extension supervisor: %s: stdout pipe: %v", ext.Name, err))
			s.extKeys.Delete(apiKey)
			return
		}
		cmd.Stderr = logWriter

		if err := cmd.Start(); err != nil {
			logger.Error(fmt.Sprintf("extension supervisor: %s: start: %v", ext.Name, err))
			s.extKeys.Delete(apiKey)
			logWriter.Close()
			sleep(ctx, backoff)
			backoff = min(backoff*backoffFactor, backoffMax)
			continue
		}

		_ = s.repo.SetExtensionStatus(ctx, ext.Name, "running")
		logger.Info(fmt.Sprintf("extension supervisor: %s pid=%d started", ext.Name, cmd.Process.Pid))

		conn := NewConn(stdin, stdout, func(msg ExtensionMessage) {
			if s.handler != nil {
				s.handler(ext.Name, msg)
			}
		})
		s.conns.Store(ext.Name, conn)

		waitErr := cmd.Wait()
		// Revoke the key immediately — a new one is issued on the next spawn.
		s.extKeys.Delete(apiKey)

		if waitErr != nil && ctx.Err() == nil {
			logger.Error(fmt.Sprintf("extension supervisor: %s exited unexpectedly: %v — restarting in %s", ext.Name, waitErr, backoff))
			s.conns.Delete(ext.Name)
			logWriter.Close()
			_ = s.repo.SetExtensionStatus(ctx, ext.Name, "crashed")
			sleep(ctx, backoff)
			backoff = min(backoff*backoffFactor, backoffMax)
			continue
		}

		// Clean exit or context cancelled.
		s.conns.Delete(ext.Name)
		logWriter.Close()
		_ = s.repo.SetExtensionStatus(ctx, ext.Name, "stopped")
		return
	}
}

func (s *supervisor) sendShutdown(name string, gracePeriod int) {
	conn, ok := s.connFor(name)
	if !ok {
		return
	}
	payload, _ := json.Marshal(ShutdownPayload{GraceSeconds: gracePeriod})
	_ = conn.Send(RuntimeMessage{Type: MsgShutdown, Data: payload})
}

func (s *supervisor) connFor(name string) (*Conn, bool) {
	v, ok := s.conns.Load(name)
	if !ok {
		return nil, false
	}
	return v.(*Conn), true
}

// portFor returns the allocated HTTP port for a running extension.
func (s *supervisor) portFor(name string) (int, bool) {
	v, ok := s.ports.Load(name)
	if !ok {
		return 0, false
	}
	return v.(int), true
}

func (s *supervisor) allocatePort(name string) int {
	if v, ok := s.ports.Load(name); ok {
		return v.(int)
	}
	s.portMu.Lock()
	port := s.nextPort
	s.nextPort++
	s.portMu.Unlock()
	s.ports.Store(name, port)
	return port
}

func (s *supervisor) logWriter(name string) *os.File {
	logDir := filepath.Join(s.cfg.DataDir, "extensions", name, "logs")
	_ = os.MkdirAll(logDir, 0o755)
	f, err := os.OpenFile(filepath.Join(logDir, "extension.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return os.Stderr
	}
	return f
}

func boolEnv(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

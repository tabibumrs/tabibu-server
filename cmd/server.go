package cmd

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"fmt"
	"github.com/tabibumrs/tabibu-server/modules/dashboard"
	"github.com/tabibumrs/tabibu-server/modules/files"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/cors"
	"github.com/BryanMwangi/pine/limiter"
	"github.com/BryanMwangi/pine/logger"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/spf13/viper"

	"github.com/tabibumrs/tabibu-server/config"
	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/admin"
	"github.com/tabibumrs/tabibu-server/modules/billing"
	"github.com/tabibumrs/tabibu-server/modules/clinical"
	"github.com/tabibumrs/tabibu-server/modules/concepts"
	"github.com/tabibumrs/tabibu-server/modules/extensions"
	extensionrepo "github.com/tabibumrs/tabibu-server/modules/extensions/repo"
	"github.com/tabibumrs/tabibu-server/modules/forms"
	"github.com/tabibumrs/tabibu-server/modules/inventory"
	"github.com/tabibumrs/tabibu-server/modules/notifications"
	"github.com/tabibumrs/tabibu-server/modules/orders"
	"github.com/tabibumrs/tabibu-server/modules/patients"
	"github.com/tabibumrs/tabibu-server/modules/persons"
	"github.com/tabibumrs/tabibu-server/modules/visits"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/broker"
	brokerKafka "github.com/tabibumrs/tabibu-server/pkg/broker/providers/kafka"
	brokerRabbitMQ "github.com/tabibumrs/tabibu-server/pkg/broker/providers/rabbitmq"
	brokerSQLite "github.com/tabibumrs/tabibu-server/pkg/broker/providers/watermillsqlite"
	pkgcron "github.com/tabibumrs/tabibu-server/pkg/cron"
	pkgextension "github.com/tabibumrs/tabibu-server/pkg/extension"
	"github.com/tabibumrs/tabibu-server/pkg/logging"
	"github.com/tabibumrs/tabibu-server/pkg/metrics"
	"github.com/tabibumrs/tabibu-server/pkg/netstatus"
	"github.com/tabibumrs/tabibu-server/pkg/notify"
	"github.com/tabibumrs/tabibu-server/pkg/notify/providers/expo"
	"github.com/tabibumrs/tabibu-server/pkg/notify/providers/postal"
	notifySES "github.com/tabibumrs/tabibu-server/pkg/notify/providers/ses"
	"github.com/tabibumrs/tabibu-server/pkg/notify/providers/twilio"
	"github.com/tabibumrs/tabibu-server/pkg/notify/realtime"
	"github.com/tabibumrs/tabibu-server/pkg/offline"
	"github.com/tabibumrs/tabibu-server/pkg/rbac"
	"github.com/tabibumrs/tabibu-server/pkg/storage"
	localstore "github.com/tabibumrs/tabibu-server/pkg/storage/providers/local"
	miniostore "github.com/tabibumrs/tabibu-server/pkg/storage/providers/minio"
	s3store "github.com/tabibumrs/tabibu-server/pkg/storage/providers/s3"
)

// Run starts the Tabibu HTTP server with the provided config. It is called by
// the CLI's `tabibu server start` command. The config is loaded once before
// Run is called; viper.WatchConfig() inside Run handles hot-reload of settings
// that don't require a full restart (api_keys, super_admin_email, allowed_origin).
func Run(ctx context.Context, cfg *config.Config, ready chan struct{}) error {
	logger.Init(cfg.Server.LogLocation+logging.ServerLogFilename, 1000)
	// Structured request-access log — separate JSON file from Pine's own
	// unstructured tabibu-server.log (different format, different purpose).
	structuredLogger, accessLogCloser, err := logging.New(cfg.Server.LogLocation)
	if err != nil {
		return fmt.Errorf("server: init access log: %w", err)
	}
	defer accessLogCloser.Close()

	// SIGHUP handler: replace the running process with a fresh copy of itself
	// (same PID, re-reads config). Used by `tabibu server restart` locally and
	// by the POST /v1/api/server/restart endpoint for remote callers.
	sighup := make(chan os.Signal, 1)
	signal.Notify(sighup, syscall.SIGHUP)
	go func() {
		for range sighup {
			logger.Info("Server restarting (SIGHUP received)...")
			exe, err := os.Executable()
			if err != nil {
				logger.Error("server: restart: get executable: ", err.Error())
				continue
			}
			// syscall.Exec replaces the current process image in-place — same
			// PID, fresh config read, no fork. Existing connections are dropped.
			if err := syscall.Exec(exe, os.Args, os.Environ()); err != nil {
				logger.Error("server: restart: exec: ", err.Error())
			}
		}
	}()

	// Network monitor — tracks connectivity state for all offline wrappers.
	netmon := netstatus.New()
	go netmon.Start(ctx)

	database, err := db.Connect(cfg.DB)
	if err != nil {
		return fmt.Errorf("server: connect to database: %w", err)
	}
	metrics.RegisterGORMCallbacks(database.ORM)
	// Connection-pool stats (open/in-use/idle/max, waits) on /metrics, and a
	// ping the admin metrics socket's sampler reports as database "up".
	if sqlDB, err := database.ORM.DB(); err == nil {
		prometheus.MustRegister(collectors.NewDBStatsCollector(sqlDB, "tabibu"))
		metrics.Live.SetDBPinger(sqlDB.PingContext)
	}

	// Offline queue — shared watermill-sqlite bus.
	offlineQ, err := offline.New(database.SQLite, cfg.Offline.MaxRetries, cfg.Offline.RetryInterval)
	if err != nil {
		return fmt.Errorf("server: init offline queue: %w", err)
	}

	emailSender, err := newEmailSender(ctx, cfg.Email, offlineQ, netmon)
	if err != nil {
		return fmt.Errorf("server: init email sender: %w", err)
	}

	smsSender, err := newSMSSender(cfg.SMS, offlineQ, netmon)
	if err != nil {
		return fmt.Errorf("server: init SMS sender: %w", err)
	}

	pushSender, err := newPushSender(cfg.Push, offlineQ, netmon)
	if err != nil {
		return fmt.Errorf("server: init push sender: %w", err)
	}

	objectStore, err := newObjectStore(ctx, cfg.Storage, cfg.Server.PublicBaseURL, offlineQ, netmon)
	if err != nil {
		return fmt.Errorf("server: init object store: %w", err)
	}

	messageBroker, err := newBroker(cfg.Broker, database.SQLite, offlineQ, netmon)
	if err != nil {
		return fmt.Errorf("server: init message broker: %w", err)
	}

	go offlineQ.Run(ctx)

	deps := module.Deps{
		DB:        database,
		Email:     emailSender,
		SMS:       smsSender,
		Push:      pushSender,
		Store:     objectStore,
		Broker:    messageBroker,
		NetStatus: netmon,
		Dev:       cfg.Server.Dev,
	}

	deps.Auth = module.AuthDeps{
		Middleware:      middlewares.Authenticate(cfg.Auth.JWTSecret),
		SuperAdminEmail: cfg.Auth.SuperAdminEmail,
		JWTSecret:       cfg.Auth.JWTSecret,
		TokenTTL:        cfg.Auth.TokenTTL,
		APIKeys:         &cfg.APIKeys,
	}

	// personsModule is built before adminModule so admin.Deps{Persons: ...}
	// can forward self-service person-field edits (UpdateUser). deps.Auth.RBAC
	// doesn't exist yet, so it's backfilled via SetRBAC once adminModule
	// (which bootstraps RBAC) is built.
	personsModule := persons.New(deps)
	adminModule := admin.New(deps, admin.Config{
		LogLocation:  cfg.Server.LogLocation,
		DBURL:        cfg.DB.URL,
		BackupConfig: cfg.Backup,
	}, admin.Deps{Persons: personsModule.Service()})
	deps.Auth.RBAC = rbac.New(adminModule)
	adminModule.SetRBAC(deps.Auth.RBAC)
	personsModule.SetRBAC(deps.Auth.RBAC)

	// Hub is the realtime WebSocket registry (design.md §15) — needs
	// deps.Auth.RBAC (set above) for per-record ACL on opted-in broadcasts.
	// Shared via deps.Realtime for point-to-point sends, and passed
	// explicitly to notifications.New below, which needs the concrete *Hub
	// (not just RealtimeSender) to mount the WebSocket route itself.
	hub := realtime.NewHub(deps.Auth.RBAC)
	deps.Realtime = hub

	// concepts/visits/clinical are constructed as named locals, in dependency
	// order, rather than inline in the mods slice below — clinical needs
	// concepts.Service and visits.Service, and visits needs patients.Service
	// (design.md §4's per-module Deps-struct cross-module wiring convention).
	conceptsModule := concepts.New(deps, cfg.Concepts, cfg.ConfigFilePath)
	patientsModule := patients.New(deps, patients.Deps{Persons: personsModule.Service()})
	visitsModule := visits.New(deps, visits.Deps{Patients: patientsModule.Service(), Concepts: conceptsModule.Service()})
	clinicalModule := clinical.New(deps, clinical.Deps{Concepts: conceptsModule.Service(), Visits: visitsModule.Service()})
	// inventory → orders → billing: inventory owns the full catalog (drugs,
	// orderables) and stock, with no cross-module dependencies of its own,
	// so it's constructed first. orders' repo.Repository method signatures
	// depend on inventory.Service (catalog lookups + informational stock
	// checks at order creation), so orders is constructed next. billing
	// depends on orders.Service only; inventory and billing don't depend on
	// each other.
	filesModule := files.New(deps)
	inventoryModule := inventory.New(deps, inventory.Deps{Files: filesModule.Service()})
	ordersModule := orders.New(deps, orders.Deps{Patients: patientsModule.Service(), Visits: visitsModule.Service(), Concepts: conceptsModule.Service(), Inventory: inventoryModule.Service()})
	billingModule := billing.New(deps, billing.Deps{Orders: ordersModule.Service(), Visits: visitsModule.Service()})

	extRuntime := pkgextension.New(pkgextension.Deps{
		Repo:       extensionrepo.New(deps.DB),
		Cfg:        cfg.Extension,
		Patients:   patientsModule,
		Broker:     messageBroker,
		ServerPort: cfg.Server.Port,
	})

	app := pine.New(pine.Config{
		WriteTimeout: 100 * time.Second,
		BodyLimit:    int64(cfg.Storage.MaxUploadSize),
	})

	app.Use(cors.New(cors.Config{
		AllowedOrigins:   []string{cfg.Server.AllowedOrigin},
		AllowedHeaders:   "Origin, Content-Type, Authorization",
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Request ID/logging/metrics run before the rate limiter and file-size
	// check so every request, including rejected ones, is logged and counted
	// — this also covers 404/405 since Pine wraps its fallback handlers with
	// global middleware only.
	app.Use(middlewares.RequestID())
	app.Use(middlewares.RequestLogger(structuredLogger))
	app.Use(middlewares.Metrics())

	app.Use(limiter.New(limiter.Config{
		MaxRequests: 100,
		Window:      time.Second,
		ShowHeader:  false,
	}))

	app.Use(middlewares.CheckFileSize(cfg.Storage))

	app.Get("/health", func(c *pine.Ctx) error {
		sqlDB, err := database.ORM.DB()
		if err != nil || sqlDB.PingContext(c.Context()) != nil {
			return c.Status(http.StatusServiceUnavailable).JSON(map[string]string{"status": "unhealthy"})
		}
		return c.JSON(map[string]string{"status": "ok"})
	})

	// Public by default for Prometheus; [metrics] token, when set, requires
	// a matching bearer token (constant-time compare — no user session, so
	// scrapers don't need accounts).
	metricsToken := []byte(cfg.Metrics.Token)
	app.Get("/metrics", func(c *pine.Ctx) error {
		if len(metricsToken) > 0 {
			got := []byte(strings.TrimPrefix(c.Header("Authorization"), "Bearer "))
			if subtle.ConstantTimeCompare(got, metricsToken) != 1 {
				return apierr.Error(c, apierr.CodeUnauthorized)
			}
		}
		promhttp.Handler().ServeHTTP(c.Response.Unwrap(), c.Request)
		return nil
	})

	// Serves local storage's files back for local.go's URL() (only registered
	// when local is the configured provider — minio/s3's URL() returns a
	// presigned link directly, so this would be dead surface area otherwise).
	// Gated by session auth, not a signed/expiring link — see local.go's
	// URL() doc comment.
	if cfg.Storage.Provider == "" || cfg.Storage.Provider == "local" {
		storageGroup := app.Group("/storage", deps.Auth.Middleware)
		storageGroup.Get("/*", func(c *pine.Ctx) error {
			decoded, err := url.QueryUnescape(c.Request.URL.Path)
			if err != nil {
				return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid path"})
			}
			key := strings.TrimPrefix(decoded, "/storage/")
			rc, err := objectStore.Get(c.Context(), key)
			if err != nil {
				return c.Status(http.StatusNotFound).JSON(map[string]string{"error": "not found"})
			}
			f, ok := rc.(*os.File)
			if !ok {
				rc.Close()
				return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": "unexpected object type"})
			}
			path := f.Name()
			rc.Close()
			return c.StreamFile(path)
		})
	}

	v1 := app.Group("/v1")
	// /v1/api is gated by API-key auth only (no JWT required) — intended for
	// the CLI and future SDKs. Modules opt in by implementing APIModule.
	v1api := app.Group("/v1/api", middlewares.AuthenticateAPIKey(&cfg.APIKeys))

	// Server control routes — registered here, not via a module, since
	// they're server infrastructure not domain logic. Remote mode uses these
	// via API key; local mode uses the PID file instead (cli/server.go).
	//
	// Stop mirrors SIGTERM's shutdown sequence (ServeShutDown + DB/broker
	// cleanup) via closures over the variables already in scope.
	v1api.Post("/server/stop", func(c *pine.Ctx) error {
		go func() {
			time.Sleep(100 * time.Millisecond) // let the response reach the client
			timeout, cancel := context.WithTimeout(context.Background(), 40*time.Second)
			defer cancel()
			if err := gracefulShutdown(timeout, database, messageBroker); err != nil {
				logger.Error("server stop: ", err.Error())
			}
			extRuntime.StopAll(timeout)
			_ = app.ServeShutDown(timeout)
		}()
		return c.JSON(map[string]string{"status": "shutting down"})
	})
	// Restart: sends SIGHUP to self; the SIGHUP goroutine above handles it by
	// calling syscall.Exec to replace the process in-place (same PID, fresh
	// config read, existing connections dropped).
	v1api.Post("/server/restart", func(c *pine.Ctx) error {
		go func() {
			time.Sleep(100 * time.Millisecond)
			_ = syscall.Kill(os.Getpid(), syscall.SIGHUP)
		}()
		return c.JSON(map[string]string{"status": "restarting"})
	})

	mods := []module.Module{
		adminModule,
		patientsModule,
		billingModule,
		clinicalModule,
		conceptsModule,
		forms.New(deps),
		inventoryModule,
		ordersModule,
		personsModule,
		visitsModule,
		notifications.New(deps, hub, cfg.Notifications),
		extensions.New(deps, cfg.Extension, extRuntime),
		filesModule,
		dashboard.New(deps),
	}

	cronRunner := pkgcron.New()
	for _, mod := range mods {
		mod.RegisterRoutes(v1)
		if am, ok := mod.(module.APIModule); ok {
			am.RegisterAPIRoutes(v1api)
		}
		if sm, ok := mod.(module.SubscribingModule); ok {
			sm.RegisterSubscriptions(ctx, messageBroker)
		}
		if cm, ok := mod.(module.CronModule); ok {
			cm.RegisterJobs(cronRunner)
		}
	}
	cronRunner.Start()
	go func() { _ = extRuntime.StartAll(ctx) }()

	// Subscribe the realtime hub after the mods loop so every module has
	// already registered its topics. Never fails startup — a broker that
	// isn't reachable yet only degrades realtime broadcast (see Hub.Subscribe).
	hub.Subscribe(ctx, messageBroker)

	// Hot-reload: when tabibu.toml changes on disk, re-read settings that
	// don't require a full restart. The api_keys pointer in AuthDeps already
	// references cfg.APIKeys, so the next request after a Viper re-read will
	// see the updated key list without any restart.
	viper.WatchConfig()

	ch := make(chan error, 1)
	go func() {
		close(ready)
		ch <- app.Start(":" + cfg.Server.Port)
	}()

	select {
	case <-ctx.Done():
		logger.Info("Server shutting down gracefully...")
		timeout, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		extRuntime.StopAll(timeout)
		if err := gracefulShutdown(timeout, database, messageBroker); err != nil {
			logger.Error("Error during shutdown: ", err.Error())
		}
		if err := app.ServeShutDown(ctx); err != nil {
			logger.Error("Error stopping server: ", err.Error())
		}

	case err := <-ch:
		if err != nil {
			return fmt.Errorf("server: %w", err)
		}
	}

	close(ch)
	logger.Success("Server stopped")
	return nil
}

func newBroker(cfg config.BrokerConfig, sqliteDB *sql.DB, q *offline.Queue, mon *netstatus.Monitor) (broker.Broker, error) {
	switch cfg.Provider {
	case "", "sqlite":
		return brokerSQLite.New(sqliteDB)
	case "rabbitmq":
		if cfg.URL == "" {
			return nil, fmt.Errorf("rabbitmq requires broker.url")
		}
		return brokerRabbitMQ.New(cfg.URL, cfg.MaxRetries, q, mon)
	case "kafka":
		if cfg.URL == "" {
			return nil, fmt.Errorf("kafka requires broker.url")
		}
		return brokerKafka.New(cfg.URL, cfg.MaxRetries, q, mon), nil
	default:
		return nil, fmt.Errorf("unknown broker provider %q", cfg.Provider)
	}
}

func newEmailSender(ctx context.Context, cfg config.EmailConfig, q *offline.Queue, mon *netstatus.Monitor) (notify.EmailSender, error) {
	switch cfg.Provider {
	case "", "disabled", "none":
		return nil, nil
	case "postal":
		if cfg.PostalURL == "" || cfg.PostalAPIKey == "" || cfg.From == "" {
			return nil, fmt.Errorf("postal requires email.postal_url, email.postal_api_key, and email.from")
		}
		return postal.New(cfg.PostalURL, cfg.PostalAPIKey, cfg.From, q, mon), nil
	case "ses":
		if cfg.SESAccessKey == "" || cfg.SESSecretKey == "" || cfg.SESRegion == "" || cfg.From == "" {
			return nil, fmt.Errorf("ses requires email.ses_access_key, email.ses_secret_key, and email.ses_region")
		}
		return notifySES.New(ctx, cfg.SESRegion, cfg.From, cfg.SESAccessKey, cfg.SESSecretKey, q, mon)
	default:
		return nil, fmt.Errorf("unknown email provider %q", cfg.Provider)
	}
}

func newSMSSender(cfg config.SMSConfig, q *offline.Queue, mon *netstatus.Monitor) (notify.SMSSender, error) {
	switch cfg.Provider {
	case "", "disabled", "none":
		return nil, nil
	case "twilio":
		if cfg.TwilioAccountSID == "" || cfg.TwilioAuthToken == "" || cfg.TwilioFrom == "" {
			return nil, fmt.Errorf("twilio requires email.twilio_account_sid, email.twilio_auth_token, and email.twilio_from")
		}
		return twilio.New(cfg.TwilioAccountSID, cfg.TwilioAuthToken, cfg.TwilioFrom, q, mon), nil
	default:
		return nil, fmt.Errorf("unknown SMS provider %q", cfg.Provider)
	}
}

func newPushSender(cfg config.PushConfig, q *offline.Queue, mon *netstatus.Monitor) (notify.PushSender, error) {
	switch cfg.Provider {
	case "", "expo":
		return expo.New(q, mon), nil
	default:
		return nil, fmt.Errorf("unknown push provider %q", cfg.Provider)
	}
}

func newObjectStore(ctx context.Context, cfg config.StorageConfig, publicBaseURL string, q *offline.Queue, mon *netstatus.Monitor) (storage.ObjectStore, error) {
	switch cfg.Provider {
	case "", "local":
		return localstore.New(cfg.LocalStorageDir, publicBaseURL)
	case "minio":
		if cfg.Endpoint == "" || cfg.AccessKey == "" || cfg.SecretKey == "" || cfg.Bucket == "" {
			return nil, fmt.Errorf("minio requires storage.endpoint, storage.access_key, storage.secret_key, and storage.bucket")
		}
		return miniostore.New(cfg.Endpoint, cfg.AccessKey, cfg.SecretKey, cfg.Bucket, cfg.UseSSL, cfg.CDNBaseURL, q, mon, cfg.LocalStorageDir)
	case "s3":
		if cfg.Bucket == "" || cfg.Region == "" || cfg.AccessKey == "" || cfg.SecretKey == "" {
			return nil, fmt.Errorf("s3 requires storage.bucket, storage.region, storage.access_key, and storage.secret_key")
		}
		return s3store.New(ctx, cfg.Region, cfg.Bucket, cfg.AccessKey, cfg.SecretKey, cfg.CDNBaseURL, q, mon, cfg.LocalStorageDir)
	default:
		return nil, fmt.Errorf("unknown storage provider %q", cfg.Provider)
	}
}

func gracefulShutdown(_ context.Context, database *db.DB, messageBroker broker.Broker) error {
	logger.Info("Closing database connection...")
	database.Close()
	logger.Success("Database connection closed.")
	logger.Info("Closing message broker connection...")
	if err := messageBroker.Close(); err != nil {
		logger.Error("Error closing broker: ", err.Error())
	} else {
		logger.Success("Message broker connection closed.")
	}
	return nil
}

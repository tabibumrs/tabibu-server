package cmd

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/cors"
	"github.com/BryanMwangi/pine/limiter"
	"github.com/BryanMwangi/pine/logger"
	"github.com/Nexus-Labs-254/Tabibu-Server/config"
	"github.com/Nexus-Labs-254/Tabibu-Server/db"
	"github.com/Nexus-Labs-254/Tabibu-Server/middlewares"
	module "github.com/Nexus-Labs-254/Tabibu-Server/modules"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/admin"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/billing"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/clinical"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/concepts"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/forms"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/inventory"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/notifications"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/orders"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/persons"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/pharmacy"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/visits"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker"
	brokerKafka "github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker/providers/kafka"
	brokerRabbitMQ "github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker/providers/rabbitmq"
	brokerSQLite "github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker/providers/watermillsqlite"
	pkgcron "github.com/Nexus-Labs-254/Tabibu-Server/pkg/cron"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/netstatus"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify/providers/expo"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify/providers/postal"
	notifySES "github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify/providers/ses"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify/providers/twilio"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/offline"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/rbac"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/storage"
	miniostore "github.com/Nexus-Labs-254/Tabibu-Server/pkg/storage/providers/minio"
	s3store "github.com/Nexus-Labs-254/Tabibu-Server/pkg/storage/providers/s3"
)

func Run(ctx context.Context) {
	cfg := config.Load()

	logger.Init(cfg.Server.LogLocation+"tabibu-server.log", 1000)

	database, err := db.Connect(cfg.DB)
	if err != nil {
		logger.Error("Failed to connect to database: ", err.Error())
		return
	}

	// Network monitor — tracks connectivity state for all offline wrappers.
	netmon := netstatus.New()
	go netmon.Start(ctx)

	// Offline queue — shared watermill-sqlite bus using the always-present SQLite
	// connection from db.Connect. Each provider registers its own handler below.
	offlineQ, err := offline.New(database.SQLite, cfg.Offline.MaxRetries, cfg.Offline.RetryInterval)
	if err != nil {
		logger.Error("Failed to init offline queue: ", err.Error())
		return
	}

	emailSender, err := newEmailSender(ctx, cfg.Email, offlineQ, netmon)
	if err != nil {
		logger.Error("Failed to init email sender: ", err.Error())
		return
	}

	smsSender, err := newSMSSender(cfg.SMS, offlineQ, netmon)
	if err != nil {
		logger.Error("Failed to init SMS sender: ", err.Error())
		return
	}

	pushSender, err := newPushSender(cfg.Push, offlineQ, netmon)
	if err != nil {
		logger.Error("Failed to init push sender: ", err.Error())
		return
	}

	objectStore, err := newObjectStore(ctx, cfg.Storage, offlineQ, netmon, cfg.Offline.StorageTempDir)
	if err != nil {
		logger.Error("Failed to init object store: ", err.Error())
		return
	}

	messageBroker, err := newBroker(cfg.Broker, database.SQLite, offlineQ, netmon)
	if err != nil {
		logger.Error("Failed to init message broker: ", err.Error())
		return
	}

	// Start the offline router — all handlers were registered by the provider
	// New() calls above; this must start AFTER all providers are initialised.
	go offlineQ.Run(ctx)

	deps := module.Deps{
		DB:        database,
		Email:     emailSender,
		SMS:       smsSender,
		Push:      pushSender,
		Store:     objectStore,
		Broker:    messageBroker,
		NetStatus: netmon,
	}

	// Auth middleware validates JWTs for every module's protected routes.
	// admin is constructed first so its repo can back the RBAC checker —
	// every other module (including admin itself) then gets the completed
	// deps.Auth when it's built below.
	deps.Auth = module.AuthDeps{
		Middleware:      middlewares.Authenticate(cfg.Auth.JWTSecret),
		SuperAdminEmail: cfg.Auth.SuperAdminEmail,
		JWTSecret:       cfg.Auth.JWTSecret,
		TokenTTL:        cfg.Auth.TokenTTL,
	}
	adminModule := admin.New(deps)
	deps.Auth.RBAC = rbac.New(adminModule) // adminModule satisfies rbac.Store structurally

	app := pine.New(pine.Config{
		WriteTimeout: 100 * time.Second,
		BodyLimit:    int64(cfg.Storage.MaxUploadSize),
	})

	app.Use(cors.New(cors.Config{
		AllowedOrigins:   []string{cfg.Server.AllowedOrigin},
		AllowedHeaders:   "Origin, Content-Type, Authorisation",
		AllowCredentials: true,
		MaxAge:           300,
	}))

	app.Use(limiter.New(limiter.Config{
		MaxRequests: 100,
		Window:      time.Second,
		ShowHeader:  false,
	}))

	// Checks files being uploaded to the server with a size limit that defaults to 10MB
	app.Use(middlewares.CheckFileSize(cfg.Storage))

	app.Get("/health", func(c *pine.Ctx) error {
		sqlDB, err := database.ORM.DB()
		if err != nil || sqlDB.PingContext(c.Context()) != nil {
			return c.Status(http.StatusServiceUnavailable).JSON(map[string]string{"status": "unhealthy"})
		}
		return c.JSON(map[string]string{"status": "ok"})
	})

	v1 := app.Group("/v1")

	mods := []module.Module{
		adminModule, // reuse — already constructed above to seed deps.Auth.RBAC
		patients.New(deps),
		pharmacy.New(deps),
		billing.New(deps),
		clinical.New(deps),
		concepts.New(deps),
		forms.New(deps),
		inventory.New(deps),
		orders.New(deps),
		persons.New(deps),
		visits.New(deps),
		notifications.New(deps, notifications.Config{
			EscalationThreshold: cfg.Notifications.EscalationThreshold,
			EscalationInterval:  cfg.Notifications.EscalationInterval,
		}),
	}

	cronRunner := pkgcron.New()
	for _, mod := range mods {
		mod.RegisterRoutes(v1)
		if sm, ok := mod.(module.SubscribingModule); ok {
			sm.RegisterSubscriptions(ctx, messageBroker)
		}
		if cm, ok := mod.(module.CronModule); ok {
			cm.RegisterJobs(cronRunner)
		}
	}
	cronRunner.Start()

	ch := make(chan error, 1)
	go func() {
		logger.Success("Server started on port " + cfg.Server.Port)
		ch <- app.Start(":" + cfg.Server.Port)
	}()

	select {
	case <-ctx.Done():
		logger.Info("Server shutting down gracefully...")
		timeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := gracefulShutdown(timeout, database, messageBroker); err != nil {
			logger.Error("Error during shutdown: ", err.Error())
		}
		if err := app.ServeShutDown(ctx); err != nil {
			logger.Error("Error stopping server: ", err.Error())
		}

	case err := <-ch:
		if err != nil {
			logger.Error("Server error: ", err.Error())
		}
	}

	close(ch)
	logger.Success("Server stopped")
}

func newBroker(cfg config.BrokerConfig, sqliteDB *sql.DB, q *offline.Queue, mon *netstatus.Monitor) (broker.Broker, error) {
	switch cfg.Provider {
	case "rabbitmq":
		if cfg.URL == "" {
			return nil, fmt.Errorf("rabbitmq requires BROKER_URL")
		}
		return brokerRabbitMQ.New(cfg.URL, cfg.MaxRetries, q, mon)
	case "kafka":
		if cfg.URL == "" {
			return nil, fmt.Errorf("kafka requires BROKER_URL")
		}
		return brokerKafka.New(cfg.URL, cfg.MaxRetries, q, mon), nil
	case "sqlite":
		return brokerSQLite.New(sqliteDB)
	default:
		return nil, fmt.Errorf("unknown broker provider %q", cfg.Provider)
	}
}

func newEmailSender(ctx context.Context, cfg config.EmailConfig, q *offline.Queue, mon *netstatus.Monitor) (notify.EmailSender, error) {
	switch cfg.Provider {
	case "postal":
		if cfg.PostalURL == "" || cfg.PostalAPIKey == "" {
			return nil, fmt.Errorf("postal requires POSTAL_URL and POSTAL_API_KEY")
		}
		return postal.New(cfg.PostalURL, cfg.PostalAPIKey, cfg.From, q, mon), nil
	case "ses":
		if cfg.From == "" {
			return nil, fmt.Errorf("ses requires EMAIL_FROM")
		}
		return notifySES.New(ctx, cfg.SESRegion, cfg.From, cfg.SESAccessKey, cfg.SESSecretKey, q, mon)
	default:
		return nil, fmt.Errorf("unknown email provider %q", cfg.Provider)
	}
}

func newSMSSender(cfg config.SMSConfig, q *offline.Queue, mon *netstatus.Monitor) (notify.SMSSender, error) {
	switch cfg.Provider {
	case "twilio":
		if cfg.TwilioAccountSID == "" || cfg.TwilioAuthToken == "" {
			return nil, fmt.Errorf("twilio requires TWILIO_ACCOUNT_SID and TWILIO_AUTH_TOKEN")
		}
		return twilio.New(cfg.TwilioAccountSID, cfg.TwilioAuthToken, cfg.TwilioFrom, q, mon), nil
	default:
		return nil, fmt.Errorf("unknown SMS provider %q", cfg.Provider)
	}
}

func newPushSender(cfg config.PushConfig, q *offline.Queue, mon *netstatus.Monitor) (notify.PushSender, error) {
	switch cfg.Provider {
	case "expo":
		return expo.New(q, mon), nil
	default:
		return nil, fmt.Errorf("unknown push provider %q", cfg.Provider)
	}
}

func newObjectStore(ctx context.Context, cfg config.StorageConfig, q *offline.Queue, mon *netstatus.Monitor, tempDir string) (storage.ObjectStore, error) {
	switch cfg.Provider {
	case "minio":
		if cfg.Endpoint == "" {
			return nil, fmt.Errorf("minio requires STORAGE_ENDPOINT")
		}
		return miniostore.New(cfg.Endpoint, cfg.AccessKey, cfg.SecretKey, cfg.Bucket, cfg.UseSSL, q, mon, tempDir)
	case "s3":
		if cfg.Bucket == "" {
			return nil, fmt.Errorf("s3 requires STORAGE_BUCKET")
		}
		return s3store.New(ctx, cfg.Region, cfg.Bucket, cfg.AccessKey, cfg.SecretKey, q, mon, tempDir)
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

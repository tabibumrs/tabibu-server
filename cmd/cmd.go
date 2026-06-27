package cmd

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/cors"
	"github.com/BryanMwangi/pine/limiter"
	"github.com/BryanMwangi/pine/logger"
	"github.com/Nexus-Labs-254/Tabibu-Server/config"
	"github.com/Nexus-Labs-254/Tabibu-Server/db"
	module "github.com/Nexus-Labs-254/Tabibu-Server/modules"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/pharmacy"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker"
	brokerKafka "github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker/providers/kafka"
	brokerRabbitMQ "github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker/providers/rabbitmq"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify/providers/expo"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify/providers/postal"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify/providers/twilio"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/storage"
	miniostore "github.com/Nexus-Labs-254/Tabibu-Server/pkg/storage/providers/minio"
)

func Run(ctx context.Context) {
	cfg := config.Load()

	logger.Init(cfg.Server.LogLocation+"tabibu-server.log", 1000)

	database, err := db.Connect(cfg.DB)
	if err != nil {
		logger.Error("Failed to connect to database: ", err.Error())
		return
	}

	emailSender, err := newEmailSender(cfg.Email)
	if err != nil {
		logger.Error("Failed to init email sender: ", err.Error())
		return
	}

	smsSender, err := newSMSSender(cfg.SMS)
	if err != nil {
		logger.Error("Failed to init SMS sender: ", err.Error())
		return
	}

	pushSender, err := newPushSender(cfg.Push)
	if err != nil {
		logger.Error("Failed to init push sender: ", err.Error())
		return
	}

	objectStore, err := newObjectStore(cfg.Storage)
	if err != nil {
		logger.Error("Failed to init object store: ", err.Error())
		return
	}

	messageBroker, err := newBroker(cfg.Broker)
	if err != nil {
		logger.Error("Failed to init message broker: ", err.Error())
		return
	}

	deps := module.Deps{
		DB:     database,
		Email:  emailSender,
		SMS:    smsSender,
		Push:   pushSender,
		Store:  objectStore,
		Broker: messageBroker,
	}

	app := pine.New(pine.Config{
		WriteTimeout: 100 * time.Second,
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

	app.Get("/health", func(c *pine.Ctx) error {
		sqlDB, err := database.ORM.DB()
		if err != nil || sqlDB.PingContext(c.Context()) != nil {
			return c.Status(http.StatusServiceUnavailable).JSON(map[string]string{"status": "unhealthy"})
		}
		return c.JSON(map[string]string{"status": "ok"})
	})

	v1 := app.Group("/v1")

	mods := []module.Module{
		patients.New(deps),
		pharmacy.New(deps),
	}

	for _, mod := range mods {
		mod.RegisterRoutes(v1)
		if sm, ok := mod.(module.SubscribingModule); ok {
			sm.RegisterSubscriptions(ctx, messageBroker)
		}
	}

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

func newBroker(cfg config.BrokerConfig) (broker.Broker, error) {
	switch cfg.Provider {
	case "rabbitmq":
		if cfg.URL == "" {
			return nil, fmt.Errorf("rabbitmq requires BROKER_URL")
		}
		return brokerRabbitMQ.New(cfg.URL, cfg.MaxRetries)
	case "kafka":
		if cfg.URL == "" {
			return nil, fmt.Errorf("kafka requires BROKER_URL")
		}
		return brokerKafka.New(cfg.URL, cfg.MaxRetries), nil
	default:
		return nil, fmt.Errorf("unknown broker provider %q", cfg.Provider)
	}
}

func newEmailSender(cfg config.EmailConfig) (notify.EmailSender, error) {
	switch cfg.Provider {
	case "postal":
		if cfg.PostalURL == "" || cfg.PostalAPIKey == "" {
			return nil, fmt.Errorf("postal requires POSTAL_URL and POSTAL_API_KEY")
		}
		return postal.New(cfg.PostalURL, cfg.PostalAPIKey, cfg.From), nil
	default:
		return nil, fmt.Errorf("unknown email provider %q", cfg.Provider)
	}
}

func newSMSSender(cfg config.SMSConfig) (notify.SMSSender, error) {
	switch cfg.Provider {
	case "twilio":
		if cfg.TwilioAccountSID == "" || cfg.TwilioAuthToken == "" {
			return nil, fmt.Errorf("twilio requires TWILIO_ACCOUNT_SID and TWILIO_AUTH_TOKEN")
		}
		return twilio.New(cfg.TwilioAccountSID, cfg.TwilioAuthToken, cfg.TwilioFrom), nil
	default:
		return nil, fmt.Errorf("unknown SMS provider %q", cfg.Provider)
	}
}

func newPushSender(cfg config.PushConfig) (notify.PushSender, error) {
	switch cfg.Provider {
	case "expo":
		return expo.New(), nil
	default:
		return nil, fmt.Errorf("unknown push provider %q", cfg.Provider)
	}
}

func newObjectStore(cfg config.StorageConfig) (storage.ObjectStore, error) {
	switch cfg.Provider {
	case "minio":
		if cfg.Endpoint == "" {
			return nil, fmt.Errorf("minio requires STORAGE_ENDPOINT")
		}
		return miniostore.New(cfg.Endpoint, cfg.AccessKey, cfg.SecretKey, cfg.Bucket, cfg.UseSSL)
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

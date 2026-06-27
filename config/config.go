package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Server  ServerConfig
	DB      DBConfig
	Email   EmailConfig
	SMS     SMSConfig
	Push    PushConfig
	Storage StorageConfig
	Broker  BrokerConfig
}

type ServerConfig struct {
	Port          string
	LogLocation   string
	AllowedOrigin string
}

type DBConfig struct {
	Driver     string // "postgres" | "sqlite" — default "postgres"
	URL        string // postgres DSN
	SQLitePath string // path to .db file (sqlite only — wired later)
}

type EmailConfig struct {
	Provider     string // "postal" | "ses"
	From         string
	PostalURL    string
	PostalAPIKey string
	SESRegion    string
}

type SMSConfig struct {
	Provider         string // "twilio"
	TwilioAccountSID string
	TwilioAuthToken  string
	TwilioFrom       string
}

type PushConfig struct {
	Provider        string // "expo"
	ExpoAccessToken string // optional; enables enhanced Expo delivery receipts
}

type StorageConfig struct {
	Provider  string // "minio" | "s3"
	Endpoint  string // minio only
	AccessKey string
	SecretKey string
	Bucket    string
	UseSSL    bool
	Region    string // s3 only
}

type BrokerConfig struct {
	Provider   string // "rabbitmq" | "kafka"
	URL        string // rabbitmq: amqp://..., kafka: comma-separated host:port list
	MaxRetries int    // max delivery attempts before a message is dead-lettered
}

func Load() *Config {
	production := os.Getenv("PRODUCTION")
	if production != "true" {
		if err := godotenv.Load(".env"); err != nil {
			log.Println("No .env file found, reading from environment")
		}
	}

	return &Config{
		Server: ServerConfig{
			Port:          env("PORT", "8080"),
			LogLocation:   env("SERVER_LOGS", "./logs/"),
			AllowedOrigin: env("ALLOWED_URL", "*"),
		},
		DB: DBConfig{
			Driver:     env("DB_DRIVER", "postgres"),
			URL:        env("DB_URL", ""),
			SQLitePath: env("DB_SQLITE_PATH", "./tabibu.db"),
		},
		Email: EmailConfig{
			Provider:     env("EMAIL_PROVIDER", "postal"),
			From:         env("EMAIL_FROM", ""),
			PostalURL:    env("POSTAL_URL", ""),
			PostalAPIKey: env("POSTAL_API_KEY", ""),
			SESRegion:    env("SES_REGION", "af-south-1"),
		},
		SMS: SMSConfig{
			Provider:         env("SMS_PROVIDER", "twilio"),
			TwilioAccountSID: env("TWILIO_ACCOUNT_SID", ""),
			TwilioAuthToken:  env("TWILIO_AUTH_TOKEN", ""),
			TwilioFrom:       env("TWILIO_FROM", ""),
		},
		Push: PushConfig{
			Provider:        env("PUSH_PROVIDER", "expo"),
			ExpoAccessToken: env("EXPO_ACCESS_TOKEN", ""),
		},
		Storage: StorageConfig{
			Provider:  env("STORAGE_PROVIDER", "minio"),
			Endpoint:  env("STORAGE_ENDPOINT", ""),
			AccessKey: env("STORAGE_ACCESS_KEY", ""),
			SecretKey: env("STORAGE_SECRET_KEY", ""),
			Bucket:    env("STORAGE_BUCKET", "tabibu-files"),
			UseSSL:    envBool("STORAGE_USE_SSL", false),
			Region:    env("STORAGE_REGION", "af-south-1"),
		},
		Broker: BrokerConfig{
			Provider:   env("BROKER_PROVIDER", "rabbitmq"),
			URL:        env("BROKER_URL", "amqp://guest:guest@localhost:5672/"),
			MaxRetries: envInt("BROKER_MAX_RETRIES", 5),
		},
	}
}

// GoDotEnvVariable is kept for any callers that predate the Config struct.
func GoDotEnvVariable(key string) string {
	if os.Getenv("PRODUCTION") != "true" {
		_ = godotenv.Load(".env")
	}
	return os.Getenv(key)
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return i
}

func envBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

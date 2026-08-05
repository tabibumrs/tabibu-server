package config

import (
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

const CurrentVersion = "1.0.0"

// Config is the single source of truth for all runtime configuration.
// Non-secret structural settings are read from tabibu.toml; secrets
// (DB_URL, JWT secret, provider credentials) are always read from env vars
// and never written to the config file. Existing Docker Compose / .env files
// continue to work unchanged via the BindEnv backward-compat aliases below.
type Config struct {
	Server        ServerConfig
	DB            DBConfig `mapstructure:"database"`
	Email         EmailConfig
	SMS           SMSConfig
	Push          PushConfig
	Storage       StorageConfig
	Broker        BrokerConfig
	Offline       OfflineConfig
	Notifications NotificationsConfig
	Auth          AuthConfig
	APIKeys       []APIKeyEntry   `mapstructure:"api_keys"`
	Extension     ExtensionConfig `mapstructure:"extensions"`
	Concepts      ConceptsConfig  `mapstructure:"concepts"`
	Version       string          `mapstructure:"version"`
	// ConfigFilePath is the toml file Load() actually read (or would have
	// read, if the auto-discovery path found one), not read from the file
	// itself — captured post-unmarshal so callers that need to rewrite the
	// running server's own config (e.g. modules/concepts's gateway-config
	// API route) know which file to edit.
	ConfigFilePath string `mapstructure:"-"`
}

type APIKeyEntry struct {
	Key       string `mapstructure:"key"        toml:"key"`
	Label     string `mapstructure:"label"      toml:"label"`
	CreatedAt string `mapstructure:"created_at" toml:"created_at"`
}

type ServerConfig struct {
	Port          string `mapstructure:"port"`
	LogLocation   string `mapstructure:"log_location"`
	AllowedOrigin string `mapstructure:"allowed_origin"`
	// PublicBaseURL is this server's own externally-reachable base URL, e.g.
	// "https://tabibu.example.org" — used to build absolute links back to
	// itself (today: local-storage file URLs). Defaults to
	// "http://localhost:<port>" when left blank — see Load() below.
	PublicBaseURL string `mapstructure:"public_base_url"`
	Dev           bool   `mapstructure:"-"` // set from the --dev CLI flag, never from the config file
}

type DBConfig struct {
	Driver     string `mapstructure:"driver"`
	URL        string `mapstructure:"url"`
	SQLitePath string `mapstructure:"sqlite_path"`
}

type AuthConfig struct {
	JWTSecret       string        `mapstructure:"jwt_secret"`
	TokenTTL        time.Duration `mapstructure:"-"`
	TokenTTLHours   int           `mapstructure:"token_ttl_hours"`
	SuperAdminEmail string        `mapstructure:"super_admin_email"`
}

type EmailConfig struct {
	Provider     string `mapstructure:"provider"`
	From         string `mapstructure:"from"`
	PostalURL    string `mapstructure:"postal_url"`
	PostalAPIKey string `mapstructure:"postal_api_key"`
	SESRegion    string `mapstructure:"ses_region"`
	SESAccessKey string `mapstructure:"ses_access_key"`
	SESSecretKey string `mapstructure:"ses_secret_key"`
}

type SMSConfig struct {
	Provider         string `mapstructure:"provider"`
	TwilioAccountSID string `mapstructure:"twilio_account_sid"`
	TwilioAuthToken  string `mapstructure:"twilio_auth_token"`
	TwilioFrom       string `mapstructure:"twilio_from"`
}

type PushConfig struct {
	Provider        string `mapstructure:"provider"`
	ExpoAccessToken string `mapstructure:"expo_access_token"`
}

type StorageConfig struct {
	Provider        string `mapstructure:"provider"`
	LocalStorageDir string `mapstructure:"local_storage_dir"`
	Endpoint        string `mapstructure:"endpoint"`
	AccessKey       string `mapstructure:"access_key"`
	SecretKey       string `mapstructure:"secret_key"`
	Bucket          string `mapstructure:"bucket"`
	UseSSL          bool   `mapstructure:"use_ssl"`
	Region          string `mapstructure:"region"`
	MaxUploadSize   int    `mapstructure:"max_upload_bytes"`
}

type BrokerConfig struct {
	Provider   string `mapstructure:"provider"`
	URL        string `mapstructure:"url"`
	MaxRetries int    `mapstructure:"max_retries"`
}

type OfflineConfig struct {
	MaxRetries    int           `mapstructure:"max_retries"`
	RetryInterval time.Duration `mapstructure:"-"`
	RetrySeconds  int           `mapstructure:"retry_interval_seconds"`
}

type NotificationsConfig struct {
	EscalationThreshold time.Duration `mapstructure:"-"`
	EscalationInterval  time.Duration `mapstructure:"-"`
	ThresholdHours      int           `mapstructure:"escalation_threshold_hours"`
	IntervalHours       int           `mapstructure:"escalation_interval_hours"`
}

type ExtensionConfig struct {
	DataDir           string   `mapstructure:"data_dir"`
	RegistryURL       string   `mapstructure:"registry_url"`
	RegistryPublicKey string   `mapstructure:"registry_public_key"`
	AutoUpdate        bool     `mapstructure:"auto_update"`
	DevPaths          []string `mapstructure:"dev_paths"`
}

// ConceptsConfig holds connection settings for the external Concept Gateway
// integration (fetch/seed logic is out of scope here — this struct only
// carries how to reach it). BaseURL and HospitalID are non-secret and live
// in tabibu.toml. APIKey is a bearer credential and, per this file's header
// convention, is populated only from TABIBU_CONCEPTS_API_KEY (or the
// CONCEPT_GATEWAY_API_KEY legacy alias) — it must never be written to
// tabibu.toml.
type ConceptsConfig struct {
	BaseURL    string `mapstructure:"base_url"`
	HospitalID string `mapstructure:"hospital_id"`
	APIKey     string `mapstructure:"api_key"`
}

// Load reads configuration from the TOML config file (cfgFile, or auto-
// discovered at ./tabibu.toml / /etc/tabibu/tabibu.toml) and from env vars
// (which always override the file). Old env var names (PORT, DB_URL, …) are
// mapped via BindEnv so existing .env files and Docker Compose environments
// need no changes.
// Load reads configuration for the given mode. When dev=true (i.e. the --dev
// flag was passed to the CLI), it loads a .env file from the current directory
// into the OS environment before Viper reads it — so dev workflows that keep
// secrets in .env continue to work with a single explicit flag. In all other
// modes (CI, Docker, production) env vars come from the process environment
// directly and .env is never loaded, which is the safer default.
func Load(cfgFile string, dev bool) *Config {
	if dev {
		_ = godotenv.Load(".env") // missing file is silently ignored
	}

	v := viper.New()

	// ── Config file ──────────────────────────────────────────────────────────
	if cfgFile != "" {
		v.SetConfigFile(cfgFile)
	} else {
		v.SetConfigName("tabibu")
		v.SetConfigType("toml")
		v.AddConfigPath(".")
		v.AddConfigPath("/etc/tabibu/")
	}
	_ = v.ReadInConfig() // missing file is fine — fall back to env vars

	// ── Env var convention ───────────────────────────────────────────────────
	// New convention: TABIBU_SERVER_PORT → server.port, etc.
	v.SetEnvPrefix("TABIBU")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Backward-compat aliases for the old flat env var names used by existing
	// .env files and Docker Compose environment: blocks.
	bindLegacy(v, map[string]string{
		"server.port":                              "PORT",
		"server.log_location":                      "SERVER_LOGS",
		"server.allowed_origin":                    "ALLOWED_URL",
		"database.driver":                          "DB_DRIVER",
		"database.url":                             "DB_URL",
		"database.sqlite_path":                     "DB_SQLITE_PATH",
		"auth.jwt_secret":                          "AUTH_JWT_SECRET",
		"auth.token_ttl_hours":                     "AUTH_TOKEN_TTL_HOURS",
		"auth.super_admin_email":                   "AUTH_SUPER_ADMIN_EMAIL",
		"storage.provider":                         "STORAGE_PROVIDER",
		"storage.local_storage_dir":                "STORAGE_LOCAL_STORAGE_DIR",
		"storage.endpoint":                         "STORAGE_ENDPOINT",
		"storage.access_key":                       "STORAGE_ACCESS_KEY",
		"storage.secret_key":                       "STORAGE_SECRET_KEY",
		"storage.bucket":                           "STORAGE_BUCKET",
		"storage.use_ssl":                          "STORAGE_USE_SSL",
		"storage.region":                           "STORAGE_REGION",
		"storage.max_upload_bytes":                 "STORAGE_MAX_UPLOAD_SIZE",
		"broker.provider":                          "BROKER_PROVIDER",
		"broker.url":                               "BROKER_URL",
		"broker.max_retries":                       "BROKER_MAX_RETRIES",
		"email.provider":                           "EMAIL_PROVIDER",
		"email.from":                               "EMAIL_FROM",
		"email.postal_url":                         "POSTAL_URL",
		"email.postal_api_key":                     "POSTAL_API_KEY",
		"email.ses_region":                         "SES_REGION",
		"email.ses_access_key":                     "SES_ACCESS_KEY",
		"email.ses_secret_key":                     "SES_SECRET_KEY",
		"sms.provider":                             "SMS_PROVIDER",
		"sms.twilio_account_sid":                   "TWILIO_ACCOUNT_SID",
		"sms.twilio_auth_token":                    "TWILIO_AUTH_TOKEN",
		"sms.twilio_from":                          "TWILIO_FROM",
		"push.provider":                            "PUSH_PROVIDER",
		"push.expo_access_token":                   "EXPO_ACCESS_TOKEN",
		"offline.max_retries":                      "OFFLINE_MAX_RETRIES",
		"offline.retry_interval_seconds":           "OFFLINE_RETRY_INTERVAL",
		"notifications.escalation_threshold_hours": "NOTIFICATIONS_ESCALATION_THRESHOLD_HOURS",
		"notifications.escalation_interval_hours":  "NOTIFICATIONS_ESCALATION_INTERVAL_HOURS",
		"extensions.registry_url":                  "REGISTRY_URL",
		"extensions.registry_public_key":           "REGISTRY_PUBLIC_KEY",
		"concepts.api_key":                         "CONCEPT_GATEWAY_API_KEY",
	})

	// ── Defaults ─────────────────────────────────────────────────────────────
	v.SetDefault("server.port", "8080")
	v.SetDefault("server.log_location", "./logs/")
	v.SetDefault("server.allowed_origin", "*")
	v.SetDefault("server.public_base_url", "")
	v.SetDefault("database.driver", "postgres")
	v.SetDefault("database.sqlite_path", "./tabibu.db")
	v.SetDefault("auth.jwt_secret", "dev-insecure-jwt-secret-change-me")
	v.SetDefault("auth.token_ttl_hours", 24)
	v.SetDefault("auth.super_admin_email", "")
	v.SetDefault("storage.provider", "local")
	v.SetDefault("storage.local_storage_dir", "./storage/")
	v.SetDefault("storage.bucket", "")
	v.SetDefault("storage.use_ssl", false)
	v.SetDefault("storage.region", "")
	v.SetDefault("storage.max_upload_bytes", 1024*1024*10) // 10 MB
	v.SetDefault("broker.provider", "sqlite")
	v.SetDefault("broker.url", "")
	v.SetDefault("broker.max_retries", 5)
	v.SetDefault("email.provider", "")
	v.SetDefault("email.ses_region", "")
	v.SetDefault("sms.provider", "")
	v.SetDefault("push.provider", "expo")
	v.SetDefault("offline.max_retries", 10)
	v.SetDefault("offline.retry_interval_seconds", 60)
	v.SetDefault("notifications.escalation_threshold_hours", 12)
	v.SetDefault("notifications.escalation_interval_hours", 1)
	v.SetDefault("extensions.data_dir", "./data/extensions")
	v.SetDefault("extensions.registry_url", "")
	v.SetDefault("extensions.auto_update", false)
	v.SetDefault("concepts.base_url", "")
	v.SetDefault("concepts.hospital_id", "")

	// ── Unmarshal ─────────────────────────────────────────────────────────────
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		panic("config: failed to unmarshal: " + err.Error())
	}
	cfg.Server.Dev = dev
	if cfg.Server.PublicBaseURL == "" {
		// Always populated by the time any caller reads it (today: local
		// object storage's URL()) — reflects whatever server.port actually
		// resolved to, so it can never go stale relative to a port override.
		cfg.Server.PublicBaseURL = "http://localhost:" + cfg.Server.Port
	}

	// Convert integer hour/second fields to time.Duration
	cfg.Auth.TokenTTL = time.Duration(cfg.Auth.TokenTTLHours) * time.Hour
	cfg.Offline.RetryInterval = time.Duration(cfg.Offline.RetrySeconds) * time.Second
	cfg.Notifications.EscalationThreshold = time.Duration(cfg.Notifications.ThresholdHours) * time.Hour
	cfg.Notifications.EscalationInterval = time.Duration(cfg.Notifications.IntervalHours) * time.Hour
	cfg.Version = CurrentVersion
	cfg.ConfigFilePath = v.ConfigFileUsed()
	if cfg.ConfigFilePath == "" {
		// No file was found by auto-discovery (missing tabibu.toml is not an
		// error — see ReadInConfig above). Fall back to the path auto-
		// discovery would have used, so a config-writing caller has
		// somewhere sensible to create the file.
		cfg.ConfigFilePath = "./tabibu.toml"
	}

	return &cfg
}

func bindLegacy(v *viper.Viper, aliases map[string]string) {
	for key, envVar := range aliases {
		_ = v.BindEnv(key, envVar)
	}
}

// GoDotEnvVariable is kept for any callers that predate the Config struct.
func GoDotEnvVariable(key string) string {
	v := viper.New()
	v.AutomaticEnv()
	return v.GetString(key)
}

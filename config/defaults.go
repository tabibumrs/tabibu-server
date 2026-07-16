package config

// DefaultTOML returns the starter config file content written by
// `tabibu config init`. It contains every supported key with commented
// explanations, with safe defaults pre-filled. Secrets (DB_URL, JWT secret,
// provider credentials) are omitted — keep those in env vars.
func DefaultTOML() string {
	return `# tabibu.toml — Tabibu HIS server configuration
# Non-secret settings live here; secrets stay in environment variables.
# Env vars always override this file. Old flat names (PORT, DB_URL, etc.)
# are accepted for backward compatibility with existing .env / Docker Compose files.

[server]
port           = "8080"
log_location   = "./logs/"
allowed_origin = "*"

[database]
# driver: postgres | sqlite
driver      = "postgres"
sqlite_path = "./tabibu.db"
# DB_URL (DSN with credentials) must be in an env var, never here.

[auth]
token_ttl_hours   = 24
super_admin_email = ""
# AUTH_JWT_SECRET must be in an env var, never here.

[storage]
# provider: local | minio | s3
provider        = "local"
local_storage_dir = "./storage/"
endpoint        = "localhost:9000"
bucket          = "tabibu-files"
use_ssl         = false
region          = "af-south-1"
max_upload_bytes = 10485760  # 10 MB
# STORAGE_ACCESS_KEY and STORAGE_SECRET_KEY are only needed for minio/s3.

[broker]
# provider: sqlite | rabbitmq | kafka
provider    = "sqlite"
url         = "amqp://guest:guest@localhost:5672/"
max_retries = 5

[email]
# provider: postal | ses
provider   = ""
from       = "no-reply@tabibu.health"
postal_url = ""
ses_region = "af-south-1"
# POSTAL_API_KEY / SES_ACCESS_KEY / SES_SECRET_KEY must be in env vars.

[sms]
# provider: twilio
provider    = ""
twilio_from = ""
# TWILIO_ACCOUNT_SID and TWILIO_AUTH_TOKEN must be in env vars.

[push]
# provider: expo (push tokens are stored per-device in the DB — no server key required)
provider = "expo"

[offline]
max_retries            = 10
retry_interval_seconds = 60

[notifications]
escalation_threshold_hours = 12
escalation_interval_hours  = 1

[concepts]
base_url    = ""
hospital_id = ""
# CONCEPT_GATEWAY_API_KEY must be in an env var, never here.

# ── API keys ──────────────────────────────────────────────────────────────────
# Add entries here via: tabibu api-key create --label "description"
# Each key is printed once on creation; keep this file at 600 permissions.
#
# [[api_keys]]
# key        = "sk_..."
# label      = "My CLI key"
# created_at = "2026-07-02T00:00:00Z"
`
}

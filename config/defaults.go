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
# This server's own externally-reachable base URL — used to build absolute
# links back to itself (e.g. local-storage file URLs). Leave blank to default
# to http://localhost:<port>.
public_base_url = ""

[database]
# driver: postgres | sqlite
driver      = "postgres"
sqlite_path = "./tabibu.db"
# DB_URL (DSN with credentials) must be in an env var, never here.

[auth]
token_ttl_hours   = 24
# The single email address that receives IsSuperAdmin=true on login.
# Change this via ` + "`tabibu config set auth.super_admin_email user@example.com`" + `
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
# When set, minio/s3's URL() returns <cdn_base_url>/<key> instead of a
# presigned link — e.g. a CDN fronting the bucket. Leave blank to use
# presigned URLs. Irrelevant to the local provider.
cdn_base_url    = ""

[broker]
# provider: sqlite | rabbitmq | kafka
# sqlite is the default and uses the bundled local database.
provider    = "sqlite"
url         = "amqp://guest:guest@localhost:5672/"
max_retries = 5

[email]
# provider: postal | ses
# Leave empty to disable email for this deployment.
provider   = ""
from       = "no-reply@tabibu.health"
postal_url = ""
ses_region = "af-south-1"
# POSTAL_API_KEY / SES_ACCESS_KEY / SES_SECRET_KEY must be in env vars.

[sms]
# provider: twilio
# Leave empty to disable SMS for this deployment.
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
# Concept Gateway: bundles a hospital-specific subset of OpenConceptLab (OCL)
# concepts for import into this deployment's concept dictionary.
base_url    = ""
hospital_id = ""
# Preferred: set TABIBU_CONCEPTS_API_KEY (or the legacy CONCEPT_GATEWAY_API_KEY)
# as an env var — it always overrides whatever is here. If this instance is
# managed remotely with no file/env access, 'tabibu concepts gateway set
# --api-key ...' writes it here instead (mode 600).
# api_key = ""

[backup]
# Two opt-in, disabled-by-default cron jobs: a Postgres DB backup (pg_dump)
# and a log cleanup/rotation-to-backup job. Both write to the same ObjectStore
# key prefix (split into "<dir>/db" and "<dir>/logs") and share the retention
# policy below.
dir                        = "backup"
retention_days             = 30
# Bare name resolved via $PATH; set to an absolute path to use a specific
# pg_dump binary instead.
pg_dump_path               = "pg_dump"
db_backup_enabled          = false
db_backup_interval_hours   = 24
log_backup_enabled         = false
log_backup_interval_hours  = 24

[metrics]
# Prometheus /metrics endpoint. Leave token empty to keep it public; set it
# to require "Authorization: Bearer <token>" (Prometheus scrape config:
# authorization.credentials). Host CPU/RAM/disk are never exposed here —
# only to admins with admin:system:view, over /v1/admin/metrics/ws.
token = ""

# ── API keys for CLI/SDK remote access ────────────────────────────────────────
# Add entries here via: tabibu api-key create --label "description"
# Each key is printed once on creation; keep this file at 600 permissions.
#
# [[api_keys]]
# key        = "sk_..."
# label      = "My CLI key"
# created_at = "2026-07-02T00:00:00Z"
`
}

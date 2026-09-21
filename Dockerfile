# ── Build stage ───────────────────────────────────────────────────────────────
FROM golang:1.25-bookworm AS builder

WORKDIR /build

# Fetch modules first so this layer is cached independently from source changes.
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source and build a statically linked binary.
# CGO_ENABLED=0: all deps (including modernc.org/sqlite) are pure Go — no libc
# binding needed, so the binary runs on any Linux without further dependencies.
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
        -ldflags="-s -w" \
        -o tabibu .

# ── Runtime stage ─────────────────────────────────────────────────────────────
FROM debian:bookworm-slim

# ca-certificates is required for TLS connections to every external service:
# RabbitMQ/Kafka over SSL, S3/SES HTTPS, Postal TLS, Twilio, Expo push.
# Without it the Go TLS stack cannot verify server certificates and all
# outbound SSL connections will fail. postgresql-client provides pg_dump,
# used by the admin module's opt-in DB backup cron job (disabled by default;
# see [backup] in tabibu-example.toml) — without it that job's Run() never
# finds a binary and stays in its logged no-op path.
RUN apt-get update && \
    apt-get install -y --no-install-recommends \
        ca-certificates \
        curl \
        postgresql-client \
    && rm -rf /var/lib/apt/lists/*

# Non-root service account. UID/GID 1001 avoids clashes with system accounts.
RUN groupadd --system --gid 1001 tabibu && \
    useradd  --system --uid 1001 --gid tabibu --home /app --no-create-home tabibu

# Pre-create every directory the server writes to so we can own them before
# switching to the non-root user.
RUN mkdir -p \
        /app \
        /etc/tabibu \
        /etc/tabibu-defaults \
        /var/log/tabibu \
        /var/lib/tabibu/offline-uploads && \
    chown -R tabibu:tabibu \
        /app \
        /etc/tabibu \
        /etc/tabibu-defaults \
        /var/log/tabibu \
        /var/lib/tabibu

WORKDIR /app

# Server binary from the build stage.
COPY --from=builder --chown=tabibu:tabibu /build/tabibu /usr/local/bin/tabibu

# Hospital-specific (or general-purpose) config baked into the image at a path
# that is NOT the volume mount point, so the volume doesn't shadow it.
# The entrypoint copies this to /etc/tabibu/tabibu.toml on first run only.
COPY --chown=tabibu:tabibu tabibu-example.toml /etc/tabibu-defaults/tabibu.toml

COPY --chown=tabibu:tabibu docker-entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

USER tabibu

# Declare volumes for runtime state that must survive container restarts:
#   /etc/tabibu          → tabibu.toml managed by the CLI (config set, api-key create)
#   /var/lib/tabibu      → offline upload buffer + SQLite file
#
# In Docker Compose: volumes: - tabibu_config:/etc/tabibu
# On Fly.io:         fly volumes create tabibu_config --size 1 → mount /etc/tabibu
VOLUME ["/etc/tabibu", "/var/lib/tabibu"]

EXPOSE 8080

# Healthcheck uses the public /health endpoint — no auth required.
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

ENTRYPOINT ["/entrypoint.sh"]
# Explicit --config so the intent is unambiguous even though Viper would find
# /etc/tabibu/tabibu.toml automatically via its search path.
CMD ["tabibu", "server", "start", "--config", "/etc/tabibu/tabibu.toml"]

# Tabibu — Fresh Installation Guide

This guide walks through setting up a Tabibu HIS server from scratch on a bare-metal or VM
host. It covers the full lifecycle: binary, database, configuration, first admin user.

For Docker Compose deployments see [docker-install.md](docker-install.md) (to be written).

---

## Prerequisites

| Dependency      | Version | Notes                                         |
| --------------- | ------- | --------------------------------------------- |
| Go              | 1.25+   | Only needed to build from source              |
| PostgreSQL      | 14+     | Must be reachable from the server host        |
| `tabibu` binary | latest  | Built from source or downloaded from releases |

---

## 1 — Build the binary

```bash
git clone https://github.com/tabibumrs/tabibu-server.git
cd Tabibu-Server

go build -o tabibu .
# or install to $GOPATH/bin:
go install .
```

---

## 2 — Create a working directory

```bash
mkdir /opt/tabibu
cd /opt/tabibu
```

---

## 3 — Generate the configuration file

```bash
tabibu config init
# writes ./tabibu.toml (mode 600)
```

Open `tabibu.toml` and review the defaults. At minimum, set:

```toml
[server]
port = "8080"

[database]
driver = "postgres"
# DB_URL (the DSN with password) must stay in an env var — never here.

[auth]
super_admin_email = "you@hospital.org"   # optional; grants IsSuperAdmin at login
token_ttl_hours   = 24
```

---

## 4 — Set secrets via environment variables

Secrets are **never** stored in `tabibu.toml`. Export them in the process environment
or, in development, write them to a `.env` file and start the server with `--dev`.

**Required:**

```bash
export DB_URL="postgres://tabibu_user:password@localhost:5432/tabibu?sslmode=disable"
export AUTH_JWT_SECRET="$(openssl rand -hex 32)"
```

**Optional (for notification providers):**

```bash
export POSTAL_API_KEY="..."
export TWILIO_ACCOUNT_SID="..."
export TWILIO_AUTH_TOKEN="..."
# etc. — see .env.example for the full list
```

> **Development shortcut** — put the above in `.env` and run `tabibu server start --dev`.
> The `--dev` flag loads `.env` automatically. Never use `--dev` in production.

---

## 5 — Create the PostgreSQL database

```bash
createdb -U postgres tabibu
# or using psql:
psql -U postgres -c "CREATE DATABASE tabibu;"
```

Optionally create a dedicated role:

```bash
psql -U postgres -c "
  CREATE USER tabibu_user WITH PASSWORD 'password';
  GRANT ALL PRIVILEGES ON DATABASE tabibu TO tabibu_user;
"
```

---

## 6 — Apply the initial schema

The schema is embedded in the binary — no separate migration files needed on the server.

```bash
tabibu db schema apply
# or supply the DSN directly without tabibu.toml:
tabibu db schema apply --db-url "postgres://tabibu_user:password@localhost:5432/tabibu?sslmode=disable"
# or when in dev mode:
tabibu db schema apply --dev
```

Verify the schema was applied:

```bash
tabibu db schema status
# ✓  Schema is present (all anchor tables found).
```

Apply future migrations as they are released:

```bash
tabibu db migrate up          # applies all pending migrations
tabibu db migrate up --dry-run  # preview without applying
tabibu db migrate status        # show current migration version
```

---

## 7 — Create the first API key and configure the CLI

The server does not need to be running for this step. The key is written directly
into `tabibu.toml`. Before generating the key, `tabibu` automatically bootstraps the
minimum seed rows every instance needs:

| Seed row                  | Table         | Value                                                            |
| ------------------------- | ------------- | ---------------------------------------------------------------- |
| Administration role       | `roles`       | id=1, name="Administration"                                      |
| Administration department | `departments` | id=1, code="ADMIN"                                               |
| System person             | `persons`     | id=`00000000-0000-0000-0000-000000000000`                        |
| System user               | `users`       | id=`00000000-0000-0000-0000-000000000000`, username=`__system__` |

The system user is an internal sentinel used for `created_by` attribution in
CLI-originated writes. It never logs in and has a cryptographically random,
unrecoverable password. All four inserts are idempotent — repeating the command
is always safe.

```bash
tabibu api-key create --label "admin-setup"
# Bootstrapping system prerequisites...
#   ✓  Administration role    (id=1) — created
#   ✓  Administration department (id=1) — created
#   ✓  System person (00000000-0000-0000-0000-000000000000) — created
#   ✓  System user  (00000000-0000-0000-0000-000000000000) — created
# API key created. Store it safely — it will not be shown again here.
# Key:   sk_a1b2c3d4...
# Label: admin-setup
```

> Save the full key now. It is printed once only. The file stores it in plain text
> so ensure `tabibu.toml` stays at mode 600:
>
> ```bash
> chmod 600 tabibu.toml
> ```

**Save the key to your CLI config now** so you never need to pass `--api-key` again:

```bash
tabibu config init-cli
# writes ~/.tabibu-cli.toml (mode 600)
```

Edit `~/.tabibu-cli.toml`:

```toml
default = "local"

[servers.local]
url     = "http://localhost:8080"
api_key = "sk_a1b2c3d4..."   # paste the full key here

# Add more named servers for remote management:
# [servers.production]
# url     = "https://tabibu.hospital.org"
# api_key = "sk_live_..."
```

All commands from this point forward use the `local` server by default. To target
a different server, pass `--server <name>`.

List or revoke keys later with:

```bash
tabibu api-key list
tabibu api-key revoke sk_a1b2c3  # prefix is enough
```

### Rotating an API key

Rotation is manual create-then-revoke — there is no built-in overlap window,
so the order matters:

```bash
# 1. Create the new key first
tabibu api-key create --label "admin-setup-2"
# Key: sk_e5f6g7h8...

# 2. Update every caller (CLI configs, scripts, integrations) to the new key
#    and confirm they work with it before touching the old one

# 3. Only once every caller is confirmed working, revoke the old key
tabibu api-key revoke sk_a1b2c3
```

> Revoke takes effect on the very next request — `viper.WatchConfig()` picks
> up the `tabibu.toml` change with no server restart needed. Revoking the old
> key _before_ every caller has switched to the new one causes an outage for
> whichever caller hasn't switched yet, so always create-and-verify first.

---

## 8 — Start the server

```bash
# Production (env vars set externally):
tabibu server start

# Development (loads .env from the current directory):
tabibu server start --dev
```

The server logs to `./logs/tabibu-server.log` by default. Verify it is up:

```bash
tabibu server status
# ✓  http://localhost:8080  [ok]
```

> **Supervisor / systemd** — in production, run the server under a process manager so
> it restarts on crash. The built-in panic-recovery wrapper already restarts on panics
> with a 5-second cooldown, but a process manager handles OS-level restarts.

---

## 9 — The "Administration" role is already bootstrapped

The `tabibu api-key create` command in step 7 automatically created the
**"Administration" role** with `id=1`. You do not need to create it manually.

Proceed directly to step 10 to grant privileges to role `1`.

---

## 10 — Grant privileges to the role

### Option A — Apply a built-in policy (recommended for standard roles)

Policies are named collections of privileges maintained by the server. Applying one
grants all privileges in that collection in a single command.

```bash
tabibu admin privilege grant --role 1 --policy SystemAdministrator
```

Built-in policies:

| Policy name           | Coverage                                                     |
| --------------------- | ------------------------------------------------------------ |
| `SystemAdministrator` | All privileges across every registered module (auto-expands) |
| `Clinician`           | All `patients` and `persons` module privileges               |
| `Receptionist`        | All `patients` and `persons` module privileges               |
| `ReadOnly`            | Read-only access across admin, patients, and persons         |

> **Note** — `SystemAdministrator` is module-derived: it automatically includes
> privileges from any new module added to the system. You never need to update it
> manually.

To see the full privilege list that each policy resolves to at runtime:

```bash
tabibu admin privilege list-policies
```

### Option B — Grant individual privileges

For fine-grained control, grant privileges one at a time. See every available
privilege string and which module it belongs to:

```bash
tabibu admin privilege list
```

This returns a catalog of all declared privileges plus all built-in policies.
The built-in privilege strings are:

| Privilege string         | Module     | Controls                                             |
| ------------------------ | ---------- | ---------------------------------------------------- |
| `admin:users:manage`     | `admin`    | Create users, reset passwords, activate/deactivate   |
| `admin:users:view`       | `admin`    | List and get users                                   |
| `admin:roles:manage`     | `admin`    | Create roles and manage privilege assignments        |
| `admin:roles:view`       | `admin`    | List and get roles and their privileges              |
| `admin:resources:manage` | `admin`    | Restrict records and manage per-record access grants |
| `patients:read`          | `patients` | Read patient records and demographics                |
| `patients:write`         | `patients` | Register new patients and update patient records     |
| `persons:read`           | `persons`  | Read person demographic records                      |
| `persons:write`          | `persons`  | Create and update person records                     |

Grant individually:

```bash
tabibu admin privilege grant --role 1 --privilege patients:read
tabibu admin privilege grant --role 1 --privilege patients:write
tabibu admin privilege grant --role 1 --privilege persons:read
```

### Revoking privileges

Revoke a single privilege:

```bash
tabibu admin privilege revoke --role 1 --privilege patients:write
```

Revoke an entire policy from a role (removes all privileges that policy would have granted):

```bash
tabibu admin privilege revoke-policy --role 1 --policy Clinician
```

### Verify

```bash
tabibu admin privilege list --role 1
```

---

## 11 — Create user-0 (the first admin user)

This creates a `persons` row and a linked `users` row in a single atomic transaction.
Use `--role 1` (the "Administration" role) and `--department 1` (the "Administration"
department) — both were created automatically in step 7.

```bash
tabibu admin users create \
  --given-name John \
  --family-name Doe \
  --username "john_doe" \
  --sex male \
  --email "admin@hospital.org" \
  --username admin \
  --password "YourSecurePass1!" \
  --role 1 \
  --department 1
```

> **`--sex`** accepts `male`, `female`, `other`, or `unknown` (shorthand `M`/`F` also accepted).
> **`--department`** is required — use `1` for the "Administration" department on a fresh install.
> **`--password`** wrap in **single quotes** — bash history expansion treats `!` inside double quotes as a special character, which causes a `dquote>` prompt.

The created user can now log in via `POST /v1/account/login` and manage the system
through the web UI or JWT-authenticated API calls.

---

## 12 — Smoke-test the installation

```bash
# Server health
tabibu server status

# Roles and privileges
tabibu admin roles list
tabibu admin privilege list-policies        # built-in policies and their privilege sets
tabibu admin privilege list --role 1        # what's actually granted to role 1

# Users
tabibu admin users list

# Persons / patients (should be empty on a fresh install)
tabibu persons list
tabibu patients list
```

---

## 13 — CLI reference docs (`man tabibu`)

The CLI ships two generated references — `docs/man/*.1` (troff, for `man`) and
`docs/cli-reference.md` (a single combined markdown doc) — both regenerated
from the same command definitions that power `--help`, via `go generate
./cmd/...` (see `cmd/gendocs`). Both are committed to the repo, so they're
readable straight from a checkout with no build step.

`--help` on any command already works with zero setup
(`tabibu server start --help`) — reach for that first. For `man tabibu`
itself to resolve (including cross-links between pages, e.g. `SEE ALSO`),
`docs/man` needs to be on `MANPATH`:

```bash
# Quick, no install — works immediately, but SEE ALSO links to child
# pages won't resolve since man can't find them via a bare name:
man ./docs/man/tabibu.1

# Session-scoped — proper `man tabibu`, cross-links work, until the shell exits:
export MANPATH="$(pwd)/docs/man:$MANPATH"
man tabibu

# Persistent (Linux, needs a manual `man-db` rescan or a fresh shell):
sudo cp docs/man/*.1 /usr/local/share/man/man1/
sudo mandb

# Persistent (macOS):
sudo cp docs/man/*.1 /usr/local/share/man/man1/
```

---

## Common issues

**`no database URL`** — `DB_URL` is not set. Export it or pass `--db-url` directly.

**`schema not applied`** — Run `tabibu db schema apply` before starting the server.

**`requires an API key`** — Pass `--api-key sk_...` or configure `~/.tabibu-cli.toml`.

**`request failed (401)`** — The API key in the command does not match any key in
`tabibu.toml`. Regenerate with `tabibu api-key create` and restart the server.

**`request failed (403)`** — The role lacks the required privilege. Grant it with
`tabibu admin privilege grant`.

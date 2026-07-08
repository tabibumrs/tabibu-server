# Tabibu Server — Setup Roadmap

This document tracks everything that must be in place before meaningful business logic
is written. Each item is a prerequisite for a production-grade healthcare system, not
a nice-to-have. Work through phases in order; items within a phase can be done in parallel.

---

## Phase 1 — Schema & Persistence

All modules must have real tables before handlers can do real work.

- [x] Migration: `persons` table
- [x] Migration: `patients` table
- [x] Migration: `visits` table (encounter records)
- [x] Migration: `clinical` table (consultation notes / SOAP)
- [x] Migration: `orders` table (drug, lab, imaging orders)
- [x] Migration: `billing` table (invoices, line items, payments)
- [x] Migration: `inventory` table (stock items, batches)
- [x] Migration: `notifications` table
- [x] Migration: `audit_logs` table (migrated; read/write wiring deferred to Phase 4's `pkg/audit` item)
- [x] Verify all existing migrations run cleanly on a fresh database (`tabibu db migrate up`)

---

## Phase 2 — Observability

You cannot operate a healthcare system you cannot see inside.

- [x] Structured logging middleware — every request logs method, path, status, latency, and
      `user_id` from claims (never log PHI). Writes JSON lines to `logs/tabibu-access.log`
      (`pkg/logging`, `middlewares/logging_middleware.go`), separate from Pine's own
      unstructured `tabibu-server.log`.
- [x] Request ID middleware — `middlewares/request_id_middleware.go`; injects/echoes
      `X-Request-ID` and attaches it to every access-log line.
- [x] Metrics endpoint (`/metrics`) — Prometheus-compatible (`pkg/metrics`), request
      counts/latencies per normalized route + DB query durations via GORM callbacks.
- [x] Health check endpoint (`/health`) — already checked DB connectivity via `PingContext`;
      confirmed still correct, no change needed.
- [x] Structured error responses — `pkg/apierr` (`{ "error": "...", "code": "..." }`) built
      and rolled out to every handler and middleware in the codebase (patients, admin,
      persons, notifications, extension, and all five `middlewares/` files). No call site
      uses the old ad hoc `map[string]string{"error": ...}` literal anymore — documented as
      the mandatory pattern in `design.md` §8 and `AGENTS.md` so new code follows it by
      default. **Further refined to a self-registering per-message `Code` catalog**
      (`pkg/apierr/codes.go`, ~45 codes, one per distinct meaning) with `h.Error(c, code)` /
      `apierr.Error(c, code)` call-site ergonomics — call sites no longer choose their own
      status/message, only a code; internal errors pass `err` as an optional trailing arg for
      server-side logging. See `design.md` §8.

---

## Phase 3 — Auth Hardening

- [x] Rate limiting on `POST /account/login` — dedicated `pine/limiter` instance scoped to
      the login route only (10 requests/IP/minute — hardcoded policy, not configurable).
- [x] Account lockout after N consecutive failed logins — `users.failed_login_attempts` /
      `locked_until` (migration `000006`); 5 failures locks for 15 minutes, resets on success.
      Verified end-to-end against a live DB.
- [x] Password policy enforcement — `pkg/auth.ValidatePasswordPolicy` (min 8 chars, letter +
      digit) enforced on `ResetPassword` before hashing. `ChangeOwnPassword` intentionally
      not built (scope decision — self-service password change stays a future item).
- [x] Token expiry and refresh — TTL enforcement verified (`jwt/v5` automatic `exp` check);
      documented in `design.md` §17 that no refresh flow exists by design — clients
      re-authenticate via `/account/login` after expiry.
- [x] API key rotation — documented in `fresh-install.md` (new subsection after §7):
      create-then-revoke sequencing, no built-in overlap window.

---

## Phase 4 — API Consistency

Establish patterns that every module follows from day one.

- [ ] Pagination — all `List*` repo methods must accept `limit int, offset int`; handlers
      must read `?page=` and `?per_page=` query params and return
      `{ "data": [...], "total": N, "page": N, "per_page": N }`
- [ ] Filtering and sorting — standardise query param names (`?sort=`, `?order=asc|desc`)
      across all list endpoints
- [ ] Soft delete pattern — confirm `voided bool` is used consistently; no `DeletedAt`
      (already in design.md — audit here)
- [ ] Audit log writes — every write handler must write to `audit_logs` after a successful
      DB transaction; add a shared `audit.Log(ctx, db, entry)` helper in `pkg/audit`

---

## Phase 5 — Testing Infrastructure

Tests must be set up before business logic so that new code is written test-first.

- [ ] Test database setup — Docker Compose `test` profile with an isolated Postgres instance;
      migrations applied automatically before test run
- [ ] Repo-layer integration tests — each module's repo gets a `*_test.go` that runs
      against the real test DB (no mocks)
- [ ] Handler-layer unit tests — test request parsing, auth checks, and response shapes
      using a Pine test helper; mock the repo interface
- [ ] Auth flow tests — login, token validation, API key path, super admin bypass
- [ ] RBAC tests — `pkg/rbac` `HasPrivilege` and `CanAccessResource` decision logic
- [ ] CI pipeline — GitHub Actions (or equivalent) runs `go test ./...` and `go build ./...`
      on every push to main and every pull request

---

## Phase 6 — Production Readiness

To be addressed before any real patient data is handled.

- [ ] Secrets management — document how `AUTH_JWT_SECRET`, `POSTGRES_PASSWORD`, and API keys
      are rotated without downtime
- [ ] Database backups — automated daily backup of Postgres volume; verify restore procedure
- [ ] TLS — document reverse proxy setup (Caddy / Nginx) so the server is never exposed
      on HTTP in production
- [ ] CORS policy — lock down allowed origins before the frontend is deployed externally
- [ ] Dependency audit — `go mod tidy`, `govulncheck ./...`, pin all Docker image tags
      (replace `minio/minio:latest`)
- [ ] OpenAPI / Swagger spec — generate or hand-write API documentation so the mobile
      team and future integrations have a contract to work against

---

## Tracking

| Phase                      | Status         |
| -------------------------- | -------------- |
| 1 — Schema & Persistence   | ✅ Done        |
| 2 — Observability          | ✅ Done        |
| 3 — Auth Hardening         | ✅ Done        |
| 4 — API Consistency        | 🔲 Not started |
| 5 — Testing Infrastructure | 🔲 Not started |
| 6 — Production Readiness   | 🔲 Not started |

Update the status column as phases complete:
`🔲 Not started` → `🔄 In progress` → `✅ Done`

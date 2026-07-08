# Tabibu Server — Setup Roadmap

This document tracks everything that must be in place before meaningful business logic
is written. Each item is a prerequisite for a production-grade healthcare system, not
a nice-to-have. Work through phases in order; items within a phase can be done in parallel.

---

## Phase 1 — Schema & Persistence

All modules must have real tables before handlers can do real work.

- [ ] Migration: `persons` table
- [ ] Migration: `patients` table
- [ ] Migration: `visits` table (encounter records)
- [ ] Migration: `clinical` table (consultation notes / SOAP)
- [ ] Migration: `orders` table (drug, lab, imaging orders)
- [ ] Migration: `billing` table (invoices, line items, payments)
- [ ] Migration: `inventory` table (stock items, batches)
- [ ] Migration: `notifications` table
- [ ] Migration: `audit_logs` table (already modelled — needs migration)
- [ ] Verify all existing migrations run cleanly on a fresh database (`tabibu db migrate up`)

---

## Phase 2 — Observability

You cannot operate a healthcare system you cannot see inside.

- [ ] Structured logging middleware — every request logs method, path, status, latency, and
      `user_id` from claims (never log PHI)
- [ ] Request ID middleware — inject `X-Request-ID` header and attach to every log line
- [ ] Metrics endpoint (`/metrics`) — Prometheus-compatible, expose request counts and latencies
      per route, DB query durations
- [ ] Health check endpoint (`/health`) — already used by Docker Compose; verify it checks
      DB connectivity, not just process liveness
- [ ] Structured error responses — standardise all handlers to return
      `{ "error": "...", "code": "..." }` so clients can handle errors programmatically

---

## Phase 3 — Auth Hardening

- [ ] Rate limiting on `POST /account/login` — protect against brute force (suggest: 10
      attempts per IP per minute, exponential backoff)
- [ ] Account lockout after N consecutive failed logins — write failed attempts to DB,
      lock account temporarily
- [ ] Password policy enforcement — minimum length, complexity check on `ResetPassword`
      and `ChangeOwnPassword` before hashing
- [ ] Token expiry and refresh — verify `tokenTTL` is enforced and document the refresh flow
- [ ] API key rotation — `tabibu api-key revoke` exists; document the rotation procedure
      in `fresh-install.md`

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

| Phase | Status |
|-------|--------|
| 1 — Schema & Persistence | 🔲 Not started |
| 2 — Observability | 🔲 Not started |
| 3 — Auth Hardening | 🔲 Not started |
| 4 — API Consistency | 🔲 Not started |
| 5 — Testing Infrastructure | 🔲 Not started |
| 6 — Production Readiness | 🔲 Not started |

Update the status column as phases complete:
`🔲 Not started` → `🔄 In progress` → `✅ Done`

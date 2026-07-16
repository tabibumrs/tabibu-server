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

- [x] Pagination — all 12 `List*` repo methods now accept `listquery.Params` (`page`/`per_page`/
      `sort`/`order`) and return `pkg/listquery.Page[T]` — `{ "data": [...], "options": {
      "meta": {...}, "sort_fields": [...], "filters": [...] } }`. See `design.md` §21.
- [x] Filtering and sorting — standardised on `?sort=`/`?order=asc|desc` across every list
      endpoint via `pkg/listquery.ParseParams`; each endpoint declares its own supported
      filters/sort fields in the response's `options` key instead of a separate doc page.
- [x] Soft delete pattern — audited and fixed: missing `voided`/`persons.voided` filters in
      admin (`GetAccount`, `ListUsers`, `GetUserByEmail`) and the `concept_names` join (concepts
      + clinical vitals); `voided_by`/`date_voided`/`void_reason` Go fields added to 7 models
      that had the DB columns but not the mapping (`orders.Order`, `visits.Visit`,
      `visits.Encounter`, `clinical.Obs`, `clinical.ClinicalDocument`, `forms.FormSubmission`,
      `billing.Bill`); `notifications.deleted`/`deleted_at` renamed to `voided` (migration
      `000011`, `tabibu_schema.sql` updated to v6.3); new `Void<Entity>` write paths + `DELETE`
      routes added for the 7 resources with a full CRUD surface today (`persons.Person`,
      `PersonAddress`, `PersonAttribute`, `patients.Patient`, `PatientIdentifier`, `visits.Visit`,
      `Encounter`) — see `design.md` §7/§21 for the convention and what's deliberately excluded
      (e.g. `clinical.Obs`, which already has its own `ObsStatus` correction state machine).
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

## Phase 7 — Distribution & Packaging

Only relevant once the system is feature-complete and ready to leave developer
machines. Source stays closed — only compiled binaries/packages are ever
distributed publicly, so anything that assumes source-level installation
(`go install`, building from a public clone) is out of scope by design, not
a gap to fill.

`fresh-install.md`/`docker-install.md` are internal, dev-only docs for this
repo and will be **discarded** once a real documentation site exists for
end users — nothing here should depend on them surviving. The actual target
for this phase is narrower and more concrete: **every real distribution
channel installs `docs/man/*.1` such that plain `man tabibu` works
immediately after install, with no manual `MANPATH` step from the user.**
(`--help` needs no packaging work at all — it's built into the binary
already; this phase is specifically about the `man` command working, since
that's the one thing packaging has to get right on the user's behalf.)

- [ ] Docker image — bake `docs/man/*.1` into the image at build time (e.g. a
      `COPY` in the Dockerfile, or run `go generate ./cmd/...` as a build
      step) and set `MANPATH` in the image so `man tabibu` works inside the
      container with no extra step.
- [ ] systemd unit file (`tabibu.service`) for bare-metal/VM installs —
      `Restart=on-failure`, runs as a dedicated non-root user,
      `EnvironmentFile=` for secrets, enabled via `systemctl enable --now
      tabibu` so it starts on boot and restarts if killed. Complements —
      doesn't replace — the in-process panic-restart loop already in
      `cli/server/server.go` (`startCmd`, 5s backoff): that one only catches
      panics inside the running process, not an OS-level kill, OOM, or host
      reboot.
- [ ] `launchd` plist, if a macOS bare-metal target is ever needed — same
      `RunAtLoad`/`KeepAlive` role as the systemd unit above. Lower priority
      than Linux, since hospital server deployments are more likely Linux.
- [ ] Package manager builds (whichever channels end up used to distribute
      the closed-source binary — e.g. a `.deb`/`.rpm` repo or a Homebrew tap)
      — each has its own man-page packaging convention (gzip-compressed
      `.1.gz` is near-universal):
        - Debian/Ubuntu (`.deb`): `debian/tabibu.manpages` + `dh_installman`
        - RHEL/Fedora (`.rpm`): `%files` entry for `/usr/share/man/man1/tabibu*.1*`
        - Homebrew tap: `man1.install` in the formula's `install do` block
- [ ] Release archives (e.g. a private releases channel — tarball/zip) —
      bundle `docs/man/*.1` alongside the binary, plus a small `install.sh`
      that copies them into the right `MANPATH` location and offers to
      install the systemd unit above.
- [ ] Wire man-page regeneration into whatever CI/release pipeline Phase 5
      eventually builds (`go generate ./cmd/...` on every release tag,
      before packaging) — never hand-regenerated at release time.
- [ ] Once the real end-user documentation site exists, confirm it covers
      installation for every channel above — this replaces `fresh-install.md`/
      `docker-install.md`, which are dev-only and not shipped.

---

## Tracking

| Phase                        | Status         |
| ----------------------------- | -------------- |
| 1 — Schema & Persistence      | ✅ Done        |
| 2 — Observability             | ✅ Done        |
| 3 — Auth Hardening            | ✅ Done        |
| 4 — API Consistency           | 🔄 In progress |
| 5 — Testing Infrastructure    | 🔲 Not started |
| 6 — Production Readiness      | 🔲 Not started |
| 7 — Distribution & Packaging  | 🔲 Not started |

Update the status column as phases complete:
`🔲 Not started` → `🔄 In progress` → `✅ Done`

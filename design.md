# Tabibu Server — Design & Development Guide

> Single source of truth for how the backend is structured, extended, and reasoned about.
> If you are an AI agent or a developer adding a feature, **read this first** and follow it.
> When in doubt, match what already exists rather than inventing a new pattern.

Tabibu Server is a Go HTTP backend for a hospital information system. The architecture is
**domain-modular**: each clinical area (patients, pharmacy, lab, billing, …) is a
self-contained module with its own HTTP handlers, database layer, and message-driven processes.
Modules communicate via a shared message broker — never by direct import of concrete types.

---

## 1. Principles

1. **Interfaces, not concrete types, cross module boundaries.** A module exposes a typed `Service`
   interface. Consumers hold the interface; `cmd.go` wires the concrete implementation. Importing
   `*patients.Module` from another module is always wrong.
2. **One source of truth per data contract.** The `repo.Repository` interface owns all DB method
   signatures. The module-level `type Service = repo.Repository` is a direct alias — not a new
   interface — so extending the repo automatically extends the cross-module contract.
3. **Events over direct calls for async work.** Anything that happens _after_ a write (welcome
   notification, cross-module side effects) uses the broker, not a function call. Handlers publish
   and move on; consumers react independently.
4. **Config over code for providers.** All external integrations (email, SMS, push, storage, broker)
   are behind Go interfaces in `pkg/`. Swap providers via `tabibu.toml` or an env var override;
   no code changes required.
5. **GORM for all database operations.** All persistence goes through `*gorm.DB`. GORM models are
   internal to each module's `repo/` package — domain types in `models/` carry no GORM tags.
   Postgres is the only ORM target today — `database.driver`/`DB_DRIVER` is reserved for future
   dual-dialect support but is not currently read anywhere in the code. SQLite (`DB_SQLITE_PATH`)
   is a separate, always-present connection used for the offline queue (§14) and, optionally, the
   SQLite broker provider (§6) — never as an alternate primary schema target.
6. **Compile-time safety over runtime discovery.** Every interface implementation is verified with a
   `var _ Interface = (*Concrete)(nil)` guard at the bottom of the declaration.

---

## 2. Directory layout

```
tabibu-server/
├── main.go                    entry point — signal context → cmd.Execute(ctx)
├── tabibu-example.toml        documented example for tabibu.toml
├── cmd/
│   ├── cmd.go                 Cobra root command; composes cli.* subcommands;
│   │                          PersistentPreRunE loads config; no server logic here
│   └── server.go              server.Run(ctx, *config.Config) — HTTP server start,
│                              Pine setup, module registration, graceful shutdown
├── cli/                       all user-facing CLI subcommands (no import of cmd/)
│   ├── cli.go                 package helpers: APIClient, CLIConfig (~/.tabibu-cli.toml)
│   ├── server.go              tabibu server start/status
│   ├── config.go              tabibu config init/get/set/validate
│   ├── apikey.go              tabibu api-key create/list/revoke
│   ├── privilege.go           tabibu privilege grant/revoke/list
│   └── resource.go            tabibu resource restrict/unrestrict/grant-access/revoke-access
├── config/
│   ├── config.go              Viper-based Load(cfgFile); Config struct with mapstructure tags
│   └── defaults.go            DefaultTOML() — written by `tabibu config init`
├── db/db.go                   pgxpool wrapper
├── middlewares/
│   ├── auth_middleware.go     JWT validation + cookie fallback; CurrentUser helper
│   ├── rbac_middleware.go     RequirePrivilege(checker, privilege)
│   └── apikey_middleware.go   AuthenticateAPIKey(*[]APIKeyEntry) — for /v1/api/*
├── modules/
│   ├── module.go              Module, SubscribingModule, CronModule, APIModule interfaces;
│   │                          Deps + AuthDeps structs
│   └── <domain>/
│       ├── <domain>.go        module entry: New(), RegisterRoutes(), (optionally) RegisterAPIRoutes()
│       ├── models/            domain types only (no DB imports)
│       ├── repo/              Repository interface + GORM implementation files
│       ├── handlers/          HTTP handlers
│       ├── messaging/         constants.go, events.go, messaging.go
│       └── privileges/        privilege string constants (e.g. patients:read)
└── pkg/
    ├── auth/                  JWT Claims + GenerateToken/ParseToken; bcrypt helpers; CookieName
    ├── rbac/                  policy decisions (HasPrivilege, CanAccessResource); Store interface
    ├── broker/                Broker interface + RabbitMQ + Kafka providers
    ├── notify/                EmailSender, SMSSender, PushSender interfaces + providers
    └── storage/               ObjectStore interface + MinIO + S3 providers
```

The directory name is the package name. Avoid stuttering imports like `messaging.Messaging` —
name the type `Manager` or something meaningful so the call site reads `messaging.Manager`.

---

## 3. The module pattern

Every domain is a `module.Module`:

```go
// modules/module.go
type Module interface {
    Name() string
    RegisterRoutes(group *pine.Group)
}
```

Modules that consume broker events also implement `SubscribingModule`:

```go
type SubscribingModule interface {
    RegisterSubscriptions(ctx context.Context, b broker.Broker)
}
```

`cmd/server.go` discovers `SubscribingModule` at startup via a type assertion — no registration
boilerplate:

```go
for _, mod := range mods {
    mod.RegisterRoutes(v1)
    if am, ok := mod.(module.APIModule); ok {
        am.RegisterAPIRoutes(v1api)     // /v1/api/... prefix, API-key gated
    }
    if sm, ok := mod.(module.SubscribingModule); ok {
        sm.RegisterSubscriptions(ctx, messageBroker)
    }
    if cm, ok := mod.(module.CronModule); ok {
        cm.RegisterJobs(cronRunner)
    }
}
```

**`APIModule`** (optional, same discovery pattern) exposes routes on `/v1/api/...`
gated by API-key auth instead of JWT — intended for the management CLI and future
SDKs. The same handler functions can serve both the `/v1/...` (JWT) and
`/v1/api/...` (API-key) groups with no duplication. See §18.

### Layer responsibilities within a module

| Layer         | Holds                                                | Does                                                                        |
| ------------- | ---------------------------------------------------- | --------------------------------------------------------------------------- |
| `<domain>.go` | embeds `repo.Repository`; holds `*messaging.Manager` | Wires dependencies, exposes `Service()`, registers routes and subscriptions |
| `handlers/`   | `repo.Repository` + `*messaging.Manager`             | HTTP in/out, calls repo for data, calls messaging to publish                |
| `repo/`       | `*db.DB`                                             | SQL only — no HTTP, no broker                                               |
| `messaging/`  | `broker.Broker`, `notify.*Sender`                    | Publish + subscribe logic, topic constants, event types                     |
| `models/`     | —                                                    | Pure domain types; no imports from other layers                             |

---

## 4. Repository interface

`repo/repo.go` declares `Repository` — the only place where DB method signatures are defined:

```go
// repo/repo.go
type Repository interface {
    Register(ctx context.Context, req models.RegisterRequest) (models.Patient, error)
    GetPatient(ctx context.Context, id string) (models.Patient, error)
}

var _ Repository = (*Repo)(nil)  // compile-time guard
```

`Repo` implements `Repository`. Each method lives in its own file (`register.go`, `get.go`, …).
Never put multiple SQL operations in a single file just to group them by table.

### Cross-module service interface

The module entry file exposes a type alias so consumers hold one interface with no duplication.
`Module` **embeds** `repo.Repository` — all methods are promoted automatically. Never add manual
wrapper methods that delegate to the repo; they duplicate the contract that embedding already
provides for free.

```go
// patients/patients.go
type Service = repo.Repository   // alias, not a new interface

type Module struct {
    repo.Repository               // embedded — all repo methods promoted onto Module
    messaging *messaging.Manager
}

var _ Service = (*Module)(nil)   // compile-time guard: embedding satisfies the alias

func New(deps module.Deps) *Module {
    return &Module{
        Repository: repo.New(deps.DB),
        messaging:  messaging.New(deps.Broker, deps.Email, deps.SMS),
    }
}

func (m *Module) Service() Service { return m.Repository }
```

A module that needs one or more other modules' Services declares its own `Deps` struct —
the same shape as a module's `Config` struct (e.g. `concepts.Config`), just carrying `Service`
interfaces instead of scalar settings — and takes it as a second constructor argument. This is
the convention to use, in preference to a one-off `NewWith<Dep>` constructor per dependency
combination: it reads clearly at the call site via named fields, and adding a dependency later
is one new struct field, never a constructor rename.

```go
// billing/billing.go
type Deps struct {
    Patients patients.Service
}

func New(deps module.Deps, d Deps) *Module {
    return &Module{
        Repository: repo.New(deps.DB, d.Patients),
    }
}
```

A consuming module in `cmd.go`:

```go
patientsMod := patients.New(deps)
billingMod  := billing.New(deps, billing.Deps{Patients: patientsMod.Service()})
```

**Rule:** consumers depend on `patients.Service` (the interface). They never import
`*patients.Module` or call `patients.New` themselves.

---

## 5. Messaging (pub/sub)

Each module that publishes or subscribes owns a `messaging/` sub-package with exactly three files:

| File           | Contains                                                 |
| -------------- | -------------------------------------------------------- |
| `constants.go` | Topic name constants and consumer group name constants   |
| `events.go`    | Event payload structs (serialised as JSON by the broker) |
| `messaging.go` | `Manager` struct — `Publish*` methods and `Subscribe`    |

### Topic naming

```
<module>.<event>                  patients.registered
<module>.<resource>.<event>       appointments.slot.cancelled
```

Topic strings are constants in the **publishing module**. Subscribers import the constant —
never hardcode a topic string at a call site.

### Consumer groups and fan-out

Multiple modules subscribe to the same topic by using **different consumer group names**. Each
group receives an independent copy of every message (fan-out). Same group = competing consumers.

```
patients.updates topic
  └── group: realtime.hub            → pkg/notify/realtime (fans out to connected clients — §22)
  └── group: pharmacy-patients       → pharmacy/messaging (hypothetical — create medication profile)
```

The first group is real (`realtime.hub`, subscribed by `Hub.Subscribe`, §22); the second
illustrates that a topic already carrying a realtime broadcast can still gain an ordinary
subscriber later with zero interference — each group gets its own independent copy, per the
`Broker.Subscribe` contract below. §22 covers this in more depth for the realtime case
specifically.

Consumer group name constants live in `constants.go` of the subscribing module — not hardcoded
inline.

### Handler naming

- `Publish<Event>` for methods that publish to the broker.
- `on<Event>` (lowercase, unexported) for consumer handlers.

```go
func (m *Manager) PublishPatientRegistered(ctx context.Context, p models.Patient) error { … }
func (m *Manager) onPatientRegistered(ctx context.Context, msg broker.Message) error    { … }
```

### Dead-letter queue

Messages that fail after `BROKER_MAX_RETRIES` attempts are automatically dead-lettered:

- **RabbitMQ** → exchange `tabibu.dlq`, routing key = original topic
- **Kafka** → topic `<original-topic>.dlq`
- **SQLite** — no dead-letter queue; nacked messages are re-delivered indefinitely until they succeed

Design consumer handlers to be idempotent. Do not assume a message arrives exactly once.

### Publishing from a handler

Publish is fast (sub-millisecond). Call it inline after the DB write, log on error, and never
fail the HTTP request because of a broker error:

```go
if err := h.messaging.PublishPatientRegistered(c.Context(), patient); err != nil {
    logger.Error("patients: publish registered event: ", err.Error())
}
```

---

## 6. Provider pattern

All external integrations are behind Go interfaces in `pkg/`. A factory in `cmd.go` reads the
provider env var and returns the concrete implementation. Consuming code only sees the interface.

```
pkg/broker/broker.go       → broker.Broker interface
pkg/notify/email.go        → notify.EmailSender
pkg/notify/sms.go          → notify.SMSSender
pkg/notify/push.go         → notify.PushSender
pkg/storage/storage.go     → storage.ObjectStore
```

### Broker providers

| Provider | `BROKER_PROVIDER` | External service           | When to use                             |
| -------- | ----------------- | -------------------------- | --------------------------------------- |
| RabbitMQ | `rabbitmq`        | Yes — AMQP server          | Multi-server; durable message exchange  |
| Kafka    | `kafka`           | Yes — Kafka cluster        | High-throughput; event-stream workloads |
| SQLite   | `sqlite`          | No — uses `DB_SQLITE_PATH` | Single-server; no infra overhead        |

The SQLite broker uses the same watermill-sqlite bus as the offline queue (`db.DB.SQLite`).
Each topic is a pair of tables (`watermill_<topic>` + `watermill_offsets_<topic>`). Because
SQLite is co-located with the process it is never "offline" — the offline wrapper is not applied.

To add a new provider: implement the interface in `pkg/<pkg>/providers/<name>/`, add a case to
the relevant factory in `cmd/server.go`, and document the new config key in `config/config.go`

- `tabibu-example.toml`.

---

## 7. Database conventions

- **GORM + `*gorm.DB`** — all queries go through GORM. No raw `pgx` calls in repo code.
- **Always use `WithContext`** — `r.db.WithContext(ctx)` on every query to propagate deadlines
  and cancellation.
- **GORM models live where the mapping complexity demands it:**
  - **1:1 with a table, no transformation** (the common case — most domain types map directly
    onto a single table): put `gorm:"..."` tags and a `TableName()` method **directly on the
    domain struct** in `models/`. One struct, one file, no duplication. This is the default —
    see `modules/notifications/models/notifications.go` or `modules/persons/models/models.go`.
  - **Projection/transformation across tables** (a domain type that joins or reshapes more than
    one table, e.g. `patients.Patient` combining `persons` + `patients`): keep GORM models
    private to `repo/models.go` (exported structs, e.g. `PersonModel`, `PatientModel` — exported
    so other modules' repos can reference them for joins) with a `TableName()` method, plus an
    exported `ToX(m XModel) models.X` converter at the bottom of the file. Domain types in
    `models/` stay GORM-tag-free in this case.
- Handlers and services only ever see domain types either way — the GORM tags on a 1:1 domain
  struct don't leak into the HTTP layer, they just avoid a redundant mirror struct.
- **Transactions** — `r.db.Transaction(func(tx *gorm.DB) error {...})`. No manual Begin/Commit.
- **Soft deletes** — two conventions, both "bool, never `DeletedAt`," split by what the row is:
  - **`voided bool`** — transactional/clinical-fact tables (patients, visits, encounters, obs,
    orders, bills, ...). Filter with `WHERE voided = false`. Write paths use a `Void<Entity>`
    repo method (e.g. `VoidPatient`, `VoidPerson`) that also sets `voided_by`/`date_voided`/
    `void_reason` when the table has those columns (§19) — see `modules/patients/repo/void.go`
    for the pattern. `Void<Entity>` is the naming convention for new soft-delete write paths;
    `extension.DeleteExtension` predates it and isn't being renamed.
  - **`retired bool`** — lookup/reference/catalog tables (roles, concept classes, identifier
    types, visit types, ...) — "deactivate this definition," not "delete this record." Filter
    with `WHERE retired = false`. Not every table has either column: append-only ledgers
    (`audit_logs`, payment/transaction tables) are intentionally immutable, and a handful of
    small fixed catalogs (`concept_datatypes`, `roles`) have neither — confirm against
    `tabibu_schema.sql` before assuming a table should have one.
  - **Never** GORM's built-in `DeletedAt` soft-delete, for either convention.
- **UUIDs** — generate with `uuid.New().String()` (type `string`); store as `type:uuid` in the
  GORM tag. No `[16]byte` scanning needed.
- **Error wrapping** — `fmt.Errorf("<module>: <operation>: %w", err)`. Include the module name
  so log lines are traceable without a stack trace.

---

## 8. HTTP conventions

- Routes are registered under `/v1` in `RegisterRoutes(*pine.Group)`.
- `v1.Group("/patients")` scopes all routes for the module.
- Handlers return `error`. Use `c.Status(http.StatusXxx).JSON(payload)` for success responses.
- Bind request bodies with Pine's JSON binding. Validate at the handler boundary — never in
  the repo layer.

### Error responses — always `pkg/apierr.Error` / `h.Error`, one code per meaning

Every error response — in handlers **and** middleware — goes through `pkg/apierr`, never a
handwritten `c.Status(code).JSON(map[string]string{"error": ...})` literal, and never a
`Respond(c, status, code, "some literal message")` call with an inline message. Instead,
every fixed-meaning error is a named `Code` constant declared once in `pkg/apierr/codes.go`,
each self-registering its own `(status, message)` pair:

```go
// pkg/apierr/codes.go
var CodeIDRequired = newCode("id_required", http.StatusBadRequest, "id is required")
```

Call sites pass only the code — never a status or message literal:

```go
// In a handler — Handler embeds apierr.Responder, so h.Error is available:
if id == "" {
    return h.Error(c, apierr.CodeIDRequired)
}

// In middleware — no Handler struct to embed into, call the package function directly:
return apierr.Error(c, apierr.CodeMissingToken)

// Internal/unexpected error (DB failure, etc.) — pass the real error as the optional
// trailing argument. It's logged server-side; the client only ever sees CodeInternal's
// generic message. Never format err.Error() into a message string yourself — that's
// exactly the internal-detail leak (DB errors, file paths) this exists to prevent.
if err != nil {
    return h.Error(c, apierr.CodeInternal, err)
}
```

`Error(c *pine.Ctx, code Code, err ...error) error` looks up `code`'s registered status and
message from the catalog and writes the response — the single function every code-based error
response goes through, whether or not it carries a wrapped `err`. `h.Error` (via the
`apierr.Responder` type every module's `Handler` struct embeds) is pure ergonomics — same
function, promoted so handlers can write `h.Error(...)` instead of `apierr.Error(...)`.

**One `Code` per distinct meaning — this is the entire point.** Do not reuse an existing code
for a new, different message; mint a new one in `codes.go` instead. A future public
error-code lookup table (`code → what it means`) is only useful if that mapping is fixed —
reusing `CodeInvalidRequest` for both "id is required" and "unknown policy: X" would make the
table meaningless. Response shape: `{ "error": "<message>", "code": "<registered code>" }`.

`Respond(c, status, code, message)` still exists as the low-level primitive `Error` is built
on, and stays public **only** as an escape hatch for the rare call site where the message is
genuinely dynamic at runtime — forwarding an upstream error verbatim, echoing back a caller's
invalid input (e.g. `"unknown policy: " + req.Policy`). These sites tag themselves with one of
the generic fallback codes (`CodeInvalidRequest`, `CodeUnauthorized`, `CodeNotFound`,
`CodeConflict`) since there's no fixed message to name a specific code after. Reaching for
`Respond` directly, or for a generic fallback code, should be rare — a recurring case belongs
in the catalog with its own name.

### Route prefixes

| Prefix        | Auth                                                   | Intended consumers          |
| ------------- | ------------------------------------------------------ | --------------------------- |
| `/v1/...`     | JWT (`Authorization: Bearer`) or HttpOnly cookie (web) | App clients (mobile, web)   |
| `/v1/api/...` | API key (`Authorization: Bearer sk_...`)               | Management CLI, future SDKs |

`/v1/api/...` routes are registered in `RegisterAPIRoutes(*pine.Group)` — an optional method
on `module.APIModule` (see §3). The API key middleware sets `IsSuperAdmin: true` in claims, so
existing `RequirePrivilege` guards are naturally bypassed for API-key callers. The `/health`
endpoint sits outside both prefixes and is public.

---

## 9. Coding conventions

- **Package names** equal the directory name. No stuttering: `messaging.Manager`, not
  `messaging.Messaging`.
- **File names** are lowercase, no underscores for Go files: `get.go`, `register.go`,
  `post_handlers.go`. Underscores only where Go convention demands it (`_test.go`).
- **Unexported methods/functions** inside a package stay lowercase. Go's visibility rules are
  the access-control mechanism — no need for `internal/` unless the package genuinely must
  block cross-module import.
- **No comments describing what the code does.** Only add one when the WHY is non-obvious.
- **No raw SQL strings** — use GORM's query API. Raw SQL (`r.db.Raw(...)`) is acceptable only
  for complex joins that GORM cannot express cleanly; document why with a comment.
- **Compile-time interface guards** on every concrete type that implements an interface:
  ```go
  var _ broker.Broker = (*RabbitMQ)(nil)
  ```

---

## 10. Adding a new module (checklist)

1. Create `modules/<name>/` with the following files at minimum:

   ```
   modules/<name>/
     <name>.go          module entry
     models/<name>.go   domain types
     repo/
       repo.go          Repository interface + Repo struct + compile guard
       <method>.go      one file per repo operation
     handlers/
       handlers.go      Handler struct + New()
     messaging/         (if the module publishes or subscribes)
       constants.go
       events.go
       messaging.go
   ```

2. Define `Repository` in `repo/repo.go`. Add `type Service = repo.Repository` and
   `var _ Service = (*Module)(nil)` in `<name>.go`.

3. Implement `Name()` and `RegisterRoutes(*pine.Group)`.

4. If the module subscribes to broker events, implement `RegisterSubscriptions(ctx, b)` — it
   is discovered automatically via type assertion in `cmd.go`.

5. Add `<name>.New(deps)` to the `mods` slice in `cmd/server.go`.

6. If the module exposes data to other modules, add a `Service()` method and wire it in
   `cmd/server.go`.

7. If the module needs CLI/SDK-accessible routes: implement `RegisterAPIRoutes(*pine.Group)`.
   The same handler functions can serve both the JWT `/v1/...` and API-key `/v1/api/...` groups.

### Module configuration — never duplicate a config section

A module that needs settings from `config/config.go` takes the corresponding `config.XConfig`
type directly as a `New(...)` parameter — it does **not** declare its own `Config` struct that
hand-copies the same fields. `modules/module.go` already imports `config` for
`AuthDeps.APIKeys *[]config.APIKeyEntry`, so this is not a new layering violation.

- If the module owns 100% of a `[section]`, its constructor just takes `config.XConfig` by value
  (e.g. `notifications.New(deps, hub, cfg.Notifications)`).
- If it also needs a scalar that lives in a *different* section because that section serves
  other purposes too (e.g. `config.ServerConfig.LogLocation`, which also configures the HTTP
  port), take that as a separate plain parameter — never copy it into a second, module-owned
  struct just to bundle it alongside the owned section.

Hand-copying fields into a parallel struct is a real drift risk, not just boilerplate: it gives
two places that can each assert their own default for the same setting, and they can silently
diverge over time.

---

## 11. Adding a new route to an existing module

1. Add the method signature to `repo/repo.go` (`Repository` interface).
2. Implement it in a new file under `repo/` (e.g. `repo/update.go`).
3. Add the handler function to `handlers/` (e.g. `handlers/patch_handlers.go`).
4. Register the route in `RegisterRoutes`.

Never add methods to `Module` directly for data operations. `Module` embeds `repo.Repository`,
so all repo methods are already promoted onto it. A manual wrapper that delegates to the embedded
field is always redundant and must not be written.

---

## 12. What lives where (quick reference)

| Question                         | Answer                                                                                                                                                                                      |
| -------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Where are domain types?          | `modules/<name>/models/`                                                                                                                                                                    |
| Where are DB operations?         | `modules/<name>/repo/`                                                                                                                                                                      |
| Where are GORM models?           | On the domain struct in `models/` if it's 1:1 with a table (§7); in `modules/<name>/repo/models.go` (exported) only if the domain type is a cross-table projection                          |
| Where are topic strings?         | `modules/<name>/messaging/constants.go` in the **publishing** module                                                                                                                        |
| Where are event payloads?        | `modules/<name>/messaging/events.go` in the **publishing** module                                                                                                                           |
| Where are privilege constants?   | `modules/<name>/privileges/privileges.go` in the owning module                                                                                                                              |
| How do I return an error?        | `h.Error(c, apierr.CodeX)` / `apierr.Error(c, apierr.CodeX)`, add `err` as a trailing arg for internal errors (§8) — never an inline `map[string]string{"error": ...}` or a literal message |
| Where do I add a provider?       | `pkg/<pkg>/providers/<name>/` + a case in `cmd/server.go`                                                                                                                                   |
| Where do I add a config setting? | `config/config.go` (Viper key + default) + `tabibu-example.toml`                                                                                                                            |
| Where is the module registered?  | `mods` slice in `cmd/server.go`                                                                                                                                                             |
| Where are CLI subcommands?       | `cli/<command>.go` — never in `cmd/`                                                                                                                                                        |
| Where is cross-module wiring?    | `cmd/server.go` only                                                                                                                                                                        |
| Where is the Cobra root?         | `cmd/cmd.go` — entry point, no server logic                                                                                                                                                 |

---

## 13. Notifications module

### Transient vs persistent notifications

Not all notifications belong in the database. The distinction:

| Kind           | Example                                                  | How to send                                                                                          |
| -------------- | -------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| **Transient**  | OTP codes, welcome emails, password-reset links          | Call `notify.*Sender` directly from the module's messaging manager                                   |
| **Persistent** | Appointment reminders, lab results, prescription updates | Publish `NotificationRequest` on `notifications.send`; the notifications module records + dispatches |

Transient notifications are fire-and-forget: no DB record, no delivery tracking, no
read/unread state. Persistent notifications appear in the patient/staff notification
centre and are tracked per-recipient and per-channel.

### Schema overview

| Table                     | Purpose                                                      |
| ------------------------- | ------------------------------------------------------------ |
| `notifications`           | Content record — one row per event, shared across recipients |
| `notification_targets`    | Fan-out — one row per recipient (`person_id`)                |
| `notification_deliveries` | One row per channel dispatch attempt (push / email / SMS)    |
| `push_notification_data`  | Expo push tokens; one row per logged-in device per person    |

`notification_targets` uses `person_id` (not `user_id`) so both patients and staff
receive notifications without requiring a user account.

`channel`, `provider`, and `status` on `notification_deliveries` are open-ended text —
adding a new provider or channel requires no schema migration.

### Publishing a persistent notification

Any module that needs a persistent notification publishes `NotificationRequest` on
`TopicNotificationRequest`. The notifications module subscribes, writes the DB records,
and dispatches all channels.

```go
// modules/notifications/messaging/events.go
type NotificationRequest struct {
    Type               string                     `json:"type"`
    Title              string                     `json:"title"`
    Body               string                     `json:"body"`
    Payload            models.NotificationPayload `json:"payload"`
    TargetResourceID   string                     `json:"target_resource_id,omitempty"`
    TargetResourceType string                     `json:"target_resource_type,omitempty"`
    Recipients         []Recipient                `json:"recipients"`
    Channels           []string                   `json:"channels"` // "push", "email", "sms"
}

type Recipient struct {
    PersonID string `json:"person_id"`
    Email    string `json:"email,omitempty"`
    Phone    string `json:"phone,omitempty"`
}
```

Publishing module example:

```go
payload, _ := json.Marshal(messaging.NotificationRequest{
    Type:  "appointment.reminder",
    Title: "Appointment tomorrow",
    Body:  "Your appointment is at 09:00 tomorrow.",
    Payload: notifmodels.NotificationPayload{
        Action: appointmentsMessaging.AppointmentAction(appt.ID),
    },
    Recipients: []messaging.Recipient{{PersonID: patient.PersonID, Email: patient.Email}},
    Channels:   []string{"push", "email"},
})

b.Publish(ctx, broker.Message{
    Topic:   messaging.TopicNotificationRequest,
    Payload: payload,
})
```

This shape is illustrative (`appointmentsMessaging` isn't a real package yet); for a real,
working publish call, see `modules/patients/messaging/messaging.go`'s
`PublishPatientRegistered` (§22) — welcome email/SMS on patient registration, no `Action`
needed for that one.

The topic constant and `NotificationRequest` type are **owned by the notifications module**
since it is the consumer. Publishing modules import them — never hardcode the topic string.

### Payload and action

The `payload` jsonb column on `notifications` carries routing intent for the frontend.
`Action` is the only reserved key.

```go
type NotificationPayload struct {
    Action *NotificationAction `json:"action,omitempty"`
}

type NotificationAction struct {
    ActionType string         `json:"actionType"`
    Module     string         `json:"module"`
    Params     map[string]any `json:"params,omitempty"`
}
```

`modules/notifications/utils` provides the base constructor:

```go
notifutils.NavigateTo("appointments", map[string]any{"appointment_id": appt.ID})
// → &NotificationAction{ActionType: "navigate", Module: "appointments", Params: {...}}
```

Modules define their own typed helpers in `messaging/notifications.go` and keep their
routing vocabulary self-contained:

```go
// modules/patients/messaging/notifications.go
func EncounterAction(patientID, encounterID string) *notifmodels.NotificationAction {
    return notifutils.NavigateTo("encounters", map[string]any{
        "patient_id":   patientID,
        "encounter_id": encounterID,
    })
}
```

### Domain models as GORM models (exception)

The notifications domain models (`models/notifications.go`) carry GORM tags and
`TableName()` methods directly. This is an intentional exception to the standard
pattern (§7): the notification types map 1:1 to their tables with no transformation
needed, so a separate `repo/models.go` layer would add nothing.

Do **not** apply this exception to other modules without the same 1:1 justification.

### Device token registration

`POST /v1/notifications/device` registers or updates an Expo push token. The mobile
client calls this on login and whenever the OS issues a new token. Body fields match
`models.PushNotificationData` (`person_id`, `push_token`, `device_id`, `device_name`,
`provider`). If `device_id` is provided, an existing token for that device is updated
rather than creating a duplicate row.

---

## 14. Offline resilience

Tabibu is designed to operate in low-connectivity environments. The architecture guarantees:

- **The local Postgres + SQLite pair is always up** (co-located with the server process).
- **All internet-dependent operations degrade gracefully** when connectivity is lost: email,
  SMS, push notifications, object storage uploads, and broker publishes are queued locally
  and replayed **in FIFO order** when the connection is restored.

### How it works

`pkg/netstatus/netstatus.Monitor` wraps `github.com/iamcalledrob/netstatus` and exposes
`IsOnline() bool`. It is started by `cmd.go` and passed into every provider via `module.Deps`.

`pkg/offline/` is the offline resilience package. It owns a watermill-sqlite bus (FIFO
queue backed by the always-present `db.DB.SQLite` connection). The key types are:

| Type                  | Description                                          |
| --------------------- | ---------------------------------------------------- |
| `offline.Queue`       | Shared watermill-sqlite bus; create once in `cmd.go` |
| `offline.EmailQueue`  | Implements `notify.EmailSender`; wraps a real sender |
| `offline.SMSQueue`    | Implements `notify.SMSSender`                        |
| `offline.PushQueue`   | Implements `notify.PushSender`                       |
| `offline.BrokerQueue` | Implements `broker.Broker`; only Publish is queued   |
| `offline.StoreQueue`  | Implements `storage.ObjectStore`; only Put is queued |

### Provider initialization pattern

Every provider's `New()` accepts `*offline.Queue` and `*netstatus.Monitor` as the last two
parameters and returns the **interface** type (not the concrete struct):

```go
// pkg/notify/providers/postal/postal.go
func New(baseURL, apiKey, from string, q *offline.Queue, mon *netstatus.Monitor) notify.EmailSender {
    s := &sender{...}
    if q != nil && mon != nil {
        return offline.NewEmailQueue(q, s, mon)  // offline-aware wrapper
    }
    return s  // direct sender (no offline support)
}
```

The factory functions in `cmd.go` pass `offlineQ` and `netmon` through:

```go
emailSender, err := newEmailSender(ctx, cfg.Email, offlineQ, netmon)
```

If a provider is never initialised (e.g. SMS is not configured), no queue worker is
registered for it — no wasted resources.

### Routing rule (every Send/Put/Publish)

```
if queue not drained OR offline → enqueue (FIFO preserved)
else → call real provider
    if call fails AND went offline → enqueue
    else → propagate error
```

The `IsDrained` check prevents a newly-online call from jumping the queue ahead of
messages that arrived during the outage.

### SQLite tables created automatically

| Table                       | Purpose                                                   |
| --------------------------- | --------------------------------------------------------- |
| `watermill_offline_email`   | Queued email payloads                                     |
| `watermill_offline_sms`     | Queued SMS payloads                                       |
| `watermill_offline_push`    | Queued push notification payloads                         |
| `watermill_offline_broker`  | Queued broker publish payloads                            |
| `watermill_offline_storage` | Queued storage upload metadata                            |
| `watermill_offline_poison`  | Dead-letter: messages that exceeded `OFFLINE_MAX_RETRIES` |

### File buffering for offline storage uploads

When `StoreQueue.Put` is called while offline, the bytes are written to
`OFFLINE_STORAGE_DIR/{uuid}_{key}` (created if absent). The SQLite row records the local
path, key, size, and content type. The handler reads the file, uploads it, and deletes the
temp file on success. If the temp file is missing on replay the error surfaces via the
router's retry/poison-queue middleware.

### Relevant env vars

| Var                      | Default              | Description                                       |
| ------------------------ | -------------------- | ------------------------------------------------- |
| `DB_SQLITE_PATH`         | `./tabibu.db`        | Shared file for GORM cache + offline queue        |
| `OFFLINE_STORAGE_DIR`    | `./offline-uploads/` | Temp dir for buffered file uploads                |
| `OFFLINE_MAX_RETRIES`    | `10`                 | Attempts before dead-lettering                    |
| `OFFLINE_RETRY_INTERVAL` | `60`                 | Seconds; base of exponential backoff (max 30 min) |

---

## 15. Cron job registry

All periodic background jobs in the application run through `pkg/cron.Runner`. This is
the **only** place Pine cron jobs are started — never create a `pinecron.Cron` directly
outside this package.

### How it works

`pkg/cron.Runner` wraps Pine's `*cron.Cron`. `cmd.go` creates one instance, iterates
modules to collect jobs, then calls `Start()` once:

```go
cronRunner := pkgcron.New()
for _, mod := range mods {
    if cm, ok := mod.(module.CronModule); ok {
        cm.RegisterJobs(cronRunner)
    }
}
cronRunner.Start()
```

This is the same discovery pattern as `SubscribingModule` — no registration boilerplate
in `cmd.go` beyond the loop.

**Important**: all `RegisterJobs` calls must complete before `Start()`. Pine snapshots
the job list at start time; jobs added after `Start()` are silently ignored.

### Adding a new periodic job

1. Implement `module.CronModule` on the relevant module:
   ```go
   func (m *Module) RegisterJobs(r *pkgcron.Runner) {
       r.Register(pinecron.Job{Fn: m.myJob, Time: 30 * time.Minute})
   }
   ```
2. `cmd.go` discovers it automatically — no other files change.
3. The job function must return `error`. If it returns an error, Pine logs it and
   retries after the `Time` sleep (with `RestartOnError: true` set on the runner).
   Do not return errors for expected-empty runs (e.g. no candidates found) — return `nil`.

---

## 16. Notification escalation

When a push or SMS notification is sent but never acknowledged (device has notifications
disabled, stale push token, disconnected phone number), the notifications module
escalates it to email after a configurable threshold.

### How it works

1. A Pine cron job runs hourly (default).
2. `GetEscalationCandidates` queries for unread notification targets whose push/SMS
   delivery is older than the threshold and have no existing email delivery.
3. Candidates are grouped by recipient email address — **one email per person** containing
   all their unread notifications. This avoids flooding a user's inbox.
4. A `NotificationDelivery` row (`channel="email", provider="escalation"`) is recorded
   per target regardless of send success, so the escalation check is idempotent.

### Email lookup

Recipient email is read from `persons.email` via a JOIN in `GetEscalationCandidates`.
No email is stored redundantly on `notification_targets` — the `person_id` FK is the
single source of truth.

### Templates

Email templates live in `templates/notifications/` at the project root and are embedded
at compile time via `templates.FS` (`templates/templates.go`):

```
templates/
  templates.go              package templates; //go:embed notifications; var FS embed.FS
  notifications/
    escalation.html         HTML email (inline styles, one card per notification)
    escalation.txt          Plain-text fallback
```

Template data is `escalationEmailData{Notifications []escalationItem}`.

### Configuration

| Env var                                    | Default | Description                    |
| ------------------------------------------ | ------- | ------------------------------ |
| `NOTIFICATIONS_ESCALATION_THRESHOLD_HOURS` | `12`    | Hours unread before escalating |
| `NOTIFICATIONS_ESCALATION_INTERVAL_HOURS`  | `1`     | Hours between cron checks      |

Both have in-code defaults in `notifications.Config.withDefaults()` — zero-value Config
is valid and uses the documented defaults.

---

## 17. RBAC & Authentication

### Two orthogonal questions

- **"Who can do what?"** — `roles` + `role_privileges` (privilege strings per role,
  checked live, no caching — a grant/revoke takes effect on the very next request).
- **"Which specific rows are visible?"** — `restricted_resources` +
  `resource_access_grants`, generic across every table via `(resource_table,
resource_id)`. These two tables are completely separate from `roles`/`role_privileges`
  and were added without touching that schema at all.

Both questions are answered by `pkg/rbac.Checker`, which holds zero SQL — it composes a
small `Store` interface (implemented structurally by `modules/admin/repo`) into two
decisions: `HasPrivilege` and `CanAccessResource`. Persistence (admin) and policy (rbac)
are deliberately separate packages.

### `pkg/auth` — JWT claims

```go
type Claims struct {
    UserID       string
    RoleID       int
    IsSuperAdmin bool
    jwt.RegisteredClaims
}
```

`IsSuperAdmin` is **not a DB column**. It's resolved once at login by comparing the
authenticated user's email (joined from `persons`) against `AUTH_SUPER_ADMIN_EMAIL` in
config, then baked into the token. Reassigning super_admin is purely a config change —
whoever's email matches becomes super_admin on their next login, no migration, no DB
write. A planned CLI tool will edit that config value directly. Trade-off: if the
configured email changes mid-session, an already-issued token keeps its stale
`IsSuperAdmin` value until it expires (bounded by `AUTH_TOKEN_TTL_HOURS`).

super_admin bypasses every check — both `middlewares.RequirePrivilege` and
`rbac.Checker.CanAccessResource` short-circuit to true before touching the DB. An
ordinary "admin" role gets no automatic bypass; it goes through the same privilege
checks as any other role, and can be granted `rbac.PrivilegeViewRestricted` to see every
restricted record platform-wide without needing an explicit per-record grant — the
"escalated, but still checked" tier between an explicit grant and the super_admin
bypass.

### Token delivery — cookie for web, body for mobile

`POST /v1/account/login` delivers the token two ways simultaneously, because the two
client types have no shared transport:

- **Body** (`{"token": "...", ...}`) — every client gets this. Mobile (no cookie jar in
  the way browsers have one) extracts it and sends it explicitly as
  `Authorization: Bearer <token>` on every request.
- **`Set-Cookie`** (`pkg/auth.CookieName`, HttpOnly + Secure + SameSite=None) — web
  clients never read this in JS (that's the point — HttpOnly blocks XSS token theft);
  the browser attaches it automatically on every subsequent request.

`middlewares.Authenticate` checks the `Authorization` header first (explicit, mobile's
signal) and falls back to the cookie only if that header is absent (web's signal) — so
the same middleware serves both transports with no per-client branching.

`POST /v1/account/logout` clears the cookie (`c.DeleteCookie`). It's ungated and
idempotent — clearing a cookie that may not exist is harmless, and JWTs are stateless
(no server-side session/blacklist), so there's nothing else for logout to invalidate.

**Operational requirement**: a credentialed cross-origin cookie needs `ALLOWED_URL` set
to the frontend's exact origin — the CORS spec forbids combining a wildcard origin with
`Access-Control-Allow-Credentials: true`, so the default `*` silently drops the cookie
on any cross-origin request.

### Gating a route

Two middleware, always chained in this order (`Authenticate` must run first — it's what
populates the claims `RequirePrivilege` reads):

```go
group := v1.Group("/patients", deps.Auth.Middleware, middlewares.RequirePrivilege(deps.Auth.RBAC, privileges.ManagePatients))
```

Since `Group(prefix, middlewares...)` applies uniformly to every route on that group,
a path needing different privileges per HTTP method (e.g. `GET` needs `ViewPatients`, `POST`
needs `ManagePatients`) gets **one `v1.Group(...)` call per privilege level**, all sharing the
same path prefix — this is safe, `Group()` just returns a new value each time, nothing
is mutated or double-registered. See `modules/patients/patients.go` for the canonical
example.

### Record-level checks inside a handler

Route-level privilege gating answers "can this role hit this endpoint at all." Whether
one specific row is visible is a separate, per-request check a handler makes directly:

```go
claims, _ := middlewares.CurrentUser(c)
can, err := h.rbac.CanAccessResource(c.Context(), claims.UserID, claims.RoleID, claims.IsSuperAdmin, "patients", id)
```

This is the **one call any module makes** for record-level visibility — no per-table ACL
schema or repo methods needed. Restricting/granting access to a row is handled
generically by `admin`'s `/admin/resources/:table/:id/...` routes, not duplicated in
each owning module. The `"patients"` literal above is exactly what `meta.resource_table`
reports back on `GET /patients`/`GET /patients/:id` (§21) — a client never hardcodes it.

### Privilege string ownership

Each module owns its own privilege constants in a `privileges/` subpackage, mirroring
the topic-string-ownership convention in §5:

```go
// modules/patients/privileges/privileges.go
const (
    Read  = "patients:read"
    Write = "patients:write"
)
```

### Bootstrapping

The very first user (and therefore the first super_admin) has to be seeded directly via
SQL — a `persons` row + a `users` row — since `admin.CreateUser` is itself
privilege-gated. As long as that seeded person's email matches `AUTH_SUPER_ADMIN_EMAIL`,
logging in immediately grants super_admin with no further setup.

### Configuration

| Env var                  | Default            | Description                                       |
| ------------------------ | ------------------ | ------------------------------------------------- |
| `AUTH_JWT_SECRET`        | insecure dev value | Signs/verifies JWTs — always override outside dev |
| `AUTH_TOKEN_TTL_HOURS`   | `24`               | JWT lifetime                                      |
| `AUTH_SUPER_ADMIN_EMAIL` | _(required)_       | Compared at login, never stored                   |

### Token expiry — no refresh flow

`AUTH_TOKEN_TTL_HOURS` is enforced automatically: `jwt/v5`'s `ParseToken`
(`pkg/auth/jwt.go`) rejects an expired token's `exp` claim on every request
through `middlewares.Authenticate`, with no separate expiry check needed.
There is no refresh-token endpoint — when a token expires, the client
re-authenticates with credentials via `POST /v1/account/login` to get a new
one. This is a deliberate simplification, not a gap: a single JWT with a
fixed TTL is enough for the current client model, and adding refresh tokens
(issuance, storage, rotation) is a real feature to revisit only if session
longevity becomes a problem in practice.

### Login rate limiting and account lockout

`POST /v1/account/login` sits behind its own rate limiter (10 requests per
IP per minute) — a stricter, dedicated `pine/limiter` instance separate from
the global one, scoped via its own `Group()` call (`modules/admin/admin.go`)
per the "one `Group()` per differing middleware requirement" rule above.

Independently, each user account tracks `failed_login_attempts` and
`locked_until` (`users` table). Five consecutive failed logins locks the
account for 15 minutes; a successful login resets the counter. Both the
rate-limit and lockout thresholds are hardcoded Tabibu policy constants
(`modules/admin/admin.go`, `modules/admin/repo/authenticate.go`,
`pkg/auth/password.go`), not `tabibu.toml`/env-var configuration — an
operator must not be able to loosen them. A locked account gets a distinct
`423 account_locked` response rather than the generic `401`, favoring
usability over strict enumeration-resistance.

---

## 18. Configuration file & CLI tool

### Config file (`tabibu.toml`)

Non-secret structural settings live in `tabibu.toml`; secrets (DB password, JWT secret,
provider API keys) stay in environment variables and are never written to the file. Viper
reads both and merges them: **env vars always override the file**.

Resolution order (first match wins):

1. `--config <path>` CLI flag
2. `./tabibu.toml` (same directory as the binary)
3. `/etc/tabibu/tabibu.toml` (system install)
4. Env vars alone (no file needed)

**Backward compatibility**: existing `.env` files and Docker Compose `environment:` blocks
work unchanged. Old flat names (`PORT`, `DB_URL`, `BROKER_URL`, …) are bound via
`viper.BindEnv` so nothing in a currently deployed system needs changing. Going forward,
prefer `tabibu.toml` for structural settings and the `TABIBU_<SECTION>_<KEY>` convention
for env-var overrides (e.g. `TABIBU_SERVER_PORT=9090`).

See `tabibu-example.toml` for a fully commented reference. Run `tabibu config init` to
generate a starter file in the current directory.

**File permissions**: `tabibu.toml` should be `600` because it contains API keys. The CLI
enforces 600 on create and warns if the file is world-readable.

### `cmd/` — entry point, not server logic

`cmd/cmd.go` is the **Cobra root command only** — it composes CLI subcommands from `cli/`
and injects `cmd/server.go`'s `Run` function into the server subcommand. No server or
module logic lives in `cmd/cmd.go`. The server start logic lives in `cmd/server.go`.

### `cli/` — all CLI subcommands

`cli/` is a package separate from `cmd/`. It owns every user-facing subcommand. It has no
import of `cmd/` — the dependency runs one way (`cmd → cli`). Each file exports a single
`XxxCmd(...) *cobra.Command` constructor:

| File               | Commands                                                                  |
| ------------------ | ------------------------------------------------------------------------- |
| `cli/server.go`    | `tabibu server start`, `tabibu server status`                             |
| `cli/config.go`    | `tabibu config init`, `get`, `set`, `validate`, `init-cli`                |
| `cli/apikey.go`    | `tabibu api-key create`, `list`, `revoke`                                 |
| `cli/privilege.go` | `tabibu privilege grant`, `revoke`, `list`                                |
| `cli/resource.go`  | `tabibu resource restrict`, `unrestrict`, `grant-access`, `revoke-access` |

### Local vs remote mode

Every management command checks the `--server` global flag:

- **Local (no `--server`)**: some commands connect to the DB directly via config (future);
  others (currently all privilege/resource commands) require `--server` and call the API.
- **Remote (`--server <name|url>`)**: resolves the target from `~/.tabibu-cli.toml` (named)
  or uses the value directly as a URL. Calls `/v1/api/...` with the API key.

`tabibu server status` also respects `--server`: omitted = local config port; set = remote URL.

`~/.tabibu-cli.toml` stores named servers:

```toml
default = "local"

[servers.local]
url     = "http://localhost:8080"
api_key = ""

[servers.production]
url     = "https://tabibu.hospital.org"
api_key = "sk_live_..."
```

Generate with `tabibu config init-cli`.

### API keys

API keys are stored in `[[api_keys]]` entries in `tabibu.toml`. A key is printed once on
creation (`tabibu api-key create --label "description"`) and never again — the file is the
sole record. Revoke with `tabibu api-key revoke <prefix>`.

API keys authenticate requests to `/v1/api/...` via `Authorization: Bearer sk_...`. The
`AuthenticateAPIKey` middleware validates the key against the live `cfg.APIKeys` slice (a
pointer, so hot-reloaded key additions/revocations take effect on the next request without
a restart). API-key callers receive `IsSuperAdmin: true` in their claims, bypassing all
privilege checks — the key itself is the gate.

### Hot-reload

`cmd/server.go` calls `viper.WatchConfig()` after the server starts. When `tabibu.toml`
changes on disk, Viper re-reads it. Settings that don't require a connection restart
(`api_keys`, `super_admin_email`, `allowed_origin`, notification thresholds) take effect
on the next request. Settings that do require reconnection (broker URL, DB URL, storage
credentials) log a warning that a server restart is needed.

---

## 19. Audit fields (`created_by`, `updated_by`, and similar)

Every actor that reaches a handler — whether an end user via JWT or the management CLI
via API key — has a valid `UserID` in their claims:

- **JWT path** (`middlewares.Authenticate`): `claims.UserID` is the authenticated user's
  UUID, parsed from the token.
- **API-key path** (`middlewares.AuthenticateAPIKey`): `claims.UserID` is
  `00000000-0000-0000-0000-000000000000` (the `__system__` sentinel created during
  bootstrap).

Because both paths guarantee a non-empty UUID, handlers must always extract the actor and
pass it to every repo method that writes an audit field. The pattern is identical
regardless of the auth method used.

### Handler side

```go
claims, _ := middlewares.CurrentUser(c)

result, err := h.repo.CreateSomething(c.Context(), claims.UserID, ...)
```

### Repo side

Accept the actor ID as an explicit parameter — never read it from context:

```go
func (r *Repo) CreateSomething(ctx context.Context, actorID string, ...) (models.Something, error) {
    row := models.Something{
        // ...
        CreatedBy: actorID,
    }
    if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
        return models.Something{}, fmt.Errorf("<module>: create something: %w", err)
    }
    return row, nil
}
```

### Covered audit columns

Apply this pattern to every column that records who performed a write:

| Column          | Set on                            |
| --------------- | --------------------------------- |
| `created_by`    | INSERT                            |
| `updated_by`    | UPDATE                            |
| `voided_by`     | soft-delete (set `voided = true`) |
| `admitted_by`   | admission events                  |
| `dispensed_by`  | pharmacy dispense                 |
| `collected_by`  | lab sample collection             |
| `performed_by`  | procedure / lab result recording  |
| `fabricated_by` | prosthetics / device fabrication  |

The column type is `uuid` referencing `users.id`. Pass `claims.UserID` (a `string`)
directly — GORM handles the cast via the `type:uuid` tag on the model field.

### Rule summary

- **Always** call `middlewares.CurrentUser(c)` in the handler and forward `claims.UserID`
  to any repo method that writes one of the above columns.
- **Never** hardcode `"00000000-0000-0000-0000-000000000000"` in a handler or repo — if
  the request came from the CLI the claims already carry that UUID automatically.
- **Never** make `actorID` optional or default to an empty string — a missing actor is a
  bug, not a valid state.

---

## 20. Extension System

Tabibu extensions are **separate OS processes** managed by the Extension Runtime
(`pkg/extension/`). Each extension is a standalone binary that communicates with the
host server over its own **stdio JSON-RPC channel** (NDJSON — one JSON object per line).
This process-isolation model means a crashing extension never takes down the main server.

### Package layout

```
pkg/extension/
  runtime.go     ExtensionRuntime interface + Runtime concrete type (the top-level entry point)
  supervisor.go  Process lifecycle — spawn, watch, restart, graceful stop
  manager.go     Install / update extensions from registry or local .tabibu packages
  proxy.go       ServiceProxy — routes service_req messages to domain dispatchers
  services/
    patients.go  PatientsDispatcher — patients domain calls available to extensions
  registry.go    CapabilityRegistry — tracks actions + events contributed by each extension
  manifest.go    Manifest struct — mirrors manifest.toml inside a .tabibu package
  message.go     Message type constants + all payload structs
  ipc.go         Stdio conn abstraction (read/write NDJSON lines)

modules/extension/
  extension.go          Module entry + route registration
  repo/                 Repository interface + GORM implementation (extension DB rows)
  handlers/
    extension_handlers.go  CRUD + token endpoint (ExtToken)
    capability_handlers.go GetCapabilities / InvokeAction
    proxy_handlers.go      ProxyUI (reverse-proxy to extension HTTP server) + LogsWS
  privileges/           ViewExtensions / ManageExtensions privilege constants
  cron/                 AutoUpdateJob (runs every 6 h when RegistryURL is configured)
```

### Manifest format (`manifest.toml`)

Every extension ships a `manifest.toml` describing itself:

```toml
[extension]
name        = "mpesa-payments"
version     = "1.0.0"
description = "M-Pesa payment integration"
category    = "billing"
min_tabibu  = "0.1.0"

[extension.privileges]
required = "billing:read"      # privilege the calling user must hold to get an extension JWT

[extension.ui]
has_ui   = true
dev_port = 5174               # Vite dev server port (dev mode only)

[extension.events]
subscribe = ["patients.registered", "orders.completed"]

[runtime]
binary           = "mpesa-payments"
stop_grace_period = 30        # seconds; default 30

[contributes.actions]
[[contributes.actions]]
id      = "mpesa.initiate"
label   = "Pay via M-Pesa"
context = "billing"

[contributes.events]
[[contributes.events]]
subscribe = "patients.registered"
```

The `privileges.required` field controls who can receive an extension JWT via
`GET /v1/admin/extensions/:name/token`. If absent, any authenticated user may fetch
a token. If set, the caller must hold that privilege (or be super admin).

### stdio JSON-RPC protocol

Messages are sent on the child process's stdin (Runtime → Extension) and read from its
stdout (Extension → Runtime). Each message is a single JSON line terminated by `\n`.

#### Runtime → Extension message types

| `type`          | Payload struct        | Description                                                        |
| --------------- | --------------------- | ------------------------------------------------------------------ |
| `event`         | `EventPayload`        | A broker event the extension subscribed to in its manifest         |
| `action_invoke` | `ActionInvokePayload` | A user triggered one of the extension's contributed actions        |
| `config_update` | `ConfigUpdatePayload` | Admin updated the extension's config via `PUT /config`             |
| `shutdown`      | `ShutdownPayload`     | Graceful stop — drain within `grace_seconds`, then send drain_done |

#### Extension → Runtime message types

| `type`        | Payload struct      | Description                                                               |
| ------------- | ------------------- | ------------------------------------------------------------------------- |
| `service_req` | `ServiceReqPayload` | Extension requests a Tabibu domain service call                           |
| `service_res` | `ServiceResPayload` | (not sent by extension — this is the runtime's reply)                     |
| `action_res`  | `ActionResPayload`  | Extension's result for an `action_invoke`                                 |
| `heartbeat`   | `HeartbeatPayload`  | Sent by extension periodically; first heartbeat triggers cap registration |
| `drain_done`  | —                   | Extension has drained its work and is ready to exit                       |

Messages carry an `id` field for correlating `service_req` ↔ `service_res` and
`action_invoke` ↔ `action_res`. Fire-and-forget messages (events, heartbeats) omit `id`.

### Service proxy

`pkg/extension/proxy.go` holds a `ServiceProxy` that routes `service_req` messages to
domain-specific dispatchers in `pkg/extension/services/`:

```go
// proxy.go
type ServiceProxy struct {
    patients *services.PatientsDispatcher
}

func (p *ServiceProxy) Dispatch(ctx, req ServiceReqPayload) (json.RawMessage, error) {
    switch req.Service {
    case "patients":
        return p.patients.Dispatch(ctx, req.Method, req.Payload)
    default:
        return nil, fmt.Errorf("service %q not yet implemented", req.Service)
    }
}
```

Each dispatcher in `services/` translates a `(method, payload)` pair into a concrete
domain service call. To add a new domain (e.g. `billing`):

1. Create `pkg/extension/services/billing.go` with a `BillingDispatcher`.
2. Add a `billing *services.BillingDispatcher` field to `ServiceProxy`.
3. Wire it in `NewServiceProxy(...)` by injecting the `billing.Service` interface.
4. Add a `case "billing":` in `Dispatch`.
5. Wire the service into `pkgextension.Deps` in `cmd/server.go`.

**Rule:** dispatchers call the domain service interface — never directly call a repo.
The service interface is the boundary. Extensions get the same access as any internal
caller; privilege enforcement for what they can do comes from the required_privilege on
the extension's DB row, not from separate ACL checks inside the dispatcher.

### Capability registry

`pkg/extension/registry.go` tracks all actions and events contributed by running
extensions. It is populated by `onFirstHeartbeat` when an extension sends its first
heartbeat after startup.

`GetCapabilities(ctx, privileges)` returns the RBAC-filtered subset of capabilities the
caller is allowed to see: if an extension declares `required_privilege = "billing:read"`,
only callers who hold that privilege see its contributed actions.

`InvokeAction(ctx, actionID, input, sup)` routes an action invocation to the owning
extension's stdin via `MsgActionInvoke` and waits for the `MsgActionRes` response.

### Route structure and auth gates

```
GET  /v1/capabilities                    auth: JWT (any authenticated user)
POST /v1/actions/:id                     auth: JWT (any authenticated user)
GET  /v1/admin/extensions/:name/token    auth: JWT (any authenticated user); ExtToken checks RequiredPrivilege internally
GET  /v1/admin/extensions                auth: JWT + ViewExtensions privilege
GET  /v1/admin/extensions/:name          auth: JWT + ViewExtensions privilege
POST /v1/admin/extensions                auth: JWT + ManageExtensions privilege
PUT  /v1/admin/extensions/:name/config   auth: JWT + ManageExtensions privilege
PUT  /v1/admin/extensions/:name/enabled  auth: JWT + ManageExtensions privilege
POST /v1/admin/extensions/:name/reload   auth: JWT + ManageExtensions privilege
POST /v1/admin/extensions/:name/update   auth: JWT + ManageExtensions privilege
DELETE /v1/admin/extensions/:name        auth: JWT + ManageExtensions privilege
GET  /v1/admin/extensions/:name/logs/ws  auth: JWT + ManageExtensions privilege
POST /v1/admin/extensions/:name/token    auth: extension API key (startup token exchange)
GET  /v1/ui/:name/*                      auth: extension JWT (validated inline by ProxyUI)
```

The `GET /token` (user JWT) and `POST /token` (extension API key) share the same
`ExtToken` handler but sit in different middleware groups. `ExtToken` distinguishes the
two via `middlewares.CurrentUser`: JWT callers get a claims struct (so privilege is
checked); API-key callers do not (check is skipped — the key itself is the gate).

### Dev mode (`--dev` flag)

`config.Server.Dev bool` is set by the `--dev` CLI flag (not from the file — it uses
`mapstructure:"-"`). It propagates through `module.Deps.Dev` to every module that needs
it. Currently used by:

- `modules/admin/handlers` — sets `Secure: false, SameSite: SameSiteNone` on the auth
  cookie so the cookie works over HTTP on localhost.
- `modules/extension/extension.go` — `Config.DevPaths` triggers dev mode (local
  extension directories started as ephemeral processes, not persisted to DB).

Dev extensions from `DevPaths` are started before DB-registered extensions in `StartAll`
and are never written to the DB. Capabilities from dev extensions are registered
identically to installed ones.

### Extension JWT (token flow)

1. **User requests token**: `GET /v1/admin/extensions/:name/token` (user JWT auth).
   `ExtToken` fetches the extension from DB, checks the caller's `RequiredPrivilege`,
   then calls `auth.GenerateExtensionToken(name, privs, secret, 1h)`.
   Response: `{ token, expires_in, token_type }`.

2. **Extension startup exchange**: `POST /v1/admin/extensions/:name/token` (extension
   API key auth). No privilege check — the key is the gate. Used by the extension binary
   at startup to get a JWT it can use when calling back to Tabibu's HTTP API.

3. **UI reverse proxy**: `GET /v1/ui/:name/*` validates the extension JWT inline in
   `ProxyUI` (via `auth.ParseExtensionToken`) and forward-proxies to the extension's
   HTTP server on localhost. No additional middleware — the handler is the gate.

### tabibu-ext-sdk

`Backend/tabibu-ext-sdk/` is the Go SDK for extension authors. It provides:

- Typed client for calling the Extension Runtime's service proxy (`patients.go`)
- Message-loop scaffolding to handle the stdio protocol
- `PatientPerson` struct aligned to the server's `persons.models.Person` JSON output

Extension authors import this SDK and implement a `main()` that starts the message loop.
The SDK handles heartbeats, service request plumbing, and action dispatch boilerplate.

When the server-side `persons.models.Person` struct gains new fields, `sdk/patients.go`
must be updated to match — it is a client-side mirror of the server's JSON output.

---

## 21. Pagination, filtering, and sorting (list endpoints)

Every `List*` repo method returns the same shape — `pkg/listquery.Page[T]`, a generic so no
module writes its own per-endpoint pagination wrapper:

```json
{
  "data": [{ "...": "..." }],
  "options": {
    "meta": {
      "page": 1, "per_page": 20, "total": 143, "total_pages": 8,
      "resource_table": "patients"
    },
    "sort_fields": [{ "field": "created_at", "label": "Registration date" }],
    "filters": [
      { "field": "query", "type": "string", "label": "Search by name or phone" }
    ]
  }
}
```

`options` is self-describing on purpose — a client fetches one list response and knows both
the current page and what filters/sort fields this endpoint supports, instead of hardcoding
either side. The same idea already used for `GET /concepts/sets/:uuid/members` (discoverable
vitals) and `GET /enums` (discoverable enum values).

### `resource_table` — telling a client what to restrict

`meta.resource_table` names the GORM table each returned row belongs to (`"patients"`,
`"users"`, `"roles"`, ...) — the exact string a client passes as `:table` in
`POST /admin/resources/:table/:id/restrict` (§17's record-level ACL system). Without this, a
client has no way to know what string to put there; the field makes the resource-restriction
routes self-discoverable instead of requiring the table name to be hardcoded or documented
out-of-band.

It's populated automatically, never passed by hand: `pkg/listquery.TableNamer` is the
`TableName() string` method every domain model already implements per §7's GORM convention, so
`NewPage[T]`/`NewData[T]` (below) derive `resource_table` straight from `T`'s own `TableName()`.
This means it can never drift from the model's actual table, and a cross-table projection
struct that embeds a domain model (e.g. `admin.UserWithPerson` embedding `models.User`) gets it
for free via Go's method promotion — no extra wiring needed on top of already following §7.
`resource_table` comes back empty (and is omitted from the JSON) for a response with no single
backing table row — a computed/aggregate endpoint like `GetVitals` or `GetCapabilities` returns
its model bare, un-enveloped, rather than through `NewData`.

### Single-record `Get<X>` responses — `listquery.Data[T]`

A `Get<X>` handler that fetches and returns exactly one domain model instance wraps it the same
way a list response is wrapped, via `listquery.NewData`:

```go
func (h *Handler) GetPatient(c *pine.Ctx) error {
    patient, err := h.repo.GetPatient(c.Context(), id)
    if err != nil {
        return h.Error(c, apierr.CodePatientNotFound)
    }
    return c.JSON(listquery.NewData(patient))
}
```

```json
{
  "data": { "...": "..." },
  "meta": { "resource_table": "patients" }
}
```

`{data, meta}` mirrors `Page`'s `{data, options}` shape — one small, consistent envelope
convention across every read endpoint, list or single-record, rather than some routes returning
a bare object and others a wrapped one. `Data[T]`/`DataMeta` live beside `Page`/`Options` in
`pkg/listquery`; `NewData[T](v T) Data[T]` is the only constructor, deriving `resource_table`
from `T` exactly like `NewPage` does. As with list responses, a handler returning a
computed/aggregate value with no backing table (`GetVitals`, `GetCapabilities`,
`GetGatewayConfig`) skips this wrapper and returns its value bare — `NewData` is for "fetch one
row of a domain model by id," not a blanket rule for every `GET` handler regardless of what it
returns.

### `pkg/listquery`

```go
// Params — a validated page/per_page/sort/order request.
type Params struct {
    Page, PerPage int
    Sort          string
    Order         SortOrder // typed "asc"/"desc", not a bare string
}

func ParseParams(c *pine.Ctx, sortable []string, defaultSort string, defaultOrder SortOrder) (Params, error)
```

`ParseParams` reads `?page=&per_page=&sort=&order=` from the query string, applying defaults
(`page=1`, `per_page=20`) and validating against the caller's own `sortable` whitelist. An
invalid `page`/`per_page`/`sort`/`order` returns an `apierr`-coded 400 (`CodeInvalidPageParam`
etc.); `per_page` above `MaxPerPage` (100) is silently clamped, never rejected — a client
asking for "too much" isn't a bug the way a malformed value is. Handlers propagate the error
directly: `p, err := listquery.ParseParams(...); if err != nil { return err }` — same idiom as
`h.Error(...)`, since the response is already written.

### Repo method pattern

```go
ListX(ctx context.Context, filters models.ListFilters, p listquery.Params) (listquery.Page[models.X], error)
```

- **Filters + declared options live next to the repo code that implements them** — a
  `ListFilters` struct plus `ListSortOptions`/`ListFilterOptions` vars declared in the same
  module's `models/` package (or `repo/models.go` for a cross-table projection, e.g.
  `admin.UserWithPerson`), right beside the `Where(...)` clauses that use them. A new filter
  added to the query without updating its sibling `FilterOption` is an obvious local diff, not
  drift across two far-apart files.
- **Build the filtered query twice** — once for `Count`, once for `Find`/`Scan` with
  `Order`/`Limit`/`Offset` — from a private helper (`r.listXQuery(filters) *gorm.DB`) or via
  `.Session(&gorm.Session{})`. Never reuse one `*gorm.DB` chain for both; GORM's chain mutation
  leaks conditions from one into the other.
- **Never format `p.Sort` directly into SQL**, even though `ParseParams` already whitelisted it
  against `sortable`. Map it through a `map[string]string` of public field name → concrete SQL
  column first — belt and suspenders against injection. `p.Order` is safe to interpolate
  directly; `ParseParams` only ever produces the literal `"asc"`/`"desc"`.
- **An internal (non-HTTP) caller that needs every row**, not one page — e.g.
  `clinical.RecordVitals` validating against the full Vital Signs set, or the extension
  supervisor's startup sweep — constructs `listquery.Params{Page: listquery.DefaultPage,
PerPage: listquery.MaxPerPage, ...}` explicitly rather than a bare loop or a second
  unpaginated method. `MaxPerPage` is the contract's own ceiling for "give me everything
  reasonable," so this stays inside the same envelope every other caller uses.

### `Void<Entity>` write methods

New soft-delete write paths are added only for resources that already have a full
Create+Get/List API — see §7's `voided bool` bullet for the naming convention and the
`voided_by`/`date_voided`/`void_reason` audit-field pattern. `DELETE /<resource>/:id` takes an
optional `?reason=` query param (not a JSON body — no other `DELETE` route in the codebase
expects one), reads `voided_by` from `claims.UserID`, and returns `204 No Content`. A second
void on an already-voided row 404s rather than silently succeeding (repo methods check
`RowsAffected`).

---

## 22. Realtime WebSockets

Two independent WebSocket endpoints exist. Pine's own `websocket` package
(`github.com/BryanMwangi/pine/websocket`) provides a single-connection upgrade helper
(`websocket.New`) and file-tailing utilities (`websocket.Watch`/`WatchFile`/`WatchFolder`),
but no multi-client hub — that piece (`pkg/notify/realtime`) is this codebase's own, built the
same way every other cross-cutting concern in this doc is: a `pkg/` package behind an
interface, consumed by modules that never see the concrete type unless they specifically need
to (§6).

| Endpoint                             | Owner                     | Lifetime                     | Carries                                                  |
| ------------------------------------- | -------------------------- | ------------------------------ | ----------------------------------------------------------- |
| `GET /v1/notifications/realtime/ws`  | `modules/notifications`   | Whole app session (one per login) | notifications, generic realtime updates, (reserved) audit-log pushes |
| `GET /v1/admin/metrics/ws`           | `modules/admin`           | Page-scoped (Resources dashboard open) | server-health `snapshot`/`tick`/`job` frames — `{type,data}`, but its own payloads |
| `GET /v1/admin/metrics/logs/ws`      | `modules/admin`           | Page-scoped (log viewer open)  | raw log-file bytes — not the `{type,data}` envelope below     |

They're deliberately separate connections — see the "Why not one / why not four" reasoning
in `pkg/notify/realtime`'s own package doc comment (`hub.go`). The metrics socket is the third,
for the same reasons the logs one is separate: it's page-scoped (open only while an admin is
looking at the Resources dashboard), privileged (`admin:system:view`), and its traffic is
produced by a reference-counted sampler (`pkg/metrics.Live`) that only runs while at least one
such socket is open — folding it into the app-wide realtime hub would keep that sampler, or
its broadcasts, alive for every logged-in session. In short: log-tailing is high-volume/single-purpose/page-scoped and Pine
already solves it for free; notifications/updates/audit-log are low-volume/structured/
session-scoped and share one connection because they share identical delivery semantics — a
`type` field on one envelope is enough, splitting them would only 3x the handshake/auth/
registry bookkeeping for traffic that's already indistinguishable in shape.

The frontend-facing counterpart of everything in this section is `tabibu/docs/architecture.md` (Realtime) —
that doc covers the client's connection/auth/reconnect contract; this section covers how the
server implements and how modules hook into it.

### The wire format

Every frame, both directions, is one JSON object (`pkg/notify/realtime/envelope.go`):

```go
type Envelope struct {
    Type string          `json:"type"` // "notification" | "update" | "audit_log"
    Data json.RawMessage `json:"data,omitempty"`
}
```

`Data`'s shape depends on `Type`:

```go
// pkg/notify (parent package — see "Why ActionPayload lives one level up" below)
type ActionPayload struct {
    ActionType string         `json:"actionType"`
    Module     string         `json:"module"`
    Params     map[string]any `json:"params,omitempty"`
}

// pkg/notify/realtime/envelope.go
type NotificationPayload struct {
    Title  string                `json:"title"`
    Body   string                `json:"body"`
    Action *notify.ActionPayload `json:"action,omitempty"`
    Data   map[string]any        `json:"data,omitempty"`
}

type UpdatePayload struct {
    Module   string                `json:"module"`
    Action   string                `json:"action"`   // CRUD-shaped: "created"|"updated"|"voided"
    Params   map[string]any        `json:"params,omitempty"`
    Navigate *notify.ActionPayload `json:"navigate,omitempty"`
    Data     json.RawMessage       `json:"data,omitempty"`
}

type AuditLogPayload struct { // reserved — see "Audit-log push" below
    Module      string          `json:"module"`
    Action      string          `json:"action"`
    Params      map[string]any  `json:"params,omitempty"`
    PerformedBy string          `json:"performed_by,omitempty"`
    Data        json.RawMessage `json:"data,omitempty"`
}
```

**No raw table/column names ever appear in a payload.** `UpdatePayload`/`AuditLogPayload`
originally carried `resource_table`/`resource_id` — reworked to the same `module` + `params`
vocabulary `NotificationAction` already established (§13) after review: the client has no use
for a SQL table name, only enough to know *what changed* (`module`, `action`) and *which
record* (`params`, in whatever key vocabulary the publishing module defines — e.g.
`{"patient_id": "..."}"`, never a raw column). `Navigate`/`Action` reuse the exact same
`ActionPayload` shape — one navigation-intent vocabulary across the whole envelope, not two,
and the same one `NotificationAction` (§13) already uses for tap-through routing.

**Why `ActionPayload` lives in `pkg/notify`, not `pkg/notify/realtime`:** `pkg/notify/realtime`
already imports `pkg/notify` (for `RealtimeSender`/`RealtimeMessage`). Defining `ActionPayload`
in the child package too and having the parent's `RealtimeMessage` reference it would be an
import cycle — so it lives at the parent level instead, and `envelope.go` imports it back down
(`notify.ActionPayload`), same direction every other `pkg/notify/realtime` type already
depends in.

**Why this isn't the same type as `modules/notifications/models.NotificationAction`:** it's
structurally identical (`ActionType`/`Module`/`Params`) but a separate Go type, because `pkg/`
must never import `modules/` (§1/§3). `mapAction` in
`modules/notifications/messaging/messaging.go` converts one to the other at the one place they
meet — `dispatchRealtime`, forwarding the DB-persisted `NotificationAction` (§13) out over the
wire, which `dispatchPush` still doesn't do (a pre-existing gap in Expo push forwarding, not
introduced here — separate from this system).

### Identity: keyed by `person_id`, not `user_id`

`notification_targets`/`push_notification_data` are keyed by `person_id` (§13 — covers
patients, who may have no user account, not just staff). A WebSocket connection authenticates
with the normal app JWT, whose claims previously only carried `UserID`. `pkg/auth.Claims`
gained a `PersonID` field, populated once at login
(`modules/admin/handlers/auth_handlers.go`'s `Login`, where `user.PersonID` is already in
scope from `h.repo.Authenticate`) — so `realtime.Hub` can be keyed by `person_id` directly,
the same identifier notification delivery already uses, with **no extra DB lookup** on the
dispatch hot path.

`Conn` (`pkg/notify/realtime/conn.go`) additionally caches `UserID`, `RoleID`, `IsSuperAdmin`,
and the role's resolved privilege list — all read once at connect time
(`pkg/notify/realtime/handler.go`, via `auth.ParseToken` + `RBACChecker.ListPrivileges`) and
held for the connection's lifetime. `UserID` is needed separately from `PersonID` because
per-record ACL (`restricted_resources`/`resource_access_grants`, §17) is keyed by user, not
person — see "Per-record ACL on broadcasts" below. Caching the privilege list means
privilege-filtered broadcast (below) never hits the DB per message; a role's privileges
changing mid-session take effect on reconnect, the same staleness window the HTTP JWT itself
already has.

### Channel 1 — Notifications: realtime replaces push

`modules/notifications/messaging/messaging.go`'s `dispatch()` tries realtime **before**, not
alongside, push:

```go
case "push":
    if m.realtime != nil && m.realtime.IsConnected(r.PersonID) {
        return m.dispatchRealtime(ctx, notif, target, r.PersonID)
    }
    return m.dispatchPush(ctx, notif, target, r.PersonID)
```

A connected recipient never also gets a push notification for the same event — realtime is a
substitute, not an addition. `notification_deliveries.channel = "realtime"` records it exactly
like any other channel (that column is open-ended text, §13 — no migration needed). The
escalation job (§16) treats `realtime` the same as `push`/`sms` when deciding whether an
unread notification needs to escalate to email — a realtime delivery already reached the
recipient, same as a push would have.

`Manager` takes a `notify.RealtimeSender` (the narrow interface — `Send`/`IsConnected`, same
shape as `EmailSender`/`SMSSender`/`PushSender`, §6); the concrete implementation
(`*realtime.Hub`) is constructed once in `cmd/server.go` and threaded through `module.Deps`.

### Channel 2 — Generic realtime updates: `RegisterBroadcastTopics`

This is how **any** module pushes a live "this changed" signal, with **no new publish-side
API** — a module keeps calling `broker.Publish` on its own topic exactly as §5 already
describes. The only new step is a one-time registration telling the Hub which topics to also
fan out over WebSocket:

```go
// pkg/notify/realtime/topics.go
type BroadcastTopic struct {
    Topic              string
    RequiredPrivileges []string // AND semantics — see below
    ResourceTable      string   // optional; see "Per-record ACL on broadcasts" below
    EnvelopeType       string   // optional; defaults to TypeUpdate
}

func RegisterBroadcastTopics(topics ...BroadcastTopic)
```

Call once, from the owning module's `New()` (mirrors where every other one-time registration
in this codebase happens — privilege registration, §17's `pkg.Register`), passing every topic
the module wants to broadcast in a single call rather than one call per topic — e.g. a module
declaring realtime updates for several resources at once registers them together. There is
deliberately only this one entry point, not a singular/plural pair — a single-topic caller just
passes a one-element list, so there's one API to learn rather than two that can drift out of
sync with each other (an earlier singular convenience wrapper was removed for exactly this
reason once `EnvelopeType` needed expressing).

`RequiredPrivileges` uses **AND semantics** — a connection must hold every listed privilege to
receive that topic's broadcasts (same convention as the extension module's
`required_privileges`, §20), not just one of them. An empty slice (or a slice containing only
`""`) allows any authenticated connection. `ResourceTable` is optional (`""` to skip): see "Per-
record ACL on broadcasts" below for what setting it does. `EnvelopeType` is optional (defaults
to `TypeUpdate`) — set it to a different registered envelope type (e.g. `TypeAuditLog`) when a
topic's broadcasts should be framed differently on the wire; see the admin module's audit-log
registration below for the one topic that does this today. Published payloads on a registered
topic are expected to already be `UpdatePayload`-shaped JSON — the Hub forwards `msg.Payload`
verbatim, it does not reshape it, so the publishing module is responsible for marshalling the
right shape before calling `broker.Publish`.

`Hub.Subscribe(ctx, b)` (called once at startup, in `cmd/server.go`, right after every module
has had the chance to call `RegisterBroadcastTopics` during construction) subscribes to every
registered topic under consumer group `"realtime.hub"`, using `broker.SubscribeWithRetry`
(§5's dead-letter/retry story, plus staggered backoff — 5s then 15s — so a broker still coming
up at boot doesn't take a topic down permanently; a topic that still fails after retries is
logged and skipped, not fatal to server startup — realtime broadcast being unavailable for one
topic is a degraded feature, not a reason the whole server should fail to start).

#### Worked example: `modules/patients`

`PublishPatientRegistered` (`modules/patients/messaging/messaging.go`), called by the handler
after a successful `Register` DB write (same "publish inline after the write" pattern as §5),
publishes to **two** topics from one call — one per genuinely different concern, not two
copies of the same thing:

```go
func (m *Manager) PublishPatientRegistered(ctx context.Context, p models.Patient) error {
    // 1. A tracked, dispatched notification — owned and consumed by the notifications
    //    module (§13), not sent directly here. Welcome email/SMS used to be hand-rolled
    //    in this module's own broker subscriber; that subscriber is gone now — patients
    //    asks the notifications module to do it instead, the same way every other module
    //    that wants a persistent notification does.
    req := notifmsg.NotificationRequest{
        Type:       "patient.registered",
        Title:      "Welcome to Tabibu, " + p.Person.GivenName,
        Body:       "Dear " + p.Person.GivenName + " " + p.Person.FamilyName + ", your registration is complete.",
        Recipients: []notifmsg.Recipient{{PersonID: p.ID, Email: email, Phone: phone}},
        Channels:   []string{"email", "sms"},
    }
    payload, _ := json.Marshal(req)
    if err := m.broker.Publish(ctx, broker.Message{Topic: notifmsg.TopicNotificationRequest, Payload: payload}); err != nil {
        return err
    }

    // 2. A live broadcast for anyone currently connected — a completely different
    //    audience and delivery model from #1 (no DB row, no retry/escalation, gone the
    //    instant it's sent if nobody's listening).
    return m.publishUpdate(ctx, "created", p)
}

func (m *Manager) publishUpdate(ctx context.Context, action string, p models.Patient) error {
    data, _ := json.Marshal(p) // full Patient, Person embedded — see below
    update := realtime.UpdatePayload{
        Module: "patients",
        Action: action,
        Params: map[string]any{"patient_id": p.ID},
        Data:   data,
    }
    payload, _ := json.Marshal(update)
    return m.broker.Publish(ctx, broker.Message{
        Topic:   TopicPatientUpdates,
        Key:     []byte(p.ID), // doubles as the ACL resource id — see below
        Payload: payload,
    })
}
```

`notifmsg` is `modules/notifications/messaging`, imported under an alias since patients has its
own package also named `messaging` — `TopicNotificationRequest`/`NotificationRequest`/
`Recipient` are owned by the notifications module exactly as §13 describes; patients (like any
publisher) only ever imports them, never redefines its own copy. Note what's now gone from this
module entirely: no `Subscribe`, no `onPatientRegistered`, no `notify.EmailSender`/`SMSSender`
fields on `Manager` — patients no longer sends email/SMS itself, and no longer implements
`module.SubscribingModule` at all (it doesn't consume any broker topic; see the "no longer a
SubscribingModule" note in `patients.go`).

`modules/patients/patients.go`'s `New()`:

```go
realtime.RegisterBroadcastTopics(realtime.BroadcastTopic{
    Topic:              messaging.TopicPatientUpdates,
    RequiredPrivileges: []string{privileges.ViewPatients},
    ResourceTable:      "patients",
})
```

Any connected client holding `patients:read` (and passing the per-record ACL check, since
`resourceTable` is set — see next section) receives the **full** patient record — Person
embedded, no follow-up `GET /patients/:id` needed. `models.Patient`/`personsmodels.Person`
already carry the same `json` tags the REST API returns (§7's "1:1 domain struct" pattern), so
there's no separate wire-shape to maintain.

#### Two topics, two audiences — not a fan-out opportunity here, but fan-out still works fine

It might look like `TopicNotificationRequest` and `TopicPatientUpdates` could be collapsed into
one topic with two consumer groups (§5's fan-out model). They're kept separate because they
serve genuinely different purposes, not because of a technical limitation: a
`NotificationRequest` asks the notifications module to create a tracked, retried, escalatable
DB record for specific named recipients; an `UpdatePayload` broadcast is fire-and-forget to
*whoever happens to be connected right now*, no DB row, no retry, gone the instant it's sent if
nobody's listening. Different audiences, different guarantees — one topic per concern, per §5's
own topic-naming philosophy (`<module>.<event>`), not one topic multiplexing two unrelated
schemas.

**Fan-out itself is completely unaffected by any of this.** If a *different* topic is being
designed from scratch and its payload is already `UpdatePayload`-shaped, `RegisterBroadcastTopics`
just adds `"realtime.hub"` as one more independent consumer group on it, coexisting with however
many other groups already subscribe — exactly §5's fan-out model, no special-casing, and this
is real today: `TopicPatientUpdates` itself could gain a second, unrelated consumer group
tomorrow (say, an analytics module counting registrations) and the realtime broadcast would
neither know nor care. `broker.Broker`'s own contract guarantees this: "*Independent groups
each receive their own copy*" (`pkg/broker/broker.go`). Adding or removing a realtime
subscriber on a topic never slows down, blocks, or drops messages for that topic's other
consumers, and vice versa — each group's delivery is independent, retried independently (§5's
dead-letter behaviour applies per-group), and one group's slow/failing handler has no effect on
another's.

### Per-record ACL on broadcasts

Privilege filtering (`c.hasPrivileges`, cached on `Conn`, AND semantics across
`RequiredPrivileges`) is necessary but not sufficient — `§17`'s per-record ACL
(`restricted_resources`/`resource_access_grants`, enforced by `RBACChecker.CanAccessResource`,
e.g. `GET /patients/:id` at `modules/patients/handlers/get_handlers.go`) can restrict an
*individual* record beyond what role privileges alone would allow. A broadcast that only
checked privilege would leak an individually-restricted record's data to anyone holding the
role-level privilege — silently bypassing a check the equivalent `GET` endpoint enforces.

`BroadcastTopic.ResourceTable` closes this gap. When it's set (non-empty), `Hub.Subscribe`'s
delivery filter additionally calls `ResourceChecker.CanAccessResource(ctx, conn.userID,
conn.roleID, conn.superAdmin, resourceTable, string(msg.Key))` per candidate connection before
delivering — using the broker message's own `Key` as the resource id, so a publishing module
must set `Key` to the record's id (as `publishUpdate` does above). `ResourceChecker` is a
one-method interface local to `pkg/notify/realtime` (structurally matching
`pkg/rbac.Checker.CanAccessResource`) rather than importing `module.RBACChecker` — keeps
`pkg/notify/realtime` from depending on `modules/`, consistent with every other `pkg/` package
in this codebase. `realtime.NewHub` takes anything satisfying it; `cmd/server.go` passes
`deps.Auth.RBAC` (its method set already satisfies the narrower interface structurally, no
conversion needed).

This check is genuinely opt-in, not just documented-but-inert: topics that never need it
(`ResourceTable: ""` — e.g. the `audit.logged` topic below, since audit rows aren't
individually restrictable) pay zero extra cost. Topics that opt in pay one `CanAccessResource`
call per candidate connection per message — cheap for the common case, since `pkg/rbac`'s own
implementation short-circuits immediately for an unrestricted record (one indexed lookup, not
a join) before ever reaching the grant/privilege checks.

### Channel 3 — Audit-log push (reserved, not active)

`audit_logs` writing itself doesn't exist yet (tracked separately — `pkg/audit` is a future
`docs/roadmap.md` item). The realtime plumbing for it is reserved now so it's ready the moment
a writer exists — registered by `modules/admin/admin.go`'s `New()` (not
`pkg/notify/realtime` itself; audit-log logic will live in the admin module, so it owns this
topic the same way patients owns its own):

```go
realtime.RegisterBroadcastTopics(realtime.BroadcastTopic{
    Topic:              "audit.logged",
    RequiredPrivileges: []string{privileges.ViewAuditLogs}, // "admin:audit:view"
    EnvelopeType:       realtime.TypeAuditLog,
})
```

Inert until something actually calls `broker.Publish` on that topic — no `ResourceTable`, audit
rows aren't individually restrictable. `EnvelopeType: TypeAuditLog` is the one topic registered
so far that overrides the default envelope type, so the client can tell an audit push apart
from an ordinary `update` on the wire.

### Admin metrics streaming

`GET /v1/admin/metrics/ws` (`admin:system:view`, same manual `?token=` auth as the logs socket
below — `handlers.authorizeWS`) streams the server's health for the admin Resources dashboard:

- **`snapshot`** once on connect — host CPU/RAM/disk (`pkg/metrics/host.go`, gopsutil; never
  registered on the public `/metrics`), process stats, database pool + query p95, HTTP rate /
  error % / p95, the slowest routes and tables, ~10 minutes of `history`, and every background
  job's `JobState`.
- **`tick`** every 1 s — the same figures without history/jobs (slow lists once a minute; DB ping every 10 s). Requests/min, error % and p95 are rolling 1-minute figures so they don't jitter at 1 s. Every 10th tick also carries `point`, the chart-history point it recorded (history stays 60 × 10 s ≈ 10 min).
- **`job`** whenever a cron job starts or finishes — one `JobState` (`pkg/cron/jobs.go`; status
  is `enums.JobStatus`, listed in `/v1/enums` as `job_status`).

Job state lives in memory only (backup outcomes are already persisted in `backup_records`), so
it resets on restart. `/metrics` itself stays public for Prometheus unless `[metrics] token` is
set, in which case it requires `Authorization: Bearer <token>`.

### Admin log streaming — a different protocol, on purpose

`GET /v1/admin/metrics/logs/ws` streams the server's own log files (`tabibu-server.log` — Pine's
unstructured logger; `tabibu-access.log` — `pkg/logging`'s structured JSON request log, both
under `cfg.Server.LogLocation`). This is **not** the `{type,data}` envelope above — frames here
are raw log bytes, because the two things this endpoint streams (a file's tail, then appended
bytes) don't need a routing envelope at all.

Pine's own `websocket.WatchFile` looks like the obvious fit but can't support switching which
file is being tailed on the same connection: reading its source
(`websocket/file.go`) shows it spawns a goroutine that exclusively calls `conn.Conn.ReadMessage()`
in a loop — reading inbound frames only to detect disconnect, **discarding their content**. A
client control message (`{"file":"access"}`) sent on that connection would never reach handler
code. Instead, `modules/admin/handlers/logs_handler.go`'s `logsWatcher` is built directly on
the lower-level primitive `WatchFile`/`WatchFolder` are themselves built from —
`websocket.Watch(dir, done, onChange func(absPath string))` — and owns the connection's one
and only reader itself (`readControlMessages`), so a `{"file": "server"|"access"}` frame can
switch the tail target on the same connection instead of requiring a reconnect. One `Watch`
call covers both files since they live in the same directory; `onFileChanged` is a no-op
unless the changed file matches whichever one is currently selected.

Auth here — and on the primary realtime endpoint — is a manual `?token=` query-param parse
(falling back to `Authorization: Bearer`), resolved **before** the WebSocket upgrade happens
(the handler is a plain `func(*pine.Ctx) error` that calls `websocket.New(...)`'s returned
handler itself, rather than registering that handler directly as the route) so a rejected
caller gets a clean `apierr` HTTP response instead of an upgrade immediately followed by a
close. Neither endpoint chains the standard `m.auth.Middleware`-based route groups the rest of
`/admin`/`/v1` use (§8/§17) — that middleware only ever reads the `Authorization`
header/cookie, and a browser cannot set custom headers on a WebSocket handshake. This mirrors
the extension module's `ProxyUI`/`LogsWS` (§20), which face the identical constraint.

### What's built, what isn't

| Piece                                                              | Status                                                             |
| --------------------------------------------------------------------- | ----------------------------------------------------------------------- |
| Hub (connection registry, ping/pong keepalive, reconnect-friendly)    | Done — `pkg/notify/realtime`                                       |
| Notifications: realtime-before-push, delivery tracking, escalation    | Done                                                                |
| Generic broadcast (`RegisterBroadcastTopics`), multi-topic/multi-privilege, per-record ACL | Done — `modules/patients` is the one real producer so far |
| Admin log streaming, switchable single connection                     | Done                                                                |
| Audit-log push                                                        | Topic registered (`modules/admin`) — no `pkg/audit` writer publishes to it yet |
| Frontend data-handling layer (connect/parse/hold, `subscribeToUpdates`) | Done — `tabibu/store/notifications-store.ts`, see `tabibu/docs/architecture.md` (Realtime) |
| Frontend screen rendering (toasts, live-patched lists, navigation)     | **Not started** — deliberately out of scope so far                  |
| Other modules publishing their own `RegisterBroadcastTopics` updates  | Not started — `patients.updates` and `audit.logged` are the only registered topics today |

When adding a new module's realtime updates, follow the patients example above: publish a
dedicated `UpdatePayload`-shaped topic for the broadcast (separate from any
`TopicNotificationRequest` publish the same event might also warrant, per "Two topics, two
audiences" above — they serve different audiences, not the same one twice); always set
`resourceTable` if the resource in question can ever be individually restricted via §17's ACL
system, even if it can't be restricted at the specific moment your first call site fires (a
"created" event is safe today, but the same publish helper will very likely be reused for
"updated"/"voided" on records that
*can* be restricted by then).

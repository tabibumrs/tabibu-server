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
   are behind Go interfaces in `pkg/`. Swap providers with an env var; no code changes required.
5. **GORM for all database operations.** All persistence goes through `*gorm.DB`. GORM models are
   internal to each module's `repo/` package — domain types in `models/` carry no GORM tags. The
   dialect (postgres vs sqlite) is selected at startup by `DB_DRIVER`; repo implementations are
   identical across both.
6. **Compile-time safety over runtime discovery.** Every interface implementation is verified with a
   `var _ Interface = (*Concrete)(nil)` guard at the bottom of the declaration.

---

## 2. Directory layout

```
Tabibu-Server/
├── main.go                    entry point — signal context, calls cmd.Run
├── cmd/cmd.go                 wires all deps, registers modules, starts Pine
├── config/config.go           reads env vars into a typed Config struct
├── db/db.go                   pgxpool wrapper
├── modules/
│   ├── module.go              Module + SubscribingModule interfaces; Deps struct
│   └── <domain>/
│       ├── <domain>.go        module entry: New(), RegisterRoutes(), Service(), RegisterSubscriptions()
│       ├── models/            domain types only (no DB imports)
│       ├── repo/              Repository interface + pgx implementation files
│       ├── handlers/          HTTP handlers (holds repo.Repository + *messaging.Manager)
│       └── messaging/         constants.go, events.go, messaging.go
└── pkg/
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

`cmd.go` discovers `SubscribingModule` at startup via a type assertion — no registration
boilerplate:

```go
for _, mod := range mods {
    mod.RegisterRoutes(v1)
    if sm, ok := mod.(module.SubscribingModule); ok {
        sm.RegisterSubscriptions(ctx, messageBroker)
    }
}
```

### Layer responsibilities within a module

| Layer | Holds | Does |
|---|---|---|
| `<domain>.go` | `repo.Repository` + `*messaging.Manager` | Wires dependencies, exposes `Service()`, registers routes and subscriptions |
| `handlers/` | `repo.Repository` + `*messaging.Manager` | HTTP in/out, calls repo for data, calls messaging to publish |
| `repo/` | `*db.DB` | SQL only — no HTTP, no broker |
| `messaging/` | `broker.Broker`, `notify.*Sender` | Publish + subscribe logic, topic constants, event types |
| `models/` | — | Pure domain types; no imports from other layers |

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

The module entry file exposes a type alias so consumers hold one interface with no duplication:

```go
// patients/patients.go
type Service = repo.Repository   // alias, not a new interface

var _ Service = (*Module)(nil)   // Module itself implements all repo methods

func (m *Module) Service() Service { return m.repo }
```

A consuming module in `cmd.go`:

```go
patientsMod := patients.New(deps)
billingMod  := billing.NewWithPatients(deps, patientsMod.Service())
```

**Rule:** consumers depend on `patients.Service` (the interface). They never import
`*patients.Module` or call `patients.New` themselves.

---

## 5. Messaging (pub/sub)

Each module that publishes or subscribes owns a `messaging/` sub-package with exactly three files:

| File | Contains |
|---|---|
| `constants.go` | Topic name constants and consumer group name constants |
| `events.go` | Event payload structs (serialised as JSON by the broker) |
| `messaging.go` | `Manager` struct — `Publish*` methods and `Subscribe` |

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
patients.registered topic
  └── group: patients-notifications  → patients/messaging (welcome email/SMS)
  └── group: pharmacy-patients       → pharmacy/messaging (create medication profile)
```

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

| Provider | `BROKER_PROVIDER` | External service | When to use |
|---|---|---|---|
| RabbitMQ | `rabbitmq` | Yes — AMQP server | Multi-server; durable message exchange |
| Kafka | `kafka` | Yes — Kafka cluster | High-throughput; event-stream workloads |
| SQLite | `sqlite` | No — uses `DB_SQLITE_PATH` | Single-server; no infra overhead |

The SQLite broker uses the same watermill-sqlite bus as the offline queue (`db.DB.SQLite`).
Each topic is a pair of tables (`watermill_<topic>` + `watermill_offsets_<topic>`). Because
SQLite is co-located with the process it is never "offline" — the offline wrapper is not applied.

To add a new provider: implement the interface in `pkg/<pkg>/providers/<name>/`, add a case to
the relevant factory in `cmd.go`, and document the new env vars in `.env.example`.

---

## 7. Database conventions

- **GORM + `*gorm.DB`** — all queries go through GORM. No raw `pgx` calls in repo code.
- **Always use `WithContext`** — `r.db.WithContext(ctx)` on every query to propagate deadlines
  and cancellation.
- **GORM models are private to `repo/`** — define them in `repo/models.go` (unexported structs
  with `gorm:"..."` tags and a `TableName()` method). Domain types in `models/` carry no GORM tags.
- **Map GORM ↔ domain** with a `toX()` helper at the bottom of `repo/models.go`. Handlers and
  services only ever see domain types.
- **Transactions** — `r.db.Transaction(func(tx *gorm.DB) error {...})`. No manual Begin/Commit.
- **Soft deletes** — the schema uses a `voided bool` column. Filter with
  `WHERE voided = false`; do **not** use GORM's built-in `DeletedAt` soft-delete.
- **UUIDs** — generate with `uuid.New().String()` (type `string`); store as `type:uuid` in the
  GORM tag. No `[16]byte` scanning needed.
- **Error wrapping** — `fmt.Errorf("<module>: <operation>: %w", err)`. Include the module name
  so log lines are traceable without a stack trace.

---

## 8. HTTP conventions

- Routes are registered under `/v1` in `RegisterRoutes(*pine.Group)`.
- `v1.Group("/patients")` scopes all routes for the module.
- Handlers return `error`. Use `c.Status(http.StatusXxx).JSON(payload)` for responses.
- Bind request bodies with Pine's JSON binding. Validate at the handler boundary — never in
  the repo layer.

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

5. Add `<name>.New(deps)` to the `mods` slice in `cmd/cmd.go`.

6. If the module exposes data to other modules, add a `Service()` method and wire it in `cmd.go`.

---

## 11. Adding a new route to an existing module

1. Add the method signature to `repo/repo.go` (`Repository` interface).
2. Implement it in a new file under `repo/` (e.g. `repo/update.go`).
3. Add the handler function to `handlers/` (e.g. `handlers/patch_handlers.go`).
4. Register the route in `RegisterRoutes`.

Never add methods to `Module` directly for data operations — they must go through `repo.Repository`
so the cross-module service contract stays in sync.

---

## 12. What lives where (quick reference)

| Question | Answer |
|---|---|
| Where are domain types? | `modules/<name>/models/` |
| Where are DB operations? | `modules/<name>/repo/` |
| Where are GORM models? | `modules/<name>/repo/models.go` (unexported) |
| Where are topic strings? | `modules/<name>/messaging/constants.go` in the **publishing** module |
| Where are event payloads? | `modules/<name>/messaging/events.go` in the **publishing** module |
| Where do I add a provider? | `pkg/<pkg>/providers/<name>/` + a case in `cmd.go` |
| Where do I add a new env var? | `config/config.go` + `.env.example` |
| Where is the module registered? | `mods` slice in `cmd/cmd.go` |
| Where is cross-module wiring? | `cmd/cmd.go` only |

---

## 13. Offline resilience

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

| Type | Description |
|---|---|
| `offline.Queue` | Shared watermill-sqlite bus; create once in `cmd.go` |
| `offline.EmailQueue` | Implements `notify.EmailSender`; wraps a real sender |
| `offline.SMSQueue` | Implements `notify.SMSSender` |
| `offline.PushQueue` | Implements `notify.PushSender` |
| `offline.BrokerQueue` | Implements `broker.Broker`; only Publish is queued |
| `offline.StoreQueue` | Implements `storage.ObjectStore`; only Put is queued |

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

| Table | Purpose |
|---|---|
| `watermill_offline_email` | Queued email payloads |
| `watermill_offline_sms` | Queued SMS payloads |
| `watermill_offline_push` | Queued push notification payloads |
| `watermill_offline_broker` | Queued broker publish payloads |
| `watermill_offline_storage` | Queued storage upload metadata |
| `watermill_offline_poison` | Dead-letter: messages that exceeded `OFFLINE_MAX_RETRIES` |

### File buffering for offline storage uploads

When `StoreQueue.Put` is called while offline, the bytes are written to
`OFFLINE_STORAGE_DIR/{uuid}_{key}` (created if absent). The SQLite row records the local
path, key, size, and content type. The handler reads the file, uploads it, and deletes the
temp file on success. If the temp file is missing on replay the error surfaces via the
router's retry/poison-queue middleware.

### Relevant env vars

| Var | Default | Description |
|---|---|---|
| `DB_SQLITE_PATH` | `./tabibu.db` | Shared file for GORM cache + offline queue |
| `OFFLINE_STORAGE_DIR` | `./offline-uploads/` | Temp dir for buffered file uploads |
| `OFFLINE_MAX_RETRIES` | `10` | Attempts before dead-lettering |
| `OFFLINE_RETRY_INTERVAL` | `60` | Seconds; base of exponential backoff (max 30 min) |

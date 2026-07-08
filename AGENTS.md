# Design System

Read [design.md](design.md) before writing any module, handler, or package.
It is the single source of truth for architecture, naming, and conventions.

Key rules enforced there:

- Modules depend on **interfaces, not concrete types** — consumers hold `patients.Service`,
  never `*patients.Module` (§3, §4).
- `repo.Repository` is the single source of truth for DB method signatures. `type Service = repo.Repository`
  is a type alias, not a new interface — extending the repo automatically extends the cross-module contract (§4).
- **GORM for all database operations.** If a domain type maps 1:1 to one table, put `gorm:"..."`
  tags + `TableName()` directly on the domain struct in `models/` — no separate repo model. Only
  split into a private `repo/models.go` GORM struct + converter when the domain type is a
  projection across multiple tables. Use `WithContext(ctx)` on every query, `Transaction()` for
  multi-table writes, and `voided bool` for soft deletes — never `DeletedAt` (§7).
- Topic strings and event payload types are **owned by the publishing module**. Subscribers import them —
  never hardcode topic strings at call sites (§5).
- Every error response — handlers and middleware — goes through `h.Error(c, apierr.CodeX)` /
  `apierr.Error(c, apierr.CodeX)` (pass `err` as a trailing arg for internal errors), never a
  handwritten `map[string]string{"error": ...}` literal or an inline status/message. One `Code`
  per distinct meaning, declared once in `pkg/apierr/codes.go` — never reuse a code for an
  unrelated message (§8).
- Consumer handlers are named `on<Event>`; publish methods are named `Publish<Event>` (§5).
- Every concrete interface implementation needs a compile-time guard:
  `var _ Interface = (*Concrete)(nil)` (§9).
- New providers go in `pkg/<pkg>/providers/<name>/` with a new case in `cmd/cmd.go` — no other
  files change (§6).
- New env vars must be added to both `config/config.go` **and** `.env.example` (§12).
- Cross-module wiring lives in `cmd/cmd.go` only (§12).

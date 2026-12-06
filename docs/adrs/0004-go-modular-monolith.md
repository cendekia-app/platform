# 0004. Go modular monolith: fx modules with a public contract and Clean Architecture inside

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

One developer, a small daily load with one sharp peak (exams), and a domain with clear areas (organisation, access,
finance, academics). Microservices would add distributed transactions and many pipelines without adding features.

## Decision

- The backend is **Go**: one `go.mod` at the repository root (`github.com/cendekia-app/platform`, shared with the Go
  repo tools; ADR 0018). One codebase is built into one image with a binary per deploy unit: `cmd/api` (HTTP),
  `cmd/worker` (the outbox relay and event handlers) and `cmd/job` (`migrate` and the scheduled jobs). Every command
  loads the same modules from `modules/catalog.go`.
- Folders: `cmd/`, `kernel/` (config, db, tenancy, server, events, jobs, flags, observability, value types),
  `engines/` (reusable domain engines such as the ledger), `modules/` (every module, flat) and `adapters/` (outside
  systems). Files are named for what they hold, never after their folder (`ledger/entry.go`, not `ledger/ledger.go`).
- **A module is an [uber-go/fx](https://github.com/uber-go/fx) module**, the Go counterpart of a NestJS module:
  `module.go` declares `var Module = app.Module(app.Manifest{...}, ...)`. The manifest names the module, its kind
  (platform, foundation, daily, pack) and the modules it requires. The module provides its constructors (privately
  with `fx.Private`), contributes its routes, migrations and outbox to the kernel through value groups, and gets a
  connection pool bound to its own schema. Adding a module is one line in `modules/catalog.go`.
- **A module's public surface is `contract.go` and `events.go`**: a `Service` interface with plain types, and event
  names with versioned payloads. Another module imports nothing else. Because the types are plain, an HTTP client can
  implement the contract if the module ever runs as its own service, and no caller changes.
- **Clean Architecture inside a module**, after
  [Robert C. Martin](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html): source code
  dependencies point only inward, from adapters to use cases to entities. Kept light for Go: one package per ring,
  not per aggregate, and the frameworks ring is the kernel and `cmd/`.
  - `internal/domain` (entities): entities, rules and errors, one file per aggregate (standard library, `kernel/value` and
    `engines` only).
  - `internal/application` (use cases): `ports.go` declares what the use cases need (consumer-side interfaces); one file per
    command or query. Use cases take and return domain values, are unit tested with in-memory fakes, and never import
    HTTP or the database driver.
  - `internal/adapters` (interface adapters): `http` (Huma operations with their request and response types), `postgres`
    (sqlc) and `messaging` (handlers for other modules' events). Adapters never import each other.
  - `module.go` is the composition root.
- **Ready to run as its own service.** Each module owns its schema; no SQL names another module's schema, there are
  no foreign keys between modules and no transaction spans two. Work across modules goes through events: the outbox
  is written in the business transaction, the worker's relay delivers each event at least once, and a handler records
  it in its module's inbox (`event.Once`). Who is asking and for which unit travels as a plain `tenancy.Scope`.
- **Enforced by the build**: the compiler (`internal/`), `depguard`, `tools/modcheck` (module shape, layer direction,
  cross-module imports, cross-schema SQL, file names) and `TestEachModuleBootsAlone`, which boots every module with
  only the kernel and the modules its manifest requires.
- HTTP: the standard library `net/http` ServeMux with `go-chi/cors`, and Huma on top for typed operations (ADR 0005).
  Data access: pgx and sqlc; migrations: goose as a library.
- Rejected: google/wire (archived), go-zero and Kratos (generated scaffolding and their own conventions), Encore
  (platform lock-in), GoFr, and Fiber (fasthttp is not `net/http`). Also rejected: one Go package per aggregate
  (packages soon import each other in a loop), and the khannedy layers (`entity`, `model`, `converter`, `usecase`,
  `repository`, `delivery`), whose model and converter layers repeat the domain without protecting anything.

## Consequences

- A module can later move to its own service: a new `cmd/<module>` that loads only it, with an HTTP client behind
  its contract. Business code and callers do not change.
- fx resolves the graph by reflection once at startup (milliseconds); a missing provider fails the wiring test, not
  production.
- One pool per module multiplies connections; the total must stay within Neon's pooled limits.

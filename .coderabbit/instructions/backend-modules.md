---
id: backend-modules
name: Backend module rules
paths:
  - "apps/backend/**/*.go"
exclude:
  - "**/*_gen.go"
---

Review Go code against apps/backend/AGENTS.md.

- A module crosses into another only through that module's `contract.go` or `events.go`, never its `internal/`
  packages and never SQL that names another module's schema. A module it depends on is listed in its manifest's
  `Requires`. Flag any import of `modules/<other>/internal/...`.
- Inside a module, imports point inward: `adapters` → `application` → `domain`. Domain code imports no database,
  HTTP or framework package. A use case declares the port it needs as an interface.
- Errors are wrapped with context (`fmt.Errorf("record deposit: %w", err)`). No `panic` on a request path.
- Time comes from the injected `value.Clock`, never `time.Now()` outside tests and `kernel/value`. IDs come from
  `value.NewID()`.
- HTTP adapters map domain errors to problems with an Indonesian title. A record from another unit is `404`, never
  `403`, so its existence does not leak.
- Event handlers wrap their work in `event.Once` so a redelivered event is handled once.
- Files are named for what they hold, never after their folder or module (`record_deposit.go`, not `finance.go`).
- New behaviour comes with a test at the right level (see the tests instruction). Point out a change to Go
  operations, SQL queries or routes that arrives without regenerated code.

# AGENTS.md: backend

One Go codebase, one image, a binary per deploy unit (`cmd/api`, `cmd/worker`, `cmd/job`). Root rules in
[../../AGENTS.md](../../AGENTS.md) apply; this adds detail.

## Commands

```sh
pnpm nx run backend:dev                 # air live reload of the api on :8080
pnpm nx run backend:gen                 # sqlc, then every module's openapi.yaml
pnpm nx run backend:test                # go test -race ./... (includes the boot-alone test)
pnpm nx run backend:test-integration    # tests/integration only, Testcontainers Postgres
pnpm nx run backend:test-e2e            # -tags e2e, builds and drives the real commands
pnpm nx run backend:lint                # golangci-lint, modcheck, vacuum
```

From `apps/backend`, run module-local integration tests as well when changing a database adapter. For example,
`go test -race -tags=integration ./modules/finance/internal/adapters/postgres` covers the savings store.

Run each binary separately from the same directory.

```sh
go run ./cmd/api
go run ./cmd/worker
go run ./cmd/job version  # or migrate, seed, backup, reconcile, restore-drill
```

## Layout

| Folder          | Holds                                                                               | May import                                 |
| --------------- | ----------------------------------------------------------------------------------- | ------------------------------------------ |
| `cmd/`          | `api`, `worker`, `job`                                                              | anything                                   |
| `kernel/`       | authz, config, db, tenancy, server, event, job, obs, value, flag, app               | stdlib, libraries                          |
| `engines/`      | Shared business engines without endpoints (`ledger`, `form`)                        | `kernel/`                                  |
| `modules/<m>/`  | Every module, flat, one per sellable unit (ADR 0019); `module.go` declares its kind | `kernel/`, `engines/`, other modules' root |
| `adapters/<x>/` | Outside systems                                                                     | `kernel/`                                  |
| `tests/`        | `integration/`, `e2e/`, `testpg/` helpers                                           | anything                                   |

A database test calls `pg.NewDatabase(t)`, then `pg.Migrate(t, d.OwnerURL, finance.Module)`: the schema is built once
per package and copied. Start it with `t.Parallel()` unless it measures or waits on time.

Inside a module: `module.go` (manifest, fx wiring), `contract.go` and `events.go` (the only public surface),
`migrations/`, and `internal/` with `domain` ← `application` ← `adapters/{http,postgres,messaging}`.
`modules/finance` is the reference. `tools/modcheck` rejects other folders, imports that point outward, adapters that
import each other, SQL naming another module's schema, and files named after their folder.

## Patterns

```go
// Postgres adapter: one round trip, the scope set on the transaction, unit_id never passed.
err := db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
	b.Queue(insertEntrySQL, id, accountID, amount)
})

// HTTP adapter: domain error -> problem with an Indonesian title; another unit's record is 404.
if errors.Is(err, domain.ErrAccountNotFound) {
	return nil, app.Problem(nethttp.StatusNotFound, "Rekening tabungan tidak ditemukan", nil)
}

// Event handler: at most once per event, in the event's unit scope.
return event.Once(ctx, pool, "attendance.on_deposit", e, func(ctx context.Context, tx pgx.Tx) error { ... })
```

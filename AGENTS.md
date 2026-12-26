# AGENTS.md

Cendekia is a modular school management platform for Indonesian schools and the foundations that run them. This file
tells coding agents how to work here; humans start at [README.md](README.md). The backend and web app have their own
AGENTS.md with package-specific detail; the nearest one to the file you edit applies.

## Commands

```sh
pnpm install                         # dependencies and git hooks
pnpm db:up && pnpm db:migrate        # local Postgres 18, every module's schema
pnpm nx run-many -t dev --projects=backend,web  # api on :8080 (live reload) and web on :5173
pnpm gen                             # regenerate: sqlc, openapi.yaml, API client, route tree, i18n
pnpm check                           # format check, then lint, typecheck, test and build of affected projects
pnpm nx run backend:test                 # Go unit and property tests (-race)
pnpm nx run backend:test-integration     # Go tests on real Postgres (Docker)
pnpm nx run backend:lint                 # golangci-lint, modcheck (module rules), vacuum (OpenAPI)
pnpm nx run web:test                 # Vitest
pnpm nx run web:e2e                  # Playwright
pnpm db:reset                        # drop and recreate the local database
```

Generate code instead of writing boilerplate. Each generator prints its next steps; add `--dry-run` to preview.

```sh
pnpm new:module attendance --description="owns daily attendance"   # module.go with its manifest, in the catalog
pnpm new:resource withdrawal --module=finance       # domain entity, use case + port + test, GET operation
pnpm new:migration "add withdrawal" --module=finance --table=withdrawal   # tenant table with RLS
pnpm new:adapter xendit --system=Xendit             # outside-system integration
pnpm new:feature savings --route=/finance/savings --title=Tabungan --description="..."  # first screen, route, copy
pnpm new:adr "Use Valkey for sessions"              # also new:spec and new:runbook
```

## Stack

| Path                     | What                                                          | Stack                                                    |
| ------------------------ | ------------------------------------------------------------- | -------------------------------------------------------- |
| `apps/backend`           | Every module; `cmd/api`, `cmd/worker`, `cmd/job`              | Go 1.27, fx, Huma v2, pgx v5, sqlc, goose, PostgreSQL 18 |
| `apps/frontend/web`      | Web app for every school role                                 | Vite, React 19, TanStack Router/Query/Form, Tailwind 4   |
| `apps/frontend/admin`    | Internal console for module activation and activation history | Vite, React 19, Tailwind 4                               |
| `apps/frontend/site`     | Public school websites, built to pages without scripts        | Vite, React 19 (at build time only)                      |
| `packages/api-client`    | TanStack Query hooks from each `openapi.yaml`                 | orval, TanStack Query                                    |
| `packages/contracts`     | zod schemas from each `openapi.yaml`                          | orval, zod                                               |
| `packages/i18n`          | Messages, Indonesian date/number/rupiah format                | Paraglide                                                |
| `packages/ui`            | Shared components and design tokens                           | shadcn, Radix, Tailwind 4                                |
| `packages/core`          | National identifiers, levels, school years                    | TypeScript, zod                                          |
| `packages/observability` | Frontend error reporting, personal data redacted              | TypeScript                                               |
| `packages/config`        | Shared tsconfig presets                                       | TypeScript                                               |
| `tools`                  | Nx generators and `modcheck`                                  | Node 24, Go                                              |
| `infra`                  | Cloud Run, Neon, Cloudflare R2 in Singapore                   | OpenTofu                                                 |

Nx projects: `backend`, `web`, `admin`, `site`, `ui`, `api-client`, `contracts`, `i18n`, `core`, `observability`, `config`, `tools`, tagged by type (`app`, `ui`, `data-access`, `util`, `config`, `tool`). Tool versions are pinned in `.tool-versions`. New apps and packages come only from the registry in
[ADR 0018](docs/adrs/0018-name-packages-for-what-they-hold-and-add-them-on-a-second-consumer.md), the v1.0.0 layout.

Context lives in [PRD.md](PRD.md) (what and why), [DESIGN.md](DESIGN.md) (how every screen looks, reads and is built; read it before any UI work), [GLOSSARY.md](GLOSSARY.md) (terms), [ROADMAP.md](docs/ROADMAP.md) (what ships when), [docs/specs](docs/specs/README.md) (feature requirements and API contracts, written to
[conventions](docs/specs/conventions.md)),
[docs/architecture](docs/architecture/system-design.md) (system design, [data model](docs/architecture/data-model.md), [external systems](docs/architecture/external-systems.md)), [docs/adrs](docs/adrs/README.md) (decisions) and [docs/runbooks](docs/runbooks/README.md) (operations).

## Code style

- Go: standard library first, errors wrapped with context (`fmt.Errorf("record deposit: %w", err)`), no panics in
  request paths, time from an injected `value.Clock`, IDs from `value.NewID()`.
- TypeScript: strict; server state in TanStack Query; logic in pure functions under `model/`.
- Name files for what they hold, never after their folder or module (`finance/internal/application/record_deposit.go`,
  not `finance/internal/application/finance.go`). Create a file or folder with its first real content, never as a placeholder.
- English everywhere in code, comments, docs and commits. User-facing text is plain Indonesian.

```go
// Good: the use case declares the port it needs and works on domain values.
type SavingsRepository interface {
	RecordDeposit(ctx context.Context, d domain.CollectiveDeposit) (value.ID, bool, error)
}
func (s *Savings) Deposit(ctx context.Context, d domain.CollectiveDeposit) (domain.Receipt, error)

// Bad: the use case imports the database and the HTTP layer.
func (s *Savings) Deposit(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool)
```

## Workflow

- Every change gets a lane first (0 trivial, 1 one module, 2 contract or schema or several modules, 3 money, auth,
  children's data, infra); the lanes and gates are in the [roadmap](docs/ROADMAP.md#how-work-flows).
- Lane 2 and 3 work starts from an approved spec. Build its contract story (`ST-nn.0`: 501 stubs, `pnpm gen`) first;
  backend and web stories then run in parallel against the generated client.
- List the acceptance criteria (`AC-nnn`) each PR proves. Follow the [PR workflow](CONTRIBUTING.md#workflow) for grouping stories and linking issues. Only Fariz approves a spec or a
  production release.

## Testing

- Use cases: table tests with in-memory fakes. Invariants (balances, ledgers): `rapid` property tests.
- Anything with SQL, RLS or transactions: integration test on real Postgres (`tests/testpg`).
- A bug fix starts with a failing test. Never skip, weaken or delete a test to get green.
- Synthetic data only.

## Git workflow

- Branch from `develop` (the default branch) as `feat/`, `fix/`, `sec/`, `debt/`, `chore/` or `docs/` plus a short name.
- Conventional Commits with a project or module scope: `feat(finance): record collective withdrawals`.
- Pull requests target `develop`, use `.github/pull_request_template.md` and name every issue they finish with
  `Closes #n`; the title becomes the squash commit. `staging` and `main` change only through release pull requests. Details in
  [CONTRIBUTING.md](CONTRIBUTING.md).

## Boundaries

**Always**

- Put tenant data in tables with `unit_id ... DEFAULT tenancy.current_unit()`, `ENABLE` and `FORCE ROW LEVEL
  SECURITY`, the tenancy policy and a grant to `cendekia_app` (`pnpm new:migration --table` writes them and the
  isolation test); run queries inside `db.InTenantBatch` and never pass a unit yourself.
- Store money as `value.Rupiah` / `bigint`; record corrections as reversing entries.
- Keep each module's `internal/` private; cross modules only through `contract.go` or `events.go`, never SQL. An
  event handler records what it handled (`event.Once`); list a module you depend on in your manifest's `Requires`.
- Regenerate with `pnpm gen` after changing Go operations, SQL queries, routes or messages.
- Before saying a change is done, run the narrowest checks for what changed, fix and rerun until they pass, then
  `pnpm check`; report each command and its result, including anything that could not run.

**Ask first**

- Adding or upgrading a dependency.
- Changing a migration's design on a table that holds data, an API contract after release, CI, or infra.
- Committing, pushing, or opening a pull request.

**Never**

- Commit secrets or read `.env` files; never log names, NISN, NIK, phone numbers or emails.
- Edit generated files: `openapi.yaml`, `*_gen.go`, `route-tree.gen.ts`, `packages/api-client/src/gen/`.
- Use floats for money, `UPDATE` or `DELETE` ledger entries, or join across module schemas.
- Run `tofu apply`, touch production, force-push, or bypass git hooks.
- Write "pilot" in client-facing text (use "uji coba").

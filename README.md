# Cendekia

Cendekia is a school administration platform for Indonesian schools and the foundations that run them. A foundation (_yayasan_) groups institutions (_lembaga_) and their units. A **unit** is the tenant for school operations such as recording a savings deposit (_tabungan_). The interface is in Indonesian.

Start with [local setup](#getting-started) to run the school app, or [follow a request](#architecture-at-a-glance) to find the code behind a screen.

## Architecture at a glance

The backend is a **Go modular monolith**. The [backend image](apps/backend/Dockerfile) contains three binaries with different lifetimes, not a service per school module.

```mermaid
flowchart LR
  Web[School web app] --> API[Go API]
  Admin[Internal console] --> API
  Site[Public site builder] -->|Build-time reads| API
  API -->|Scoped transactions| DB[(PostgreSQL)]
  Job[One-off and scheduled jobs] --> DB
  DB -->|Module outboxes| Worker[Worker]
  Worker -->|Dispatch| Handlers[Module handlers]
  Handlers -->|Effects and inbox records| DB
```

- [api](apps/backend/cmd/api/main.go) serves HTTP and can export OpenAPI. [Fx wires the module catalog](apps/backend/modules/catalog.go); modules register typed Huma operations, dependencies and migrations.
- [worker](apps/backend/cmd/worker/main.go) delivers events to subscribers. A publisher writes an outbox row in the same transaction as the business change. The [relay](apps/backend/kernel/app/work.go) polls locally; configured deployments can request a relay run via Cloud Tasks after commit. Delivery is **at least once**. Handlers use `event.Once` to avoid repeating effects on retries.
- [job](apps/backend/cmd/job/main.go) runs a named task and exits. Examples include migrations, synthetic seeding and reconciliation.

### Follow a request

1. The [web entrypoint](apps/frontend/web/src/main.tsx) selects API adapters or an explicit mock mode. React 19 and TanStack Router render the screen; TanStack Query manages server state.
2. On a staff request, [authentication](apps/backend/modules/auth/internal/adapters/http/middleware.go) establishes the caller from a Clerk session outside local development. The [API](apps/backend/kernel/app/http.go) resolves membership for the requested unit and checks applicable permissions and module entitlements. `X-Unit-ID` selects a unit; it does not grant access.
3. Inside a module, an HTTP adapter calls an application use case. For example, [recording a collective deposit](apps/backend/modules/finance/internal/application/record_deposit.go) validates the domain value, calls a repository and returns a receipt that indicates whether the request was replayed.
4. A PostgreSQL adapter uses pgx and sqlc. [Transaction scope](apps/backend/kernel/db/pool.go) supplies the units PostgreSQL row-level security may read or write. Foundation reporting can read across authorized units without write access. [Family requests](apps/backend/kernel/app/family.go) resolve access to one child separately.

Each module owns its schema, goose migrations and private `internal/` code. Call another module through its Go contract or consume its events; do not join across schemas. The [kernel](apps/backend/kernel) provides shared runtime services. [Engines](apps/backend/engines) such as the ledger are libraries, not separate data stores. See the [backend guide](apps/backend/README.md) and [data model](docs/architecture/data-model.md).

## Repository layout

- [web](apps/frontend/web) is the school and family app. [admin](apps/frontend/admin) is the separate internal console for operations such as module activation and support. [site](apps/frontend/site/src/build.ts) builds static public school pages from published data.
- [api-client](packages/api-client) contains generated query hooks and mocks; [contracts](packages/contracts) contains generated Zod schemas. Both derive from module OpenAPI documents, not handwritten TypeScript copies.
- [ui](packages/ui) shares components and Tailwind 4 tokens; [i18n](packages/i18n) supplies messages and formatting. [core](packages/core) holds shared rules, [observability](packages/observability) handles error reporting and [config](packages/config) shares TypeScript settings.
- [tools](tools) contains Nx generators and boundary checks. [infra](infra) contains infrastructure definitions, not a record of what is deployed.

## Getting started

Use Docker with Compose, [mise](https://mise.jdx.dev) and Corepack. [Tool pins](.tool-versions) include Node.js 24.22.3, Go 1.27.5 and Air; [package.json](package.json) selects pnpm 12.25.1. From the repository root in a clean local shell with mise active:

```sh
mise install
corepack enable
pnpm install
pnpm gen
pnpm db:up
pnpm db:migrate
APP_ENV=local pnpm db:seed
pnpm dev
```

`db:up` starts PostgreSQL 18 and marks the database as local. Seeding is optional: use only the local Compose database for this walkthrough. The seed checks that the environment and database marker match.

`pnpm dev` starts [the web app](http://localhost:5173) with Vite and the API on port 8080 with Air. With local defaults and no Clerk keys, the web app skips Clerk and the API uses a local subject. This does not exercise real sign-in. To process outbox events, run `(cd apps/backend && go run ./cmd/worker)` in a second terminal.

## Common tasks

- **Explore:** `pnpm graph` opens the Nx dependency graph. See [the generator commands](AGENTS.md#commands) for scaffolding modules, migrations and screens.
- **Inspect local data:** `pnpm db:psql` opens a PostgreSQL shell. `pnpm db:reset` **deletes local database volumes** and reruns migrations without seeding.
- **Regenerate:** run `pnpm gen` after changing SQL queries, Go operations, routes or messages. It runs sqlc, exports OpenAPI, runs Orval for the client and schemas, and regenerates routes and Paraglide messages. Edit the inputs, not generated files.
- **Test a layer:** `pnpm nx run backend:test` runs Go tests with the race detector. `pnpm nx run backend:test-integration` exercises PostgreSQL with Docker. `pnpm nx run web:test` runs Vitest.
- **Test a journey:** install Chromium with `pnpm --filter @cendekia/web exec playwright install chromium`. `pnpm nx run web:e2e` uses a [mock build](apps/frontend/web/playwright.config.ts). Use `pnpm nx run backend:live-test` for the [real local API, worker and database](apps/frontend/web/tests/live/README.md).
- **Before review:** `pnpm check` checks formatting, then runs lint, type checks, tests and builds for affected Nx projects. Run `pnpm lint:diagrams` for Mermaid changes.

## Design and delivery status

The [product requirements](PRD.md), [roadmap](docs/ROADMAP.md) and [specifications](docs/specs/README.md) describe intended behavior. A module entry, generated client or passing mock test does not establish that a workflow is complete. Check the implementation and live tests for the path you need. The [external systems guide](docs/architecture/external-systems.md) describes the school ecosystem, not verified provider connectivity.

See [system design](docs/architecture/system-design.md), [architecture decisions](docs/adrs/README.md), [runbooks](docs/runbooks/README.md) and the [glossary](GLOSSARY.md).

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) for the workflow and Conventional Commits, [DESIGN.md](DESIGN.md) for UI work and [AGENTS.md](AGENTS.md) for coding agent instructions. Use synthetic test data only. Follow [SECURITY.md](SECURITY.md) to report vulnerabilities.

## License

Proprietary. All rights reserved. See [LICENSE](LICENSE).

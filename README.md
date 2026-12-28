# Cendekia

Modular school administration platform for Indonesian schools.

[![Conventional Commits](https://img.shields.io/badge/Conventional%20Commits-1.0.0-fe5196.svg)](https://www.conventionalcommits.org)
![License: Proprietary](https://img.shields.io/badge/license-proprietary-lightgrey.svg)

Cendekia covers savings (tabungan), attendance, grading, exams, finance, and other modules that each institution switches on as needed. The organization model is **foundation → institution → unit** (yayasan → lembaga → unit). The product UI is in Indonesian, with English and Arabic as secondary locales.

## Table of contents

- [Repository layout](#repository-layout)
- [Prerequisites](#prerequisites)
- [Getting started](#getting-started)
- [Common tasks](#common-tasks)
- [Architecture at a glance](#architecture-at-a-glance)
- [Contributing](#contributing)
- [License](#license)

## Repository layout

| Path                                               | Contents                                                          | Stack                                                  |
| -------------------------------------------------- | ----------------------------------------------------------------- | ------------------------------------------------------ |
| [`apps/backend`](apps/backend)                     | Every module; the api, worker and job commands in one image       | Go 1.27, fx, Huma, net/http, pgx, sqlc, goose          |
| [`apps/frontend/web`](apps/frontend/web)           | Web app for every school role                                     | Vite, React 19, TanStack Router/Query/Form, Tailwind 4 |
| [`apps/frontend/admin`](apps/frontend/admin)       | Internal console for module activation and activation history     | Vite, React 19, Tailwind 4                             |
| [`apps/frontend/site`](apps/frontend/site)         | Public school websites, built to pages without scripts            | Vite, React 19 (at build time only)                    |
| [`packages/api-client`](packages/api-client)       | TanStack Query hooks generated from each `openapi.yaml`           | orval, TanStack Query                                  |
| [`packages/contracts`](packages/contracts)         | zod schemas generated from each `openapi.yaml`                    | orval, zod                                             |
| [`packages/i18n`](packages/i18n)                   | Shared messages and Indonesian date, number and rupiah formatting | Paraglide                                              |
| [`packages/ui`](packages/ui)                       | shadcn components and design tokens                               | Tailwind 4, Radix, Phosphor                            |
| [`packages/core`](packages/core)                   | Rules: national identifiers, levels, school years, rupiah input   | TypeScript, zod                                        |
| [`packages/observability`](packages/observability) | Error reporting with personal data redacted                       | TypeScript                                             |
| [`packages/config`](packages/config)               | Shared tsconfig presets                                           | TypeScript                                             |
| [`infra`](infra)                                   | Cloud Run, Neon, Cloudflare R2                                    | OpenTofu                                               |
| [`tools`](tools)                                   | Nx generators and `modcheck` (module boundaries)                  | Node, Go                                               |
| [`docs`](docs)                                     | ADRs, specs and runbooks                                          | Markdown                                               |

## Prerequisites

Every tool version is pinned in `.tool-versions`. The recommended setup is [mise](https://mise.jdx.dev):

```sh
mise install      # Node, Go, OpenTofu, golangci-lint, gitleaks, actionlint, zizmor, hadolint, shellcheck, typos
corepack enable   # pnpm, pinned in package.json's packageManager
```

You also need Docker (local Postgres, integration and e2e tests). `asdf install` works too; `.nvmrc` mirrors the Node
version for nvm and fnm, and CI fails when it disagrees with `.tool-versions`. The git hooks call the linters above,
so install them before your first commit.

| Tool                   | Used for                                                             |
| ---------------------- | -------------------------------------------------------------------- |
| Node.js 24 LTS, pnpm   | Web app, packages, Nx, oxlint, oxfmt, knip, commitlint, lefthook     |
| Go 1.27, golangci-lint | Backend and `tools/`                                                 |
| OpenTofu               | `infra/`                                                             |
| gitleaks               | Secret scan of staged changes (pre-commit) and the full history (CI) |
| actionlint, zizmor     | Correctness and security of GitHub Actions workflows                 |
| hadolint               | Dockerfile lint                                                      |
| shellcheck             | Shell in workflow `run:` blocks (through actionlint)                 |
| typos                  | Spelling in code, comments and docs                                  |

## Getting started

```sh
mise install                    # or asdf install; versions are in .tool-versions
corepack enable
pnpm install                    # also installs the git hooks (lefthook)
cp apps/backend/.env.example apps/backend/.env
cp apps/frontend/web/.env.example apps/frontend/web/.env.local

pnpm db:up                      # local Postgres 18 in Docker
pnpm db:migrate                 # create every module's schema and tables
pnpm nx run-many -t dev --projects=backend,web  # api on :8080 (live reload), web on :5173
```

The root `pnpm dev` script selects `api` and `web`. Use the command above to include the Nx project named `backend`.

In local development, without `CLERK_SECRET_KEY` and `VITE_CLERK_PUBLISHABLE_KEY`, sign-in is disabled so you can try the app locally right away.

## Common tasks

| Command                                          | What it does                                                                   |
| ------------------------------------------------ | ------------------------------------------------------------------------------ |
| `pnpm nx run-many -t dev --projects=backend,web` | Run the backend and the web app                                                |
| `pnpm gen`                                       | Generate code: sqlc and openapi.yaml (Go), orval (API client), routes and i18n |
| `pnpm lint`                                      | oxlint, golangci-lint, and modcheck                                            |
| `pnpm typecheck`                                 | Type-check every TypeScript project                                            |
| `pnpm test`                                      | Unit tests for every project                                                   |
| `pnpm nx run backend:test-integration`           | Postgres tests in `apps/backend/tests/integration` (requires Docker)           |
| `pnpm nx run web:e2e`                            | Playwright end-to-end tests                                                    |
| `pnpm format`                                    | Format every file with oxfmt                                                   |
| `pnpm knip`                                      | Find unused files, exports, and dependencies                                   |
| `pnpm affected`                                  | Lint, type-check, test, and build only the projects that changed               |
| `pnpm check`                                     | Format check, then `affected`: the core checks CI runs                         |
| `pnpm graph`                                     | Open the project dependency graph                                              |

### Generators

Each generator writes files in the house style and prints its next steps. Add `--dry-run` to preview.

| Command                                                        | Creates                                                                       |
| -------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| `pnpm new:module <name> --description="owns ..." [--kind=...]` | Backend module (`module.go` with its manifest), added to `modules/catalog.go` |
| `pnpm new:resource <kebab-name> --module=<module>`             | Domain entity, use case with its port and a unit test, and a GET operation    |
| `pnpm new:migration "<what>" --module=<module> [--table=<t>]`  | Next goose migration; `--table` writes a tenant table with row-level security |
| `pnpm new:adapter <name> --system="<Name>"`                    | Integration with an outside system in `apps/backend/adapters`                 |
| `pnpm new:feature <name> --route=<path> --title --description` | Web feature with its first screen, its route and the screen's copy            |
| `pnpm new:adr "<title>"`, `new:spec`, `new:runbook`            | Numbered document from the folder's template, added to its index              |

### Local database

| Command           | What it does                                    |
| ----------------- | ----------------------------------------------- |
| `pnpm db:up`      | Start Postgres in Docker and wait until ready   |
| `pnpm db:migrate` | Apply every module's migrations                 |
| `pnpm db:reset`   | Delete the local database and migrate from zero |
| `pnpm db:psql`    | Open psql on the local database                 |

## Architecture at a glance

- **Modular monolith, ready to split.** Each backend module has a `module.go` (manifest and wiring), a public `contract.go` and `events.go`, `openapi.yaml`, `migrations/` for its own schema, and an `internal/` that other modules cannot import. Every module boots alone with only the modules its manifest requires. See [ADR 0004](docs/adrs/0004-go-modular-monolith.md).
- **Deploy units.** One image with a binary per unit: `api` serves the API (Cloud Run service), `worker` relays module events from the outbox, and `job <name>` migrates or runs a scheduled job (backup, reconcile, restore-drill). Every command loads the modules in [`apps/backend/modules/catalog.go`](apps/backend/modules/catalog.go). See [ADR 0010](docs/adrs/0010-deploy-units.md).
- **Modules like NestJS, Clean Architecture inside.** Each module is an [fx](https://github.com/uber-go/fx) module declared in its `module.go`: it provides its constructors privately, gets a pool bound to its own schema, and contributes routes, migrations and its outbox to the kernel. Inside, the rings of [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html): `domain` (entities) ← `application` (use cases and the ports they need, one file per use case) ← `adapters/{http,postgres,messaging}` (interface adapters), enforced by `tools/modcheck`. HTTP operations are typed Go with [Huma](https://huma.rocks), and the OpenAPI documents are generated from them.
- **API contract from code.** The Huma operations in Go are the source of truth; `pnpm gen` writes each module's `openapi.yaml` and the TypeScript hooks and zod schemas, so the frontend's generated hooks always match the backend. See [ADR 0005](docs/adrs/0005-openapi-from-go-code.md).
- **Data isolation.** One Postgres schema per module and row-level security per unit (TK, MI, MTs). Integration tests prove one unit cannot read or change another's data, and that a foundation can read across its units without writing to them.
- **Personal data.** Names, NISN, NIK, phone numbers, and emails are filtered out of logs and traces.
- **Indonesian first.** Indonesian (`id`) is the base locale for every frontend (`packages/i18n`). The app only switches language when the user picks one.

Product requirements are in [PRD.md](PRD.md) and the release plan in [ROADMAP.md](docs/ROADMAP.md); system design, data model and the Indonesian systems we connect to in [docs/architecture](docs/architecture/system-design.md); architecture decisions in [docs/adrs](docs/adrs/README.md); feature specs in [docs/specs](docs/specs/README.md); operating procedures in [docs/runbooks](docs/runbooks/README.md). Instructions for AI coding agents are in [AGENTS.md](AGENTS.md).

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md). Commits follow [Conventional Commits](https://www.conventionalcommits.org/) and are checked automatically. Report vulnerabilities as described in [SECURITY.md](SECURITY.md).

## License

Proprietary. All rights reserved. See [LICENSE](LICENSE).

# 0018. Name packages for what they hold and add them on a second consumer

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

The repo is growing from one backend and one web app towards a mobile app, a public site and more modules
([ROADMAP](../ROADMAP.md)). Shared code needs names that stay clear as it grows, and a rule for when code moves into
`packages/` at all. Two questions came up: what to call the shared TypeScript rules package (`domain`, `core`,
`value`), and whether the database and other backend building blocks should become packages (`packages/db`).

Evidence gathered on 2026-12-04:

- **How large monorepos name shared code.** Seventeen public TypeScript monorepos were surveyed (Cal.com, Supabase,
  Grafana, Excalidraw, Twenty, Documenso, Formbricks, Dub, Trigger.dev, n8n, Next.js, TanStack Router, Immich,
  Hoppscotch, Medusa, Novu, Backstage). Generic names are common (`lib`, `utils`, `common`, `shared` in 8
  of them). `core` appears in 7 and almost always means a framework's engine (Trigger.dev, n8n, Medusa, TanStack
  `router-core`). `domain` appears in none. Content names are used where the code has one purpose (`ui` in 7,
  `tsconfig` in 4, `i18n` in 2, `email` in 4; `grafana-data`, `catalog-model`, `element`).
- **Official guidance.** The Go blog says names like `util`, `common` and `misc` tell the reader nothing, and asks
  for names that describe the contents ([Package names](https://go.dev/blog/package-names)). Turborepo recommends one
  purpose per internal package and a scope prefix
  ([internal packages](https://turborepo.dev/docs/core-concepts/internal-packages)). Nx groups libraries by type:
  feature, ui, data-access, util ([library types](https://nx.dev/concepts/more-concepts/library-types)).
- **Go modules.** The Go docs call a single module the simpler default and say several modules in one repository
  mean more ongoing work ([layout](https://go.dev/doc/modules/layout),
  [wiki](https://go.dev/wiki/Modules)); a `go.work` file is generally not committed
  ([workspaces](https://go.dev/ref/mod#workspaces)). Since Go 1.25 a root `go.mod` can `ignore ./node_modules`
  ([go.mod reference](https://go.dev/doc/modules/gomod-ref)).
- **The backend is already split for reuse.** `kernel/` (config, db, tenancy, server, event, job, flag, obs, value,
  app) and `engines/` import nothing from `modules/` or `adapters/`; `depguard` enforces it and `go list` confirms it.
  The database package exists: `kernel/db` (pool, row-level security scope, migrations). ADR 0004 builds the api,
  worker and job binaries from the same `apps/backend`, so there is no Go consumer outside it today.

## Decision

1. **Name for the contents.** A package or folder is named after what it holds or its one purpose. Never `utils`,
   `common`, `shared`, `misc` or `lib`. Packages are published as `@cendekia/<name>`; the Nx project uses the same
   name and a type tag (`app`, `ui`, `data-access`, `util`, `config`, `tool`).
2. **The shared TypeScript rules package is `@cendekia/core`** (owner's choice). It holds framework-free rules every
   frontend shares, in domain folders, each exported on its own (`@cendekia/core/identity`, `/organization`, `/academic`, `/finance`): national
   identifiers, levels, the school calendar, rupiah input. What a reader sees in their language (messages, date,
   number and rupiah formatting) is in `@cendekia/i18n`. It has no React and no I/O. The product's
   "Core" module and "core data" are business terms; `@cendekia/core` is not that module. Its description says so.
3. **Add a package on the second consumer, or for one isolating purpose.** Code moves into `packages/` when a second
   app needs it, or when isolating it protects something on its own (personal-data redaction in `observability`).
   Until then it stays in the app that uses it. The registry below records each planned package and its trigger.
4. **One Go module for the whole repository.** `go.mod` sits at the root (`github.com/cendekia-app/platform`) with
   `ignore node_modules`; the backend and `tools/modcheck` share it, with one `go.sum`, one golangci
   config and one Dependabot entry. Import paths keep the folder layout. No `go.work`, and no module per package.
   The Docker build context is the root; `apps/backend/Dockerfile.dockerignore` sends only the backend's files.
5. **Apps are grouped by side** (owner's choice): `apps/backend` holds the Go backend, and every app a person opens
   sits in `apps/frontend/<app>` (`web`, `admin`, later `mobile` and `site`). pnpm reads `apps/frontend/*`.
6. **The Go building blocks stay in the backend until a Go program outside it needs them.** Then `kernel/` and
   `engines/` move to `packages/kernel/` and `packages/engines/` in the same module: a move and an import rewrite,
   nothing else.

### Package registry: the v1.0.0 layout

This registry is the layout the repo grows into by v1.0.0, when every module in the roadmap is live. Every new app or
package comes from this list, under the name given here. A change that needs something not on it updates this ADR
first. Maintenance stays low because each entry is created by its trigger, not before.

Present today:

| Path                       | Name                      | Holds                                                                  | Type        |
| -------------------------- | ------------------------- | ---------------------------------------------------------------------- | ----------- |
| `apps/backend`             | `backend`                 | Every module; the `api`, `worker` and `job` binaries in one image      | app         |
| `apps/frontend/web`        | `web`                     | Web app for every school role                                          | app         |
| `apps/frontend/admin`      | `admin`                   | The Cendekia team's internal console                                   | app         |
| `packages/api-client`      | `@cendekia/api-client`    | TanStack Query hooks generated from every module's `openapi.yaml`      | data-access |
| `packages/contracts`       | `@cendekia/contracts`     | zod schemas generated from every module's `openapi.yaml`               | data-access |
| `packages/i18n`            | `@cendekia/i18n`          | Messages per locale and namespace; date, number and rupiah formatting  | util        |
| `packages/ui`              | `@cendekia/ui`            | shadcn components and design tokens                                    | ui          |
| `packages/core`            | `@cendekia/core`          | NISN/NIK/NPSN/NUPTK checks, levels, school year, rupiah input          | util        |
| `packages/observability`   | `@cendekia/observability` | Frontend error reports with personal data redacted                     | util        |
| `packages/config`          | `@cendekia/config`        | Shared tsconfig presets                                                | config      |
| `tools`                    | `tools`                   | Generators and `modcheck`                                              | tool        |
| `…/backend/kernel/db`      | Go `db`                   | Postgres pool, row-level security scope, migrations                    | Go library  |
| `…/backend/kernel/*`       | Go `kernel`               | config, tenancy, server, events, jobs, flags, obs, value types, fx app | Go library  |
| `…/backend/engines/ledger` | Go `ledger`               | Append-only double-entry ledger                                        | Go library  |

Planned, with the trigger that creates each one:

| Path                                  | Name                                                   | Will hold                                                                        | Trigger (roadmap)                             |
| ------------------------------------- | ------------------------------------------------------ | -------------------------------------------------------------------------------- | --------------------------------------------- |
| `apps/frontend/mobile`                | `mobile`                                               | Guardian and teacher app, with exam and kiosk modes                              | EP-31 Mobile app (v0.4.0)                     |
| `apps/frontend/site`                  | `site`                                                 | Public school websites                                                           | EP-54 School website (v0.7.0)                 |
| `packages/auth`                       | `@cendekia/auth`                                       | Session, active unit and permission checks over Clerk                            | The mobile app signs in                       |
| `packages/testing`                    | `@cendekia/testing`                                    | Render helpers with providers, shared test setup                                 | A second app repeats the web test setup       |
| `packages/kernel`, `packages/engines` | Go `kernel`, `engines`                                 | `kernel/` and `engines/` moved out of the backend, same root Go module           | A Go program outside the backend (Decision 6) |
| `apps/backend/engines/*`              | Go `workflow`, `numbering`, `form`, `schedule`, `rule` | The other shared engines ([engine README](../../apps/backend/engines/README.md)) | The first story that needs each one           |

Not planned: `packages/ui-native` (the mobile app keeps its own screens) and `packages/offline` (each app persists
its TanStack Query cache). A TypeScript `packages/db` is not planned either. The frontends never reach the database; only the Go backend does,
through `kernel/db`.

## Consequences

- The end state is known now: every release moves towards one agreed v1.0.0 layout, so nothing is reorganised
  twice.
- Each name says what is inside, so the module rules and Nx tags can be checked against it. A reader can find shared
  code without opening `utils`.
- No package exists without a consumer, so there is no empty code to keep up. Each extraction has a named trigger and
  a known shape, decided once here.
- Accepted risk: `@cendekia/core` shares a word with the product's Core module. Its package description and this ADR
  set them apart.
- Harder: until a second Go binary exists, another Go program cannot import `kernel/`. That is by design (ADR 0004),
  and the move is mechanical because `depguard` already keeps the kernel free of app code.

## Alternatives considered

- **`@cendekia/domain`.** It is a layer name from domain-driven design rather than a name for the contents, and none
  of the 21 surveyed monorepos uses it.
- **`@cendekia/value`.** It would mirror the backend's `kernel/value`. Not chosen: the owner preferred `core`.
- **`packages/db` and other Go packages now, one Go module each, joined with `go.work`.** That means more modules to
  version and a workspace file the Go docs advise against committing. There is no second consumer to pay for it.
- **A TypeScript `packages/db` (Prisma or Drizzle).** The backend owns the database with sqlc and row-level security.
  A second database layer in TypeScript would bypass tenancy and duplicate the schema.
- **Create every planned package now as an empty shell.** Empty packages fail the deletion test and the unused-code
  check (knip), and their interfaces would be guessed before their first consumer exists.

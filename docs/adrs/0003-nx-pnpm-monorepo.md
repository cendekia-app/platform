# 0003. Nx and pnpm monorepo with only the backend and the web app

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

The backend (Go) and the school web app (TypeScript) change together through one API contract. The landing page and
the documentation site have different release cycles and audiences. A mobile app is not needed yet.

## Decision

- One repository, `cendekia-app/platform`, with **Nx** as the task runner (affected builds, caching) and **pnpm**
  workspaces with a `catalog:` for shared versions.
- It contains `apps/backend` (Go), `apps/frontend/web` (the school app), `apps/frontend/admin` (the internal console), `packages/`
  (`api` generated client, `ui` shared components, `config` shared tool presets), `tools/` (generators, `modcheck`,
  `openapi`) and `infra/` (OpenTofu).
- The landing page lives in the `website` repository and the documentation site in the `docs` repository. A mobile
  app gets its own ADR when it is needed.
- Versions: Node.js 24 LTS (`.nvmrc`, mirrored in `.tool-versions`), Go and OpenTofu in `.tool-versions`, pnpm in
  `packageManager`.
- Supply chain: pnpm `minimumReleaseAge` of 3 days as the floor for any install; Dependabot proposes only releases at least 7 days old and an explicit `allowBuilds` list.

## Consequences

- A contract change and both of its implementations land in one pull request and one CI run.
- Nx and pnpm are two more tools to keep current; Dependabot groups their updates.

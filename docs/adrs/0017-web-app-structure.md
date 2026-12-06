# 0017. Web app with Vite, React and TanStack Router

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

The school app is behind sign-in, so server rendering brings no SEO value; it needs fast navigation and a typed
router.

## Decision

- `apps/frontend/web` is a single-page app: Vite, React, TanStack Router (file-based routes) and TanStack Query.
  The internal console is its own app, `apps/frontend/admin` (ADR 0018).
- `src/` folders, by what they hold:
  - `app/`: the router, the file routes (thin: each imports one feature) and `globals.css`.
  - `api/`: the query client and what a failed request tells the person (`errors.ts`). Every failed change becomes a
    toast in plain Indonesian; a refusal shows the backend's title, anything else a generic message, and only
    unexpected failures are reported. The client itself is generated (`@cendekia/api-client`).
  - `features/`: product areas, including `shell` (the app frame: navigation and the unit in use).
  - `components/<group>/`: app-wide components no feature owns, grouped by purpose (`states/`: error, not found and
    the feature error boundary).
  - `hooks/`: app-wide hooks that know no feature, exported from `index.ts` (`useActiveUnit`).
  - `providers/` (React providers) and `lib/` (env, error reporter).
    Beside `src/`: `mocks/` (the fake API, built from the handlers generated with the client, used by every test and
    by local work without the backend with `VITE_API_MOCK=true`), `tests/integration/` (a whole feature against that
    fake API) and `tests/e2e/` (Playwright). Nothing else at the top of `src/`: a constant
    belongs to the feature that uses it, and a limit the API enforces comes from the generated contract
    (`createCollectiveDepositBodyLinesMax`), never a copy.
- **A feature is one product area**, flat under `features/` (`features/savings`, not `features/finance/savings`), with
  the same shape every time:
  - `components/`: its screens and parts (`savings-page.tsx`, `deposit-form.tsx`).
  - `hooks/`: its data and behaviour (`use-collective-deposit.ts`), wrapping the generated API hooks.
  - `model/`: pure logic and schemas, no React (`deposit.ts`), with tests beside it (`deposit.test.ts`).
  - `index.ts`: the feature's public API. Routes import only from here, never from inside a feature.
  - A folder exists only once it holds something: `hooks/` arrives with the first API call, `model/` with the first
    rule.
- Shared base components live in `packages/ui`; the API client is generated into `packages/api-client` (ADR 0005).
- Each feature renders inside its own error boundary, and the root route has an error and a not-found screen, so a
  failure is reported and shown with a retry instead of a blank page.

## Consequences

- The app is static files on Cloudflare; there is no server to run.
- A feature usually matches a backend submodule (savings in finance), which keeps ownership obvious.
- `pnpm new:feature <name> --route=<path>` creates a feature with its first screen, route and copy.

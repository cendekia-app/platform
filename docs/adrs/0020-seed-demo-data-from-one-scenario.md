# 0020. Seed demo data from one scenario

- Status: Proposed
- Date: 2026-12-12
- Deciders: Fariz

## Context

Demo accounts must show different foundation and school set-ups: a foundation with four schools and every module
(Yayasan Pendidikan Bina Bangsa), a foundation on an uji coba of the main modules and Tabungan (Yayasan Daru'l Hikam),
and a school with no foundation and no Tabungan (SMP Harapan Mandiri). The web prototype kept these as hand-written
constants spread over many mock files, each deriving names, NIS and rombel in its own way, so a change to one tenant
meant edits in several places and the data could disagree with itself. Screens are now being ported into the web app,
most of them before their API exists, and a backend seeder (`pnpm db:seed`, ST-73.9) will fill development and
staging databases with the same tenants. Fariz decided against static fixtures in favour of a seed system; spec 0031
(FR-010, FR-011, BR-001 to BR-004) states the requirements.

## Decision

1. **One scenario file is the only description of the demo tenants**: `apps/frontend/web/mocks/demo/scenario.json`.
   Per tenant it gives a fixed seed, the foundation (or none) and whether the agreement is paid or a trial; per unit
   the level, the grade levels with their class group names ("4B", "10A", "TK A1"), the number of students and staff,
   and every module the unit is entitled to with the features switched on inside it. Module keys are entitlement keys
   (ADR 0019, spec 0006) and levels come from the org contract (`@cendekia/contracts/org`), so the file uses the
   backend's names.
2. **JSON, kept in the web app until the second consumer arrives.** JSON is read without a dependency on both sides:
   the web imports it natively and validates it with zod (`scenario.ts`), and Go reads it with `encoding/json`. YAML
   would need a library in both; a TypeScript file cannot be read by Go. The web app is the only consumer today, so by
   ADR 0018 the file stays there and no package is made for it. The repository is one Go module with `go.mod` at the
   root, so a seeder run from the repository reads the file by its path. If the seeder must run inside the deployed
   image, whose build context sends only backend files, the file moves beside the seeder package, which embeds it with
   `go:embed`, and the web import follows it: one move, one import line.
3. **A deterministic generator builds the records** (`mocks/demo/seed.ts`): units, class groups, staff, guardians,
   students, enrolments, and where Tabungan is on, a savings account per student with opening ledger lines in integer
   rupiah. It is a pure function of the scenario: a small seeded generator (mulberry32, with FNV-1a to fork one stream
   per unit, so changing one unit leaves the others as they were) draws Indonesian given and family names from short
   word lists. Students get a NIS unique in their unit and no national identifier at all. Tests hold the invariants:
   the same scenario gives the same records, every student is in exactly one class group of their own unit, counts
   match the scenario, every balance is the sum of its ledger lines. Both algorithms are a few lines of 32-bit
   arithmetic, so the Go seeder can produce the same records if that proves useful.
4. **Features read and write through repository ports; only the composition root picks the adapter** (BR-003). A
   feature declares its port in `model/<feature>-repository.ts` and its API adapter, on `@cendekia/api-client`, in
   `hooks/`; its hooks get the port from `useRepositories()`. `main.tsx` passes the API adapters, or in mock mode the
   demo adapters (`mocks/demo/repositories.ts`), which apply real mutations to an in-memory store
   (`mocks/demo/store.ts`: `read`, `write`, `subscribe`, `reset`) and, like the API, act on the active unit only.
   Every change to the store invalidates the app's queries, so TanStack Query refetches. Demo savings follow the
   ledger rules (BR-002): lines are appended to a frozen ledger, a correction is a reversing line, and a repeated
   idempotency key returns the first deposit. Nothing is stored in the browser; a reload starts from the seed.
5. **Mock mode only.** The demo modules load only when `VITE_API_MOCK=true`, and the check reads
   `import.meta.env.VITE_API_MOCK` directly, which Vite writes into the build. A production build therefore contains
   neither the generator, the store, the adapters nor the scenario; the msw browser mocks get the same check.

## Consequences

- A demo tenant changes in one file, and every screen built on a port shows the same names, rolls and modules.
- Screens can be ported before their API exists: the demo adapter serves them, and the API adapter is written when
  the operation ships, without touching components or hooks.
- Each feature adds one port, one API adapter and one demo adapter; the map in `src/api/repositories.ts` lists them.
- The generator builds about 2,800 students on first load in mock mode, in milliseconds. Changes made in a demo vanish
  on reload.
- Accepted risk: the Go seeder may never need identical records. Then only the scenario is shared, which is still the
  point of this decision.

## Alternatives considered

- **Static fixtures** (the prototype's approach): many files to keep consistent by hand, and a second copy for the Go
  seeder. Rejected by the owner.
- **`@faker-js/faker`.** Already a dev dependency of `@cendekia/api-client` for the generated msw examples, but it is
  large, its Indonesian locale is not tuned to school names, and its output changes between versions. A seeded
  generator of thirty lines is enough.
- **A shared package for the scenario now** (TypeScript and Go). One consumer does not justify a package (ADR 0018),
  and the registry would need a new entry.
- **Serving demo data only through msw handlers.** It needs no port, but most screens have no operation to mock yet,
  and a handler cannot keep state that other screens read without the same store behind it.
- **Hooks that check mock mode themselves.** Every hook would branch on the environment, and the choice of data
  source would be spread over the features instead of made once.

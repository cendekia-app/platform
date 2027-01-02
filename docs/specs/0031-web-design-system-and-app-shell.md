# 0031. Web design system and app shell

Status: Approved by Fariz, 2026-12-13
Approval scope: #492, #503, #507 and #508. Dependency approvals and seeder decisions remain open.
Owner: Fariz
Lane: 3
Release: v0.1.0
Epics: EP-73 (#498)
Modules: packages/ui, packages/i18n, apps/frontend/web, tools; apps/backend `cmd/job` (seed only)
Depends on: 0004 (units and the unit switcher), 0005 (permissions behind each action), 0006 (entitlement, feature
flags and the refused-call states), 0007 (the school structure the demo scenario seeds)
Updated: 2026-12-23

## Objective

Every school role gets one consistent, accessible web app: the same tokens, components, page layouts and states on
every screen, a shell that shows only the modules the school pays for and the lens the role needs, and a demo mode
that runs every screen on seeded synthetic data before its API exists. The reviewed prototype
(`frzxw/cendekia-web-preview`) is the visual reference; this spec turns it into tested, reusable code in the monorepo.
Success: each module epic's web stories build their screens from these parts only (no one-off colours, spacing or
tables), and a reviewer can open every screen in demo mode at 1440, 1024, 768, 390 and 320 px in light and dark.

## Evidence and assumptions

- Evidence: the prototype's screens were reviewed and declared stable by Fariz on 2026-12-12.
- Evidence: the prototype's tokens and UI rules are written up as [DESIGN.md](../../DESIGN.md); ST-73.2 adds it to
  this repository, and AC-001 keeps it in step with `packages/ui/src/styles/globals.css`. Use the pinned
  [ST-73.2 candidate](https://github.com/cendekia-app/platform/blob/4be4c35e145d09dd00beafcf666661fec041b4a7/DESIGN.md)
  when reviewing this draft.
- Evidence: the backend serves three operations today (finance two, org one), so most screens have no API yet.
- Assumption: the module epics' specs keep their own web stories (for example 0007 ST-06.14 student list). If wrong:
  this epic grows a story per screen and the module specs lose their web stories.
- Assumption: one scenario file can describe the demo foundations for both the web demo adapter and the Go seeder. If
  wrong: two sources drift and demo screens disagree with seeded staging data.

- Decision: on 2026-12-13 Fariz selected the proposed shell direction for this draft, including the preview's
  layout, a header theme control, a left navigation drawer on mobile, hidden inactive modules in work navigation,
  and separate demo and API acceptance. Fariz confirmed Apple Human Interface Guidelines (HIG) as the requested
  design reference. This draft remains subject to review and approval.
- Design references: [preview DESIGN.md](https://github.com/frzxw/cendekia-web-preview/blob/3b6dd2e19d4ab093669221c5f84429597fdbdd76/DESIGN.md)
  and [PAGES.md](https://github.com/frzxw/cendekia-web-preview/blob/3b6dd2e19d4ab093669221c5f84429597fdbdd76/PAGES.md)
  define the visual source. Apple HIG informs consistent controls, layout adaptation and perceivable states.
  [HIG Layout](https://developer.apple.com/design/human-interface-guidelines/layout) ·
  [HIG Accessibility](https://developer.apple.com/design/human-interface-guidelines/accessibility) ·
  [HIG Navigation and search](https://developer.apple.com/design/human-interface-guidelines/navigation-and-search).

## Non-Goals

- Module screens themselves: each is a web story of its module's epic, built on these parts.
- Entitlement and permission logic: the shell reads `listUnitEntitlements` and `getMyAccess` (0006, 0005); it decides
  nothing on its own.
- The internal console (`apps/frontend/admin`) look; it adopts the tokens later in its own stories.
- Marketing site and print templates.
- A catalogue of locked modules. Work navigation shows the modules available to the current workspace and role.

## Requirements

- FR-001: The web app and `packages/ui` shall take every colour, type size, radius, shadow and duration from the tokens
  in `globals.css`; a component that uses a raw colour or an arbitrary value shall fail lint.
- FR-002: If `DESIGN.md`'s front matter and `globals.css` (or `tokens.ts`) disagree on a token, then the `ui` tests
  shall fail.
- FR-003: When a figure appears on an overview surface (KPI, chart headline, axis), the web app shall format it with
  `formatCompact` or `formatRupiahCompact` from `@cendekia/i18n`.
- FR-004: `packages/ui` shall provide accessible overlay, form and display primitives (dialog, sheet, popover, menu,
  tooltip, toast; field, input, select, combobox, checkbox, radio, switch, date and number inputs; badge, avatar, tabs,
  skeleton, empty state, progress), each keyboard operable with a visible focus ring.
- FR-005: Filter rail, sidebar, page search, dashboard cards and cross-module links by the current workspace's
  entitlements, applicable feature flags, and permissions. Show only available modules in state `active` or
  `read_only` and features permitted in that context. While the context loads, show a skeleton without old
  module entries. On failure, keep entries hidden and offer **Coba lagi** for the current context (0006 UX-001).
- FR-006: A page the person cannot open shows one 404 screen: a route of an inactive module, a page their role has
  no lens on, a feature treated as unreleased, an unknown route, or an unavailable record. The screen does not say
  which. The API keeps its 403 problems according to each operation's contract (0004, 0005, 0006), and the web app
  still refreshes entitlements after `module-not-active` (revised 2026-12-23 at Fariz's direction; it was a 403
  screen). A `read_only` screen shows the banner specified in 0006 UX-002, keeps authorised reads and downloads
  available, and hides write actions. When an action on an open page is refused with 403 `module-not-active` or
  `module-read-only`, show the server's problem title, refresh current entitlements and redraw the navigation (0006
  UX-003).
- FR-007: When a signed-in person has more than one lens for a feature (Kelola, Pantau, Kelas, Pribadi), the shell
  shall show the lens switcher, and a lens that only reads shall render the page without write actions.
- FR-008: When a person may act for the foundation and its units, the shell shall show the workspace scope (yayasan or
  one lembaga) and switch it without a full reload. It clears prior-scope data immediately, ignores stale responses
  and keeps the current route when available in the new unit. Otherwise it opens the new unit's Beranda (0004 UX-002).
  Keep any existing feature drafts and retry state bound to their originating unit. The server remains the authority
  for workspace membership, entitlements and permissions.
- FR-009: The page kit shall provide the page header, bento grid, data table (sort, filter, column visibility, row
  selection, virtual rows past 100 rows, import and export actions) and the loading, empty, error and success states.
- FR-010: When `VITE_API_MOCK=true`, the web app shall serve every feature from a demo adapter that keeps seeded data in
  browser memory, applies real mutations and resets on request; when it is false, no demo module shall be in the
  production bundle.
- FR-011: When the same scenario file and seed are used, the demo generator shall produce the same records every run.
- FR-012: When `pnpm db:seed` runs against a local, development or staging database, the system shall write the scenario's
  foundations, units, school structure and people through each module's use cases.
- FR-013: If `pnpm db:seed` runs with `APP_ENV` set to anything other than `local`, `development` or `staging` (the
  values `kernel/config` accepts, minus `production`), including unset, then the system shall refuse before the first
  write and exit non-zero. The seeder reads the variable itself, so the config default of `local` does not apply.
- FR-014: If the target database's environment marker (the database comment `cendekia.environment=<environment>`, set
  by the database owner when that environment's database is provisioned, never by the seeder, and read from the catalog
  for the current database so that a session-level value cannot stand in for it) is missing or differs from `APP_ENV`,
  then `pnpm db:seed` shall refuse before the first write and exit non-zero.
- FR-015: When `pnpm db:seed` refuses, the system shall name the failed check and its fix: for FR-013, a permitted
  `APP_ENV`; for FR-014 with a marker that differs from `APP_ENV`, pointing the connection and `APP_ENV` at the intended
  database; for FR-014 with no marker, confirming that the connection points at the intended database, then, when
  `APP_ENV=local`, `pnpm db:mark` if the connection targets the Compose `db` service or the owner's `COMMENT ON DATABASE`
  statement (Data) for any other local server, and the provisioning runbook otherwise. No refusal shall suggest marking
  a database whose marker differs.

- FR-016: Keep the preview's rail, sidebar and header hierarchy. Keep desktop navigation visible at 1024 CSS px and
  wider. Below 1024 px, open the modal navigation drawer from the left. Put theme and page search in the header.
  Give the drawer a name and a keyboard-reachable **Tutup menu** control. Move visible focus into the modal and
  cycle Tab and Shift+Tab within it. Escape closes the topmost interactive layer. Dismissing the drawer returns
  focus to its trigger. Following a link moves focus to the destination heading once it is available. When resizing
  to desktop removes the open drawer, focus the corresponding sidebar control or the main heading. When resizing to
  mobile removes the focused sidebar control, focus **Buka menu**. In page search, provide a named clear action and
  keep Escape available to dismiss the dialog and restore focus.
- FR-017: The document shell shall give people a readable recovery action if a required application asset fails
  before the main UI renders. The recovery action shall reload the current page. Once the application renders,
  route and context failures use their appropriate status view and retry action.
- FR-018: Use shared page-kit primitives for system, module and feature layouts. Order system cards by the active
  role's tasks, module cards by summary, workspace and period before workflow, and feature content by the main task
  and its required context. Filter by authorised context before arranging cards. Preserve the resulting source order
  in the DOM, visual layout and keyboard sequence at every width. When the next card does not fit, close the row and
  expand the cards already there. A lone card takes the row, and cards stack as space narrows. If a focused card is
  removed, move focus to the next authorised control in order, or to the section heading if none follows.
  Distinguish loading, an empty period, no filter matches, completed work, failure and denied access. Provide the
  next valid action when applicable. Space at the end of a short page can remain open.

## Business Rules

- BR-001: Demo and seed data are synthetic: generated names, national identifiers that fail their real check digit or
  use a reserved range, and no data copied from a school.
- BR-002: Demo money is integer rupiah; the demo adapter records corrections as reversing entries and never edits or
  deletes a ledger line.
- BR-003: A feature reads and writes only through its repository port; only the composition root chooses the demo or
  the API adapter.
- BR-004: Relational invariants hold in every generated scenario: every student belongs to exactly one class group per
  school year, every class group to one unit, every balance equals the sum of its ledger lines.

## Quality Requirements

- NFR-001: Full pages and complete processes shall meet the applicable Level A and AA criteria of
  [WCAG 2.2](https://www.w3.org/TR/WCAG22/#conformance-reqs). In both themes verify at least 4.5:1 for ordinary text
  and 3:1 for WCAG large text and applicable non-text contrast, including focus indicators as applicable.
  For each tested route or process, record criterion, context, result, evidence and reason where it does not apply.
  Record AAA coverage separately. Automated scans and Lighthouse supplement keyboard, screen-reader and visual checks.
- NFR-002: Initial JavaScript of the shell route: threshold: unset (open question 1).
- NFR-003: Lighthouse accessibility score 100 on the shell and page-kit demo routes (set by: Fariz, DESIGN.md
  definition of done).
- NFR-004: Every screen renders without horizontal scroll at 1440, 1024, 768, 390 and 320 px (set by: Fariz,
  2026-12-12).

## User Experience

- UX-001: Light and dark themes for every surface; no black text in dark mode.
- UX-002: Copy is plain Indonesian, follows the UX writing guide and never says "pilot" (use "uji coba").
- UX-003: Loading shows skeletons in the final layout; empty states say what is missing and offer one action; errors
  keep the person's input and offer a retry.
- UX-004: The status screen uses the preview's decorative dot pattern, a large code in place of an icon, a title,
  one sentence and at most two actions. Keep the visual and keyboard order of those actions consistent.
- UX-005: Every icon is from Phosphor. The UI excludes emoji, 3D icons and piggy-bank icons. Use a label or another
  perceivable cue for information communicated by colour.
  Mark decorative visual patterns so they stay out of the accessibility tree.
- UX-006: Keep predictable navigation, clear labels, content hierarchy and spacing across device widths. Support
  larger text, an equivalent keyboard path and reduced motion. Apply these web-relevant Apple HIG principles
  through existing web controls and Cendekia's shared tokens.

## Contract

None. This spec adds no API operations. Screens call each module's operations through `@cendekia/api-client`; the
demo adapter implements the same repository ports as the API adapter.

## Data

No new tables. The seeder writes existing tables only through module use cases, in two phases. First it creates the
scenario's foundations, institutions and units through the organisation module's console use cases (spec 0004 FR-001
to FR-003) inside `db.InConsoleBatch` on the console pool, because `cendekia_app` has no `INSERT` grant on those tables.
Then it writes each unit's school structure and people inside `db.InTenantBatch`, one unit at a time. Both phases are
idempotent: a second run with the same scenario changes nothing.

The seeder is a system actor, never a user session (spec 0005): `cmd/job` gives it actor kind `system` and subject
`seeder`, and grants it the console scope in that process only after FR-013 and FR-014 pass. It holds no account,
membership or `console_staff` role, and the HTTP authorizer never sees it. Spec 0009 records each of its console and
tenant writes with actor kind `system` and subject `seeder`, so AC-014 starts from an empty database with no staff
account.

The environment marker of FR-014 is the database comment, not a row: `COMMENT ON DATABASE cendekia IS
'cendekia.environment=local'` (or `development`, `staging`), run as the database owner. `cendekia_app` does not own the
database, so it can read the marker but not change it. A custom database setting is not used because only a superuser,
which a Neon owner is not, may set one. The seeder reads the comment with `shobj_description`, so a connection option
cannot override it. ST-73.9 adds `pnpm db:mark`, which runs that `COMMENT ON DATABASE` statement against the local
`db` service; it is idempotent, so an existing `db-data` volume is marked without losing data. `pnpm db:up` and
`pnpm db:reset` run it once the service is healthy, the `compose.yaml` header names it for anyone who starts the
database with `docker compose` directly, and the seeder names it when an unmarked database is the Compose `db` service (FR-015). It also
adds the statement for the development and staging databases to the provisioning runbook. The production
database is never marked, so the seeder can never pass FR-014 there.

## Behaviour

```mermaid
flowchart LR
  scenario[scenario file] --> gen[deterministic generator]
  gen --> demo[web demo adapter, VITE_API_MOCK=true]
  scenario --> seeder[Go seeder, pnpm db:seed]
  seeder --> db[(development or staging database)]
  hooks[feature hooks] --> port[repository port]
  port --> demo
  port --> api[API adapter, @cendekia/api-client]
```

## Threat model

Assets: the production database, children's records in it, and the correctness of what a role sees.

| Abuse or failure                                                | Control                                                                                                                                                           |
| --------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Seeder pointed at production writes synthetic people among real | FR-013 allow-lists `local`, `development` and `staging`; FR-014 checks the database's own environment marker; both before the first write; AC-015, AC-018, AC-019 |
| Demo adapter or scenario shipped in a production bundle         | Dynamic import behind `VITE_API_MOCK=true`; AC-012 inspects production chunks                                                                                     |
| Demo data mistaken for a real child                             | BR-001: generated names and identifiers that fail their real check digit                                                                                          |
| Shell shows a module or action the unit or role may not use     | Navigation and actions derive only from `listUnitEntitlements` and `getMyAccess`; the API still refuses (0005, 0006); AC-006–AC-008                               |
| A refused call reveals another unit's record                    | The web app shows 404 for another unit's record, never 403 (FR-006)                                                                                               |
| Demo ledger diverges from ledger rules                          | BR-002 append-only demo ledger; AC-011, AC-017                                                                                                                    |

## Acceptance Criteria

### AC-001: C12 usability: tokens match DESIGN.md

Covers: FR-001, FR-002
Given token values shared by `DESIGN.md`, `globals.css` and `tokens.ts`, when a colour, radius, type size or duration
changes in only one source that declares it, then `pnpm nx run ui:test` fails and identifies the inconsistent token.

### AC-002: C12 usability: no raw values

Covers: FR-001
Given a component with a hex colour or an arbitrary Tailwind value, when lint runs, then it fails naming the file.

### AC-003: C12 usability: contrast

Covers: NFR-001, UX-001
Given every foreground and background token pair used for text, when the contrast test runs in both themes, then each
pair meets its WCAG 2.2 AA ratio. For controls rendered over gradients or blended surfaces, verify minimum contrast
through the actual text region, including normal, hover, keyboard focus, pressed and selected states where applicable.
Verify visual cues and focus against the adjacent surfaces. Include a failing fixture that detects an insufficient ratio.

### AC-004: C1 happy path: compact figures

Covers: FR-003
Given 186.900.000 and −240.000 rupiah, when formatted compactly, then they read "Rp 186,9 jt" and "−Rp 240 rb" with a
non-breaking space.

### AC-005: C12 usability: primitives by keyboard

Covers: FR-004
Given each overlay, form and display primitive, when operated with the keyboard only, then focus is visible and
follows a meaningful order. For a modal, focus enters and remains in the modal while it is open, Escape closes it
where applicable, and focus returns to the trigger or a meaningful fallback. A configured axe scan reports no
violation in the tested states. Manual checks verify focus and operation independently.

### AC-006: C9 entitlement: inactive module hidden

Covers: FR-005
Given a unit with `finance` not active, when loading, direct navigation, refresh or retry runs, then finance is absent
from the rail, sidebar and page search, with no finance card or cross-module shortcut. No prior-context module item
appears while loading or after an error. Check **Coba lagi** on the failed load. In an active module, repeat with an
unavailable feature flag and with a role without access to the feature. Other authorised cards retain their order.

### AC-007: C9 entitlement: deep link to an inactive module

Covers: FR-006
Given a unit with `finance` not active, when a person opens a known finance route, then the 404 screen shows and
navigation has no finance entry. Given an authorised reader in a read-only module,
every module page shows the 0006 UX-002 banner and offers authorised reads and downloads while hiding create,
edit and approve actions. In API mode, verify authorised GET/HEAD succeeds and a write receives 403
`module-read-only`. On each module refusal of an action, assert that the problem title appears, entitlements
refresh and navigation updates. Separately test the 404 screen for a refused role, an unknown route and an
unavailable record.

### AC-008: C3 permission: read-only lens

Covers: FR-007
Given a person whose only lens for a feature is Pantau, when the page renders, then it shows no write action.
Given multiple allowed lenses, verify that a switch changes available actions according to the selected lens and
that a direct link requesting an unauthorised lens does not make its actions available.

### AC-009: C1 happy path: workspace scope

Covers: FR-008
Given a foundation administrator, when they switch from yayasan to one lembaga, then the page loads data for
the new scope without a full reload, removes prior-scope content and ignores a late response from the old scope.
Keep the route when the new unit supports it. Otherwise show the new unit's Beranda. Repeat from unit A to B,
including a late A response and any existing draft or retry state. In API mode, verify that the server refuses a
request to a second unit from a synthetic account with membership in just the first unit, and returns no data from
the other unit.

### AC-010: C12 usability: data table

Covers: FR-009
Given 5.000 rows, when the table scrolls, sorts and filters, then fewer than 100 row elements are in the DOM and the
keyboard reaches every control.

### AC-011: C1 happy path: demo mode mutations

Covers: FR-010, BR-002, BR-003
Given demo mode, when a person records a deposit and then corrects it, then the list shows the deposit and a reversing
entry, the balance equals the sum of its lines, and reset restores the seeded state.

### AC-017: C6 money: demo ledger lines cannot change

Covers: BR-002
Given demo mode with a recorded deposit, when the demo adapter is asked to edit or delete that ledger line, then it
refuses and the original line and the balance stay unchanged.

### AC-012: C12 usability: demo code not shipped

Covers: FR-010
Given a production build without `VITE_API_MOCK=true`, when its chunks are inspected, then none contains the demo adapter or the scenario.

### AC-013: C1 happy path: deterministic scenario

Covers: FR-011, BR-001, BR-004
Given the scenario and seed, when the generator runs twice, then both outputs are equal, every invariant of BR-004
holds, and every generated national identifier fails the real check.

### AC-014: C1 happy path: seed a local database

Covers: FR-012
Given `APP_ENV=local` and an empty, marked local database, when `pnpm db:seed` runs twice, then the scenario's units and people exist once.

### AC-015: C2 validation: seeder refuses production

Covers: FR-013
Given `APP_ENV=production`, when `pnpm db:seed` runs, then it exits non-zero and writes nothing.

### AC-018: C2 validation: seeder refuses an unset environment

Covers: FR-013
Given `APP_ENV` unset and any `DATABASE_URL`, when `pnpm db:seed` runs, then it exits non-zero before connecting
to write and writes nothing.

### AC-019: C2 validation: seeder refuses a mismatched database

Covers: FR-014, FR-015
Given `APP_ENV=local` and a database whose environment marker is `production` or missing, including when the
connection sets the session value `cendekia.environment=local`, when `pnpm db:seed` runs, then it exits non-zero,
writes nothing and names the fix (FR-015): for `production`, pointing the connection and `APP_ENV` at the intended
database, never marking it; for a missing marker, confirming the connection, then `pnpm db:mark` when the connection
targets the Compose `db` service, or the owner's `COMMENT ON DATABASE` statement for any other local server.

### AC-016: C12 usability: responsive screens

Covers: NFR-004, UX-001
Given each shell and page-kit demo route, when rendered at 1440, 1024, 768, 390 and 320 px in both themes, then no
page scrolls horizontally.

### AC-020: C12 usability: mobile navigation and theme

Covers: FR-016, NFR-001, UX-006
Given the same authorised navigation, compare the preview and candidate at 320, 390, 767, 768, 1023, 1024 and 1440
CSS px in both themes. Below 1024 px assert a left drawer, named close control, visible focus inside, and Tab and
Shift+Tab cycling. Escape closes the topmost layer and restores focus when dismissing a dialog. Verify a route
selection focuses its heading, resizing across 1023/1024 moves focus to the relevant control or heading, and page
search has a separate clear action. Theme remains in the header. Verify the reduced-motion preference and the
visible desktop sidebar at 1024 px and above. Compare the status screen and action order on equivalent routes.

### AC-021: C10 weak network: initial load and route recovery

Covers: FR-017, UX-003
Given a cold load, when a required startup asset is unavailable, then the page offers a readable retry reachable
by keyboard before the app renders. When the asset becomes available, retry opens the same URL. Test an asset
failure after startup and a context-loading failure separately. Verify the 500 recovery action for the route
failure, retry of the current context for the context failure, and no stale recovery message on a normal load.

### AC-022: C12 usability: bento adapting to available cards

Covers: FR-005, FR-009, FR-018, NFR-004, UX-006
Given system, module and feature examples with authorised tiles, when the viewport narrows or an unauthorised tile
is removed, then remaining cards fill the useful space while preserving their declared source order in the DOM,
visual layout and Tab sequence. With cards A, B and C in that order and widths of 8, 8 and 4 in a 12-column layout,
the result is A on the first row and B/C on the second. Repeat with A or B removed, one card, and zero cards,
in both themes and with enlarged text. If a focused card is removed, verify the fallback focus. With no cards,
verify a suitable empty or access state. In a class-review list, distinguish completed work from a period with
no records. Provide **Tampilkan semua** when a filter hides completed items, announce the result, and keep focus
on the filter.

### AC-023: C12 usability: accessibility evidence in demo and API mode

Covers: FR-008, NFR-001, NFR-003, NFR-004, UX-006
For each pinned candidate and mode, all applicable WCAG 2.2 Level A and AA criteria must pass for the full pages
and complete processes in scope. Record results and evidence by role, unit, route, and state. A failed or untested
applicable criterion holds acceptance. Record reasons where criteria do not apply and track Level AAA separately.
On the demo routes, verify Lighthouse accessibility 100 per NFR-003. In each applicable mode, verify keyboard,
screen reader, 200% text resize, reflow at a width equivalent to 320 CSS px, visible and unobscured focus, target
size and status announcements. API acceptance requires a separate run through the applicable complete processes
on synthetic accounts with server evidence for workspace membership, flags, entitlements, authorised reads and
downloads, refusal of writes, isolation, and recovery (AC-006–009 and AC-021).

## Stories

The issues this spec becomes, in build order. There is no contract story because the spec adds no operation.

| Story    | Title                                                                          | Delivers                                                       | Depends on        | Size |
| -------- | ------------------------------------------------------------------------------ | -------------------------------------------------------------- | ----------------- | ---- |
| ST-73.1  | Docs: spec 0031 and its roadmap entry                                          | Spec                                                           | —                 | S    |
| ST-73.2  | Packages: design tokens and DESIGN.md from the stable prototype                | AC-001                                                         | —                 | M    |
| ST-73.3  | Packages: compact Indonesian number and rupiah formatting                      | AC-004                                                         | —                 | S    |
| ST-73.4  | Packages: overlay primitives                                                   | AC-005 (overlays)                                              | ST-73.2           | M    |
| ST-73.5  | Packages: form primitives                                                      | AC-005 (forms)                                                 | ST-73.4           | M    |
| ST-73.6  | Packages: display primitives                                                   | AC-005 (display)                                               | ST-73.4           | M    |
| ST-73.7  | Tools: UI lint contract (raw values, accessibility, shadcn rules)              | AC-002, AC-003                                                 | ST-73.2           | M    |
| ST-73.8  | Web: demo scenario, deterministic generator and repository port                | AC-011, AC-012, AC-013, AC-017                                 | —                 | L    |
| ST-73.9  | Backend: `pnpm db:seed` from the demo scenario                                 | AC-014, AC-015, AC-018, AC-019                                 | ST-73.8           | M    |
| ST-73.10 | Web: module catalogue, feature flags and lenses                                | AC-006, AC-008                                                 | ST-73.8           | M    |
| ST-73.11 | Web: app shell (rail, sidebar, header, workspace scope, status screens)        | AC-007, AC-009, AC-016 (shell), AC-020, AC-021, AC-023 (shell) | ST-73.6, ST-73.10 | L    |
| ST-73.12 | Web: page kit (page header, bento grid, data table, states, import and export) | AC-010, AC-016 (page kit), AC-022, AC-023 (page kit)           | ST-73.5, ST-73.11 | L    |
| ST-73.13 | Web: chart kit                                                                 | UX-001 (charts)                                                | ST-73.12          | M    |

| Issue                                                                  | Acceptance evidence to carry into the issue and PR                                                                                                                                                                   |
| ---------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [#492](https://github.com/cendekia-app/platform/issues/492) / ST-73.2  | AC-001, including independent type-size and duration changes in `DESIGN.md`. Use the pinned #494 design candidate for comparison.                                                                                    |
| [#503](https://github.com/cendekia-app/platform/issues/503) / ST-73.7  | AC-002 and AC-003, with rendered contrast by theme and interaction state.                                                                                                                                            |
| [#507](https://github.com/cendekia-app/platform/issues/507) / ST-73.11 | AC-007, AC-009, AC-016 shell, AC-020, AC-021 and AC-023 shell. Use [#506](https://github.com/cendekia-app/platform/issues/506) for AC-006 and AC-008. Confirm AC-005 for the shared controls exercised by the shell. |
| [#508](https://github.com/cendekia-app/platform/issues/508) / ST-73.12 | AC-010, AC-016 page kit, AC-022 and AC-023 page kit.                                                                                                                                                                 |

## Rollout

- No flag: the parts have no behaviour of their own until a module screen uses them; the shell replaces the current
  frame in one story and is reverted by redeploying the previous image.
- Demo mode exists only in builds with `VITE_API_MOCK=true` (local work and review previews).
- The seeder runs in local, development and staging only (FR-013).

## Open Questions

- [NON-BLOCKING] 0. Marking the development and staging databases is an infra step and needs Fariz's approval.
  Default assumed: a runbook statement run once by the database owner; until then the seeder refuses those
  databases, which fails safe.
- [NON-BLOCKING] 1. Initial JavaScript budget for the shell route. Default assumed: 200 KB gzipped, measured in CI
  from ST-73.11.
- [NON-BLOCKING] 2. New dependencies for ST-73.7, ST-73.12 and ST-73.13 (ESLint with jsx-a11y and the shadcn rules,
  TanStack Table and Virtual, Recharts) need Fariz's approval. Default assumed: those three stories wait for it.
- [NON-BLOCKING] 3. The three contrast pairs listed in DESIGN.md "Contrast to fix". Default assumed: fixed in ST-73.7
  with the contrast test.
- [NON-BLOCKING] 4. Rupiah with or without a space after "Rp" (`formatRupiah` writes none, DESIGN.md writes one).
  Default assumed: with a non-breaking space everywhere, changed in `@cendekia/i18n` in ST-73.3.
- [NON-BLOCKING] 6. May the seeder's system actor hold the console scope without the `console_staff` check that spec
  0006 puts in the HTTP authorizer? Default assumed: yes, in `cmd/job` only and only after FR-013 and FR-014 pass.

## Changes

- 2026-12-13: record Fariz's shell direction and Apple HIG reference. Propose bento layout, focus and recovery
  criteria, contrast coverage on rendered controls and evidence for complete demo and API processes.
- 2026-12-13: clarify the entitlement and unit fallback cases, enforce source order in bento, make keyboard and
  recovery outcomes explicit, require all applicable A/AA criteria to pass, and map new evidence to existing issues.
- 2026-12-12: first draft.
- 2026-12-12: Lane 3 with a threat model (every v0.1.0 spec is Lane 3); FR-013 allow-lists environments; AC-017 and
  AC-018 added; AC-012 scoped to builds without demo mode.
- 2026-12-12: FR-014 and AC-019: the seeder also checks the target database's environment marker.
- 2026-12-12: the FR-014 marker is the database setting `cendekia.environment`, set by the owner at provisioning (local
  init script, staging runbook); no new table.
- 2026-12-12: FR-014 reads the marker from `pg_db_role_setting`, not the session; `pnpm db:up` marks existing local
  databases without a reset; AC-019 adds the session-override case.
- 2026-12-12: `pnpm db:mark` marks the local database on every start path, including direct `docker compose`.
- 2026-12-12: FR-013 allows `local` (the backend's local environment); FR-015 names the fix for each refusal.
- 2026-12-12: the seeder creates foundations, institutions and units on the console pool before unit-scoped writes;
  FR-015 never suggests marking a database whose marker differs.
- 2026-12-12: the seeder runs as the audited system actor `seeder`; FR-015 offers `pnpm db:mark` only for the Compose
  database.
- 2027-01-02: the FR-014 marker is the database comment, not a custom setting: Neon refused `ALTER DATABASE ... SET` for
  the owner, which is not a superuser (PR #1041).

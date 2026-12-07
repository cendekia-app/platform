# 0006. Entitlement and feature flags

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.1.0
Epics: EP-05
Modules: entitlement, kernel/flag, kernel/app, kernel/tenancy, apps/frontend/web, apps/frontend/admin
Depends on: 0002 (console and kernel, nightly steps), 0004 (org: foundations and units), 0005 (roles and the permission check)
Integrates with: 0007 (people: the active-student count, v0.3.0), 0009 (audit), 0012 (consumes `entitlement.module_activated`), 0018 (metering and billing, v0.3.0)
Updated: 2026-12-07

## Summary for approval

- **Decides:** Cendekia staff switch modules on and off per unit from the console, under a foundation agreement with
  start and end dates. A module's state on a school day (`active`, `read_only` after it ends, `not_active` otherwise)
  is computed from the dates at request time, with the day changing at 00:00 WIB. The API refuses every operation of a
  module the unit lacks (`module-not-active`), a lapsed module keeps reads and refuses writes (`module-read-only`),
  and the web app never shows a module the unit lacks. `core` covers org, people, roster and importer; platform
  modules are never checked. Every feature flag change, even by SQL, has a history row with actor and reason.
- **Leaves to later releases:** the student quota check and its metering (Student quota and metering section,
  `getStudentQuota`, `listQuotaChecks`, ST-05.5: v0.3.0, not part of Pilot approval; the agreement records its quota
  in the Pilot but nothing enforces it); prices, invoices and monthly counts (0018, v0.3.0); self-serve activation
  (0017, v0.3.0); reminders before an activation ends; the entitlement contracts listed under Later-release module
  contracts.
- **Assumed defaults a reviewer may strike:** OQ-1 no grace period after an end date; OQ-2 a student in two units
  counts once (v0.3.0); OQ-3 a 30-day warning comes with billing in v0.3.0; OQ-4 an advisory lock, not a database
  extension, prevents overlapping activations.
- **Risks:** a console mistake switches a school off (audited, reversible by a new activation, reads never stop); a
  missed nightly notice step delays the activation notice but never access (BR-008).
- **Release split:** every story is v0.1.0 except ST-05.8 (console flag screens, v0.2.x: until then console staff change flags by a reviewed SQL script, which the history trigger records, FR-018) and ST-05.5 (quota, v0.3.0).

## Objective

Cendekia staff switch paid modules on for each unit under a foundation agreement that has a start date, an end date
and a student quota for the whole foundation. The API refuses every operation of a module the unit does not have,
the web app never shows it, and a lapsed module stays readable while refusing writes. Every feature flag change is
recorded with who, when, why and old → new. Success for the Pilot: one agreement (quota 1,000 students, `core` and
`finance` for the TK, MI and MTs, one unit first) is created and activated from the console with no database access,
the date-boundary tests pass at 00:00 WIB, and every flag change after ST-05.3 ships has a history row.

## Evidence and assumptions

- Evidence: 0002/R14 asks for entitlement per foundation with active modules and a student quota; the Pilot has Core
  and Savings for up to 1,000 students across the foundation (PRD, The Pilot).
- Evidence: 0001 Design separates three configuration layers (entitlement by Cendekia, policy by the school, feature
  flags by developers), all audited; "`kernel/flag` today has no history or actor; that is added before it is used for
  anything school-facing".
- Evidence: ADR 0019 makes a module's manifest name its entitlement key; the PRD sells platform and core data free
  with any module and says "a lapsed module turns read-only and stays exportable".
- Evidence: today `modules/entitlement` is a manifest only. `flag.feature_flags` has `key`, `unit_id`, `enabled`,
  `updated_at`, no actor, no history and no row-level security; the application may only `SELECT` it and staff change
  flags with SQL (`kernel/flag/migrations/0001_init.sql`, ADR 0013).
- Evidence: the Pilot starts with one unit and adds the others after a clean week (ROADMAP ST-19.3), so activations
  are per unit and may start on different days.
- Assumption: the quota counts distinct active students across every unit of the foundation, and `people` (spec 0007)
  owns that count. If wrong: the quota check takes a per-unit count instead; the contract signature stays.
- Assumption: no grace period after an end date. If wrong: add `graceDays` to the agreement; the state rule in FR-007
  gains one term.
- Assumption: the kernel enforces each operation's permission with an authorizer that `access` provides (spec 0005),
  the way it resolves the scope today, so platform modules do not list `access` in `Requires`. If wrong: the
  entitlement guard below still works; only the permission wiring changes.

## Non-Goals

- Prices, invoices, monthly active-student counts for billing and the semester invoice: spec 0018 (v0.3.0).
- Self-serve activation and the module picker: spec 0017 (v0.3.0).
- Packs priced per employee, outlet or rider: their own specs.
- Percentage rollouts, experiments and per-user flags (ADR 0013 rules them out).
- A school's own rules (collection channels, limits): settings, spec 0010. A flag never carries policy.
- Export of a lapsed unit's data: spec 0021 (v0.3.0). This spec only guarantees that reads keep working.
- What the regional ban check records: spec 0001 (EP-18, ST-18.2). This spec provides the activation guard it plugs into.
- Console sign-in, the `console_staff` role and the tenant list: specs 0002, 0003 and 0005.
- Reminders before an activation ends: a later story (v0.3.0, with billing).

## Requirements

### Agreements and activations

- FR-001: When console staff create an agreement, the system shall store its foundation, reference, student quota, start date and end date at version 1 and return it. (was 0002/R14)
- FR-002: When console staff activate a module for a unit, the system shall record the activation, with its dates inside the agreement's dates and the unit in the agreement's foundation, and return it with its state. (ST-05.1)
- FR-003: If an activation is invalid, then the system shall refuse it with 422 and record nothing: a unit outside the agreement's foundation (`unit-not-in-foundation`), a key not in the module catalogue (`unknown-module`), dates outside the agreement (`dates-outside-agreement`), an end before the start (`invalid-date-range`), or an overlap with another activation of the same module and unit (`activation-overlap`).
- FR-004: If a paid activation covers a day without `core`, then the system shall refuse it with 422 `core-required`.
- FR-005: Before recording an activation, the system shall run every activation guard registered for that module, and
  if regional clearance (0001), production deployment clearance (0002) or another applicable guard refuses, then the system shall refuse the activation with 409 `activation-precondition-failed` carrying
  the guard's reason code and record nothing (finance registers the regional check, 0001 ST-18.2).
- FR-006: When console staff change an agreement or activation with `If-Match`, the system shall apply the change and add 1 to the version, and shall refuse a change to a start date that is today or earlier (422 `start-date-passed`) and an end date before yesterday in Asia/Jakarta (422 `end-date-in-past`).
- FR-007: If two agreements of one foundation would overlap, then the system shall refuse the change with 422 `agreement-overlap`.

### State and enforcement

- FR-008: The system shall derive a module's state for a unit on a school day D (Asia/Jakarta) as `active` when an
  activation of that module and unit has `startsOn ≤ D ≤ endsOn`, `read_only` when none covers D and at least one
  ended before D, and `not_active` otherwise. (ST-05.1 C1, C9)
- FR-009: When a request reaches a tenant operation of a module of kind daily, pack or foundation, the system shall
  check the module's state for the request's unit before the handler runs, and shall refuse `not_active` with 403
  `module-not-active` for every method, refuse `read_only` with 403 `module-read-only` for every method other than
  GET and HEAD, and pass `active`. An operation its owning spec declares a preparation operation also passes
  `not_active` when an activation of that module and unit is recorded with `startsOn` in the future, so a unit can
  prepare before its go-live day (0012 custody accounts, 0016 opening balances).
- FR-010: The system shall check foundation-kind modules (`org`, `people`, `roster`, `importer`) against the key
  `core`, and shall never check platform-kind modules, so sign-in, audit, privacy, settings, documents and
  notifications keep working whatever the unit's entitlement.
- FR-011: When a foundation-wide operation (`X-Foundation-ID`) of a checked module runs, the system shall return rows
  only from units whose state for that module is `active` or `read_only`.
- FR-012: When the web app asks for the unit's entitlements, the system shall return every module in the catalogue
  with its state today and the dates of its current activation, else its next one, else its last one. (ST-05.2)

### Student quota and metering (Release v0.3.0, not part of Pilot approval)

In the Pilot the agreement records its student quota and the console shows it, but no admission is checked against
it. FR-013 to FR-015, BR-007, UX-004, `getStudentQuota`, `listQuotaChecks`, AC-013, AC-014 and ST-05.5 ship in
v0.3.0 with metering and billing (0018).

- FR-013: When `people` admits students (create, reactivate, transfer in, import), the system shall refuse with `ErrQuotaExceeded` if the foundation's active count plus the number added exceeds the quota of the agreement covering today, and shall record every check with its result. (ST-05.1 C6; was 0002/R14)
- FR-014: If the unit's `core` state is not `active` when `people` asks to admit students, then the system shall
  refuse with `ErrModuleNotActive` or `ErrModuleReadOnly` matching the state.
- FR-015: When a unit member asks for the student quota, the system shall return the quota of the agreement covering
  today and the most recent active count the unit's quota checks recorded, with its time.

### Notices and audit

- FR-016: When an activation is created, the system shall publish `entitlement.activation_scheduled` in the same
  transaction. When an activation's start date arrives, the system shall publish `entitlement.module_activated` once; when
  the day after its end date arrives and no other activation of the same module and unit covers that day, the system
  shall publish `entitlement.module_lapsed` once.
- FR-017: When an agreement or activation is created or changed, the system shall record an audit entry in the same
  transaction with the console staff member as actor, the permission as action, the target and old → new values;
  activation entries go to the unit's chain and agreement entries to the platform chain. (ST-05.1 C7; was 0001/R13)

### Feature flags

- FR-018: When a flag value changes by any path, including direct SQL, the system shall record a history row with key, unit, old value, new value, actor and reason in the same transaction. (ST-05.3; 0001 Design)
- FR-019: When a console staff member sets, changes or removes a flag value, the system shall require a reason of 3 to
  500 characters, apply the change, and record an audit entry in the unit's chain for a unit override or the platform
  chain for a global value.
- FR-020: If a flag value names a key that no module declares in the flag catalogue, then the system shall refuse it
  with 422 `unknown-flag`; if a value for the same key and unit already exists, then the system shall refuse it with
  409 `flag-value-exists`.
- FR-021: When a console staff member asks for flag history, the system shall return the changes newest first,
  filtered by key and unit when given.
- FR-022: When the web app asks for the unit's flags, the system shall return the effective value (unit override, else
  global value, else declared default) of every flag declared for client use.

### User experience

- UX-001: The web app renders its navigation only after the unit's entitlements load. While loading it shows a
  skeleton with no module items; it shows items of `active` and `read_only` modules; it never renders a `not_active`
  module, not even for one frame. On a failed load it shows "Menu belum bisa dimuat. Periksa koneksi lalu coba lagi."
  with a "Coba lagi" button and no module items. (ST-05.2 C9)
- UX-002: Every screen of a `read_only` module shows the banner "Masa aktif modul ini sudah berakhir. Data tetap bisa
  dilihat dan diunduh. Hubungi tim Cendekia untuk memperpanjang." and hides its create, edit and approve actions.
- UX-003: When any operation returns 403 `module-not-active` or `module-read-only`, the web app shows the problem's
  title, refetches the entitlements and redraws the navigation.
- UX-004: (Release v0.3.0) When an admission is refused for the quota, the form shows "Kuota siswa yayasan sudah penuh (1.000 siswa).
  Hubungi tim Cendekia untuk menambah kuota." with the quota from the problem, and keeps the entered data.
- UX-005: The console shows each agreement with its quota (and, from v0.3.0, the latest recorded count and its time), and each
  activation per unit and module with its state; a version conflict shows "Data ini baru saja diubah orang lain. Muat
  ulang untuk melihat versi terbaru." and reloads.
- UX-006: The console flag screen lists every declared flag with its default, global value and unit overrides; set,
  change and remove need a reason; each flag links to its history.

## Business Rules

- BR-001: The entitlement key `core` covers every foundation-kind module, including `people` and `roster`. Daily and pack modules use their manifest names. Platform-kind
  modules have no key (ADR 0019). A unit with any paid module also has `core` on the same days.
- BR-002: At most one activation of a module covers a given unit on a given day, and at most one agreement covers a
  given foundation on a given day.
- BR-003: Agreements and activations are never deleted. Flag history rows and quota-check rows are append-only: the
  application role has `SELECT` and `INSERT` on them, nothing more.
- BR-004: Entitlement never deletes or hides data from reads. A lapsed module stops writes only.
- BR-005: Only `console_staff` creates or changes agreements, activations and flag values. No school role can.
- BR-006: A flag gates the rollout of an unfinished flow only. Its key has the form module.flow, and its declaration
  names the flow and the release in which the flag is removed.
- BR-007: (Release v0.3.0) The quota belongs to the agreement (the foundation), never to one unit.
- BR-008: State is computed from the activation dates at request time, never from a job's output, so a missed or late
  job cannot lengthen or shorten access.

## Quality Requirements

- NFR-001: A console change to an activation or flag is enforced by every API instance within 60 seconds (set by: this
  spec, matching the one-minute scope cache in ADR 0006).
- NFR-002: The entitlement guard reads the database at most once per unit per 60 seconds per API instance; between
  reads it serves from an in-process cache of activation dates (set by: this spec).
- NFR-003: State changes at 00:00 Asia/Jakarta: a module whose `endsOn` is D refuses writes from 00:00:00 WIB on D+1
  and accepts them until 23:59:59 WIB on D (set by: conventions, school day in Asia/Jakarta).

## Contract

Written to [the conventions](conventions.md#how-a-spec-writes-its-contract). Base path `/api/v1/entitlement`. Tenant
operations take `X-Unit-ID`; console operations live under `/console/...`, need the `console_staff` role, take no unit
header and run in the console scope and dedicated pool owned by 0002/ST-10.8 (see Data).

### Operations (`entitlement`, tenant)

| Operation              | Method and path      | Permission                   | Idempotency | Success | Errors (codes) | Covers                 |
| ---------------------- | -------------------- | ---------------------------- | ----------- | ------- | -------------- | ---------------------- |
| `listUnitEntitlements` | `GET /entitlements`  | `entitlement.module.read`    | —           | 200     | —              | FR-008, FR-012, UX-001 |
| `getStudentQuota`      | `GET /student-quota` | `entitlement.quota.read`     | —           | 200     | `no-agreement` | FR-015                 |
| `listUnitFlags`        | `GET /flags`         | `entitlement.unit_flag.read` | —           | 200     | —              | FR-022                 |

`getStudentQuota` is Release v0.3.0 (Student quota and metering). Every school role (operator, treasurer, teller,
homeroom teacher, principal, foundation board) holds the three read permissions: the web app needs them to draw the menu. `listUnitEntitlements` orders by `module` (unique per response) and pages with default 100, maximum 200 (the catalogue holds 34 keys).
`listUnitFlags` orders by `key`, default 100, maximum 200.

### Operations (`entitlement`, console)

| Operation                | Method and path                                      | Permission                      | Idempotency | Success | Errors (codes)                                                                                                                                                       | Covers                        |
| ------------------------ | ---------------------------------------------------- | ------------------------------- | ----------- | ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------- |
| `listModuleCatalogue`    | `GET /console/modules`                               | `entitlement.agreement.read`    | —           | 200     | —                                                                                                                                                                    | FR-003, BR-001                |
| `listAgreements`         | `GET /console/agreements`                            | `entitlement.agreement.read`    | —           | 200     | —                                                                                                                                                                    | FR-001, UX-005                |
| `createAgreement`        | `POST /console/agreements`                           | `entitlement.agreement.create`  | key         | 201     | `invalid-date-range`, `agreement-overlap`, `foundation-not-found`                                                                                                    | FR-001, FR-007, FR-017        |
| `getAgreement`           | `GET /console/agreements/{agreementId}`              | `entitlement.agreement.read`    | —           | 200     | —                                                                                                                                                                    | FR-001, UX-005                |
| `updateAgreement`        | `PATCH /console/agreements/{agreementId}`            | `entitlement.agreement.update`  | If-Match    | 200     | `invalid-date-range`, `end-date-in-past`, `start-date-passed`, `agreement-overlap`, `activation-outside-agreement`                                                   | FR-006, FR-007, FR-017        |
| `listActivations`        | `GET /console/agreements/{agreementId}/activations`  | `entitlement.activation.read`   | —           | 200     | —                                                                                                                                                                    | FR-002, FR-008, UX-005        |
| `createActivation`       | `POST /console/agreements/{agreementId}/activations` | `entitlement.activation.create` | key         | 201     | `unit-not-in-foundation`, `unknown-module`, `invalid-date-range`, `dates-outside-agreement`, `activation-overlap`, `core-required`, `activation-precondition-failed` | FR-002–FR-005, FR-017, BR-002 |
| `updateActivation`       | `PATCH /console/activations/{activationId}`          | `entitlement.activation.update` | If-Match    | 200     | `invalid-date-range`, `end-date-in-past`, `start-date-passed`, `dates-outside-agreement`, `activation-overlap`, `core-required`                                      | FR-006, FR-017, BR-002        |
| `listQuotaChecks`        | `GET /console/agreements/{agreementId}/quota-checks` | `entitlement.agreement.read`    | —           | 200     | —                                                                                                                                                                    | FR-013, UX-005                |
| `listFeatureFlags`       | `GET /console/flags`                                 | `entitlement.flag.read`         | —           | 200     | —                                                                                                                                                                    | FR-020, UX-006, BR-006        |
| `listFeatureFlagValues`  | `GET /console/flag-values`                           | `entitlement.flag.read`         | —           | 200     | —                                                                                                                                                                    | FR-019, UX-006                |
| `createFeatureFlagValue` | `POST /console/flag-values`                          | `entitlement.flag.update`       | key         | 201     | `unknown-flag`, `flag-value-exists`, `unit-not-found`                                                                                                                | FR-018–FR-020                 |
| `updateFeatureFlagValue` | `PATCH /console/flag-values/{flagValueId}`           | `entitlement.flag.update`       | If-Match    | 200     | —                                                                                                                                                                    | FR-018, FR-019                |
| `removeFeatureFlagValue` | `POST /console/flag-values/{flagValueId}/remove`     | `entitlement.flag.update`       | —           | 200     | `already-removed`                                                                                                                                                    | FR-018, FR-019                |
| `listFeatureFlagChanges` | `GET /console/flag-changes`                          | `entitlement.flag.read`         | —           | 200     | —                                                                                                                                                                    | FR-021                        |

`listQuotaChecks` is Release v0.3.0 (Student quota and metering). Only `console_staff` holds the console permissions (BR-005). `removeFeatureFlagValue` deletes the value row (the
key then falls back to the global value or the default) and returns the `FeatureFlagChange` it recorded; a second
call on the same ID is 409 `already-removed`.

List orders and filters:

| Operation                | Filters (query)                             | Order                          | Default / max |
| ------------------------ | ------------------------------------------- | ------------------------------ | ------------- |
| `listModuleCatalogue`    | —                                           | `key`                          | 100 / 200     |
| `listAgreements`         | `foundationId`, `activeOn` (date)           | `startsOn desc, id`            | 50 / 200      |
| `listActivations`        | `unitId`, `module`                          | `unitId, module, startsOn, id` | 100 / 200     |
| `listQuotaChecks`        | `allowed` (boolean)                         | `checkedAt desc, id`           | 50 / 200      |
| `listFeatureFlags`       | —                                           | `key`                          | 100 / 200     |
| `listFeatureFlagValues`  | `key`, `unitId`, `scope` (`global`, `unit`) | `key, unitId nulls first, id`  | 100 / 200     |
| `listFeatureFlagChanges` | `key`, `unitId`                             | `changedAt desc, id`           | 50 / 200      |

### Schemas

```yaml
components:
  schemas:
    ModuleKey:
      type: string
      description: Entitlement key. A module's manifest name, or core for the foundation-kind modules.
      pattern: ^[a-z][a-z0-9]{1,30}$
      maxLength: 31
      examples: [finance]
    EntitlementState:
      type: string
      enum: [active, read_only, not_active]
    ModuleKind:
      type: string
      enum: [core, daily, pack]
    FlagKey:
      type: string
      pattern: ^[a-z][a-z0-9]*\.[a-z][a-z0-9_]*$
      maxLength: 80
      examples: [finance.teller_deposit]
    Reason:
      type: string
      minLength: 3
      maxLength: 500
      pattern: ^[^\x00-\x1f]*$
    Cursor:
      type: string
      maxLength: 200
      pattern: ^[A-Za-z0-9_-]+$

    UnitEntitlement:
      type: object
      additionalProperties: false
      required: [module, title, state]
      properties:
        module: { $ref: "#/components/schemas/ModuleKey" }
        title:
          { type: string, maxLength: 100, pattern: '^[^\x00-\x1f]*$', examples: [Keuangan Siswa] }
        state: { $ref: "#/components/schemas/EntitlementState" }
        activationId: { type: string, format: uuid, maxLength: 36 }
        startsOn:
          {
            type: string,
            format: date,
            description: Current activation,
            else the next,
            else the last.,
          }
        endsOn: { type: string, format: date }
    UnitEntitlementList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          { type: array, maxItems: 200, items: { $ref: "#/components/schemas/UnitEntitlement" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    StudentQuota:
      type: object
      additionalProperties: false
      required: [agreementId, limit, agreementEndsOn]
      properties:
        agreementId: { type: string, format: uuid, maxLength: 36 }
        limit: { type: integer, format: int32, minimum: 1, maximum: 1000000 }
        activeCount:
          type: integer
          format: int32
          minimum: 0
          maximum: 1000000
          description: Foundation-wide active students at the unit's most recent quota check; absent before the first.
        countedAt: { type: string, format: date-time }
        agreementEndsOn: { type: string, format: date }
    UnitFlag:
      type: object
      additionalProperties: false
      required: [key, enabled]
      properties:
        key: { $ref: "#/components/schemas/FlagKey" }
        enabled: { type: boolean }
    UnitFlagList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/UnitFlag" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }

    ModuleCatalogueItem:
      type: object
      additionalProperties: false
      required: [key, kind, title]
      properties:
        key: { $ref: "#/components/schemas/ModuleKey" }
        kind: { $ref: "#/components/schemas/ModuleKind" }
        title: { type: string, maxLength: 100, pattern: '^[^\x00-\x1f]*$' }
    ModuleCatalogueList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            maxItems: 200,
            items: { $ref: "#/components/schemas/ModuleCatalogueItem" },
          }
        nextCursor: { $ref: "#/components/schemas/Cursor" }

    Agreement:
      type: object
      additionalProperties: false
      required:
        [id, foundationId, reference, studentQuota, startsOn, endsOn, version, createdAt, updatedAt]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        foundationId: { type: string, format: uuid, maxLength: 36 }
        reference:
          {
            type: string,
            minLength: 1,
            maxLength: 100,
            pattern: '^[^\x00-\x1f]*$',
            examples: [PKS/CDK/2026/001],
          }
        studentQuota: { type: integer, format: int32, minimum: 1, maximum: 1000000 }
        startsOn: { type: string, format: date }
        endsOn: { type: string, format: date }
        note: { type: string, maxLength: 500, pattern: '^[^\x00-\x1f]*$' }
        version: { type: integer, format: int32, minimum: 1 }
        createdAt: { type: string, format: date-time }
        updatedAt: { type: string, format: date-time }
    AgreementList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/Agreement" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    AgreementCreate:
      type: object
      additionalProperties: false
      required: [foundationId, reference, studentQuota, startsOn, endsOn]
      properties:
        foundationId: { type: string, format: uuid, maxLength: 36 }
        reference: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]*$' }
        studentQuota: { type: integer, format: int32, minimum: 1, maximum: 1000000 }
        startsOn: { type: string, format: date }
        endsOn:
          { type: string, format: date, description: Inclusive. Must be on or after startsOn. }
        note: { type: string, maxLength: 500, pattern: '^[^\x00-\x1f]*$' }
    AgreementUpdate:
      type: object
      additionalProperties: false
      minProperties: 1
      properties:
        reference: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]*$' }
        studentQuota: { type: integer, format: int32, minimum: 1, maximum: 1000000 }
        startsOn:
          {
            type: string,
            format: date,
            description: Only while the current startsOn is in the future.,
          }
        endsOn: { type: string, format: date }
        note: { type: string, maxLength: 500, pattern: '^[^\x00-\x1f]*$' }

    Activation:
      type: object
      additionalProperties: false
      required: [id, agreementId, unitId, module, startsOn, endsOn, state, version, createdAt]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        agreementId: { type: string, format: uuid, maxLength: 36 }
        unitId: { type: string, format: uuid, maxLength: 36 }
        module: { $ref: "#/components/schemas/ModuleKey" }
        startsOn: { type: string, format: date }
        endsOn: { type: string, format: date }
        state:
          {
            $ref: "#/components/schemas/EntitlementState",
            description: This activation's own state today.,
          }
        version: { type: integer, format: int32, minimum: 1 }
        createdAt: { type: string, format: date-time }
    ActivationList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/Activation" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    ActivationCreate:
      type: object
      additionalProperties: false
      required: [unitId, module, startsOn, endsOn]
      properties:
        unitId: { type: string, format: uuid, maxLength: 36 }
        module: { $ref: "#/components/schemas/ModuleKey" }
        startsOn: { type: string, format: date }
        endsOn: { type: string, format: date }
    ActivationUpdate:
      type: object
      additionalProperties: false
      minProperties: 1
      properties:
        startsOn: { type: string, format: date }
        endsOn: { type: string, format: date }

    QuotaCheck:
      type: object
      additionalProperties: false
      required: [id, unitId, activeCount, adding, allowed, checkedAt]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        unitId: { type: string, format: uuid, maxLength: 36 }
        activeCount: { type: integer, format: int32, minimum: 0, maximum: 1000000 }
        adding: { type: integer, format: int32, minimum: 1, maximum: 10000 }
        allowed: { type: boolean }
        checkedAt: { type: string, format: date-time }
    QuotaCheckList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/QuotaCheck" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }

    FeatureFlag:
      type: object
      additionalProperties: false
      required: [key, module, description, defaultEnabled, client, removeBy]
      properties:
        key: { $ref: "#/components/schemas/FlagKey" }
        module: { $ref: "#/components/schemas/ModuleKey" }
        description: { type: string, maxLength: 300, pattern: '^[^\x00-\x1f]*$' }
        defaultEnabled: { type: boolean }
        client:
          { type: boolean, description: True when the web app reads it through listUnitFlags. }
        removeBy:
          { type: string, maxLength: 20, pattern: '^v[0-9]+\.[0-9]+\.[0-9]+$', examples: [v0.3.0] }
        globalEnabled: { type: boolean, description: Absent when there is no global row. }
    FeatureFlagList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/FeatureFlag" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    FeatureFlagValue:
      type: object
      additionalProperties: false
      required: [id, key, enabled, version, updatedAt, updatedBy]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        key: { $ref: "#/components/schemas/FlagKey" }
        unitId:
          { type: string, format: uuid, maxLength: 36, description: Absent for the global value. }
        enabled: { type: boolean }
        version: { type: integer, format: int32, minimum: 1 }
        updatedAt: { type: string, format: date-time }
        updatedBy:
          {
            type: string,
            maxLength: 100,
            pattern: '^[^\x00-\x1f]*$',
            description: Subject ID or sql:role.,
          }
    FeatureFlagValueList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          { type: array, maxItems: 200, items: { $ref: "#/components/schemas/FeatureFlagValue" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    FeatureFlagValueCreate:
      type: object
      additionalProperties: false
      required: [key, enabled, reason]
      properties:
        key: { $ref: "#/components/schemas/FlagKey" }
        unitId:
          { type: string, format: uuid, maxLength: 36, description: Omit for the global value. }
        enabled: { type: boolean }
        reason: { $ref: "#/components/schemas/Reason" }
    FeatureFlagValueUpdate:
      type: object
      additionalProperties: false
      required: [enabled, reason]
      properties:
        enabled: { type: boolean }
        reason: { $ref: "#/components/schemas/Reason" }
    FeatureFlagValueRemove:
      type: object
      additionalProperties: false
      required: [reason]
      properties:
        reason: { $ref: "#/components/schemas/Reason" }
    FeatureFlagChange:
      type: object
      additionalProperties: false
      required: [id, key, actor, reason, changedAt]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        key: { $ref: "#/components/schemas/FlagKey" }
        unitId: { type: string, format: uuid, maxLength: 36 }
        oldEnabled: { type: boolean, description: Absent when the row was created. }
        newEnabled: { type: boolean, description: Absent when the row was removed. }
        actor: { type: string, maxLength: 100, pattern: '^[^\x00-\x1f]*$' }
        reason: { type: string, maxLength: 500, pattern: '^[^\x00-\x1f]*$' }
        changedAt: { type: string, format: date-time }
    FeatureFlagChangeList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          { type: array, maxItems: 200, items: { $ref: "#/components/schemas/FeatureFlagChange" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
```

### Errors

`module-not-active` and `module-read-only` are shared codes (conventions); this spec is their owner and defines when
they fire (FR-009, FR-014). Their titles: "Modul ini belum aktif untuk unit Anda" and "Masa aktif modul ini sudah
berakhir; data hanya bisa dilihat".

| Code                             | Status | Title (shown to users)                                        | When                                                                                     |
| -------------------------------- | ------ | ------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `student-quota-exceeded`         | 422    | Kuota siswa yayasan sudah penuh                               | Returned by `people` operations when `CheckStudentQuota` refuses (FR-013)                |
| `no-agreement`                   | 404    | Belum ada perjanjian layanan yang berlaku                     | `getStudentQuota` with no agreement covering today                                       |
| `invalid-date-range`             | 422    | Tanggal berakhir harus sama dengan atau sesudah tanggal mulai | endsOn before startsOn                                                                   |
| `end-date-in-past`               | 422    | Tanggal berakhir tidak boleh sebelum kemarin                  | A changed endsOn before yesterday (Asia/Jakarta)                                         |
| `start-date-passed`              | 422    | Tanggal mulai yang sudah lewat tidak bisa diubah              | A change to a startsOn that is today or earlier                                          |
| `agreement-overlap`              | 422    | Yayasan ini sudah punya perjanjian pada tanggal tersebut      | FR-007                                                                                   |
| `activation-outside-agreement`   | 422    | Ada aktivasi modul di luar tanggal perjanjian yang baru       | Shrinking an agreement would leave an activation outside it                              |
| `foundation-not-found`           | 422    | Yayasan tidak ditemukan                                       | `createAgreement` with an unknown foundation                                             |
| `unit-not-in-foundation`         | 422    | Unit ini bukan bagian dari yayasan dalam perjanjian           | FR-003                                                                                   |
| `unit-not-found`                 | 422    | Unit tidak ditemukan                                          | A flag value for an unknown unit                                                         |
| `unknown-module`                 | 422    | Modul tidak dikenal                                           | Module key not in the catalogue                                                          |
| `dates-outside-agreement`        | 422    | Tanggal aktivasi harus di dalam masa perjanjian               | FR-003                                                                                   |
| `activation-overlap`             | 422    | Modul ini sudah aktif untuk unit tersebut pada tanggal itu    | FR-003, BR-002                                                                           |
| `core-required`                  | 422    | Aktifkan modul inti untuk unit ini terlebih dahulu            | FR-004                                                                                   |
| `activation-precondition-failed` | 409    | Syarat aktivasi modul belum terpenuhi                         | FR-005; `errors[0].message` holds the guard's reason code, such as `savings-not-cleared` |
| `unknown-flag`                   | 422    | Flag tidak dikenal                                            | FR-020                                                                                   |
| `flag-value-exists`              | 409    | Nilai flag untuk cakupan ini sudah ada                        | FR-020                                                                                   |
| `already-removed`                | 409    | Nilai flag ini sudah dihapus                                  | Second remove of the same value                                                          |

### Events

| Event                              | Published when                                                                                   | Payload             | Consumers                                                                                                                                                                            |
| ---------------------------------- | ------------------------------------------------------------------------------------------------ | ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `entitlement.activation_scheduled` | An activation is created (FR-016)                                                                | `ModuleActivatedV1` | finance (0012: custody accounts before the go-live day; 0001: accounts for students already enrolled)                                                                                |
| `entitlement.module_activated`     | The nightly step reaches an activation's `startsOn` (or creation, when it starts today) (FR-016) | `ModuleActivatedV1` | finance (0012: custody accounts if still missing; 0001: accounts still missing; 0016: posts signed opening balances), `notify` (later: tell the principal), `billing` (0018, v0.3.0) |
| `entitlement.module_lapsed`        | The nightly step reaches `endsOn + 1` with no following activation (FR-016)                      | `ModuleLapsedV1`    | `notify` (0015, later), `billing` (0018, v0.3.0)                                                                                                                                     |

```yaml
components:
  schemas:
    ModuleActivatedV1:
      type: object
      additionalProperties: false
      required: [unit_id, foundation_id, activation_id, module, starts_on, ends_on]
      properties:
        unit_id: { type: string, format: uuid }
        foundation_id: { type: string, format: uuid }
        activation_id: { type: string, format: uuid }
        module: { type: string, maxLength: 31 }
        starts_on: { type: string, format: date }
        ends_on: { type: string, format: date }
    ModuleLapsedV1:
      type: object
      additionalProperties: false
      required: [unit_id, foundation_id, activation_id, module, ended_on]
      properties:
        unit_id: { type: string, format: uuid }
        foundation_id: { type: string, format: uuid }
        activation_id: { type: string, format: uuid }
        module: { type: string, maxLength: 31 }
        ended_on: { type: string, format: date }
```

### Module contracts

`modules/entitlement/contract.go`:

```go
package entitlement

var (
	ErrModuleNotActive = errors.New("entitlement: module not active")    // 403 module-not-active
	ErrModuleReadOnly  = errors.New("entitlement: module read-only")     // 403 module-read-only
	ErrQuotaExceeded   = errors.New("entitlement: student quota exceeded") // 422 student-quota-exceeded
)

type State string

const (
	Active    State = "active"
	ReadOnly  State = "read_only"
	NotActive State = "not_active"
)

// QuotaError wraps ErrQuotaExceeded with the numbers the problem shows.
type QuotaError struct{ Limit, Active, Adding int32 }

type Service interface {
	// Check is the guard: the unit comes from ctx's tenancy scope, today from value.Clock in Asia/Jakarta.
	// module is an entitlement key (a manifest name or "core"); write is false for GET and HEAD.
	Check(ctx context.Context, module string, write bool) error
	// State answers for any unit and day, for foundation-wide reads (FR-011) and reports.
	// StudentCap returns the active agreement quota for the authorised foundation on the given day.
	StudentCap(ctx context.Context, foundation org.FoundationID, on value.Date) (int32, error)
	State(ctx context.Context, unit org.UnitID, module string, on value.Date) (State, error)
	// CheckStudentQuota is called by people inside its admitting transaction, under its per-foundation lock, with
	// the foundation-wide active count before the change. It records the check (FR-013) and returns a *QuotaError
	// (errors.Is ErrQuotaExceeded), ErrModuleNotActive, ErrModuleReadOnly or nil.
	CheckStudentQuota(ctx context.Context, active, adding int32, on value.Date) error
}

// ActivationGuard lets a module refuse its own activation (FR-005). Modules register guards with the
// application container; entitlement never imports them.
type ActivationGuard interface {
	Module() string
	Allow(ctx context.Context, unit org.UnitID, startsOn value.Date) error // *GuardRefusal to refuse
}

type GuardRefusal struct{ Code string } // kebab-case, e.g. "savings-not-cleared"
```

Kernel additions this spec needs:

- `kernel/app`: an `EntitlementGuard` interface (`Check(ctx, module string, write bool) error`) that `entitlement`
  provides. The router applies it to every operation of a module with `Routes.Tenant` and a manifest kind
  other than `platform`, mapping kind `foundation` to the key `core`, before the handler and after the scope resolver.
  The server refuses to start in production without a guard, as it does without a resolver.
- `kernel/flag`: a `Definition` (`Key`, `Module`, `Description`, `Default`, `Client`, `RemoveBy`) that modules provide
  at start-up, forming the catalogue; an `Admin` type with `Create`, `Update`, `Remove` and `Changes` that
  sets `flag.actor` and `flag.reason` (`set_config(..., true)`) in the same transaction as the change. `Store.Enabled`
  keeps its signature and caches per key and unit for up to 60 seconds (NFR-001).
- `kernel/tenancy`: `tenancy.console_scope()` (from `app.console`) and `db.InConsoleBatch`, which sets it only for a
  request whose subject holds `console_staff` (checked by the access authorizer). Spec 0002 owns the console; if it
  ships this first, this spec uses it unchanged.

Consumed:

- `org.Unit(ctx, UnitID) (UnitInfo, error)` and `org.UnitsOfFoundation(ctx, FoundationID) ([]UnitInfo, error)` (spec
  0004): the unit's foundation, and validation of `unitId` against the agreement.
- `audit.Record(ctx, tx, audit.Entry)` (spec 0009), with `Entry.Unit` set for console entries that target a unit.
- `people` (spec 0007) calls `CheckStudentQuota`; it owns the foundation-wide count and the per-foundation lock.
- `finance` (spec 0001) provides the `ActivationGuard` for `finance` (regional check).

Manifest: `Requires: [org, audit]`.

### Later-release module contracts

These contracts are later releases and are not part of Pilot approval.

Each declaration applies starting with the indicated release and remains subject to that release’s activation and scope checks.

#### Release v0.3.0, for 0017

**Trial activation.** `StartSignupTrial(ctx context.Context, tx pgx.Tx, in SignupTrialGrant) (TrialEntitlementAgreement, error)`.
Input carries activation ID, new foundation and approved units, catalogue revision, `startsOn`, `endsOn`,
cap and approved modules/features. Store one durable dedupe key per activation. Existing `core`, cap checks,
source kinds and guard contracts apply. Distinguish trial agreement from paid. Accept a feature only when its
existing guards and rollout permit; deferred feature picks never imply an active entitlement. 0018 owns the
transactional replacement or continuation of trial by a paid agreement.

#### Release v0.3.0, for 0018

**Coverage, paid grants and collection stages.** `BillingCoverageOn(ctx context.Context, unit org.UnitID, on value.Date) (BillingCoverageSnapshot, error)`,
`ApplyPaidSubscription(ctx context.Context, tx pgx.Tx, in PaidSubscriptionGrant) error` and
`ApplySubscriptionCollectionStage(ctx context.Context, tx pgx.Tx, in CollectionStageDecision) error`.
Snapshot returns historical effective features, eligible trial/paid source, state, agreement/activation
references, cap revision and version of the scoped coverage. Grant consumes stable agreement/transition
ID, actual scope, prospective dates/cap and approved features. Stage decision uses verified agreement,
units and modules affected, reason, effective day and idempotent decision ID. It must preserve free core,
read-only/export rules and existing independent feature guards. Do not extend an expired contract or
bypass an activation guard. A later approved prospective agreement may supersede prior state.

#### Release v0.3.0, for 0019

**Feature-specific activation.** `CheckFeature(ctx context.Context, module, feature string, write bool) error`, applied to `finance`/`fees`.
The parent `finance` activation can authorise fees alone. The existing savings activation guard remains required
when Savings is enabled. Existing agreements keep their granted features through migration. Use the existing
active, read-only and not-active semantics and recheck the financial write before commit.

#### Release v0.3.0, for 0021

**Exit agreement snapshot.** `ExitAgreement(ctx context.Context, tx pgx.Tx, agreementID value.ID) (ExitAgreement, error)`.
The result carries foundation and agreement IDs, revision, verified notice date, notice evidence reference,
effective end date, withdrawal or renewal indicator, request deadline, delivery cutoff, certificate access deadline
and activation summary. The agreement owner records the accepted notice, contract term and actual termination. A module lapse alone cannot fill these fields.

#### Release v0.4.0, for 0023

**Guardian channel-stop guard.** Exempt the exact authenticated `stopCommunicationAlertChannel` operation (`POST /alert-preferences/stop`, `communication.alert_preference.stop`) from the paid-module write guard after first activation. Apply identity, current unit and permission checks in every entitlement state. Other paid routes keep the normal guard.

#### Release v0.4.0, for 0024

**Admission write guard.** `CheckAdmissionWrite(ctx context.Context, tx pgx.Tx, on value.Date) error` rechecks Core and Admission write
authority under the scoped entitlement owner lock through the selection or conversion commit.

#### Release v0.4.0, for 0025

**Mobile fee hint.** Reuse the `CheckFeature(ctx context.Context, module, feature string, write bool) error` contract declared for 0019 with `finance`/`fees`. Report the current scoped `read_only` or `not_active` result and preserve the independent Savings clearance.

#### Release v0.5.0, for 0028

**Rollover write guard.** `CheckRolloverWrite(ctx context.Context, tx pgx.Tx, on value.Date) error`. Check current scoped Core write
availability under its owner lock through academic commit, using the Asia/Jakarta day of execution.

## Data

Schema `entitlement`. Every table has `ENABLE` and `FORCE ROW LEVEL SECURITY`; tenant access uses `cendekia_app` and console access uses the dedicated `cendekia_console` role (0002/ST-10.8).
Agreements and activations are written only in the console scope, where the unit is explicit, so `activation.unit_id`
has no `tenancy.current_unit()` default (a deliberate exception: no tenant transaction ever inserts it). Rows a tenant
transaction writes (`quota_check`) keep the default.

```sql
CREATE TABLE agreement (
    id            uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    reference     text NOT NULL CHECK (length(reference) BETWEEN 1 AND 100),
    student_quota integer NOT NULL CHECK (student_quota BETWEEN 1 AND 1000000),
    starts_on     date NOT NULL,
    ends_on       date NOT NULL CHECK (ends_on >= starts_on),
    note          text CHECK (length(note) <= 500),
    version       integer NOT NULL DEFAULT 1 CHECK (version >= 1),
    created_by    text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX agreement_foundation_idx ON agreement (foundation_id, starts_on);

CREATE TABLE activation (
    id                 uuid PRIMARY KEY,
    agreement_id       uuid NOT NULL REFERENCES agreement (id),
    unit_id            uuid NOT NULL,
    module             text NOT NULL CHECK (module ~ '^[a-z][a-z0-9]{1,30}$'),
    starts_on          date NOT NULL,
    ends_on            date NOT NULL CHECK (ends_on >= starts_on),
    version            integer NOT NULL DEFAULT 1 CHECK (version >= 1),
    activated_event_at timestamptz,
    lapsed_event_at    timestamptz,
    created_by         text NOT NULL,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX activation_unit_module_idx ON activation (unit_id, module, starts_on);
CREATE INDEX activation_agreement_idx ON activation (agreement_id);

-- Append-only record of every quota check (FR-013).
CREATE TABLE quota_check (
    id            uuid PRIMARY KEY,
    unit_id       uuid NOT NULL DEFAULT tenancy.current_unit(),
    agreement_id  uuid NOT NULL REFERENCES agreement (id),
    active_count  integer NOT NULL CHECK (active_count >= 0),
    adding        integer NOT NULL CHECK (adding BETWEEN 1 AND 10000),
    allowed       boolean NOT NULL,
    checked_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX quota_check_agreement_idx ON quota_check (agreement_id, checked_at DESC, id);
CREATE INDEX quota_check_unit_idx ON quota_check (unit_id, checked_at DESC);

CREATE TABLE idempotency (
    subject uuid NOT NULL,
    key text NOT NULL CHECK (key ~ '^[A-Za-z0-9_-]{1,64}$'),
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    response jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (subject, key)
);
CREATE INDEX entitlement_idempotency_created_idx ON idempotency (created_at);
-- The module-local outbox uses the full 0001 Data layout.
```

Policies (console policies apply only to `cendekia_console`):

| Table         | Policy                                                                                                                                                                                                                                                          | Grants by role                                |
| ------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------- |
| `activation`  | `activation_tenant_read FOR SELECT USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))`; `activation_console USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()))` | app: SELECT. console: SELECT, INSERT, UPDATE. |
| `agreement`   | `agreement_tenant_read FOR SELECT USING (EXISTS (SELECT 1 FROM activation a WHERE a.agreement_id = agreement.id))`; `agreement_console` as above                                                                                                                | app: SELECT. console: SELECT, INSERT, UPDATE. |
| `quota_check` | the tenant policy (USING current or readable unit, WITH CHECK current unit); `quota_check_console FOR SELECT USING ((SELECT tenancy.console_scope()))`                                                                                                          | app: SELECT, INSERT. console: SELECT.         |
| `outbox`      | tenant policy, plus `WITH CHECK (unit_id = (SELECT tenancy.current_unit()) OR (SELECT tenancy.console_scope()))`; relay policy as finance                                                                                                                       | app: SELECT, INSERT. console: INSERT.         |
| `idempotency` | `idempotency_console USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()))`                                                                                                                                                    | console: SELECT, INSERT.                      |

Overlap (BR-002) is checked in the use case after `SELECT pg_advisory_xact_lock(hashtextextended('entitlement:' ||
unit_id || ':' || module, 0))` for activations, and with the foundation ID for agreements, so two console staff
cannot create overlapping rows at once.

`flag` schema migration `0002_history.sql`. Before the alteration the table has `key text NOT NULL` with `key ~ '^[a-z][a-z0-9_.-]*$'`, nullable `unit_id uuid`, `enabled boolean NOT NULL` and `updated_at timestamptz NOT NULL DEFAULT now()`. Its key is `UNIQUE NULLS NOT DISTINCT (key, unit_id)`. Preserve this scope key:

```sql
ALTER TABLE feature_flags
    ADD COLUMN id uuid NOT NULL DEFAULT uuidv7() UNIQUE,
    ADD COLUMN version integer NOT NULL DEFAULT 1 CHECK (version >= 1),
    ADD COLUMN updated_by text NOT NULL DEFAULT 'sql:migration';

CREATE TABLE feature_flag_change (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    key         text NOT NULL,
    unit_id     uuid,
    old_enabled boolean,
    new_enabled boolean,
    actor       text NOT NULL CHECK (length(actor) BETWEEN 1 AND 100),
    reason      text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
    changed_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX feature_flag_change_key_idx ON feature_flag_change (key, changed_at DESC, id);

-- A trigger AFTER INSERT OR UPDATE OR DELETE ON feature_flags FOR EACH ROW inserts one change row, taking actor from
-- current_setting('flag.actor', true), else 'sql:' || session_user, and reason from current_setting('flag.reason',
-- true), else 'direct SQL'. Direct SQL therefore still leaves history (FR-018).

GRANT INSERT, DELETE, UPDATE (enabled, version, updated_at, updated_by) ON feature_flags TO cendekia_console;
GRANT SELECT ON feature_flags, feature_flag_change TO cendekia_console;
GRANT INSERT ON feature_flag_change TO cendekia_console;
```

`feature_flags` stays without row-level security (configuration, not tenant data; ADR 0013): the API writes it only
from console operations, and the tenant operation `listUnitFlags` filters by the request's unit in its query.

Before activating Savings, combine the finance regional approval (including the requested start date) with
`billing.DeploymentClearance` from 0002. Use the same decisions as the activation record in 0016. Legacy or
expired evidence cannot bypass guard evaluation. Preserve the returned reason code for a refusal.

Apply the console-only RLS policy in the grants table to replay rows. Console retries are scoped to the authenticated
subject and kept seven days. The restricted retention routine discards expired keys. The module-local outbox follows

1.  Console activation can insert its explicit unit ID through the role-bound policy in the grants table.

## Behaviour

State of one module for one unit, evaluated per request (FR-008, BR-008):

```mermaid
stateDiagram-v2
    [*] --> not_active
    not_active --> active: today reaches startsOn
    active --> read_only: today passes endsOn, no following activation
    read_only --> active: a new activation covers today
    active --> active: endsOn extended
```

Guard flow per request: scope resolver → permission check (0005) → entitlement guard → handler. The guard looks up the
unit's activations in a per-instance cache (key: unit; value: every activation's module and dates; expiry 60 seconds),
computes today in Asia/Jakarta from `value.Clock`, and applies FR-009. A cache miss reads `activation` in the request's
tenant scope.

Step `entitlement.notices`: a registered step of 0002's `reconcile` job (00:30 Asia/Jakarta). For each activation with `starts_on <= today`
and `activated_event_at IS NULL` it writes `module_activated` to the outbox and sets `activated_event_at`; for each with
`ends_on < today`, `lapsed_event_at IS NULL` and no other activation of the same unit and module covering today, it
writes `module_lapsed` and sets `lapsed_event_at`. Each row is handled in its own transaction in the console scope, so
a rerun after a failure publishes nothing twice.

Quota check (Release v0.3.0, inside the caller's transaction): resolve the unit's foundation; find the agreement covering today; check
`core` state (FR-014); compare `active + adding` with `student_quota`; insert `quota_check`; return.

## Threat model

Assets: the list of what each school paid for; the quota; the integrity of flag state; the read access a lapsed school
keeps to its own data.

| Abuse case                                                                   | Actor                  | Control                                                                                                               |
| ---------------------------------------------------------------------------- | ---------------------- | --------------------------------------------------------------------------------------------------------------------- |
| A school calls an unpaid module's API directly, skipping the hidden menu     | Staff of a unit        | Server-side guard on every tenant operation of a checked module (FR-009); the menu is a convenience only              |
| A school role activates or extends a module                                  | Operator, principal    | Console operations need `console_staff` and the console scope; RLS refuses activation writes outside it (BR-005)      |
| Forged `X-Unit-ID` to read another unit's entitlements                       | Any signed-in user     | Scope resolver refuses non-members; `activation_tenant_read` shows only readable units                                |
| Console staff quietly extends a school or flips a flag                       | Console staff          | Audit entry per change in the unit's or platform chain; flag history via trigger even for direct SQL (FR-017, FR-018) |
| Lapse used to hold a school's data hostage                                   | Cendekia               | Reads always pass on `read_only` (BR-004); export stays a platform function                                           |
| Two staff admit the 1,000th student at once and exceed the quota             | Operators of two units | `people` serialises admissions per foundation before calling `CheckStudentQuota` (contract note)                      |
| A job outage keeps a lapsed module writable                                  | Infrastructure failure | State derives from dates per request, not from the job (BR-008)                                                       |
| A flag used to switch a school's policy, bypassing maker-checker in settings | Developer              | BR-006 and review; flags are declared with module.flow and a removal release                                          |

## Acceptance Criteria

### AC-001: C1 happy path: console creates the Pilot agreement

Covers: FR-001, FR-017
Given a console staff member and the Pilot foundation, when they create an agreement with reference "PKS/CDK/2026/001",
quota 1000, 2026-12-15 to 2027-12-14 and an Idempotency-Key, then the response is 201 with version 1, a second request
with the same key and body returns the same body with `Idempotent-Replayed: true`, and the platform audit chain holds
one entry with action `entitlement.agreement.create` and the new values.

### AC-002: C1 happy path: a module works between its dates and is hidden before

Covers: FR-002, FR-008, FR-009
Given `core` active for the MTs from 2026-12-15 and `finance` from 2027-01-05, when the clock is 2027-01-04 WIB, then
`createCollectiveDeposit` returns 403 `module-not-active` and `listUnitEntitlements` shows `finance` as `not_active`
with `startsOn` 2027-01-05, while `listOpeningBalanceImports` (a 0016 preparation operation) returns 200; when the
clock is 2027-01-05 08:00 WIB, the same deposit returns 201.

### AC-003: C9 entitlement: a lapsed module reads but refuses writes

Covers: FR-008, FR-009, BR-004, BR-008
Given `finance` for the MTs ended on 2027-06-30 and the notices job has not run, when the clock is 2027-07-01 08:00 WIB,
then `getSavingsAccount` returns 200 with the balance, `createCollectiveDeposit` returns 403 `module-read-only` with the
title "Masa aktif modul ini sudah berakhir; data hanya bisa dilihat", and no row is written.

### AC-004: C2 validation: bad activations are refused

Covers: FR-003
Given an agreement for foundation F from 2026-12-15 to 2027-12-14, when the console posts an activation for a unit of
another foundation, for module `canteenx`, for 2026-12-01 to 2027-01-01, with endsOn before startsOn, or overlapping an
existing `finance` activation of the same unit, then each returns 422 with `unit-not-in-foundation`, `unknown-module`,
`dates-outside-agreement`, `invalid-date-range` or `activation-overlap`, and the activation count is unchanged.

### AC-005: C2 validation: a paid module needs core on the same days

Covers: FR-004, BR-001
Given the TK has `core` from 2027-01-11 only, when the console activates `finance` for the TK from 2027-01-05, then the
response is 422 `core-required`; from 2027-01-11 it is 201.

### AC-006: C2 validation: finance without the regional check is refused

Covers: FR-005
Given the finance activation guard refuses because the unit has no regional check record, when the console activates
`finance` for that unit, then the response is 409 `activation-precondition-failed` with `errors[0].message`
`savings-not-cleared`, and no activation or audit entry is written.

### AC-007: C5 concurrency: stale versions and simultaneous activations

Covers: FR-006, BR-002
Given an activation at version 2, when the console sends `updateActivation` with `If-Match: "1"`, then the response is
412 `version-conflict` with current version 2; without `If-Match` it is 428. Given two console sessions that post
overlapping `finance` activations for the same unit at the same moment, then exactly one returns 201 and the other 422
`activation-overlap`.

### AC-008: C2 validation: date edits keep history honest

Covers: FR-006, FR-007
Given an activation that started on 2026-12-15 and today is 2027-01-10, when the console changes its startsOn, then the
response is 422 `start-date-passed`; when it sets endsOn to 2027-01-08, then 422 `end-date-in-past`; when it sets endsOn
to 2027-01-09, then 200 and writes are refused from 2027-01-10 00:00 WIB. When a second agreement for the same
foundation overlaps the first, then 422 `agreement-overlap`.

### AC-009: C9 entitlement: platform modules ignore entitlement, core modules follow core

Covers: FR-010
Given a unit whose `core` and `finance` both lapsed yesterday, when an operator lists audit entries, reads settings and
signs in, then each returns 200; when the operator edits a student (people), then 403 `module-read-only`; and when the
operator reads that student, then 200.

### AC-010: C4 tenancy: foundation reads skip units without the module

Covers: FR-011
Given `finance` active for the MTs and `not_active` for the TK, when the foundation board calls a foundation-wide savings
report with `X-Foundation-ID`, then the response holds MTs rows only.

### AC-011: C4 tenancy: entitlements of another unit are never visible

Covers: FR-012
Given an operator of the MTs only, when they call `listUnitEntitlements` with `X-Unit-ID` of the TK, then the response is
403 `no-membership`; and an SQL test in the MTs scope reads zero `activation` rows of the TK.

### AC-012: C1 happy path: the web app gets every module with its state

Covers: FR-012, UX-001
Given the Pilot MTs on 2027-01-05, when the web app calls `listUnitEntitlements`, then `core` and `finance` are `active`
and every other catalogue module is `not_active`; the rendered navigation holds the core and finance items only, and a
browser test that records every frame from sign-in finds no other module item.

### AC-013: C6 money and limits: the quota refuses the 1,001st student (Release v0.3.0)

Covers: FR-013, BR-007, UX-004
Given the Pilot agreement with quota 1000 and 999 active students across the three units, when an MI operator adds two
students in one import, then `people` returns 422 `student-quota-exceeded` with limit 1000, the import writes nothing,
the form shows the UX-004 message with the entered rows kept, and `listQuotaChecks` holds a refused check with
activeCount 999 and adding 2; adding one student instead is allowed and recorded.

### AC-014: C9 entitlement: no quota without active core (Release v0.3.0)

Covers: FR-014, FR-015
Given a unit whose `core` lapsed, when `people` calls `CheckStudentQuota`, then it returns `ErrModuleReadOnly`; given a
unit with active `core` and one recorded check, when an operator calls `getStudentQuota`, then the response holds limit,
activeCount and countedAt; with no agreement covering today it is 404 `no-agreement`.

### AC-015: C8 notice: activation and lapse are published once

Covers: FR-016
Given an activation that starts today and one that ended yesterday, when the `entitlement.notices` step runs twice, then the outbox holds
exactly one `entitlement.module_activated` and one `entitlement.module_lapsed` with the V1 payloads; an activation ended
yesterday but followed by one covering today publishes no lapse. When console staff create a `finance` activation
starting 2027-01-05 on 2026-12-28, the outbox holds one `entitlement.activation_scheduled` from that transaction and no
`entitlement.module_activated` until the step runs on 2027-01-05.

### AC-016: C7 audit: activation changes are in the unit's chain

Covers: FR-017
Given a console staff member, when they extend the MTs `finance` activation from 2027-06-30 to 2027-12-14, then the
MTs audit chain holds one entry with actor kind `console`, action `entitlement.activation.update`, and change
`endsOn: 2027-06-30 → 2027-12-14`, written in the same transaction (a forced failure after the update leaves neither).

### AC-017: C3 permission: school roles cannot touch console operations

Covers: BR-005
Given a principal and an operator of the MTs, when either calls `createActivation`, `updateAgreement` or
`createFeatureFlagValue`, then the response is 403 `forbidden`; and an SQL test in a tenant scope that inserts into
`activation` is refused by row-level security.

### AC-018: C7 audit: every flag change has history, even by SQL

Covers: FR-018, BR-003
Given a console staff member, when they set `finance.teller_deposit` on for the TK with reason "uji coba unit TK", then
`feature_flag_change` holds one row with old absent, new true, the actor's subject and the reason; when an engineer runs
`UPDATE flag.feature_flags SET enabled = false` in a database shell, then a row with actor `sql:` plus the role and reason "direct SQL"
appears; and the application role's `UPDATE` or `DELETE` on `feature_flag_change` fails with a privilege error.

### AC-019: C2 validation: flag changes need a declared key and a reason

Covers: FR-019, FR-020
Given the catalogue declares `finance.teller_deposit`, when the console creates a value for `finance.unknown_flow`, then
422 `unknown-flag`; with a reason of 2 characters, then 422 `validation-failed` at `body.reason`; a second global value
for `finance.teller_deposit`, then 409 `flag-value-exists`; a valid change writes an audit entry in the TK chain for a TK
override and in the platform chain for a global value.

### AC-020: C11 reports and export: flag history reads newest first

Covers: FR-021
Given three changes to `finance.teller_deposit` across two units, when the console calls `listFeatureFlagChanges` with
the key and the TK's unit, then it returns the TK's changes newest first with `nextCursor` absent; with `limit=1` the
pages never repeat or skip a change.

### AC-021: C1 happy path: the web app reads client flags for its unit

Covers: FR-022, BR-006
Given `finance.teller_deposit` declared with client true, default false, a global value false and a TK override true,
when the web app calls `listUnitFlags` for the TK, then it returns enabled true, for the MTs enabled false, and flags
declared with client false are absent; a unit test fails any declaration whose key is not module.flow or has no
`removeBy`.

### AC-022: C5 concurrency: console changes reach every instance within a minute

Covers: NFR-001, NFR-002
Given two API instances with warm caches, when the console ends the TK's `finance` activation yesterday, then within 60
seconds both instances refuse TK writes with `module-read-only`; a test with a fake clock counts at most one activation
query per unit per 60 seconds per instance.

### AC-023: C6 money and limits: the boundary is midnight WIB

Covers: NFR-003
Given `finance` with endsOn 2027-06-30, when a deposit arrives at 2027-06-30T16:59:59Z (23:59:59 WIB), then 201; at
2027-06-30T17:00:00Z (00:00 WIB on 1 July), then 403 `module-read-only`.

### AC-024: C12 usability: read-only screens and refused calls explain themselves

Covers: UX-002, UX-003
Given `finance` read-only for the MTs, when a treasurer opens the savings screen on a 360 px wide screen, then the UX-002
banner is shown, the create buttons are absent, and a screen reader announces the banner; when an API call returns 403
`module-not-active`, then the problem's title is shown and the navigation redraws without the module.

### AC-025: C10 weak network: the menu never guesses

Covers: UX-001
Given the entitlement request fails or takes 10 seconds, when the web app starts, then the skeleton shows no module item,
a failure shows the UX-001 message with "Coba lagi", and pressing it after the network returns draws the menu.

### AC-026: C12 usability: console screens for agreements and flags

Covers: UX-005, UX-006
Given a console staff member, when they open the Pilot agreement, then they see quota 1000 and every activation with
its state; a stale save shows the UX-005 message and reloads; the flag screen lists each
declared flag with default, global value and overrides, refuses a save without a reason, and links to the history.

## Stories

| Story   | Title                                                                                                 | Delivers                                      | Depends on                          | Release | Size |
| ------- | ----------------------------------------------------------------------------------------------------- | --------------------------------------------- | ----------------------------------- | ------- | ---- |
| ST-05.0 | Contract: entitlement tenant and console operations, flag operations (501 stubs), regenerated clients | Contract                                      | —                                   | v0.1.0  | S    |
| ST-05.1 | Backend: agreements and activations in the console, with validation, guards and audit                 | AC-001, AC-004–AC-008, AC-016, AC-017         | ST-05.0, 0002 ST-10.8, 0009 ST-08.1 | v0.1.0  | L    |
| ST-05.4 | Backend: entitlement guard in kernel/app, state derivation, cache, unit entitlements                  | AC-002, AC-003, AC-009–AC-012, AC-022, AC-023 | ST-05.0                             | v0.1.0  | L    |
| ST-05.5 | Backend: student quota check and quota reads                                                          | AC-013 (backend part), AC-014                 | ST-05.0                             | v0.3.0  | M    |
| ST-05.6 | Backend: nightly notices step for activation and lapse                                                | AC-015                                        | ST-05.1                             | v0.1.0  | S    |
| ST-05.2 | Web: menus follow entitlement; read-only banner; refused-call handling                                | AC-012 (web part), AC-024, AC-025             | ST-05.0                             | v0.1.0  | M    |
| ST-05.3 | Backend: audited feature flags (history trigger, catalogue, console operations)                       | AC-018–AC-021                                 | ST-05.0, 0002 ST-10.8               | v0.1.0  | M    |
| ST-05.7 | Web: console agreement and activation screens (apps/frontend/admin)                                   | AC-026 (agreements)                           | ST-05.0                             | v0.1.0  | M    |
| ST-05.8 | Web: console flag screens (apps/frontend/admin)                                                       | AC-026 (flags)                                | ST-05.0                             | v0.2.x  | S    |

## Rollout

- No flag of its own: entitlement is the gate. Until ST-05.4 merges, the guard is absent and every module behaves as
  `active` in development only; production refuses to start without the guard (kernel change above).
- Data: no backfill. For the Pilot, console staff create the agreement and activate `core` for the first unit when
  data collection starts, then `finance` on its go-live day (target Tuesday 2027-01-05, semester 2), then the other units after
  a clean week (ST-19.3).
- The flag migration adds columns with defaults and a trigger; it is additive. Rollback: drop the trigger and the
  history table in a down migration; existing flag rows are untouched.
- Environments: development → staging → production (ADR 0011); staging seeds an agreement for the demo foundation.

## Open Questions

- [NON-BLOCKING] OQ-1: Grace period after an agreement's end date (for example while a renewal invoice is unpaid)? Default
  assumed: none; console staff extend the end date.
- [NON-BLOCKING] OQ-2: Does the quota count a student enrolled in two units of the foundation once or twice? Default assumed:
  once (distinct person); spec 0007 implements the count.
- [NON-BLOCKING] OQ-3: Should the principal see a warning 30 days before an activation ends? Default assumed: yes, as a
  v0.3.0 story with billing, using `entitlement.module_lapsed`'s sibling event to be defined then.
- [NON-BLOCKING] OQ-4: Should an exclusion constraint (extension `btree_gist`) replace the advisory-lock overlap check?
  Default assumed: no; an extension needs approval as a new dependency.

- [NON-BLOCKING] Release v0.3.0, for 0017. The trial activation contracts are built with spec 0017.
- [NON-BLOCKING] Release v0.3.0, for 0018. The coverage, paid grants and collection stages contracts are built with spec 0018.
- [NON-BLOCKING] Release v0.3.0, for 0019. The feature-specific activation contracts are built with spec 0019.
- [NON-BLOCKING] Release v0.3.0, for 0021. The exit agreement snapshot contracts are built with spec 0021.
- [NON-BLOCKING] Release v0.4.0, for 0023. The guardian channel-stop guard contracts are built with spec 0023.
- [NON-BLOCKING] Release v0.4.0, for 0024. The admission write guard contracts are built with spec 0024.
- [NON-BLOCKING] Release v0.4.0, for 0025. The mobile fee hint contracts are built with spec 0025.
- [NON-BLOCKING] Release v0.5.0, for 0028. The rollover write guard contracts are built with spec 0028.

## Changes

- 2026-12-05: first draft.

- 5 December 2026: aligned with specs 0002, 0007 and 0012 (shared console scope, core key, StudentCap and activation consumer).

- 5 December 2026: closed real-world gaps from external-systems (shared regional and deployment guards for finance activation).

- 5 December 2026: declared full data layouts (console replay schema, full flag base fields and shared outbox ownership).

- 6 December 2026: declared contracts requested by later specs (0017, 0018, 0019, 0021, 0023, 0024, 0025, 0028).

- 2026-12-07: Pilot cut: the student quota check and metering (FR-013–FR-015, BR-007, UX-004, `getStudentQuota`, `listQuotaChecks`, AC-013, AC-014, ST-05.5) move to a marked Release v0.3.0 section; module on and off stays v0.1.0.
- 2026-12-07: [ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Scheduler jobs: the 00:05 notices job became the `entitlement.notices` step of 0002's `reconcile` job; state still comes from dates at request time (BR-008).
- 2026-12-07: ADR 0020 Depends on: Depends on lists 0002, 0004 and 0005; 0007 and 0009 moved to Integrates with. ADR 0020 Event payloads: event payloads in snake_case.
- 2026-12-07: Pilot cut: the console flag screens (ST-05.8) move to v0.2.x as console work beyond what go-live needs.
- 2026-12-07: Summary for approval, numbered open questions and the stories' Release column added.
- 2026-12-07: the finance go-live target is Tuesday 2027-01-05 (ADR 0020 Pilot cut); AC-002, AC-005, AC-012 and Rollout follow.
- 2026-12-07: `entitlement.activation_scheduled` is published when an activation is created, and preparation operations pass before `startsOn` (FR-009, FR-016, Events, AC-002, AC-015), so a unit's custody accounts and opening balances can be prepared before go-live.

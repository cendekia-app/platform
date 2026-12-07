# Spec and API contract conventions

Every spec in this folder follows these rules, so that contracts written by different people (or agents) fit together
and the backend and web app can be built in parallel against the same contract. A spec may tighten a rule for its own
operations; it never loosens one. A rule that changes here changes for every spec that has not shipped.

## Delivery flow: contract first

```text
Spec (Draft) ──critic + human approval──▶ Spec (Approved)
   │
   ▼
Contract PR ── Huma operations with their request and response types, each handler returning 501;
   │           pnpm gen → openapi.yaml, @cendekia/api-client hooks, @cendekia/contracts zod schemas
   ├──────────────▶ Backend PR(s): migrations, domain, use cases, adapters, integration tests
   └──────────────▶ Web PR(s): screens built against mocks generated from the same openapi.yaml
                         │
                         ▼
                 Contract tests pass against the real handlers → flag on in staging → release
```

1. **The spec's Contract section is the design.** It names every operation, permission, schema, error and event.
2. **The contract PR makes it executable.** It turns the Contract section into Go types and `huma.Register` calls
   whose handlers return `501 Not Implemented`, then runs `pnpm gen`. Nothing else is in that PR, so it is quick to
   review, and once it merges the backend and web issues can start at the same time.
3. **The generated `openapi.yaml` is the source of truth after that** ([ADR 0005](../adrs/0005-openapi-from-go-code.md)).
   If building shows the contract is wrong, the spec and the Go types change in the same PR, and the PR description
   lists the change under "Contract change".
4. **Contract tests** check each operation's real HTTP responses (status, headers, body) against the generated
   schema. The web app parses responses with the zod schemas from `@cendekia/contracts`, so a drift fails a test on
   both sides.

## Spec structure

Copy [template.md](template.md). The sections `Objective`, `Non-Goals`, `Requirements` and `Acceptance Criteria`
and the `Status:` line are required. Requirement IDs are local to
a spec (`FR-001`); another spec refers to them as `0011/FR-003`.

| Prefix | Holds                                                                                               |
| ------ | --------------------------------------------------------------------------------------------------- |
| `FR-`  | Functional requirement in EARS form: "When …, the system shall …" / "If …, then the system shall …" |
| `BR-`  | Business rule stated as an invariant ("A ledger entry is never updated or deleted.")                |
| `NFR-` | Quality target with a number and who set it, or `threshold: unset` plus an open question            |
| `UX-`  | Observable behaviour of a screen (state, copy, accessibility)                                       |
| `AC-`  | Acceptance criterion, Given/When/Then, with `Covers:` listing every requirement it proves           |

Acceptance criteria use the [case matrix](../ROADMAP.md#case-matrix) (C1 happy path … C12 usability). Each AC names
its case in the title, `### AC-004: C4 tenancy: a forged unit header reads nothing`. Every requirement that takes
input, checks a permission or moves money has at least one negative AC.

Lanes set how much process a change gets: **Lane 2** for a new feature, several modules or a contract or
schema change; **Lane 3** for anything with money, authentication, authorization, children's personal data or
destructive data changes. A Lane 3 spec has a `Threat model` section. Every spec in v0.1.0 and v0.2.0 is Lane 3.

A spec is approved only by a named human: `Status: Approved by Fariz, 2026-12-10`. Silence is not approval.

## API conventions

### Paths and operations

- Base path `/api/v1/<module>`, added by `kernel/app`. A spec writes paths relative to it, with the module named in
  the table header.
- Resources are plural nouns in kebab-case: `/class-groups/{classGroupId}`. Path parameters are camelCase, named
  after the resource, and always IDs, never names or national numbers.
- A state change that is not a field edit is a POST to a verb under the resource:
  `POST /deductions/{deductionId}/approve`. It returns the resource in its new state.
- `operationId` is camelCase verb + noun, unique across the product: `listStudents`, `getStudent`, `createStudent`,
  `updateStudent`, `archiveStudent`, `approveDeduction`. The generated hooks use it (`useListStudents`).
- Tags: the module name. Summary: plain Indonesian (it appears in the API reference for schools). Description:
  English, one or two sentences.

### Tenancy and scope

- Tenant operations act on the unit in the `X-Unit-ID` header. The unit never appears in the path or body. The scope
  resolver refuses a unit the subject has no membership in (403 `no-membership`).
- Foundation-wide reads (board reports, guardian links) are separate operations under `/foundation/...` that take
  `X-Foundation-ID` and return rows only from units the subject may read. They never write.
- A record of another unit is `404 not-found`, never `403`: the response must not reveal that it exists.
- Console operations (Cendekia staff) live in their own module routes under `/console/...`, need the console role and
  are audited with the staff member as actor.

### Permissions

- Every operation declares exactly one permission `<module>.<resource>.<action>` (`finance.deposit.create`). Reads
  use `read`, writes use the verb. The spec's operation table lists it; `access` seeds the role → permission matrix
  from the specs ([spec 0005](0005-roles-and-permissions.md)).
- Relation rules (a homeroom teacher sees only their class) are part of the permission check, not the handler.
  The spec states the relation next to the permission: `finance.deposit.create (homeroom: own class)`.

### Data types

| Kind            | JSON                                                                 | Go                 | Notes                                                          |
| --------------- | -------------------------------------------------------------------- | ------------------ | -------------------------------------------------------------- |
| ID              | string, `format: uuid`, UUIDv7                                       | `value.ID`         | Server-generated; clients never send new IDs                   |
| Money           | integer, `format: int64`, rupiah, `minimum: 0` unless a signed delta | `value.Rupiah`     | Field name ends in `Amount` or is `amount`, `balance`, `total` |
| School day      | string, `format: date` (`2027-01-11`)                                | `value.Date` (new) | A calendar day in Asia/Jakarta                                 |
| Instant         | string, `format: date-time`, UTC with `Z`                            | `time.Time`        | Display converts to WIB/WITA/WIT per unit                      |
| Enum            | lowercase snake_case string                                          | named string type  | Clients treat an unknown value as "other"                      |
| Version         | integer `version`, starts at 1                                       | `int32`            | On every mutable resource                                      |
| Count           | integer `format: int32`, `minimum: 0`                                | `int32`            |                                                                |
| Text from users | string with `maxLength` and the no-control-characters pattern        | `string`           | Every string has a `maxLength`                                 |

- JSON field names are camelCase. `null` and an absent optional field mean the same; responses omit absent optionals.
- National identifiers (NISN, NIK, NPSN, NSM) are strings with a `pattern` from `@cendekia/core` validators.
- No floats anywhere in a contract.

### Collections

- Lists are cursor-paginated: `?limit=` (default 50, maximum 200) and `?cursor=`; the response is
  `{ "items": [...], "nextCursor": "..." }`, with `nextCursor` absent on the last page. Every list has a fixed,
  documented order that ends with `id` so pages never skip or repeat a row.
- Filters are query parameters named after the field (`?classGroupId=`, `?status=active`). Free-text search is
  `?q=` with `minLength: 2`, `maxLength: 100`.
- A list that a screen needs in full (purposes, levels) still paginates, with a higher default when the set is small
  by nature; the spec says so.

### Writes, idempotency and concurrency

- A POST that creates something or moves money takes `Idempotency-Key` (1–64 characters, `[A-Za-z0-9_-]`, one per
  form submission). The same key with the same body returns the first response with `Idempotent-Replayed: true`. The
  same key with a different body is `422 idempotency-key-reused`. Keys for money operations are kept for good; others
  for 7 days.
- Updates are `PATCH` with a JSON body of the fields to change and `If-Match: "<version>"`. A missing header is
  `428 precondition-required`; a stale version is `412 version-conflict` with the current version in the problem.
- Records with history are never deleted: they are archived (`POST /…/{id}/archive`), deactivated or reversed. Money
  is corrected only by a reversing entry ([ADR 0007](../adrs/0007-append-only-ledger.md)).

### Errors

Errors are RFC 9457 `application/problem+json`, the Huma error model:

```json
{
  "type": "https://cendekia.app/problems/day-locked",
  "title": "Kas hari ini sudah ditutup",
  "status": 409,
  "detail": "Transaksi baru dicatat untuk hari sekolah berikutnya.",
  "errors": [{ "location": "body.lines[3].amount", "message": "melebihi batas per setoran" }]
}
```

- `type` is `https://cendekia.app/problems/<code>`; `<code>` is a stable kebab-case slug the web app switches on.
  `title` is plain Indonesian for the user; `detail` and `errors[].message` never contain personal data, and
  `errors[].value` is never echoed for personal fields.
- Status codes: `400` malformed request; `401` not signed in; `403` the role lacks the permission
  (`forbidden`), the module is off (`module-not-active`) or lapsed and read-only (`module-read-only`); `404` not found
  or another unit's; `409` the resource's state forbids it (`day-locked`, `already-approved`); `412`/`428` version;
  `422` validation or a business rule (`insufficient-balance`); `429` rate limited.
- Each spec lists its own codes in an error table. Codes shared by every operation (`forbidden`, `not-found`,
  `validation-failed`, `module-not-active`, `module-read-only`, `version-conflict`, `precondition-required`,
  `idempotency-key-reused`, `no-membership`, `rate-limited`, `invalid-cursor`) are not repeated.
- `400 invalid-cursor`, title "Halaman data tidak valid. Muat ulang daftar.", is returned by every list whose `cursor`
  was not issued by that list, was issued for other filters, scope or unit, or has expired. It returns no rows, and
  the client starts again from the first page. A spec may list it in an operation's error cell but never redefines
  its status or title.

### Files, documents and long work

- Uploads: `POST /uploads` returns a presigned R2 URL valid 10 minutes and an upload ID; the client then sends the
  upload ID in the resource's body. Size and type limits are in the spec.
- Generated PDFs (receipts, passbooks, reports): `GET` with `Accept: application/pdf` when it renders in under
  2 seconds; otherwise a job.
- Long work (imports, exports, reports over a year): `POST` returns `202` with a job resource
  `{ id, status: queued|running|succeeded|failed, progress, resultUrl }`; `GET /jobs/{jobId}` polls it. Result URLs
  are presigned and expire after 15 minutes.

### Events

- Name: `<module>.<entity>_<past_verb>` (`finance.deposit_created`), declared in the module's `events.go` with a
  versioned payload type (`DepositCreatedV1`). Adding a field is a minor change; removing or renaming one is a new
  version, published alongside the old until no consumer reads it.
- Payloads are JSON with snake_case fields (they live in the outbox, not in the HTTP contract) and carry IDs,
  amounts and the unit, never names or contact details; a consumer that needs a name asks the
  owner's contract.
- Delivery is at least once through the outbox; every consumer records what it handled with `event.Once`.
- The spec's Events table lists each event, when it is published, its payload and its known consumers.

### Audit, entitlement and flags

- Every write records an audit entry through the `audit` contract in the same transaction: actor, role, unit,
  action (the permission), target, source (IP, user agent) and old → new values for changed fields
  ([spec 0009](0009-audit-and-privacy.md)). Reads of sensitive personal data are logged the same way.
- Every operation of a paid module checks entitlement through `entitlement`'s contract: off → `403
  module-not-active`; lapsed → reads work, writes `403 module-read-only`.
- Unfinished flows ship behind a flag named `<module>.<flow>` ([ADR 0013](../adrs/0013-feature-flags-in-postgres.md)).
  Flags are for rollout only, never for a school's policy, which belongs in `setting`
  ([spec 0010](0010-settings-and-numbering.md)).

## How a spec writes its contract

Under `## Contract`, in this order:

1. **Operations**: one table per module.

   | Operation          | Method and path             | Permission                  | Idempotency | Success | Errors (codes)         | Covers         |
   | ------------------ | --------------------------- | --------------------------- | ----------- | ------- | ---------------------- | -------------- |
   | `createWithdrawal` | `POST /savings/withdrawals` | `finance.withdrawal.create` | key         | 201     | `insufficient-balance` | FR-004, BR-002 |

2. **Schemas**: one fenced `yaml` block of OpenAPI 3.1 schemas under `components.schemas`, with every constraint
   (`required`, `maxLength`, `minimum`, `format`, `enum`, `pattern`). These become the Go struct tags in the contract
   PR, field for field.
3. **Errors**: the spec's own problem codes, status, Indonesian title and when each is returned.
4. **Events**: published and consumed, with payload schemas in the same `yaml` style.
5. **Contracts with other modules**: Go functions in `contract.go` that other modules call, as signatures, and the
   contracts this spec consumes from other specs.

## Issues and pull requests

- Each epic (`EP-nn`) is a GitHub issue of type Epic in its release milestone, linked to its spec. Each story
  (`ST-nn.m`) is a sub-issue of type Story; its body lists the ACs it delivers and its tasks as a checklist.
- A spec's stories always start with `Contract` (the 501 stubs), followed by backend and web stories that depend
  only on it.
- One PR closes one story (`Closes #123`), names the spec and the ACs it proves, and pastes each check's result.
  The reviewer checks the diff against those ACs ([review criteria](../ROADMAP.md#definition-of-done-a-story-is-done-when)).

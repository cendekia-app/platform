# 0027. Search and task inbox

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.4.0
Epics: EP-33
Modules: search, auth, org, access, entitlement, people, roster, finance, importer, admission, audit, notify
Depends on: 0001 (savings and receipts), 0003–0009 (identity, tenancy, permissions, entitlements, people and roster, imports, audit and privacy), 0012–0013 (custody and debit tasks), 0015 (notices), 0019–0020 (fee receipts and payments), 0024 (admissions)
Updated: 2026-12-05

## Summary for approval

- **Decides:** staff get one search box for people and financial records in the selected unit and one inbox for work
  they can act on. The inbox is the roadmap's shared approvals inbox: it gathers every module's maker-checker tasks,
  each decided on the owner's screen under 0005's same-person rule. Owner events keep it current; a nightly
  `reconcile` step repairs it.
- **Leaves out:** foundation-wide search, guardian search, approving from the inbox, registry queries.
- **Assumed defaults a reviewer may strike:** 90 days of assignment history; the legacy savings task list keeps its
  kinds.
- **Risks:** exact NISN lookup of children (off until each controller approves, BLOCKING).
- **Release split:** every story is v0.4.0. 0029 adds two task kinds in v0.5.0.

## Objective

Give school staff one search box for people and financial records in the selected unit and one inbox for work they can
act on. At release acceptance, each result opens the corresponding owner screen within the caller's scope, and each
of the five task families appears within two minutes of becoming actionable in a healthy environment.

## Evidence and assumptions

- The Pilot yayasan runs three units and needs to trace cash between the people who handle it. Treasurers close each
  unit's cash day. Unit membership and read-only board access follow 0004 and 0005.
  [PRD](../../PRD.md) · [EP-33](../ROADMAP.md#v040-daily-operations--next)
- Operators resolve semester-specific rombel and identifier discrepancies in Dapodik and Verval PD. Madrasah operators
  work in EMIS and validate the reporting unit and BAP. NIS is local, NISN is a national pupil identifier, and NPSN
  and NSM identify units under separate registries. Search uses the local record and leaves official corrections to
  the operator. [Dapodik, Verval PD and EMIS](../architecture/external-systems.md#dapodik)
- UU 27/2022 art. 4 classifies children's data as specific personal data. Arts. 20, 25 and 34 drive purpose limitation,
  child-specific processing and high-risk assessment. Authority and consent decisions stay with the controllers and
  owner workflows under 0007 and 0009. Art. 46 governs incident notification.
  [Regulatory coverage](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- A numbered kuitansi proves a recorded collection. A VA can identify a payer or bill, and a dynamic QRIS reference
  identifies a payment attempt. The school checks capture, allocation and settlement as separate facts.
  [Payment rails](../architecture/external-systems.md#banks-virtual-accounts-qris-and-gateways)
- Permendikdasmen 3/2025 and local guidance govern SPMB. Kemenag issues separate PMB guidance for madrasah. The unit's
  approved intake rules govern evidence, waves and deadlines. [SPMB and PMB](../architecture/external-systems.md#spmb-and-kemenag-pmb)
- Assumption: unit-by-unit lookup meets release needs. Consolidated search would require a foundation read and
  disclosure design.

## Non-Goals

- Foundation-wide lookup, guardian search, public applicant search, console and support-grant search.
- Direct queries to government registries or payment providers, upstream corrections, and linking records by name.
- Issuing receipts, creating fees, moving money, reviewing evidence or approving work from the inbox. Owners retain
  their decisions, maker-checker controls and money rules. This inbox is the shared approvals inbox of the roadmap: it
  gathers every module's maker-checker tasks, each decided on the owner's screen under 0005's shared rule
  (`422 same-person-refused`).
- Editing owner deadlines or exporting search hits and task assignments. Reports and exports stay with the owners.

## Requirements

- FR-001: When authorised staff or a board reader submits a lookup in the selected unit, the system shall search
  permitted student, guardian, staff, receipt and transaction sources and return cursor-paginated owner records.
  [EP-33](../ROADMAP.md#v040-daily-operations--next) · [0004](0004-organisation-and-tenancy.md)
- FR-002: When an operator searches by NIS or NISN, the system shall use exact text equality within the unit,
  preserve leading zeros and display only a masked suffix. When a caller uses text mode, the system shall match
  names, school-issued receipt numbers or supported local transaction IDs. [Identifier practice](../architecture/external-systems.md#dapodik)
- FR-003: When a staff member filters pupils by academic period, the system shall use the pupil's owner placement
  in that year and semester. When no period is selected, it shall show the current placement where available
  and include locally readable historical records. [Dapodik and EMIS](../architecture/external-systems.md#dapodik) · [0007](0007-school-structure-and-people.md)
- FR-004: If an owner authorisation check fails, then the system shall refuse the scope or omit the record before
  matching and paging. Apply membership, owner read permission, record relation and required processing authority. When the owner
  masks a field, search shall apply at least the same restriction. [UU PDP coverage](../architecture/external-systems.md#5-regulations-and-required-spec-coverage) · [0005](0005-roles-and-permissions.md)
- FR-005: When an owner event signals a change or reconciliation detects due or pending work, the system shall refresh
  tasks for deduction approval, handover, import commit, day close and admissions. When an owner phase ceases to be
  actionable, the system shall remove it from the pending list. [0012](0012-cash-custody-and-daily-close.md) · [0013](0013-deductions-approval-and-withdrawals.md) · [0008](0008-import-and-export.md) · [0024](0024-admissions-spmb.md)
- FR-006: When eligible staff reads the inbox, the system shall filter by assignment and kind, show the current
  owner deadline or no deadline, and link to the authorised owner action. When reading or assigning a task, it
  shall check current scope, source state and eligibility. [0005](0005-roles-and-permissions.md)
- FR-007: When eligible staff changes an assignment, the system shall validate it and conditionally update its version.
  Staff may claim or release their own work, and an eligible operator or principal may delegate it.
  If an assignee becomes ineligible, then the system shall restore the task to the pool during reconciliation
  and suppress delivery to the former assignee on the next authorisation check. [0005](0005-roles-and-permissions.md)
- FR-008: When a task notice is due, the system shall enqueue one neutral in-app notice per currently eligible recipient.
  Notices cover opening without an owner action notice, delegation to another staff member and a due reminder.
  [0015](0015-notifications.md) · [UU PDP coverage](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- FR-009: If a source lacks entitlement, then the system shall omit its rows and pause notices. If its entitlement
  lapses, then the system shall allow authorised reads, show tasks as read-only and refuse assignment and notices.
  If Core is inactive or lapsed, then the system shall apply the Core gate to all operations. [0006](0006-entitlement-and-feature-flags.md)
- FR-010: When returning sensitive hits, tasks or assignees, the system shall audit the returned IDs by resource type
  before responding. When an assignment changes, the system shall record the change in the same transaction. [0009](0009-audit-and-privacy.md)
- FR-011: If an internal owner query or the sensitive-read audit fails, then the system shall return a retryable problem
  without partial results. If a government, payment or email service is unavailable, then search and the inbox shall
  continue from committed local state. [Local integrations](../architecture/external-systems.md#dapodik) · [Payment rails](../architecture/external-systems.md#banks-virtual-accounts-qris-and-gateways)

### User experience requirements

- UX-001: When a user enters a unit, the shell shall expose "Cari" and, for eligible staff, "Kotak tugas". On a unit
  switch or sign-out, it shall clear search input, results, cursors, tasks and assignment state and discard late responses.
- UX-002: When a user searches, the box shall show "Cari siswa, wali, staf, kuitansi, atau transaksi", submit by Enter
  or "Cari", and show "Tidak ada hasil" for an empty page. Pupil results shall show the permitted rombel label.
  The UI shall display rupiah with Indonesian formatting and masked identifiers as received.
- UX-003: When a user opens the inbox, it shall show "Untuk saya", "Belum ditugaskan" and, for eligible delegators,
  "Semua tugas yang dapat saya tangani". A row shall show the action label, unit and due date with time in WIB
  or "Tanpa tenggat", with "Lewat tenggat" or "Hanya lihat" where applicable. The initial view combines pooled
  and own tasks. An empty view shall show "Tidak ada tugas yang menunggu".
- UX-004: If the connection drops, then the current tab shall keep input in memory and offer "Coba lagi". If
  the assignment version changed, then it shall reload the task and show "Tugas sudah berubah. Periksa lagi
  sebelum menyimpan." If a task is gone, then it shall return to the inbox with "Tugas sudah tidak tersedia".

## Business Rules

- BR-001: While a subject uses a selected unit, the system shall preserve that boundary across sources, tasks, cursors,
  notices and detail links, including within one yayasan. [0004](0004-organisation-and-tenancy.md)
- BR-002: When formatting a result, the system shall use only the fields in the result schema. It shall omit government
  identifiers except the permitted masked NISN suffix, contacts, addresses, evidence, authority records, photos, PINs,
  bank references, VA numbers and QR payloads. [UU PDP coverage](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- BR-003: When finance returns a hit, the system shall show only the permitted owner-recorded amount as a non-negative
  integer in rupiah. It shall retain the owner's reversal status and separate recorded receipts from captures in
  suspense, provider attempts and unverified deposit slips. Fee authority remains in 0019, including restrictions on
  public-school and committee collections under Permendikbud 75/2016.
  [School finance](../architecture/external-systems.md#5-regulations-and-required-spec-coverage) · [0020](0020-payment-collection.md)
- BR-004: When projecting or assigning work, the system shall preserve the owner's action permission, maker-checker
  rule, current state and target relation. Assignment shall grant no owner permission, block no independently
  authorised owner action and write no owner decision or ledger entry.
  [0012](0012-cash-custody-and-daily-close.md) · [0013](0013-deductions-approval-and-withdrawals.md)
- BR-005: When evaluating a deadline or academic period, the system shall use the owner's business date and policy
  in force, with date boundaries in Asia/Jakarta. The school year runs July–June, with semester ganjil in
  July–December and genap in January–June. Day close follows finance's posting calendar, including school Saturdays
  when configured. [0007](0007-school-structure-and-people.md) · [0012](0012-cash-custody-and-daily-close.md)
- BR-006: When handling duplicate, delayed or out-of-order delivery, the system shall re-read owner state, keep
  an unchanged task's version, and avoid duplicate tasks, assignments and notices. [Event conventions](conventions.md#events)
- BR-007: When handling lookup or routing data, the system shall keep queries, names, contacts and identifiers
  out of telemetry, web page URLs, audit changes, events and notices. Opaque application IDs may identify audited
  targets and task links. Ingress shall redact API query parameters and responses shall use private, no-store caching.
  [0009](0009-audit-and-privacy.md) · [UU PDP coverage](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

## Quality Requirements

- NFR-001: When a healthy staging unit with 1,000 pupils, 20,000 financial records and 50 pending tasks receives
  10 concurrent staff sessions, the system shall serve first pages of 50 items at p95 within 700 ms, including
  authorisation and audit. Threshold proposed by this draft for EP-33.
- NFR-002: When work becomes actionable or closes, the system shall converge within 120 seconds in healthy
  staging at the NFR-001 load, including reconciliation without an event. A closed task shall be suppressed on the
  next owner-checked read. Threshold proposed by this draft for EP-33.
- NFR-003: When searching, the system shall cap requests at 30 per minute per subject and unit, including at most
  10 exact identifier attempts within that budget. It shall return `429 rate-limited` with `Retry-After`. Thresholds
  proposed by this draft for enumeration resistance.
- NFR-004: When rendered at 360 CSS pixels, search and inbox shall have zero horizontal scrolling, keyboard
  focus and named controls, and zero serious or critical accessibility violations in staging. Width proposed by
  this draft for ROADMAP C12.

## User Experience

On the task detail screen, label self-assignment "Ambil tugas", release "Lepas tugas" and delegation
"Tugaskan petugas". Keep the owner action primary and label it "Buka tugas". If the task has no writable
owner action, offer the readable owner record when it exists.

## Contract

### Operations (`search`)

| Operation                   | Method and path                 | Permission                                                  | Idempotency | Success                | Errors (codes)                                                   | Covers                       |
| --------------------------- | ------------------------------- | ----------------------------------------------------------- | ----------- | ---------------------- | ---------------------------------------------------------------- | ---------------------------- |
| `searchUnitRecords`         | `GET /results`                  | `search.result.read` (owner read and relation)              | —           | 200 `SearchResultPage` | `invalid-cursor`, `search-unavailable`, `audit-unavailable`      | FR-001–FR-004, FR-009–FR-011 |
| `listInboxTasks`            | `GET /tasks`                    | `search.task.read` (owner action and assignment visibility) | —           | 200 `InboxTaskPage`    | `invalid-cursor`, `search-unavailable`, `audit-unavailable`      | FR-005–FR-006, FR-009–FR-011 |
| `getInboxTask`              | `GET /tasks/{taskId}`           | `search.task.read` (owner action and assignment visibility) | —           | 200 `InboxTask`        | `search-unavailable`, `audit-unavailable`                        | FR-006, FR-009–FR-011        |
| `listInboxTaskAssignees`    | `GET /tasks/{taskId}/assignees` | `search.task.read` (eligible delegator only)                | —           | 200 `TaskAssigneePage` | `invalid-cursor`, `search-unavailable`, `audit-unavailable`      | FR-006–FR-007, FR-009–FR-011 |
| `updateInboxTaskAssignment` | `PATCH /tasks/{taskId}`         | `search.task.update` (owner action and assignment rule)     | If-Match    | 200 `InboxTask`        | `assignee-ineligible`, `search-unavailable`, `audit-unavailable` | FR-006–FR-011                |

Tag all operations `search`. Summaries in order are "Cari data unit", "Lihat daftar tugas", "Lihat tugas",
"Pilih petugas", and "Ubah penugasan". Descriptions in order are "Find readable records in the selected unit.",
"List pending work visible to the caller.", "Read current task routing.", "List staff eligible to act on the
task.", and "Claim, release or delegate the task." Every operation takes `UnitHeader`. Search and task listing
use `SearchQuery` and `TaskQuery` respectively. Task detail, candidates and assignment use `TaskPath`, with
`AssigneeQuery` on candidates. Assignment takes `IfMatchHeader` and body `UpdateTaskAssignment`. GET has no body.

Seed `search.result.read` for operator, treasurer, teller, homeroom teacher, principal and board reader. Seed
`search.task.read` and `search.task.update` for operator, treasurer, teller and principal. The admissions owner also checks its own reviewer eligibility. Guardian and console roles and support grants get none. A board reader uses the
unit switcher with their unit read-only membership. No foundation endpoint.

Normalise text names and receipt numbers with NFC, trimmed and collapsed whitespace, and case-insensitive comparison.
Reject a normalised query shorter than two or longer than 100 characters. Every name query token must match
a name token prefix in any order. Receipt numbers match a literal prefix.
Transaction IDs match a full UUID of a supported local transaction record. Escape wildcard characters. Exact NIS or
NISN compares the whole trimmed string in the owner format, with NISN exactly ten digits and NIS 2–20 characters
for search. Require `kind=student` and the operator role for these modes. Ordinary numeric text does not match
either identifier. Academic filters must occur together with `kind=student`.
`schoolYearStart=2026&semester=genap` means January–June 2027. Invalid combinations return `422 validation-failed`,
and use of exact identifier mode without operator role returns `403 forbidden`.

Search order is kind in schema order, then resource code ascending, then UUID ascending. Task order is `createdAt ASC, id ASC`, and candidates sort by staff ID ascending.
The default task filter `available` includes pooled and own tasks. `mine` and `unassigned` select the indicated
subsets. `all` includes others' tasks only where the actor can delegate, and is forbidden outside the operator
and principal roles. Pages check for one additional eligible row. Cursors expire after five minutes and bind subject,
unit, operation, target where present, query and filters. Recheck access on every page. Restart to see new matches
inserted before the cursor.

Direct requests for invisible, closed or disabled-owner tasks return `404 not-found`. For a visible task with a
lapsed owner, GET returns `readOnly: true`, candidate list is empty, and PATCH returns `403 module-read-only`.
Changing another assignee requires eligible delegation. For valid and authorised updates to a writable task, a stale
version returns `412 version-conflict` with current `version`; missing `If-Match` returns `428 precondition-required`.
Use a strong quoted positive int32 as the ETag on task detail and PATCH responses. PATCH never creates work.

### Schemas

```yaml
components:
  schemas:
    Id: { type: string, format: uuid, maxLength: 36 }
    Instant: { type: string, format: date-time, maxLength: 35 }
    SchoolDate: { type: string, format: date, maxLength: 10 }
    UnitHeader:
      type: object
      required: [X-Unit-ID]
      properties:
        X-Unit-ID: { $ref: "#/components/schemas/Id" }
    IfMatchHeader:
      type: object
      required: [If-Match]
      properties:
        If-Match: { type: string, maxLength: 12, pattern: '^"[1-9][0-9]{0,9}"$' }
    Version: { type: integer, format: int32, minimum: 1 }
    Limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
    Cursor: { type: string, minLength: 1, maxLength: 768, pattern: "^[A-Za-z0-9_-]+$" }
    SearchKind:
      { type: string, maxLength: 11, enum: [student, guardian, staff, receipt, transaction] }
    SearchQuery:
      type: object
      additionalProperties: false
      required: [q]
      dependentRequired:
        schoolYearStart: [semester]
        semester: [schoolYearStart]
      allOf:
        - if:
            required: [match]
            properties:
              match: { enum: [nis, nisn] }
          then:
            required: [kind]
            properties:
              kind: { const: student }
        - if: { required: [schoolYearStart] }
          then:
            required: [kind]
            properties:
              kind: { const: student }
      properties:
        q: { type: string, minLength: 2, maxLength: 100, pattern: '^[^\x00-\x1F\x7F]+$' }
        kind: { $ref: "#/components/schemas/SearchKind" }
        match: { type: string, maxLength: 4, enum: [text, nis, nisn], default: text }
        schoolYearStart: { type: integer, format: int32, minimum: 1900, maximum: 9998 }
        semester: { type: string, maxLength: 6, enum: [ganjil, genap] }
        limit: { $ref: "#/components/schemas/Limit" }
        cursor: { $ref: "#/components/schemas/Cursor" }
    ResultResource:
      type: string
      maxLength: 22
      enum:
        [student, guardian, staff, savings_receipt, fee_receipt, savings_deposit, gateway_payment]
    SearchResult:
      type: object
      additionalProperties: false
      required: [id, kind, resource, title]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        kind: { $ref: "#/components/schemas/SearchKind" }
        resource: { $ref: "#/components/schemas/ResultResource" }
        title: { type: string, maxLength: 200, pattern: '^[^\x00-\x1F\x7F]+$' }
        classLabel: { type: string, maxLength: 80, pattern: '^[^\x00-\x1F\x7F]+$' }
        identifierMasked: { type: string, maxLength: 6, pattern: "^[*]{4}[0-9A-Za-z]{1,2}$" }
        schoolDate: { $ref: "#/components/schemas/SchoolDate" }
        amount: { type: integer, format: int64, minimum: 0 }
        financeState: { type: string, maxLength: 9, enum: [recorded, reversed, suspense] }
    SearchResultPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/SearchResult" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    TaskKind:
      type: string
      maxLength: 24
      enum: [
          deduction_approval,
          handover_count,
          handover_resolution,
          import_commit,
          day_close_create,
          day_close_lock,
          admission_review,
          admission_conversion,
          payout_batch_approval, # from v0.5.0, for 0029
          payout_unclaimed, # from v0.5.0, for 0029
        ]
    TaskPath:
      type: object
      additionalProperties: false
      required: [taskId]
      properties:
        taskId: { $ref: "#/components/schemas/Id" }
    TaskQuery:
      type: object
      additionalProperties: false
      properties:
        kind: { $ref: "#/components/schemas/TaskKind" }
        assignment:
          {
            type: string,
            maxLength: 10,
            enum: [available, mine, unassigned, all],
            default: available,
          }
        limit: { $ref: "#/components/schemas/Limit" }
        cursor: { $ref: "#/components/schemas/Cursor" }
    AssigneeQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { $ref: "#/components/schemas/Limit" }
        cursor: { $ref: "#/components/schemas/Cursor" }
    TaskAssignee:
      type: object
      additionalProperties: false
      required: [staffId, displayName]
      properties:
        staffId: { $ref: "#/components/schemas/Id" }
        displayName: { type: string, maxLength: 200, pattern: '^[^\x00-\x1F\x7F]+$' }
    TaskAssigneePage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/TaskAssignee" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    InboxTask:
      type: object
      additionalProperties: false
      required: [id, kind, createdAt, overdue, readOnly, canAssign, version]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        kind: { $ref: "#/components/schemas/TaskKind" }
        targetId: { $ref: "#/components/schemas/Id" }
        businessDate: { $ref: "#/components/schemas/SchoolDate" }
        createdAt: { $ref: "#/components/schemas/Instant" }
        dueAt: { $ref: "#/components/schemas/Instant" }
        assigneeStaffId: { $ref: "#/components/schemas/Id" }
        overdue: { type: boolean }
        readOnly: { type: boolean }
        canAssign: { type: boolean }
        version: { $ref: "#/components/schemas/Version" }
    InboxTaskPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/InboxTask" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    UpdateTaskAssignment:
      oneOf:
        - type: object
          additionalProperties: false
          required: [mode]
          properties:
            mode: { type: string, const: pool, maxLength: 4 }
        - type: object
          additionalProperties: false
          required: [mode, staffId]
          properties:
            mode: { type: string, const: staff, maxLength: 5 }
            staffId: { $ref: "#/components/schemas/Id" }
    SearchProblem:
      type: object
      required: [type, title, status]
      properties:
        type: { type: string, format: uri, maxLength: 200 }
        title: { type: string, maxLength: 200 }
        status: { type: integer, format: int32, minimum: 400, maximum: 599 }
        detail: { type: string, maxLength: 500 }
        version: { $ref: "#/components/schemas/Version" }
        errors:
          type: array
          maxItems: 20
          items:
            type: object
            required: [location, message]
            properties:
              location: { type: string, maxLength: 100 }
              message: { type: string, maxLength: 200 }
```

The web routes `resource` and `id` to the owner detail screen backed by the GET operation below. Unknown values
use "Data lainnya" or "Tugas lainnya" without a link. Only pupil results can include `classLabel` and
`identifierMasked`. NISN shows four asterisks and its last two digits. NIS shows four asterisks and up to two
ASCII alphanumerics, hiding at least one original character. Omit the suffix when none can safely be shown.
Date, amount and finance state apply only to financial results. Use the posted or issue date, and show a
permitted amount only when all components it represents are readable. `suspense` is for a verified gateway
capture, which remains a transaction. Titles are the permitted name, school receipt number, "Setoran tabungan"
or "Pembayaran daring". Render text as text. Deduplicate only repeated pairs of resource and record ID.

Task links take `targetId` except `day_close_create`, which opens the finance day-close form with the
`businessDate` preselected. `day_close_lock` includes both fields. `canAssign` reflects permission to make
at least one assignment change now. Errors use `application/problem+json`. Include the current version for a
version conflict. Only use generic validation messages, with no re-echoed input.

#### Search sources

| Resource          | Owner operation and permission                           | Filter and display rule                                                                                                                                           |
| ----------------- | -------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `student`         | 0007 `getStudent`, `people.student.read`                 | Active or historical locally readable pupil. Apply current relation and owner-approved period placement.                                                          |
| `guardian`        | 0007 `getGuardian`, `people.guardian.read`               | Active linked guardian of a readable child in the selected unit. Apply class relation per eligible link and return the guardian once.                             |
| `staff`           | 0007 `getStaff`, `people.staff.read`                     | In-scope staff with current unit assignment, using permitted display name.                                                                                        |
| `savings_receipt` | 0001 `getReceipt`, `finance.receipt.read`                | Local numbered savings and correction receipts, restricted to own class where applicable. Preserve original and correcting receipt as distinct records.           |
| `fee_receipt`     | 0019 `getFeeReceipt`, `finance.fee_receipt.read`         | Numbered fee receipts including reversed receipts. Teller sees own receipts only.                                                                                 |
| `savings_deposit` | 0001 `getDeposit`, `finance.deposit.read`                | Committed deposits by local deposit ID, homeroom restricted to own class. Omit batch total for a partially readable record.                                       |
| `gateway_payment` | 0020 `getGatewayPayment`, `finance.gateway_payment.read` | Verified local captures by local payment ID, following owner-read and optional payment-flow checks. A provider-only or unverified attempt is outside this source. |

### Errors

| Code                  | Status | Title (shown to users)                   | When                                                                             |
| --------------------- | ------ | ---------------------------------------- | -------------------------------------------------------------------------------- |
| `assignee-ineligible` | 422    | Petugas tidak dapat menangani tugas ini  | Assignee ID unknown, outside the unit or ineligible. Same response in each case. |
| `search-unavailable`  | 503    | Data belum dapat dimuat. Coba lagi.      | Required internal read or assignment dependency failed. Return `Retry-After: 5`. |
| `audit-unavailable`   | 503    | Data belum dapat ditampilkan. Coba lagi. | Required audit failed as in 0009, with task write rollback.                      |

### Events

| Event                            | Published when                                                                  | Payload                   | Consumers                                      |
| -------------------------------- | ------------------------------------------------------------------------------- | ------------------------- | ---------------------------------------------- |
| `search.task_assignment_changed` | Effective claim, delegation, release or eligibility-driven unassignment commits | `TaskAssignmentChangedV1` | None in v0.4.0. Notices use the 0015 contract. |

```yaml
components:
  schemas:
    TaskAssignmentChangedV1:
      type: object
      additionalProperties: false
      required: [schema_version, unit_id, task_id, version, reason]
      properties:
        schema_version: { type: integer, const: 1 }
        unit_id: { type: string, format: uuid, maxLength: 36 }
        task_id: { type: string, format: uuid, maxLength: 36 }
        version: { type: integer, format: int32, minimum: 1 }
        reason:
          { type: string, maxLength: 17, enum: [claimed, delegated, released, eligibility_lost] }
        previous_staff_id: { type: string, format: uuid, maxLength: 36 }
        assignee_staff_id: { type: string, format: uuid, maxLength: 36 }
```

| Consumed event                    | Owner payload                 | Refresh scope                                                     |
| --------------------------------- | ----------------------------- | ----------------------------------------------------------------- |
| `finance.deduction_requested`     | 0013 `DeductionRequestedV1`   | Recheck each deduction ID in the batch                            |
| `finance.deduction_approved`      | 0013 `DebitDecidedV1`         | Recheck request ID                                                |
| `finance.deduction_declined`      | 0013 `DebitDecidedV1`         | Recheck request ID                                                |
| `finance.deduction_expired`       | 0013 `DebitDecidedV1`         | Recheck request ID                                                |
| `finance.handover_submitted`      | 0012 `HandoverSubmittedV1`    | Recheck count and resolution phases for handover ID               |
| `finance.handover_disputed`       | 0012 `HandoverDisputedV1`     | Recheck both phases for handover ID                               |
| `finance.handover_closed`         | 0012 `HandoverClosedV1`       | Recheck both phases for handover ID                               |
| `finance.day_closed`              | 0012 `DayClosedV1`            | Recheck both day-close phases by business date                    |
| `importer.import_committed`       | 0008 `ImportCommittedV1`      | Recheck the import, using the owner's snake_case payload          |
| `admission.application_submitted` | 0024 `ApplicationSubmittedV1` | Recheck review and conversion for the application                 |
| `admission.application_withdrawn` | 0024 `ApplicationWithdrawnV1` | Recheck both application phases                                   |
| `admission.application_converted` | 0024 `ApplicationConvertedV1` | Recheck both application phases                                   |
| `access.membership_changed`       | 0005 `MembershipChangedV1`    | Recheck task assignments and pending notices in the affected unit |

The listed owner schemas are used unchanged. Validate the payload's unit against the trusted event scope where a
unit is present. Use event contents to select records for refresh, then fetch current owner state. Ignore payload
amounts and external identifiers. There are no declared opening events for ready imports, unclosed business
days or accepted admissions offers in these owner contracts. Reconciliation discovers those rows and picks up
owner transitions without a declared event, including cancellation or return for correction.

### Module contracts

#### Module contracts exposed

Publish the event type above in `search/events.go`. There is no cross-module application write in
`search/contract.go`. The following interfaces live in `kernel/discovery` so owners register independent
implementations without importing `search`. Public types carry masked DTOs or opaque references. Search
and each provider declare the applicable dependencies in their own manifests.

```go
type SearchQuery struct {
    Q, Match, Kind, Semester string
    SchoolYearStart int32
    AfterID value.ID
    AfterResource string
    Limit int32
}
type Hit struct {
    ID value.ID
    Kind, Resource, Title string
    ClassLabel, IdentifierMasked string
    SchoolDate *value.Date
    Amount *value.Rupiah
    FinanceState string
}
type RecordSource interface {
    SearchRecords(ctx context.Context, q SearchQuery) ([]Hit, error)
}

type TaskKey struct {
    Kind string
    Key string // UUID text, or YYYY-MM-DD for either day-close phase
}
type PendingTask struct {
    Key TaskKey
    Generation string // stable opaque owner token, at most 80 characters
    TargetID *value.ID
    BusinessDate *value.Date
    OpenedAt time.Time
    DueAt *time.Time
}
type TaskSource interface {
    PendingTasks(ctx context.Context, after *TaskKey, limit int32) ([]PendingTask, error)
    ObserveTask(ctx context.Context, tx pgx.Tx, key TaskKey, lock bool) (*PendingTask, error)
    CanActOnTask(ctx context.Context, tx pgx.Tx, key TaskKey, staffID value.ID) (bool, error)
    TaskActors(ctx context.Context, tx pgx.Tx, key TaskKey, after value.ID, limit int32) ([]value.ID, error)
}
```

Register one record source per result resource and one task source per task owner. Every method uses the tenant
in context and operates only within that owner. Record sources enforce eligibility, query and masking before
limiting, using the owner detail relation and a query plan scoped to the selected unit. The provider returns
`ErrForbidden` for absent owner role permission, mapped to an omitted source. Other errors fail the page.
Resolve the academic placement through roster in the selected unit. Search merges bounded source pages in the documented order. For a later resource pass zero as `AfterID`.
Use the cursor ID only within the cursor resource.

Owner task scans run under current-unit worker scope. `PendingTasks` returns ordered pending instances by
`(kind,key)`, up to 200 per page. `ObserveTask` returns nil when the phase is absent or no longer pending.
With `lock=true` it serialises against the owner transition, including the owner's posting calendar lock for
a date-based close. Every call takes the transaction for its own scope where supplied. `CanActOnTask` is an
owner-owned eligibility decision for the supplied staff ID, applying current membership, identity, underlying
action permission, relation, privacy and maker-checker constraints without evaluating paid entitlement twice.
Preconditions such as funding, PIN, evidence or a fresh count stay with the action. Candidate pagination
`TaskActors` uses that same decision and ascending staff ID. Each owner's adapter defines a generation for a
new actionable episode, stable through changes within an episode. A new deduction or handover phase can use the
original record and phase, import uses the current ready preview revision, admissions review uses the submitted
evidence revision, conversion uses the accepted offer identity, and day close uses the phase and date. A corrected
or retired source identifier never reactivates an old task. Re-evaluate expired, temporary action blockers
in the owner. For example, an unresolved handover postpones a day-close action and does not retire the
day-close episode. If the same still-pending episode is temporarily blocked, hide it and re-use its task
ID when eligible again. In this case `ObserveTask` returns the existing episode, and `CanActOnTask` and
`TaskActors` return no eligible staff until the blocker clears. `PendingTasks` may include that episode
only if its independent activation condition has occurred.

#### Module contracts consumed

| Owner                       | Signature or declaration                                                                                                                                                                                                                                                                        | Use                                                                                                                                               |
| --------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| 0003 auth                   | `Subject(ctx context.Context) (AccountID, bool)`                                                                                                                                                                                                                                                | Signed-in subject for permission, cursor and limits                                                                                               |
| 0004 org                    | `Unit(ctx context.Context, id UnitID) (UnitInfo, error)`                                                                                                                                                                                                                                        | Current unit identity and neutral notice label                                                                                                    |
| 0005 access                 | `CurrentStaff(ctx context.Context) (value.ID, error)`, `Can(ctx context.Context, permission string, target Target) error`, `HoldersOf(ctx context.Context, permission string, target Target) ([]value.ID, error)`, `MembershipsOf(ctx context.Context, account value.ID) ([]Membership, error)` | Actor, role and relation seed, candidate calculation in owners. Candidate checks also apply owner action-specific exclusions.                     |
| 0006 entitlement            | `Check(ctx context.Context, module string, write bool) error`                                                                                                                                                                                                                                   | Core and owner checks at read, mutation and delivery                                                                                              |
| 0007 people                 | `Staff(ctx context.Context, id StaffID, on value.Date) (StaffInfo, error)`                                                                                                                                                                                                                      | Eligible staff names only for current-unit delegators also holding `people.staff.read`. Do not copy contact fields.                               |
| 0007 people and roster      | `RecordSource.SearchRecords` for student, guardian and staff (declared in spec 0007)                                                                                                                                                                                                            | Owner search, masking, active guardian links and placement in a selected academic period                                                          |
| 0008 importer               | `TaskSource` for import commit (declared in spec 0008)                                                                                                                                                                                                                                          | Discover ready, unexpired previews and validate commit eligibility                                                                                |
| 0009 audit                  | `Record(ctx context.Context, tx pgx.Tx, e Entry) error`, `RecordRead(ctx context.Context, r Read) error`                                                                                                                                                                                        | Transactional routing writes and sensitive read audit                                                                                             |
| 0001, 0019 and 0020 finance | `RecordSource.SearchRecords` per financial resource in the source table (declared in spec 0001), (declared in spec 0019), (declared in spec 0020)                                                                                                                                               | Scope and filter the owner records. Finance owns amount, reversal and capture semantics and calls any needed document or ledger contracts itself. |
| 0012 and 0013 finance       | `TaskSource` for custody, close and deduction work (declared in spec 0012), (declared in spec 0013)                                                                                                                                                                                             | Owner eligibility, due times, state and record locking. Share the existing finance task predicates.                                               |
| 0015 notify                 | `Enqueue(ctx context.Context, tx pgx.Tx, m Message) error`, template `work_status` (`unitName`, `statusLabel`, `link`)                                                                                                                                                                          | In-app notice only, deduped by safe source key                                                                                                    |
| 0024 admission              | `TaskSource` for review and conversion (declared in spec 0024)                                                                                                                                                                                                                                  | Pending authorised SPMB or madrasah PMB work and owner cut-offs                                                                                   |

Kernel uses the scoped batch resolver, feature flags, at-least-once relay and `event.Once`. No ledger database
or owner schema is queried by `search`. 0029 adds its `TaskSource` and the task kinds `payout_batch_approval` and `payout_unclaimed` in v0.5.0; nothing
in this release depends on it.

#### Exit-export dataset (for 0021)

Register the `export.Source` dataset `search.task_assignments` through the 0008 export registry: task delegations and assignment history. It is included in the
full export (rule "Pay for what you use") and excludes the search index and task projection, which are derived from owner records and rebuilt.

## Data

Schema `search`. Every table has `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`, ENABLE and FORCE
ROW LEVEL SECURITY, a tenant policy for read and write, and scoped grants to `cendekia_app`. Reads and writes run
inside `db.InTenantBatch`. All keys and foreign keys below include `unit_id` first. Domain identifiers are opaque
references across owners without cross-schema foreign keys. Search runs against owner-local indexes and has no
persistent text index or personal-data cache of its own.

| Table           | Columns beyond unit_id                                                                                                                                                                                                                                                                                     | Keys, checks and indexes                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| --------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `task`          | `id uuid`, `kind text NOT NULL`, `source_key text NOT NULL`, `generation text NOT NULL`, `target_id uuid NULL`, `business_date date NULL`, `created_at timestamptz NOT NULL`, `due_at timestamptz NULL`, `assignee_staff_id uuid NULL`, `version integer NOT NULL DEFAULT 1`, `closed_at timestamptz NULL` | PK `(unit_id,id)`. Unique `(unit_id,kind,source_key,generation)`, and one open row per `(unit_id,kind,source_key)`. Check version positive, kind allowed and generation max 80. Day-close keys use a date and have `business_date`. Other keys use UUID text and require `target_id`. Only create-day-close omits `target_id`. Partial pending indexes on `(unit_id,created_at,id)`, `(unit_id,assignee_staff_id,created_at,id)` and `(unit_id,kind,created_at,id)` where open. |
| `notice_intent` | `id uuid`, `task_id uuid NOT NULL`, `kind text NOT NULL`, `occurrence text NOT NULL`, `available_at timestamptz NOT NULL`, `recipient_staff_id uuid NOT NULL`, `processed_at timestamptz NULL`                                                                                                             | Composite PK and FK to task. Unique unit/task/kind/occurrence/recipient. Kind is `opened`, `assigned` or `due`. Occurrence is `initial`, the assignment version or the UTC due instant, at most 35 chars. Pending index `(unit_id,available_at,id)`.                                                                                                                                                                                                                            |
| `search_window` | `subject_id uuid`, `window_start timestamptz`, `attempts smallint NOT NULL`, `exact_attempts smallint NOT NULL`                                                                                                                                                                                            | PK `(unit_id,subject_id,window_start)`, check exact count between zero and total. Atomically enforce the limits per clock-aligned minute. Purge windows older than one day.                                                                                                                                                                                                                                                                                                     |

Use SELECT, INSERT and UPDATE for task and notice routing, with scheduled deletion grants for retention and
limit windows. The event inbox uses kernel delivery bookkeeping. Retain closed task rows and processed notice
intents for 90 days as a proposed operational retention period, subject to the 0009 privacy schedule and legal hold.
Purge intents before deleting closed tasks. A replay after retention still consults the live owner. Preserve audit
according to 0009. Hash the normalised request binding inside the authenticated opaque cursor, with a server key
and no reversible query content. Use a keyed digest distinct from the cursor authentication key.

## Behaviour

### Task catalogue

The owning module decides whether the action is pending and supplies its deadline. Compare `now >= dueAt` for
overdue status when the task is still pending. An owner may expire work at the deadline instead. Show no deadline
where the source has none. Defaults below use owner settings and do not supply a new school policy.

| Kind and Indonesian label                                 | Pending owner state and deadline                                                                                                                                                                                                | Owner operation and action permission                                                                           |
| --------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| `deduction_approval` · "Setujui potongan"                 | One row per unexpired `pending_approval` deduction, even when requested in bulk. Due at the deduction's stored expiry.                                                                                                          | 0013 `approveDeduction`, `finance.deduction.approve`, with separate approval and PIN checks at the desk         |
| `handover_count` · "Hitung serah terima"                  | Handover `open`. Due at `finance.handover_due_time` on its business date.                                                                                                                                                       | 0012 `countHandover`, `finance.handover.count`, excluding the holder under maker-checker rules                  |
| `handover_resolution` · "Selesaikan selisih serah terima" | Handover `disputed`. No due date from the owner.                                                                                                                                                                                | 0012 `resolveHandover`, `finance.handover.resolve`, using the owner's checker rule                              |
| `import_commit` · "Simpan hasil impor"                    | Import `ready` with a valid preview. Due at its existing `expiresAt`. Import origin and validation details stay on the import screen.                                                                                           | 0008 `commitImport`, `importer.import.commit`, with warning acknowledgement and preview validation in the owner |
| `day_close_create` · "Mulai tutup kas harian"             | Earliest eligible posting date with activity, no count or lock, from the 0012 pending-date rule. Hidden while a blocking handover exists. Due at `finance.day_close_time` on that date. Enters the inbox at or after that time. | 0012 `createDayClose`, `finance.day_close.create`                                                               |
| `day_close_lock` · "Kunci tutup kas harian"               | Existing counted day close on the eligible posting date. Hidden while a blocking handover exists. Due at the same unit cut-off. May appear before cut-off if already counted.                                                   | 0012 `lockDayClose`, `finance.day_close.lock`                                                                   |
| `admission_review` · "Periksa pendaftaran"                | Current submitted revision awaiting staff review. Use a staff review cut-off if the approved intake supplies one.                                                                                                               | 0024 `reviewAdmissionApplication`, `admission.application.review`                                               |
| `admission_conversion` · "Catat murid baru"               | Accepted offer, eligible for authorised conversion and still unconverted. Use the approved intake's conversion cut-off if supplied. Guardian offer-expiry time is separate.                                                     | 0024 `convertAdmissionApplication`, `admission.application.convert`                                             |

For navigation require the owner screen read relation as well as eligibility for its current work. Read-only
tasks route to the owner read view where there is one, and offer no mutation control. The inbox shows no
cash count, child name, admissions result, importer row contents or other work evidence. Use only the current
unit's general label, the task catalogue label and dates. Finance's 0012 and 0013 lists remain available in v0.4.0
for their additional kinds, including shortage work. Link to them from the finance workspace without duplicating
their assignment state.

### Projection and assignment

```mermaid
stateDiagram-v2
    [*] --> pooled: owner phase pending
    pooled --> assigned: eligible claim or delegation
    assigned --> assigned: eligible reassignment
    assigned --> pooled: release or assignee loses eligibility
    pooled --> closed: owner phase no longer pending
    assigned --> closed: owner phase no longer pending
    closed --> [*]
```

Each owner episode gets a UUIDv7 task ID. A later distinct episode creates a fresh pooled task. An owner entitlement
change suppresses visibility or changes write availability without advancing task state. Upsert by composite
source key and generation. Increment `version` on effective routing changes, including deadline changes;
duplicate observations and assignment no-ops keep it. Keep assignment on equivalent live observations and close
the old task when the owner generation changes. A live read checks current owner phase and generation, and uses
current deadline and assignee eligibility. Treat an ineligible assignment as pooled at read time. A patch may
claim that pool once the transaction has rechecked eligibility and version.

Delegation requires all of the following in the current unit: operator or principal role, current owner action
eligibility, a writing membership, `people.staff.read`, and an eligible active staff recipient. Other eligible
staff may claim the pool for themselves or release their own assignment. No one may reassign another staff
member's task without delegation. A request for an already effective assignment with the current version is
a no-op. The actor is still checked. A stale-version replay gets `412` even if the requested assignment matches.
The client refetches and treats a reflected request as saved. When the target or version changed to something
else, it keeps the attempted input and asks the user to review the new state.

Resolve both entitlements and flags first. For assignment, use a current tenant transaction. Read the task
reference and lock the owner phase before locking the inbox row. Recheck visibility, generation, permission,
current version and actor/recipient eligibility using current membership. Replacing or revoking a membership
serialises with the assignment eligibility check where supported by the owner's transaction. When revocation
commits after a successful PATCH, live reads and notice dispatch still refuse stale eligibility. Append one audit
record and one search outbox event and create any assignment notice intent in the same transaction. If any
write fails, roll back all of them. Owner approval always checks its own version again.

```mermaid
sequenceDiagram
    participant Owner as Owning module
    participant Relay as Outbox relay
    participant Inbox as Search inbox
    participant Staff as School staff
    participant Notify as Notify
    Owner->>Relay: Commit pending owner action and declared event
    Relay->>Inbox: Deliver event in owner unit
    Inbox->>Owner: Observe current phase and episode
    Inbox->>Inbox: Persist task and notice intent with event.Once
    Staff->>Inbox: Read tasks with selected X-Unit-ID
    Inbox->>Owner: Confirm current phase and staff eligibility
    Inbox-->>Staff: Return audited, scoped tasks and versions
    Staff->>Inbox: PATCH assignment with If-Match
    Inbox->>Owner: Lock phase and validate current actors
    Inbox->>Inbox: Commit assignment, audit, outbox and intent
    Inbox->>Owner: Recheck phase and recipient before delivery
    Inbox->>Notify: Enqueue neutral in-app notice once
    Staff->>Owner: Open task and submit through the owner operation
    Owner->>Relay: Commit outcome and event where declared
    Relay->>Inbox: Refresh task from current owner state
```

### Reconciliation and notices

Owner events refresh the projection as they arrive. A full scan by unit and source runs as the `search.task_scan`
step of 0002's nightly `reconcile` job, and as a delayed `job.Queue` task scheduled one minute after an event handler
fails or meets an inactive owner; 0002 allows no extra scheduler job. Use a lease per unit and source so one full scan
runs at a time. Scan owner pages and refresh each discovered key with current
state under the same lock ordering as assignment. Scan existing open task keys as well. Close only after a
fresh owner observation confirms a terminal or replaced episode. Never interpret a failed page as deletion.
Retry events and worker transactions on transient failures, and alert on oldest unprocessed age without
identifiers. Apply `event.Once` in the same tenant transaction as the event's projection and intent writes.
The scan is also the backfill for pre-existing work. Enforce the flags and paused-entitlement behaviour when
scheduling notices and again when delivering them.

Use notify's existing `work_status` in-app template. `statusLabel` is "Ada tugas yang menunggu", "Ada tugas untuk
Anda" or "Tenggat tugas sudah dekat" as appropriate. `unitName` is the current scoped institutional unit name.
Use the unit-local inbox target `/tasks/{taskId}` and 0015's tenant-scoped delivery. Link opens only under the notice's
unit context and rechecks task access. Send one opening notice to each eligible staff member for an import,
day close or admissions task. For deductions and handover counts keep the existing owner action notices from
0015, and for a disputed handover use the existing primary notice for eligible resolution recipients who receive
it. If they do not receive that owner notice, send one neutral inbox opening notice to those eligible recipients.
For work present on first enablement, skip opening notices and schedule current reminders only.

When a delegator assigns another staff member, notify the new assignee only. For a deadline, schedule one reminder
per recipient starting 24 hours ahead or from opening if the deadline is sooner. Coalesce an opening or assignment
notice sent in that window into the reminder for that recipient, and skip reminders at or after the deadline.
For a pooled task consider all currently eligible actors. For an assigned task consider only the current
eligible assignee. Schedule from the latest deadline and skip an intent for a deadline that has since changed.
Use the task UUID, intent kind, occurrence and recipient to derive a deduplication key of at most 120 characters.
A dispatcher rechecks live source, recipient, both entitlements and current assignment state before enqueue.
Mark stale intents processed, and commit notify enqueue and processing together. Where notify is temporarily
unavailable, leave the intent pending for retry. Existing mail-provider failures have no effect on this in-app
flow. A previously delivered generic notice may remain visible in the recipient's own notify inbox, while its
task link checks current access.

Audit each returned sensitive search page by resource kind using `audit.RecordRead` with operation ID, purpose
`view` and IDs/count only. Apply the same rule for task pages, task details and candidate pages. Use
`search.task.update` and target `search.task` for routing writes, allowlisting assignee staff ID and version only.
Record automatic releases with the system actor. Reset browser caches and clear local state on unit or subject change.
Backend flags are `search.global_lookup` and `search.task_inbox`. Disabled flags return `403 module-not-active` for
their respective operations and hide the shell entries.

## Threat model

Assets include local pupil and guardian records, staff identity, financial references, pending admission cases,
assignment history and the segregation of duties. Actors include legitimate staff, staff with stale scope, a
board reader, a compromised staff session, and workers or webhook senders supplying stale or duplicate triggers.

| Abuse case                                                                               | Control                                                                                                                                                                         |
| ---------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| User pivots across units with IDs, headers, links, cursors or jobs                       | Scope resolver, unit-bound cursors, tenant batch and forced RLS per source and task. Cross-unit objects return 404. Trusted event scope fixes worker unit.                      |
| Staff enumerates pupils through NISN, name prefixes or timing                            | Operator-only exact identifier mode, atomic per-unit limits, relation and privacy filters before results and pagination, no totals or roster suggestions, sensitive-read audit. |
| Teacher searches another class by changing semester                                      | Historical placement filters use owner scope and never widen the caller's current relationship.                                                                                 |
| Guardian's old link, changed role or withdrawn processing authority still discloses data | Live owner checks and no replicated text index. Clear browser state on scope changes and reject stale links.                                                                    |
| Assignee claims an unauthorised role or evades maker-checker                             | Owner verifies current action eligibility and rechecks the actual action. Inbox never changes owner permissions or cash.                                                        |
| Replay resurrects resolved work or sends duplicate notifications                         | Current owner recheck, generation uniqueness, task row lock, event inbox, delivery dedupe and notification permission check.                                                    |
| Names, identifiers or linked records escape through URLs, logs or notifications          | Closed result schema, redaction on all ingress paths, no durable browser cache, opaque cursors, neutral notices and audit allowlists.                                           |
| Provider attempt is presented as a school receipt                                        | Finance owns the posted state projection and never infers a receipt from an attempted payment.                                                                                  |
| Authorised search is misused at scale or an incident is suspected                        | Controller's processing inventory and DPIA under 0009 before rollout, documented school roles and scope, audit evidence and UU PDP art. 46 incident procedure.                  |

## Acceptance Criteria

### AC-001: C1 happy path: permissions allow each result family

Covers: FR-001, FR-004, UX-002

Given an operator or finance user with the relevant owner reads and authorised student, guardian, staff, receipt,
deposit and gateway fixtures, when each supported query is submitted, then the applicable kinds appear with current
owner details, and their links open under the same unit. With 51 results and limit 50, the next page returns one
and omits the next cursor.

### AC-002: C2 validation: malformed and unauthorised identifier lookup

Covers: FR-002, FR-003, BR-002

Given a local pupil with NISN `0012345678`, when the operator searches that exact NISN in pupil mode, then the
hit shows `****78`. Its prefix in text mode does not match the NISN. When the request contains a 101-character
query, a control character, whitespace only, a malformed NISN or a semester without a year, then it returns
`422 validation-failed` without echoing input. A teacher using identifier mode gets `403 forbidden`.

### AC-003: C3 permission: lookup follows current class and child authority

Covers: FR-001, FR-003, FR-004, BR-002, BR-005, UX-001

Given a July class transfer, an authorised student in the teacher's current class, a same-name pupil in another
class and a former guardian link, when the teacher searches a current or prior semester, then only currently
permitted local records with the specified placement appear and the former guardian is omitted. When a required
processing authority is withdrawn, subsequent searches omit the affected record. Guardian and console sessions
receive 403 and have no search menu.

### AC-004: C4 tenancy: yayasan board uses one readable unit at a time

Covers: FR-001, FR-004, FR-006, FR-007, BR-001, UX-001

Given membership in school A, read-only board membership in madrasah B and no membership in unit C, when the
subject searches B and switches to A, then each result set uses its selected unit and late B results are discarded.
Using a B cursor in A returns `400 invalid-cursor`, a B task ID in A returns 404 for reading or assigning, and
forging C as the active header returns `403 no-membership`. A read-only board membership never permits assignment.

### AC-005: C1 happy path: five owner task families and due dates

Covers: FR-005, FR-006, BR-005, UX-003

Given a requested deduction, an open handover, a ready Dapodik or EMIS workbook, a posted Saturday awaiting
close at its configured WIB cut-off, and a current submitted or accepted application, when owner events and
reconciliation run, then permitted actors see each pending family with the deadline from the catalogue and
can open the correct owner screen. A disputed handover without a deadline displays "Tanpa tenggat".
The admissions deadline follows that intake's approved school SPMB or madrasah PMB rule.

### AC-006: C2 validation: assignment and pagination payloads

Covers: FR-006, FR-007

Given a visible pending task, when PATCH lacks If-Match, then it returns 428. Malformed versions, ambiguous modes,
missing staff ID, and a list limit over 200 are refused. A syntactically valid but unknown ID, an ID from a different
unit and an inactive staff ID each return `422 assignee-ineligible` to an eligible delegator; none changes the version.
An expired or damaged cursor returns `400 invalid-cursor`.

### AC-007: C3 permission: role change and maker-checker are immediate

Covers: FR-005, FR-006, FR-007, FR-008, BR-004

Given a handover holder, two eligible cash counters and an assigned counter whose role is revoked, when the holder
tries to count or claim, then no owner action permission is gained. The counter loses task access, reconciliation
releases the assignment, and the remaining eligible counter can claim it. A non-delegator cannot change another
assignee or enumerate candidates. The valid delegator sees only eligible recipients from the selected unit.

### AC-008: C5 concurrency: two claims, replayed event and replaced phase

Covers: FR-005, FR-007, FR-008, BR-006

Given one pooled task at version 1, when two eligible operators claim as delegators using version 1, then one
wins and the other sees version 2 with 412. Retrying the same assignment with current version is a no-op. When an
owner closing event arrives before a duplicated opening event, then the closed work is not shown again. When an
import gets a new ready preview or admissions submits a new evidence revision, then the new episode gets a fresh
pooled ID and the superseded episode ceases to be visible.

### AC-009: C6 money: recorded receipts, reversals and suspense

Covers: FR-001, FR-004, BR-003, BR-004

Given a reversed school receipt, its replacement for Rp150.000, a verified QRIS capture in suspense and an
unverified VA attempt, when the treasurer searches their authorised numbers or local IDs, then the two receipts
retain their distinct numbers, the replacement amount is the integer 150000, the verified capture is a
transaction with suspense state, and the attempt is absent. A teller cannot see another teller's fee receipt.
A homeroom teacher may see an authorised deposit link with its cross-class batch amount omitted. When an inbox
task is assigned, then no receipt, decision or journal is written.

### AC-010: C7 audit: audited reads and rollback on audit failure

Covers: FR-010, FR-011, BR-007

Given sensitive result, task and candidate reads and an assignment change, when they succeed, then audit records
the actor, role, unit, target IDs, count where applicable, request source and assignment old/new values. When
audit fails, then the read yields a 503 without personal data and a PATCH produces no assignment, outbox event
or notice. Logs, traces, errors and audit contain no raw query or contact.

### AC-011: C8 notice: eligible staff receive one neutral notice

Covers: FR-007, FR-008, BR-006, BR-007

Given an eligible assignee and a ready import with a future deadline, when a delegator assigns it and the
notice dispatcher retries after commit, then the assignee receives one generic notice for the assignment. When
it falls in the reminder window, it coalesces with that reminder. Given a deduction that already has its owner
action notice, then search emits no duplicate opening notice. For a revoked recipient whose notice is still
queued, dispatch skips it and an old task link returns 404.

### AC-012: C9 entitlement: mixed sources with different entitlement states

Covers: FR-001, FR-005, FR-006, FR-008, FR-009

Given active Core and disabled finance, when searching or listing tasks, then finance rows are omitted and no
finance task notice sends. Given lapsed admissions, then authorised tasks are readable with `readOnly: true`,
PATCH yields 403, and notices pause. When Core lapses, reads stay available and assignment yields 403. When
Core or a feature flag is off, that feature is hidden and its operations return 403.

### AC-013: C10 weak network: outside systems and retry

Covers: FR-007, FR-008, FR-011, UX-004

Given a gateway or government-system outage and a committed local record, when staff searches, then local data
is still available. Given an email outage, in-app routing continues. Given local notify enqueue failure, the
intent remains pending and eventually yields one notice. Given an authorised owner query fails internally,
then search returns 503 and a retry hint. When a PATCH response is lost after commit, then the client retains
input and refetches the current version without producing a duplicate assignment.

### AC-014: C11 reports and export: owner proof remains canonical

Covers: BR-003, BR-004, BR-007

Given a numbered receipt linked from search and a handover routed through the inbox, when the treasurer opens
the receipt PDF and the owner-authorised day-close report or export, then the existing number, posting day and
rupiah reconcile to the owner records. Searching and assignment produce no additional exports or money records.

### AC-015: C12 usability: low-end phone and accessible controls

Covers: UX-001, UX-002, UX-003, UX-004, NFR-004

Given the named search, inbox and assignment views at 360 CSS pixels, when navigating by keyboard and screen
reader, then controls announce their names, focus makes progress, empty/error states use the specified Indonesian
copy, statuses are visible as text and there is no horizontal scroll or serious/critical accessibility violation.

### AC-016: C5 concurrency: healthy budgets, rate limit and timer reconciliation

Covers: FR-005, FR-006, BR-005, NFR-001, NFR-002, NFR-003

Given the staging fixture and concurrency in NFR-001, when reading first pages, then p95 is at most 700 ms.
When a ready import or unclosed day has no opening event, then its task appears within 120 seconds, and
closure hides it on the next owner-checked read. When a subject exceeds 30 attempts or 10 exact lookups in
one minute for the unit, then the over-cap attempt returns 429 and `Retry-After`.

## Stories

| Story   | Title                                                          | Delivers                                          | Depends on | Size |
| ------- | -------------------------------------------------------------- | ------------------------------------------------- | ---------- | ---- |
| ST-33.0 | Contract for search and task operations, schemas and 501 stubs | Contract for AC-001–AC-016                        | —          | S    |
| ST-33.1 | Backend scoped search and roster provider                      | AC-001–AC-004, AC-016 (search)                    | ST-33.0    | M    |
| ST-33.2 | Backend finance result providers                               | AC-001, AC-004, AC-009, AC-014                    | ST-33.0    | M    |
| ST-33.3 | Backend tenant task projection, list and reconciliation        | AC-004, AC-005, AC-008, AC-012, AC-016 (tasks)    | ST-33.0    | M    |
| ST-33.4 | Backend finance task sources                                   | AC-005, AC-007, AC-009, AC-016 (cash cut-off)     | ST-33.3    | M    |
| ST-33.5 | Backend import and admissions task sources                     | AC-005, AC-008, AC-012, AC-016 (import readiness) | ST-33.3    | M    |
| ST-33.6 | Backend assignment, candidates and audit                       | AC-004, AC-006–AC-010                             | ST-33.3    | M    |
| ST-33.7 | Backend notice intents and retry                               | AC-011–AC-013                                     | ST-33.6    | S    |
| ST-33.8 | Web search and owner links                                     | AC-001–AC-004, AC-009, AC-013, AC-015             | ST-33.0    | M    |
| ST-33.9 | Web inbox and assignment                                       | AC-005–AC-008, AC-011–AC-013, AC-015              | ST-33.0    | M    |

## Rollout

- Flags `search.global_lookup` and `search.task_inbox` start off. The Core entitlement covers both, with owner
  gating by Core for people and importer, `finance` for finance and `admission` for admissions. Optional flow flags
  stay under each source's owner and are checked on live reads and actions where applicable.
- Run migrations on empty search tables and add any needed indexes in the owner schemas under their own release
  plans. Seed mixed school and madrasah fixtures in staging, including shared yayasan membership, revoked roles,
  lapsed modules, an expired admission deadline and a provider outage. Confirm the DPIA, audit allowlists and
  data retention before unit enablement.
- In the first enabled unit, start with initial reconciliation in dry-delivery mode, compare pending sources with
  owner counts and page results, then enable delivery and the shell entries. Skip opening notices for backfilled
  rows. Keep source workflows reachable at every rollout stage.
- Roll back by disabling the relevant flag for the unit. Pause search notices, keep assignments and audit, and
  recheck open tasks before resuming delivery. The existing owners retain their work, decisions and reports.

## Open Questions

- [BLOCKING] For the first enabled units, who signs the controller's DPIA and approves exact NISN lookup for
  operators under 0009, including notice, purpose and the child-specific processing conditions? Required to
  enable production search in those units. Decides: the data controller of each unit. By: before `search.global_lookup` is enabled in production there. Meanwhile ST-33.0 declares exact NISN lookup and it stays off.
- [NON-BLOCKING] Is the 90-day operational assignment history appropriate for the first units? Default assumed:
  90 days subject to the controller's retention schedule and legal hold.
- [NON-BLOCKING] Should the legacy savings task list migrate more kinds in a later release? Default assumed:
  keep the existing owner route for shortages and other tasks outside this release.

## Changes

- 2026-12-05: First draft for EP-33, using the owner contracts and local school workflows.

- 6 December 2026: declared contracts requested by later specs (0001, 0005, 0007, 0008, 0012, 0013).

- 6 December 2026: declared contracts requested by later specs (0019, 0020, 0024).
- 2026-12-07: the consumed `ImportCommittedV1` payload is snake_case, following conventions and 0008.
- 2026-12-07: `invalid-cursor` is the convention's 400 code; its local 422 row removed.
- 2026-12-07: task kinds `payout_batch_approval` and `payout_unclaimed` added to `TaskKind` for 0029 (v0.5.0).
- 2026-12-07: the every-minute reconcile became the nightly `search.task_scan` step of 0002 plus a delayed repair task ([ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Scheduler jobs).
- 2026-12-07: exit-export dataset `search.task_assignments` declared for 0021 (ADR 0020 Review fixes).
- 2026-12-07: each BLOCKING question names who decides, by when, and what the contract story assumes meanwhile.
- 2026-12-07: Summary for approval added.

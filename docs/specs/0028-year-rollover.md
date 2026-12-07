# 0028 Year rollover

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.5.0
Epics: EP-35
Modules: roster, people, finance, org, access, auth, entitlement, importer, audit, notify
Depends on: 0003, 0004, 0005, 0006, 0007, 0008, 0009, 0015, 0019, 0029
Integrates with: 0013 (pays graduates' balances through its leaver withdrawal), 0021 (exit-export dataset)
Updated: 2026-12-07

## Summary for approval

- **Decides:** an operator prepares the next school year from the current roster; the principal, never the plan's
  maker, reviews promotions, repeats, graduations, new classes and finance warnings, and one job opens the new year
  and freezes the old one, per unit. Graduations are recorded through people, so 0013 freezes each graduate's savings
  account and pays the balance through its withdrawal flow ([ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Leavers); 0029 only warns and cancels batch lines.
- **Leaves out:** deciding results from marks; registry integrations; moving or writing off money.
- **Assumed defaults a reviewer may strike:** comparison columns start as manual reference sheets.
- **Risks:** a lock with unverified liabilities (finance checks block it); local calendars and tracks (BLOCKING).
- **Release split:** every story is v0.5.0.

## Objective

A school operator prepares its next school year from the current roster. The principal reviews promotions, repeated
grades, graduations, new classes and financial exceptions before one job opens the next year and freezes the prior
year. Each unit of a yayasan rolls over independently. The unit can verify the decisions against its official
school records and trace savings and unpaid fees back to their original records.

## Evidence and assumptions

- EP-35 covers the new year, promotion, graduation, classes and homeroom assignment. The release requires a
  rollover rehearsal and a 1,000-student performance check. [Roadmap](../ROADMAP.md#v050-new-school-year--next)
- The common Indonesian _tahun ajaran_ spans July to June. _Semester ganjil_ and _semester genap_ have local
  calendar dates. The new academic year is independent of a fiscal period, an admission wave or a reporting
  deadline. [Field practices](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- Dapodik updates by semester and version. The operator validates the local roster then synchronises it. A
  programme may use a separately published snapshot cutoff. The August 2026 BOSP and PIP examples do not set
  future deadlines. e-Rapor can use authorised local Dapodik reference data. The reviewed interfaces do not
  establish a national upload contract for this worksheet. [Dapodik and e-Rapor](../architecture/external-systems.md#3-external-systems-and-ownership)
- Madrasah use EMIS and may use RDM. A pesantren can share a campus with a formally registered school or
  madrasah but its Pontren identity and track remain separate. Three-year SMK/MAK normally ends in XII.
  Four-year SMK/MAK programmes have class XIII. [EMIS and RDM](../architecture/external-systems.md#emis) · [National curriculum structure](https://siken.kemendikdasmen.go.id/struktur-kurikulum)
- Children's and personal financial data require purpose-limited handling. Unit NPSN and NSM identify institutions.
  A learner's NISN or source key can identify the child. [Identifier rules](../architecture/external-systems.md#4-identifiers) · [UU 27/2022](https://peraturan.bpk.go.id/Details/229798/uu-no-27-tahun-2022)
- A school-held savings balance remains a pupil liability. A cash handover, funds in a bank account, a receipt
  and a guardian payout each evidence a different action. Fees remain distinct from savings and voluntary
  contributions. [Cash and liability practices](../architecture/external-systems.md#6-field-practices-the-specs-must-model) · [School financing](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

## Non-Goals

- Calculating academic results or deciding eligibility from marks, attendance, household finances or examination
  rank. The unit supplies the principal-approved academic decision and its evidence reference.
- Integrating with Dapodik, e-Rapor, EMIS, RDM or Pontren services, asserting external acceptance, generating a
  rapor or diploma, or automating admissions or transfer between units.
- Posting or moving money, paying a guardian, closing custody, charging tuition again, writing off arrears or
  changing a billing period. 0019 owns invoices; 0013 owns the payout of a graduate's savings (leaver withdrawal) and
  0029 owns scheduled payout batches.
- Automatically promoting a learner across education institutions or operating a second academic year in the
  same unit. A later admission or transfer follows its own authority and does not clone balances or identity.

## Requirements

- FR-001: When an authorised operator starts rollover, roster shall create one editable plan for the active
  source year in the scoped unit and propose the following July–June year and two dated semesters. It shall
  identify planned or active conflicts, validate the local semester boundary and preserve the source calendar.
- FR-002: When the operator chooses a grade track, roster shall apply its approved progression and terminal
  levels to candidate decisions. When a pupil repeats a level, graduates or is excluded, roster shall require
  the recorded decision or exclusion evidence from BR-002. It shall never infer graduation from age, a class's
  display name or a position in an unordered list of grades.
- FR-003: When the operator plans target classes, roster shall let them create or retire draft classes, allocate
  promotions and repeats, and carry or end homeroom assignments. It shall flag over-capacity, unresolved pupils,
  archived grades, expired staff assignments, and multiple effective destinations.
- FR-004: When the operator requests a preview, roster shall queue an idempotent job and save a versioned,
  reviewable projection of placements, statuses, class counts, staff assignments and mandatory checks. When
  required facts change, it shall mark the preview stale or reject it at lock. A failed check shall identify
  its scope and omit any misleading completeness signal.
- FR-005: When the principal reviews finance readiness, roster shall show 0029 warnings for graduates' savings
  and the unit's 0019 arrears summary. On lock, it shall keep continuing pupils' savings accounts and obligations
  in place, record each graduation through people so that 0007 publishes its normal status event, which 0013
  consumes to freeze the account and pay the balance through its withdrawal flow (ADR 0020 Leavers), and preserve old invoice references for next-year
  arrears reporting. If a required finance check cannot determine whether a liability exists, it shall block
  lock. [Cash, evidence and liabilities](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- FR-006: While a verified preview awaits lock, the system shall give the unit at least 48 hours to review it.
  When an authorised principal rolls it back before lock, roster shall invalidate the approved projection,
  leave source data intact and return to draft. A fresh preview starts a new review window. The system shall
  never publish graduation, placement or homeroom events from a provisional plan.
- FR-007: When the principal confirms the reviewed plan, roster shall queue one lock job only after maker separation,
  the review window and the start of the next year have been checked. The job shall revalidate and atomically
  freeze the old year, open the next, write both semesters, first-semester classes and placements, and commit
  graduation and assignment events. If any required check or write fails, it shall leave the old year and
  ordinary records unchanged. If a manual or parallel operation wins the lock, it shall report the conflict.
- FR-008: While a year is closed by rollover, roster shall serve previously authorised historical reads and
  refuse ordinary writes to that year's calendar, class, placement and assignment records, including import.
  It shall preserve the dates and history of the original rows. People identity and lawful finance settlement
  shall remain available in their own scopes. Changes to a closed year's official decisions require a separate
  approved correction process and shall preserve original evidence.
- FR-009: When an authorised operator exports a locked promotion list, roster shall provide the immutable
  decision revision to 0008 for CSV/XLSX generation, with unit, period, rombel and permitted learner references.
  When the operator records external reconciliation, roster shall retain version, semester, source date,
  published cutoff if applicable, comparison result and evidence reference. It shall represent local lock,
  official sync and programme acceptance as separate facts. [Dapodik semester refresh](../architecture/external-systems.md#dapodik)
- FR-010: When an authorised user reads progress or submits a change, roster shall audit the request in its
  unit, preserving actor, revision and scope without names, national numbers or balance values. On preview
  readiness, failure or lock completion, it shall notify the assigned operator and eligible principal in-app
  with status and an authenticated link, without pupil details.
- FR-011: Where the core entitlement prohibits writes, roster shall refuse preparation, rollback and lock,
  and recheck before a queued write commits. Previously allowed history and promotion export remain available
  on read-only lapse. Where the unit has historical finance data, roster shall still obtain read-only safety
  checks for the affected feature; deletion, fee creation and payout authorisation remain outside rollover.
- FR-012: If an external source or exporter is unavailable, then roster shall retain the verified local state,
  expose the failed stage or manual reconciliation status, and allow a safe retry. It shall never infer a
  successful official sync, and an export or notice failure after lock shall never undo or repeat lock.

## Business Rules

- BR-001: The system shall scope one plan, source cohort and period to one unit and derive the institution and
  grade levels from scoped records. The target year starts 1 July immediately after the source year's 30 June
  and ends on the next 30 June. Semesters are numbered 1 and 2 with bounded, contiguous administrative
  windows, wholly in that year. The unit enters the actual approved boundary. Dates are Asia/Jakarta school
  days. A different calendar requires separately approved scope.
- BR-002: The system shall require a terminal decision record for graduation and a school decision reference
  plus one controlled reason for staying in grade. It shall allow only the next grade in the approved track for
  promotion and the same grade for repetition. It shall exclude pupils already effectively transferred out,
  withdrawn or graduated, identifying their existing status reference. It shall require explicit review of
  unresolved or unplaced pupils rather than treating them as exits. No mark, financial debt, impairment,
  diagnosis or free-text explanation appears in the plan's reason code or export.
- BR-003: The system shall use terminal defaults for TK/RA B, SD/MI VI, SMP/MTs IX and SMA/MA and three-year
  SMK/MAK XII. For an officially identified four-year track it shall treat XIII as terminal. For a locally
  governed pesantren track, the principal shall verify the registered unit, the ordered grade IDs and terminal
  level before its learners can be rolled. Sibling institutions and boarding participation do not establish an
  academic track or grant an implicit cross-unit transfer.
- BR-004: The system shall keep original savings account, ledger, fee invoice, payment and allocation IDs.
  It shall treat amounts as integer rupiah and show finance checks only at permitted aggregate level. Fees
  retain the original school year and debtor. Continuing-pupil arrears remain accessible via the 0019 live
  read projection. Graduate and former-pupil arrears stay collectible in the original unit. Financial
  exceptions cannot change an approved academic result.
- BR-005: The system shall keep one active school year, at most one open plan per unit and source year,
  and a permanent record of the one successful lock. It shall require distinct operator and principal account
  IDs. It shall abort a stale lock if an affected plan, academic row, authority or safety-critical check
  changes. Ordinary balance movement that preserves safety shall refresh preview totals as snapshots and
  shall neither alter academic decisions nor repeat a lock.
- BR-006: The system shall preserve original position, status and decision history and minimise disclosures.
  Unit NPSN is an eight-character uppercase alphanumeric string, NSM is twelve digits and NISN is ten digits.
  Preserve leading zeros and namespace. Preserve an existing official reference only if scoped, recorded and
  authorised for the extract. No NIK, NKK, contacts, diagnosis, amounts or repeated-grade reason enters the
  promotion file. A missing or conflicting official reference remains marked for operator review.
  [Identifiers](../architecture/external-systems.md#4-identifiers) · [UU PDP processing rules](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

## Quality Requirements

- NFR-001: When a job locks a year, roster shall commit the year switch and events in 1 tenant transaction.
  The same commit includes all academic and graduation rows. Jobs and events shall have stable deduplication keys and retries shall revalidate scope.
- NFR-002: When previewing a unit of 1,000 pupils and 40 target classes, the staging reference environment shall
  complete a preview within 120 seconds and lock within 60 seconds under the EP-37 normal-load rehearsal.
  These are proposed release budgets. When reading plan lists, the system shall serve pages of up to 200 rows
  without assembling the full cohort in the request.
- NFR-003: When returning a promotion file, the exporter shall limit its link to 15 minutes and its file to 7 days
  following 0008. It shall audit issuance, enforce 0
  spreadsheet formulas from text cells, and keep pupil data, row values and access links out of job logs.
- NFR-004: When a job is interrupted, it shall resume through persisted identifiers with at most 5 transient
  attempts and 0 partial business results. Publisher retry shall deliver existing events, not create new ones.

### User Experience

- UX-001: When an operator opens rollover, the screen shall show the unit and year prominently and guide
  “Siapkan tahun ajaran”, “Periksa rencana”, and “Kunci dan buka tahun ajaran”. It shall label
  “Naik kelas”, “Tinggal kelas”, “Lulus”, and “Perlu diperiksa”, with filters and keyboard focus at failures.
- UX-002: When a preview is ready, the screen shall show the counts, who may lock, the earliest lock time,
  “Batalkan pratinjau” and any restrictions in plain Indonesian. It shall show academic and finance checks
  separately and distinguish “Terkunci di Cendekia”, “Sinkronisasi belum dicatat”, and “Hasil program belum dicatat”.
- UX-003: When a connection fails or a phone reloads the page, the wizard shall recover the last server-saved
  plan and job status, retain unsent edits locally for the active session, and make conflicts actionable in a
  360-pixel layout usable by keyboard and screen reader. It shall never cache sensitive rows for offline use.

## Contract

Operations use `/api/v1/roster`, tag `roster`, signed-in unit scope and one permission each. `X-Unit-ID` comes
from the existing scope resolver. IDs in paths identify resources in that scope, never the unit. A member of
another unit or a board reader cannot act through a foundation-wide route. `operator` can prepare, preview and
record reconciliation. `principal` can preview, roll back and lock. Both can read the plan. An explicitly
authorised operator or principal can request the promotion export. Only a scheduled service job holding the
unit and plan grant executes the approved lock. Each operation enforces core entitlement and the actor's permission.

### Operations (`roster`)

| Operation                      | Method and path                                                     | Permission                  | Idempotency    | Success                          | Errors (codes)                                                                                                    | Covers                         |
| ------------------------------ | ------------------------------------------------------------------- | --------------------------- | -------------- | -------------------------------- | ----------------------------------------------------------------------------------------------------------------- | ------------------------------ |
| `listYearRollovers`            | `GET /year-rollovers`                                               | `roster.rollover.read`      | —              | 200 `RolloverPage`               | `invalid-cursor`, `audit-unavailable`                                                                             | FR-001, FR-010, FR-011         |
| `createYearRollover`           | `POST /year-rollovers`                                              | `roster.rollover.create`    | key            | 201 `Rollover`                   | `rollover-year-conflict`, `rollover-exists`                                                                       | FR-001                         |
| `getYearRollover`              | `GET /year-rollovers/{rolloverId}`                                  | `roster.rollover.read`      | —              | 200 `Rollover`                   | `audit-unavailable`                                                                                               | FR-004, FR-005, FR-006, FR-010 |
| `updateYearRollover`           | `PATCH /year-rollovers/{rolloverId}`                                | `roster.rollover.update`    | If-Match       | 200 `Rollover`                   | `rollover-not-editable`, `semester-dates-invalid`, `rollover-grade-invalid`                                       | FR-001, FR-002                 |
| `listRolloverClasses`          | `GET /year-rollovers/{rolloverId}/classes`                          | `roster.rollover.read`      | —              | 200 `RolloverClassPage`          | `invalid-cursor`, `audit-unavailable`                                                                             | FR-003                         |
| `createRolloverClass`          | `POST /year-rollovers/{rolloverId}/classes`                         | `roster.rollover.update`    | key + If-Match | 201 `RolloverClass`              | `rollover-not-editable`, `rollover-grade-invalid`, `rollover-class-conflict`                                      | FR-003                         |
| `updateRolloverClass`          | `PATCH /year-rollovers/{rolloverId}/classes/{rolloverClassId}`      | `roster.rollover.update`    | If-Match       | 200 `RolloverClass`              | `rollover-not-editable`, `rollover-grade-invalid`, `rollover-class-conflict`                                      | FR-003                         |
| `listRolloverDecisions`        | `GET /year-rollovers/{rolloverId}/decisions`                        | `roster.rollover.read`      | —              | 200 `RolloverDecisionPage`       | `invalid-cursor`, `audit-unavailable`                                                                             | FR-002, FR-003, FR-004         |
| `updateRolloverDecision`       | `PATCH /year-rollovers/{rolloverId}/decisions/{rolloverDecisionId}` | `roster.rollover.update`    | If-Match       | 200 `RolloverDecision`           | `rollover-not-editable`, `rollover-decision-invalid`                                                              | FR-002, FR-003                 |
| `previewYearRollover`          | `POST /year-rollovers/{rolloverId}/preview`                         | `roster.rollover.preview`   | key + If-Match | 202 `RolloverJob`                | `rollover-not-editable`                                                                                           | FR-004, FR-005                 |
| `rollbackYearRollover`         | `POST /year-rollovers/{rolloverId}/rollback`                        | `roster.rollover.rollback`  | key + If-Match | 200 `Rollover`                   | `rollover-not-reversible`                                                                                         | FR-006                         |
| `lockYearRollover`             | `POST /year-rollovers/{rolloverId}/lock`                            | `roster.rollover.lock`      | key + If-Match | 202 `RolloverJob`                | `rollover-preview-stale`, `rollover-review-open`, `rollover-blocked`, `same-person-refused`, `rollover-too-early` | FR-005, FR-006, FR-007, FR-008 |
| `getRolloverJob`               | `GET /rollover-jobs/{jobId}`                                        | `roster.rollover.read`      | —              | 200 `RolloverJob`                | `audit-unavailable`                                                                                               | FR-004, FR-007, FR-012         |
| `recordRolloverReconciliation` | `POST /year-rollovers/{rolloverId}/reconciliations`                 | `roster.rollover.reconcile` | key            | 201 `RolloverReconciliation`     | `rollover-not-locked`, `rollover-reference-invalid`                                                               | FR-009, FR-012                 |
| `listRolloverReconciliations`  | `GET /year-rollovers/{rolloverId}/reconciliations`                  | `roster.rollover.read`      | —              | 200 `RolloverReconciliationPage` | `invalid-cursor`, `audit-unavailable`                                                                             | FR-009, FR-012                 |

| Operation                      | Summary                           | Description                                                         | Body                          |
| ------------------------------ | --------------------------------- | ------------------------------------------------------------------- | ----------------------------- |
| `listYearRollovers`            | Lihat daftar rencana tahun ajaran | List plans for this unit in creation order.                         | —                             |
| `createYearRollover`           | Siapkan tahun ajaran baru         | Create a draft against the scoped active source year.               | `CreateRollover`              |
| `getYearRollover`              | Lihat rencana tahun ajaran        | Read the plan, current checks and job reference.                    | —                             |
| `updateYearRollover`           | Ubah kalender dan jenjang         | Replace supplied calendar inputs or the approved grade map.         | `UpdateRollover`              |
| `listRolloverClasses`          | Lihat daftar kelas tujuan         | Read draft classes and resolved assignments for this plan.          | —                             |
| `createRolloverClass`          | Tambahkan kelas tujuan            | Add a destination class and its homeroom choice.                    | `WriteRolloverClass`          |
| `updateRolloverClass`          | Ubah kelas tujuan                 | Replace editable class properties or retire the draft class.        | `WriteRolloverClass`          |
| `listRolloverDecisions`        | Lihat keputusan kelas murid       | Read the candidate decisions and current validation codes.          | —                             |
| `updateRolloverDecision`       | Ubah keputusan kelas murid        | Replace a pupil decision after checking its source grade and scope. | `WriteRolloverDecision`       |
| `previewYearRollover`          | Periksa rencana tahun ajaran      | Queue a scoped preview of the current revision.                     | —                             |
| `rollbackYearRollover`         | Batalkan pratinjau                | Invalidate a provisional preview before lock admission.             | —                             |
| `lockYearRollover`             | Kunci dan buka tahun ajaran       | Queue the atomic year switch for the approved preview.              | `LockRollover`                |
| `getRolloverJob`               | Lihat proses tahun ajaran         | Poll a preview or lock job without waiting for its worker.          | —                             |
| `recordRolloverReconciliation` | Catat hasil pencocokan data       | Append operator-attested evidence for a locked revision.            | `WriteRolloverReconciliation` |
| `listRolloverReconciliations`  | Lihat riwayat pencocokan data     | Read the unit’s recorded external comparisons.                      | —                             |

GET operations return the resource or paginated collection named above. 201 returns the created resource; 202
returns `Location: /api/v1/roster/rollover-jobs/{jobId}`. The replay window is seven days, with durable job and
lock identities. Replays verify current access before returning the first response. Check replay before
If-Match for authorised actors so a committed response survives a version advance. Plan commands and class
creation take the plan ETag. Class and decision edits take the child ETag and advance the plan version in the
same transaction. Every mutable resource returns its ETag. Editing is allowed in draft or stale; roll back a
review before editing. A child PATCH replaces its editable fields and never changes its identity or parent.

Lists use `limit` 1–200 (default 50) and opaque `cursor`. Plans order by `createdAt DESC, id DESC` and may filter
by `status`. Classes order by normalized name then ID; decisions order by source grade position and ID and may
filter by `decision` or `sourceClassGroupId`; reconciliations order by `recordedAt DESC, id DESC` and may filter
by `system`. Child cursors bind the plan and the projection revision. When that revision changes, return
the convention's `400 invalid-cursor` and the client restarts paging. A plan status GET remains readable if the same unit's Core is
lapsed and the caller retains permission. Finance check codes and counts are visible on the plan;
`totalAmount` is present only for an authorised principal with unit-wide `finance.account.read` for savings or
`finance.fee_invoice.read` for fees. Plan list results omit monetary totals.

Promotion download uses existing `createExport`, `getExport` and job polling from 0008. The source
`roster.rollover_promotions` has required filter `rolloverId`, CSV/XLSX, and permission
`roster.rollover_export.read` in addition to the existing importer permission. Scope and parent lock are checked
in the source itself. Applicable schools get Dapodik/e-Rapor comparison columns. Madrasah and pesantren use
a worksheet marked with their separate registry and reporting context; no Dapodik or RDM acceptance is implied.

### Schemas

```yaml
components:
  schemas:
    RolloverID:
      type: string
      format: uuid
      maxLength: 36
    RolloverDay:
      type: string
      format: date
      maxLength: 10
    RolloverInstant:
      type: string
      format: date-time
      maxLength: 40
    RolloverVersion:
      type: integer
      format: int32
      minimum: 1
    RolloverCount:
      type: integer
      format: int32
      minimum: 0
    RolloverCode:
      type: string
      pattern: "^[a-z][a-z0-9_]{0,30}$"
      maxLength: 31
    RolloverDigest:
      type: string
      pattern: "^[a-f0-9]{64}$"
      maxLength: 64
    RolloverReference:
      type: string
      pattern: "^[A-Za-z0-9][A-Za-z0-9_.:/-]{0,99}$"
      maxLength: 100
    RolloverStatus:
      type: string
      enum: [draft, preview_queued, previewing, review, stale, lock_queued, locking, locked]
      maxLength: 14
    RolloverDecisionKind:
      type: string
      enum: [unresolved, promote, repeat, graduate, exclude]
      maxLength: 10
    RolloverReason:
      type: string
      enum: [school_decision, continued_learning, attendance_review, prior_departure]
      maxLength: 20
    RolloverSystem:
      type: string
      enum: [dapodik, e_rapor, emis_madrasah, emis_pontren, rdm]
      maxLength: 14
    CreateRollover:
      type: object
      additionalProperties: false
      required: [sourceYearId]
      properties:
        sourceYearId: { $ref: "#/components/schemas/RolloverID" }
    RolloverTrack:
      type: object
      additionalProperties: false
      required: [code, gradeLevelIds, approvalReference]
      properties:
        code: { $ref: "#/components/schemas/RolloverCode" }
        gradeLevelIds:
          type: array
          minItems: 1
          maxItems: 20
          uniqueItems: true
          items: { $ref: "#/components/schemas/RolloverID" }
          description: Ordered stages in this unit; the final ID is terminal.
        approvalReference: { $ref: "#/components/schemas/RolloverReference" }
    UpdateRollover:
      type: object
      additionalProperties: false
      minProperties: 1
      properties:
        oddSemesterEndsOn: { $ref: "#/components/schemas/RolloverDay" }
        calendarReference: { $ref: "#/components/schemas/RolloverReference" }
        tracks:
          type: array
          minItems: 1
          maxItems: 40
          items: { $ref: "#/components/schemas/RolloverTrack" }
    RolloverCalendar:
      type: object
      additionalProperties: false
      required: [name, startsOn, endsOn]
      properties:
        name: { type: string, pattern: "^[0-9]{4}/[0-9]{4}$", maxLength: 9 }
        startsOn: { $ref: "#/components/schemas/RolloverDay" }
        endsOn: { $ref: "#/components/schemas/RolloverDay" }
        oddSemesterEndsOn: { $ref: "#/components/schemas/RolloverDay" }
        calendarReference: { $ref: "#/components/schemas/RolloverReference" }
    RolloverPreview:
      type: object
      additionalProperties: false
      required:
        [
          digest,
          generatedAt,
          lockNotBefore,
          unresolved,
          promoted,
          repeated,
          graduated,
          excluded,
          checks,
        ]
      properties:
        digest: { $ref: "#/components/schemas/RolloverDigest" }
        generatedAt: { $ref: "#/components/schemas/RolloverInstant" }
        lockNotBefore: { $ref: "#/components/schemas/RolloverInstant" }
        unresolved: { $ref: "#/components/schemas/RolloverCount" }
        promoted: { $ref: "#/components/schemas/RolloverCount" }
        repeated: { $ref: "#/components/schemas/RolloverCount" }
        graduated: { $ref: "#/components/schemas/RolloverCount" }
        excluded: { $ref: "#/components/schemas/RolloverCount" }
        checks:
          type: array
          maxItems: 100
          items: { $ref: "#/components/schemas/RolloverCheck" }
    RolloverCheck:
      type: object
      additionalProperties: false
      required: [code, severity, count]
      properties:
        code:
          type: string
          maxLength: 40
          pattern: "^[a-z][a-z0-9_]{0,39}$"
        severity: { type: string, enum: [warning, blocker], maxLength: 7 }
        count: { $ref: "#/components/schemas/RolloverCount" }
        totalAmount: { type: integer, format: int64, minimum: 0, maximum: 9000000000000000000 }
        observedAt: { $ref: "#/components/schemas/RolloverInstant" }
    Rollover:
      type: object
      additionalProperties: false
      required: [id, status, version, sourceYearId, targetCalendar, createdAt, tracks]
      properties:
        id: { $ref: "#/components/schemas/RolloverID" }
        status: { $ref: "#/components/schemas/RolloverStatus" }
        version: { $ref: "#/components/schemas/RolloverVersion" }
        sourceYearId: { $ref: "#/components/schemas/RolloverID" }
        targetYearId: { $ref: "#/components/schemas/RolloverID" }
        targetCalendar: { $ref: "#/components/schemas/RolloverCalendar" }
        tracks:
          type: array
          maxItems: 40
          items: { $ref: "#/components/schemas/RolloverTrack" }
        createdAt: { $ref: "#/components/schemas/RolloverInstant" }
        latestJobId: { $ref: "#/components/schemas/RolloverID" }
        lockedAt: { $ref: "#/components/schemas/RolloverInstant" }
        preview: { $ref: "#/components/schemas/RolloverPreview" }
    RolloverPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          type: array
          maxItems: 200
          items: { $ref: "#/components/schemas/Rollover" }
        nextCursor: { type: string, maxLength: 512 }
    WriteRolloverClass:
      type: object
      additionalProperties: false
      required: [name, gradeLevelId, capacity, homeroom, retired]
      properties:
        name: { type: string, minLength: 1, maxLength: 50, pattern: '^[^\x00-\x1f\x7f]+$' }
        gradeLevelId: { $ref: "#/components/schemas/RolloverID" }
        capacity: { type: integer, format: int32, minimum: 1, maximum: 100 }
        homeroom:
          type: string
          enum: [carry, assign, vacant]
          maxLength: 6
        sourceClassGroupId: { $ref: "#/components/schemas/RolloverID" }
        homeroomStaffId: { $ref: "#/components/schemas/RolloverID" }
        retired: { type: boolean }
    RolloverClass:
      type: object
      additionalProperties: false
      required: [id, version, draft]
      properties:
        id: { $ref: "#/components/schemas/RolloverID" }
        version: { $ref: "#/components/schemas/RolloverVersion" }
        draft: { $ref: "#/components/schemas/WriteRolloverClass" }
        resolvedStaffId: { $ref: "#/components/schemas/RolloverID" }
        targetClassGroupId: { $ref: "#/components/schemas/RolloverID" }
    RolloverClassPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          type: array
          maxItems: 200
          items: { $ref: "#/components/schemas/RolloverClass" }
        nextCursor: { type: string, maxLength: 512 }
    WriteRolloverDecision:
      type: object
      additionalProperties: false
      required: [decision]
      properties:
        decision: { $ref: "#/components/schemas/RolloverDecisionKind" }
        trackCode: { $ref: "#/components/schemas/RolloverCode" }
        targetRolloverClassId: { $ref: "#/components/schemas/RolloverID" }
        reason: { $ref: "#/components/schemas/RolloverReason" }
        decisionReference: { $ref: "#/components/schemas/RolloverReference" }
        graduationOn: { $ref: "#/components/schemas/RolloverDay" }
    RolloverDecision:
      type: object
      additionalProperties: false
      required: [id, version, studentId, studentName, draft]
      properties:
        id: { $ref: "#/components/schemas/RolloverID" }
        version: { $ref: "#/components/schemas/RolloverVersion" }
        studentId: { $ref: "#/components/schemas/RolloverID" }
        studentName: { type: string, maxLength: 120 }
        sourceClassGroupId: { $ref: "#/components/schemas/RolloverID" }
        sourceGradeLevelId: { $ref: "#/components/schemas/RolloverID" }
        draft: { $ref: "#/components/schemas/WriteRolloverDecision" }
        sourceStatusEntryId: { $ref: "#/components/schemas/RolloverID" }
        issueCodes:
          type: array
          maxItems: 10
          items: { $ref: "#/components/schemas/RolloverCode" }
    RolloverDecisionPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          type: array
          maxItems: 200
          items: { $ref: "#/components/schemas/RolloverDecision" }
        nextCursor: { type: string, maxLength: 512 }
    LockRollover:
      type: object
      additionalProperties: false
      required: [previewDigest, academicApprovalReference, confirmWarnings]
      properties:
        previewDigest: { $ref: "#/components/schemas/RolloverDigest" }
        academicApprovalReference: { $ref: "#/components/schemas/RolloverReference" }
        confirmWarnings: { type: boolean }
    RolloverJob:
      type: object
      additionalProperties: false
      required: [id, rolloverId, kind, status, progress]
      properties:
        id: { $ref: "#/components/schemas/RolloverID" }
        rolloverId: { $ref: "#/components/schemas/RolloverID" }
        kind: { type: string, enum: [preview, lock], maxLength: 7 }
        status: { type: string, enum: [queued, running, succeeded, failed], maxLength: 9 }
        progress: { type: integer, format: int32, minimum: 0, maximum: 100 }
        failureCode: { $ref: "#/components/schemas/RolloverCode" }
        planVersion: { $ref: "#/components/schemas/RolloverVersion" }
    WriteRolloverReconciliation:
      type: object
      additionalProperties: false
      required: [system, semesterNumber, sourceVersion, sourceOn, result, evidenceReference]
      properties:
        system: { $ref: "#/components/schemas/RolloverSystem" }
        semesterNumber: { type: integer, format: int32, enum: [1, 2] }
        sourceVersion: { $ref: "#/components/schemas/RolloverReference" }
        sourceOn: { $ref: "#/components/schemas/RolloverDay" }
        syncedAt: { $ref: "#/components/schemas/RolloverInstant" }
        result:
          type: string
          enum: [matched, differences, unavailable]
          maxLength: 11
        programmeCode: { $ref: "#/components/schemas/RolloverCode" }
        cutoffOn: { $ref: "#/components/schemas/RolloverDay" }
        cutoffReference: { $ref: "#/components/schemas/RolloverReference" }
        programmeResult:
          type: string
          enum: [pending, accepted, not_accepted]
          maxLength: 12
        evidenceReference: { $ref: "#/components/schemas/RolloverReference" }
    RolloverReconciliation:
      type: object
      additionalProperties: false
      required: [id, previewDigest, recordedAt, evidence]
      properties:
        id: { $ref: "#/components/schemas/RolloverID" }
        previewDigest: { $ref: "#/components/schemas/RolloverDigest" }
        recordedAt: { $ref: "#/components/schemas/RolloverInstant" }
        evidence: { $ref: "#/components/schemas/WriteRolloverReconciliation" }
    RolloverReconciliationPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          type: array
          maxItems: 200
          items: { $ref: "#/components/schemas/RolloverReconciliation" }
        nextCursor: { type: string, maxLength: 512 }
```

Class `carry` requires a source class and an eligible effective staff member on both boundary dates. `assign`
requires a scoped staff ID. `vacant` omits it; require explicit principal acknowledgement of a vacancy. `retired`
classes have no assigned decisions at lock. Preserve plan class IDs independently of live class IDs.

`promote` and `repeat` require a track and a valid destination class. `repeat` also requires
`decisionReference` and an allowed school reason. `graduate` requires a track, a reference and a date in source
semester 2 within the pupil's active status history. It has no destination. `exclude` is generated from a verified
departure; the operator cannot use it to create a departure. `unresolved` and any open row blocker are incompatible
with lock. A source-grade or class move updates the candidate projection and forces explicit review of any
previous decision affected by the move.

External evidence is tied to the old even or new odd semester of the locked plan. `syncedAt` records an
operator-attested observed sync and must not be in the future. Absence means no verified sync evidence. An
`unavailable` comparison omits `syncedAt` and any accepted programme status. The programme code, cutoff date and
published cutoff reference are either all present or all absent. A programme outcome needs those three and
independent acceptance evidence in `evidenceReference`. Do not infer acceptance from matching learner counts.
Record corrected or newer evidence by appending another observation; latest observation is not proof of a
different programme or semester.

### Errors

| Code                         | Status | Title (shown to users)             | When                                                                                         |
| ---------------------------- | ------ | ---------------------------------- | -------------------------------------------------------------------------------------------- |
| `rollover-year-conflict`     | 409    | Tahun ajaran bertabrakan           | Source is no longer active or target conflicts with an existing year.                        |
| `rollover-exists`            | 409    | Rencana tahun ajaran sudah ada     | This unit already has a plan for the source year.                                            |
| `rollover-not-editable`      | 409    | Rencana belum bisa diubah          | Plan state does not allow the change.                                                        |
| `semester-dates-invalid`     | 422    | Tanggal semester tidak sesuai      | Boundary is missing, out of year, overlapping or inconsistent.                               |
| `rollover-grade-invalid`     | 422    | Jenjang kelas tidak sesuai         | Track or grade is unknown, out of scope, nonterminal or archived.                            |
| `rollover-class-conflict`    | 422    | Periksa kelas tujuan               | Duplicate normalized name, invalid homeroom plan or class remains occupied.                  |
| `rollover-decision-invalid`  | 422    | Periksa keputusan murid            | Decision fields or verified source status do not match.                                      |
| `rollover-not-reversible`    | 409    | Pratinjau tidak bisa dibatalkan    | A lock is queued, executing or committed, or no preview awaits review.                       |
| `rollover-preview-stale`     | 409    | Periksa ulang rencana              | Current material facts, revision or required safety checks differ from the approved preview. |
| `rollover-review-open`       | 409    | Masa peninjauan belum selesai      | Less than 48 hours have elapsed since the verified preview.                                  |
| `rollover-too-early`         | 409    | Tahun ajaran baru belum dimulai    | The target school day has not arrived in Asia/Jakarta.                                       |
| `rollover-blocked`           | 409    | Selesaikan pemeriksaan rencana     | Blocking checks remain or warnings are unacknowledged.                                       |
| `same-person-refused`        | 422    | Persetujuan harus oleh orang lain  | Principal is the maker or last editor of the approved revision.                              |
| `rollover-not-locked`        | 409    | Kunci tahun ajaran terlebih dahulu | Reconciliation or promotion export has no locked decisions yet.                              |
| `rollover-reference-invalid` | 422    | Periksa bukti pencocokan data      | System, period, synchronisation or programme evidence is invalid or incompatible.            |
| `school-year-closed`         | 409    | Tahun ajaran sudah ditutup         | Existing owner mutation targets a closed period.                                             |
| `audit-unavailable`          | 503    | Catatan akses belum tersedia       | The required protected-read audit cannot commit.                                             |

All other problems use shared types. When an ordinary owner route attempts a change to a closed year,
`school-year-closed` is checked transactionally through the shared roster guard. No error returns personal
values, approval references from another unit or raw remote errors.

### Events

All new events are declared in `roster/events.go`. Publish through the same transaction as the state change.
Event envelopes and bodies identify a single unit. No names, school or civil identifiers, financial values or
external references enter the outbox. The existing 0007 event families retain their original owner schemas.

| Event                         | Published when                                                 | Payload                | Consumers                                               |
| ----------------------------- | -------------------------------------------------------------- | ---------------------- | ------------------------------------------------------- |
| `roster.rollover_previewed`   | A verified preview revision is saved (FR-004).                 | `RolloverPreviewedV1`  | None in v0.5.0; notices are queued directly.            |
| `roster.rollover_rolled_back` | Principal invalidates a provisional preview (FR-006).          | `RolloverRolledBackV1` | None in v0.5.0.                                         |
| `roster.rollover_locked`      | Old and new year states and placement results commit (FR-007). | `RolloverLockedV1`     | None in v0.5.0; finance reacts to people status events. |

```yaml
components:
  schemas:
    RolloverPreviewedV1:
      type: object
      additionalProperties: false
      required: [unit_id, rollover_id, preview_id, source_year_id]
      properties:
        unit_id: { type: string, format: uuid, maxLength: 36 }
        rollover_id: { type: string, format: uuid, maxLength: 36 }
        preview_id: { type: string, format: uuid, maxLength: 36 }
        source_year_id: { type: string, format: uuid, maxLength: 36 }
    RolloverRolledBackV1:
      type: object
      additionalProperties: false
      required: [unit_id, rollover_id, preview_id, source_year_id]
      properties:
        unit_id: { type: string, format: uuid, maxLength: 36 }
        rollover_id: { type: string, format: uuid, maxLength: 36 }
        preview_id: { type: string, format: uuid, maxLength: 36 }
        source_year_id: { type: string, format: uuid, maxLength: 36 }
    RolloverLockedV1:
      type: object
      additionalProperties: false
      required: [unit_id, rollover_id, preview_id, source_year_id, target_year_id, effective_on]
      properties:
        unit_id: { type: string, format: uuid, maxLength: 36 }
        rollover_id: { type: string, format: uuid, maxLength: 36 }
        preview_id: { type: string, format: uuid, maxLength: 36 }
        source_year_id: { type: string, format: uuid, maxLength: 36 }
        target_year_id: { type: string, format: uuid, maxLength: 36 }
        effective_on: { type: string, format: date, maxLength: 10 }
```

At lock, roster also publishes `roster.enrolment_changed` and `roster.homeroom_assigned` when writing the
normal 0007 placement and assignment records. People publishes `people.student_status_changed` with
`event: graduated` once per graduation status entry. 0013 consumes it exactly as for an individually recorded
graduation (same event, effective date and status entry ID): it freezes the account for deposits and the balance is
paid through its withdrawal flow. 0029 only cancels any payable batch line of the graduate. Roster dispatches no
payout instruction. Existing access and notice subscribers use the owner payloads.

| Consumed event                  | Owner and payload             | Reaction                                                                                                                                                                             |
| ------------------------------- | ----------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `people.student_status_changed` | 0007 `StudentStatusChangedV1` | Mark an affected open projection stale after a material source status change; run the usual enrolment handling only if the target year is writable.                                  |
| `people.student_transferred`    | 0007 `StudentTransferredV1`   | Rebuild the affected unit's projection inputs or mark them stale; never use a counterpart unit's row as the effective local status.                                                  |
| `people.staff_assignment_ended` | 0007 `StaffAssignmentEndedV1` | Recheck affected carry/assign plans only for this unit and effective date. Once closed, preserve historical records and let ordinary open-year handling protect current assignments. |

Handle each through `event.Once`. Notice queueing follows FR-010 via `notify.Enqueue`. A delayed event or outbox
replay may refresh an open draft but cannot invalidate a locked projection; check current state before marking
anything stale. Readers use the persisted status and do not wait for notice delivery. An in-unit worker reads committed
transitions and enqueues the notices in a separate audited transaction. Its source key deduplicates each recipient.

### Module contracts

#### Module contracts exposed

`roster/contract.go` declares the types 0029 implements. An implementation registers by owner at startup and
returns a bounded list of aggregate checks. It reads in the checked unit, receives no sensitive strings, does
not mutate domain data and never calls back into the rollover workflow. The roster package does not import
finance. The application wires the implementations through interfaces.

```go
type RolloverOutcome string // unresolved | promote | repeat | graduate | exclude

type RolloverStudent struct {
    StudentID    people.StudentID
    Outcome      RolloverOutcome
    GraduationOn *value.Date
}

type RolloverPlanView struct {
    ID                    value.ID
    UnitID                value.ID
    SourceYearID          SchoolYearID
    SourceEndsOn          value.Date
    TargetStartsOn        value.Date
    Students              []RolloverStudent // deterministic StudentID order
}

type CheckItem struct {
    Code        string
    Severity    string // warning | blocker
    Count       int32
    TotalAmount *value.Rupiah
    ObservedAt  *time.Time
}

type RolloverCheck interface {
    Check(ctx context.Context, plan RolloverPlanView) ([]CheckItem, error)
}

type SchoolYearWriteGuard interface {
    AssertSchoolYearWritable(ctx context.Context, tx pgx.Tx, id SchoolYearID) error
}
```

`SchoolYearWriteGuard` checks the year inside the caller's tenant transaction and serialises that mutation
against lock. Return `roster.ErrNotFound` for an absent scoped year and a typed closed-year error mapped to
`school-year-closed`. The core owner and releases with academic-year mutations attach the guard to ordinary
writes. Year-independent people identity, payout and fee settlement do not call the academic guard.

#### Module contracts consumed

| Owner              | Existing Go signature or interface                                                                                                                                                                                                                                                                                                                                | Use                                                                                                                                  |
| ------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| 0003 auth          | `Subject(ctx context.Context) (AccountID, bool)`                                                                                                                                                                                                                                                                                                                  | Recorded maker, authenticated requester and principal.                                                                               |
| 0004 org           | `Unit(ctx context.Context, id UnitID) (UnitInfo, error)`                                                                                                                                                                                                                                                                                                          | Scoped education level, foundation, NPSN and NSM.                                                                                    |
| 0005 access        | `Can(ctx context.Context, permission string, target Target) error`, `HoldersOf(ctx context.Context, permission string, target Target) ([]value.ID, error)`, `CurrentStaff(ctx context.Context) (value.ID, error)`                                                                                                                                                 | Enforce permission, select authorised principal recipients, resolve requesting staff.                                                |
| 0006 entitlement   | `Check(ctx context.Context, module string, write bool) error`, `State(ctx context.Context, unit org.UnitID, module string, on value.Date) (State, error)`                                                                                                                                                                                                         | Core write gate, read-only history and finance readiness metadata.                                                                   |
| 0007 roster        | `CurrentSemester(ctx context.Context, on value.Date) (SemesterInfo, error)`, `ClassGroupOf(ctx context.Context, s people.StudentID, on value.Date) (ClassGroupID, error)`, `StudentsIn(ctx context.Context, c ClassGroupID, on value.Date) ([]people.StudentID, error)`, `HomeroomOf(ctx context.Context, c ClassGroupID, on value.Date) (people.StaffID, error)` | Reuse dated projections for authorised UI reads and comparisons. Owner transaction reads at lock are in the roster module.           |
| 0007 people        | `Student(ctx context.Context, id StudentID) (StudentInfo, error)`, `StudentsByIDs(ctx context.Context, ids []StudentID) ([]StudentInfo, error)`, `Staff(ctx context.Context, id StaffID, on value.Date) (StaffInfo, error)`, `StaffAssignable(ctx context.Context, id StaffID, on value.Date) error`                                                              | Scoped display (batch up to 500), status preview and effective homeroom eligibility. At lock use the transactional extension below.  |
| 0008 kernel/export | `Name() string`, `Title() string`, `Permission() string`, `Filters() []string`, `Columns() []Column`, `Rows(ctx context.Context, filters map[string]string, yield func(row []any) error) error`                                                                                                                                                                   | Existing `export.Source` and `Column` registry for locked promotion lists. The source is owned by roster.                            |
| 0009 audit         | `Record(ctx context.Context, tx pgx.Tx, e Entry) error`, `RecordRead(ctx context.Context, r Read) error`                                                                                                                                                                                                                                                          | Commit write evidence in the caller's transaction and fail closed for protected reads.                                               |
| 0015 notify        | `Enqueue(ctx context.Context, tx pgx.Tx, m Message) error`                                                                                                                                                                                                                                                                                                        | Existing `work_status` in-app template with `unitName`, `statusLabel`, `link` and one stable source key per state and plan revision. |
| 0029 finance       | `func (c *PayoutRolloverCheck) Check(ctx context.Context, plan roster.RolloverPlanView) ([]roster.CheckItem, error)`                                                                                                                                                                                                                                              | Bind existing implementation to the interface above. 0029 owns status-event processing and never receives a direct payout command.   |

Install the owner dependencies below before enabling the affected stories.

- **0005 access (declared in spec 0005).** Seed permissions in the operations table including
  `roster.rollover_export.read`, resolve them in the recorded unit, and add
  `CanRunRollover(ctx context.Context, tx pgx.Tx, account value.ID, permission string) error`
  for a worker to recheck the recorded actor at execution. It uses current unit, current role/revocation and
  the recorded job capability, and must serialise revocation with the checked commit. The job context is a
  system actor carrying attribution, never a user session.
- **0006 entitlement (declared in spec 0006).**
  `CheckRolloverWrite(ctx context.Context, tx pgx.Tx, on value.Date) error`. Check current scoped Core write
  availability under its owner lock through academic commit, using the Asia/Jakarta day of execution.
- **0007 people (declared in spec 0007).**
  `RolloverCohort(ctx context.Context, tx pgx.Tx, from, through value.Date, ids []StudentID) ([]RolloverStatus, error)`
  returns the active population at `through` union requested IDs with source placements, including scoped
  status history revisions and effective dates. IDs from any other unit fail closed. Pagination of the full
  population, if needed, stays inside the people owner rather than mixing read snapshots. The result includes
  stable student ID, current and cutoff status and qualifying status-entry IDs, but no personal strings.
  `RolloverStaffAssignable(ctx context.Context, tx pgx.Tx, id StaffID, on value.Date) error` validates the target
  effective authority under the same unit's mutation fence.
  `ApplyRolloverGraduations(ctx context.Context, tx pgx.Tx, items []RolloverGraduation) ([]RolloverGraduated, error)`
  appends normal graduation status entries and publishes the 0007 event in the caller's transaction.
  Each input carries `StudentID`, plan and decision IDs, effective date, expected status revision and the
  principal's verified decision reference. Each result gives the student and durable status-entry ID.
  People consumes primitive IDs and its own types and does not import roster. Compare-and-set current status,
  and refuse invalid historical transitions. Owner writes affecting the captured source population and staff
  eligibility participate in the same unit fence so an admitted, transferred or reassigned record cannot evade the
  recheck.
- **0007 roster (declared in spec 0007).** Existing year/semester/class operations, imports and enrolment or
  homeroom projection writers use the 0028 `SchoolYearWriteGuard`. Establish the unit mutation fence for
  competing structural changes. Ordinary activation shall reject a year reserved by an open rollover.
- **0004 org (declared in spec 0004).**
  `RolloverStream(ctx context.Context, tx pgx.Tx, id UnitID) (RolloverStream, error)` returns the approved registry
  route (`sekolah`, `madrasah`, `pesantren`), institutional identifier references, registered track eligibility and
  revision. NSPP is optional issued text, never inferred or constrained by an unverified issuer format. The owner
  verifies classification independently of shared campus data.
- **0019 finance (declared in spec 0019).**
  `RolloverArrears(ctx context.Context, tx pgx.Tx, from, through value.Date, students []people.StudentID) (RolloverArrears, error)`
  returns counts of scoped outstanding original invoices and checked integer rupiah totals for the supplied
  cohort. The dates identify the rollover year; include unpaid invoices issued by its end even when they
  originated before its start. Use the invoice and
  allocation owner view, including arrears from earlier periods. The hook may call it with distinct cohorts.
  Use the read-only next-year filter on 0019's `listFeeInvoices` for still-open original invoices linked by
  the same pupil and unit.
  Current outstanding amount remains calculated by 0019 as receipts and reversals arrive. Do not duplicate
  original invoices or create collection orders in this hook.
- **0029 finance (declared in spec 0029).** Use the registered check for units with savings history.
  `RolloverCheck.Check` returns a blocker when source inspection is unavailable.
  Missing registration or unsafe history shall fail closed until the finance owner verifies there is no savings
  data to check. A positive balance or pending approval reported by FR-024 remains a warning, not academic ineligibility.

#### Exit-export dataset (for 0021)

Register the `export.Source` dataset `roster.year_rollovers` through the 0008 export registry: rollover plans, class proposals, decisions and reconciliations. It is included in the
full export (rule "Pay for what you use") and excludes preview job files.

## Data

New tables are in `roster` with `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`, `ENABLE` and `FORCE
ROW LEVEL SECURITY` and the 0004 unit policy. Grants are to `cendekia_app` for only the verbs shown. A unit scope
is obtained from the authenticated request or scoped job, never a field from a client. UUIDs are server-generated.
Composite FKs include `unit_id` and remain within roster. Add same-schema unique `(unit_id, id)` keys to existing
roster FK parents if necessary. Other modules' IDs have no database FK. Listed columns are non-null unless marked
nullable. `timestamptz` values are instants. School dates use `date`.

| Table                     | Columns and keys                                                                                                                                                                                                                                                                                                                                                                                                                                        | Checks and indexes                                                                                                                                                                                                                                                                                                                                                          |
| ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `rollover_plan`           | `unit_id, id uuid` PK; `source_year_id uuid` FK; `target_name text`; `target_starts_on, target_ends_on date`; `odd_ends_on date` nullable; `calendar_ref text` nullable; `reserved_year_id, target_year_id uuid` nullable FK; `creator_account_id, editor_account_id, creator_staff_id uuid`; `status text`; `version integer DEFAULT 1`; `current_preview_id uuid` nullable FK; `created_at, updated_at timestamptz`; `locked_at timestamptz` nullable | Unique `(unit_id, source_year_id)`; one nonlocked plan per unit, partial unique `(unit_id) WHERE status <> 'locked'`. Year name format and range, odd boundary strictly before end, version positive, statuses from schema; target year and lock instant iff locked; the reserved year, when present, cannot equal the source. Index `(unit_id, created_at DESC, id DESC)`. |
| `rollover_track`          | `unit_id, plan_id uuid, code text` PK; `approval_ref text`                                                                                                                                                                                                                                                                                                                                                                                              | Plan FK, track code and approval reference checks from schema.                                                                                                                                                                                                                                                                                                              |
| `rollover_track_stage`    | `unit_id, plan_id uuid, track_code text, position smallint` PK; `grade_level_id uuid` FK                                                                                                                                                                                                                                                                                                                                                                | Track FK; position 1–20, grades unique within track; application checks contiguous order and terminal rules when replacing the map.                                                                                                                                                                                                                                         |
| `rollover_class`          | `unit_id, plan_id, id uuid` PK; `source_class_group_id uuid` nullable FK; `grade_level_id uuid` FK; `homeroom_staff_id uuid` nullable; `target_class_group_id uuid` nullable FK; `name, name_key, homeroom_mode text`; `capacity smallint`; `retired boolean DEFAULT false`; `version integer DEFAULT 1`; `created_at, updated_at timestamptz`                                                                                                          | Plan FK; normalized name unique among non-retired classes in plan, `(unit_id, plan_id, name_key, id)` listing index, 1–100 capacity, 1–50 characters, positive version; modes from schema with carry requiring source and assign requiring staff.                                                                                                                           |
| `rollover_decision`       | `unit_id, plan_id, id uuid` PK; `student_id uuid`; `source_class_group_id, source_grade_level_id uuid` nullable FK; `source_grade_position smallint` nullable; `target_class_id uuid` nullable; `track_code, reason, decision_ref text` nullable; `graduation_on date` nullable; `source_status_entry_id uuid` nullable; `decision text`; `version integer DEFAULT 1`; `created_at, updated_at timestamptz`                                             | Unique `(unit_id, plan_id, student_id)`; plan FK, target class and track FKs scoped to plan. Decision and reason checks from schema, generated exclusions require status entry, no destination for graduation or exclude, positive version. Index `(unit_id, plan_id, source_grade_position, id)`.                                                                          |
| `rollover_preview`        | `unit_id, plan_id, id uuid` PK; `plan_version integer`; `digest bytea`; `input_revisions, projection jsonb`; `stats jsonb`; `checks jsonb`; `created_at, lock_not_before timestamptz`                                                                                                                                                                                                                                                                   | Plan FK; unique `(unit_id, plan_id, plan_version)`; 32-byte digest, positive version, object stats, comparison projection and revisions, array checks, no personal strings. Lock time at least 48 hours after creation. Plan's preview FK includes plan ID.                                                                                                                 |
| `rollover_job`            | `unit_id, id uuid` PK; `plan_id uuid`; `preview_id uuid` nullable; `requested_version, progress, attempt integer`; `kind, status text`; `requester_account_id uuid`; `approval_ref text` nullable; `acknowledged_warnings boolean`; `failure_code text` nullable; `created_at, next_attempt_at timestamptz`; `attempt_lease_until, finished_at timestamptz` nullable                                                                                    | Plan and same-plan preview FKs; kind/status from schema, attempt 0–5, progress 0–100. Unique `(unit_id, plan_id, kind, requested_version)` and at most one queued/running job per plan via partial unique index. Lock requires preview, approver and evidence. Index `(status, next_attempt_at, unit_id, id)`.                                                              |
| `rollover_result`         | `unit_id, plan_id, id uuid` PK; `preview_id, decision_id uuid`; `student_id uuid`; `decision text`; `snapshot jsonb`; `target_enrolment_id uuid` nullable FK; `status_entry_id uuid` nullable; `created_at timestamptz`                                                                                                                                                                                                                                 | Plan and same-plan preview/decision FKs. Unique `(unit_id, plan_id, decision_id)`; exactly one target enrolment for promote/repeat; graduation and exclude use status-entry links. Snapshot retains scoped grade/rombel names, dates and unit institutional reference used in comparison. It excludes all pupil names and identifiers other than internal ID.               |
| `rollover_reconciliation` | `unit_id, plan_id, id uuid` PK; `preview_id, recorder_account_id uuid`; `system, source_version, comparison, evidence_ref text`; `source_on date`; `semester_number smallint`; `synced_at timestamptz` nullable; `programme_code, cutoff_ref, programme_result text` nullable; `cutoff_on date` nullable; `recorded_at timestamptz`                                                                                                                     | Plan and same-plan preview FKs; enums and evidence checks from schema. Index `(unit_id, plan_id, recorded_at DESC, id DESC)`. Append only.                                                                                                                                                                                                                                  |

Plan, target classes, decisions and jobs allow SELECT/INSERT/UPDATE. Tracks and their stages are replaced
atomically as provisional plan configuration under the plan lock. Grant DELETE only for those draft
configuration rows through the guarded write; prior confirmed previews retain their mapping revisions. Previews,
results and reconciliation evidence use SELECT/INSERT only and a trigger rejecting UPDATE and DELETE. Result
evidence stores internal references, year and period keys, and available approved source key references. The
export assembles permitted live identity fields through people rather than copying them into immutable results.
Include the export generation time so corrected identity fields are distinguishable from the locked academic
decisions.

Reuse roster's module-local inbox, outbox and idempotency layout from 0007. Add the year write guard and
unit serialization fence with the existing school year active unique constraint intact. Grant no deletion
or update to finance ledger history. Existing 0009 owner schedules apply to education and audit evidence,
and 0008 expires generated personal files. No automatic migration creates a plan, activates a year, rewrites
a historic date or backfills a graduation. Keep source and target academic history under the unit's approved
school records retention schedule. [School records](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

## Behaviour

### Plan and jobs

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> preview_queued: request preview
    stale --> preview_queued: refresh preview
    preview_queued --> previewing: claim
    previewing --> review: verified projection
    previewing --> draft: preview failed
    review --> stale: material change
    review --> draft: roll back preview
    stale --> draft: roll back preview
    review --> lock_queued: principal confirms
    lock_queued --> locking: claim
    locking --> review: recoverable failure without change
    locking --> stale: stale input or authority
    locking --> locked: atomic apply
    locked --> [*]
```

```mermaid
stateDiagram-v2
    [*] --> queued
    queued --> running: acquire lease
    running --> queued: retry same job
    running --> succeeded: outcome committed
    running --> failed: terminal failure
    succeeded --> [*]
    failed --> [*]
```

```mermaid
sequenceDiagram
    actor O as Unit operator
    actor P as Principal
    participant R as Roster
    participant W as Scoped worker
    participant Pe as People
    participant F as Finance
    participant E as Exporter
    O->>R: Create and configure plan
    O->>R: Request preview with version and key
    R-->>O: 202 preview job
    R->>W: Claim preview in unit
    W->>Pe: Check effective status and staff eligibility
    W->>F: Read payout warnings and original fee arrears
    W->>R: Save verified review projection
    P->>R: Lock with current digest after review
    R-->>P: 202 lock job
    R->>W: Claim one lock job
    W->>R: Recheck actor, year and approved projection
    W->>Pe: Append graduation and outbox in transaction
    W->>R: Commit year switch, placements and outbox
    Pe-->>F: Deliver graduation status after commit
    O->>E: Request locked promotion worksheet
    E-->>O: Temporary download after audit
    O->>R: Record verified comparison and official evidence
```

### Prepare and review

1. Resolve source year, two semesters, unit level and registry stream. Require the source year's end and next
   dates from BR-001. Hold at most one open plan per unit. A planned year with the target name can be reserved
   and reused only if its calendar can be made identical under the owner rules, it has no classes, enrolments
   or linked year-dependent records, and the principal approves reuse through the preview. A conflicting
   populated target stays untouched and blocks rollover until reconciled through the ordinary owner workflow.
   Reserve the eligible target while an open plan exists and recheck it at lock.
2. Form the candidate cohort from pupils with source-semester records plus local pupils active at the source
   end date. Include a pupil with no usable final-semester placement as unresolved. Exclude verified previous
   exits with recorded effective date/status. Target-year intake after the source close is outside this cohort
   and follows admission after the year is available. If a pupil's placement or status changes during
   preparation, retain the old decision as prior evidence in the preview history or audit and require review.
3. Require both the configured semester boundary and the approved calendar reference. Use configured track order to propose the next grade. A sole eligible target class can be suggested.
   Where several classes qualify, leave assignment for the operator. A terminal-grade candidate stays pending
   until the school decision reference and graduation date are recorded. Retained pupils require an explicit
   repeat decision. Show class totals against capacity, dual membership conflicts, unresolved assignments,
   planned homeroom substitutions, the finance warnings from 0029 and preserved fee arrears totals.
4. Produce a snapshot from scoped revisions, sorted decisions, target-class rules, dates and configuration, including any reserved target data.
   Include warning codes and counts when material to the decision. Store canonical UTF-8 JSON and SHA-256 digest
   over that scope, excluding volatile observations and checks' live rupiah values. Store the resolved
   ID-only projection with the digest so the reviewer can reconstruct the decision set after later edits. No names or national IDs
   enter the digest inputs. Stable identifiers preserve review evidence. An unexpected change to an approved
   participant, tracked status or newly required warning needs a fresh digest and another review period.
   A source merely unavailable yields a failed or blocked preview. A verified projection with blockers can be
   reviewed but cannot lock.
5. The review begins at database commit time. The earliest lock time is the later of 48 hours after that instant
   and 00:00 WIB on the target year's first day. Before confirmation, rollback invalidates the preview, retains
   draft choices and evidence, and keeps the source active. The next preview recalculates from current state.
   Before the next year is active, do not silently admit new-year attendance, placement or collection category
   changes into the old year. Date-independent liabilities and ordinary payments remain available under finance's
   own rules.

### Atomic lock

1. Claim the queued job using a lease. After a bounded transient failure, retry the same job at 1, 5, 15 and
   60 minutes up to the budget in NFR-004. A terminal job failure leaves the plan in review if material input is
   still current, otherwise stale. It preserves the earliest lock time of the same verified preview. A principal
   can request a new job for the same preview using the new plan ETag and a new key. A completed replay returns the
   original job.
2. Acquire the unit mutation fence and lock the plan, participating years, roster state and owner's relevant
   status and staff revisions in stable order. Recheck the recorded principal's permission, maker separation,
   Core write status, dates, current preview digest, relation checks and finance readiness. Authoritative writes
   affecting reviewed people and assignments also acquire the fence. At lock, read-only finance checks observe
   current obligations. Ordinary account movements cannot alter cohort or academic decisions. If finance routing
   is absent for an affected liability, fail pending and preserve the prior year. Record current warning snapshot
   and any acknowledged outcomes. If no relevant records exist, store an explicit zero check, never a fabricated
   zero from a timeout.
3. While the old year is still writable inside the same transaction, append graduation status and the necessary
   effective enrolment endings for graduates according to 0007. Preserve source term and class membership,
   including coherent graduate effective dates. Other existing memberships reach their historical semester
   boundary as originally recorded. Close the source year, then activate or create the verified target with both
   semesters, create target classes and effective assignments, and write first-semester enrolments beginning
   on the first school-year date. Classes belong to the year; no second-semester placements are pre-created.
   Mark planned vacancies explicitly. A homeroom assignment left behind expires with its source class/year;
   the educator's employment and other unit roles are unaffected. Store immutable results, approval evidence,
   plan lock and existing domain events. If the process crashes before commit, no graduation or new year is
   visible. After commit, subsequent academic writes to the closed year return `school-year-closed`, including
   importing historical rows or replaying an unrelated status event against a closed projection.
4. Publish after commit. 0013 reads each graduate status entry, freezes the account and leaves the balance owed
   to the student until a guardian collects it through a withdrawal; 0029 cancels any payable batch line. Unpaid liability
   stays traceable by pupil and origin unit. Continuing pupils keep the same accounts. Arrears do not generate a
   journal, day close, charge, receipt or payment order. Settlements against an older invoice can still reduce
   its current balance. 0019's projection references the original invoice year even across multiple rollovers.

### Government comparison and export

The locked revision offers CSV/XLSX rows ordered by source grade position, scoped rombel reference and decision ID.
Include unit name and eligible institutional code, source year and actual odd/even boundaries, source semester and
rombel, result, next year/semester and destination rombel for placed pupils, and effective graduation date where
relevant. Use an authorised scoped NISN, optional existing opaque official pupil/rombel key and, if needed for
matching, the recorded pupil name. If no external key exists, include the local ID explicitly marked local; never
invent a Dapodik UUID. Use a header or companion sheet for mapping date, time zone, locked revision, generation time
and the applicable target system. Preserve leading zeros as text. Follow 0008's formula, access and expiry controls.

Operator sequence for a sekolah is local validation → manual comparison with the matching Dapodik semester →
authorised official sync when available → independent programme acceptance check. e-Rapor comparison uses the
same scoped source references where the export and official level support them. MI/MTs/MA reconcile EMIS and
applicable RDM separately; EMIS evidence may reference BAP. A pesantren track references verified Pontren evidence
when available and otherwise the unit's own approved list. Preserve applicable institutional namespace even on
shared sites. Record the version, source date and issuer's separately published programme cutoff per cycle.
An outside outage does not block local lock when the unit's own records are verified. A failed promotion export
reuses the locked decision set when retried via 0008.

## Threat model

| Asset and actor                                                              | Abuse or failure                                                                                    | Control                                                                                                                                        |
| ---------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| Children's roster and household identity; unrelated operator or forged scope | Reads or edits another unit's plan or uses sibling records across a foundation.                     | Forced RLS, unit-bound parent keys and cursors, both permission and relationship checks, no foundation or console writes.                      |
| School decisions; compromised maker or stale reviewer                        | Graduates the wrong cohort or opens two years.                                                      | Maker-principal separation, controlled reasons/evidence, 48-hour review, version/digest comparison, owner fence and one-active-year invariant. |
| Historic reports; an ordinary writer, import or delayed event                | Retroactively rewrites closed classes and placements.                                               | Owner year guard in same transaction, no ordinary reopening, application tests on imports and asynchronous owner reactions.                    |
| Savings liabilities, fees and custody; worker retry or approval race         | Posts duplicate payout, falsifies opening balances, or writes off charges based on academic status. | Financial checks only, domain graduation event after commit, owner status-entry dedupe, original books and invoice IDs, and no money command.  |
| Sensitive files; reader, URL leak or malicious spreadsheet input             | Exfiltrates protected identifiers or evaluates a formula in exported cells.                         | Purpose-bound source, minimal recipient relation and columns, 0008 audit and private short-lived download, safe cell encoding and expiry.      |
| Official record integrity; operator or unavailable external service          | Mistakes a local decision or failed sync for a programme acceptance.                                | Versioned evidence per cycle and route, distinct result fields, institution namespace, no direct government write or success inference.        |
| Availability and audit; crashed worker or temporary provider failure         | Strands the unit halfway through a rewrite or exposes sensitive error values.                       | One atomic commit, keyed jobs and outbox, bounded retries, fail-closed protected audit, nonsecret diagnostics and role-scope recheck.          |

## Acceptance Criteria

### AC-001: C1 happy path: open the next school year from a reviewed plan

Covers: FR-001, FR-002, FR-003, FR-004, FR-006, FR-007, BR-001, BR-005, NFR-001, UX-001, UX-002

Given an active July–June SD year, two semesters, an approved calendar and a preview with eligible
destinations, when a different principal locks after the review window and start day, then the job closes the
old year, opens one new year with both semesters, creates first-semester placements and carries approved
homerooms. It leaves old class counts and non-graduating pupil histories intact.

### AC-002: C2 validation: reject conflicting years and unsupported dates

Covers: FR-001, FR-007, BR-001, BR-005

Given a prior-year or overlapping source, an invalid odd semester boundary or a target year already containing
live records, when the operator submits it or the principal attempts lock, then the appropriate conflict or
validation error is returned and no existing calendar or placement changes.

### AC-003: C2 validation: repeat, graduate and track rules

Covers: FR-002, FR-003, FR-004, BR-002, BR-003, UX-001

Given TK B, MI VI, MTs IX, MA XII, three- and four-year SMK class XII, a Pontren track with no verified terminal
stage and an earlier transfer out, when preview runs, then it offers graduation only for the applicable terminal
grades with school approval, promotes the four-year class XII only to XIII, flags the unverified track and
excludes the verified transfer. A repeated grade with missing school evidence and an active pupil with no
usable placement remain blockers.

### AC-004: C3 permission: principal review and recheck actor authority

Covers: FR-001, FR-006, FR-007, FR-009, FR-010, FR-011, BR-005, NFR-001, UX-002

Given a maker who also has the principal role, a homeroom teacher and a principal with later revoked rights,
when they try to confirm, roll back, export or execute a queued lock outside their authority, then they see no
action or receive the appropriate refusal. Same-person approval records no job, and revocation before commit
causes no year switch.

### AC-005: C4 tenancy: foundation units do not share the cohort or lock

Covers: FR-001, FR-003, FR-004, FR-007, FR-009, BR-001, BR-003, BR-006, NFR-001

Given an SD and an MTs under one foundation, when the SD operator forges the MTs unit header or IDs and both
units independently lock valid plans, then the forged operations fail and each job only sees its own pupils,
staff, classes, file, debts and event IDs. One unit's outage or lock does not change the other calendar.

### AC-006: C5 concurrency: durable replay and compare-and-set

Covers: FR-004, FR-006, FR-007, BR-005, NFR-001, NFR-004

Given a preview version, a retrying client and two competing changes, when the same idempotency key and body
are retried, then one job is returned with the replay header. A different body fails with 422. Missing ETag
returns 428, stale ETag returns 412, and two confirmations or a competing ordinary activation cannot open
two years or produce a second graduation event.

### AC-007: C6 money and limits: carry accounts and arrears without posting

Covers: FR-005, FR-007, BR-004, NFR-001, NFR-004

Given a continuing pupil with savings and arrears, a graduate with a positive balance, and a pending debit,
when the unit locks, then the continuing account and original invoice/receipt IDs survive unchanged, and the
new year's arrears view points to the existing open invoices. The graduate's status event freezes the account once
in 0013 (balance still owed) and cancels any 0029 batch line. No rollover journal, new fee, duplicate payout or cash movement occurs.

### AC-008: C7 audit: preserve approval, cutoff and provenance

Covers: FR-008, FR-009, FR-010, BR-006, NFR-001, NFR-003

Given an approved preview, when the principal locks and the operator later requests a file, then audit can
identify the version, unit, actors, approval and transition using allowed evidence. No logs, audit diff or
event body contain a pupil's name, national identifier or financial value. A protected read whose audit cannot
commit provides no file link or pupil rows.

### AC-009: C8 notice: tell both responsible staff without pupil details

Covers: FR-004, FR-007, FR-010, FR-012, NFR-004

Given a job that reaches review, fails or locks, when its state is committed and notification delivery is
retried, then each authorised designated recipient gets at most one in-app notice per transition with an
authenticated link. An unavailable notice channel does not rerun the academic write.

### AC-010: C9 entitlement: lapsed Core keeps history and blocks writes

Covers: FR-005, FR-008, FR-011, FR-012, BR-004

Given a lapsed Core and either absent or lapsed finance, when a new mutation is attempted or a queued write
rechecks entitlement, then the request or worker refuses the write. Previously authorised history and locked
export remain readable while Core is read-only. Core off uses the existing inactive guard. An active Core with
lapsed finance and known historical liabilities uses read-only readiness, with 0013's leaver rules.

### AC-011: C10 weak network: reconstruct status after interruption

Covers: FR-004, FR-007, FR-012, NFR-002, NFR-004, UX-003

Given an operator who loses the response and a worker that crashes during staging or before lock commit, when
the user reloads or the lease expires, then the same job and last saved view can be recovered. No intermediate
year state is visible; a safe retry reuses or rejects the existing job according to the committed result.

### AC-012: C11 reports and export: prove semesters and scope

Covers: FR-009, FR-012, BR-001, BR-003, BR-006, NFR-003, UX-002

Given an approved school file and a separate madrasah, when their operators generate worksheets, then school
rows preserve scope, actual semester dates, leading zeros and rombel references, and madrasah evidence uses
its own namespace. Formula-like text remains text, temporary links expire, and the files omit financial or
civil identity fields and school decision reasons. No row asserts that a programme accepted it.

### AC-013: C12 usability: review and recover on a small screen

Covers: FR-003, FR-004, FR-006, FR-010, FR-012, NFR-002, UX-001, UX-002, UX-003

Given a 360-pixel screen, keyboard and screen reader, when the operator edits a class or repeated-grade
decision and a conflict, outage or blocker occurs, then focus moves to the Indonesian explanation, persisted
work is recoverable, and the principal can see counts, dates and the earliest lock time.

### AC-014: C5 concurrency: rollback and live-state fence

Covers: FR-003, FR-004, FR-006, FR-007, FR-008, BR-002, BR-005, NFR-001

Given a review with a pupil moving class or a homeroom's assignment ending, when the principal tries the old
digest or rolls back before a lock is accepted, then stale confirmation fails or rollback returns to draft
without changing the source. Once the lock is accepted, a second rollback request fails. An interrupted lock
leaves no graduation or history mutation visible unless the transaction committed.

### AC-015: C2 validation: external service or cutoff unavailable

Covers: FR-009, FR-012, BR-006, NFR-003

Given R2 fails after lock, Dapodik has not synced and the programme cutoff is not published, when the operator
retries export or records a comparison, then the locked decisions remain canonical, no fabricated date or
acceptance is created, and a successful retry generates the same decision revision. A supplied programme
outcome without verified reference is rejected.

### AC-016: C5 concurrency: protect closed years through existing routes

Covers: FR-007, FR-008, FR-011, BR-005, NFR-001

Given a locked previous year and an open current year, when an operator, import, delayed event or stale client
attempts an ordinary write to the previous year's roster or calendar, then the write fails or is safely skipped
by the existing event handler, the historical rows stay intact, and an authorised current-year edit or old
invoice payment still follows its normal rules.

### AC-017: C6 money and limits: refuse unknown financial readiness

Covers: FR-004, FR-005, FR-007, FR-011, FR-012, BR-004, NFR-002, NFR-004

Given a year with savings history and an unavailable savings check or unverified fee source, when the
principal requests lock, then the administrative status stays open and the check records a blocker instead of
zero balances. When only a positive balance or pending debit warning remains, the principal may acknowledge
it and lock; the payout owner still enforces its own authorisation and debit protections.

## Stories

| Story    | Title                                                           | Delivers                                       | Depends on | Size |
| -------- | --------------------------------------------------------------- | ---------------------------------------------- | ---------- | ---- |
| ST-35.0  | Contract: operation stubs, permissions, schemas and event types | Contract                                       | —          | S    |
| ST-35.1  | Backend: scope, year reservation and calendar                   | AC-001, AC-002, AC-005                         | ST-35.0    | S    |
| ST-35.2  | Backend: track, cohort and decision rules                       | AC-003, AC-005                                 | ST-35.0    | M    |
| ST-35.3  | Backend: class capacity and homeroom proposals                  | AC-001, AC-003, AC-014                         | ST-35.0    | S    |
| ST-35.4  | Backend: preview jobs, stale checks and rollback                | AC-004, AC-006, AC-011, AC-014                 | ST-35.0    | M    |
| ST-35.5  | Backend: owner read checks for payout and arrears               | AC-007, AC-010, AC-017                         | ST-35.0    | S    |
| ST-35.6  | Backend: atomic lock, people status events and year write fence | AC-001, AC-004, AC-006, AC-007, AC-014, AC-016 | ST-35.0    | M    |
| ST-35.7  | Backend: protected export, comparison evidence and notices      | AC-008, AC-009, AC-012, AC-015                 | ST-35.0    | M    |
| ST-35.8  | Web: configure, place and review                                | AC-001, AC-003, AC-004, AC-013                 | ST-35.0    | M    |
| ST-35.9  | Web: lock confirmation, progress and comparison worksheet       | AC-006, AC-010, AC-011, AC-012, AC-013, AC-015 | ST-35.0    | S    |
| ST-35.10 | Release rehearsal: parallel units and 1,000 learners            | AC-005, AC-006, AC-007, AC-011, AC-017         | ST-35.0    | S    |

## Rollout

Ship with `roster.year_rollover` off and permission seeds installed. Exercise verified synthetic TK, MI and MTs
cohorts and the four-year vocational and local track examples. Rehearse with a 1,000-learner representative
cohort and peak collections running. Verify lock contention, source protection, payout convergence, fee arrears,
reconciliation export, delayed notifications and cross-unit independence before enabling one unit at a time.
Leave the shared year-write guard in force for historical rows. With flag off, hide new actions and refuse new
preview and lock jobs; keep protected history and completed export available under entitlement. Drain or safely
fail a precommit job, and finish domain event delivery for any committed lock. Only the provisional review can
be rolled back through this feature.

## Open Questions

- [BLOCKING] Who signs the local school calendar, promotion/retention decisions and each unit's track map, and
  can the authority provide verified terminal stages and decision references for any four-year or Pontren track
  included in the first rollout? Blocks live lock for any uncovered unit or track. Decides: each unit's principal and foundation. By: before that unit's first live lock (July 2027). Meanwhile ST-35.0 models tracks and decisions as unit data.
- [BLOCKING] Who signs the 0019 and 0029 readiness evidence for each unit with finance history before first
  lock, including graduate routing during finance lapse and verification of historic fee arrears? Blocks lock
  for a unit whose liabilities cannot be verified. Decides: each unit's treasurer and principal. By: before that unit's first live lock. Meanwhile the finance checks block lock when they cannot verify.
- [NON-BLOCKING] Which Dapodik, e-Rapor, EMIS and RDM comparison columns and issuer references can operators
  verify for the first transition, and which official programme dates apply? Ship a documented manual worksheet
  and add more specific mappings when verified for the relevant release and cycle.

## Changes

- 5 December 2026 — Drafted separate unit rollover, preview and lock, payout/arrears handoff and official comparison evidence for EP-35.

- 6 December 2026: declared contracts requested by later specs (0004, 0005, 0006, 0007).

- 6 December 2026: declared contracts requested by later specs (0019, 0029).
- 2026-12-07: exit-export dataset `roster.year_rollovers` declared for 0021 (ADR 0020 Review fixes).
- 2026-12-07: graduation goes to the roster and 0013 path (ADR 0020 Leavers): 0013 freezes the account and pays through its withdrawal; 0029 only checks and cancels batch lines (ADR 0020 Review fixes). Same-person title unified; exit-export dataset declared.
- 2026-12-07: each BLOCKING question names who decides, by when, and what the contract story assumes meanwhile.
- 2026-12-07: Summary for approval added.

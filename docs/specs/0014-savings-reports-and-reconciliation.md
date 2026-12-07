# 0014. Savings reports and reconciliation

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.2.0 (student, class and unit reports, reconciliation), v0.2.x (foundation report, dormant accounts, weekly report, exports)
Epics: EP-16
Modules: finance (savings), document, apps/frontend/web
Depends on: 0001 (accounts, deposits, corrections), 0002 (jobs), 0004 (org, foundation scope), 0005 (roles), 0006 (entitlement), 0007 (people, roster), 0009 (audit), 0010 (settings), 0011 (ledger, nightly reconciliation), 0012 (custody, day close)
Integrates with: 0013 (deduction, withdrawal and purpose payment postings and weekly signals, v0.2.x), 0015 (weekly report notice), 0016 (opening balances), 0030 (timings)
Updated: 2026-12-07

## Summary for approval

- **Decides:** every savings figure a treasurer, principal or board member reads is computed from the ledger and
  equals it to the rupiah: student statements, class and unit reports, and a reconciliation summary that proves
  recorded savings are covered by the safe, banks and staff cash as of the latest locked day. Opening balances
  imported at go-live (0016) appear as their own movement. A weekly report of fraud signals per staff member goes to
  the principal only.
- **Leaves to later releases:** v0.2.0 ships statements, class and unit reports and the reconciliation summary;
  v0.2.x adds the foundation report, dormant accounts, the weekly report and Excel or PDF exports. Exit report history
  (0021) is v0.3.0; payouts in the totals arrive with 0029 (v0.5.0).
- **Assumed defaults a reviewer may strike:** OQ-1 read and export time budgets are measured first; OQ-2 the weekly
  report reads finance's own records, not the audit log; OQ-3 the board does not receive the weekly report; OQ-4
  dormancy after 180 days; OQ-5 the weekly report is ready from Monday 01:00; OQ-6 retention custodian for exported
  evidence. OQ-7 only records a later-release contract.
- **Risks:** export files are copies of children's data (15-minute links, 7-day deletion, every read audited); a board
  member must never learn of units outside their scope; reports run slow at 1,000 students until 0030 measures them.
- **Release split:** ST-16.0, 16.1, 16.2, 16.5 and 16.6 are v0.2.0; ST-16.3, 16.4, 16.7 to 16.11 are v0.2.x.

## Objective

The treasurer, principal and foundation board see balances and movements per student, class, unit and foundation,
prove that recorded savings are covered by cash and bank, and the principal gets a weekly report of the signals of
fraud named in 0001/R15. Every figure equals the ledger. Success: at the Pilot, the monthly reconciliation summary
shows zero unexplained difference (PRD success measure), and from v0.2.x every report exports to Excel and PDF.

## Evidence and assumptions

- Evidence: the principal wants reversals per staff member, late or disputed handovers and counted-vs-expected
  differences each week (0001/R15; ROADMAP ST-16.3).
- Evidence: the foundation board reads every unit and writes nothing (0002/R3; ADR 0006 read-only scope); a
  foundation-wide read is its own operation under `/foundation/...` with `X-Foundation-ID` (conventions).
- Evidence: a generated PDF is served by a GET when it renders in under 2 seconds, otherwise as a job; result URLs
  expire after 15 minutes (conventions).
- Assumption: the weekly report is computed from finance's own records (handovers, counts, corrections, cash
  differences, reversals, PIN failures, debit requests), each of which is written in the same transaction as its audit
  entry (0012/FR-027, 0013/FR-026), so the figures equal those of the audit log. If wrong: the report reads the audit
  log through a query function that spec 0009 would add.
- Assumption: a foundation summary has one row per unit (three at the Pilot), so its PDF and Excel render in under
  2 seconds and need no job. If wrong: a foundation export job needs a foundation-scoped job record.

## Non-Goals

- Movement history on the account screen: spec 0001 may use `listAccountStatement` of this spec instead of its own
  operation.
- Guardian-facing statements and passbooks: 0001 (passbook PDF) and 0025 (app).
- Consolidated foundation finance beyond savings: foundation modules (v0.8.0).
- Monthly client usage report: spec 0016 (EP-21).
- Report timing at 1,000 students under load: spec 0030 (EP-37) measures it; this spec only records the budgets.

## Requirements

Reports

- FR-001: When a user requests a student statement for a savings account and a period, the system shall return the opening balance, totals per movement kind (including an opening balance imported at go-live by 0016, as kind `opening_balance`), the closing balance, and the movement lines with a running balance, ordered by posting date, then journal time, then `id`.
- FR-002: When a user requests a class group report for a period, the system shall return one row per student enrolled in the class group during the period with opening, deposits, deductions, withdrawals, net corrections and closing, and the class totals on every page, ordered by student name, then `accountId`.
- FR-003: When a user requests the unit report for a period, the system shall return one row per class group with the same figures, and the unit totals on every page, ordered by grade level, class group name, then `classGroupId`.
- FR-004: (Release v0.2.x) When a foundation board member requests the foundation report with `X-Foundation-ID`, a period and common `asOfDate` (default period end), the system shall show one coverage row per permitted unit. For each unit show the latest lock on or before the requested date, the effective period and whether the requested coverage is complete, partial or unavailable. Sum only included amounts through each unit’s actual lock, and label mixed-date, incomplete or omitted-unit totals as partial. Return equivalent coverage in JSON, PDF and Excel. Never disclose the names, IDs, counts or balances of units outside the board member’s scope.

- FR-005: If a period starts after it ends, spans more than 366 days, or ends after today in Asia/Jakarta, then the system shall refuse it with `period-invalid`.
- FR-006: (Release v0.2.x) When a user lists dormant accounts, the system shall return active accounts with no movement for at least the given number of days (default from `finance.dormant_after_days`), with balance and last movement date, ordered by last movement date, then `accountId`.

Reconciliation

- FR-007: When a treasurer or principal requests the reconciliation summary for a date, the system shall report as of the latest locked business date on or before it: total student savings, purpose payables, suspense, safe balance and its count at that day close, each bank balance, cash held by staff in total, staff receivables in total, the difference between assets and liabilities, and the latest nightly reconciliation result of 0011.
- FR-008: If no business date on or before the requested date is locked, then the system shall refuse with `no-closed-day`.

Weekly report

- FR-009: (Release v0.2.x) When the nightly step `finance.weekly_report` of 0002's `reconcile` job runs on a Monday (00:30 Asia/Jakarta), the system shall generate for each unit with Savings active a report of the previous Monday to Sunday, listing per staff member: reversals requested (count and amount), deposit corrections (count, amount up, amount down), handovers disputed as holder and as counter, late handovers, handover and day close differences (shortages and surpluses, count and amount), PIN failures as desk staff, and declined or expired deductions as requester (was 0001/R15).
- FR-010: (Release v0.2.x) When a weekly report is generated, the system shall store it unchanged and publish `finance.weekly_report_ready`.
- FR-011: (Release v0.2.x) When the principal lists or opens weekly reports, the system shall return them newest first, and an opened report as JSON or `application/pdf`.

Export

- FR-012: (Release v0.2.x) When a user asks to export a unit-scoped report as `xlsx` or `pdf`, the system shall create an export job record, run it as a worker task, return `202` with the job, and when the job succeeds offer a result URL valid for 15 minutes.
- FR-013: (Release v0.2.x) If a user has 3 export jobs `queued` or `running`, then the system shall refuse a new one with `rate-limited`.
- FR-014: (Release v0.2.x) When the nightly step `finance.report_export_cleanup` of 0002's `reconcile` job finds a generated report copy seven days old or older, the system shall delete the copy and stop returning its download link. Source journals, locked closes, signed source evidence and classed privacy proof shall remain subject to 0009’s schedule and any hold. When a report copy becomes required evidence, preserve a restricted archive copy with an evidence reference before deleting the delivery copy.

- FR-015: When a homeroom teacher requests a student statement or class report, the system shall serve only students and class groups of their own class; any other is `404 not-found`.
- FR-016: When a report containing student names or balances is read or exported, the system shall record a sensitive-read audit entry with the report kind and parameters, without names.
- FR-017: If the unit's `finance` entitlement is off, then the system shall refuse every operation with `module-not-active`; if lapsed, reports and exports shall still be served (they are reads).

## Business Rules

- BR-001: Every report figure is computed from posted journals of 0011; a report total equals the sum of the ledger balances or postings it summarises, to the rupiah.
- BR-002: For every row and total: closing = opening + opening balances imported + deposits − deductions − withdrawals + net corrections, where opening balances imported are 0016's `finance.migration` journals, net corrections is the signed sum of deposit corrections (0001, including those requested from a disputed handover in 0012) and other reversals (0011), and from v0.5.0 − payouts (0029).
- BR-003: The foundation report and every foundation-scoped read never write and return only units the member may read; a unit outside the foundation or the member's memberships is absent, not an error.
- BR-004: A stored weekly report is never changed or deleted.
- BR-005: Staff cash in the reconciliation summary is a total for the unit, only for locked dates, so a treasurer cannot read one staff member's balance before a handover count (0012/BR-002).
- BR-006: Report responses and files carry student names only where the screen needs them, and never NISN, NIK, guardian contact details or the PIN.

## Quality Requirements

- NFR-001: Synchronous PDFs (weekly report, foundation report) render in at most 2 seconds at p95 (set by: conventions.md).
- NFR-002: Student statement, class, unit, dormant and reconciliation reads at p95 for a unit of 1,000 students and one year of movements: threshold: unset (OQ-1; set by spec 0030). Measurement: on staging with the Pilot's largest unit and one synthetic year, p95 of each read recorded in the release notes (ST-16.5); no pass or fail until the threshold is set.
- NFR-003: An export job for a unit report of one year finishes within: threshold: unset (OQ-1). Measurement: the same data, ten exports per format, the slowest recorded in the release notes (ST-16.10).
- NFR-004: The weekly report of the previous week is available by Monday 07:00 Asia/Jakarta (set by: this spec, so it is ready before the school day; the step starts at 00:30).
- NFR-005: Export result URLs expire 15 minutes after issue (set by: conventions.md) and files are deleted after 7 days (set by: this spec, to limit copies of children's data).
- NFR-006: The report and reconciliation screens work at 360 CSS pixels wide without horizontal page scroll (set by: ROADMAP case C12; width as in 0012/NFR-004).

## User Experience

- UX-001: Every report screen has a period picker defaulting to the current month and shows figures in rupiah format `Rp1.250.000`; from v0.2.x it also offers "Unduh Excel" and "Unduh PDF".
- UX-002: An export shows "Sedang disiapkan…" with progress, then "Unduh" while the link is valid, and "Tautan kedaluwarsa, minta lagi" after 15 minutes.
- UX-003: The reconciliation screen shows a green "Seimbang" when the difference is 0 and a red "Ada selisih Rp…" otherwise, with the date it is as of.
- UX-004: The weekly report lists staff with any non-zero signal first, sorted by the number of signals, and explains each column in plain Indonesian.

## Contract

Paths are relative to `/api/v1/finance`. Shared schemas (`Id`, `Date`, `Instant`, `Version`, `Rupiah`,
`SignedRupiah`, page shape) are those of [spec 0012](0012-cash-custody-and-daily-close.md#schemas). Period parameters
`from` and `to` are `format: date`, inclusive, defaulting to the first day of the current month and today.

### Operations (`finance`)

| Operation                  | Method and path                                    | Permission                       | Idempotency  | Success | Errors (codes)                                | Covers                         |
| -------------------------- | -------------------------------------------------- | -------------------------------- | ------------ | ------- | --------------------------------------------- | ------------------------------ |
| `getStudentStatement`      | `GET /savings/reports/accounts/{accountId}`        | `finance.report.read`            | —            | 200     | `period-invalid`                              | FR-001, FR-005, FR-015, FR-016 |
| `listAccountStatement`     | `GET /savings/reports/accounts/{accountId}/lines`  | `finance.report.read`            | —            | 200     | `period-invalid`                              | FR-001, FR-015                 |
| `listClassGroupReport`     | `GET /savings/reports/class-groups/{classGroupId}` | `finance.report.read`            | —            | 200     | `period-invalid`                              | FR-002, FR-005, FR-015         |
| `listUnitReport`           | `GET /savings/reports/unit`                        | `finance.report.read`            | —            | 200     | `period-invalid`                              | FR-003, FR-005                 |
| `listFoundationReport`     | `GET /foundation/savings/reports`                  | `finance.foundation_report.read` | —            | 200     | `period-invalid`                              | FR-004, FR-005, BR-003         |
| `listDormantAccounts`      | `GET /savings/reports/dormant-accounts`            | `finance.report.read`            | —            | 200     | —                                             | FR-006                         |
| `getReconciliationSummary` | `GET /savings/reports/reconciliation`              | `finance.reconciliation.read`    | —            | 200     | `no-closed-day`                               | FR-007, FR-008, BR-005         |
| `listWeeklyReports`        | `GET /savings/reports/weekly`                      | `finance.weekly_report.read`     | —            | 200     | —                                             | FR-011                         |
| `getWeeklyReport`          | `GET /savings/reports/weekly/{weeklyReportId}`     | `finance.weekly_report.read`     | —            | 200     | —                                             | FR-009, FR-011, NFR-001        |
| `createReportExport`       | `POST /savings/report-exports`                     | `finance.report.export`          | key (7 days) | 202     | `period-invalid`, `export-parameters-invalid` | FR-012, FR-013                 |
| `getFinanceJob`            | `GET /jobs/{jobId}`                                | `finance.report.export`          | —            | 200     | —                                             | FR-012, FR-014                 |

`listFoundationReport` and `getWeeklyReport` return JSON, `application/pdf`, or
`application/vnd.openxmlformats-officedocument.spreadsheetml.sheet` (foundation report only) by `Accept`.
`getFinanceJob` returns only jobs the caller created.

| Permission                       | operator | treasurer | teller | homeroom_teacher | principal | foundation_board |
| -------------------------------- | -------- | --------- | ------ | ---------------- | --------- | ---------------- |
| `finance.report.read`            | —        | yes       | —      | own class        | yes       | yes (read)       |
| `finance.foundation_report.read` | —        | —         | —      | —                | —         | yes              |
| `finance.report.export`          | —        | yes       | —      | —                | yes       | —                |
| `finance.reconciliation.read`    | —        | yes       | —      | —                | yes       | yes (read)       |
| `finance.weekly_report.read`     | —        | —         | —      | —                | yes       | —                |

The board exports only the foundation report (synchronously); its read-only scope cannot create a job record. A
homeroom teacher reads their class on screen and does not export. This table mirrors the 0005 matrix.

Query parameters (lists also take `limit`, `cursor`):

- `getStudentStatement`, `listAccountStatement`, `listClassGroupReport`, `listUnitReport`, `listFoundationReport`:
  `from`, `to`. The foundation report also accepts `asOfDate` within this period (default `to`).
- `listDormantAccounts`: `inactiveDays` (integer 30–730; default the setting), `classGroupId`.
- `getReconciliationSummary`: `date` (default today).
- `listWeeklyReports`: `weekStartFrom`, `weekStartTo`. Order: `weekStart` descending, then `id`.

### Schemas

```yaml
components:
  schemas:
    Period:
      type: object
      required: [from, to]
      properties:
        from: { $ref: "#/components/schemas/Date" }
        to: { $ref: "#/components/schemas/Date" }
    MovementTotals:
      type: object
      required:
        [
          openingBalance,
          depositAmount,
          deductionAmount,
          withdrawalAmount,
          correctionNetAmount,
          closingBalance,
        ]
      description: closing = opening + opening import + deposits − deductions − withdrawals + net corrections (BR-002).
      properties:
        openingBalance: { $ref: "#/components/schemas/Rupiah" }
        openingImportAmount:
          {
            $ref: "#/components/schemas/Rupiah",
            description: Opening balances imported at go-live (0016); absent when none.,
          }
        depositAmount: { $ref: "#/components/schemas/Rupiah" }
        deductionAmount: { $ref: "#/components/schemas/Rupiah" }
        withdrawalAmount: { $ref: "#/components/schemas/Rupiah" }
        correctionNetAmount: { $ref: "#/components/schemas/SignedRupiah" }
        payoutAmount:
          { $ref: "#/components/schemas/Rupiah", description: From v0.5.0 (0029); absent before. }
        closingBalance: { $ref: "#/components/schemas/Rupiah" }
    StudentStatement:
      type: object
      required: [accountId, studentId, studentName, period, totals]
      properties:
        accountId: { $ref: "#/components/schemas/Id" }
        studentId: { $ref: "#/components/schemas/Id" }
        studentName: { type: string, maxLength: 100 }
        classGroupId: { $ref: "#/components/schemas/Id" }
        period: { $ref: "#/components/schemas/Period" }
        totals: { $ref: "#/components/schemas/MovementTotals" }
    StatementLine:
      type: object
      required: [id, postingDate, kind, amount, balanceAfter, recordedBy, recordedAt]
      properties:
        id: { $ref: "#/components/schemas/Id", description: The posting's ID. }
        postingDate: { $ref: "#/components/schemas/Date" }
        kind:
          type: string
          enum:
            [opening_balance, deposit, deposit_correction, deduction, withdrawal, reversal, payout]
          description: Clients show an unknown kind as "lainnya".
        amount:
          { $ref: "#/components/schemas/SignedRupiah", description: Positive raises the balance. }
        balanceAfter: { $ref: "#/components/schemas/Rupiah" }
        purposeName: { type: string, maxLength: 60, description: Deductions only. }
        channel: { type: string, enum: [collective, teller], description: Deposits only (0001/R1). }
        recordedBy: { $ref: "#/components/schemas/Id" }
        recordedAt: { $ref: "#/components/schemas/Instant" }
    StudentReportRow:
      type: object
      required: [accountId, studentId, studentName, totals]
      properties:
        accountId: { $ref: "#/components/schemas/Id" }
        studentId: { $ref: "#/components/schemas/Id" }
        studentName: { type: string, maxLength: 100 }
        totals: { $ref: "#/components/schemas/MovementTotals" }
    ClassGroupReportPage:
      type: object
      required: [classGroupId, period, totals, items]
      properties:
        classGroupId: { $ref: "#/components/schemas/Id" }
        period: { $ref: "#/components/schemas/Period" }
        totals: { $ref: "#/components/schemas/MovementTotals" }
        items:
          { type: array, maxItems: 200, items: { $ref: "#/components/schemas/StudentReportRow" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    ClassGroupReportRow:
      type: object
      required: [classGroupId, classGroupName, accountCount, totals]
      properties:
        classGroupId: { $ref: "#/components/schemas/Id" }
        classGroupName: { type: string, maxLength: 60 }
        gradeLevelId: { $ref: "#/components/schemas/Id" }
        accountCount: { type: integer, format: int32, minimum: 0 }
        totals: { $ref: "#/components/schemas/MovementTotals" }
    UnitReportPage:
      type: object
      required: [period, accountCount, totals, items]
      properties:
        period: { $ref: "#/components/schemas/Period" }
        accountCount: { type: integer, format: int32, minimum: 0 }
        totals: { $ref: "#/components/schemas/MovementTotals" }
        items:
          {
            type: array,
            maxItems: 200,
            items: { $ref: "#/components/schemas/ClassGroupReportRow" },
          }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    UnitReportRow:
      type: object
      required: [unitId, unitName, coverage]
      properties:
        unitId: { $ref: "#/components/schemas/Id" }
        unitName: { type: string, maxLength: 120 }
        lockedThrough:
          { $ref: "#/components/schemas/Date", description: Absent when there is no locked day. }
        includedFrom: { $ref: "#/components/schemas/Date" }
        includedThrough: { $ref: "#/components/schemas/Date" }
        coverage: { type: string, enum: [complete, partial, unavailable] }
        coverageReason:
          {
            type: string,
            enum: [awaiting_close, no_locked_day, savings_unavailable, outside_period],
          }
        accountCount: { type: integer, format: int32, minimum: 0 }
        totals: { $ref: "#/components/schemas/MovementTotals" }
    FoundationReportPage:
      type: object
      required: [foundationId, period, asOfDate, coverage, omissions, items]
      properties:
        foundationId: { $ref: "#/components/schemas/Id" }
        period: { $ref: "#/components/schemas/Period" }
        asOfDate: { $ref: "#/components/schemas/Date" }
        coverage: { type: string, enum: [complete, partial, unavailable] }
        omissions: { type: string, enum: [scope_limited, none] }
        totals: { $ref: "#/components/schemas/MovementTotals" }
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/UnitReportRow" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    DormantAccount:
      type: object
      required: [accountId, studentId, studentName, balance, inactiveDays]
      properties:
        accountId: { $ref: "#/components/schemas/Id" }
        studentId: { $ref: "#/components/schemas/Id" }
        studentName: { type: string, maxLength: 100 }
        classGroupId: { $ref: "#/components/schemas/Id" }
        balance: { $ref: "#/components/schemas/Rupiah" }
        lastMovementDate: { $ref: "#/components/schemas/Date", description: Absent if never moved. }
        inactiveDays: { type: integer, format: int32, minimum: 0 }
    BankBalance:
      type: object
      required: [custodyAccountId, label, balance]
      properties:
        custodyAccountId: { $ref: "#/components/schemas/Id" }
        label: { type: string, maxLength: 60 }
        balance: { $ref: "#/components/schemas/Rupiah" }
    ReconciliationSummary:
      type: object
      required:
        - asOfDate
        - studentSavingsTotal
        - purposePayableTotal
        - suspenseTotal
        - safeBalance
        - safeCountedAmount
        - bankBalances
        - staffCashTotal
        - staffReceivableTotal
        - differenceAmount
        - nightlyCheck
      properties:
        asOfDate:
          {
            $ref: "#/components/schemas/Date",
            description: Latest locked business date on or before date.,
          }
        studentSavingsTotal: { $ref: "#/components/schemas/Rupiah" }
        purposePayableTotal: { $ref: "#/components/schemas/Rupiah" }
        suspenseTotal: { $ref: "#/components/schemas/Rupiah" }
        safeBalance: { $ref: "#/components/schemas/Rupiah" }
        safeCountedAmount:
          { $ref: "#/components/schemas/Rupiah", description: Counted at that day close. }
        bankBalances:
          { type: array, maxItems: 20, items: { $ref: "#/components/schemas/BankBalance" } }
        staffCashTotal: { $ref: "#/components/schemas/Rupiah" }
        staffReceivableTotal: { $ref: "#/components/schemas/Rupiah" }
        differenceAmount:
          $ref: "#/components/schemas/SignedRupiah"
          description: (safe + banks + staff cash + staff receivables) − (savings + payables + suspense).
        nightlyCheck:
          type: object
          required: [status]
          properties:
            status: { type: string, enum: [passed, differences_found, not_run] }
            ranAt: { $ref: "#/components/schemas/Instant" }
            differenceCount: { type: integer, format: int32, minimum: 0 }
    StaffSignals:
      type: object
      required: [staffId, staffName]
      description: Every count is an int32 at least 0 and every amount a Rupiah; absent means 0.
      properties:
        staffId: { $ref: "#/components/schemas/Id" }
        staffName: { type: string, maxLength: 100 }
        reversalCount: { type: integer, format: int32, minimum: 0 }
        reversalAmount: { $ref: "#/components/schemas/Rupiah" }
        correctionCount: { type: integer, format: int32, minimum: 0 }
        correctionUpAmount: { $ref: "#/components/schemas/Rupiah" }
        correctionDownAmount: { $ref: "#/components/schemas/Rupiah" }
        disputedAsHolderCount: { type: integer, format: int32, minimum: 0 }
        disputedAsCounterCount: { type: integer, format: int32, minimum: 0 }
        lateHandoverCount: { type: integer, format: int32, minimum: 0 }
        shortageCount: { type: integer, format: int32, minimum: 0 }
        shortageAmount: { $ref: "#/components/schemas/Rupiah" }
        surplusCount: { type: integer, format: int32, minimum: 0 }
        surplusAmount: { $ref: "#/components/schemas/Rupiah" }
        pinFailureCount: { type: integer, format: int32, minimum: 0 }
        declinedOrExpiredDeductionCount: { type: integer, format: int32, minimum: 0 }
    WeeklyReport:
      type: object
      required: [id, weekStart, weekEnd, generatedAt, staff]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        weekStart: { $ref: "#/components/schemas/Date", description: A Monday. }
        weekEnd: { $ref: "#/components/schemas/Date", description: The Sunday after. }
        generatedAt: { $ref: "#/components/schemas/Instant" }
        staff: { type: array, maxItems: 500, items: { $ref: "#/components/schemas/StaffSignals" } }
    WeeklyReportSummary:
      type: object
      required: [id, weekStart, weekEnd, generatedAt, staffWithSignals]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        weekStart: { $ref: "#/components/schemas/Date" }
        weekEnd: { $ref: "#/components/schemas/Date" }
        generatedAt: { $ref: "#/components/schemas/Instant" }
        staffWithSignals: { type: integer, format: int32, minimum: 0 }
    CreateReportExportRequest:
      type: object
      required: [report, format]
      additionalProperties: false
      description: Required parameters per report are listed under Behaviour; others are refused.
      properties:
        report:
          type: string
          enum: [student_statement, class_group, unit, dormant_accounts, reconciliation, weekly]
        format: { type: string, enum: [xlsx, pdf] }
        accountId: { $ref: "#/components/schemas/Id" }
        classGroupId: { $ref: "#/components/schemas/Id" }
        weeklyReportId: { $ref: "#/components/schemas/Id" }
        from: { $ref: "#/components/schemas/Date" }
        to: { $ref: "#/components/schemas/Date" }
        date: { $ref: "#/components/schemas/Date" }
        inactiveDays: { type: integer, format: int32, minimum: 30, maximum: 730 }
    Job:
      type: object
      required: [id, status, progress, createdAt]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        status: { type: string, enum: [queued, running, succeeded, failed] }
        progress: { type: integer, format: int32, minimum: 0, maximum: 100, description: Percent. }
        resultUrl:
          {
            type: string,
            format: uri,
            maxLength: 2048,
            description: When succeeded; valid 15 minutes.,
          }
        resultExpiresAt: { $ref: "#/components/schemas/Instant" }
        errorCode: { type: string, maxLength: 60, description: When failed; a problem code. }
        createdAt: { $ref: "#/components/schemas/Instant" }
        finishedAt: { $ref: "#/components/schemas/Instant" }
```

Pages: `StatementLinePage`, `DormantAccountPage`, `WeeklyReportSummaryPage` in 0012's page shape; the report pages
above add their totals. `getStudentStatement` returns `StudentStatement`; `getWeeklyReport` returns `WeeklyReport`.
Each `GET /jobs/{jobId}` call issues a fresh 15-minute `resultUrl`.

### Errors

| Code                        | Status | Title (shown to users)            | When                                                                    |
| --------------------------- | ------ | --------------------------------- | ----------------------------------------------------------------------- |
| `period-invalid`            | 422    | Periode laporan tidak valid       | FR-005                                                                  |
| `no-closed-day`             | 409    | Belum ada kas harian yang ditutup | FR-008                                                                  |
| `export-parameters-invalid` | 422    | Pilihan laporan belum lengkap     | A parameter required by the report is missing, or one is not used by it |

`rate-limited` (shared) is returned by FR-013 with `Retry-After: 30`.

### Events

| Event                         | Published when                     | Payload               | Consumers                                        |
| ----------------------------- | ---------------------------------- | --------------------- | ------------------------------------------------ |
| `finance.weekly_report_ready` | A weekly report is stored (FR-010) | `WeeklyReportReadyV1` | notify (0015): email and in-app to the principal |

```yaml
components:
  schemas:
    WeeklyReportReadyV1:
      required: [schema_version, unit_id, weekly_report_id, week_start, staff_with_signals]
      properties:
        schema_version: { type: integer, enum: [1] }
        unit_id: { $ref: "#/components/schemas/Id" }
        weekly_report_id: { $ref: "#/components/schemas/Id" }
        week_start: { $ref: "#/components/schemas/Date" }
        staff_with_signals: { type: integer, format: int32, minimum: 0 }
```

Reports read the ledger and finance tables directly within the finance module.

### Module contracts

No new function in `finance/contract.go`. Consumed:

| Contract       | Function                                                                                                          | Used for                                |
| -------------- | ----------------------------------------------------------------------------------------------------------------- | --------------------------------------- |
| access (0005)  | `Can(ctx, permission, target)`, `ClassGroupsOf(ctx, StaffID)`                                                     | Permissions, homeroom relation (FR-015) |
| org (0004)     | `UnitsOfFoundation(ctx, FoundationID)`, `Unit(ctx, UnitID)`, `Letterhead(ctx, UnitID)`                            | FR-004, PDF headers                     |
| people (0007)  | `Student(ctx, StudentID)`; `StudentsByIDs(ctx, []StudentID) ([]StudentInfo, error)` and `Staff(ctx, StaffID, on)` | Names in rows without one call per row  |
| roster (0007)  | `StudentsIn(ctx, ClassGroupID, date)`, `ClassGroupOf(ctx, StudentID, date)`                                       | FR-002, FR-006                          |
| audit (0009)   | `RecordRead(ctx, audit.Read)`                                                                                     | FR-016                                  |
| entitlement    | `Check(ctx, "finance", write)`                                                                                    | FR-017                                  |
| setting (0010) | `Policy(ctx, "finance.dormant_after_days", on, &out)`                                                             | FR-006                                  |
| document       | `RenderPDF(ctx, "finance/report_…", data)`; the Excel writer that spec 0008 adopts for exports                    | FR-004, FR-011, FR-012                  |
| ledger (0011)  | `Balance(ctx, AccountID, on)`; journal and posting tables; latest nightly reconciliation result                   | BR-001, FR-007                          |

Read `finance.dormant_after_days` into `int32` using the [0010 policy registry](0010-settings-and-numbering.md#policy-registry-pilot).

### Later-release module contracts

Each declaration applies starting with the indicated release and remains subject to that release’s activation and scope checks.

#### Release v0.3.0, for 0021

**Exit financial report history.** Register approved savings reports and reconciliation evidence as `export.Source` datasets under 0008's exit snapshot. Register `ExitDisposition.Apply` for eligible copies with verified retention and hold evidence. The report source uses the unchanged 0011 ledger reads and keeps the same immutable history boundary as 0012's cutoff.

## Data

Schema `finance`; tables follow 0012's rules (tenant `unit_id` default, `ENABLE` and `FORCE` row-level security,
tenancy policy, grant to `cendekia_app`, isolation test).

- `weekly_report` (SELECT, INSERT; refuse-change trigger): `id uuid PK`; `unit_id`; `week_start date NOT NULL CHECK (extract(isodow FROM week_start) = 1)`; `generated_at timestamptz NOT NULL DEFAULT now()`; `data jsonb NOT NULL` (the `WeeklyReport.staff` array without names; names are joined at read); `UNIQUE (unit_id, week_start)`.
- `report_export` (SELECT, INSERT, UPDATE; current-unit policy only, like `idempotency`): `id uuid PK`; `unit_id`; `requested_by uuid NOT NULL`; `report text NOT NULL`; `format text CHECK (format IN ('xlsx','pdf'))`; `parameters jsonb NOT NULL`; `status text CHECK (status IN ('queued','running','succeeded','failed'))`; `progress int NOT NULL DEFAULT 0 CHECK (progress BETWEEN 0 AND 100)`; `object_key text`; `error_code text`; `created_at timestamptz NOT NULL DEFAULT now()`; `finished_at timestamptz`; `deleted_at timestamptz`; `version int NOT NULL DEFAULT 1`. Index `(unit_id, requested_by, status)`.

Reports use `ledger_posting.posted_on` and the ledger’s `(account_id, posted_on DESC, created_at DESC, id DESC)` index in 0011. They also use the indexes declared in 0012 and 0013. No backfill: reports
compute from history.

Foundation coverage. Use a fixed common requested day and a consistent read snapshot across the unit pages. The
included dates for each readable unit run from the requested start through its latest locked day within the period.
A unit with open days before the requested cutoff is partial. A readable unit with no qualifying lock or unavailable
savings data is still listed with a reason and no totals. Use `scope_limited` for any scope that cannot affirm
foundation-wide visibility, without revealing whether further units exist or how many. Omit the grand total when no readable unit contributes data. Sum included unit rows across
the complete result, not merely the page. The screen and exported formats label all incomplete coverage plainly,
show requested and per-unit dates, and identify the total as a report total distinct from a consolidated custody
reconciliation. Use FR-007 for the unit reconciliation figures. Include coverage in the cursor bindings.

## Behaviour

### Report rules

- Opening balance is the account balance at the end of the day before `from`; movements count by posting date.
- A student who changed class during the period appears in each class group's report for the movements posted while
  enrolled there (roster `ClassGroupOf` on each posting date); the unit totals count each movement once.
- Foundation totals sum the unit rows; each unit's figures come from that unit's rows read under the foundation scope.

### Export parameters

| `report`            | Required                     | Format    |
| ------------------- | ---------------------------- | --------- |
| `student_statement` | `accountId`, `from`, `to`    | xlsx, pdf |
| `class_group`       | `classGroupId`, `from`, `to` | xlsx, pdf |
| `unit`              | `from`, `to`                 | xlsx, pdf |
| `dormant_accounts`  | `inactiveDays` (optional)    | xlsx, pdf |
| `reconciliation`    | `date`                       | xlsx, pdf |
| `weekly`            | `weeklyReportId` (principal) | xlsx, pdf |

The caller must hold the read permission and relation of the report it exports. Files are written to the unit's
storage prefix; the Excel file has one sheet per table with rupiah as integers in a number format.

### Jobs (Asia/Jakarta)

| Work                            | Runs as                                                     | Does                                                                              |
| ------------------------------- | ----------------------------------------------------------- | --------------------------------------------------------------------------------- |
| `finance.weekly_report`         | Nightly step of 0002's `reconcile` job, Mondays only, 00:30 | FR-009, FR-010 for every unit with Savings active; skips a unit whose week exists |
| `finance.report_export`         | Worker task, on demand                                      | FR-012; retries a failure twice, then `failed` with `errorCode`                   |
| `finance.report_export_cleanup` | Nightly step of 0002's `reconcile` job, 00:30               | FR-014: deletes delivery copies older than 7 days and sets `deleted_at`           |

Steps register with `job.NightlyStep`; 0002 runs exactly three scheduler jobs, and this spec adds none.

### Weekly signals

| Signal                          | Source                                                                                                   |
| ------------------------------- | -------------------------------------------------------------------------------------------------------- |
| Reversals                       | Reversal journals of 0011 dated in the week, by requesting staff member                                  |
| Corrections                     | `deposit_correction` rows (0001) approved in the week, by `requested_by`                                 |
| Disputed as holder / as counter | `handover_count` rows that differed from expected (0012), by holder / by `counted_by`                    |
| Late handovers                  | `day_close_custody` rows (0012) of day closes locked in the week, by holder                              |
| Shortages, surpluses            | `cash_difference` rows (0012), by holder (shortage) or by source creator (surplus)                       |
| PIN failures                    | `pin_failure` rows (0013), by `desk_staff_id`                                                            |
| Declined or expired deductions  | `debit_request` rows of kind deduction decided in the week (0013), by `requested_by`; 0 until 0013 ships |

## Threat model

Assets: children's names and balances in reports and files; the integrity of the weekly report.

Actors: treasurer, principal, homeroom teacher, foundation board; an outsider holding a leaked result URL.

| Abuse case                                                     | Control                                                                           |
| -------------------------------------------------------------- | --------------------------------------------------------------------------------- |
| Homeroom teacher reads another class's balances                | Relation check; `404` (FR-015)                                                    |
| Board member reads a unit outside their foundation             | Foundation scope returns only readable units (BR-003)                             |
| Board member writes through a report operation                 | Foundation reads never write; the read-only scope cannot write (BR-003, ADR 0006) |
| Treasurer infers a staff member's cash before a handover count | Staff cash only as a total for locked dates (BR-005)                              |
| Weekly report edited to hide a staff member                    | Stored once, append-only (BR-004); generated by the system, not by staff          |
| Leaked export link                                             | 15-minute presigned URL, caller-only job, file deleted after 7 days (NFR-005)     |
| Mass download of children's data                               | 3 concurrent jobs per user; every read and export logged (FR-013, FR-016)         |
| National identifiers or contact details in files               | Not in any report schema (BR-006)                                                 |

## Acceptance Criteria

### AC-001: C11 reports: student statement equals the ledger

Covers: FR-001, BR-001, BR-002
Given an account with opening Rp50.000, deposits Rp30.000, a deduction Rp25.000, a withdrawal Rp10.000 (the last two
posted to the ledger directly by the test, with sources `finance.deduction` and `finance.withdrawal`) and a downward
correction Rp5.000 in January 2027, when the treasurer requests the statement for January, then totals are opening
50000, deposits 30000, deductions 25000, withdrawals 10000, net corrections −5000, closing 40000, the closing equals the
ledger balance on 31 January, and the lines' running balances end at 40000.

### AC-002: C11 reports: class report totals on every page

Covers: FR-002
Given class 7A with 32 students, when the treasurer requests the class report with `limit=20`, then two pages return
in name order, each with the same class totals, and the totals equal the sum of the 32 rows.

### AC-003: C11 reports: unit report

Covers: FR-003, BR-001
Given a unit with 12 class groups, when the principal requests the unit report, then 12 rows return in grade order and
the unit closing total equals the sum of all student savings balances in the ledger at `to`.

### AC-004: C4 tenancy: foundation board reads its units only

Covers: FR-004, BR-003
Given a board member of foundation F with units A, B, C and foundation G with unit D, when they request the foundation
report with `X-Foundation-ID` of F, then rows for A, B and C return and D is absent; with `X-Foundation-ID` of G, the
response is `403 no-membership`.

### AC-005: C11 reports: foundation report as PDF and Excel

Covers: FR-004, NFR-001
Given foundation F, when the board member requests the report with `Accept: application/pdf`, then a PDF returns within
2 seconds at p95 over 50 runs; with the Excel media type, then a workbook with one row per unit and integer rupiah
cells returns.

### AC-006: C3 permission: board cannot write and principal cannot read the foundation report

Covers: BR-003, FR-004
Given a board member, when they call `createReportExport`, then the response is `403 forbidden`; given a principal,
when they call `listFoundationReport`, then `403 forbidden`.

### AC-007: C2 validation: period checks

Covers: FR-005
Given any report, when `from` is after `to`, the period exceeds 366 days, or `to` is tomorrow, then the response is
`422 period-invalid` naming the parameter.

### AC-008: C11 reports: dormant accounts

Covers: FR-006
Given `finance.dormant_after_days` 180 and three active accounts last moved 200, 100 and never, when the treasurer lists
dormant accounts, then the 200-day and never-moved accounts return with balance and last movement date; with
`inactiveDays=90`, all three return; with `inactiveDays=10`, the response is `422 validation-failed`.

### AC-009: C6 money: reconciliation balances

Covers: FR-007
Given a locked day with savings Rp5.000.000, payables Rp300.000, suspense Rp5.000, safe Rp1.200.000 counted
Rp1.200.000, bank Rp3.900.000, staff cash Rp195.000 and staff receivables Rp10.000, when the treasurer requests the
summary, then `differenceAmount` is 0, every figure equals its ledger balance, and the screen shows "Seimbang".

### AC-010: C6 money: reconciliation as of the latest locked day only

Covers: FR-008, BR-005
Given today is not locked and yesterday is, when the treasurer requests today, then `asOfDate` is yesterday and staff
cash is a single total; given no locked day exists, then `409 no-closed-day`.

### AC-011: C1 happy path: weekly report generated and announced

Covers: FR-009, FR-010, NFR-004
Given a week with 2 reversals by staff X, 1 correction and 1 disputed handover by teacher T, a late handover by T, and
3 PIN failures at teller TL, when the Monday 00:30 nightly step runs, then by 07:00 one report exists with those counts on X, T
and TL, and `finance.weekly_report_ready` is in the outbox.

### AC-012: C8 notice: principal is told

Covers: FR-010
Given `finance.weekly_report_ready`, when notify (0015) consumes it, then the principal of the unit gets one email and
one in-app notice, and a redelivered event sends nothing more.

### AC-013: C3 permission: only the principal reads weekly reports

Covers: FR-011
Given a stored report, when the principal opens it as `application/pdf`, then the PDF returns; when the treasurer
lists weekly reports, then `403 forbidden` and the menu hides them.

### AC-014: C7 audit: weekly report is immutable

Covers: BR-004
Given a stored weekly report, when the application role runs `UPDATE` or `DELETE` on it, then the database refuses it;
when the step reruns for the same week, then no second row is created.

### AC-015: C11 reports: export job end to end

Covers: FR-012, NFR-005
Given the treasurer, when they export the unit report for January as `xlsx`, then the response is `202` with a job;
polling shows `running` then `succeeded` with a `resultUrl` that downloads the file and returns `403` from storage
after 15 minutes.

### AC-016: C2 validation: export parameters

Covers: FR-012
Given `report: class_group` without `classGroupId`, when exported, then `422 export-parameters-invalid`; given a
homeroom teacher exporting another class, then `404 not-found`.

### AC-017: C5 concurrency: export limit and replay

Covers: FR-013
Given the treasurer has 3 running exports, when they request a fourth, then `429 rate-limited` with `Retry-After: 30`;
when they repeat a request with the same `Idempotency-Key`, then the same job returns with `Idempotent-Replayed: true`.

### AC-018: C7 audit: exported files are deleted after 7 days

Covers: FR-014
Given a file created 8 days ago, when the nightly cleanup step runs, then the object is gone from storage and the job record has
`deleted_at`, its source and any held archive copy remain, and a later `getFinanceJob` has no `resultUrl`.

### AC-019: C3 permission: homeroom teacher reads only their class

Covers: FR-015
Given homeroom teacher T of 7A, when T requests the 7A report, then it returns; when T requests the 7B report or a 7B
student's statement, then `404 not-found`.

### AC-020: C7 audit: report reads are logged without names

Covers: FR-016, BR-006
Given a class report read (and, from v0.2.x, an export), when it completes, then it has one sensitive-read audit entry with the
report kind and parameters and no student name; no report schema or file contains NISN, NIK, guardian contact data or
a PIN.

### AC-021: C9 entitlement: lapsed module still reports

Covers: FR-017
Given `finance` lapsed, when the treasurer requests the unit report (and, from v0.2.x, an export), then it succeeds; given `finance`
off, then `403 module-not-active` and the reports menu is hidden.

### AC-022: C11 reports: a class change splits movements

Covers: FR-002, BR-001
Given student S moved from 7A to 7B on 15 January, when January reports are requested, then S's movements before
15 January appear in 7A's row and later ones in 7B's, and the unit totals count each movement once.

### AC-023: C12 usability: report screens

Covers: NFR-006
Screen behaviour: UX-001, UX-003
Given a 360 × 640 viewport and the Pilot's largest unit with synthetic data for one year, when the report and
reconciliation screens render, then nothing scrolls horizontally, tables scroll inside their own container with
headers read by a screen reader, and figures show as `Rp1.250.000`.

### AC-024: C11 reports: mixed closing dates and omitted units are visible

Covers: FR-004, FR-007
Given one readable unit locked through the requested date, another locked earlier, and a third with no lock, when the board exports any of the three formats, then each permitted unit’s coverage is labelled with actual dates or reason. The partial total includes only attributable locked coverage and the unavailable row shows no money. An unreadable unit reveals neither identity nor figures, and the report remains marked scope-limited.

### AC-025: C11 reports: opening balance imported at go-live

Covers: FR-001, BR-002
Given an account whose opening balance Rp120.000 was imported by 0016 on 6 January 2027 and a deposit Rp10.000 on
7 January, when the treasurer requests the January statement, then the first line has kind `opening_balance` and
amount 120000, `openingImportAmount` is 120000, opening is 0, closing is 130000 and equals the ledger balance; the
unit report's totals include the same 120000.

## Stories

| Story    | Title                                                                                                | Delivers                                                               | Depends on                          | Release | Size |
| -------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------- | ----------------------------------- | ------- | ---- |
| ST-16.0  | Contract: report, reconciliation, weekly report and export operations (501 stubs, generated clients) | Contract                                                               | 0012 ST-14.0                        | v0.2.0  | S    |
| ST-16.1  | Backend: student, class and unit reports, read audit and entitlement                                 | AC-001, AC-002, AC-003, AC-007, AC-019, AC-020, AC-021, AC-022, AC-025 | ST-16.0, 0011 ST-11.5               | v0.2.0  | L    |
| ST-16.2  | Backend: reconciliation summary                                                                      | AC-009, AC-010                                                         | ST-16.0, 0012 ST-14.3               | v0.2.0  | M    |
| ST-16.3  | Backend: weekly report nightly step                                                                  | AC-011–AC-014                                                          | ST-16.0, 0012 ST-14.1, 0013 ST-15.3 | v0.2.x  | M    |
| ST-16.4  | Backend: export worker task, cleanup step, export audit and entitlement                              | AC-015–AC-018, AC-020, AC-021                                          | ST-16.1                             | v0.2.x  | M    |
| ST-16.5  | Web: report screens with period picker; read timings on staging                                      | AC-002, AC-023, UX-001, NFR-002 measurement                            | ST-16.0                             | v0.2.0  | L    |
| ST-16.6  | Web: reconciliation screen                                                                           | AC-009, UX-003                                                         | ST-16.0                             | v0.2.0  | M    |
| ST-16.7  | Web: foundation board report                                                                         | AC-004, AC-005, AC-024                                                 | ST-16.0, ST-16.8                    | v0.2.x  | S    |
| ST-16.8  | Backend: foundation report                                                                           | AC-004, AC-005, AC-006, AC-024                                         | ST-16.1                             | v0.2.x  | M    |
| ST-16.9  | Backend: dormant accounts                                                                            | AC-008                                                                 | ST-16.1                             | v0.2.x  | S    |
| ST-16.10 | Web: exports with progress and expiry; export timings on staging                                     | AC-015, UX-002, NFR-003 measurement                                    | ST-16.5                             | v0.2.x  | M    |
| ST-16.11 | Web: dormant accounts and weekly report screens                                                      | AC-008, AC-013, UX-004                                                 | ST-16.6                             | v0.2.x  | M    |

## Rollout

- Flag `finance.savings_reports`; entitlement `finance` (reads stay available when lapsed).
- The weekly step starts the Monday after the first unit's go-live in v0.2.x; the first report covers the first full
  week after that release.
- Development → staging (synthetic year of data for timings) → production. Roll back: flag off; stored reports remain.

## Open Questions

- OQ-1: [NON-BLOCKING] Report and export time budgets (NFR-002, NFR-003). Default assumed: measured on staging now
  (ST-16.5, ST-16.10), set by spec 0030 before v0.5.0.
- OQ-2: [NON-BLOCKING] Does the principal want the weekly report built literally from the audit log? Default assumed:
  from finance records written in the same transaction as each audit entry (same figures).
- OQ-3: [NON-BLOCKING] Should the foundation board also receive the weekly report? Default assumed: no; principal only
  (0001/R15).
- OQ-4: [NON-BLOCKING] Dormancy threshold at the Pilot. Default assumed: 180 days.
- OQ-5: [NON-BLOCKING] Is a weekly report ready from about 01:00 on Monday early enough? Default assumed: yes.
- OQ-6: [NON-BLOCKING] Confirm the retention trigger and authorised custodian for signed close proof and exported
  evidence under 0009. A future foundation finance release owns a consolidated statutory custody statement.
- OQ-7: [NON-BLOCKING] Release v0.3.0, for 0021. The exit financial report history contracts are built with spec 0021.

## Changes

- 2026-12-05: first draft from 0001/R15, 0001/R16 and ROADMAP EP-16.

- 5 December 2026: aligned with specs 0005, 0007, 0010, 0013 and 0015 (permissions, people lookup, dormant policy and weekly report event).

- 5 December 2026: closed real-world gaps from external-systems (common as-of date, unit lock coverage and separation of delivery copies from durable proof).

- 5 December 2026: declared full data layouts (ledger posting date and report index alignment).

- 6 December 2026: declared contracts requested by later specs (0021).

- 2026-12-07: [ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Corrections: net corrections come from 0001's deposit corrections, including those requested from a disputed handover; the weekly signal reads `deposit_correction` by requester (BR-002, Weekly signals).
- 2026-12-07: ADR 0020 Opening balances: opening balances imported by 0016 shown as kind `opening_balance` and `openingImportAmount` (FR-001, BR-002, AC-025).
- 2026-12-07: permission grants match 0005: no export for the homeroom teacher or the board.
- 2026-12-07: no scheduler jobs of its own: the weekly report and export cleanup are nightly steps of 0002's `reconcile` job, and the export runs as a worker task (FR-009, FR-012, FR-014).
- 2026-12-07: the measurement in AC-023 moved into NFR-002 and NFR-003; AC-023 now covers the new NFR-006.
- 2026-12-07: release split: reports and reconciliation in v0.2.0; foundation report, dormant accounts, weekly report and exports in v0.2.x (new stories ST-16.8 to ST-16.11); 0013 moves to Integrates with; Summary for approval and numbered open questions added.
- 2026-12-07: the steps are named `finance.weekly_report` and `finance.report_export_cleanup`, the one naming form of 0002's step table.

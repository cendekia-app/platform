# 0011. Ledger engine

Status: Approved by Fariz, 2026-12-19
Owner: Fariz
Lane: 3
Release: v0.2.0
Epics: EP-11
Modules: engines/ledger (Go package), finance (tables, reconciliation status operations), cmd/job (`reconcile`)
Depends on: 0002 (jobs, alerting), 0004 (units), 0005 (permissions), 0006 (entitlement), 0009 (audit), 0010 (none directly; callers use its numbering)
Updated: 2026-12-15

## Objective

Every rupiah that Cendekia records for a school moves through one engine, `engines/ledger`, that only accepts balanced
double-entry journals in integer rupiah, never changes or deletes what it wrote, refuses to drive a protected balance
below zero, and fixes mistakes only with reversing journals that carry a reason and the principal's approval. A nightly
job proves for every unit that each balance equals the sum of its postings and each journal balances, and alerts
Cendekia support when it does not. Success: during the Pilot's two months of daily use, every nightly reconciliation of
every unit reports zero differences (ROADMAP v0.2.x "reconciliation shows zero unexplained differences"), and no
code path outside the engine writes a ledger row.

## Evidence and assumptions

- Evidence: [ADR 0007](../adrs/0007-append-only-ledger.md) decides an append-only, double-entry ledger in integer
  rupiah, bounded postings (Rp1.000.000.000.000.000 each, at most 9,000 per entry), a trigger that refuses `UPDATE`,
  `DELETE` and `TRUNCATE`, a unit-including foreign key, and that "the engine owns no tables": modules store entries
  in their own schema.
- Evidence: `apps/backend/engines/ledger/entry.go` already has `Posting`, `Entry`, `Validate`, `MaxPostingAmount` and
  a property test that `Validate` accepts exactly the balanced entries.
- Evidence: `modules/finance/migrations/0001`–`0004` hold a single-sided `savings_entry` table (one row per student,
  no counter-account) and a mutable `savings_account.balance` with `CHECK (balance >= 0)`. That is not double entry:
  the cash side of a deposit is not recorded anywhere.
- Evidence: `cmd/job/scheduled.go` reserves a `reconcile` job ("check that every journal balances and every balance
  matches its entries, per unit"), run on a schedule.
- Evidence: the module's pool sets `search_path` to the module's schema (`kernel/db.OpenPool`), so engine SQL with
  unqualified table names runs against the calling module's tables.
- Evidence: 0001 (was 0001/R12, R14) requires integer rupiah, balanced append-only entries, reversing corrections
  dated on the next open day with a reason and principal approval, and a nightly reconcile with an alert.
- Assumption: the Pilot's volume stays under 1,000 students x 1 deposit per school day x 200 school days, about
  200,000 deposit journals and 400,000 postings a year across three units (PRD: 1,000 students). If wrong: the
  reconcile NFR is re-measured; the design scales by unit because every check is per unit.
- Assumption: development and staging hold only synthetic savings data and production holds none before go-live
  (go-live is January 2027). If wrong: the backfill in [Data](#data) books existing deposits against the unit safe,
  which misstates who held that cash; the migration then needs a reviewed mapping instead.

## Non-Goals

- HTTP operations for posting, reversing or reading journals. Each module that uses the engine exposes its own
  operations (savings in 0001, custody and close in 0012, deductions in 0013, payout in 0029).
- The correction request and approval workflow (who asks, the principal's inbox, receipts). The engine enforces that
  a reversal carries an approval; the workflow is in 0001 (deposit corrections) and the specs that own each movement.
- Deciding when a day closes. 0012 owns the daily close and calls `LockThrough`; the engine only refuses postings into
  a locked day.
- A chart of accounts, general ledger, trial balance or financial statements for the foundation (the `accounting`
  pack, v0.8.0).
- Interest, profit share, fees or loans: no account kind exists for them (0001 EP-18).
- Holding or moving real money. The engine records; the school holds the cash.

## Requirements

- FR-001: When a caller posts a journal, the engine shall write the journal and all its postings in the caller's
  transaction only if the journal has between 2 and 9,000 postings, every posting amount is a non-zero integer within
  plus or minus Rp1.000.000.000.000.000, no account appears twice, and the amounts sum to exactly zero (was 0001/R12).
- FR-002: If a journal fails any check of FR-001, then the engine shall write nothing and return the matching
  sentinel error (`ErrTooFewPostings`, `ErrAmountOutOfRange`, `ErrZeroPosting`, `ErrDuplicateAccount`,
  `ErrUnbalanced`).
- FR-003: When a posting would take an account whose kind forbids a negative balance below zero, the engine shall
  refuse the whole journal with `*InsufficientBalanceError` naming the account, its balance and the shortfall, and
  write nothing (was 0001/R10, enforced here for every caller).
- FR-004: When a caller posts a journal with a `(Source, SourceRef)` pair that the unit already has, the engine shall
  return the existing journal's ID without writing if the postings are identical, and `ErrSourceConflict` if they
  differ.
- FR-005: When a caller reverses a journal with a reason, an approval and a date, the engine shall write one new
  journal whose postings negate the original's posting for posting, dated on the unit's open day, linked to the
  original, and carrying the reason, the correction ID, the requester and the approver (was 0001/R12).
- FR-006: The engine shall refuse a reversal with `ErrInvalidApproval` and write nothing if its reason is shorter
  than 10 or longer than 500 characters or has control characters, its requester or approver is zero, or the requester
  equals the approver.
- FR-007: The engine shall refuse, writing nothing, a reversal of a journal that is already reversed
  (`ErrAlreadyReversed`) or that is itself a reversal (`ErrReversalOfReversal`).
- FR-008: The engine shall refuse a journal dated on or before the unit's locked-through day (`ErrDayLocked`) or
  after the unit's open day (`ErrDateOutOfRange`), and a reversal dated on any day other than the open day or
  before its original's day (`ErrDateOutOfRange`).
- FR-009: When 0012's daily close calls `LockThrough` for a day, the engine shall wait for postings in flight to commit,
  record the day as locked, and refuse any later attempt to lock an earlier day with `ErrDateOutOfRange`.
- FR-010: When a caller asks for an account's balance on a day, the engine shall return the sum of the account's
  postings dated on or before that day, on the account's normal side, in integer rupiah.
- FR-011: When a caller asks for an account's movements, the engine shall return its postings in a fixed order
  (posted day descending, then recorded time descending, then posting ID descending), cursor-paginated, each with the
  signed change on the account's normal side and the balance after it. A cursor that does not mark a posting of the
  account, or was issued for other filters, is refused with `ErrInvalidCursor`.
- FR-012: When two transactions post to the same account at the same time, the engine shall serialise them by row
  locks taken in ascending account ID order, so that both commit with the correct final balance or one is refused by
  FR-003, and neither deadlocks. A caller that posts more than one journal in a transaction, or locks an account
  itself first, takes all its account locks before its first `Post` in one documented order (0001 Ledger lock order).
- FR-013: If the engine cannot take its locks within 5 seconds, then it shall roll back nothing itself, return
  `ErrBusy`, and leave the caller's transaction for the caller to roll back.
- FR-014: When the nightly `reconcile` job runs, it shall check, for every unit with ledger rows and in one consistent
  snapshot per unit, that every journal balances and has at least 2 postings, every account balance equals the sum of
  its postings, no protected account is negative, every posting's balance-after follows from the one before, and every
  reversal negates its original (was 0001/R14).
- FR-015: When a reconciliation finds a difference or fails to complete for a unit, the job shall record the run as
  `difference` or `failed` with up to 100 differences and log one error-level event that the alert rule turns into an
  alert to Cendekia support.
- FR-016: When a treasurer, principal or board member asks for their unit's reconciliation status, the system shall
  return the latest run's status, time and counts, and `never_run` when the unit has no run.
- FR-017: When Cendekia support lists reconciliation runs in the console, the system shall return runs of every unit,
  filtered by unit and status, newest first, cursor-paginated, with each run's differences.
- FR-018: When a caller opens an account for a kind and a holder that already has one in the unit, the engine shall
  return the existing account instead of creating a second.
- FR-019: If an account's kind and holder kind are not an allowed pair, then the engine shall refuse to open it
  with `ErrInvalidAccount`.
- FR-020: If a caller posts to a closed account or closes an account whose balance is not zero, then the engine shall
  refuse with `ErrAccountClosed` or `ErrBalanceNotZero`.

- FR-021: When a custodian exports a ledger journal, reversal or reconciliation record for retention or offboarding, the system shall provide a scoped, verifiable copy under 0009’s schedule with record IDs, period, source evidence references, counts and manifest integrity, preserving the originating unit and held evidence without modifying the original ledger.

## Business Rules

- BR-001: Ledger journals and postings are never updated or deleted, by any role, the table owner included; a
  mistake is fixed only by a reversing journal (was 0001/R12; ADR 0007).
- BR-002: Every amount in the engine, its tables and its API is `value.Rupiah` (`int64` whole rupiah) or `bigint`; no
  floating point type appears anywhere (was 0001/R12).
- BR-003: Posting amounts are signed: a positive amount is a debit, a negative amount a credit. An account's balance is
  reported on its normal side: debits minus credits for an asset, credits minus debits for a liability.
- BR-004: The account kinds are exactly the eight in the kind table under [Module contracts](#module-contracts);
  adding a kind is a change to this spec. Every Pilot account kind refuses a negative balance except
  `opening_balance`, which carries the onboarding difference between the cash a unit holds and what it owes its
  students (0008) and may go either way.
- BR-005: An account belongs to one unit, a journal and its postings belong to the same unit as every account they
  touch; the database enforces it with foreign keys that include `unit_id`.
- BR-006: Every reversal carries an approval in which the requester and approver are different staff members; the
  caller proves the approver holds the principal's permission before it calls `Reverse` (0005 maker-checker).
  Exception: the holder's same-day correction of a `pending` deposit line in a `disputed` handover (0012 FR-011) is a
  new correcting journal between the holder's custody account and `deposit_clearing`, not a reversal, and needs no
  principal approval; nothing has been credited to the student yet, and the treasurer's blind count, the guardian's
  new receipt and the audit entry are its controls (Fariz, 2026-12-19).
- BR-007: The engine never posts into a locked day; a journal's date is between the day after the locked-through day
  and the open day, where the open day is the later of today in Asia/Jakarta and the day after the locked-through day.
- BR-008: Only `engines/ledger` writes the ledger tables. A module's own SQL may read them; the module boundary check
  rejects an `INSERT` into a `ledger_` table outside `engines/ledger`.
- BR-009: Each caller writes its audit entry (0009) in the same transaction as its `Post` or `Reverse` call; the engine
  itself writes no audit entry and publishes no event.
- BR-010: A reconciliation reads; it never repairs. A difference is investigated by a person following the runbook.

## Quality Requirements

- NFR-001: Correctness: the nightly reconciliation reports 0 differences on every unit on every night of the
  Pilot's two-month proof period (set by: ROADMAP v0.2.x done-when).
- NFR-002: Timeliness: the reconcile job starts at 01:00 Asia/Jakarta and finishes for all units by 05:00 Asia/Jakarta,
  so a difference is known before school opens (set by: ROADMAP ST-11.3 "caught the next morning"; the 4-hour window
  is Fariz's in this draft).
- NFR-003: Alert latency: an alert reaches Cendekia support within 15 minutes of a run ending in `difference` or
  `failed`, and within 15 minutes of 05:00 Asia/Jakarta if no run finished that night (set by: Fariz in this draft).
- NFR-004: Posting latency: `Post` of a journal with 61 postings (a 60-student collective deposit and its cash side)
  completes in at most 150 ms at the 95th percentile on the production database (set by: Fariz in this draft, as a
  share of 0001/NFR-001's one-second deposit budget).
- NFR-005: Reconcile duration: one unit with 500,000 postings reconciles in at most 10 minutes (set by: Fariz in this
  draft, from the volume assumption above with a 2.5x margin).
- NFR-006: Test evidence: each property in [Behaviour](#behaviour) runs at least 1,000 generated cases in CI
  (set by: ADR 0014 property tests for invariants; the count is Fariz's in this draft).

## User Experience

- UX-001: The savings home of a treasurer or principal shows the last reconciliation as one line: "Pemeriksaan saldo
  terakhir: Sabtu, 9 Januari 2027 01.04 WIB. Semua cocok." when `ok`; "Ada selisih. Tim Cendekia sudah diberi tahu."
  when `difference` or `failed`; and "Belum pernah diperiksa." when `never_run`. The line is text plus an icon, never
  colour alone, and is announced by screen readers as a status.
- UX-002: The console's reconciliation page lists runs newest first with unit, start and end time, status and
  difference count; filters for unit and status; a run opens to its differences, each showing the check, the journal
  or account ID, expected and actual amounts formatted as rupiah.

## Contract

API balances and totals must fit ±9,007,199,254,740,991 rupiah. Refuse unsafe sums with 422 `amount-out-of-range`.
A difference blocks locking that unit’s day close until a clean run. Other units and ordinary postings remain available.

Written to [the conventions](conventions.md#how-a-spec-writes-its-contract). The engine is a Go package with no HTTP
surface; finance exposes the two read operations reconciliation status needs.

### Operations (`finance`)

| Operation                 | Method and path                           | Permission                        | Idempotency | Success | Errors (codes)   | Covers         |
| ------------------------- | ----------------------------------------- | --------------------------------- | ----------- | ------- | ---------------- | -------------- |
| `getLedgerReconciliation` | `GET /ledger/reconciliation`              | `finance.reconciliation.read`     | —           | 200     | —                | FR-016, UX-001 |
| `listReconciliationRuns`  | `GET /console/ledger/reconciliation-runs` | `finance.reconciliation_run.read` | —           | 200     | `invalid-cursor` | FR-017, UX-002 |

- `getLedgerReconciliation` is a tenant operation on the unit in `X-Unit-ID`. Roles: `treasurer`, `principal`,
  `foundation_board` (read scope). It checks entitlement for `finance` as a read, so it works while the module is
  lapsed.
- `listReconciliationRuns` is a console operation for `console_staff`, not tenant-scoped; query parameters `unitId`
  (uuid, optional), `status` (`ok`, `difference`, `failed`, optional), `limit` (1–200, default 50) and `cursor`. Order:
  `startedAt` descending, then `id` descending. Each call writes a console audit entry with the staff member as actor
  and unit, status and cursor filters (0009). If either amount or the signed difference exceeds the exact range,
  return both amounts as null with `amountOutOfRange: true`, audit the affected run and keep the page readable.

### Schemas

```yaml
components:
  schemas:
    ReconciliationStatusValue:
      type: string
      enum: [ok, difference, failed, never_run]
      description: Outcome of the unit's latest nightly reconciliation; never_run when none exists.
    ReconciliationRunStatus:
      type: string
      enum: [ok, difference, failed]
    ReconciliationCheck:
      type: string
      enum:
        [
          journal_unbalanced,
          journal_too_few_postings,
          balance_mismatch,
          negative_balance,
          balance_chain_broken,
          reversal_mismatch,
        ]
    LedgerReconciliation:
      type: object
      additionalProperties: false
      required: [status]
      properties:
        status: { $ref: "#/components/schemas/ReconciliationStatusValue" }
        runId: { type: string, format: uuid, maxLength: 36 }
        startedAt: { type: string, format: date-time }
        finishedAt: { type: string, format: date-time }
        journalsChecked: { type: integer, format: int32, minimum: 0 }
        accountsChecked: { type: integer, format: int32, minimum: 0 }
        postingsChecked: { type: integer, format: int32, minimum: 0 }
        differenceCount: { type: integer, format: int32, minimum: 0 }
    ReconciliationDifference:
      type: object
      additionalProperties: false
      required: [check, expected, actual, amountOutOfRange]
      properties:
        amountOutOfRange: { type: boolean }
        check: { $ref: "#/components/schemas/ReconciliationCheck" }
        journalId: { type: string, format: uuid, maxLength: 36 }
        accountId: { type: string, format: uuid, maxLength: 36 }
        postingId: { type: string, format: uuid, maxLength: 36 }
        expected:
          type: [integer, "null"]
          format: int64
          description: Signed rupiah the check expected (a sum, a balance or zero).
          minimum: -9007199254740991
          maximum: 9007199254740991
        actual:
          type: [integer, "null"]
          format: int64
          description: Signed rupiah the check found.
          minimum: -9007199254740991
          maximum: 9007199254740991
    ReconciliationRun:
      type: object
      additionalProperties: false
      required:
        [
          id,
          unitId,
          startedAt,
          status,
          journalsChecked,
          accountsChecked,
          postingsChecked,
          differenceCount,
          differences,
        ]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        unitId: { type: string, format: uuid, maxLength: 36 }
        startedAt: { type: string, format: date-time }
        finishedAt: { type: string, format: date-time }
        status: { $ref: "#/components/schemas/ReconciliationRunStatus" }
        journalsChecked: { type: integer, format: int32, minimum: 0 }
        accountsChecked: { type: integer, format: int32, minimum: 0 }
        postingsChecked: { type: integer, format: int32, minimum: 0 }
        differenceCount:
          type: integer
          format: int32
          minimum: 0
          description: All differences found; only the first 100 are listed in differences.
        failureReason:
          type: string
          maxLength: 200
          pattern: "^[^\\x00-\\x1f]*$"
          description: Error class when status is failed (for example "timeout"); never personal data.
        differences:
          type: array
          maxItems: 100
          items: { $ref: "#/components/schemas/ReconciliationDifference" }
    ReconciliationRunList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          type: array
          maxItems: 200
          items: { $ref: "#/components/schemas/ReconciliationRun" }
        nextCursor: { type: string, maxLength: 200, pattern: "^[A-Za-z0-9_-]+$" }
```

### Errors

The HTTP codes below are defined here and reused by every spec whose operation calls the engine, so that the web app
switches on one code per engine error.

| Code                   | Status | Title (shown to users)                       | When                                                                             |
| ---------------------- | ------ | -------------------------------------------- | -------------------------------------------------------------------------------- |
| `invalid-cursor`       | 400    | Halaman data tidak valid. Muat ulang daftar. | `cursor` was not issued by this list or its filters changed (`ErrInvalidCursor`) |
| `insufficient-balance` | 422    | Saldo tidak cukup                            | A caller's `Post` or `Reverse` returned `*InsufficientBalanceError`              |
| `account-closed`       | 422    | Rekening sudah ditutup                       | `ErrAccountClosed`                                                               |
| `day-locked`           | 409    | Kas hari itu sudah ditutup                   | `ErrDayLocked` (the caller should have used the open day; a stale form)          |
| `already-reversed`     | 409    | Transaksi ini sudah dikoreksi                | `ErrAlreadyReversed` or `ErrReversalOfReversal`                                  |
| `ledger-busy`          | 503    | Sistem sedang sibuk. Coba lagi sebentar.     | `ErrBusy`; the response carries `Retry-After: 2`                                 |

Every other engine error (`ErrUnbalanced`, `ErrSourceConflict`, `ErrInvalidAccount`, ...) is a programming error in
the caller and becomes `500` with no detail; the caller's tests must make them unreachable from input.

### Events

The engine publishes and consumes no events (BR-009). The reconcile job publishes none either; its alert travels
through the log pipeline (FR-015).

### Module contracts

`engines/ledger` exports the following. `Entry` is renamed `Journal`; `Posting`, `Validate`, `MaxPostingAmount` and
the four existing errors keep their names and meaning. The engine may import `kernel/` and `pgx`; it must not import
`modules/` or `adapters/`.

```go
package ledger

// AccountID and JournalID are UUIDv7 values from value.NewID.
type AccountID = value.ID
type JournalID = value.ID

// Kind is what an account represents. The set is closed (BR-004).
type Kind string

const (
	KindStudentSavings   Kind = "student_savings"   // liability: what the school owes one student
	KindCustodyCash      Kind = "custody_cash"      // asset: cash in one holder's hands (teacher, teller, safe)
	KindBank             Kind = "bank"              // asset: one bank account of the unit
	KindSuspense         Kind = "suspense"          // liability: unexplained surplus, one per unit
	KindStaffReceivable  Kind = "staff_receivable"  // asset: a shortage a staff member owes
	KindPayableRecipient Kind = "payable_recipient" // liability: owed to a recipient of a deduction (canteen, vendor)
	KindDepositClearing  Kind = "deposit_clearing"  // liability: deposits recorded but not yet counted (0001 F5), one per unit
	KindOpeningBalance   Kind = "opening_balance"   // equity: counterpart of imported opening balances (0008), one per unit
)

// Side is an account's normal side.
type Side string

const (
	Debit  Side = "debit"
	Credit Side = "credit"
)

func (k Kind) Valid() bool
func (k Kind) NormalSide() Side        // asset kinds Debit, liability kinds Credit
func (k Kind) AllowsNegative() bool    // true only for KindOpeningBalance

// HolderKind says whose account it is; HolderID is that holder's ID in its owning module.
type HolderKind string

const (
	HolderStudent     HolderKind = "student"      // people.StudentID
	HolderStaff       HolderKind = "staff"        // people.StaffID
	HolderSafe        HolderKind = "safe"         // the unit's safe (brankas); HolderID is zero
	HolderBankAccount HolderKind = "bank_account" // finance bank account ID (0012)
	HolderUnit        HolderKind = "unit"         // the unit itself; HolderID is zero
	HolderRecipient   HolderKind = "recipient"    // finance recipient ID (0013)
)

// AccountSpec opens or finds an account. Allowed (Kind, Holder) pairs:
// student_savings/student, custody_cash/staff, custody_cash/safe, bank/bank_account,
// suspense/unit, staff_receivable/staff, payable_recipient/recipient,
// deposit_clearing/unit, opening_balance/unit.
type AccountSpec struct {
	Kind     Kind
	Holder   HolderKind
	HolderID value.ID // zero for HolderSafe and HolderUnit
}

type AccountStatus string

const (
	AccountOpen   AccountStatus = "open"
	AccountClosed AccountStatus = "closed"
)

type Account struct {
	ID       AccountID
	Kind     Kind
	Holder   HolderKind
	HolderID value.ID
	Balance  value.Rupiah // current, on the normal side
	Status   AccountStatus
	OpenedAt time.Time
	ClosedAt time.Time // zero while open
}

// Posting moves Amount on one account: positive debits, negative credits.
type Posting struct {
	Account AccountID
	Amount  value.Rupiah
}

// Source names the business event a journal records, "module.event" in
// snake_case, matching ^[a-z]+\.[a-z_]+$ and at most 64 bytes.
type Source string

// Sources in v0.2.0. Owners add theirs here in the same PR as their spec.
const (
	SourceCollectiveDeposit Source = "finance.collective_deposit" // 0001
	SourceTellerDeposit     Source = "finance.teller_deposit"     // 0001
	SourceDepositCorrection Source = "finance.deposit_correction" // 0001 replacement after a reversal
	SourceMigration         Source = "finance.migration"          // backfill in this spec
	SourceReversal          Source = "ledger.reversal"            // set by Reverse only
)

// Journal is one balanced business transaction.
type Journal struct {
	Source     Source
	SourceRef  value.ID   // the caller's record (deposit line, handover, deduction); unique per Source per unit
	On         value.Date // the business day it belongs to (BR-007)
	Memo       string     // at most 200 characters, no control characters, no personal data
	RecordedBy value.ID   // StaffID of the actor; value.SystemActor (the nil UUID) for jobs and migrations
	Postings   []Posting  // 2 to 9,000; one per account
}

// Approval is the evidence a reversal needs (BR-006).
type Approval struct {
	CorrectionID value.ID // the caller's correction request
	RequestedBy  value.ID // StaffID
	ApprovedBy   value.ID // StaffID holding the principal's approve permission; != RequestedBy
}

type JournalView struct {
	ID         JournalID
	Source     Source
	SourceRef  value.ID
	On         value.Date
	Memo       string
	RecordedBy value.ID
	RecordedAt time.Time
	ReversalOf JournalID // zero unless this is a reversal
	ReversedBy JournalID // zero unless reversed
	Reason     string    // reversals only
	Approval   Approval  // reversals only
	Postings   []Movement
}

// Movement is one posting as its account sees it.
type Movement struct {
	PostingID    value.ID
	JournalID    JournalID
	Account      AccountID
	Source       Source
	SourceRef    value.ID
	On           value.Date
	RecordedAt   time.Time
	Change       value.Rupiah // signed, on the account's normal side (+ raises the balance)
	BalanceAfter value.Rupiah // on the normal side: the running balance in Movements order, all earlier postings counted
	ReversalOf   JournalID    // zero unless this posting belongs to a reversal
}

type Page struct {
	Limit  int32  // 1..200; 0 means 50
	Cursor string // opaque, from the previous MovementPage
}

type MovementPage struct {
	Items      []Movement
	NextCursor string // empty on the last page
}

// Book is the engine bound to one module's pool (its schema) and clock.
type Book struct{ /* unexported */ }

func NewBook(pool *pgxpool.Pool, clock value.Clock) *Book

// Validate checks a journal's shape without I/O (FR-001, FR-002).
func Validate(j Journal) error

// Writes: tx must carry the tenant scope (db.ScopeTx) and the caller commits.
func (b *Book) EnsureAccount(ctx context.Context, tx pgx.Tx, s AccountSpec) (AccountID, error)
func (b *Book) CloseAccount(ctx context.Context, tx pgx.Tx, id AccountID) error
func (b *Book) Post(ctx context.Context, tx pgx.Tx, j Journal) (JournalID, error)
func (b *Book) Reverse(ctx context.Context, tx pgx.Tx, id JournalID, reason string, on value.Date, a Approval) (JournalID, error)
func (b *Book) LockThrough(ctx context.Context, tx pgx.Tx, day value.Date) error

// Reads inside the caller's scoped transaction (so a caller can read what it just posted).
// NextPostingDay agrees with the caller’s posting calendar when today is locked.
type NextPostingDay func(ctx context.Context, lockedThrough value.Date) (value.Date, error)

func (b *Book) OpenDay(ctx context.Context, tx pgx.Tx) (value.Date, error)
func (b *Book) LockedThrough(ctx context.Context, tx pgx.Tx) (value.Date, bool, error) // false: never locked
func (b *Book) Account(ctx context.Context, tx pgx.Tx, id AccountID) (Account, error)
func (b *Book) AccountFor(ctx context.Context, tx pgx.Tx, s AccountSpec) (Account, error)
func (b *Book) Journal(ctx context.Context, tx pgx.Tx, id JournalID) (JournalView, error)
func (b *Book) JournalBySource(ctx context.Context, tx pgx.Tx, src Source, ref value.ID) (JournalView, error)
func (b *Book) Movements(ctx context.Context, tx pgx.Tx, id AccountID, from, to value.Date, p Page) (MovementPage, error)

// Balance opens its own read in the scope of ctx (db.InTenantBatch).
func (b *Book) Balance(ctx context.Context, id AccountID, on value.Date) (value.Rupiah, error)

// Reconcile runs every FR-014 check for one unit inside tx, which the job opens
// as REPEATABLE READ READ ONLY with that unit's read scope.
func Reconcile(ctx context.Context, tx pgx.Tx, unit value.ID) (Report, error)

type Report struct {
	Unit            value.ID
	JournalsChecked int32
	AccountsChecked int32
	PostingsChecked int32
	DifferenceCount int32
	Differences     []Difference // first 100
}

type Difference struct {
	Check    string // ReconciliationCheck enum value
	Journal  JournalID
	Account  AccountID
	Posting  value.ID
	Expected value.Rupiah
	Actual   value.Rupiah
}

var (
	ErrUnbalanced         = errors.New("ledger: entry is not balanced")            // existing
	ErrTooFewPostings     = errors.New("ledger: entry needs at least two postings") // existing
	ErrZeroPosting        = errors.New("ledger: posting amount is zero")           // existing
	ErrAmountOutOfRange   = errors.New("ledger: posting amount out of range")      // existing
	ErrDuplicateAccount   = errors.New("ledger: account appears twice in a journal")
	ErrInvalidJournal     = errors.New("ledger: source, source ref, memo or recorder is invalid")
	ErrInvalidAccount     = errors.New("ledger: kind and holder do not match")
	ErrAccountNotFound    = errors.New("ledger: account not found in this unit")
	ErrAccountClosed      = errors.New("ledger: account is closed")
	ErrBalanceNotZero     = errors.New("ledger: account balance is not zero")
	ErrJournalNotFound    = errors.New("ledger: journal not found in this unit")
	ErrSourceConflict     = errors.New("ledger: source ref already posted with other postings")
	ErrAlreadyReversed    = errors.New("ledger: journal is already reversed")
	ErrReversalOfReversal = errors.New("ledger: a reversal cannot be reversed; post the original again")
	ErrInvalidApproval    = errors.New("ledger: reversal reason or approval is invalid")
	ErrDayLocked          = errors.New("ledger: day is locked")
	ErrDateOutOfRange     = errors.New("ledger: date is after the open day or before a locked day")
	ErrBusy               = errors.New("ledger: accounts are locked by another transaction; retry")
	ErrInvalidCursor      = errors.New("ledger: page cursor, limit or day range is invalid")
)

// InsufficientBalanceError is returned (wrapped) when a posting would make a
// protected account negative. errors.As finds it.
type InsufficientBalanceError struct {
	Account   AccountID
	Balance   value.Rupiah // before the journal
	Shortfall value.Rupiah // how far below zero it would go, > 0
}
```

`kernel/value` gains, in ST-11.0, the type the conventions already name:

```go
// Date is a calendar day in Asia/Jakarta, JSON "2027-01-11", SQL date.
type Date struct{ /* year, month, day */ }

func ParseDate(s string) (Date, error)
func Today(c Clock) Date                     // the current day in Asia/Jakarta
func (d Date) AddDays(n int) Date
func (d Date) Before(o Date) bool
func (d Date) After(o Date) bool
func (d Date) Weekday() time.Weekday
func (d Date) String() string                // "2027-01-11"
// plus MarshalJSON, UnmarshalJSON, pgtype scan and value support

// SystemActor is the nil UUID, the RecordedBy of jobs and migrations.
var SystemActor value.ID
```

Contracts this spec consumes: `access.Can` (0005) for the two operations; `entitlement.Check(ctx, "finance", false)`
(0006); `audit.Record` for the console read (0009). Callers of the engine consume none of the engine's internals
beyond the API above.

### Later-release account kinds and sources

| Kind                                           | Holder            | Normal side             | Release                  |
| ---------------------------------------------- | ----------------- | ----------------------- | ------------------------ |
| `student_fee_receivable`                       | `student`         | debit                   | Release v0.3.0, for 0019 |
| `fee_income`                                   | `unit`            | credit                  | Release v0.3.0, for 0019 |
| `fee_cash`                                     | `staff` or `safe` | debit                   | Release v0.3.0, for 0019 |
| `fee_bank`                                     | `bank_account`    | debit                   | Release v0.3.0, for 0019 |
| `contribution_income`                          | `unit`            | credit                  | Release v0.3.0, for 0019 |
| `contribution_cash`                            | `staff` or `safe` | debit                   | Release v0.3.0, for 0019 |
| `contribution_bank`                            | `bank_account`    | debit                   | Release v0.3.0, for 0019 |
| `fee_unallocated`                              | `unit`            | credit                  | Release v0.3.0, for 0019 |
| `fee_clearing`                                 | `unit`            | debit                   | Release v0.3.0, for 0020 |
| `fee_gateway_suspense`                         | `unit`            | credit                  | Release v0.3.0, for 0020 |
| `fee_refund_payable`                           | `unit`            | credit                  | Release v0.3.0, for 0020 |
| `fee_gateway_expense`                          | `unit`            | debit                   | Release v0.3.0, for 0020 |
| `pocket_money`                                 | `student`         | credit                  | Release v1.0.0, for 0070 |
| `coop_entry`, `coop_regular`, `coop_voluntary` | `member`          | credit                  | Release v1.0.0, for 0071 |
| `coop_fund`                                    | `recipient`       | credit                  | Release v1.0.0, for 0071 |
| `coop_stock`                                   | `unit`            | debit                   | Release v1.0.0, for 0071 |
| `coop_result`                                  | `unit`            | credit, may be negative | Release v1.0.0, for 0071 |

All added kinds disallow negative normal balances and use integer rupiah. If the optional settled Savings path is approved, use separate Savings clearing and expense accounts with debit normal sides and suspense and refund payable accounts with credit normal sides.

| Release                  | Journal sources                                                                                                                                                                          |
| ------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Release v0.3.0, for 0019 | `finance.fee_invoice`, `finance.fee_payment`, `finance.fee_credit`, `finance.fee_contribution`, `finance.fee_refund`, `finance.fee_reallocation`                                         |
| Release v0.3.0, for 0020 | `finance.gateway_capture`, `finance.gateway_application`, `finance.gateway_settlement`, `finance.gateway_refund`, `finance.gateway_refund_debit`                                         |
| Release v1.0.0, for 0070 | `canteen.deposit`, `canteen.payout`, `canteen.sale`, `canteen.refund`, `canteen.stall_payment`, `canteen.transfer`                                                                       |
| Release v1.0.0, for 0071 | `coop.saving`, `coop.withdrawal`, `coop.leaving`, `coop.goods`, `coop.sale`, `coop.return`, `coop.count`, `coop.expense`, `coop.income`, `coop.profit`, `coop.fund_use`, `coop.transfer` |

Use the existing `ledger.reversal` for reversals. These names identify journal sources.

### Later-release module contracts

Each declaration applies starting with the indicated release and remains subject to that release’s activation and scope checks.

#### Release v0.3.0, for 0019

**Fee and contribution posting.** Enforce the later-release kind, holder and journal-source registry in the posting whitelist, SQL constraints and ledger invariants. Income balances are operational accrual offsets, subject to finance treatment approval.

#### Release v0.3.0, for 0020

**Gateway posting.** Enforce the gateway and settlement account streams in the posting whitelist, holder checks, append-only grants and reconciliation. Only dedicated stream accounts may post the corresponding source. See the later-release account and journal-source registry.

## Data

The engine owns no schema (ADR 0007). Every module that uses it creates these five tables in its own schema with
exactly this DDL; a test helper in `engines/ledger` compares a module's tables, constraints, triggers,
policies and grants to it in that module's integration tests. `finance` has them in migration
`finance/0007_ledger.sql`, `canteen` in `canteen/0001_ledger.sql`.

```sql
-- Accounts: one row per (unit, kind, holder). Mutable only in balance, last posting and closure.
CREATE TABLE ledger_account (
    id              uuid PRIMARY KEY,
    unit_id         uuid NOT NULL DEFAULT tenancy.current_unit(),
    kind            text NOT NULL,
    holder_kind     text NOT NULL,
    holder_id       uuid,
    normal_side     text NOT NULL CHECK (normal_side IN ('debit', 'credit')),
    allow_negative  boolean NOT NULL DEFAULT false,
    balance         bigint NOT NULL DEFAULT 0,
    last_posting_id uuid,
    status          text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    opened_at       timestamptz NOT NULL DEFAULT now(),
    closed_at       timestamptz,
    CHECK ((kind, holder_kind) IN (('student_savings', 'student'), ('custody_cash', 'staff'), ('custody_cash', 'safe'),
        ('bank', 'bank_account'), ('suspense', 'unit'), ('staff_receivable', 'staff'), ('payable_recipient', 'recipient'),
        ('deposit_clearing', 'unit'), ('opening_balance', 'unit'))),
    CHECK ((holder_kind IN ('safe', 'unit')) = (holder_id IS NULL)),
    CHECK (allow_negative = (kind = 'opening_balance')),
    CHECK (normal_side = CASE WHEN kind IN ('custody_cash', 'bank', 'staff_receivable') THEN 'debit' ELSE 'credit' END),
    CHECK (allow_negative OR balance >= 0),
    CHECK ((status = 'closed') = (closed_at IS NOT NULL)),
    CHECK (status = 'open' OR balance = 0),
    UNIQUE (unit_id, id),
    UNIQUE NULLS NOT DISTINCT (unit_id, kind, holder_kind, holder_id)
);

-- The unit's lock: no journal may be dated on or before locked_through.
CREATE TABLE ledger_period (
    unit_id        uuid PRIMARY KEY DEFAULT tenancy.current_unit(),
    locked_through date,
    updated_at     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE ledger_journal (
    id           uuid PRIMARY KEY,
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    source       text NOT NULL CHECK (source ~ '^[a-z]+\.[a-z_]+$' AND length(source) <= 64),
    source_ref   uuid NOT NULL,
    posted_on    date NOT NULL CHECK (posted_on BETWEEN '0001-01-01' AND '9999-12-31'), -- what value.Date holds
    memo         text CHECK (length(memo) <= 200 AND memo !~ '[\x00-\x1f]'),
    recorded_by  uuid NOT NULL,
    recorded_at  timestamptz NOT NULL DEFAULT now(),
    reversal_of  uuid,
    reason       text CHECK (length(reason) BETWEEN 10 AND 500 AND reason !~ '[\x00-\x1f]'),
    correction_id uuid,
    requested_by uuid,
    approved_by  uuid,
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, id, posted_on),
    UNIQUE (unit_id, source, source_ref),
    UNIQUE (unit_id, reversal_of),
    FOREIGN KEY (unit_id, reversal_of) REFERENCES ledger_journal (unit_id, id),
    CHECK ((reversal_of IS NULL) = (source <> 'ledger.reversal')),
    CHECK ((reversal_of IS NULL) = (reason IS NULL) AND (reason IS NULL) = (correction_id IS NULL)
        AND (reason IS NULL) = (requested_by IS NULL) AND (reason IS NULL) = (approved_by IS NULL)),
    CHECK (requested_by IS DISTINCT FROM approved_by OR requested_by IS NULL)
);

CREATE TABLE ledger_posting (
    id            uuid PRIMARY KEY,
    unit_id       uuid NOT NULL DEFAULT tenancy.current_unit(),
    journal_id    uuid NOT NULL,
    line          smallint NOT NULL CHECK (line BETWEEN 1 AND 9000),
    account_id    uuid NOT NULL,
    amount        bigint NOT NULL CHECK (amount <> 0 AND amount BETWEEN -1000000000000000000 AND 1000000000000000000),
    posted_on     date NOT NULL,
    balance_after bigint NOT NULL,
    prev_posting_id uuid UNIQUE, -- the account's previous posting; NULL for its first
    created_at    timestamptz NOT NULL DEFAULT clock_timestamp(),
    UNIQUE (journal_id, line),
    UNIQUE (journal_id, account_id),
    UNIQUE (account_id, id),
    FOREIGN KEY (unit_id, journal_id, posted_on) REFERENCES ledger_journal (unit_id, id, posted_on), -- the journal's day
    FOREIGN KEY (unit_id, account_id) REFERENCES ledger_account (unit_id, id),
    FOREIGN KEY (account_id, prev_posting_id) REFERENCES ledger_posting (account_id, id) -- on the same account
);
CREATE UNIQUE INDEX ledger_posting_first_idx ON ledger_posting (account_id) WHERE prev_posting_id IS NULL;
CREATE INDEX ledger_posting_account_idx ON ledger_posting (account_id, posted_on DESC, created_at DESC, id DESC);
CREATE INDEX ledger_journal_unit_day_idx ON ledger_journal (unit_id, posted_on);

-- Results of the nightly job, one row per unit per run. Append-only.
CREATE TABLE ledger_reconciliation (
    id               uuid PRIMARY KEY,
    unit_id          uuid NOT NULL DEFAULT tenancy.current_unit(),
    run_id           uuid NOT NULL,
    started_at       timestamptz NOT NULL,
    finished_at      timestamptz,
    status           text NOT NULL CHECK (status IN ('ok', 'difference', 'failed')),
    journals_checked integer NOT NULL CHECK (journals_checked >= 0),
    accounts_checked integer NOT NULL CHECK (accounts_checked >= 0),
    postings_checked integer NOT NULL CHECK (postings_checked >= 0),
    difference_count integer NOT NULL CHECK (difference_count >= 0),
    failure_reason   text CHECK (length(failure_reason) <= 200),
    differences      jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_array_length(differences) <= 100),
    UNIQUE (unit_id, run_id)
);
CREATE INDEX ledger_reconciliation_latest_idx ON ledger_reconciliation (unit_id, started_at DESC, id DESC);
CREATE INDEX ledger_reconciliation_console_idx ON ledger_reconciliation (started_at DESC, id DESC);
```

Database-side guarantees added by the same migration:

- **Append-only.** A function `ledger_refuse_change()` raises `insufficient_privilege`; `BEFORE UPDATE OR DELETE ...
  FOR EACH ROW` and `BEFORE TRUNCATE ... FOR EACH STATEMENT` triggers call it on `ledger_journal`, `ledger_posting` and
  `ledger_reconciliation`. `ledger_period` has a `BEFORE INSERT OR UPDATE OR DELETE` trigger that refuses a smaller
  `locked_through`, a `locked_through` more than 366 days after today in Asia/Jakarta (and never past `9999-12-30`, so
  a lock cannot shut posting for good), and any `DELETE`.
- **Balanced at commit.** A `CONSTRAINT TRIGGER ledger_journal_balanced AFTER INSERT ON ledger_posting DEFERRABLE
  INITIALLY DEFERRED FOR EACH ROW` raises `check_violation` unless the postings of `NEW.journal_id` number at least 2
  and sum to 0; a twin on `ledger_journal` refuses a journal that has fewer than 2 postings at commit.
- **Applied at commit.** A `CONSTRAINT TRIGGER ledger_posting_applied AFTER INSERT ON ledger_posting DEFERRABLE
  INITIALLY DEFERRED FOR EACH ROW` raises `check_violation` unless the posting's `balance_after` is its predecessor's
  (0 for an account's first posting) plus its normal-side change, and the account carries it: following
  `prev_posting_id` forward from the posting reaches the account's `last_posting_id` without a cycle, and the
  account's `balance` equals that tip's `balance_after`. A twin, `ledger_account_applied`, runs `AFTER INSERT OR
  UPDATE OF balance, last_posting_id` on `ledger_account` and re-reads the account at commit: with no tip the balance
  is 0 and the account has no postings; otherwise the tip is one of the account's own postings, has no successor, and its
  `balance_after` equals `balance`. With one first posting per account, a same-account predecessor and no two
  postings sharing one, neither a journal nor a balance change can commit, by any writer, without the other, and a
  replay never acknowledges a journal whose effect is missing.
- **Row-level security.** `ENABLE` and `FORCE ROW LEVEL SECURITY` on all five tables, each with the tenancy policy
  used by finance today: `USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT
  tenancy.readable_units())::uuid[])) WITH CHECK (unit_id = (SELECT tenancy.current_unit()))`.
- **Grants to `cendekia_app`.** `SELECT, INSERT` on `ledger_journal`, `ledger_posting`; `SELECT, INSERT, UPDATE
  (balance, last_posting_id, status, closed_at)` on `ledger_account`; `SELECT, INSERT, UPDATE (locked_through,
  updated_at)` on `ledger_period`; `SELECT` on `ledger_reconciliation`.
- **Reconcile role.** A tenancy migration (`kernel/tenancy/migrations/0007_reconcile_role.sql`) creates `NOLOGIN` role
  `cendekia_reconcile`, like `cendekia_relay`, with `USAGE` on schema `tenancy` for the scope functions. The finance
  migration grants it `USAGE` on the schema, `SELECT` on `ledger_account`, `ledger_journal`, `ledger_posting`,
  `SELECT, INSERT` on `ledger_reconciliation`, and `EXECUTE` on a `SECURITY DEFINER` function
  `ledger_reconcile_units() RETURNS SETOF uuid` (distinct `unit_id` of `ledger_account`, `search_path` pinned) that is
  revoked from `PUBLIC`. It has no policy of its own: the tenancy policy applies, so it reads and writes only the unit
  whose scope the job sets.

Migration plan for finance (expand, migrate, contract), all before production holds savings data. Spec 0001 declares the complete source and account layouts, including the legacy batch key and amount and the migration-window balance:

1. `0007_ledger.sql`: the five tables and guarantees above (expand).
2. `0008_savings_on_ledger.sql` (0001 adds its columns here): add `savings_account.ledger_account_id uuid` with a
   unit-including foreign key to `ledger_account`; for every `savings_account` create a `student_savings` account;
   for every distinct `savings_entry.batch_id` and account, post through SQL that mirrors `Post` a journal with source
   `finance.migration`, `source_ref` = the entry ID, `recorded_by` = the nil UUID, `posted_on` = the entry's
   `created_at` day in Asia/Jakarta, debiting the unit's `custody_cash`/`safe` account and crediting the student. The
   migration ends with an assertion that every `savings_account.balance` equals its ledger balance, and aborts if not.
3. Code switches to the engine (ST-11.5); `savings_entry` keeps its append-only trigger and becomes read-only.
4. `0009_drop_legacy_savings.sql` in v0.2.x drops `savings_entry` and `savings_account.balance` once no code reads them
   (contract).

Durable finance evidence. Journal and posting IDs, reconciliation outcomes, lock and signed source references,
receipt lineage and evidence manifests remain attributable to the originating unit and owning legal entity.
Export through the authorised finance custodian under 0009. Use the schedule’s applicable storage location and
legal hold controls, including the local archive for covered KUP records. Superseding a report or expiring a
download does not end retention of the journal or its original supporting proof. Any transfer preserves immutable
records, integrity metadata and acknowledgement. Finance owns its archive query and never uses cross-tenant SQL to
construct one unit’s evidence.

## Behaviour

### Posting algorithm (one call, inside the caller's transaction)

1. `Validate(j)` (FR-001, FR-002) and journal fields (`ErrInvalidJournal`). No I/O yet.
2. Start the lock budget: 5 seconds for every lock wait of the call together (FR-013). Before each wait,
   `lock_timeout` is set to what is left; before the final write (step 8), which can wait more than once in one
   statement, `statement_timeout` is set to what is left as well. The caller's settings are restored afterwards,
   within a short bound of their own, even when the call's context was canceled.
3. Ensure the unit's `ledger_period` row exists (`INSERT ... ON CONFLICT DO NOTHING`), then read it `FOR SHARE`. A
   daily close holds it `FOR UPDATE` in `LockThrough`, so a posting and a close never interleave (FR-009).
4. If `(source, source_ref)` exists, compare postings and return per FR-004. A replay is answered before the date
   check, so a retry after its day is locked still returns the first journal.
5. Check the date (FR-008, BR-007) against `locked_through` and `OpenDay`. A trigger on `ledger_journal` refuses a
   journal on a locked day for any writer, not only the engine; it too ensures the period row and reads the row
   with `FOR SHARE`, so a day lock waits for an uncommitted journal instead of committing under it.
6. Lock each account row with `SELECT ... FROM ledger_account WHERE id = $1 FOR NO KEY UPDATE`, one statement per
   account in ascending `id` order, each wait bounded by what is left of the budget. Missing rows return
   `ErrAccountNotFound`; closed rows `ErrAccountClosed`. `FOR NO KEY UPDATE` covers the balance update and leaves the
   key-share locks that foreign keys to an account take unblocked, so a row that references an account (a posting, a
   savings account) never waits on it or deadlocks with it. Then check `(source, source_ref)` again, since a
   concurrent first post may have committed during the wait.
7. Compute each account's new normal-side balance; any protected account below zero returns
   `*InsufficientBalanceError` (FR-003).
8. Insert the journal, its postings (with `balance_after`, and `prev_posting_id` set to the account's
   `last_posting_id` read under the lock in step 6) and update each account's `balance` and `last_posting_id`, all as
   one pipelined batch.
9. A lock timeout (SQLSTATE `55P03`), the budget's statement timeout (`57014`) or a serialization failure maps to
   `ErrBusy` (FR-013), unless the call's context was canceled, which returns the context's error; a deadlock
   (`40P01`) cannot happen by the lock order, and is reported as `ErrBusy` if it does.

**Concurrency rule (FR-012).** The engine runs at `READ COMMITTED` and serialises by row locks: the period row in
share mode first, then the journal's accounts in exclusive mode in ascending `id` order. Every engine write takes its
locks in that order, so two journals touching overlapping accounts wait for each other rather than deadlock. The
`CHECK (allow_negative OR balance >= 0)` constraint and the deferred balance trigger are the last line of defence if
code ever bypasses the order.

### Reversal

`Reverse(ctx, tx, id, reason, on, a)`: validate the reason and approval (FR-006); lock the period row; require `on`
equal to `OpenDay` (FR-008); lock the original journal's accounts in `id` order; refuse a reversal of a reversal or of
a reversed journal (FR-007); post a journal with source `ledger.reversal`, `source_ref` = the original ID, each posting
the negation of the original's, and the approval columns set. A reversal can be refused by FR-003: reversing a deposit
whose money was already spent leaves the student short, and the caller must say so (`insufficient-balance`).

### Open day and lock

- `OpenDay` is `value.Today(clock)` when today is after `locked_through`. Otherwise it is the result of the
  ledger's configured `NextPostingDay(ctx, lockedThrough)` function, which returns a day strictly after the lock.
  Finance supplies the school-week calculation of 0012 to this function. The engine's default without a configured
  function is the next calendar day. The function reads policy without taking calendar or ledger locks.
- `LockThrough(day)`: `SELECT ... FOR UPDATE` the period row (waits for in-flight postings), refuse `day` earlier than
  the current `locked_through` (`ErrDateOutOfRange`), refuse `day` after today, set `locked_through = day`. 0012 decides which day to close.

### Nightly reconciliation job

- **Schedule.** The scheduler triggers the job `reconcile` daily at 01:00, time zone
  `Asia/Jakarta` (cron `0 1 * * *`). One run has one `run_id`.
- **Per unit.** The job connects as a login role that is a member of `cendekia_reconcile` only, lists units with
  `ledger_reconcile_units()`, and for each unit, sequentially:
  1. opens a `REPEATABLE READ READ ONLY` transaction with that unit's read scope and calls `ledger.Reconcile`;
  2. in a second short transaction with that unit's write scope, inserts the `ledger_reconciliation` row;
  3. on error or a 30-minute per-unit timeout, inserts a `failed` row with `failure_reason` and continues with the
     next unit.
- **Checks** (`Reconcile`, set-based SQL per unit): `journal_unbalanced` (sum of postings is not 0),
  `journal_too_few_postings` (fewer than 2), `balance_mismatch` (account `balance` is not the normal-side sum of its
  postings), `negative_balance` (protected account below 0), `balance_chain_broken` (a posting's `balance_after` is
  not its predecessor's `balance_after`, found by `prev_posting_id`, plus its change), `reversal_mismatch` (a
  reversal's postings are not the exact negation of its original's). The predecessor is read under the account lock,
  so the chain is the order the balance changed in, which no timestamp guarantees under concurrent writers. An
  unbroken chain ends at the sum of the postings, so a last `balance_after` that differs from the account's balance
  is reported once, as `balance_mismatch`.
- **Alert.** For each unit not `ok`, the job logs one event at level `ERROR` with message
  `ledger reconciliation not ok` and fields `unit_id`, `schema`, `run_id`, `status`, `difference_count` (no names, no
  amounts). At the end it logs `ledger reconciliation finished` at `INFO` with counts. An alert rule
  fires on any `ledger reconciliation not ok` line, and a second rule fires when no `ledger reconciliation finished`
  line appears between 01:00 and 05:00 Asia/Jakarta; both notify Cendekia support's on-call contact (0002). Support
  follows the runbook `docs/runbooks/ledger-difference.md` (ST-11.7).
- The job never writes ledger journals and never locks accounts, so it does not block daytime postings.

### Property tests (in `engines/ledger`)

The engine's rules live in a pure core (`apply(state, journal) (state, error)`) that both `Book` and an in-memory model
use, so the properties run without a database; the integration tests then run the same generated sequences against
Postgres and compare.

| Property                                                                                                                                                           | Proves                 |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------- |
| P1 `Validate` accepts a journal if and only if it has 2–9,000 non-zero in-range postings on distinct accounts with exact sum 0                                     | FR-001, FR-002         |
| P2 After any sequence of accepted posts and reversals, every account balance equals the normal-side sum of its postings                                            | FR-010, FR-014, BR-003 |
| P3 After any sequence, the signed sum of all postings in the book is 0                                                                                             | FR-001, BR-001         |
| P4 No sequence makes a protected account negative; a refused journal leaves every balance unchanged                                                                | FR-003                 |
| P5 Reversing a journal returns every touched account to the balance it would have without the original; a second reversal and a reversal of a reversal are refused | FR-005, FR-007         |
| P6 `Balance(d)` equals `Balance(d - 1)` plus the changes dated `d`, for every day in the generated range                                                           | FR-010                 |
| P7 Posting the same `(Source, SourceRef)` twice with equal postings changes nothing the second time                                                                | FR-004                 |
| P8 Every posting's `BalanceAfter` equals the previous `BalanceAfter` plus its change                                                                               | FR-011, FR-014         |

## Threat model

| Asset                                             | Actor                                         | Abuse case                                                     | Control                                                                                                       |
| ------------------------------------------------- | --------------------------------------------- | -------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| Student balances (school's liability to children) | Staff member with a write role                | Edits a past deposit or deletes an embarrassing deduction      | No `UPDATE`/`DELETE` grant; append-only triggers for every role (BR-001); reconcile catches a bypass (FR-014) |
| Student balances                                  | Staff member                                  | Corrects their own mistake (or theft) without anyone seeing    | `Reverse` requires an approval with requester != approver (FR-006, BR-006); caller audits (BR-009)            |
| Student balances                                  | Staff member                                  | Back-dates a posting into a closed day to hide a cash shortage | Period lock checked under a share lock (FR-008, FR-009)                                                       |
| Cash custody balances                             | Two tellers, or a retrying client             | Double posting by double submit or race                        | `(source, source_ref)` uniqueness (FR-004); row locks in ID order (FR-012)                                    |
| Unit isolation                                    | Staff of unit A                               | Posts against an account of unit B by sending its ID           | RLS on every table; unit-including foreign keys (BR-005); account lookup returns `ErrAccountNotFound`         |
| Amount integrity                                  | Buggy caller                                  | Overflow makes an unbalanced journal sum to zero               | Bounded amounts and posting count (FR-001); P1 against exact arithmetic                                       |
| Balance cache                                     | Bug or manual SQL by an operator of the DB    | `balance` drifts from postings                                 | Nightly reconcile (FR-014) with alert (FR-015); `balance_after` chain                                         |
| Reconciliation results                            | Anyone wanting to hide a difference           | Deletes or rewrites a `difference` row                         | Append-only `ledger_reconciliation`; missing-run alert (NFR-003)                                              |
| Cross-tenant data                                 | Compromised reconcile job credentials         | Reads all units' ledgers                                       | Role has `SELECT` only, no personal data in ledger tables (holder IDs only), unit scope per transaction       |
| Evidence and scope                                | Signed source proof disappears at offboarding | Premature cleanup                                              | Scoped archive manifest, legal hold and append-only originals (FR-021).                                       |

## Acceptance Criteria

### AC-001: C1 happy path: a balanced journal posts and moves both balances

Covers: FR-001, BR-003
Given a unit with an open `custody_cash` account of a homeroom teacher (balance 0) and a `student_savings` account
(balance 0), when a caller posts a journal of +Rp10.000 on custody and −Rp10.000 on the student dated today, then
`Post` returns a journal ID, the custody balance is Rp10.000 (debit side), the student balance is Rp10.000 (credit
side), and both movements carry `BalanceAfter` 10000.

### AC-002: C2 validation: malformed journals write nothing

Covers: FR-002, FR-001
Given the accounts of AC-001, when a caller posts in turn a journal with one posting, a zero amount, an amount of
Rp1.000.000.000.000.001, the same account twice, and postings summing to Rp1, then `Post` returns
`ErrTooFewPostings`, `ErrZeroPosting`, `ErrAmountOutOfRange`, `ErrDuplicateAccount` and `ErrUnbalanced`, and the
tables hold no new row.

### AC-003: C6 money: a protected account never goes negative

Covers: FR-003, BR-004
Given a student account with balance Rp5.000, when a caller posts a journal debiting it Rp7.000, then `Post` returns an
`*InsufficientBalanceError` with `Balance` 5000 and `Shortfall` 2000, the balance stays Rp5.000, and the caller maps it
to `422 insufficient-balance`.

### AC-004: C5 concurrency: same source twice records once

Covers: FR-004
Given a posted journal with source `finance.teller_deposit` and source ref R, when the caller posts the same journal
again, then `Post` returns the first journal ID and writes nothing; when it posts source ref R with a different
amount, then it returns `ErrSourceConflict` and writes nothing.

### AC-005: C5 concurrency: parallel debits never overdraw

Covers: FR-012, FR-003
Given a student account with balance Rp100.000 on real Postgres, when 20 transactions each try to debit Rp10.000 at
the same time, then exactly 10 commit, 10 return `*InsufficientBalanceError`, none deadlocks, and the final balance is
Rp0.

### AC-006: C5 concurrency: overlapping journals in opposite order do not deadlock

Covers: FR-012, FR-013
Given accounts A and B, when one transaction posts A→B and another posts B→A at the same time 200 times, then every
pair completes with both committed or one returning `ErrBusy`, the database reports no deadlock, and reconciliation
finds no difference.

### AC-007: C1 happy path: an approved reversal negates the original on the open day

Covers: FR-005, BR-006
Given a deposit journal dated 2027-01-11 and the unit locked through 2027-01-11, when a caller reverses it on
2027-01-12 with reason "Salah input nominal setoran" and an approval from a principal different from the requester,
then a new journal with source `ledger.reversal` dated 2027-01-12 negates each posting, records reason, correction ID,
requester and approver, and both balances return to their earlier values.

### AC-008: C3 permission: a self-approved or unexplained reversal is refused

Covers: FR-006, BR-006
Given a posted journal, when a caller reverses it with requester equal to approver, then with a zero approver, then
with the reason "salah", then `Reverse` returns `ErrInvalidApproval` each time and writes nothing.

### AC-009: C6 money: a reversal cannot be repeated or reversed

Covers: FR-007
Given a journal J reversed by journal R, when a caller reverses J again, then `Reverse` returns `ErrAlreadyReversed`;
when it reverses R, then it returns `ErrReversalOfReversal`; nothing is written.

### AC-010: C6 money: a reversal that would leave a student negative is refused

Covers: FR-003, FR-005
Given a deposit of Rp10.000 to a student whose balance is now Rp4.000 after a deduction, when the deposit is
reversed, then `Reverse` returns `*InsufficientBalanceError` with `Shortfall` 6000 and writes nothing.

### AC-011: C2 validation: no posting into a locked day or the future

Covers: FR-008, BR-007
Given the unit locked through 2027-01-11 and today 2027-01-12, when a caller posts dated 2027-01-11, then `Post`
returns `ErrDayLocked`; dated 2027-01-13, then `ErrDateOutOfRange`; dated 2027-01-12, then it succeeds; and a reversal
dated 2027-01-13 returns `ErrDateOutOfRange`.

### AC-012: C5 concurrency: a daily close waits for a posting in flight

Covers: FR-009
Given a transaction that has posted dated 2027-01-12 but not committed, when another transaction calls
`LockThrough(2027-01-12)`, then the lock call waits until the posting commits and then succeeds; a later
`LockThrough(2027-01-11)` returns `ErrDateOutOfRange`; after the lock `OpenDay` returns 2027-01-13.

### AC-013: C11 reports: balance on a past day equals its postings

Covers: FR-010
Given postings on a student account of +Rp5.000 on 2027-01-11, +Rp3.000 on 2027-01-12 and −Rp2.000 on 2027-01-13,
when a caller asks `Balance` on 2027-01-10, 2027-01-11, 2027-01-12 and 2027-01-13, then it returns 0, 5000, 8000 and 6000.

### AC-014: C11 reports: movements page in a fixed order without gaps

Covers: FR-011
Given an account with 130 movements, when a caller pages through `Movements` with limit 50, then it gets 50, 50 and 30
items with no repeat and no gap, ordered by posted day, recorded time and posting ID descending, each `BalanceAfter`
matching the running balance, and `NextCursor` empty on the last page.

### AC-015: C1 happy path: nightly reconciliation of a clean unit

Covers: FR-014, NFR-001
Given two units with journals posted through the engine, when the `reconcile` job runs, then each unit gets one
`ledger_reconciliation` row with status `ok`, the counts of journals, accounts and postings checked, and zero
differences, and the job logs `ledger reconciliation finished`.

### AC-016: C11 reports: reconciliation finds a tampered balance and alerts

Covers: FR-014, FR-015, BR-010
Given a test database where a superuser has set one account's `balance` 1,000 higher than its postings, when the job
runs, then that unit's row has status `difference`, `difference_count` 1 with check `balance_mismatch`, expected and
actual amounts, the job logs `ledger reconciliation not ok` with the unit ID and no personal data, and the account's
balance is left unchanged.

### AC-017: C11 reports: a failing unit does not stop the others

Covers: FR-015
Given three units where reconciling the second fails (simulated timeout), when the job runs, then the second unit gets
a `failed` row with `failure_reason` "timeout", the first and third get `ok` rows, and one error event is logged.

### AC-018: C3 permission: reconciliation status for the unit's leaders only

Covers: FR-016
Also shows: UX-001.
Given a unit whose latest run is `ok`, when a treasurer calls `getLedgerReconciliation`, then it returns 200 with status
`ok`, `finishedAt` and counts, and the savings home shows "Semua cocok."; when a homeroom teacher or teller calls it,
then it returns `403 forbidden` and the line is not shown.

### AC-019: C4 tenancy: reconciliation status never shows another unit

Covers: FR-016, BR-005
Given units A (run `difference`) and B (never run), when a treasurer of B calls `getLedgerReconciliation` with
`X-Unit-ID` of B, then it returns `never_run`; with a forged `X-Unit-ID` of A, then it returns `403 no-membership`.

### AC-020: C3 permission: console run list for Cendekia staff only

Covers: FR-017
Also shows: UX-002.
Given runs for three units, when a console staff member lists runs with `status=difference`, then only `difference`
runs return newest first with their differences, and the read is audited with the staff member as actor; when a
school treasurer calls the same path, then it returns `403 forbidden`; a tampered `cursor` returns
`400 invalid-cursor`.

### AC-021: C7 audit: entries and reconciliation rows cannot be changed by anyone

Covers: BR-001, BR-008
Given posted journals and a reconciliation row, when the application role and then the table owner run `UPDATE`,
`DELETE` and `TRUNCATE` on `ledger_journal`, `ledger_posting` and `ledger_reconciliation`, then every statement fails
with `insufficient_privilege`; and the module boundary check fails a fixture module that inserts into `ledger_posting` from its own
SQL.

### AC-022: C4 tenancy: an entry cannot reference another unit's account

Covers: BR-005
Given accounts in units A and B, when a transaction scoped to A posts a journal naming B's account ID, then `Post`
returns `ErrAccountNotFound`; and a raw insert of such a posting with A's scope fails the unit-including foreign key.

### AC-023: C1 happy path: accounts are opened once per holder

Covers: FR-018, FR-019
Given no account for teacher T, when a caller calls `EnsureAccount(custody_cash, staff, T)` twice, then both calls
return the same ID and one row exists; when it calls `EnsureAccount(student_savings, staff, T)`, then it returns
`ErrInvalidAccount`.

### AC-024: C6 money: a closed account takes nothing and closes only at zero

Covers: FR-020
Given an account with balance Rp2.000, when a caller closes it, then `CloseAccount` returns `ErrBalanceNotZero`; after
its balance reaches 0 and it is closed, a posting to it returns `ErrAccountClosed`.

### AC-025: C6 money: amounts are integers everywhere

Covers: BR-002
Given the engine's source, its migration and the generated `openapi.yaml`, when the backend checks run, then a check
finds no `float32`, `float64`, `numeric`, `real`, `double precision` or `type: number` in them.

### AC-026: C1 happy path: property tests hold

Covers: NFR-006, FR-001, FR-003, FR-005, FR-010, FR-011
Given the properties P1–P8, when the backend tests run in CI, then each property passes with at least 1,000
generated cases.

### AC-027: C1 happy path: the job meets its window and the missing-run alert fires

Covers: NFR-002, NFR-003, NFR-005
Given a staging unit seeded with 500,000 postings, when the job runs, then that unit reconciles within 10 minutes; and
given a night where the job is disabled on staging, then the missing-run alert reaches the on-call contact by 05:15
Asia/Jakarta.

### AC-028: C1 happy path: posting latency within budget

Covers: NFR-004
Given the staging database seeded to the volume assumption, when a load test posts 1,000 journals of 61 postings, then
the 95th percentile of `Post` is at most 150 ms.

### AC-029: C7 audit: callers audit what the engine writes

Covers: BR-009
Given the finance deposit use case of 0001, when it posts a journal, then the same transaction holds the audit entry,
and a fault injected after `Post` and before commit leaves neither the journal nor the audit entry.

### AC-030: C7 audit: a durable ledger export survives offboarding

Covers: FR-021, BR-001, BR-005
Given a unit with a reversed journal, a signed original and a legal hold, when its custodian exports records for offboarding, then the archive contains both journal IDs, the source proof reference, unit scope and manifest integrity. A routine application role cannot change or dispose of the records after the handoff.

## Stories

| Story   | Title                                                                                                | Delivers                                                       | Depends on | Size |
| ------- | ---------------------------------------------------------------------------------------------------- | -------------------------------------------------------------- | ---------- | ---- |
| ST-11.0 | Contract: ledger Go API, `value.Date`, reconciliation operation stubs                                | Contract; generated clients                                    | —          | S    |
| ST-11.1 | Backend: post balanced entries (pure core, `Post`, `EnsureAccount`, tables)                          | AC-001, AC-002, AC-003, AC-004, AC-022, AC-023, AC-024, AC-025 | ST-11.0    | L    |
| ST-11.2 | Backend: reversing corrections (`Reverse`, open day with `NextPostingDay`, `LockThrough`)            | AC-007, AC-008, AC-009, AC-010, AC-011, AC-012                 | ST-11.1    | M    |
| ST-11.3 | Backend: `cendekia_reconcile` group role, nightly reconciliation job and status operations           | AC-015, AC-016, AC-017, AC-018, AC-019, AC-020                 | ST-11.1    | M    |
| ST-11.4 | Backend: concurrency, property and append-only tests on real Postgres                                | AC-005, AC-006, AC-021, AC-026, AC-029                         | ST-11.2    | M    |
| ST-11.5 | Backend: balances and movements reads; finance savings moved onto the ledger (migrations 0005, 0006) | AC-013, AC-014                                                 | ST-11.1    | M    |
| ST-11.6 | Web: reconciliation status line and console run list                                                 | AC-018, AC-020, UX-001, UX-002                                 | ST-11.0    | S    |
| ST-11.7 | Ops: schedule, reconcile job login role, alert rules, runbook `ledger-difference`                    | AC-027, AC-030                                                 | ST-11.3    | S    |
| ST-11.8 | Ops: posting latency load test on staging                                                            | AC-028                                                         | ST-11.5    | S    |

ST-11.7 changes infrastructure and a database role; Fariz approves and applies it.

## Rollout

- The engine has no flag of its own; it ships dark because no operation calls it until 0001's flows are on
  (`finance.teller_deposit` and the existing collective deposit flow behind entitlement).
- Environments: development, then staging with the backfill run against synthetic data and the reconcile job
  scheduled, then production before the first unit's go-live (ADR 0011).
- Reconcile alerts start on staging first; production alerts are on before the first real deposit.
- Roll back: the code switch (step 3 of the migration plan) is reverted by redeploying the previous image, which still
  reads `savings_account.balance`; migrations 0005 and 0006 only add, so they stay. After step 4 there is no rollback
  to the legacy tables.
- A locked day stays locked whatever a flag does. Turning off the daily close (0012) stops new closes only; every
  caller keeps taking its posting date from `OpenDay`, never from today's date, so postings resume on the next open
  day without reopening a closed one.

## Open Questions

- [NON-BLOCKING] Should a reconciliation difference automatically stop new postings for the affected unit until
  support clears it? Default assumed: no; alert only, support follows the runbook within the support hours of 0002.
- [NON-BLOCKING] Who besides Fariz receives reconciliation alerts during the Pilot? Default assumed: Fariz's email and
  phone as the only on-call contact (0002).
- [NON-BLOCKING] NFR-002 to NFR-006 thresholds are proposed in this draft. Default assumed: accepted at approval and
  re-measured after the first month of the Pilot.

- [NON-BLOCKING] Confirm each unit’s finance archive custodian, applicable fiscal trigger and Indonesian storage arrangements under the approved 0009 schedule.

- [NON-BLOCKING] Release v0.3.0, for 0019. The fee and contribution posting contracts are built with spec 0019.
- [NON-BLOCKING] Release v0.3.0, for 0020. The gateway posting contracts are built with spec 0020.

## Changes

- 2026-12-05: first draft, from 0001/R4, R10, R12, R14 and ROADMAP EP-11.

- 5 December 2026: aligned with specs 0001 and 0012 (reversal signature, posting policy and kernel story ownership).

- 5 December 2026: closed real-world gaps from external-systems (durable scoped ledger evidence and offboarding under the retention schedule).

- 5 December 2026: declared full data layouts (legacy source and account ownership for the ledger backfill).

- 6 December 2026: declared contracts requested by later specs (0019, 0020).

- 15 December 2026: kinds `deposit_clearing` and `opening_balance` added (0001 F5, 0008 onboarding); BR-004 counts
  eight kinds.

- 15 December 2026: `ledger_posting.created_at` defaults to `clock_timestamp()`, so the `balance_chain_broken` check reads postings in the order they changed the balance (found by the sixteen-writer test).

- 15 December 2026: a last `balance_after` that differs from the account's balance is one `balance_mismatch`, not also a broken chain, so AC-016 reports one difference.

- 15 December 2026: `ledger_posting.prev_posting_id` links each posting to the account's previous one under the account lock, and `balance_chain_broken` follows those links instead of `created_at` order; the final write is bounded by `statement_timeout` too, so a journal insert that waits twice stays within the 5-second budget; the restore of the caller's settings has its own short deadline. Direct writers are held to what Book writes: a posting carries its journal's day (foreign key), a journal day stays within what `value.Date` reads, and `ledger_posting_applied` refuses at commit a journal whose postings did not move the account balances.

- 25 December 2026: added the kind `fee_unallocated` and the source `finance.fee_reallocation`, which hold fee money between a corrected and a right bill (0019/FR-012).

- 26 December 2026: added the kind `pocket_money` and the `canteen` sources (0070). `canteen` is the second module with these tables in its own schema.
- 26 December 2026: added the six `coop` kinds, the holder kind `member` and the `coop` sources (0071). `coop_result` is the second kind that may be negative, because a cooperative can make a loss.

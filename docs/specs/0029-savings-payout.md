# 0029. Savings payout

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.5.0
Epics: EP-36
Modules: finance (savings), engines/ledger, apps/frontend/web
Depends on: 0001 (accounts, receipts), 0005 (roles, relations), 0006 (entitlement, flags), 0007 (students, guardians, PIN, status events), 0009 (audit), 0010 (`finance.payout_dates`, numbering), 0011 (ledger), 0012 (custody, posting date, day close), 0013 (debit requests, desk approval pattern, leaver withdrawals), 0014 (reports), 0015 (notifications), 0025 (guardian sign-in, for the app channel only), 0027 (task inbox)
Integrates with: 0021 (exit-export dataset), 0028 (registers the rollover check it calls)
Updated: 2026-12-07

## Summary for approval

- **Decides:** a unit pays out student savings on the dates of its `finance.payout_dates` policy, one batch per class
  group. The treasurer prepares the batch and the principal, never the same person, approves it (BR-003); that
  second-person batch approval is this spec's maker-checker and stands in for 0013's per-withdrawal treasurer
  authorization ([ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Approvals). Each line pays the account's whole balance at the desk only with the guardian's own PIN, or
  a code the guardian created in the app, from a named custody account. A balance not collected stays owed to the
  student. Students who leave are not paid here: 0013 freezes their account and pays the balance through its
  withdrawal flow (ADR 0020 Leavers), and this spec cancels any payable line of a leaver.
- **Leaves out:** closure payouts for leavers (0013 owns them); partial payouts; bank transfers; carrying a balance
  to another unit; guardian notices outside the app.
- **Assumed defaults a reviewer may strike:** whole balance only; cash only; payout at the leaving unit; unclaimed
  balances stay owed indefinitely; guardians only, never an adult student; codes of 10 base32 characters valid
  10 minutes.
- **Risks:** a payout day moves a lot of cash through the desk (custody checks and the day close of 0012); the app
  channel waits on 0025's guardian sign-in in production.
- **Release split:** every story is v0.5.0. A Lebaran 2027 payout, if the Pilot chooses one, is done per student
  with 0013 withdrawals in v0.2.x (ROADMAP D3).

## Objective

When a unit pays out student savings, on the dates its policy names or when a student leaves, every rupiah reaches a
guardian who confirms receipt with their own credential, and every rupiah not collected stays owed to the student.
The treasurer prepares one payout batch per class group, the principal approves it, and a teller or treasurer pays
each guardian at the desk out of a named custody account. A student who graduates, withdraws or transfers out is
paid through 0013's withdrawal flow, not through a batch (ADR 0020 Leavers). This replaces old requirement R11 of spec 0001
(see the mapping table in 0001). Success: in the first payout at the Pilot, the sum of paid lines of every batch
equals the ledger's payout postings for that batch, unclaimed lines equal the balances still held, and the day
closes of the payout days show zero unexplained differences.

## Evidence and assumptions

- Evidence: old 0001/R11 asked for batch payout with guardian confirmation against the fraud case "payout not given
  to the guardian" (0001, fraud table and mapping table).
- Evidence: payout dates are policy, registered as `finance.payout_dates` (`dates`, 0–12 dates, ascending, unique,
  money: maker-checker) for this spec (0010 policy registry).
- Evidence: the Pilot has not chosen between a payout before Lebaran and one at year end (ROADMAP D3; 0001 Open
  Questions); this spec builds for either.
- Evidence: a savings balance changes only by deposits, approved corrections and the debits of 0013 and payouts of
  this spec (0001/BR-002); balances never go negative (0011/FR-003, 0013/BR-004).
- Evidence: the day close's expected amount already counts payouts from the safe from v0.5.0 (0012/BR-011), and the
  unit report's closing formula subtracts payouts (0014/BR-002).
- Evidence: guardians approve at the teller desk with a 6-digit PIN verified by people, five failures lock for 30
  minutes (0007/FR-046–FR-049); the app channel arrives with the mobile app (0025, v0.4.0).
- Evidence: people publishes `people.student_status_changed` (graduated, withdrawn, reinstated) and
  `people.student_transferred` (`out`) with the status entry ID (0007 Events).
- Evidence: ADR 0020 Leavers (a leaver's account is frozen and paid through 0013's withdrawal) and Approvals
  (guardian PIN, and a second person for larger amounts or a batch).
- Assumption: a payout pays the account's whole balance at the moment of payment. If wrong: a partial amount field
  is added to `payPayoutLine` (minor contract change; see Open Questions).
- Assumption: payouts are paid in cash at a desk at school. If wrong: a bank-transfer channel needs a slip reference
  and a bank custody account as the paying account (Open Questions).
- Assumption: a homeroom teacher does not hand out payout cash in class, because 0012 has no cash float from the safe
  to a teacher. If wrong: a float operation is added to 0012 first.

## Non-Goals

- Paying a student who left: 0013 freezes the account and pays the balance through its withdrawal flow (ADR 0020 Leavers).
- Moving a balance to another unit's account when a student transfers within the foundation: the leaving unit pays
  out; a deposit at the new unit starts the new balance (Open Questions).
- Interest, profit share or a payout fee (0001/BR-002).
- Writing off, forfeiting or moving an unclaimed balance to school revenue: no operation exists (BR-004).
- Guardian notices by email or WhatsApp about payout dates: communication (0023); this spec notifies staff in the
  app and hands the guardian a printed receipt.
- Guardian sign-in itself: 0025. This spec only defines the confirmation code the signed-in guardian creates.
- Payout reports beyond the batch and unit summary: 0014 already carries `payoutAmount`.

## Requirements

Batches

- FR-001: When a treasurer creates a scheduled payout batch with a class group and a payout date, the system shall create it in status `draft` with one `pending` line per student enrolled in the class group on the creation day whose savings account is `active` with a balance above zero and has no other payable line, and return the other students as skipped with the reason `zero_balance`, `account_frozen`, `account_closed`, `no_account` or `payout_pending`.
- FR-002: If the payout date is not in the unit's `finance.payout_dates` policy in force on the creation day, is before today in Asia/Jakarta, or the class group already has a scheduled batch for that date that is not `cancelled`, then the system shall refuse the batch with `payout-date-not-in-policy`, `payout-date-past` or `payout-batch-exists`.
- FR-003: If no student of the class group would get a line, then the system shall refuse the batch with `no-payable-accounts` and create nothing.
- FR-004: When a principal other than the creator approves a `draft` batch whose payout date is still in the policy in force on the approval day, the system shall set it to `open`; otherwise it shall refuse with `same-person-refused` or `payout-date-not-in-policy`.
- FR-005: When a treasurer cancels a `draft` batch, or an `open` batch with no `paid` line, with a reason, the system shall set the batch and its payable lines to `cancelled`; if a line is `paid`, then it shall refuse with `payout-batch-has-payments`.
- FR-006: When a treasurer closes an `open` scheduled batch on or after its payout date, the system shall set it to `closed` and every `pending` line to `unclaimed`; before the payout date it shall refuse with `payout-not-yet-due`.

Paying at the desk

- FR-007: When a teller (from their own custody account) or a treasurer (from the safe) pays a payable line with a guardian of the student and that guardian's PIN, the system shall verify the PIN through people with purpose `finance.payout`, post the account's whole balance from the student's savings to the paying custody account on the posting date of 0012/FR-018, issue a numbered receipt, record the guardian and channel, and set the line to `paid`.
- FR-008: If the line is not `pending` or `unclaimed`, its batch is not `open` or `closed`, or the posting date is before the batch's payout date, then the system shall refuse with `payout-line-not-payable` or `payout-not-yet-due` and post nothing.
- FR-009: If the PIN is incorrect, not set or locked, or the guardian is not actively linked to the student, then the system shall refuse with `pin-incorrect`, `pin-not-set`, `pin-locked` (with `Retry-After`) or `guardian-not-linked`, record a failed attempt for an incorrect, unset or locked PIN, and post nothing.
- FR-010: If at payment the account is `frozen` or `closed`, its balance is zero, it has a debit request in `pending_approval` (0013), or the paying custody account holds less cash than the balance, then the system shall refuse with `account-frozen`, `account-not-active`, `nothing-to-pay`, `debit-request-pending` or `insufficient-cash` and post nothing.
- FR-011: When a user with read access requests a `paid` line as `application/pdf`, the system shall return the payout receipt with the unit letterhead, receipt number, student, class group, amount, posting date, channel, guardian's name and desk staff member.
- FR-012: While the flag `finance.payout_app_confirmation` is on, when a signed-in guardian of the student asks for a confirmation code for a payable line that is due, the system shall return a single-use code of 10 base32 characters valid for 10 minutes and bound to that line and guardian; a new code replaces the guardian's earlier unused code for the line.
- FR-013: When the desk pays a line with channel `guardian_app` and a code, the system shall accept the code only if it is unused, unexpired and bound to that line, mark it used, take the guardian from the code, and apply FR-007 without a PIN; otherwise it shall refuse with `confirmation-code-invalid`, and with `confirmation-channel-unavailable` while the flag is off.
- FR-014: If five consecutive wrong codes are submitted for one line, then the system shall invalidate every unused code of that line.

Students who leave

- FR-015: When people publishes that a student graduated or withdrew, or transferred out, the system shall, once per status entry, cancel the payable (`pending` or `unclaimed`) line of the student's account with reason `student_left`, post nothing, and leave the balance to 0013's leaver withdrawal (ADR 0020 Leavers).
- FR-016: When a line is paid, the system shall leave the savings account `active` with a zero balance; this spec never closes or freezes an account.
- FR-017: If the account of a payable line is `frozen` because its student left, then the system shall refuse payment with `account-frozen` and show where the balance is paid instead (UX-003).
- FR-018: When a treasurer cancels a single payable line with a reason, the system shall set it to `cancelled` and post nothing; the balance stays owed to the student (BR-004).

Reading, reconciliation and cross-cutting

- FR-019: When a user lists batches or lines, the system shall return those the caller may read under the 0005 relations, with each batch's counts and totals of paid, pending, unclaimed and cancelled lines, where pending and unclaimed totals are the accounts' current balances.
- FR-020: When a user asks for the unit's payout summary, the system shall return the count and current balance total of `pending` and `unclaimed` lines and the count and paid total of lines paid in the requested period.
- FR-021: When a user requests an `open` or `closed` batch as `application/pdf`, the system shall return the payout list with the letterhead, class group, payout date, and per line the student, the current balance, and status.
- FR-022: When the nightly reconciliation of 0011 runs, the system shall check for every batch that the sum of `paidAmount` of its `paid` lines equals the sum of ledger postings with source `finance.payout` whose source reference is one of its lines, and report any difference as a reconciliation difference.
- FR-023: When the savings task list or the task inbox (0027) is read, the system shall add a `payout_batch_approval` task for each `draft` batch for the principals who did not create it, and a `payout_unclaimed` task for the treasurers for each `closed` batch with an `unclaimed` line.
- FR-024: When roster asks for rollover checks (0028), the system shall return a warning with the count and balance total of students the rollover would graduate whose savings balance is above zero (to be paid through 0013's leaver withdrawal), and a warning with the count of those students with a debit request in `pending_approval`.
- FR-025: When any write of this spec commits, the system shall record an audit entry in the same transaction with actor, role, unit, action (the permission), target, source and old and new values; a failed PIN or code attempt shall be audited without the PIN or code.
- FR-026: If the unit's `finance` entitlement is off, then the system shall refuse every operation with `module-not-active`; if it has lapsed, then it shall serve reads and refuse writes with `module-read-only`; event-driven line cancellation (FR-015) still runs while lapsed.
- FR-027: When a write is retried with the same `Idempotency-Key` and body, the system shall return the first response with `Idempotent-Replayed: true` and post nothing again; with a different body, `idempotency-key-reused`.

### User experience requirements

- UX-001: The batch screen lists the lines in roster order with the current balance and status chips "Menunggu", "Dibayar", "Belum diambil", "Dibatalkan", and a total row; "Cetak daftar" prints the payout list.
- UX-002: The desk pay screen shows the student, class group, amount to pay and the paying account ("Kas Anda" or "Brankas"), then hands the device to the guardian with "Serahkan perangkat kepada wali murid" and a masked 6-digit field labelled "PIN wali"; the staff member never sees the digits.
- UX-003: A wrong PIN shows "PIN salah. Sisa percobaan: {n}."; a lock shows "PIN terkunci sampai {jam}." in the unit's time zone; `debit-request-pending` shows "Masih ada permintaan potongan yang menunggu. Selesaikan dulu sebelum pembayaran."; `account-frozen` for a student who left shows "Siswa sudah keluar. Sisa tabungan dibayarkan lewat penarikan."
- UX-004: An unclaimed line shows "Belum diambil, tetap menjadi hak siswa" and stays payable from the same screen.
- UX-005: When the pay request fails on the network, the form keeps its values, shows "Belum terkirim. Coba lagi." and retries with the same `Idempotency-Key`; the PIN field is cleared and must be typed again.
- UX-006: Every screen of this spec works at 360 CSS pixels wide, by keyboard and screen reader, in plain Indonesian, without colour as the only signal.

## Business Rules

- BR-001: A payout pays the account's whole balance at the moment of payment, as one journal from the student's `student_savings` account to the paying `custody_cash` account; every journal balances.
- BR-002: No staff member records a guardian's receipt without that guardian's credential: the PIN at the desk or a code the guardian created in the app.
- BR-003: The principal who approves a batch is never its creator (`422 same-person-refused`, 0005). This approval by a second person is the maker-checker for every line of the batch, in place of 0013's per-withdrawal treasurer authorization (ADR 0020 Approvals); the guardian's credential is still required for each line (BR-002).
- BR-004: An unpaid line never moves money; its balance stays in the student's savings account, owed to the student, until a guardian collects it.
- BR-005: An account has at most one payable (`pending` or `unclaimed`) line.
- BR-006: This spec never pays a student who left and never closes an account; leavers are paid and their accounts closed by 0013 and 0001 (ADR 0020 Leavers).
- BR-007: Paid and cancelled lines, payout receipts, PIN failures and used codes are never updated or deleted.
- BR-008: The PIN and confirmation codes are never stored in clear, logged, audited, sent in events or echoed.
- BR-009: Amounts are integer rupiah. A payout line pays at most Rp1.000.000.000.000, the `PositiveRupiah` limit
  shared with 0012.

## Quality Requirements

- NFR-001: Reconciliation: 0 differences between paid lines and `finance.payout` postings per batch, every night (set by: ROADMAP v0.5.0 "payout batches reconcile").
- NFR-002: Payout receipt and payout list PDFs (up to 60 lines) render in at most 2 seconds at p95 (set by: conventions.md, "Files, documents and long work").
- NFR-003: End-to-end `payPayoutLine` latency is at most 1 second at p95 under the normal load profiles defined
  in [0030](0030-scale-and-help-centre.md) (set by: 0030/NFR-001).
- NFR-004: A leaver's payable line is cancelled within 60 seconds of the people status change commit at p95 (set by: this spec, matching 0007/NFR-004).
- NFR-005: A confirmation code is valid for 10 minutes and carries 50 random bits (set by: this spec; Open Questions).

## Contract

Paths are relative to `/api/v1/finance`. The shared schemas `Id`, `Date`, `Instant`, `Version`, `Rupiah`,
`PositiveRupiah`, `Text200`, `Reason`, `Cursor` and the page shape are those of
[spec 0012](0012-cash-custody-and-daily-close.md#schemas). As in 0012, every state-changing POST on an existing
resource takes `If-Match`. Idempotency keys of money operations are kept for good.

### Operations (`finance`)

| Operation                      | Method and path                                                | Permission                                                      | Idempotency   | Success | Errors (codes)                                                                                                                                                                                                                                                                                                                                                         | Covers                                                         |
| ------------------------------ | -------------------------------------------------------------- | --------------------------------------------------------------- | ------------- | ------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------- |
| `listPayoutBatches`            | `GET /savings/payout-batches`                                  | `finance.payout.read` (homeroom: own class)                     | —             | 200     | —                                                                                                                                                                                                                                                                                                                                                                      | FR-019                                                         |
| `createPayoutBatch`            | `POST /savings/payout-batches`                                 | `finance.payout_batch.create`                                   | key           | 201     | `payout-date-not-in-policy`, `payout-date-past`, `payout-batch-exists`, `no-payable-accounts`                                                                                                                                                                                                                                                                          | FR-001–FR-003, BR-005                                          |
| `getPayoutBatch`               | `GET /savings/payout-batches/{payoutBatchId}`                  | `finance.payout.read` (homeroom: own class)                     | —             | 200     | `payout-batch-not-printable` (PDF only)                                                                                                                                                                                                                                                                                                                                | FR-019, FR-021, NFR-002                                        |
| `approvePayoutBatch`           | `POST /savings/payout-batches/{payoutBatchId}/approve`         | `finance.payout_batch.approve` (holder-not)                     | If-Match      | 200     | `payout-batch-not-draft`, `same-person-refused`, `payout-date-not-in-policy`                                                                                                                                                                                                                                                                                           | FR-004, BR-003                                                 |
| `cancelPayoutBatch`            | `POST /savings/payout-batches/{payoutBatchId}/cancel`          | `finance.payout_batch.cancel`                                   | If-Match      | 200     | `payout-batch-has-payments`, `payout-batch-not-cancellable`                                                                                                                                                                                                                                                                                                            | FR-005                                                         |
| `closePayoutBatch`             | `POST /savings/payout-batches/{payoutBatchId}/close`           | `finance.payout_batch.close`                                    | If-Match      | 200     | `payout-batch-not-open`, `payout-not-yet-due`                                                                                                                                                                                                                                                                                                                          | FR-006, BR-004                                                 |
| `listPayoutLines`              | `GET /savings/payout-lines`                                    | `finance.payout.read` (homeroom: own class)                     | —             | 200     | —                                                                                                                                                                                                                                                                                                                                                                      | FR-019                                                         |
| `getPayoutLine`                | `GET /savings/payout-lines/{payoutLineId}`                     | `finance.payout.read` (homeroom: own class)                     | —             | 200     | `not-paid` (PDF only)                                                                                                                                                                                                                                                                                                                                                  | FR-011, NFR-002                                                |
| `payPayoutLine`                | `POST /savings/payout-lines/{payoutLineId}/pay`                | `finance.payout_line.pay`                                       | key, If-Match | 200     | `payout-line-not-payable`, `payout-not-yet-due`, `pin-incorrect`, `pin-not-set`, `pin-locked`, `guardian-not-linked`, `account-frozen`, `account-not-active`, `nothing-to-pay`, `debit-request-pending`, `insufficient-cash`, `confirmation-code-invalid`, `confirmation-channel-unavailable`, `custody-account-not-yours`, `amount-above-payout-limit`, `ledger-busy` | FR-007–FR-010, FR-013, FR-016, BR-001, BR-002, BR-009, NFR-003 |
| `cancelPayoutLine`             | `POST /savings/payout-lines/{payoutLineId}/cancel`             | `finance.payout_line.cancel`                                    | If-Match      | 200     | `payout-line-not-payable`                                                                                                                                                                                                                                                                                                                                              | FR-018                                                         |
| `createPayoutConfirmationCode` | `POST /savings/payout-lines/{payoutLineId}/confirmation-codes` | `finance.payout_confirmation_code.create` (guardian: own child) | key           | 201     | `payout-line-not-payable`, `payout-not-yet-due`, `confirmation-channel-unavailable`                                                                                                                                                                                                                                                                                    | FR-012, NFR-005                                                |
| `getPayoutSummary`             | `GET /savings/payout-summary`                                  | `finance.payout.read`                                           | —             | 200     | `period-invalid`                                                                                                                                                                                                                                                                                                                                                       | FR-020                                                         |

`getPayoutBatch` returns JSON, or the payout list with `Accept: application/pdf` when the batch is `open` or
`closed`. `getPayoutLine` returns JSON, or the receipt with `Accept: application/pdf` when the line is `paid`. The
paying custody account is not a request field: a teller pays from their own staff custody account (created on first
use as in 0012/FR-002), a treasurer from the safe; `custody-account-not-yours` is returned when a teller without an
active custody account calls with a balance to pay that would need one. Keys of `createPayoutConfirmationCode` are
kept 7 days (not a money move).

Permission seed for 0005. Sync the line-cancel and confirmation-code permissions with the draft matrix
when seeding these grants:

| Permission                                | op  | tre | tel | hrt | pri | brd | con | guardian (0025) | Relation and notes                   |
| ----------------------------------------- | --- | --- | --- | --- | --- | --- | --- | --------------- | ------------------------------------ |
| `finance.payout.read`                     | —   | Y   | Y   | own | Y   | Y   | —   | —               | class                                |
| `finance.payout_batch.create`             | —   | Y   | —   | —   | —   | —   | —   | —               | maker                                |
| `finance.payout_batch.approve`            | —   | —   | —   | —   | Y   | —   | —   | —               | holder-not (checker, BR-003)         |
| `finance.payout_batch.cancel`             | —   | Y   | —   | —   | —   | —   | —   | —               | batches                              |
| `finance.payout_line.cancel`              | —   | Y   | —   | —   | —   | —   | —   | —               | single lines                         |
| `finance.payout_batch.close`              | —   | Y   | —   | —   | —   | —   | —   | —               |                                      |
| `finance.payout_line.pay`                 | —   | Y   | Y   | —   | —   | —   | —   | —               | operates the desk; guardian confirms |
| `finance.payout_confirmation_code.create` | —   | —   | —   | —   | —   | —   | —   | own             | own child (0005/FR-010)              |

Query parameters (all lists: `limit`, `cursor`):

- `listPayoutBatches`: `status` (repeatable: `draft`, `open`, `closed`, `cancelled`), `classGroupId`,
  `payoutDateFrom`, `payoutDateTo`. Order: `payoutDate` descending, then `id` descending.
- `listPayoutLines`: `batchId`, `status` (repeatable), `accountId`, `studentId`. Order:
  `createdAt`, then `id` (lines of a batch are created in roster name order, 0007 `StudentsIn`). Default limit 100
  when `batchId` is given.
- `getPayoutSummary`: `from`, `to` (inclusive, `format: date`, at most 366 days apart; default the first day of the
  current month and today); `period-invalid` otherwise (0014's code).

### Schemas

```yaml
components:
  schemas:
    PayoutBatchStatus: { type: string, enum: [draft, open, closed, cancelled] }
    PayoutLineStatus: { type: string, enum: [pending, paid, unclaimed, cancelled] }
    PayoutChannel: { type: string, enum: [teller_pin, guardian_app] }
    PayoutLineCancelReason:
      { type: string, enum: [batch_cancelled, cancelled_by_treasurer, student_left] }
    PayoutSkipReason:
      type: string
      enum: [zero_balance, account_frozen, account_closed, no_account, payout_pending]
    PayoutTotals:
      type: object
      additionalProperties: false
      required: [count, amount]
      properties:
        count: { type: integer, format: int32, minimum: 0 }
        amount: { $ref: "#/components/schemas/Rupiah" }
    PayoutBatch:
      type: object
      additionalProperties: false
      required:
        [
          id,
          classGroupId,
          payoutDate,
          status,
          lineCount,
          paid,
          pending,
          unclaimed,
          cancelled,
          createdBy,
          createdAt,
          version,
        ]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        classGroupId: { $ref: "#/components/schemas/Id" }
        payoutDate: { $ref: "#/components/schemas/Date" }
        status: { $ref: "#/components/schemas/PayoutBatchStatus" }
        lineCount: { type: integer, format: int32, minimum: 1, maximum: 60 }
        paid: { $ref: "#/components/schemas/PayoutTotals" }
        pending:
          {
            $ref: "#/components/schemas/PayoutTotals",
            description: Amount is the current balances.,
          }
        unclaimed:
          {
            $ref: "#/components/schemas/PayoutTotals",
            description: Amount is the current balances.,
          }
        cancelled: { $ref: "#/components/schemas/PayoutTotals", description: Amount is 0. }
        createdBy: { $ref: "#/components/schemas/Id", description: AccountID of the treasurer. }
        createdAt: { $ref: "#/components/schemas/Instant" }
        approvedBy: { $ref: "#/components/schemas/Id" }
        approvedAt: { $ref: "#/components/schemas/Instant" }
        closedAt: { $ref: "#/components/schemas/Instant" }
        cancelReason: { $ref: "#/components/schemas/Reason" }
        version: { $ref: "#/components/schemas/Version" }
    PayoutSkip:
      type: object
      additionalProperties: false
      required: [studentId, reason]
      properties:
        studentId: { $ref: "#/components/schemas/Id" }
        accountId: { $ref: "#/components/schemas/Id" }
        reason: { $ref: "#/components/schemas/PayoutSkipReason" }
    CreatePayoutBatchRequest:
      type: object
      additionalProperties: false
      required: [classGroupId, payoutDate]
      properties:
        classGroupId: { $ref: "#/components/schemas/Id" }
        payoutDate: { $ref: "#/components/schemas/Date" }
    CreatePayoutBatchResponse:
      type: object
      additionalProperties: false
      required: [batch, skipped]
      properties:
        batch: { $ref: "#/components/schemas/PayoutBatch" }
        skipped: { type: array, maxItems: 60, items: { $ref: "#/components/schemas/PayoutSkip" } }
    CancelRequest:
      type: object
      additionalProperties: false
      required: [reason]
      properties:
        reason: { $ref: "#/components/schemas/Reason" }
    PayoutLine:
      type: object
      additionalProperties: false
      required: [id, batchId, accountId, studentId, status, snapshotBalance, createdAt, version]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        batchId: { $ref: "#/components/schemas/Id" }
        accountId: { $ref: "#/components/schemas/Id" }
        studentId: { $ref: "#/components/schemas/Id" }
        status: { $ref: "#/components/schemas/PayoutLineStatus" }
        snapshotBalance:
          { $ref: "#/components/schemas/Rupiah", description: Balance when the line was created. }
        currentBalance:
          { $ref: "#/components/schemas/Rupiah", description: Present while pending or unclaimed. }
        payableFrom: { $ref: "#/components/schemas/Date" }
        paidAmount: { $ref: "#/components/schemas/PositiveRupiah" }
        postingDate: { $ref: "#/components/schemas/Date" }
        receiptNumber: { type: string, maxLength: 40 }
        channel: { $ref: "#/components/schemas/PayoutChannel" }
        guardianId: { $ref: "#/components/schemas/Id" }
        deskStaffId: { $ref: "#/components/schemas/Id" }
        paidFromAccountId: { $ref: "#/components/schemas/Id", description: The custody account. }
        paidAt: { $ref: "#/components/schemas/Instant" }
        cancelReasonCode: { $ref: "#/components/schemas/PayoutLineCancelReason" }
        cancelReason: { type: string, maxLength: 200, pattern: "^[^\\x00-\\x1f]*$" }
        createdAt: { $ref: "#/components/schemas/Instant" }
        version: { $ref: "#/components/schemas/Version" }
    PayPayoutLineRequest:
      type: object
      additionalProperties: false
      required: [channel]
      description: >
        teller_pin requires guardianId and pin and forbids confirmationCode; guardian_app requires confirmationCode
        and forbids guardianId and pin. A mismatch is validation-failed.
      properties:
        channel: { $ref: "#/components/schemas/PayoutChannel" }
        guardianId: { $ref: "#/components/schemas/Id" }
        pin: { type: string, pattern: "^[0-9]{6}$", writeOnly: true }
        confirmationCode: { type: string, pattern: "^[A-Z2-7]{10}$", writeOnly: true }
    PayoutConfirmationCode:
      type: object
      additionalProperties: false
      required: [code, payoutLineId, expiresAt]
      properties:
        code:
          {
            type: string,
            pattern: "^[A-Z2-7]{10}$",
            description: Shown once as digits and a QR code.,
          }
        payoutLineId: { $ref: "#/components/schemas/Id" }
        expiresAt: { $ref: "#/components/schemas/Instant" }
    PayoutSummary:
      type: object
      additionalProperties: false
      required: [from, to, pending, unclaimed, paidInPeriod]
      properties:
        from: { $ref: "#/components/schemas/Date" }
        to: { $ref: "#/components/schemas/Date" }
        pending: { $ref: "#/components/schemas/PayoutTotals" }
        unclaimed: { $ref: "#/components/schemas/PayoutTotals" }
        paidInPeriod: { $ref: "#/components/schemas/PayoutTotals" }
```

Pages: `PayoutBatchPage`, `PayoutLinePage` (`{ items, nextCursor }`, `items` at most 200).

### Errors

Reused codes, with the meaning of their owner spec: `same-person-refused`, `insufficient-cash`,
`custody-account-not-yours` (0012, 0013); `pin-incorrect`, `pin-not-set`, `pin-locked`, `guardian-not-linked`,
`account-not-active` (0013); `ledger-busy` (0011); `period-invalid` (0014).

`account-frozen` (409) is 0001's code and title; it applies when the account is `frozen` at payment (FR-010, FR-017).

| Code                               | Status | Title (shown to users)                                     | When                                                                      |
| ---------------------------------- | ------ | ---------------------------------------------------------- | ------------------------------------------------------------------------- |
| `payout-date-not-in-policy`        | 422    | Tanggal ini bukan tanggal pembayaran tabungan sekolah      | The date is not in `finance.payout_dates` in force (FR-002, FR-004)       |
| `payout-date-past`                 | 422    | Tanggal pembayaran sudah lewat                             | The payout date is before today (FR-002)                                  |
| `payout-batch-exists`              | 409    | Daftar pembayaran kelas ini untuk tanggal itu sudah ada    | A non-cancelled scheduled batch exists for the class group and date       |
| `no-payable-accounts`              | 422    | Tidak ada tabungan yang bisa dibayarkan di kelas ini       | Every student was skipped (FR-003)                                        |
| `payout-batch-not-draft`           | 409    | Daftar pembayaran ini sudah diproses                       | Approve on a batch that is not `draft`                                    |
| `payout-batch-has-payments`        | 409    | Sudah ada pembayaran; tutup daftar, jangan dibatalkan      | Cancel with a `paid` line (FR-005)                                        |
| `payout-batch-not-cancellable`     | 409    | Daftar pembayaran ini tidak bisa dibatalkan                | Cancel on a `closed` or `cancelled` batch                                 |
| `payout-batch-not-open`            | 409    | Daftar pembayaran ini tidak terbuka                        | Close on a batch that is not `open`                                       |
| `payout-batch-not-printable`       | 409    | Daftar pembayaran belum disetujui                          | PDF of a `draft` or `cancelled` batch                                     |
| `payout-not-yet-due`               | 409    | Tabungan baru bisa dibayarkan mulai {tanggal}              | Pay, code or close before the payout date (FR-006, FR-008)                |
| `payout-line-not-payable`          | 409    | Pembayaran ini sudah selesai atau dibatalkan               | The line is `paid` or `cancelled`, or its batch is `draft` or `cancelled` |
| `nothing-to-pay`                   | 409    | Saldo tabungan Rp0                                         | The balance is zero at payment (FR-010)                                   |
| `amount-above-payout-limit`        | 422    | Saldo melebihi batas pembayaran tabungan                   | The balance exceeds the maximum in BR-009.                                |
| `debit-request-pending`            | 409    | Masih ada permintaan potongan atau penarikan yang menunggu | A debit request of 0013 is `pending_approval` (FR-010)                    |
| `confirmation-code-invalid`        | 422    | Kode konfirmasi tidak berlaku                              | Unknown, used, expired or bound to another line (FR-013)                  |
| `confirmation-channel-unavailable` | 409    | Konfirmasi lewat aplikasi belum tersedia                   | `guardian_app` while `finance.payout_app_confirmation` is off             |
| `not-paid`                         | 409    | Pembayaran belum dilakukan                                 | Receipt PDF of a line that is not `paid`                                  |

### Events

| Event                           | Published when     | Payload                | Consumers                                                 |
| ------------------------------- | ------------------ | ---------------------- | --------------------------------------------------------- |
| `finance.payout_batch_created`  | A batch is created | `PayoutBatchChangedV1` | notify (0015): principals                                 |
| `finance.payout_batch_approved` | FR-004             | `PayoutBatchChangedV1` | notify (0015): the creating treasurer                     |
| `finance.payout_batch_closed`   | FR-006             | `PayoutBatchChangedV1` | 0014 reports                                              |
| `finance.payout_line_paid`      | FR-007             | `PayoutLinePaidV1`     | 0014 reports; notify (0015, guardian receipt email later) |

Declare new payload types in `finance/events.go` and write them to the outbox in the payout transaction. This spec
publishes no account status change; 0001 and 0013 own them.

Consumed from [0007](0007-school-structure-and-people.md#events):

| Event                           | Owner payload            | Apply when                                     |
| ------------------------------- | ------------------------ | ---------------------------------------------- |
| `people.student_status_changed` | `StudentStatusChangedV1` | `event` is `graduated` or `withdrawn` (FR-015) |
| `people.student_transferred`    | `StudentTransferredV1`   | `direction` is `out` (FR-015)                  |

Record `event.Once` by status entry ID in the same tenant transaction as the line cancellation. Field names are
0007's snake_case payload fields (`status_entry_id`, `event`, `direction`).

```yaml
components:
  schemas:
    PayoutBatchChangedV1:
      type: object
      required: [schema_version, unit_id, batch_id, class_group_id, status, payout_date, line_count]
      properties:
        schema_version: { type: integer, const: 1 }
        unit_id: { $ref: "#/components/schemas/Id" }
        batch_id: { $ref: "#/components/schemas/Id" }
        status: { $ref: "#/components/schemas/PayoutBatchStatus" }
        class_group_id: { $ref: "#/components/schemas/Id" }
        payout_date: { $ref: "#/components/schemas/Date" }
        line_count: { type: integer, format: int32, minimum: 1, maximum: 60 }
        unclaimed_count: { type: integer, format: int32, minimum: 0 }
    PayoutLinePaidV1:
      type: object
      required:
        [
          schema_version,
          unit_id,
          line_id,
          batch_id,
          account_id,
          student_id,
          amount,
          posting_date,
          channel,
          guardian_id,
          journal_id,
        ]
      properties:
        schema_version: { type: integer, const: 1 }
        unit_id: { $ref: "#/components/schemas/Id" }
        line_id: { $ref: "#/components/schemas/Id" }
        batch_id: { $ref: "#/components/schemas/Id" }
        account_id: { $ref: "#/components/schemas/Id" }
        student_id: { $ref: "#/components/schemas/Id" }
        amount: { $ref: "#/components/schemas/PositiveRupiah" }
        posting_date: { $ref: "#/components/schemas/Date" }
        channel: { $ref: "#/components/schemas/PayoutChannel" }
        guardian_id: { $ref: "#/components/schemas/Id" }
        paid_from_account_id: { $ref: "#/components/schemas/Id" }
        journal_id: { $ref: "#/components/schemas/Id" }
```

### Module contracts

#### Module contracts exposed

Finance implements `search.TaskSource` (0027) under module `finance` for the payout kinds in FR-023.

#### Release v0.5.0, for 0028

**Savings payout readiness.** Register this implementation of `roster.RolloverCheck` for FR-024.

```go
func (c *PayoutRolloverCheck) Check(ctx context.Context, plan roster.RolloverPlanView) ([]roster.CheckItem, error)
```

Check the plan's unit and graduates under current tenant scope. Run the check for units with savings history,
including lapsed units. Return a blocker when source inspection is unavailable. Missing registration or unverified
history blocks lock until the owner verifies there is no savings data to check. Verified positive balances with
integer rupiah totals and pending approvals remain FR-024 warnings. Graduates are paid through 0013's leaver
withdrawal after 0007 publishes their status change; this check only warns.

Inside finance, paying reuses 0013's desk pattern with the payout as the target:

```go
// PayoutConfirmation is a guardian's confirmation of receipt, from any channel.
type PayoutConfirmation struct {
	Channel     domain.PayoutChannel // teller_pin, guardian_app
	GuardianID  value.ID             // from the request (teller_pin) or the code (guardian_app)
	DeskStaffID value.ID
}

func (p *Payouts) PayLine(ctx context.Context, lineID value.ID, version int32, c PayoutConfirmation) (domain.PayoutLine, error)
```

Needs from other specs:

| Needs from      | What                                                                                                                                                                                                    | Used for       |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------- |
| ledger (0011)   | `const SourcePayout Source = "finance.payout" // 0029`, SourceRef = payout line ID                                                                                                                      | BR-001, FR-022 |
| platform (0002) | the `finance.payout_batch_total` step in the `reconcile` job's step table, run by finance reading `JournalBySource` (declared in 0002)                                                                  | FR-022         |
| people (0007)   | `Purpose` value `"finance.payout"` for `VerifyGuardianPINFor`; `ErrPINIncorrect{AttemptsLeft}` as requested by 0013                                                                                     | FR-007, FR-009 |
| setting (0010)  | `finance.receipt` series covers payout receipts (declared in spec 0010)                                                                                                                                 | FR-011         |
| access (0005)   | the permission rows above; the guardian role's `finance.payout_confirmation_code.create` with the own-child relation                                                                                    | Contract       |
| auth (0025)     | the guardian request scope and the own-child relation resolution for `createPayoutConfirmationCode`                                                                                                     | FR-012         |
| notify (0015)   | templates `payout_approval_requested` (principal: `unitName`, `classGroupName`, `payoutDate`), `payout_batch_approved` (`classGroupName`, `payoutDate`), `payout_unclaimed` (`classGroupName`, `count`) | C8 notices     |
| search (0027)   | task kinds `payout_batch_approval` and `payout_unclaimed` in the closed `TaskKind` enum (declared in 0027)                                                                                              | FR-023         |
| importer (0021) | exit-export dataset `finance.payout` (batches, lines, receipts; no PIN or code data), included in the full export                                                                                       | 0021/FR-001    |
| search (0027)   | `search.TaskSource` interface                                                                                                                                                                           | FR-023         |
| roster (0028)   | `roster.RolloverCheck`, `roster.RolloverPlanView`, `roster.CheckItem`                                                                                                                                   | FR-024         |

Consumed as defined: `setting.Policy(ctx, "finance.payout_dates", on, &[]value.Date)`
([0010 policy registry](0010-settings-and-numbering.md#policy-registry-pilot));
`setting.NextNumber(ctx, tx, "finance.receipt", on)`
([0010 number series registry](0010-settings-and-numbering.md#number-series-registry-pilot)); `roster.StudentsIn`,
`roster.ClassGroupOf` (0007); `people.GuardiansOf`,
`people.Student`, `people.Staff`, `people.VerifyGuardianPINFor` (0007); `access.Can`, `access.ClassGroupsOf`,
`access.CurrentStaff` (0005, 0001); `PostingCalendar.PostingDate` and the custody accounts (0012); the `Book`'s
`Post`, `Balance`, `CloseAccount`, `JournalBySource` (0011); `audit.Record` (0009); `entitlement.Check(ctx,
"finance", write)` (0006); `document.RenderPDF` with templates `finance/payout_receipt` and `finance/payout_list`;
`org.Letterhead` (0004); `notify.Enqueue` (0015).

## Data

Schema `finance`; every table follows 0012's rules (`unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`,
`ENABLE` and `FORCE ROW LEVEL SECURITY`, the tenancy policy, a grant to `cendekia_app`, foreign keys including
`unit_id`, append-only tables with `SELECT, INSERT` only and the `refuse_entry_change` trigger, an isolation test per
table).

- `payout_batch` (SELECT, INSERT, UPDATE): `id uuid PK`; `unit_id`; `class_group_id uuid NOT NULL`; `payout_date date NOT NULL`; `status text NOT NULL CHECK (status IN ('draft','open','closed','cancelled'))`; `line_count smallint NOT NULL CHECK (line_count BETWEEN 1 AND 60)`; `created_by uuid NOT NULL`; `created_at timestamptz NOT NULL DEFAULT now()`; `approved_by uuid`; `approved_at timestamptz`; `closed_by uuid`; `closed_at timestamptz`; `cancelled_by uuid`; `cancel_reason text CHECK (length(cancel_reason) BETWEEN 10 AND 200)`; `version int NOT NULL DEFAULT 1`; `CHECK ((kind = 'scheduled') = (class_group_id IS NOT NULL))`; `CHECK (approved_by IS DISTINCT FROM created_by OR approved_by IS NULL)` (BR-003); `CHECK (kind = 'scheduled' OR status IN ('open','closed'))`; `UNIQUE (unit_id, id)`. Unique partial index `(unit_id, class_group_id, payout_date) WHERE kind = 'scheduled' AND status <> 'cancelled'`; index `(unit_id, payout_date DESC, id DESC)`; index `(unit_id, status) WHERE status IN ('draft','open')`.
- `payout_line` (SELECT, INSERT, UPDATE): `id uuid PK`; `unit_id`; `batch_id uuid NOT NULL` FK with unit; `account_id uuid NOT NULL` FK with unit to `savings_account`; `student_id uuid NOT NULL`; `status text NOT NULL CHECK (status IN ('pending','paid','unclaimed','cancelled'))`; `cancel_reason_code text CHECK (cancel_reason_code IN ('batch_cancelled','cancelled_by_treasurer','student_left'))`; `cancel_entry_id uuid` (the status entry for `student_left`); `snapshot_balance bigint NOT NULL CHECK (snapshot_balance >= 0)`; `payable_from date NOT NULL`; `paid_amount bigint CHECK (paid_amount BETWEEN 1 AND 1000000000000)`; `journal_id uuid`; `receipt_number text CHECK (length(receipt_number) <= 40)`; `posting_date date`; `channel text CHECK (channel IN ('teller_pin','guardian_app'))`; `guardian_id uuid`; `desk_staff_id uuid`; `paid_from_account_id uuid` FK with unit to `custody_account`; `paid_at timestamptz`; `cancel_reason text CHECK (length(cancel_reason) <= 200)`; `created_at timestamptz NOT NULL DEFAULT now()`; `version int NOT NULL DEFAULT 1`; `CHECK ((status = 'paid') = (journal_id IS NOT NULL AND paid_amount IS NOT NULL AND receipt_number IS NOT NULL AND guardian_id IS NOT NULL AND channel IS NOT NULL))`. Unique partial index `(unit_id, account_id) WHERE status IN ('pending','unclaimed')` (BR-005); unique partial index `(unit_id, cancel_entry_id, account_id) WHERE cancel_entry_id IS NOT NULL`; `UNIQUE (unit_id, journal_id)`; `UNIQUE (unit_id, receipt_number)`; index `(unit_id, batch_id, created_at, id)`; index `(unit_id, status) WHERE status IN ('pending','unclaimed')`. A trigger refuses any update of a row whose status is `paid` or `cancelled` (BR-007).
- `payout_confirmation_code` (SELECT, INSERT, UPDATE): `id uuid PK`; `unit_id`; `line_id uuid NOT NULL` FK with unit; `guardian_id uuid NOT NULL`; `code_hash bytea NOT NULL` (HMAC-SHA-256 under a server-side key held outside the database); `expires_at timestamptz NOT NULL`; `used_at timestamptz`; `invalidated_at timestamptz`; `created_at timestamptz NOT NULL DEFAULT now()`. Unique `(unit_id, code_hash)`; unique partial index `(unit_id, line_id, guardian_id) WHERE used_at IS NULL AND invalidated_at IS NULL`. UPDATE is granted on `used_at` and `invalidated_at` only.
- `payout_attempt_failure` (SELECT, INSERT): `id uuid PK`; `unit_id`; `line_id uuid NOT NULL` FK with unit; `channel text NOT NULL CHECK (channel IN ('teller_pin','guardian_app'))`; `guardian_id uuid`; `desk_staff_id uuid NOT NULL`; `outcome text NOT NULL CHECK (outcome IN ('pin_incorrect','pin_locked','pin_not_set','code_invalid'))`; `at timestamptz NOT NULL DEFAULT now()`; index `(unit_id, line_id, at DESC)` (FR-014 counts consecutive `code_invalid` since the last success or invalidation). Written in its own transaction, so a refused payment still leaves the record.

Ledger: no new account kind; journals use the student's `student_savings` and the paying `custody_cash` accounts.
Migration: one migration on empty tables. No backfill: students who left before this spec shipped are already paid
through 0013.

## Behaviour

### Batch state machine

```mermaid
stateDiagram-v2
    [*] --> draft: createPayoutBatch
    draft --> open: approvePayoutBatch (principal, not creator)
    draft --> cancelled: cancelPayoutBatch
    open --> cancelled: cancelPayoutBatch, no paid line
    open --> closed: closePayoutBatch on or after payout date
    closed --> [*]
    cancelled --> [*]
```

### Line state machine

```mermaid
stateDiagram-v2
    [*] --> pending: batch created
    pending --> paid: payPayoutLine
    pending --> unclaimed: batch closed
    unclaimed --> paid: payPayoutLine
    pending --> cancelled: batch cancelled, cancelPayoutLine, student left
    unclaimed --> cancelled: cancelPayoutLine, student left
    paid --> [*]
    cancelled --> [*]
```

### Paying, in one transaction

Read the line `FOR UPDATE`, check `If-Match`, status and batch status; take the posting date (0012, `FOR SHARE` on
the posting calendar) and compare it to `payable_from`; for `teller_pin` check the guardian link and verify the PIN
(people commits the attempt in its own transaction); for `guardian_app` look up the code by hash `FOR UPDATE`; read
the savings account `FOR UPDATE` and check status and pending debit requests; read the balance and return `422 amount-above-payout-limit` if it exceeds BR-009; resolve the paying
custody account and check its cash; post the journal (source `finance.payout`, ref = line ID, memo without names);
take the receipt number; update the line; mark the code used; write the audit entry and the outbox events. A PIN or code failure rolls back and is then
recorded in `payout_attempt_failure` and the audit log. Two desks paying the same line: one succeeds, the other gets
`412 version-conflict` or `409 payout-line-not-payable`.

| Journal              | Debit                     | Credit                                       | Amount        |
| -------------------- | ------------------------- | -------------------------------------------- | ------------- |
| Payout paid (FR-007) | student `student_savings` | teller `custody_cash` or safe `custody_cash` | whole balance |

### A student leaves (FR-015)

For a `graduated` or `withdrawn` status change or a transfer `out`, in the handler's transaction: find the account
(`SavingsAccountOf`); if it has a payable line, set it `cancelled` with reason `student_left`. Nothing else changes
here: 0013 consumes the same events, freezes the account and pays the balance through its withdrawal flow. A
reinstatement does not restore the cancelled line; the treasurer adds the student to a later batch.

### Periodic work

No scheduler job of its own (0002 has exactly three). A code is checked against `expires_at` whenever it is used, so
expiry needs no job. The reconciliation check of FR-022 is the `finance.payout_batch_total` step of 0002's `reconcile` job at
00:30 (0002 step table).

## Threat model

Assets: student savings owed to families; cash in the safe and in tellers' custody; guardians' PINs and app codes;
the record of who received what.

| Abuse case                                                  | Control                                                                                                             |
| ----------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| Staff pay a line to themselves and pocket the cash          | Guardian PIN or a guardian-created code required (BR-002); no staff override exists                                 |
| Treasurer inflates a batch or targets accounts              | Amount is the ledger balance at payment, never typed; principal approves the batch (BR-003)                         |
| Teller records a payout but keeps the cash                  | The payout credits the teller's custody account, which the blind count and day close then miss (0012)               |
| A leaver's balance is quietly closed or forfeited           | Leavers are paid only through 0013 (BR-006); no write-off operation (BR-004); unclaimed totals in the summary       |
| Paying twice (double click, two desks)                      | `Idempotency-Key`, `If-Match`, row lock, one payable line per account (BR-005), journal unique per source ref       |
| Brute force of a PIN or code at the desk                    | 0007 lockout after 5 PIN failures; codes carry 50 bits, live 10 minutes and are invalidated after 5 misses (FR-014) |
| Code shown on a guardian's phone is photographed and reused | Single use, bound to one line and guardian, short expiry                                                            |
| Cross-unit read or pay                                      | RLS and the tenancy policy; a line of another unit is `404`                                                         |
| A homeroom teacher reads another class's payouts            | `finance.payout.read` with the class relation; others' lines are `404`                                              |
| Leaking PINs or codes in logs                               | `writeOnly` fields, secret audit changes, BR-008                                                                    |

## Acceptance Criteria

### AC-001: C1 happy path: treasurer creates a class batch on a policy date

Covers: FR-001, BR-005
Given `finance.payout_dates` is `[2027-03-05]`, class group 7A has 30 enrolled students of which 27 have balances
above zero, 2 have zero, and 1 is frozen, when the treasurer creates a batch for 7A and 2027-03-05, then the batch is
`draft` with 27 `pending` lines in roster order, and `skipped` lists 2 `zero_balance` and 1 `account_frozen`.

### AC-002: C2 validation: date outside policy, past date and duplicate batch

Covers: FR-002
Given the policy holds only 2027-03-05, when the treasurer creates a batch for 2027-03-06, then the response is `422
payout-date-not-in-policy`; for a date before today, `422 payout-date-past`; for 7A and 2027-03-05 a second time,
`409 payout-batch-exists`; nothing is created in each case.

### AC-003: C2 validation: a class with nothing to pay

Covers: FR-003
Given every account in class 7B has balance 0, when the treasurer creates a batch for 7B, then the response is `422
no-payable-accounts` and no batch exists.

### AC-004: C3 permission: creator cannot approve; teller cannot create

Covers: FR-004, BR-003
Given a draft batch created by treasurer T who also holds the principal role, when T approves it, then the response
is `422 same-person-refused`; when a teller calls `createPayoutBatch`, then the response is `403 forbidden` and the
menu shows no "Buat daftar pembayaran".

### AC-005: C1 happy path: principal approves and the batch opens

Covers: FR-004
Given a draft batch for 2027-03-05 whose date is still in the policy, when the principal approves it with its
version, then the batch is `open`; if the date was removed from the policy before approval, then the response is
`422 payout-date-not-in-policy` and the batch stays `draft`.

### AC-006: C6 money: guardian collects at the desk with a PIN

Covers: FR-007, BR-001, BR-002
Given an open batch due today, a line whose account holds Rp450.000 and a safe holding Rp2.000.000, when the treasurer
pays the line with the primary guardian and the correct PIN, then one balanced journal debits the student's savings
Rp450.000 and credits the safe, the line is `paid` with `paidAmount` 450000, a receipt number from `finance.receipt`,
channel `teller_pin` and the guardian's ID, and the account stays `active` with balance 0.

### AC-007: C6 money: the paid amount is the balance at payment, not the snapshot

Covers: FR-007, BR-001
Given a line created with `snapshotBalance` 300000 and an approved correction since then that raised the balance to
320000, when the line is paid, then `paidAmount` is 320000 and the request body contains no amount field.

### AC-008: C2 validation: paying before the payout date or a finished line

Covers: FR-008
Given an open batch due 2027-03-05 and today's posting date 2027-03-04, when the desk pays a line, then the response
is `409 payout-not-yet-due` and nothing is posted; when the desk pays a `paid` line, then `409
payout-line-not-payable`.

### AC-009: C3 permission: wrong PIN, lock and unlinked guardian

Covers: FR-009, BR-008
Given a payable line, when the desk submits a wrong PIN, then the response is `422 pin-incorrect` with the attempts
left, a `payout_attempt_failure` row and an audit entry without the PIN exist, and nothing is posted; after the fifth
failure the response is `pin-locked` with `Retry-After`; when the desk names a guardian not linked to the student, then
`guardian-not-linked` and people records no attempt.

### AC-010: C6 money: frozen, zero balance, pending debit and short cash refuse

Covers: FR-010
Given payable lines, when the account is frozen, then `409 account-frozen`; when the balance is 0, then `409
nothing-to-pay`; when a deduction of 0013 is `pending_approval` for the account, then `409 debit-request-pending`;
when a teller's custody holds Rp100.000 and the balance is Rp150.000, then `insufficient-cash`; in every case no
journal is posted and the line keeps its status.

### AC-011: C5 concurrency: double submit and two desks

Covers: FR-027, BR-005
Given a payable line, when the same pay request is sent twice with one `Idempotency-Key`, then one journal exists and
the second response carries `Idempotent-Replayed: true`; when two desks pay the line at once with different keys, then
one succeeds and the other gets `412 version-conflict` or `409 payout-line-not-payable`.

### AC-012: C11 reports: receipt and payout list PDFs

Covers: FR-011, FR-021, NFR-002
Given a paid line and an open batch of 60 lines, when a treasurer requests each with `Accept: application/pdf`, then
the receipt shows the receipt number, student, class group, amount, posting date, channel, guardian and desk staff
member, the list shows every line with current balance and status, each within 2 seconds at p95; a draft batch PDF is
`409 payout-batch-not-printable` and an unpaid line receipt is `409 not-paid`.

### AC-013: C1 happy path: guardian confirms through the app

Covers: FR-012, FR-013
Given the flag `finance.payout_app_confirmation` is on and a signed-in guardian of the student, when the guardian
creates a confirmation code for a due line and the teller pays with channel `guardian_app` and that code, then the
line is `paid` with channel `guardian_app` and the guardian from the code, and the code is marked used; a second code
request before payment replaces the first, which is then refused.

### AC-014: C3 permission: codes are bound, single-use and gated by the flag

Covers: FR-012, FR-013, FR-014
Given a used code, an expired code and a code bound to another line, when the desk pays with each, then each response
is `422 confirmation-code-invalid`; after five wrong codes for one line every unused code of the line is invalidated;
with the flag off, both operations return `409 confirmation-channel-unavailable`; a guardian not linked to the student
gets `404 not-found` from `createPayoutConfirmationCode`.

### AC-015: C6 money: closing a batch leaves unclaimed balances owed

Covers: FR-006, BR-004, UX-004
Given an open batch due 2027-03-05 with 20 paid and 7 pending lines, when the treasurer closes it on 2027-03-08, then
the batch is `closed`, the 7 lines are `unclaimed`, their accounts keep their balances, no journal is posted, and a
later payment of one unclaimed line succeeds; closing before 2027-03-05 is `409 payout-not-yet-due`.

### AC-016: C2 validation: cancelling a batch

Covers: FR-005
Given a draft batch, when the treasurer cancels it with a reason of 10 characters, then the batch and its lines are
`cancelled`; given an open batch with one paid line, when the treasurer cancels it, then the response is `409
payout-batch-has-payments`; a reason of 5 characters is `validation-failed`.

### AC-017: C6 money: a leaver's payable line is cancelled and nothing is posted

Covers: FR-015, BR-006
Given a student with balance Rp275.000 and a `pending` line in an open batch, when people publishes `graduated`
effective 2027-06-26, then the line is `cancelled` with `cancelReasonCode` `student_left`, no journal is posted, the
balance is still Rp275.000, and no payout batch or line is created for the student; redelivering the event changes
nothing.

### AC-018: C6 money: a paid payout leaves the account active

Covers: FR-016, BR-005
Given a line whose account holds Rp120.000, when the line is paid with the guardian's PIN, then the account is
`active` with balance 0, no `finance.savings_account_status_changed` event is published, and the student can be added
to a later batch once the balance is above zero again.

### AC-019: C6 money: a frozen leaver account cannot be paid from a batch

Covers: FR-017, FR-010
Given an `unclaimed` line whose student withdrew and whose account 0013 has frozen, when the desk pays the line, then
the response is `409 account-frozen`, nothing is posted, and the desk screen shows "Siswa sudah keluar. Sisa tabungan
dibayarkan lewat penarikan."

### AC-020: C6 money: cancelling a single line keeps the balance owed

Covers: FR-018, BR-004
Given a `pending` line whose account holds Rp10.000, when the treasurer cancels it with a reason of 10 characters,
then the line is `cancelled`, the balance is still Rp10.000 and no journal exists; cancelling a `paid` line is `409
payout-line-not-payable`.

### AC-021: C4 tenancy: another unit's batch and line are not found

Covers: FR-019
Given a batch and line of unit B, when a treasurer of unit A reads, pays or cancels them with `X-Unit-ID` of A, or with
a forged `X-Unit-ID` of B without membership, then the responses are `404 not-found` and `403 no-membership`, and
nothing changes in B.

### AC-022: C3 permission: homeroom teacher reads only their class

Covers: FR-019
Given homeroom teacher H of 7A, when H lists batches and lines, then only 7A's appear; reading a line of 7B is `404
not-found`; calling `payPayoutLine` is `403 forbidden`.

### AC-023: C11 reports: batch totals and unit summary

Covers: FR-019, FR-020
Given a batch with 20 paid lines totalling Rp6.000.000 and 7 unclaimed lines whose accounts hold Rp1.400.000, when the
treasurer reads the batch and the summary for March 2027, then `paid` is 20 / 6000000, `unclaimed` is 7 / 1400000, and
`paidInPeriod` includes the 20 lines; a period over 366 days is `422 period-invalid`.

### AC-024: C6 money: nightly reconciliation proves payout totals

Covers: FR-022, NFR-001
Given payout journals posted for a batch, when the nightly reconciliation runs, then it reports 0 differences; when a
test fixture inserts a `finance.payout` posting whose source reference is a line of the batch without updating the
line, then the report lists one `payout_batch_total` difference for that batch.

### AC-025: C6 money: day close counts payouts from the safe

Covers: FR-007
Given a business day whose only safe movement is a payout of Rp450.000 from the safe that opened with Rp2.000.000,
when the treasurer counts Rp1.550.000 and locks the day close, then the difference is 0 (0012/BR-011).

### AC-026: C8 notice: approver and treasurer are told

Covers: FR-023
Given a new draft batch, when a principal who did not create it opens the task inbox, then a `payout_batch_approval`
task and an in-app notice with the class group and date exist, and the creator sees no such task; given a closed batch
with 3 unclaimed lines, then each treasurer of the unit has one `payout_unclaimed` task for the batch.

### AC-027: C11 reports: rollover warns about savings of graduating students

Covers: FR-024
Given a rollover plan that graduates 40 students, 35 with balances totalling Rp9.800.000 and 2 with a pending
deduction, when roster runs the dry run, then the checks include a warning with count 35 and amount 9800000 and a
warning with count 2, both from module `finance`.

### AC-028: C7 audit: every write and failed attempt is audited

Covers: FR-025, BR-007, BR-008
Given each write of this spec, when it commits, then one audit entry with actor, role, unit, permission, target,
source and old → new exists in the same transaction; a failed PIN or code attempt has an audit entry whose changes hold
neither the PIN nor the code; an attempt to `UPDATE` a paid line fails in the database.

### AC-029: C9 entitlement: lapsed finance is read-only; leaver cancellation still runs

Covers: FR-026
Given the unit's `finance` entitlement lapsed, when a treasurer creates a batch or pays a line, then the response is
`403 module-read-only`, while `listPayoutBatches` works; when a student with a payable line graduates, then the line
is still cancelled with reason `student_left`; with `finance` off, every operation returns `403 module-not-active`.

### AC-030: C10 weak network: the pay form survives a dropped connection

Covers: UX-005, FR-027
Given the pay request times out after the server committed, when the form retries with the same `Idempotency-Key`
after the PIN is typed again, then the server returns the first response with `Idempotent-Replayed: true` and one
journal exists.

### AC-031: C12 usability: desk screens on a small phone

Covers: UX-001, UX-002, UX-003, UX-006
Given a 360 × 640 CSS pixel viewport, when the batch, desk pay and line screens render, then nothing scrolls
horizontally, the PIN field masks digits and is labelled "PIN wali", status chips carry text as well as colour, the
automated accessibility check reports 0 serious or critical violations, and the error copy matches UX-003.

### AC-032: C6 money and limits: payout amounts are whole rupiah and capped

Covers: BR-009
Given three payable lines with valid guardian confirmation and sufficient custody cash, when the desk submits an
explicit fractional `amount`, then the request returns `422 validation-failed` because the server determines the
amount from the balance. When the desk pays a line with a balance of exactly Rp1.000.000.000.000, then the response
and both journal postings represent the exact whole-rupiah amount as integers. When the balance is one rupiah above
the limit, then the response is `422 amount-above-payout-limit`. Each refusal leaves the line, balances and receipt
sequence unchanged and writes no journal.

### AC-033: C10 weak network: payout meets its own latency budget

Covers: NFR-003
Given the staging fixtures and normal workloads in 0030, when at least 200 `payPayoutLine` requests complete in
each applicable profile, then the end-to-end p95 from request send to complete response is at most 1 second for
this operation, including at the busiest unit. A payout p95 of 1.1 seconds fails even if the aggregate cash-write
p95 passes. Report timeouts and unexpected throttling as failures under the 0030 workload rules.

### AC-034: C1 happy path: a leaver's line is cancelled promptly

Covers: NFR-004
Given a healthy outbox and worker on staging and 200 synthetic students with payable lines, when their leaving
changes commit in people, then the 95th percentile from commit to the durable line cancellation is at most 60 seconds.
Count every committed change and record a missing outcome as a failure.

### AC-035: C3 permission: confirmation codes use 50 random bits and expire at ten minutes

Covers: NFR-005
Given an eligible guardian with app confirmation enabled and two separate payable lines, when the guardian requests
a code for each, then each code is ten base32 characters and `expiresAt` is exactly 600 seconds after issuance.
Given an unused code, when the desk pays just before expiry, then payment succeeds. When the desk tries the other
unused code at its exact expiry, then the response is `422 confirmation-code-invalid` and no journal is written.
When the generator is exercised with a controlled stand-in for its cryptographic random source, then varying each
five-bit group across all 32 values changes only its corresponding character and reaches all 32 symbols. All ten
characters draw from separate groups of source bits.

## Stories

| Story    | Title                                                              | Delivers                                              | Depends on | Size |
| -------- | ------------------------------------------------------------------ | ----------------------------------------------------- | ---------- | ---- |
| ST-36.0  | Contract: payout operations (501 stubs, generated clients)         | Contract                                              | —          | S    |
| ST-36.1  | Backend: payout tables, migration, isolation tests                 | AC-021                                                | ST-36.0    | S    |
| ST-36.2  | Backend: create, approve, cancel and close batches                 | AC-001–AC-005, AC-015, AC-016, AC-028                 | ST-36.1    | M    |
| ST-36.3  | Backend: pay at the desk with PIN, receipt, ledger source          | AC-006–AC-011, AC-025, AC-030, AC-032, AC-033         | ST-36.2    | L    |
| ST-36.4  | Backend: leaver line cancellation, frozen refusal, line cancel     | AC-017–AC-020, AC-034                                 | ST-36.3    | S    |
| ST-36.5  | Backend: lists, summary, PDFs, reconciliation check                | AC-012, AC-022–AC-024                                 | ST-36.3    | M    |
| ST-36.6  | Backend: task source, rollover check, notifications, entitlement   | AC-026, AC-027, AC-029                                | ST-36.2    | S    |
| ST-36.7  | Backend: guardian app confirmation codes (flag off)                | AC-013, AC-014, AC-035                                | ST-36.3    | M    |
| ST-36.8  | Web: batch list, create, approve, close and payout list            | AC-001, AC-005, AC-015, UX-001, AC-031                | ST-36.0    | M    |
| ST-36.9  | Web: desk pay screen with PIN hand-over and code entry, receipts   | AC-006, AC-009, AC-013, AC-030, UX-002–UX-005, AC-031 | ST-36.0    | M    |
| ST-36.10 | Docs: payout runbook (policy dates, payout day, leavers) and guide | AC-015                                                | ST-36.4    | S    |

## Rollout

- Flags: `finance.payout` for every operation until ST-36.3 and ST-36.9 are done; `finance.payout_app_confirmation`
  stays off until 0025's guardian sign-in is in production.
- Entitlement: `finance`; read-only on lapse (FR-026).
- Environments: development, staging with synthetic data and a seeded payout day, then production per unit after the
  principal approves `finance.payout_dates`.
- Data: migration on empty tables; no backfill.
- Rollback: turn `finance.payout` off; paid lines and journals stay (append-only); open batches stay payable when it is
  turned on again.

## Open Questions

- [NON-BLOCKING] Pilot payout timing: before Lebaran, at year end or each semester (ROADMAP D3)? Default assumed: any
  of these through `finance.payout_dates` from v0.5.0; a Lebaran 2027 payout is done per student with 0013
  withdrawals in v0.2.x.
- [NON-BLOCKING] Partial payouts (keep a balance for next year)? Default assumed: whole balance only.
- [NON-BLOCKING] Bank-transfer payouts to a guardian's account? Default assumed: cash only in v0.5.0.
- [NON-BLOCKING] Transfer within the foundation: carry the balance to the new unit's account instead of a payout?
  Default assumed: payout at the leaving unit; a cross-unit transfer needs a ledger design across tenants.
- [NON-BLOCKING] Long-unclaimed balances of students who left years ago: does any regulation or the foundation's own
  rule decide what happens to them? No legal rule is stated here without a cited source. Default assumed: they stay
  owed indefinitely and appear in the summary.
- [NON-BLOCKING] May an adult student (for example over 17) collect their own payout? Default assumed: guardians only.
- [NON-BLOCKING] Confirmation code length and lifetime (NFR-005). Default assumed: 10 base32 characters, 10 minutes.

## Changes

- 2026-12-05: first draft from 0001/R11, ROADMAP EP-36 and the 0010 policy registry.
- 6 December 2026: closed requirement coverage and EARS gaps; aligned with conventions

- 6 December 2026: declared contracts requested by later specs (0010, 0028).
- 2026-12-07: ADR 0020 Leavers: closure batches for leavers removed; 0013 pays leavers through its withdrawal flow, and this spec
  cancels a leaver's payable line (FR-015–FR-018, AC-017–AC-020, AC-034 rewritten; batch `kind`, `closesAccount`,
  `closure-line-required`, the account status event and the backfill task dropped).
- 2026-12-07: ADR 0020 Approvals: the principal's batch approval by a second person is the maker-checker for every line (BR-003).
- 2026-12-07: task kinds renamed to `payout_batch_approval` and `payout_unclaimed` (≤24 characters) and declared in
  0027; template `closure_payout_created` replaced by `payout_unclaimed`.
- 2026-12-07: the 15-minute code expiry job removed (expiry checked on use); the FR-022 check is the
  `finance.payout_batch_total` step of 0002's `reconcile` job (ADR 0020 Scheduler jobs).
- 2026-12-07: exit-export dataset `finance.payout` declared for 0021; Depends on drops 0026 and 0028, 0028 moves to
  Integrates with (ADR 0020 Depends on); Summary for approval added.
- 2026-12-07: `account-frozen` is referenced from 0001, its one owner, instead of being defined here with a second title.

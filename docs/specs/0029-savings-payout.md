# 0029. Savings payout

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.5.0
Epics: EP-36
Modules: finance (savings), engines/ledger, apps/frontend/web
Depends on: 0001 (accounts, receipts), 0005 (roles, relations), 0006 (entitlement, flags), 0007 (students, guardians, PIN, status events), 0009 (audit), 0010 (`finance.payout_dates`, numbering), 0011 (ledger), 0012 (custody, posting date, day close), 0013 (debit requests, desk approval pattern), 0014 (reports), 0015 (notifications), 0025 (guardian sign-in, for the app channel only), 0026 (card blocking), 0027 (task inbox), 0028 (rollover checks)
Updated: 2026-12-06

## Objective

When a unit pays out student savings, on the dates its policy names or when a student leaves, every rupiah reaches a
guardian who confirms receipt with their own credential, and every rupiah not collected stays owed to the student.
The treasurer prepares one payout batch per class group, the principal approves it, and a teller or treasurer pays
each guardian at the desk out of a named custody account. A student who graduates, withdraws or transfers out gets a
closure payout, and their account closes once its balance is paid. This replaces old requirement R11 of spec 0001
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
- Assumption: a payout pays the account's whole balance at the moment of payment. If wrong: a partial amount field
  is added to `payPayoutLine` (minor contract change; see Open Questions).
- Assumption: payouts are paid in cash at a desk at school. If wrong: a bank-transfer channel needs a slip reference
  and a bank custody account as the paying account (Open Questions).
- Assumption: a homeroom teacher does not hand out payout cash in class, because 0012 has no cash float from the safe
  to a teacher. If wrong: a float operation is added to 0012 first.

## Non-Goals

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

Closure on leaving

- FR-015: When people publishes that a student graduated or withdrew, or transferred out, the system shall, once per status entry: close the student's account at once if its balance is zero, or else create a closure batch in status `open` with one `pending` line marked `closesAccount` and payable from the status change's effective date; an existing payable line of the account becomes the closure line instead of a second line.
- FR-016: When a line marked `closesAccount` is paid, the system shall in the same transaction close the savings account and its ledger account, block its active card and publish `finance.savings_account_status_changed`.
- FR-017: When people publishes that a student was reinstated, the system shall cancel the unpaid closure line created for the reversed status entry, with reason `reinstated`, and leave the account `active`.
- FR-018: When a treasurer cancels a single payable line with a reason, the system shall set it to `cancelled`; if the line is marked `closesAccount` and the balance is zero, the system shall also close the account as in FR-016; if the line is marked `closesAccount` and the balance is above zero, then it shall refuse with `closure-line-required`.

Reading, reconciliation and cross-cutting

- FR-019: When a user lists batches or lines, the system shall return those the caller may read under the 0005 relations, with each batch's counts and totals of paid, pending, unclaimed and cancelled lines, where pending and unclaimed totals are the accounts' current balances.
- FR-020: When a user asks for the unit's payout summary, the system shall return the count and current balance total of `pending` and `unclaimed` lines and the count and paid total of lines paid in the requested period.
- FR-021: When a user requests an `open` or `closed` batch as `application/pdf`, the system shall return the payout list with the letterhead, class group, payout date, and per line the student, the current balance, and status.
- FR-022: When the nightly reconciliation of 0011 runs, the system shall check for every batch that the sum of `paidAmount` of its `paid` lines equals the sum of ledger postings with source `finance.payout` whose source reference is one of its lines, and report any difference as a reconciliation difference.
- FR-023: When the savings task list or the task inbox (0027) is read, the system shall add `payout_batch_awaiting_approval` for the principal and `closure_payout_pending` for the treasurer.
- FR-024: When roster asks for rollover checks (0028), the system shall return a warning with the count and balance total of students the rollover would graduate whose savings balance is above zero, and a warning with the count of those students with a debit request in `pending_approval`.
- FR-025: When any write of this spec commits, the system shall record an audit entry in the same transaction with actor, role, unit, action (the permission), target, source and old and new values; a failed PIN or code attempt shall be audited without the PIN or code.
- FR-026: If the unit's `finance` entitlement is off, then the system shall refuse every operation with `module-not-active`; if it has lapsed, then it shall serve reads and refuse writes with `module-read-only`; event-driven closure (FR-015) still runs while lapsed.
- FR-027: When a write is retried with the same `Idempotency-Key` and body, the system shall return the first response with `Idempotent-Replayed: true` and post nothing again; with a different body, `idempotency-key-reused`.

### User experience requirements

- UX-001: The batch screen lists the lines in roster order with the current balance and status chips "Menunggu", "Dibayar", "Belum diambil", "Dibatalkan", and a total row; "Cetak daftar" prints the payout list.
- UX-002: The desk pay screen shows the student, class group, amount to pay and the paying account ("Kas Anda" or "Brankas"), then hands the device to the guardian with "Serahkan perangkat kepada wali murid" and a masked 6-digit field labelled "PIN wali"; the staff member never sees the digits.
- UX-003: A wrong PIN shows "PIN salah. Sisa percobaan: {n}."; a lock shows "PIN terkunci sampai {jam}." in the unit's time zone; `debit-request-pending` shows "Masih ada permintaan potongan yang menunggu. Selesaikan dulu sebelum pembayaran."
- UX-004: An unclaimed line shows "Belum diambil, tetap menjadi hak siswa" and stays payable from the same screen.
- UX-005: When the pay request fails on the network, the form keeps its values, shows "Belum terkirim. Coba lagi." and retries with the same `Idempotency-Key`; the PIN field is cleared and must be typed again.
- UX-006: Every screen of this spec works at 360 CSS pixels wide, by keyboard and screen reader, in plain Indonesian, without colour as the only signal.

## Business Rules

- BR-001: A payout pays the account's whole balance at the moment of payment, as one journal from the student's `student_savings` account to the paying `custody_cash` account; every journal balances.
- BR-002: No staff member records a guardian's receipt without that guardian's credential: the PIN at the desk or a code the guardian created in the app.
- BR-003: The principal who approves a batch is never its creator.
- BR-004: An unpaid line never moves money; its balance stays in the student's savings account, owed to the student, until a guardian collects it.
- BR-005: An account has at most one payable (`pending` or `unclaimed`) line.
- BR-006: A savings account of a student who left closes only when its balance is zero; this spec closes it only on a paid or cancelled closure line or on a zero balance at the leaving event.
- BR-007: Paid and cancelled lines, payout receipts, PIN failures and used codes are never updated or deleted.
- BR-008: The PIN and confirmation codes are never stored in clear, logged, audited, sent in events or echoed.
- BR-009: Amounts are integer rupiah. A payout line pays at most Rp1.000.000.000.000, the `PositiveRupiah` limit
  shared with 0012.

## Quality Requirements

- NFR-001: Reconciliation: 0 differences between paid lines and `finance.payout` postings per batch, every night (set by: ROADMAP v0.5.0 "payout batches reconcile").
- NFR-002: Payout receipt and payout list PDFs (up to 60 lines) render in at most 2 seconds at p95 (set by: conventions.md, "Files, documents and long work").
- NFR-003: End-to-end `payPayoutLine` latency is at most 1 second at p95 under the normal load profiles defined
  in [0030](0030-scale-and-help-centre.md) (set by: 0030/NFR-001).
- NFR-004: A closure line or account closure exists within 60 seconds of the people status change commit at p95 (set by: this spec, matching 0007/NFR-004).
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
| `cancelPayoutLine`             | `POST /savings/payout-lines/{payoutLineId}/cancel`             | `finance.payout_line.cancel`                                    | If-Match      | 200     | `payout-line-not-payable`, `closure-line-required`                                                                                                                                                                                                                                                                                                                     | FR-018                                                         |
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

- `listPayoutBatches`: `status` (repeatable: `draft`, `open`, `closed`, `cancelled`), `kind` (`scheduled`,
  `closure`), `classGroupId`, `payoutDateFrom`, `payoutDateTo`. Order: `payoutDate` descending, then `id` descending.
- `listPayoutLines`: `batchId`, `status` (repeatable), `accountId`, `studentId`, `closesAccount` (boolean). Order:
  `createdAt`, then `id` (lines of a batch are created in roster name order, 0007 `StudentsIn`). Default limit 100
  when `batchId` is given.
- `getPayoutSummary`: `from`, `to` (inclusive, `format: date`, at most 366 days apart; default the first day of the
  current month and today); `period-invalid` otherwise (0014's code).

### Schemas

```yaml
components:
  schemas:
    PayoutBatchKind: { type: string, enum: [scheduled, closure] }
    PayoutBatchStatus: { type: string, enum: [draft, open, closed, cancelled] }
    PayoutLineStatus: { type: string, enum: [pending, paid, unclaimed, cancelled] }
    PayoutChannel: { type: string, enum: [teller_pin, guardian_app] }
    PayoutCloseTrigger: { type: string, enum: [graduated, withdrawn, transferred_out] }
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
          kind,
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
        kind: { $ref: "#/components/schemas/PayoutBatchKind" }
        classGroupId:
          { $ref: "#/components/schemas/Id", description: Present for scheduled batches. }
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
        createdBy:
          {
            $ref: "#/components/schemas/Id",
            description: AccountID; the system account for closure batches.,
          }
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
      required:
        [
          id,
          batchId,
          accountId,
          studentId,
          status,
          closesAccount,
          snapshotBalance,
          createdAt,
          version,
        ]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        batchId: { $ref: "#/components/schemas/Id" }
        accountId: { $ref: "#/components/schemas/Id" }
        studentId: { $ref: "#/components/schemas/Id" }
        status: { $ref: "#/components/schemas/PayoutLineStatus" }
        closesAccount: { type: boolean }
        closeTrigger: { $ref: "#/components/schemas/PayoutCloseTrigger" }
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

| Code                               | Status | Title (shown to users)                                     | When                                                                      |
| ---------------------------------- | ------ | ---------------------------------------------------------- | ------------------------------------------------------------------------- |
| `payout-date-not-in-policy`        | 422    | Tanggal ini bukan tanggal pembayaran tabungan sekolah      | The date is not in `finance.payout_dates` in force (FR-002, FR-004)       |
| `payout-date-past`                 | 422    | Tanggal pembayaran sudah lewat                             | The payout date is before today (FR-002)                                  |
| `payout-batch-exists`              | 409    | Daftar pembayaran kelas ini untuk tanggal itu sudah ada    | A non-cancelled scheduled batch exists for the class group and date       |
| `no-payable-accounts`              | 422    | Tidak ada tabungan yang bisa dibayarkan di kelas ini       | Every student was skipped (FR-003)                                        |
| `payout-batch-not-draft`           | 409    | Daftar pembayaran ini sudah diproses                       | Approve on a batch that is not `draft`                                    |
| `payout-batch-has-payments`        | 409    | Sudah ada pembayaran; tutup daftar, jangan dibatalkan      | Cancel with a `paid` line (FR-005)                                        |
| `payout-batch-not-cancellable`     | 409    | Daftar pembayaran ini tidak bisa dibatalkan                | Cancel on a `closed` or `cancelled` batch, or a closure batch             |
| `payout-batch-not-open`            | 409    | Daftar pembayaran ini tidak terbuka                        | Close on a batch that is not `open`, or a closure batch                   |
| `payout-batch-not-printable`       | 409    | Daftar pembayaran belum disetujui                          | PDF of a `draft` or `cancelled` batch                                     |
| `payout-not-yet-due`               | 409    | Tabungan baru bisa dibayarkan mulai {tanggal}              | Pay, code or close before the payout date (FR-006, FR-008)                |
| `payout-line-not-payable`          | 409    | Pembayaran ini sudah selesai atau dibatalkan               | The line is `paid` or `cancelled`, or its batch is `draft` or `cancelled` |
| `account-frozen`                   | 409    | Tabungan sedang dibekukan                                  | The account is `frozen` at payment (FR-010)                               |
| `nothing-to-pay`                   | 409    | Saldo tabungan Rp0                                         | The balance is zero at payment (FR-010)                                   |
| `amount-above-payout-limit`        | 422    | Saldo melebihi batas pembayaran tabungan                   | The balance exceeds the maximum in BR-009.                                |
| `debit-request-pending`            | 409    | Masih ada permintaan potongan atau penarikan yang menunggu | A debit request of 0013 is `pending_approval` (FR-010)                    |
| `confirmation-code-invalid`        | 422    | Kode konfirmasi tidak berlaku                              | Unknown, used, expired or bound to another line (FR-013)                  |
| `confirmation-channel-unavailable` | 409    | Konfirmasi lewat aplikasi belum tersedia                   | `guardian_app` while `finance.payout_app_confirmation` is off             |
| `closure-line-required`            | 409    | Siswa sudah keluar; sisa tabungan harus dibayarkan         | Cancel of a closure line while the balance is above zero (FR-018)         |
| `not-paid`                         | 409    | Pembayaran belum dilakukan                                 | Receipt PDF of a line that is not `paid`                                  |

### Events

| Event                                    | Published when                                    | Payload                         | Consumers                                                      |
| ---------------------------------------- | ------------------------------------------------- | ------------------------------- | -------------------------------------------------------------- |
| `finance.payout_batch_created`           | A scheduled or closure batch is created           | `PayoutBatchChangedV1`          | notify (0015): principal for scheduled, treasurers for closure |
| `finance.payout_batch_approved`          | FR-004                                            | `PayoutBatchChangedV1`          | notify (0015): the creating treasurer                          |
| `finance.payout_batch_closed`            | FR-006                                            | `PayoutBatchChangedV1`          | 0014 reports                                                   |
| `finance.payout_line_paid`               | FR-007                                            | `PayoutLinePaidV1`              | 0014 reports; notify (0015, guardian receipt email later)      |
| `finance.savings_account_status_changed` | FR-015 or FR-016 closes an account (exists, 0001) | `SavingsAccountStatusChangedV1` | 0013, 0014 (unchanged)                                         |

Declare new payload types in `finance/events.go` and write them to the outbox in the payout transaction.
Reuse the existing [0001 payload](0001-student-savings.md#events) for `finance.savings_account_status_changed`.

Consumed from [0007](0007-school-structure-and-people.md#events):

| Event                           | Owner payload            | Apply when                                                    |
| ------------------------------- | ------------------------ | ------------------------------------------------------------- |
| `people.student_status_changed` | `StudentStatusChangedV1` | `graduated` or `withdrawn` (FR-015), or `reinstated` (FR-017) |
| `people.student_transferred`    | `StudentTransferredV1`   | `direction` is `out` (FR-015)                                 |

Record `event.Once` by status entry ID in the same tenant transaction as the closure or reinstatement changes.

```yaml
components:
  schemas:
    PayoutBatchChangedV1:
      type: object
      required: [schema_version, unit_id, batch_id, kind, status, payout_date, line_count]
      properties:
        schema_version: { type: integer, const: 1 }
        unit_id: { $ref: "#/components/schemas/Id" }
        batch_id: { $ref: "#/components/schemas/Id" }
        kind: { $ref: "#/components/schemas/PayoutBatchKind" }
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
          closes_account,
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
        closes_account: { type: boolean }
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
including lapsed units, and verify that the existing status-event consumer can route graduates to payout
closure. Return a blocker when source inspection or routing is unavailable. Missing registration or unverified
history blocks lock until the owner verifies there is no savings data to route. Verified positive balances
with integer rupiah totals and pending approvals remain FR-024 warnings. The existing status-event path
owns closure.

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

| Needs from     | What                                                                                                                                                                                                    | Used for       |
| -------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------- |
| ledger (0011)  | `const SourcePayout Source = "finance.payout" // 0029`, SourceRef = payout line ID                                                                                                                      | BR-001, FR-022 |
| ledger (0011)  | a reconciliation check `payout_batch_total` in the nightly run, or a finance-side check run in the same job reading `JournalBySource`                                                                   | FR-022         |
| people (0007)  | `Purpose` value `"finance.payout"` for `VerifyGuardianPINFor`; `ErrPINIncorrect{AttemptsLeft}` as requested by 0013                                                                                     | FR-007, FR-009 |
| finance (0001) | the `active`/`frozen` → `closed` transition by the system actor when a closure line is paid or cancelled at balance 0, or at a leaving event with balance 0                                             | FR-015, FR-016 |
| setting (0010) | `finance.receipt` series covers payout receipts (declared in spec 0010)                                                                                                                                 | FR-011         |
| access (0005)  | the permission rows above; the guardian role's `finance.payout_confirmation_code.create` with the own-child relation                                                                                    | Contract       |
| auth (0025)    | the guardian request scope and the own-child relation resolution for `createPayoutConfirmationCode`                                                                                                     | FR-012         |
| notify (0015)  | templates `payout_approval_requested` (principal: `unitName`, `classGroupName`, `payoutDate`), `payout_batch_approved` (`classGroupName`, `payoutDate`), `closure_payout_created` (`unitName`, `count`) | C8 notices     |
| search (0027)  | `search.TaskSource` interface                                                                                                                                                                           | FR-023         |
| roster (0028)  | `roster.RolloverCheck`, `roster.RolloverPlanView`, `roster.CheckItem`                                                                                                                                   | FR-024         |

Consumed as defined: `setting.Policy(ctx, "finance.payout_dates", on, &[]value.Date)`
([0010 policy registry](0010-settings-and-numbering.md#policy-registry-pilot));
`setting.NextNumber(ctx, tx, "finance.receipt", on)`
([0010 number series registry](0010-settings-and-numbering.md#number-series-registry-pilot)); `roster.StudentsIn`,
`roster.ClassGroupOf` (0007); `people.GuardiansOf`,
`people.Student`, `people.Staff`, `people.VerifyGuardianPINFor` (0007); `access.Can`, `access.ClassGroupsOf`,
`access.CurrentStaff` (0005, 0001); `PostingCalendar.PostingDate` and the custody accounts (0012); the `Book`'s
`Post`, `Balance`, `CloseAccount`, `JournalBySource` (0011); `audit.Record` (0009); `entitlement.Check(ctx,
"finance", write)` (0006); `document.RenderPDF` with templates `finance/payout_receipt` and `finance/payout_list`;
`org.Letterhead` (0004); `notify.Enqueue` (0015); `people.CardService.ActiveCardOf` and `BlockCard` (0026).

## Data

Schema `finance`; every table follows 0012's rules (`unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`,
`ENABLE` and `FORCE ROW LEVEL SECURITY`, the tenancy policy, a grant to `cendekia_app`, foreign keys including
`unit_id`, append-only tables with `SELECT, INSERT` only and the `refuse_entry_change` trigger, an isolation test per
table).

- `payout_batch` (SELECT, INSERT, UPDATE): `id uuid PK`; `unit_id`; `kind text NOT NULL CHECK (kind IN ('scheduled','closure'))`; `class_group_id uuid`; `payout_date date NOT NULL`; `status text NOT NULL CHECK (status IN ('draft','open','closed','cancelled'))`; `line_count smallint NOT NULL CHECK (line_count BETWEEN 1 AND 60)`; `created_by uuid NOT NULL`; `created_at timestamptz NOT NULL DEFAULT now()`; `approved_by uuid`; `approved_at timestamptz`; `closed_by uuid`; `closed_at timestamptz`; `cancelled_by uuid`; `cancel_reason text CHECK (length(cancel_reason) BETWEEN 10 AND 200)`; `version int NOT NULL DEFAULT 1`; `CHECK ((kind = 'scheduled') = (class_group_id IS NOT NULL))`; `CHECK (approved_by IS DISTINCT FROM created_by OR approved_by IS NULL)` (BR-003); `CHECK (kind = 'scheduled' OR status IN ('open','closed'))`; `UNIQUE (unit_id, id)`. Unique partial index `(unit_id, class_group_id, payout_date) WHERE kind = 'scheduled' AND status <> 'cancelled'`; index `(unit_id, payout_date DESC, id DESC)`; index `(unit_id, status) WHERE status IN ('draft','open')`.
- `payout_line` (SELECT, INSERT, UPDATE): `id uuid PK`; `unit_id`; `batch_id uuid NOT NULL` FK with unit; `account_id uuid NOT NULL` FK with unit to `savings_account`; `student_id uuid NOT NULL`; `status text NOT NULL CHECK (status IN ('pending','paid','unclaimed','cancelled'))`; `closes_account boolean NOT NULL DEFAULT false`; `close_trigger text CHECK (close_trigger IN ('graduated','withdrawn','transferred_out'))`; `trigger_entry_id uuid`; `snapshot_balance bigint NOT NULL CHECK (snapshot_balance >= 0)`; `payable_from date NOT NULL`; `paid_amount bigint CHECK (paid_amount BETWEEN 1 AND 1000000000000)`; `journal_id uuid`; `receipt_number text CHECK (length(receipt_number) <= 40)`; `posting_date date`; `channel text CHECK (channel IN ('teller_pin','guardian_app'))`; `guardian_id uuid`; `desk_staff_id uuid`; `paid_from_account_id uuid` FK with unit to `custody_account`; `paid_at timestamptz`; `cancel_reason text CHECK (length(cancel_reason) <= 200)`; `created_at timestamptz NOT NULL DEFAULT now()`; `version int NOT NULL DEFAULT 1`; `CHECK ((status = 'paid') = (journal_id IS NOT NULL AND paid_amount IS NOT NULL AND receipt_number IS NOT NULL AND guardian_id IS NOT NULL AND channel IS NOT NULL))`; `CHECK (closes_account = (close_trigger IS NOT NULL))`. Unique partial index `(unit_id, account_id) WHERE status IN ('pending','unclaimed')` (BR-005); unique partial index `(unit_id, trigger_entry_id) WHERE trigger_entry_id IS NOT NULL`; `UNIQUE (unit_id, journal_id)`; `UNIQUE (unit_id, receipt_number)`; index `(unit_id, batch_id, created_at, id)`; index `(unit_id, status) WHERE status IN ('pending','unclaimed')`. A trigger refuses any update of a row whose status is `paid` or `cancelled` (BR-007).
- `payout_confirmation_code` (SELECT, INSERT, UPDATE): `id uuid PK`; `unit_id`; `line_id uuid NOT NULL` FK with unit; `guardian_id uuid NOT NULL`; `code_hash bytea NOT NULL` (HMAC-SHA-256 under a server-side key held outside the database); `expires_at timestamptz NOT NULL`; `used_at timestamptz`; `invalidated_at timestamptz`; `created_at timestamptz NOT NULL DEFAULT now()`. Unique `(unit_id, code_hash)`; unique partial index `(unit_id, line_id, guardian_id) WHERE used_at IS NULL AND invalidated_at IS NULL`. UPDATE is granted on `used_at` and `invalidated_at` only.
- `payout_attempt_failure` (SELECT, INSERT): `id uuid PK`; `unit_id`; `line_id uuid NOT NULL` FK with unit; `channel text NOT NULL CHECK (channel IN ('teller_pin','guardian_app'))`; `guardian_id uuid`; `desk_staff_id uuid NOT NULL`; `outcome text NOT NULL CHECK (outcome IN ('pin_incorrect','pin_locked','pin_not_set','code_invalid'))`; `at timestamptz NOT NULL DEFAULT now()`; index `(unit_id, line_id, at DESC)` (FR-014 counts consecutive `code_invalid` since the last success or invalidation). Written in its own transaction, so a refused payment still leaves the record.

Ledger: no new account kind; journals use the student's `student_savings` and the paying `custody_cash` accounts.
Migration: one migration on empty tables. Backfill: a one-off task `finance-payout-closure-backfill` replays FR-015
for students of finance-active units who left before this spec shipped and still hold a balance, recorded in the
operations runbook.

## Behaviour

### Batch state machine

```mermaid
stateDiagram-v2
    [*] --> draft: createPayoutBatch (scheduled)
    [*] --> open: leaving event (closure, FR-015)
    draft --> open: approvePayoutBatch (principal, not creator)
    draft --> cancelled: cancelPayoutBatch
    open --> cancelled: cancelPayoutBatch, no paid line (scheduled only)
    open --> closed: closePayoutBatch on or after payout date (scheduled); last line paid or cancelled (closure)
    closed --> [*]
    cancelled --> [*]
```

A closure batch moves to `closed` in the transaction that pays or cancels its only line.

### Line state machine

```mermaid
stateDiagram-v2
    [*] --> pending: batch created
    pending --> paid: payPayoutLine
    pending --> unclaimed: batch closed
    unclaimed --> paid: payPayoutLine
    pending --> cancelled: batch cancelled, cancelPayoutLine, reinstatement
    unclaimed --> cancelled: cancelPayoutLine, reinstatement
    paid --> [*]
    cancelled --> [*]
```

### Paying, in one transaction

Read the line `FOR UPDATE`, check `If-Match`, status and batch status; take the posting date (0012, `FOR SHARE` on
the posting calendar) and compare it to `payable_from`; for `teller_pin` check the guardian link and verify the PIN
(people commits the attempt in its own transaction); for `guardian_app` look up the code by hash `FOR UPDATE`; read
the savings account `FOR UPDATE` and check status and pending debit requests; read the balance and return `422 amount-above-payout-limit` if it exceeds BR-009; resolve the paying
custody account and check its cash; post the journal (source `finance.payout`, ref = line ID, memo without names);
take the receipt number; update the line; mark the code used; when `closes_account`, close the savings account, its
ledger account and any still-active card; write the audit entry and the outbox events. Use 0026's
`people.CardService` for card lookup and blocking in the same transaction. A PIN or code failure rolls back and is then
recorded in `payout_attempt_failure` and the audit log. Two desks paying the same line: one succeeds, the other gets
`412 version-conflict` or `409 payout-line-not-payable`.

| Journal              | Debit                     | Credit                                       | Amount        |
| -------------------- | ------------------------- | -------------------------------------------- | ------------- |
| Payout paid (FR-007) | student `student_savings` | teller `custody_cash` or safe `custody_cash` | whole balance |

### Closure on leaving (FR-015)

For a `graduated` or `withdrawn` status change or a transfer `out`, in the handler's transaction: find the account
(`SavingsAccountOf`); none or `closed` → nothing; balance 0 → close; payable line exists → set `closes_account`,
`close_trigger`, `trigger_entry_id` and `payable_from` = the later of its own and the effective date; else create a
closure batch (`open`, `payout_date` = effective date, created by the system account) with one line. A reinstatement
cancels the unpaid line whose `trigger_entry_id` equals the reversed entry; a line that was already the scheduled
line goes back to `closes_account = false`.

### Jobs

`finance.expire_payout_codes`: every 15 minutes, Asia/Jakarta; sets `invalidated_at` on unused codes past
`expires_at` (codes are checked against `expires_at` at use regardless). The reconciliation check of FR-022 runs
inside the nightly reconciliation of 0011.

## Threat model

Assets: student savings owed to families; cash in the safe and in tellers' custody; guardians' PINs and app codes;
the record of who received what.

| Abuse case                                                  | Control                                                                                                             |
| ----------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| Staff pay a line to themselves and pocket the cash          | Guardian PIN or a guardian-created code required (BR-002); no staff override exists                                 |
| Treasurer inflates a batch or targets accounts              | Amount is the ledger balance at payment, never typed; principal approves the batch (BR-003)                         |
| Teller records a payout but keeps the cash                  | The payout credits the teller's custody account, which the blind count and day close then miss (0012)               |
| A leaver's balance is quietly closed or forfeited           | No close above zero (BR-006); no write-off operation (BR-004); unclaimed totals in the summary                      |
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

### AC-017: C6 money: graduation creates a closure line and payment closes the account

Covers: FR-015, FR-016, BR-006
Given a student with balance Rp275.000 and no payable line, when people publishes `graduated` effective 2027-06-26,
then a closure batch `open` with one line marked `closesAccount` and `payableFrom` 2027-06-26 exists; when the line is
paid with the guardian's PIN, then the account and its ledger account are `closed`, the active card is blocked,
`finance.savings_account_status_changed` is published, and the closure batch is `closed`.

### AC-018: C6 money: leaving with zero balance closes at once; existing line is reused

Covers: FR-015, BR-005
Given a student with balance 0 who transfers out, when the event is handled, then the account is `closed` and no line
exists; given another student with a `pending` scheduled line who withdraws, when the event is handled, then that line
is marked `closesAccount` and no second line exists; redelivering either event changes nothing.

### AC-019: C6 money: reinstatement cancels the closure line

Covers: FR-017
Given an unpaid closure line created for graduation entry E, when people publishes `reinstated` reversing E, then the
line is `cancelled` with reason `reinstated` and the account stays `active` with its balance.

### AC-020: C6 money: cancelling a closure line with money left is refused

Covers: FR-018
Given a closure line whose account holds Rp10.000, when the treasurer cancels it, then the response is `409
closure-line-required`; when the balance is 0 (after an approved withdrawal), then the cancel succeeds and the account
is `closed`.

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
Given a new draft batch, when the principal opens the task inbox, then a `payout_batch_awaiting_approval` task and an
in-app notice with the class group and date exist; given a new closure batch, then each treasurer of the unit has a
`closure_payout_pending` task and notice.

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

### AC-029: C9 entitlement: lapsed finance is read-only; closure still runs

Covers: FR-026
Given the unit's `finance` entitlement lapsed, when a treasurer creates a batch or pays a line, then the response is
`403 module-read-only`, while `listPayoutBatches` works; when a student graduates, then the closure line is still
created; with `finance` off, every operation returns `403 module-not-active`.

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

### AC-034: C1 happy path: leaving creates a closure promptly

Covers: NFR-004
Given a healthy outbox and worker on staging and synthetic students with zero and positive balances, when their
leaving changes commit in people, then the 95th percentile from commit to durable savings-account closure is at
most 60 seconds for zero balances. The 95th percentile from commit to a durable payable closure line is also at most
60 seconds for positive balances. Count every committed change and record a missing outcome as a failure.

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

| Story    | Title                                                                  | Delivers                                              | Depends on | Size |
| -------- | ---------------------------------------------------------------------- | ----------------------------------------------------- | ---------- | ---- |
| ST-36.0  | Contract: payout operations (501 stubs, generated clients)             | Contract                                              | —          | S    |
| ST-36.1  | Backend: payout tables, migration, isolation tests                     | AC-021                                                | ST-36.0    | S    |
| ST-36.2  | Backend: create, approve, cancel and close batches                     | AC-001–AC-005, AC-015, AC-016, AC-028                 | ST-36.1    | M    |
| ST-36.3  | Backend: pay at the desk with PIN, receipt, ledger source              | AC-006–AC-011, AC-025, AC-030, AC-032, AC-033         | ST-36.2    | L    |
| ST-36.4  | Backend: closure on leaving, reinstatement, line cancel, backfill task | AC-017–AC-020, AC-034                                 | ST-36.3    | M    |
| ST-36.5  | Backend: lists, summary, PDFs, reconciliation check                    | AC-012, AC-022–AC-024                                 | ST-36.3    | M    |
| ST-36.6  | Backend: task source, rollover check, notifications, entitlement       | AC-026, AC-027, AC-029                                | ST-36.2    | S    |
| ST-36.7  | Backend: guardian app confirmation codes (flag off)                    | AC-013, AC-014, AC-035                                | ST-36.3    | M    |
| ST-36.8  | Web: batch list, create, approve, close and payout list                | AC-001, AC-005, AC-015, UX-001, AC-031                | ST-36.0    | M    |
| ST-36.9  | Web: desk pay screen with PIN hand-over and code entry, receipts       | AC-006, AC-009, AC-013, AC-030, UX-002–UX-005, AC-031 | ST-36.0    | M    |
| ST-36.10 | Docs: payout runbook (policy dates, payout day, backfill) and guide    | AC-015                                                | ST-36.4    | S    |

## Rollout

- Flags: `finance.payout` for every operation until ST-36.3 and ST-36.9 are done; `finance.payout_app_confirmation`
  stays off until 0025's guardian sign-in is in production.
- Entitlement: `finance`; read-only on lapse (FR-026).
- Environments: development, staging with synthetic data and a seeded payout day, then production per unit after the
  principal approves `finance.payout_dates`.
- Data: migration on empty tables; the closure backfill task runs once per unit after deploy, its counts recorded in
  the runbook.
- Rollback: turn `finance.payout` off; paid lines and journals stay (append-only); open batches stay payable when it is
  turned on again.

## Open Questions

- [NON-BLOCKING] Pilot payout timing: before Lebaran, at year end or each semester (ROADMAP D3)? Default assumed: any
  of these through `finance.payout_dates`.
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

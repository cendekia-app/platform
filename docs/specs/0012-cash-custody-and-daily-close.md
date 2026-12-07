# 0012. Cash custody and daily close

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.2.0
Epics: EP-14
Modules: finance (savings), engines/ledger, apps/frontend/web
Depends on: 0001 (deposits, receipts, corrections), 0004 (org, letterhead), 0005 (roles), 0006 (entitlement, flags), 0007 (people), 0009 (audit), 0010 (settings, numbering), 0011 (ledger engine)
Integrates with: 0013 (outflows from the safe, task kinds), 0014 (reads these tables), 0015 (notices), 0016 (opening balances held in the safe or a bank)
Updated: 2026-12-07

## Summary for approval

- **Decides:** every rupiah collected has a named holder (a staff custody account) until a blind count moves it into
  the unit's one safe; a count that differs makes the handover `disputed`; a shortage stays on the holder as a staff
  receivable and a surplus goes to suspense, never to students. The treasurer closes each business day with a count
  by denomination, a numbered closing report (series `finance.closing_report`, format in 0010) and a lock. FR-018 is
  the product's one business-day rule. During a disputed handover the holder may only _request_ a correction of their
  own deposit line; 0001's correction flow (a second person approves, a reversal plus a new entry, a new receipt)
  applies it, and the handover is counted again only after the decision ([ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Corrections).
- **Leaves to later releases:** writing off a shortage or releasing suspense; public holidays; cash floats; the
  cross-module task inbox (0027, v0.4.0); the v0.3.0 and v0.4.0 contracts under Later-release module contracts.
- **Assumed defaults a reviewer may strike:** OQ-1 the 0010 denomination list; OQ-2 a Monday-to-Saturday school week
  until onboarding confirms it; OQ-3 shortages and suspense stay visible with no write-off; OQ-4 latency measured on
  staging before a target is set; OQ-5 the principal is told of every close; OQ-6 who may authorise a staff
  receivable is confirmed with the foundation. OQ-7 to OQ-10 only record later-release contracts.
- **Risks:** a single cash holder whose balance the treasurer could infer (mitigated by 0014's locked-date totals); a
  correction approved after the business date leaves the handover to be resolved with a difference rather than
  recounted.
- **Release split:** every story is v0.2.0.

## Objective

Every rupiah of cash that a homeroom teacher or teller collects has a named holder until it is counted into the
unit's safe, and every school day the treasurer closes the safe with a blind count, so a difference shows up on the
day it happens and stays booked to the person who held the cash. Success: at the Pilot, every school day of the
two-month count has a locked day close with a numbered closing report (berita acara), and the reconciliation shows
zero unexplained differences (PRD success measure "Cash and records reconcile with no unexplained difference").

## Evidence and assumptions

- Evidence: the foundation's main pain is cash that goes missing between the teacher, the teller and the treasurer
  (0001 Problem; PRD "cannot reconcile cash between the people who handle it").
- Evidence: the school agreed to a blind count at handover, a disputed state, same-day correction with a new receipt,
  shortages kept on the holder and surpluses in suspense (0001/R5), and a daily close by denomination (0001/R6).
  ADR 0020 Corrections adds that every correction is approved by a second person.
- Evidence: the rupiah notes in circulation are Rp100.000, Rp50.000, Rp20.000, Rp10.000, Rp5.000, Rp2.000 and Rp1.000
  (Bank Indonesia, Tahun Emisi 2022 and 2016); the coins of Tahun Emisi 2016 are Rp1.000, Rp500, Rp200 and Rp100
  (Peraturan Bank Indonesia 18/26/PBI/2016 to 18/39/PBI/2016). Older emissions stay legal tender until Bank Indonesia
  withdraws them, so the list is data in a setting, not code.
- Assumption: a unit has exactly one safe (brankas), held by the treasurer. If wrong: a second safe is a new custody
  account of kind `safe`, and the unique index on the safe changes (migration on an empty table at the Pilot).
- Assumption: the treasurer receives every handover into the safe; the treasurer has no personal custody account.
  If wrong: a treasurer custody account is a staff custody account and the handover target becomes a field.
- Assumption: a school day is a weekday from the unit's school-week setting; public holidays are not modelled in
  v0.2.0. If wrong: transactions after a lock may date to a holiday, which changes no balance, only the date shown.
- Assumption: a handover moves the holder's whole custody balance; partial handovers are not needed. If wrong: an
  `amount` field is added to the handover request (minor contract change).

## Non-Goals

- Recording deposits, correcting them and issuing receipts: spec 0001 owns them. This spec only lets the holder of a
  disputed handover request a correction of their own deposit line; 0001's approved correction posts the reversal and
  the new entry and issues the new receipt.
- Deductions, withdrawals and payments to purpose recipients: spec 0013 (they are outflows that this close counts).
- Savings reports, the reconciliation summary and the weekly report: spec 0014 (it reads this spec's tables).
- Writing off a shortage or releasing a surplus out of suspense: no operation exists in v0.2.0 (Open Questions).
- Public-holiday calendars: a later roster or setting story; v0.2.0 uses the school-week setting only.
- Cash floats from the safe to a teller, and moving cash between two staff members: not in v0.2.0.
- A cross-module task inbox: spec 0027 (v0.4.0) replaces the savings task list of this spec.

## Requirements

Custody accounts

- FR-001: When a `finance` activation is recorded for a unit (event `entitlement.activation_scheduled`, or `entitlement.module_activated` if the accounts are still missing), the system shall create the unit's safe custody account, its suspense account and its posting calendar row, once per unit, so the unit can prepare before its go-live day (was 0001/R4).
- FR-002: When a cash deposit is recorded by a staff member who has no custody account in the unit, the system shall create that staff member's custody account in the same transaction as the deposit (was 0001/R4).
- FR-003: When the principal submits a bank account with a label, bank name and the last four digits of its number, the system shall create a custody account of kind `bank` (was 0001/R4).
- FR-004: When a user lists or reads custody accounts, the system shall return the accounts the user may see under BR-002 and BR-010, ordered by kind, label and `id`, with `balance` present only where BR-002 allows it.

Handover with a blind count

- FR-005: When a homeroom teacher or teller (for their own custody account) or a treasurer (for any staff custody account) creates a handover, the system shall record the holder's custody balance at that moment as the handover's expected amount and set the handover to `open` and publish `finance.handover_submitted` (was 0001/R5).
- FR-006: If the custody balance is zero, or the account already has a handover in `open` or `disputed`, then the system shall refuse the new handover with `nothing-to-hand-over` or `handover-already-open`.
- FR-007: While a handover is `open`, the system shall omit `expectedAmount` and `differenceAmount` from every response that contains the handover, for every role (was 0001/R5).
- FR-008: When a treasurer submits a count for an `open` handover and the counted amount equals the expected amount, the system shall post a journal moving the expected amount from the holder's custody account to the safe, set the handover to `closed`, and return it with the expected amount (was 0001/R5).
- FR-009: When a submitted count differs from the expected amount, the system shall record the count, set the handover to `disputed`, return the expected and difference amounts, and publish `finance.handover_disputed` (was 0001/R5).
- FR-010: When a treasurer submits a new count for a `disputed` handover on the handover's business date, the system shall record it as another count and apply FR-008 or keep the handover `disputed` (was 0001/R5).
- FR-011: When the holder of a `disputed` handover requests a correction of one of their own deposit lines in it on the handover's business date, giving the correct amount and a reason, the system shall record a `pending` deposit correction of 0001 (0001/FR-018) linked to the handover, post nothing, and publish `finance.deposit_correction_requested` (was 0001/R5; ADR 0020 Corrections).
- FR-012: If a correction request targets a deposit line that is not part of the handover, a handover that is not `disputed`, or a business date other than the handover's, then the system shall refuse it with `deposit-not-in-handover` or `correction-window-closed` and record nothing.
- FR-013: When a treasurer resolves a `disputed` handover with a note, the system shall post its latest count into the safe, book a shortage to the holder's staff receivable or a surplus to suspense, record a cash difference, and set the handover to `closed_short` or `closed_over` (was 0001/R5).
- FR-014: When the creator or the holder cancels an `open` handover, the system shall set it to `cancelled` and post nothing.

Shortages and surpluses

- FR-015: When a treasurer records a settlement of an open shortage with an amount, the system shall post the amount from the safe's receipt side against the holder's staff receivable and reduce the shortage's outstanding amount; when it reaches zero the shortage shall show `settled` (was 0001/R5).
- FR-016: If a settlement amount exceeds the shortage's outstanding amount, then the system shall refuse it with `settlement-exceeds-shortage` and post nothing.

Bank movements

- FR-017: When a treasurer records a transfer of cash from the safe to a bank account, or from a bank account to the safe, with an amount and a slip reference, the system shall post it on the posting date of FR-018 (was 0001/R6, "bank deposits").
- FR-018: When any savings operation posts a journal, the system shall date it on the unit's posting date: today in Asia/Jakarta if today's day close is not locked, otherwise the first weekday of the unit's `finance.school_week` after the latest locked date (was 0001/R6). This is the product's one business-day rule; 0011 (`NextPostingDay`), 0001, 0013 and 0016 use it and do not restate it.

Daily close

- FR-019: When a treasurer submits a day close for a business date with a count by denomination, the system shall compute the counted total, the opening amount, the expected amount and the line items of BR-011, and return them with the difference, in status `counted` (was 0001/R6).
- FR-020: If the business date is in the future, is already locked, follows an earlier unlocked business date that has postings, or has a handover in `open` or `disputed`, then the system shall refuse the day close with `day-close-in-future`, `day-already-closed`, `day-close-out-of-order` or `handovers-pending`.
- FR-021: If a denomination in a count is not in the unit's `finance.cash_denominations` setting, or appears twice, then the system shall refuse the count with `denomination-unknown` or `validation-failed`.
- FR-022: When a treasurer recounts a `counted` day close, the system shall record the new count and recompute the counted total and difference, keeping every earlier count.
- FR-023: When a treasurer locks a `counted` day close, the system shall in one transaction post any difference (a shortage to the locking treasurer's staff receivable, a surplus to suspense), record each staff custody account's balance at that moment, take the next number of series `finance.closing_report` for the closing report, set the day close to `locked` and publish `finance.day_closed` (was 0001/R6).
- FR-024: If the counted total differs from the expected amount and the lock request has no note, then the system shall refuse the lock with `difference-note-required`.
- FR-025: When a user with read access requests a locked day close as `application/pdf`, the system shall return the closing report (berita acara) with the unit's letterhead, the report number, the line items, the denomination count, the difference and its note, the staff custody balances at lock, and blank signature lines for the treasurer and the principal (was 0001/R6).

Treasurer task list

- FR-026: When a treasurer or principal opens the savings task list, the system shall return the tasks they can act on: handovers awaiting a count, disputed handovers, unclosed business dates with postings, and open shortages, ordered by the date the task arose and `id`.

Cross-cutting

- FR-027: When any write of this spec commits, the system shall record an audit entry in the same transaction with actor, role, unit, action (the permission), target, source and old and new values.
- FR-028: If the unit's `finance` entitlement is off, then the system shall refuse every operation of this spec with `module-not-active`; if it has lapsed, then the system shall serve reads and refuse writes with `module-read-only`. `listCustodyAccounts`, `getCustodyAccount` and `createBankAccount` are preparation operations (0006/FR-009): they also pass while a `finance` activation with a future start date is recorded, so 0016's opening balances can name the holding account before go-live.
- FR-029: When a write is retried with the same `Idempotency-Key` and body, the system shall return the first response with `Idempotent-Replayed: true` and post nothing again; with the same key and a different body it shall return `422 idempotency-key-reused`.

Corrections during a dispute (ADR 0020 Corrections)

- FR-030: When a deposit correction linked to a `disputed` handover is approved (0001/FR-019), the system shall, in the approval transaction, change the handover's expected amount by the corrected amount minus the recorded amount and keep the handover `disputed`, so the treasurer counts it again (FR-010) or resolves it (FR-013).
- FR-031: If a handover has a linked correction in `pending`, then the system shall refuse a count or a resolution of that handover with `handover-correction-pending` and post nothing.

## Business Rules

- BR-001: The person who counts or resolves a handover is never its holder; a handover holder who submits a count or a resolution is refused with 0005's shared `same-person-refused` (422).
- BR-002: A staff custody balance and a handover's expected amount are visible only to the holder and the principal, and to a treasurer only on a handover that is no longer `open`. Safe and bank balances are visible to the treasurer and the principal.
- BR-003: A surplus is booked to the unit's suspense account and is never spread over student savings balances; no operation of this spec posts to a student savings account. A deposit line found wrong during a dispute changes only through 0001's approved correction (a reversing journal plus a new entry, approved by a second person, with a new receipt).
- BR-004: A shortage stays booked as the holder's staff receivable until settlements cover it; no operation in v0.2.0 writes a shortage off.
- BR-005: No custody account balance (staff, safe or bank) is ever negative; a transfer, settlement or outflow that would make one negative is refused with `insufficient-cash`.
- BR-006: No journal is ever dated on a business date whose day close is locked (was 0001/R6).
- BR-007: Amounts are integer rupiah (`value.Rupiah`, `bigint`) end to end (was 0001/R12).
- BR-008: A unit has at most one day close per business date, and business dates with postings are locked in date order.
- BR-009: Counts, corrections, transfers, settlements, cash differences and day close snapshots are append-only; only the state of a handover, a day close and the unit's lock pointer change, each through its own operation.
- BR-010: A homeroom teacher or teller sees only their own custody account and its handovers.
- BR-011: The expected amount of a day close equals the safe's ledger balance at the end of the business date: opening amount (the safe's balance at the end of the previous locked date, or zero) plus handovers received, shortage settlements, transfers from banks and, on the unit's go-live day, opening balances held in the safe (0016), minus transfers to banks and every outflow from the safe recorded by spec 0013 (withdrawals and purpose payments) and, from v0.5.0, spec 0029 (payouts).
- BR-012: Every journal of this spec balances (sum of postings is zero) and is posted through `engines/ledger` (was 0001/R12).

## Quality Requirements

- NFR-001: The closing report PDF renders in at most 2 seconds at p95 for a day close of up to 60 handovers, so it is served by a GET (set by: conventions.md, "Files, documents and long work").
- NFR-002: Closing report numbers have 0 gaps and 0 duplicates per unit and year, including when two treasurers lock days of the same unit at the same moment (set by: ROADMAP ST-09.2).
- NFR-003: Latency of a handover count and a day close lock at p95: threshold: unset (OQ-4). Measurement: 200 counts and 20 locks under 0002's staging load profile, p95 recorded in the release notes (ST-14.10); no pass or fail until the threshold is set.
- NFR-004: The handover count, day close and task list screens work at 360 CSS pixels wide with no horizontal scroll (set by: ROADMAP case C12; width chosen in this spec as the smallest common low-end Android viewport).

## User Experience

- UX-001: The handover count screen shows the holder's name, the business date and one amount field labelled "Jumlah uang yang dihitung"; it shows no expected amount, no deposit total and no student list until the count is submitted.
- UX-002: A `disputed` handover shows "Selisih Rp…" with "kurang" or "lebih", the counts so far, and the actions "Hitung ulang" (treasurer), "Ajukan koreksi setoran" (holder) and "Selesaikan dengan selisih" (treasurer); while a correction waits it shows "Koreksi menunggu persetujuan" and hides "Hitung ulang" and "Selesaikan dengan selisih"; after the business date ends only "Selesaikan dengan selisih" remains.
- UX-003: The day close screen shows one row per denomination from the setting (notes, then coins, largest first) with a quantity field and the row subtotal, and a running counted total; the expected amount and line items appear only after "Simpan hitungan".
- UX-004: When today's day close is locked, every savings screen shows the banner "Kas hari ini sudah ditutup. Transaksi baru dicatat untuk tanggal {tanggal}." with the posting date in long Indonesian date format.
- UX-005: The task list shows each task with its kind, holder or date, amount where BR-002 allows it, and how long it has waited; with no tasks it shows "Tidak ada tugas yang menunggu."
- UX-006: When a count, correction, lock or settlement fails on the network, the form keeps every entered value, shows "Belum terkirim. Coba lagi." and retries with the same `Idempotency-Key`.

## Contract

Written to [the conventions](conventions.md#how-a-spec-writes-its-contract). Paths are relative to
`/api/v1/finance`. This spec tightens one rule: every state-changing POST on an existing resource takes
`If-Match: "version"` as a PATCH does, so a treasurer never acts on a state they have not seen.

### Operations (`finance`)

| Operation                   | Method and path                                             | Permission                     | Idempotency   | Success | Errors (codes)                                                                                                             | Covers                                 |
| --------------------------- | ----------------------------------------------------------- | ------------------------------ | ------------- | ------- | -------------------------------------------------------------------------------------------------------------------------- | -------------------------------------- |
| `getBusinessDay`            | `GET /savings/business-day`                                 | `finance.business_day.read`    | —             | 200     | —                                                                                                                          | FR-018, UX-004                         |
| `listCustodyAccounts`       | `GET /savings/custody-accounts`                             | `finance.custody.read`         | —             | 200     | —                                                                                                                          | FR-004, BR-002, BR-010                 |
| `getCustodyAccount`         | `GET /savings/custody-accounts/{custodyAccountId}`          | `finance.custody.read`         | —             | 200     | —                                                                                                                          | FR-004, BR-002, BR-010                 |
| `createBankAccount`         | `POST /savings/bank-accounts`                               | `finance.bank_account.create`  | key           | 201     | —                                                                                                                          | FR-003                                 |
| `createHandover`            | `POST /savings/handovers`                                   | `finance.handover.create`      | key           | 201     | `nothing-to-hand-over`, `handover-already-open`, `custody-account-not-staff`                                               | FR-005, FR-006, FR-007                 |
| `listHandovers`             | `GET /savings/handovers`                                    | `finance.handover.read`        | —             | 200     | —                                                                                                                          | FR-007, BR-010                         |
| `getHandover`               | `GET /savings/handovers/{handoverId}`                       | `finance.handover.read`        | —             | 200     | —                                                                                                                          | FR-007, BR-002                         |
| `countHandover`             | `POST /savings/handovers/{handoverId}/count`                | `finance.handover.count`       | key, If-Match | 200     | `handover-not-countable`, `same-person-refused`, `correction-window-closed`, `handover-correction-pending`                 | FR-008, FR-009, FR-010, FR-031, BR-001 |
| `requestHandoverCorrection` | `POST /savings/handovers/{handoverId}/corrections`          | `finance.handover.correct`     | key, If-Match | 201     | `deposit-not-in-handover`, `correction-window-closed`, `correction-unchanged`, `correction-pending`, `savings-not-cleared` | FR-011, FR-012                         |
| `resolveHandover`           | `POST /savings/handovers/{handoverId}/resolve`              | `finance.handover.resolve`     | key, If-Match | 200     | `handover-not-disputed`, `same-person-refused`, `handover-correction-pending`                                              | FR-013, FR-031, BR-001, BR-003, BR-004 |
| `cancelHandover`            | `POST /savings/handovers/{handoverId}/cancel`               | `finance.handover.cancel`      | If-Match      | 200     | `handover-not-open`                                                                                                        | FR-014                                 |
| `listCashDifferences`       | `GET /savings/cash-differences`                             | `finance.cash_difference.read` | —             | 200     | —                                                                                                                          | FR-013, FR-015, BR-004                 |
| `createShortageSettlement`  | `POST /savings/cash-differences/{differenceId}/settlements` | `finance.shortage.settle`      | key, If-Match | 201     | `settlement-exceeds-shortage`, `not-a-shortage`                                                                            | FR-015, FR-016                         |
| `createCashTransfer`        | `POST /savings/cash-transfers`                              | `finance.cash_transfer.create` | key           | 201     | `insufficient-cash`, `transfer-pair-not-allowed`, `custody-account-closed`                                                 | FR-017, BR-005                         |
| `listCashTransfers`         | `GET /savings/cash-transfers`                               | `finance.cash_transfer.read`   | —             | 200     | —                                                                                                                          | FR-017                                 |
| `createDayClose`            | `POST /savings/day-closes`                                  | `finance.day_close.create`     | key           | 201     | `day-close-in-future`, `day-already-closed`, `day-close-out-of-order`, `handovers-pending`, `denomination-unknown`         | FR-019, FR-020, FR-021, BR-008, BR-011 |
| `recountDayClose`           | `POST /savings/day-closes/{dayCloseId}/recount`             | `finance.day_close.create`     | key, If-Match | 200     | `day-already-closed`, `denomination-unknown`                                                                               | FR-021, FR-022                         |
| `lockDayClose`              | `POST /savings/day-closes/{dayCloseId}/lock`                | `finance.day_close.lock`       | key, If-Match | 200     | `day-already-closed`, `difference-note-required`, `handovers-pending`                                                      | FR-023, FR-024, BR-006, NFR-002        |
| `listDayCloses`             | `GET /savings/day-closes`                                   | `finance.day_close.read`       | —             | 200     | —                                                                                                                          | FR-019, FR-023                         |
| `getDayClose`               | `GET /savings/day-closes/{dayCloseId}`                      | `finance.day_close.read`       | —             | 200     | `day-close-not-locked` (PDF only)                                                                                          | FR-025, NFR-001                        |
| `listSavingsTasks`          | `GET /savings/tasks`                                        | `finance.task.read`            | —             | 200     | —                                                                                                                          | FR-026, UX-005                         |

Role → permission matrix (seeded by `access`, spec 0005):

| Permission                     | operator | treasurer | teller | homeroom_teacher | principal | foundation_board |
| ------------------------------ | -------- | --------- | ------ | ---------------- | --------- | ---------------- |
| `finance.business_day.read`    | yes      | yes       | yes    | yes              | yes       | yes (read)       |
| `finance.custody.read`         | —        | yes       | own    | own              | yes       | yes (read)       |
| `finance.bank_account.create`  | —        | —         | —      | —                | yes       | —                |
| `finance.handover.create`      | —        | yes       | own    | own              | —         | —                |
| `finance.handover.read`        | —        | yes       | own    | own              | yes       | yes (read)       |
| `finance.handover.count`       | —        | yes       | —      | —                | yes       | —                |
| `finance.handover.correct`     | —        | —         | own    | own              | —         | —                |
| `finance.handover.resolve`     | —        | yes       | —      | —                | yes       | —                |
| `finance.handover.cancel`      | —        | yes       | own    | own              | —         | —                |
| `finance.cash_difference.read` | —        | yes       | own    | own              | yes       | yes (read)       |
| `finance.shortage.settle`      | —        | yes       | —      | —                | —         | —                |
| `finance.cash_transfer.create` | —        | yes       | —      | —                | —         | —                |
| `finance.cash_transfer.read`   | —        | yes       | —      | —                | yes       | yes (read)       |
| `finance.day_close.create`     | —        | yes       | —      | —                | —         | —                |
| `finance.day_close.lock`       | —        | yes       | —      | —                | —         | —                |
| `finance.day_close.read`       | —        | yes       | —      | —                | yes       | yes (read)       |
| `finance.task.read`            | —        | yes       | —      | —                | yes       | —                |

The principal counts and resolves handovers only as a stand-in when the treasurer is the holder (a treasurer who
also works the teller desk). The foundation board reads through its read-only unit membership; its scope cannot write.
`finance.handover.correct` only _requests_ a correction; approving it is `finance.correction.approve` of 0001
(principal per 0005). `requestHandoverCorrection` takes `HandoverCorrectionRequest` and returns 0001's
`DepositCorrection` with `handoverId` set.

Query parameters:

- `listCustodyAccounts`: `kind` (`staff`, `safe`, `bank`), `status` (`active`, `closed`), `limit`, `cursor`. Default
  limit 100 (a unit has at most a few dozen accounts).
- `listHandovers`: `status` (repeatable), `custodyAccountId`, `businessDateFrom`, `businessDateTo`, `limit`,
  `cursor`. Order: `createdAt` descending, then `id` descending.
- `listCashDifferences`: `kind`, `status` (`open`, `settled`, `in_suspense`), `holderStaffId`, `limit`, `cursor`.
  Order: `businessDate` descending, then `id` descending.
- `listCashTransfers`: `businessDateFrom`, `businessDateTo`, `limit`, `cursor`. Order: `createdAt` descending, `id`
  descending.
- `listDayCloses`: `businessDateFrom`, `businessDateTo`, `status`, `limit`, `cursor`. Order: `businessDate`
  descending, then `id` descending.
- `listSavingsTasks`: `limit`, `cursor`. Order: `since` ascending, then `targetId`.

### Schemas

```yaml
# Shared building blocks. Rupiah fields are whole rupiah; Text fields refuse control characters.
components:
  schemas:
    Id: { type: string, format: uuid }
    Date: { type: string, format: date, description: Calendar day in Asia/Jakarta. }
    Instant: { type: string, format: date-time }
    Version: { type: integer, format: int32, minimum: 1 }
    Rupiah: { type: integer, format: int64, minimum: 0, maximum: 1000000000000 }
    PositiveRupiah: { type: integer, format: int64, minimum: 1, maximum: 1000000000000 }
    SignedRupiah:
      type: integer
      format: int64
      minimum: -1000000000000
      maximum: 1000000000000
      description: Counted minus expected; negative is a shortage.
    Text200: { type: string, maxLength: 200, pattern: "^[^\\x00-\\x1f]*$" }
    Reason: { type: string, minLength: 10, maxLength: 200, pattern: "^[^\\x00-\\x1f]*$" }
    Cursor: { type: string, maxLength: 200 }
    BusinessDay:
      type: object
      required: [today, postingDate, todayLocked]
      properties:
        today: { $ref: "#/components/schemas/Date" }
        postingDate: { $ref: "#/components/schemas/Date" }
        todayLocked: { type: boolean }
        oldestUnlockedDate:
          $ref: "#/components/schemas/Date"
          description: Earliest date with postings and no locked close; absent when none.
    CustodyAccount:
      type: object
      required: [id, kind, label, status, version, createdAt]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        kind: { type: string, enum: [staff, safe, bank] }
        holderStaffId: { $ref: "#/components/schemas/Id", description: Present when kind is staff. }
        holderRole: { type: string, enum: [homeroom_teacher, teller] }
        label: { type: string, minLength: 1, maxLength: 60, pattern: "^[^\\x00-\\x1f]*$" }
        bankName: { type: string, minLength: 2, maxLength: 60, pattern: "^[^\\x00-\\x1f]*$" }
        accountNumberLast4: { type: string, pattern: "^[0-9]{4}$" }
        balance: { $ref: "#/components/schemas/Rupiah", description: Absent when BR-002 hides it. }
        status: { type: string, enum: [active, closed] }
        version: { $ref: "#/components/schemas/Version" }
        createdAt: { $ref: "#/components/schemas/Instant" }
    CreateBankAccountRequest:
      type: object
      required: [label, bankName, accountNumberLast4]
      additionalProperties: false
      properties:
        label: { type: string, minLength: 1, maxLength: 60, pattern: "^[^\\x00-\\x1f]*$" }
        bankName: { type: string, minLength: 2, maxLength: 60, pattern: "^[^\\x00-\\x1f]*$" }
        accountNumberLast4: { type: string, pattern: "^[0-9]{4}$", example: "4821" }
    CreateHandoverRequest:
      type: object
      required: [custodyAccountId]
      additionalProperties: false
      properties:
        custodyAccountId: { $ref: "#/components/schemas/Id" }
        note: { $ref: "#/components/schemas/Text200" }
    HandoverCount:
      type: object
      required: [countedAmount, countedBy, countedAt]
      properties:
        countedAmount: { $ref: "#/components/schemas/Rupiah" }
        countedBy: { $ref: "#/components/schemas/Id" }
        countedAt: { $ref: "#/components/schemas/Instant" }
    Handover:
      type: object
      required:
        [
          id,
          custodyAccountId,
          holderStaffId,
          businessDate,
          status,
          counts,
          correctionCount,
          createdBy,
          createdAt,
          version,
        ]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        custodyAccountId: { $ref: "#/components/schemas/Id" }
        holderStaffId: { $ref: "#/components/schemas/Id" }
        businessDate: { $ref: "#/components/schemas/Date" }
        status:
          { type: string, enum: [open, closed, disputed, closed_short, closed_over, cancelled] }
        expectedAmount:
          $ref: "#/components/schemas/Rupiah"
          description: Absent while open (FR-007) and for callers BR-002 excludes.
        differenceAmount:
          $ref: "#/components/schemas/SignedRupiah"
          description: Latest count minus expected; absent when expectedAmount is absent.
        counts: { type: array, maxItems: 20, items: { $ref: "#/components/schemas/HandoverCount" } }
        correctionCount:
          {
            type: integer,
            format: int32,
            minimum: 0,
            description: Approved corrections linked to this handover.,
          }
        pendingCorrectionId:
          {
            $ref: "#/components/schemas/Id",
            description: The linked 0001 correction awaiting a decision (FR-031); absent when none.,
          }
        resolutionNote: { $ref: "#/components/schemas/Text200" }
        cashDifferenceId: { $ref: "#/components/schemas/Id" }
        createdBy: { $ref: "#/components/schemas/Id" }
        createdAt: { $ref: "#/components/schemas/Instant" }
        closedAt: { $ref: "#/components/schemas/Instant" }
        version: { $ref: "#/components/schemas/Version" }
    CountHandoverRequest:
      type: object
      required: [countedAmount]
      additionalProperties: false
      properties:
        countedAmount: { $ref: "#/components/schemas/Rupiah" }
    HandoverCorrectionRequest:
      type: object
      required: [depositLineId, correctAmount, reason]
      additionalProperties: false
      properties:
        depositLineId: { $ref: "#/components/schemas/Id" }
        correctAmount:
          type: integer
          format: int64
          minimum: 0
          maximum: 100000000
          description: What the student actually deposited; 0 if nothing. Same cap as a deposit line (0001).
        reason: { $ref: "#/components/schemas/Reason" }
    ResolveHandoverRequest:
      type: object
      required: [note]
      additionalProperties: false
      properties:
        note: { $ref: "#/components/schemas/Reason" }
    CashDifference:
      type: object
      required:
        [
          id,
          kind,
          source,
          sourceId,
          custodyAccountId,
          amount,
          outstandingAmount,
          status,
          businessDate,
          createdAt,
          version,
        ]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        kind: { type: string, enum: [shortage, surplus] }
        source: { type: string, enum: [handover, day_close] }
        sourceId: { $ref: "#/components/schemas/Id" }
        custodyAccountId: { $ref: "#/components/schemas/Id" }
        holderStaffId:
          { $ref: "#/components/schemas/Id", description: Staff the shortage is booked to. }
        amount: { $ref: "#/components/schemas/PositiveRupiah" }
        outstandingAmount:
          { $ref: "#/components/schemas/Rupiah", description: Equals amount for a surplus. }
        status: { type: string, enum: [open, settled, in_suspense] }
        businessDate: { $ref: "#/components/schemas/Date" }
        createdAt: { $ref: "#/components/schemas/Instant" }
        version:
          { $ref: "#/components/schemas/Version", description: Increments with each settlement. }
    ShortageSettlementRequest:
      type: object
      required: [amount]
      additionalProperties: false
      properties:
        amount: { $ref: "#/components/schemas/PositiveRupiah" }
        note: { $ref: "#/components/schemas/Text200" }
    ShortageSettlement:
      type: object
      required: [id, differenceId, amount, outstandingAmount, businessDate, createdBy, createdAt]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        differenceId: { $ref: "#/components/schemas/Id" }
        amount: { $ref: "#/components/schemas/PositiveRupiah" }
        outstandingAmount: { $ref: "#/components/schemas/Rupiah" }
        businessDate: { $ref: "#/components/schemas/Date" }
        createdBy: { $ref: "#/components/schemas/Id" }
        createdAt: { $ref: "#/components/schemas/Instant" }
    CreateCashTransferRequest:
      type: object
      required: [fromAccountId, toAccountId, amount, reference]
      additionalProperties: false
      properties:
        fromAccountId: { $ref: "#/components/schemas/Id" }
        toAccountId: { $ref: "#/components/schemas/Id" }
        amount: { $ref: "#/components/schemas/PositiveRupiah" }
        reference: { type: string, minLength: 1, maxLength: 40, pattern: "^[^\\x00-\\x1f]*$" }
    CashTransfer:
      type: object
      required:
        [
          id,
          kind,
          fromAccountId,
          toAccountId,
          amount,
          reference,
          businessDate,
          createdBy,
          createdAt,
        ]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        kind: { type: string, enum: [safe_to_bank, bank_to_safe] }
        fromAccountId: { $ref: "#/components/schemas/Id" }
        toAccountId: { $ref: "#/components/schemas/Id" }
        amount: { $ref: "#/components/schemas/PositiveRupiah" }
        reference: { type: string, maxLength: 40 }
        businessDate: { $ref: "#/components/schemas/Date" }
        createdBy: { $ref: "#/components/schemas/Id" }
        createdAt: { $ref: "#/components/schemas/Instant" }
    DenominationCount:
      type: object
      required: [value, form, quantity]
      additionalProperties: false
      properties:
        value: { type: integer, format: int64, minimum: 1, maximum: 1000000 }
        form: { type: string, enum: [note, coin] }
        quantity: { type: integer, format: int32, minimum: 0, maximum: 100000 }
    DenominationList:
      type: array
      minItems: 1
      maxItems: 30
      items: { $ref: "#/components/schemas/DenominationCount" }
    CreateDayCloseRequest:
      type: object
      required: [businessDate, denominations]
      additionalProperties: false
      properties:
        businessDate: { $ref: "#/components/schemas/Date" }
        denominations: { $ref: "#/components/schemas/DenominationList" }
    RecountDayCloseRequest:
      type: object
      required: [denominations]
      additionalProperties: false
      properties:
        denominations: { $ref: "#/components/schemas/DenominationList" }
    LockDayCloseRequest:
      type: object
      additionalProperties: false
      properties:
        note:
          type: string
          minLength: 10
          maxLength: 500
          pattern: "^[^\\x00-\\x1f]*$"
          description: Required when differenceAmount is not 0 (FR-024).
    DayCloseLine:
      type: object
      required: [kind, amount, count]
      properties:
        kind:
          type: string
          enum:
            [
              handover_in,
              opening_balance_in,
              shortage_settlement_in,
              bank_to_safe,
              safe_to_bank,
              withdrawal_out,
              purpose_payment_out,
              payout_out,
            ]
        amount: { $ref: "#/components/schemas/Rupiah" }
        count: { type: integer, format: int32, minimum: 0 }
    StaffCustodyAtLock:
      type: object
      required: [custodyAccountId, holderStaffId, amount]
      properties:
        custodyAccountId: { $ref: "#/components/schemas/Id" }
        holderStaffId: { $ref: "#/components/schemas/Id" }
        amount: { $ref: "#/components/schemas/PositiveRupiah" }
    DayClose:
      type: object
      required:
        - id
        - businessDate
        - status
        - openingAmount
        - lines
        - expectedAmount
        - countedAmount
        - differenceAmount
        - denominations
        - countAttempts
        - createdBy
        - createdAt
        - version
      properties:
        id: { $ref: "#/components/schemas/Id" }
        businessDate: { $ref: "#/components/schemas/Date" }
        status: { type: string, enum: [counted, locked] }
        openingAmount: { $ref: "#/components/schemas/Rupiah" }
        lines: { type: array, maxItems: 20, items: { $ref: "#/components/schemas/DayCloseLine" } }
        expectedAmount: { $ref: "#/components/schemas/Rupiah" }
        countedAmount: { $ref: "#/components/schemas/Rupiah" }
        differenceAmount: { $ref: "#/components/schemas/SignedRupiah" }
        denominations:
          { $ref: "#/components/schemas/DenominationList", description: The latest count. }
        countAttempts: { type: integer, format: int32, minimum: 1 }
        note: { type: string, maxLength: 500 }
        reportNumber: { type: string, maxLength: 40, description: Present when locked. }
        cashDifferenceId: { $ref: "#/components/schemas/Id" }
        staffCustodyAtLock:
          type: array
          maxItems: 200
          items: { $ref: "#/components/schemas/StaffCustodyAtLock" }
        createdBy: { $ref: "#/components/schemas/Id" }
        createdAt: { $ref: "#/components/schemas/Instant" }
        lockedBy: { $ref: "#/components/schemas/Id" }
        lockedAt: { $ref: "#/components/schemas/Instant" }
        version: { $ref: "#/components/schemas/Version" }
    SavingsTask:
      type: object
      required: [kind, since]
      properties:
        kind:
          type: string
          enum:
            - handover_awaiting_count
            - handover_disputed
            - day_unclosed
            - shortage_open
            - deduction_awaiting_guardian
            - purpose_change_awaiting_approval
            - purpose_payment_awaiting_approval
            - withdrawal_awaiting_authorization
          description: The last four are defined by 0013/FR-025. Clients show an unknown kind as a generic task.
        targetId:
          $ref: "#/components/schemas/Id"
          description: The handover, day close or cash difference; absent for day_unclosed without a close.
        businessDate: { $ref: "#/components/schemas/Date" }
        holderStaffId: { $ref: "#/components/schemas/Id" }
        amount: { $ref: "#/components/schemas/Rupiah", description: Absent when BR-002 hides it. }
        since: { $ref: "#/components/schemas/Instant" }
```

Every list returns a page `{ items: [X], nextCursor }` with `items` at most 200 and `nextCursor` (`Cursor`) absent on
the last page: `CustodyAccountPage`, `HandoverPage`, `CashDifferencePage`, `CashTransferPage`, `DayClosePage`,
`SavingsTaskPage`.

Headers: every POST that takes `key` requires `Idempotency-Key` (1–64 characters, `[A-Za-z0-9_-]`); keys of this spec
move or may move money and are kept for good. `If-Match: "version"` is required where the table says so (`428`
without it, `412` when stale).

### Errors

| Code                          | Status | Title (shown to users)                       | When                                                                                                   |
| ----------------------------- | ------ | -------------------------------------------- | ------------------------------------------------------------------------------------------------------ |
| `nothing-to-hand-over`        | 422    | Tidak ada uang yang perlu diserahkan         | The custody balance is 0 (FR-006)                                                                      |
| `handover-already-open`       | 409    | Serah terima sebelumnya belum selesai        | The account has an `open` or `disputed` handover (FR-006)                                              |
| `custody-account-not-staff`   | 422    | Akun kas ini bukan milik petugas             | A handover names a safe or bank account                                                                |
| `handover-not-countable`      | 409    | Serah terima ini tidak bisa dihitung lagi    | A count on a handover that is not `open` or `disputed`                                                 |
| `handover-not-disputed`       | 409    | Serah terima ini tidak dalam status selisih  | Resolve on a handover that is not `disputed`                                                           |
| `handover-not-open`           | 409    | Serah terima ini sudah dihitung              | Cancel after a count                                                                                   |
| `deposit-not-in-handover`     | 422    | Setoran ini bukan bagian dari serah terima   | The deposit line was not recorded by the holder into this custody account before the handover (FR-012) |
| `correction-window-closed`    | 409    | Koreksi hanya bisa pada hari yang sama       | Correction or recount after the handover's business date, or on a handover not `disputed`              |
| `correction-unchanged`        | 422    | Jumlah koreksi sama dengan jumlah tercatat   | `correctAmount` equals the recorded amount                                                             |
| `settlement-exceeds-shortage` | 422    | Pelunasan melebihi sisa kekurangan           | FR-016                                                                                                 |
| `not-a-shortage`              | 422    | Hanya kekurangan yang bisa dilunasi          | A settlement on a surplus                                                                              |
| `insufficient-cash`           | 422    | Uang di kas tidak cukup                      | The source account would go negative (BR-005)                                                          |
| `transfer-pair-not-allowed`   | 422    | Pemindahan ini tidak diizinkan               | A transfer that is not safe → bank or bank → safe                                                      |
| `custody-account-closed`      | 409    | Akun kas sudah ditutup                       | A transfer to or from a closed account                                                                 |
| `day-close-in-future`         | 422    | Tanggal tutup kas belum tiba                 | `businessDate` after today in Asia/Jakarta                                                             |
| `day-already-closed`          | 409    | Kas tanggal ini sudah ditutup                | The business date is locked                                                                            |
| `day-close-out-of-order`      | 409    | Tutup dulu kas tanggal sebelumnya            | An earlier business date with postings is not locked; `detail` names the date (BR-008)                 |
| `handovers-pending`           | 409    | Masih ada serah terima yang belum selesai    | An `open` or `disputed` handover has this business date                                                |
| `denomination-unknown`        | 422    | Pecahan uang tidak dikenal                   | A value and form pair not in `finance.cash_denominations` (FR-021)                                     |
| `difference-note-required`    | 422    | Tulis keterangan selisih sebelum menutup kas | FR-024                                                                                                 |
| `day-close-not-locked`        | 409    | Berita acara tersedia setelah kas ditutup    | PDF requested for a `counted` day close                                                                |
| `handover-correction-pending` | 409    | Koreksi setoran masih menunggu persetujuan   | A count or resolution while a linked correction is `pending` (FR-031)                                  |

`same-person-refused` (422, title "Persetujuan harus oleh orang lain") is 0005's shared code, returned when the counter
or resolver is the holder (BR-001). `correction-pending` is 0001's.

### Events

| Event                        | Published when                                               | Payload               | Consumers                                                                     |
| ---------------------------- | ------------------------------------------------------------ | --------------------- | ----------------------------------------------------------------------------- |
| `finance.handover_submitted` | A handover is submitted for counting (FR-005)                | `HandoverSubmittedV1` | notify (0015): eligible holders of `finance.handover.count`, email and in-app |
| `finance.handover_closed`    | A handover reaches `closed`, `closed_short` or `closed_over` | `HandoverClosedV1`    | notify (0015): the holder                                                     |
| `finance.handover_disputed`  | A count differs from the expected amount (FR-009)            | `HandoverDisputedV1`  | notify (0015): the holder and the principal                                   |
| `finance.shortage_recorded`  | A shortage cash difference is booked                         | `ShortageRecordedV1`  | notify (0015): the principal                                                  |
| `finance.day_closed`         | A day close is locked (FR-023)                               | `DayClosedV1`         | notify (0015): the principal                                                  |

```yaml
components:
  schemas:
    HandoverSubmittedV1:
      required:
        [schema_version, unit_id, handover_id, custody_account_id, holder_staff_id, business_date]
      properties:
        schema_version: { type: integer, enum: [1] }
        unit_id: { type: string, format: uuid }
        handover_id: { $ref: "#/components/schemas/Id" }
        custody_account_id: { $ref: "#/components/schemas/Id" }
        holder_staff_id: { $ref: "#/components/schemas/Id" }
        business_date: { $ref: "#/components/schemas/Date" }
    HandoverClosedV1:
      required:
        [
          schema_version,
          unit_id,
          handover_id,
          holder_staff_id,
          status,
          expected_amount,
          counted_amount,
        ]
      properties:
        schema_version: { type: integer, enum: [1] }
        unit_id: { type: string, format: uuid }
        handover_id: { $ref: "#/components/schemas/Id" }
        holder_staff_id: { $ref: "#/components/schemas/Id" }
        status: { type: string, enum: [closed, closed_short, closed_over] }
        expected_amount: { $ref: "#/components/schemas/Rupiah" }
        counted_amount: { $ref: "#/components/schemas/Rupiah" }
    HandoverDisputedV1:
      required:
        [
          schema_version,
          unit_id,
          handover_id,
          holder_staff_id,
          counted_by,
          expected_amount,
          counted_amount,
        ]
      properties:
        schema_version: { type: integer, enum: [1] }
        unit_id: { type: string, format: uuid }
        handover_id: { $ref: "#/components/schemas/Id" }
        holder_staff_id: { $ref: "#/components/schemas/Id" }
        counted_by: { $ref: "#/components/schemas/Id" }
        expected_amount: { $ref: "#/components/schemas/Rupiah" }
        counted_amount: { $ref: "#/components/schemas/Rupiah" }
    ShortageRecordedV1:
      required: [schema_version, unit_id, difference_id, source, source_id, holder_staff_id, amount]
      properties:
        schema_version: { type: integer, enum: [1] }
        unit_id: { type: string, format: uuid }
        difference_id: { $ref: "#/components/schemas/Id" }
        source: { type: string, enum: [handover, day_close] }
        source_id: { $ref: "#/components/schemas/Id" }
        holder_staff_id: { $ref: "#/components/schemas/Id" }
        amount: { $ref: "#/components/schemas/PositiveRupiah" }
    DayClosedV1:
      required:
        [
          schema_version,
          unit_id,
          day_close_id,
          business_date,
          expected_amount,
          counted_amount,
          difference_amount,
          report_number,
          locked_by,
        ]
      properties:
        schema_version: { type: integer, enum: [1] }
        unit_id: { type: string, format: uuid }
        day_close_id: { $ref: "#/components/schemas/Id" }
        business_date: { $ref: "#/components/schemas/Date" }
        expected_amount: { $ref: "#/components/schemas/Rupiah" }
        counted_amount: { $ref: "#/components/schemas/Rupiah" }
        difference_amount: { $ref: "#/components/schemas/SignedRupiah" }
        report_number: { type: string, maxLength: 40 }
        locked_by: { $ref: "#/components/schemas/Id" }
```

Consumed: `entitlement.activation_scheduled` and `entitlement.module_activated` (FR-001; create the safe, suspense
account and posting calendar row once per unit with `event.Once`; the second finds them present and does nothing).

### Module contracts

Finance adds to `contract.go` (other modules, for example fees in spec 0019, date their postings the same way):

```go
// BusinessDay is the unit's posting calendar state (FR-018).
type BusinessDay struct {
	Today              value.Date
	PostingDate        value.Date
	TodayLocked        bool
	OldestUnlockedDate *value.Date
}

type Service interface {
	// existing: SavingsBalance(ctx context.Context, account value.ID) (Balance, error)

	// BusinessDay returns the posting calendar of the unit in the request scope.
	BusinessDay(ctx context.Context) (BusinessDay, error)
}
```

Inside finance, every savings use case (deposits in 0001, debits in 0013, this spec) obtains its posting date from
one internal port in the same transaction as its journal:

```go
// PostingCalendar locks the unit's lock-pointer row FOR SHARE and returns the posting date (FR-018, BR-006).
type PostingCalendar interface {
	PostingDate(ctx context.Context, tx pgx.Tx) (value.Date, error)
}

// HandoverCorrections is called by 0001's correction approval, in its transaction, for a correction linked to a
// disputed handover (FR-030). It locks the handover FOR UPDATE, refuses one that is no longer disputed, and changes
// its expected amount by delta (corrected minus recorded amount).
type HandoverCorrections interface {
	ApplyApproved(ctx context.Context, tx pgx.Tx, handoverID value.ID, delta value.Rupiah) error
}
```

Consumed:

| Contract       | Function                                                                                                                                                                                            | Used for                                |
| -------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------- |
| access         | `Can(ctx, permission, target)`, `ClassGroupsOf(ctx, StaffID)`                                                                                                                                       | Permission and holder relation          |
| audit          | `Record(ctx, tx, audit.Entry)`, `RecordRead(ctx, audit.Read)`                                                                                                                                       | FR-027; reads of custody balances       |
| entitlement    | `Check(ctx, "finance", write)`                                                                                                                                                                      | FR-028                                  |
| setting        | `Policy(ctx, key, on, &out)` for `finance.cash_denominations`, `finance.school_week`, `finance.handover_due_time` and `finance.day_close_time`. `NextNumber(ctx, tx, "finance.closing_report", on)` | FR-021, FR-018, FR-023, FR-026          |
| org            | `Unit(ctx, UnitID)`, `Letterhead(ctx, UnitID)`                                                                                                                                                      | Closing report header                   |
| people         | `Staff(ctx, StaffID, on) (StaffInfo, error)` (0007)                                                                                                                                                 | Names on the closing report and screens |
| document       | `RenderPDF(ctx, "finance/day_close_report", data)`                                                                                                                                                  | FR-025                                  |
| engines/ledger | `Post(ctx, tx, ledger.Journal)`, `Balance(ctx, AccountID, on)`                                                                                                                                      | Every journal; expected amounts         |

Use the values and defaults from the [0010 policy registry](0010-settings-and-numbering.md#policy-registry-pilot).
Cash counts read `finance.cash_denominations` into `[]setting.Denomination`. The posting calendar reads
`finance.school_week` into ISO weekdays (`[]int32`). Task deadlines read `finance.handover_due_time` and
`finance.day_close_time` into `setting.TimeOfDay`.

Numbering series: `finance.closing_report` of the [0010 number series registry](0010-settings-and-numbering.md#number-series-registry-pilot),
per unit and calendar year, default format `BA/{ROM}/{YYYY}/{SEQ:4}` as 0010 declares it; the unit may change the
format through 0010.

### Later-release module contracts

Each declaration applies starting with the indicated release and remains subject to that release’s activation and scope checks.

#### Release v0.3.0, for 0019

**Segregated receipt custody and bank verification.** `ResolveReceiptCustody(ctx context.Context, tx pgx.Tx, stream, channel string, bankID *value.ID) (ledger.AccountID, error)`
and `VerifyReceiptBankCredit(ctx context.Context, tx pgx.Tx, bankID value.ID, evidenceID value.ID, reference string, on value.Date, amount value.Rupiah) (VerifiedBankCredit, error)`.
`stream` is `fees` or `contributions`. Resolve the caller's own pocket for cash (treasurer may use the safe),
or an approved destination for verified transfers. Evidence is the treasury actor’s authenticated attestation against bank records, stored with the canonical credit and restricted school reference. If that verified credit already exists, reuse its verification evidence for the deduplication check. Extend counted custody, handovers and bank movement to segregate these streams in 0012. Return approved streams and the provider-settlement restriction on the existing bank/custody list. Consume the 0020 settlement flow’s `GatewaySettlementDestination(ctx context.Context, tx pgx.Tx, bankID value.ID, purpose string) (ledger.AccountSpec, error)` for settlement claims, keeping the ordinary desk resolver separate. Savings reconciliation retains its original scope.

#### Release v0.3.0, for 0020

**Gateway settlement destinations.** `GatewaySettlementDestination(ctx context.Context, tx pgx.Tx, bankID value.ID, purpose string) (ledger.AccountSpec, error)`.
Return the approved unit-owned destination with the correct feature stream. Provide the provider-settlement
marker for counter and reconciliation use. Make separate fee and Savings balances enforceable.

#### Release v0.3.0, for 0021

**Exit finance cutoff.** `ExitFinanceCutoff(ctx context.Context, tx pgx.Tx, agreementID value.ID) (ExitFinanceCutoff, error)`.
The cutoff returns the scoped unit, last lock date, available history boundary and readiness decision with unresolved posting exception codes. Use the unchanged 0011 ledger reads, 0013 pending obligations and accepted settlements from 0019 and 0020 if those flows are enabled. Register custody books and source proof as `export.Source` and implement `ExitDisposition.Apply` for eligible classes through 0008. Readiness never generates balancing entries, locks a day or closes an account.

#### Release v0.4.0, for 0027

**Custody and close task source.**

```go
PendingTasks(ctx context.Context, after *TaskKey, limit int32) ([]PendingTask, error)
ObserveTask(ctx context.Context, tx pgx.Tx, key TaskKey, lock bool) (*PendingTask, error)
CanActOnTask(ctx context.Context, tx pgx.Tx, key TaskKey, staffID value.ID) (bool, error)
TaskActors(ctx context.Context, tx pgx.Tx, key TaskKey, after value.ID, limit int32) ([]value.ID, error)
```

Expose `handover_count`, `handover_resolution`, `day_close_create` and `day_close_lock` with the existing finance predicates. Hide expected cash before the count. Lock the current phase or the owner posting calendar for date-based close. Implement the exact 0027 provider interface and register at composition using the `kernel/discovery` types defined in 0027.

## Data

All tables live in schema `finance`. Every table has `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`,
`ENABLE` and `FORCE ROW LEVEL SECURITY`, the tenancy policy of ADR 0006 (`USING` current or readable units, `WITH
CHECK` current unit), and a grant to `cendekia_app`. Foreign keys between finance tables include `unit_id` (as in
migration 0003). Append-only tables get `SELECT, INSERT` only and the `refuse_entry_change` trigger for `UPDATE`,
`DELETE` and `TRUNCATE`. Each new table gets a tenant isolation test.

- `custody_account` (SELECT, INSERT, UPDATE): `id uuid PK`; `unit_id`; `kind text CHECK (kind IN ('staff','safe','bank'))`; `holder_staff_id uuid`; `holder_role text CHECK (holder_role IN ('homeroom_teacher','teller'))`; `label text NOT NULL CHECK (length(label) BETWEEN 1 AND 60)`; `bank_name text CHECK (length(bank_name) <= 60)`; `account_number_last4 text CHECK (account_number_last4 ~ '^[0-9]{4}$')`; `ledger_account_id uuid NOT NULL`; `status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','closed'))`; `version int NOT NULL DEFAULT 1`; `created_by uuid NOT NULL`; `created_at timestamptz NOT NULL DEFAULT now()`; `CHECK ((kind = 'staff') = (holder_staff_id IS NOT NULL))`; `UNIQUE (unit_id, id)`.
- `suspense_account` (SELECT, INSERT): `unit_id PK`; `ledger_account_id uuid NOT NULL`; `created_at timestamptz NOT NULL DEFAULT now()`.
- `posting_calendar` (SELECT, INSERT, UPDATE): `id uuid PK`; `unit_id` `UNIQUE`; `locked_through date` (latest locked business date, NULL before the first lock); `version int NOT NULL DEFAULT 1`.
- `handover` (SELECT, INSERT, UPDATE): `id uuid PK`; `unit_id`; `custody_account_id uuid NOT NULL`, FK `(unit_id, custody_account_id)` → `custody_account`; `holder_staff_id uuid NOT NULL`; `business_date date NOT NULL`; `status text NOT NULL CHECK (status IN ('open','closed','disputed','closed_short','closed_over','cancelled'))`; `expected_amount bigint NOT NULL CHECK (expected_amount >= 0)`; `note text CHECK (length(note) <= 200)`; `resolution_note text CHECK (length(resolution_note) <= 200)`; `journal_id uuid`; `created_by uuid NOT NULL`; `created_at timestamptz NOT NULL DEFAULT now()`; `closed_at timestamptz`; `version int NOT NULL DEFAULT 1`; `UNIQUE (unit_id, id)`.
- `handover_count` (SELECT, INSERT): `id uuid PK`; `unit_id`; `handover_id uuid NOT NULL` FK with unit; `counted_amount bigint NOT NULL CHECK (counted_amount >= 0)`; `expected_amount bigint NOT NULL` (at the time of the count); `counted_by uuid NOT NULL`; `counted_at timestamptz NOT NULL DEFAULT now()`.
- `cash_difference` (SELECT, INSERT): `id uuid PK`; `unit_id`; `kind text CHECK (kind IN ('shortage','surplus'))`; `source text CHECK (source IN ('handover','day_close'))`; `source_id uuid NOT NULL`; `custody_account_id uuid NOT NULL` FK with unit; `holder_staff_id uuid`; `amount bigint NOT NULL CHECK (amount > 0)`; `business_date date NOT NULL`; `journal_id uuid NOT NULL`; `created_at timestamptz NOT NULL DEFAULT now()`; `UNIQUE (unit_id, source, source_id)`; `UNIQUE (unit_id, id)`.
- `shortage_settlement` (SELECT, INSERT): `id uuid PK`; `unit_id`; `difference_id uuid NOT NULL` FK with unit; `amount bigint NOT NULL CHECK (amount > 0)`; `note text CHECK (length(note) <= 200)`; `business_date date NOT NULL`; `journal_id uuid NOT NULL`; `created_by uuid NOT NULL`; `created_at timestamptz NOT NULL DEFAULT now()`.
- `cash_transfer` (SELECT, INSERT): `id uuid PK`; `unit_id`; `kind text CHECK (kind IN ('safe_to_bank','bank_to_safe'))`; `from_account_id uuid NOT NULL`, `to_account_id uuid NOT NULL` FKs with unit; `amount bigint NOT NULL CHECK (amount > 0)`; `reference text NOT NULL CHECK (length(reference) BETWEEN 1 AND 40)`; `business_date date NOT NULL`; `journal_id uuid NOT NULL`; `created_by uuid NOT NULL`; `created_at timestamptz NOT NULL DEFAULT now()`.
- `day_close` (SELECT, INSERT, UPDATE): `id uuid PK`; `unit_id`; `business_date date NOT NULL`; `status text NOT NULL CHECK (status IN ('counted','locked'))`; `opening_amount bigint NOT NULL CHECK (opening_amount >= 0)`; `expected_amount bigint NOT NULL CHECK (expected_amount >= 0)`; `note text CHECK (length(note) <= 500)`; `report_number text CHECK (length(report_number) <= 40)`; `journal_id uuid`; `created_by uuid NOT NULL`; `created_at timestamptz NOT NULL DEFAULT now()`; `locked_by uuid`; `locked_at timestamptz`; `version int NOT NULL DEFAULT 1`; `UNIQUE (unit_id, business_date)`; `UNIQUE (unit_id, report_number)`; `UNIQUE (unit_id, id)`; `CHECK ((status = 'locked') = (report_number IS NOT NULL))`.
- `day_close_count` (SELECT, INSERT): `id uuid PK`; `unit_id`; `day_close_id uuid NOT NULL` FK with unit; `attempt int NOT NULL CHECK (attempt >= 1)`; `counted_amount bigint NOT NULL CHECK (counted_amount >= 0)`; `counted_by uuid NOT NULL`; `counted_at timestamptz NOT NULL DEFAULT now()`; `UNIQUE (unit_id, day_close_id, attempt)` and `UNIQUE (unit_id, id)` for the denomination FK.
- `day_close_denomination` (SELECT, INSERT): `unit_id`; `count_id uuid NOT NULL` FK with unit; `value bigint NOT NULL CHECK (value > 0)`; `form text NOT NULL CHECK (form IN ('note','coin'))`; `quantity int NOT NULL CHECK (quantity BETWEEN 0 AND 100000)`; `PRIMARY KEY (unit_id, count_id, value, form)`.
- `day_close_custody` (SELECT, INSERT): `unit_id`; `day_close_id uuid NOT NULL` FK with unit; `custody_account_id uuid NOT NULL` FK with unit; `holder_staff_id uuid NOT NULL`; `amount bigint NOT NULL CHECK (amount > 0)`; `PRIMARY KEY (unit_id, day_close_id, custody_account_id)`.

Indexes:

- `custody_account`: unique `(unit_id, holder_staff_id) WHERE kind = 'staff'`; unique `(unit_id) WHERE kind = 'safe'`.
- `handover`: unique `(unit_id, custody_account_id) WHERE status IN ('open','disputed')` (FR-006 under concurrency);
  `(unit_id, business_date, status)`; `(unit_id, created_at DESC, id DESC)`.
- `handover_count`: `(unit_id, handover_id)`. Corrections requested from a handover live in 0001's
  `deposit_correction` with `handover_id` set; 0014's weekly report reads them there.
- `cash_difference`: `(unit_id, business_date DESC, id DESC)`; `(unit_id, holder_staff_id) WHERE kind = 'shortage'`.
- `shortage_settlement`: `(unit_id, difference_id)`.
- `cash_transfer`: `(unit_id, business_date)`.

Idempotency keys reuse finance's `idempotency` table (0001), with the replay shape and legacy backfill rule in 0001. Store `request_hash` and `response` in the same transaction as the write.

Ledger accounts (spec 0011): `custody_cash` per staff custody account and for the safe, `bank` per bank account,
`suspense` once per unit, `staff_receivable` per staff member on their first shortage. `custody_account.ledger_account_id`
and `suspense_account.ledger_account_id` hold the engine's `AccountID`.

Migration plan: one migration creates every table on an empty
schema before the Pilot's go-live; no backfill. The FR-001 handler creates the safe, suspense account and
`posting_calendar` row for units already active when it ships (it replays `entitlement.module_activated` per active
unit through the one-off task named in Rollout).

Apply 0001/FR-023 before a new savings write. If regional clearance is missing, unresolved, stale or prohibited,
return `409 savings-not-cleared` without posting. Existing finance evidence and authorised reads follow 0006 and 0009. Retain original signed supporting records under the 0009 schedule and expire delivery copies independently.

Every declared unit-qualified foreign key targets a unique `(unit_id, id)` key. In particular,
`day_close_denomination (unit_id, count_id)` references `day_close_count (unit_id, id)`.

## Behaviour

Withdrawals use the custody accounts and posting date defined here. The teller enters the guardian approval flow
through 0013 and verifies the six-digit guardian PIN through 0007, which locks verification for 30 minutes after five
consecutive failures.

### Journals

| Trigger                             | Debit                                          | Credit                            | Amount                      |
| ----------------------------------- | ---------------------------------------------- | --------------------------------- | --------------------------- |
| Handover `closed` (FR-008)          | safe `custody_cash`                            | holder `custody_cash`             | expected                    |
| Handover `closed_short` (FR-013)    | safe `custody_cash`; holder `staff_receivable` | holder `custody_cash`             | counted; shortage; expected |
| Handover `closed_over` (FR-013)     | safe `custody_cash`                            | holder `custody_cash`; `suspense` | counted; expected; surplus  |
| Shortage settlement (FR-015)        | safe `custody_cash`                            | holder `staff_receivable`         | amount                      |
| Transfer safe → bank (FR-017)       | `bank`                                         | safe `custody_cash`               | amount                      |
| Transfer bank → safe (FR-017)       | safe `custody_cash`                            | `bank`                            | amount                      |
| Day close shortage at lock (FR-023) | locking treasurer `staff_receivable`           | safe `custody_cash`               | expected − counted          |
| Day close surplus at lock (FR-023)  | safe `custody_cash`                            | `suspense`                        | counted − expected          |

Every journal carries the 0011 source of its kind: `finance.handover` (the three handover rows),
`finance.shortage_settlement`, `finance.cash_transfer` and `finance.day_close_difference`. A correction requested
under FR-011 is posted by 0001 at approval (0001/FR-019): a reversal of the line's journal and, for a non-zero correct
amount, a replacement journal debiting the holder's `custody_cash`. The approval is refused with `insufficient-balance`
(0011) when the student's balance would go negative and with `insufficient-cash` when the holder's custody balance
would.

### Handover state machine

```mermaid
stateDiagram-v2
    [*] --> open: createHandover
    open --> closed: count equals expected
    open --> disputed: count differs
    open --> cancelled: cancelHandover
    disputed --> closed: recount equals expected
    disputed --> disputed: recount differs, or a correction is requested, decided or applied
    disputed --> closed_short: resolveHandover, latest count below expected
    disputed --> closed_over: resolveHandover, latest count above expected
    closed --> [*]
    closed_short --> [*]
    closed_over --> [*]
    cancelled --> [*]
```

- A correction request (FR-011) blocks counts and resolution until 0001 decides it (FR-031). An approval changes
  `expected_amount` (FR-030) and the handover stays `disputed`; the treasurer then counts again (FR-010), which closes
  it when the count equals the new expected amount, or resolves it (FR-013). A rejection or cancellation changes
  nothing and unblocks the handover.
- Recounts and correction requests are allowed only while the posting date equals the handover's `business_date`;
  after that the handover can only be resolved. An approval that arrives after the business date still applies
  FR-030, and the resolution then books the difference against the new expected amount. `handovers-pending` stops
  the day close until the handover is resolved.
- Deposits the holder records after the handover was created stay in the holder's custody account for the next
  handover; FR-012 refuses a correction of such a line.
- Concurrency: every transition reads the handover `FOR UPDATE` and checks `If-Match`; two treasurers counting at once
  produce one transition and one `412`.

### Posting date and lock

- `posting_calendar.locked_through` is the latest locked business date. Posting date = today (Asia/Jakarta) when
  `locked_through` is before today, else the first weekday in `finance.school_week` after `locked_through`.
- Finance supplies the same next-school-day calculation to the ledger's `NextPostingDay` (0011). Both read
  `finance.school_week` in force on `locked_through`, then select the first matching weekday strictly after it.
  The daily close advances the calendar and `ledger.LockThrough` in the same transaction.
- Every journal-posting transaction takes `SELECT … FROM posting_calendar FOR SHARE` before computing its date;
  `lockDayClose` takes it `FOR UPDATE`. A deposit racing a lock therefore either commits first (and is counted in the
  expected amount, which the lock recomputes) or waits and dates to the next school day (BR-006).
- `lockDayClose` recomputes the expected amount inside its transaction. If it differs from the stored one (a posting
  landed after the count), the lock is refused with `version-conflict` and the treasurer sees the new expected amount
  and recounts.

### Day close state machine

```mermaid
stateDiagram-v2
    [*] --> counted: createDayClose
    counted --> counted: recountDayClose
    counted --> locked: lockDayClose
    locked --> [*]
```

A business date with no postings needs no day close; `day-close-out-of-order` considers only dates with at least one
journal on the safe or a staff custody account.

### Task list

Computed on read from current state (no task table): `handover_awaiting_count` for `open` handovers;
`handover_disputed`; `day_unclosed` for each business date before today with postings and no locked close, plus today
after the unit’s `finance.day_close_time`. An open handover is overdue at `finance.handover_due_time` on its business date. Use the policies in force on the task business date for both cut-offs. Return `shortage_open` for shortages with an outstanding amount. Spec 0013 adds its kinds.

### Jobs

None. The task list and the posting date are computed on read; the lock is a user action.

## Threat model

Assets: cash in custody, student savings balances, shortage records, the closing report sequence, and the trust that
a count was blind.

Actors: homeroom teacher, teller, treasurer, principal (insiders with cash access); foundation board (read-only); an
outsider with a stolen session.

| Abuse case                                                                         | Control                                                                                                                                                                                                         |
| ---------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Teacher skims cash and hands over less                                             | Blind count; mismatch is `disputed`; resolution books the shortage to the teacher (FR-009, FR-013, BR-004)                                                                                                      |
| Treasurer copies the expected amount instead of counting                           | Expected amount absent while `open` for every role; staff balances hidden from the treasurer (FR-007, BR-002)                                                                                                   |
| Treasurer pockets part of a correct handover and records a shortage on the teacher | The teacher sees the counted amount and the shortage, can recount the same day; `finance.handover_disputed` reaches the principal; disputes per counter appear in the weekly report (0014)                      |
| Teacher lowers a student's deposit to cover a shortage                             | Only a correction request on a disputed handover, same day, own lines; a second person approves it; guardian gets a new receipt; corrections per staff in the weekly report (FR-011, FR-031, 0001/FR-019, 0014) |
| Surplus quietly redistributed to favoured students                                 | Surplus only to suspense; no operation posts suspense to a student (BR-003)                                                                                                                                     |
| Holder counts their own handover                                                   | `same-person-refused` (BR-001)                                                                                                                                                                                  |
| Treasurer backdates a transaction into a closed day                                | Posting date computed by the server; locked dates refuse postings (FR-018, BR-006)                                                                                                                              |
| Report number reused or skipped to hide a close                                    | Gap-free numbering in the lock transaction; `UNIQUE (unit_id, report_number)` (NFR-002)                                                                                                                         |
| Cash moved to a bank account the school does not own                               | Only the principal creates bank accounts; every transfer audited with slip reference (FR-003, FR-027)                                                                                                           |
| Another unit's staff read or write custody data with a forged `X-Unit-ID`          | Scope resolver and RLS; another unit's record is `404` (ADR 0006)                                                                                                                                               |
| Double submit creates two handovers or posts twice                                 | `Idempotency-Key`, partial unique index on open handovers, `If-Match`                                                                                                                                           |
| Records edited after the fact                                                      | Append-only tables with trigger; audit hash chain (0009)                                                                                                                                                        |

Residual risk: when only one staff member holds cash, the treasurer could infer their balance from 0014's aggregate
"cash with staff" figure. Mitigation: 0014 shows that aggregate only for business dates already locked.

## Acceptance Criteria

### AC-001: C1 happy path: activation creates the safe and suspense once

Covers: FR-001, FR-028
Given unit A has no custody accounts, when `entitlement.activation_scheduled` for a `finance` activation starting in
7 days is delivered twice, then unit A has exactly one safe custody account, one suspense account and one posting
calendar row, and `listCustodyAccounts` returns the safe before the start date; when `entitlement.module_activated`
for the same activation is delivered on the start date, nothing new is created. Before the start date,
`createHandover` returns `403 module-not-active`.

### AC-002: C1 happy path: first deposit opens the collector's custody account

Covers: FR-002
Given homeroom teacher T has no custody account in unit A, when T records a collective deposit of Rp45.000 (0001), then
one custody account of kind `staff` for T exists with balance Rp45.000, created in the deposit's transaction.

### AC-003: C1 happy path: principal adds a bank account

Covers: FR-003
Given the principal of unit A, when they submit label "Rekening tabungan siswa", bank name "Bank Syariah Indonesia" and
last four digits "4821", then a custody account of kind `bank` is returned with status `active` and balance 0.

### AC-004: C2 validation: bank account with a full account number is refused

Covers: FR-003
Given the principal, when they submit `accountNumberLast4` "12345678", then the response is `422 validation-failed`
naming `body.accountNumberLast4` and no account is created.

### AC-005: C3 permission: treasurer cannot create a bank account

Covers: FR-003
Given a treasurer, when they call `createBankAccount`, then the response is `403 forbidden` and the web app shows no
"Tambah rekening" action.

### AC-006: C3 permission: treasurer sees safe balance but not a teacher's balance

Covers: FR-004, BR-002
Given teacher T holds Rp120.000 and the safe holds Rp500.000, when a treasurer lists custody accounts, then the safe
item has `balance` 500000 and T's item has no `balance` field; when the principal lists them, both have `balance`.

### AC-007: C3 permission: a teacher sees only their own custody account

Covers: FR-004, BR-010
Given teachers T1 and T2 each hold cash, when T1 lists custody accounts, then the page contains only T1's account; when
T1 gets T2's account by ID, then the response is `404 not-found`.

### AC-008: C1 happy path: handover with a matching blind count closes

Covers: FR-005, FR-008
Given T holds Rp485.000, when T creates a handover and a treasurer counts Rp485.000, then the handover is `closed`, its
`expectedAmount` is 485000, T's custody balance is 0 and the safe's balance rose by Rp485.000 in one journal.

### AC-009: C3 permission: expected amount is hidden before the count

Covers: FR-007, BR-002
Screen behaviour: UX-001
Given an `open` handover with expected Rp485.000, when the treasurer, the principal or the holder gets it, then no
response contains `expectedAmount` or `differenceAmount`, and the count screen shows only "Jumlah uang yang dihitung".

### AC-010: C2 validation: nothing to hand over and a second open handover

Covers: FR-006
Given T's custody balance is 0, when T creates a handover, then the response is `422 nothing-to-hand-over`; given T has
an `open` handover, when T creates another, then the response is `409 handover-already-open`.

### AC-011: C5 concurrency: two handover requests at once create one

Covers: FR-006
Given T holds Rp100.000, when two `createHandover` requests with different keys arrive at the same moment, then exactly
one returns 201 and the other `409 handover-already-open`.

### AC-012: C6 money: mismatch becomes disputed

Covers: FR-009
Screen behaviour: UX-002
Given an `open` handover with expected Rp485.000, when the treasurer counts Rp475.000, then the handover is `disputed`
with `differenceAmount` −10000, no journal is posted, `finance.handover_disputed` is in the outbox, and the screen
shows "Selisih Rp10.000 kurang".

### AC-013: C8 notice: holder and principal are told of a dispute

Covers: FR-009
Given a handover becomes `disputed`, when the outbox relay runs, then notify (0015) receives
`finance.handover_disputed` with the handover ID, holder, counter and both amounts, and no names.

### AC-014: C6 money: same-day recount that matches closes the handover

Covers: FR-010
Given a `disputed` handover on today's business date, when the treasurer recounts Rp485.000, then the handover is
`closed` with two counts recorded.

### AC-015: C6 money: a correction request waits for approval, then the recount closes the dispute

Covers: FR-011, FR-030
Given T recorded Rp15.000 for student S but S deposited Rp5.000, and a `disputed` handover with expected Rp485.000 and
latest count Rp475.000 on today's business date, when T requests a correction of that line to Rp5.000 with a reason,
then a `pending` 0001 correction linked to the handover exists, no journal is posted and S's balance is unchanged;
when the principal approves it, then the line's journal is reversed, a replacement of Rp5.000 is posted, S's balance
falls by Rp10.000, the expected amount becomes Rp475.000 and the handover is still `disputed`; when the treasurer
recounts Rp475.000, then the handover is `closed`.

### AC-016: C8 notice: the guardian receives one new receipt for an approved correction

Covers: FR-030
Given the approved correction of AC-015, when the receipts of S are listed, then exactly one new `correction` receipt
with a new number from series `finance.receipt` shows the net change −Rp10.000 and the original receipt is unchanged;
replaying the approval with the same `Idempotency-Key` creates no second receipt.

### AC-017: C6 money: correction outside the window is refused

Covers: FR-012
Given a `disputed` handover whose business date was yesterday, when T submits a correction, then the response is
`409 correction-window-closed` and no journal is posted; given a deposit line T recorded after the handover was
created, when T corrects it, then the response is `422 deposit-not-in-handover`.

### AC-018: C3 permission: only the holder requests and never approves

Covers: FR-011, FR-012
Given a `disputed` handover held by T1, when teacher T2 or a treasurer requests a correction of one of its lines, then
the response is `403 forbidden`; given T1's pending request, when a staff member who is T1 (also holding the principal
role) approves it, then the response is `422 same-person-refused` and nothing is posted.

### AC-019: C6 money: resolve with a shortage books it to the holder

Covers: FR-013, BR-004
Given a `disputed` handover with expected Rp485.000 and latest count Rp475.000 on yesterday's business date, when the
treasurer resolves it with a note, then the safe rises by Rp475.000, T's staff receivable is Rp10.000, T's custody is 0,
the handover is `closed_short`, and a cash difference of kind `shortage`, amount 10000, holder T exists.

### AC-020: C6 money: resolve with a surplus goes to suspense, not to students

Covers: FR-013, BR-003
Given a `disputed` handover with expected Rp200.000 and latest count Rp205.000, when the treasurer resolves it, then
suspense rises by Rp5.000, no student savings balance changes, and the handover is `closed_over`.

### AC-021: C3 permission: holder cannot count or resolve their own handover

Covers: BR-001
Given a treasurer TR who also holds teller cash and created their own handover, when TR counts or resolves it, then
the response is `422 same-person-refused`; when the principal counts it, then the count is accepted.

### AC-022: C1 happy path: cancel before counting

Covers: FR-014
Given an `open` handover, when its holder cancels it, then it is `cancelled`, nothing is posted, and a new handover can
be created; given a `disputed` handover, when the holder cancels it, then the response is `409 handover-not-open`.

### AC-023: C6 money: partial and full shortage settlement

Covers: FR-015
Given T's shortage of Rp10.000, when the treasurer records a settlement of Rp4.000 and then Rp6.000, then the safe rises
by Rp10.000, T's staff receivable is 0, and the cash difference shows `outstandingAmount` 0 and status `settled`.

### AC-024: C6 money: settlement above the outstanding amount is refused

Covers: FR-016
Given T's shortage with Rp6.000 outstanding, when the treasurer records Rp7.000, then the response is
`422 settlement-exceeds-shortage` and no journal is posted; when they settle a surplus, then the response is
`422 not-a-shortage`.

### AC-025: C1 happy path: safe to bank transfer

Covers: FR-017
Given the safe holds Rp1.000.000, when the treasurer transfers Rp800.000 to the bank account with reference "SLIP-0091",
then the safe holds Rp200.000, the bank account holds Rp800.000, and the transfer is dated on the posting date.

### AC-026: C6 money: transfer above the safe balance is refused

Covers: FR-017, BR-005
Given the safe holds Rp200.000, when the treasurer transfers Rp300.000 to the bank, then the response is
`422 insufficient-cash`; when they transfer from T's custody account to the bank, then the response is
`422 transfer-pair-not-allowed`.

### AC-027: C5 concurrency: postings after a lock date to the next school day

Covers: FR-018, BR-006
Screen behaviour: UX-004
Given `finance.school_week` is Monday to Saturday and Friday 2027-01-15's day close is locked, when a deposit is
recorded on Friday at 14:00 WIB, then its journal is dated Saturday 2027-01-16, `getBusinessDay` returns `todayLocked`
true and `postingDate` 2027-01-16, and every savings screen shows the locked banner with that date.

### AC-028: C5 concurrency: a deposit racing the lock is never dated in the locked day

Covers: BR-006
Given a counted day close for today, when a deposit commit and `lockDayClose` run at the same moment 100 times in an
integration test, then in every run either the deposit is dated today and the lock is refused with
`version-conflict`, or the lock succeeds and the deposit is dated on the next school day; no run leaves a journal dated
on a locked date.

### AC-029: C1 happy path: day close by denomination reconciles

Covers: FR-019, BR-011
Screen behaviour: UX-003
Given opening Rp500.000, handovers received Rp485.000, a transfer to the bank of Rp800.000 and the safe's ledger balance
Rp185.000, when the treasurer submits 1 × Rp100.000, 1 × Rp50.000, 1 × Rp20.000, 1 × Rp10.000, 1 × Rp5.000 notes, then
the day close is `counted` with counted Rp185.000, expected Rp185.000, difference 0, and lines `handover_in` 485000 and
`safe_to_bank` 800000.

### AC-030: C2 validation: unknown or repeated denomination

Covers: FR-021
Given the default denomination setting, when the treasurer submits value 75000 form `note`, then the response is
`422 denomination-unknown` naming `body.denominations[0].value`; when they submit Rp1.000 note twice, then the response
is `422 validation-failed`.

### AC-031: C6 money: day close refused while a handover is pending, out of order or in the future

Covers: FR-020, BR-008
Given a `disputed` handover dated today, when the treasurer creates today's day close, then the response is
`409 handovers-pending`; given yesterday has postings and no locked close, then today's close is
`409 day-close-out-of-order` with yesterday's date in `detail`; given tomorrow's date, then `422 day-close-in-future`.

### AC-032: C6 money: recount keeps every attempt

Covers: FR-022
Given a `counted` day close with counted Rp180.000 and expected Rp185.000, when the treasurer recounts to Rp185.000, then
`countAttempts` is 2, the difference is 0, and both counts remain in `day_close_count`.

### AC-033: C6 money: lock with a difference needs a note and books it

Covers: FR-023, FR-024
Given a counted day close with difference −Rp5.000, when the treasurer locks without a note, then the response is
`422 difference-note-required`; when they lock with a note, then a shortage of Rp5.000 is booked to that treasurer's
staff receivable, the day close is `locked` with a report number, and `finance.day_closed` is in the outbox.

### AC-034: C6 money: lock records staff custody still held

Covers: FR-023
Given teacher T still holds Rp30.000 at lock, when the treasurer locks the day, then `staffCustodyAtLock` lists T's
account with amount 30000 and the closing report shows it.

### AC-035: C5 concurrency: report numbers stay gap-free

Covers: NFR-002
Given units A and B and two treasurers per unit, when 40 day closes are locked concurrently across both units in an
integration test, then each unit's numbers for the year form an unbroken sequence from 1 with no duplicates.

### AC-036: C11 reports: closing report PDF

Covers: FR-025, NFR-001
Given a locked day close, when the principal requests it with `Accept: application/pdf`, then a PDF returns within
2 seconds at p95 over 50 runs, containing the letterhead, report number, line items, denomination table, difference
and note, staff custody at lock, and signature lines for the treasurer and principal; given a `counted` day close, then
the response is `409 day-close-not-locked`.

### AC-037: C1 happy path: treasurer task list

Covers: FR-026
Screen behaviour: UX-005
Given one `open` handover, one `disputed` handover, yesterday unclosed with postings and one open shortage, when the
treasurer opens the task list, then it shows four tasks in the order they arose with no `amount` on the `open`
handover; with none of these, it shows "Tidak ada tugas yang menunggu."

### AC-038: C3 permission: a teacher has no task list

Covers: FR-026
Given a homeroom teacher, when they call `listSavingsTasks`, then the response is `403 forbidden` and the menu shows no
task list.

### AC-039: C7 audit: every write is audited

Covers: FR-027, BR-009
Given each write operation of this spec, when it succeeds, then one audit entry with actor, role, unit, permission,
target, source IP and user agent, and old → new values exists in the same transaction; when the application role runs
`UPDATE` or `DELETE` on `handover_count`, then the database refuses it.

### AC-040: C9 entitlement: module off or lapsed

Covers: FR-028
Given unit A's `finance` entitlement is lapsed, when the treasurer lists day closes, then the list returns; when they
create a day close, then the response is `403 module-read-only`; given it is off, then every operation returns
`403 module-not-active` and the savings menu is hidden.

### AC-041: C4 tenancy: another unit's handover with a forged header

Covers: BR-010, FR-004
Given a treasurer of unit A and a handover of unit B, when they send `X-Unit-ID` of unit A and unit B's handover ID,
then the response is `404 not-found`; when they send `X-Unit-ID` of unit B, then the response is `403 no-membership`.

### AC-042: C6 money: custody and balances stay non-negative and integer

Covers: BR-005, BR-007, BR-012
Given a property test over random sequences of deposits, handovers, counts, corrections, settlements, transfers and
locks, when they run against the use cases with in-memory fakes, then no custody balance is ever negative, every
journal sums to 0, and the sum of all account balances of the unit is 0.

### AC-043: C6 money: an approved downward correction cannot overdraw

Covers: FR-030, BR-005
Given student S's balance is Rp3.000 after a later debit and T's pending request to lower S's Rp15.000 line to
Rp5.000, when the principal approves it, then the response is `422 insufficient-balance`, no journal is posted, the
expected amount is unchanged and the correction stays `pending`.

### AC-044: C10 weak network: a failed count is kept and replayed once

Covers: FR-029
Screen behaviour: UX-006
Given the treasurer entered a count and the connection drops, when they press "Coba lagi", then the same
`Idempotency-Key` is sent, the entered amount is still in the field, the replay carries `Idempotent-Replayed: true`, and the handover has exactly
one count; the same key with a different amount returns `422 idempotency-key-reused`.

### AC-045: C12 usability: count and close screens on a small phone

Covers: NFR-004
Screen behaviour: UX-003
Given a 360 × 640 CSS pixel viewport, when the handover count, day close and task list screens render, then nothing
scrolls horizontally, every field has a label read by a screen reader, and the denomination grid is operable by
keyboard alone.

### AC-046: C11 reports: line items equal ledger movements

Covers: BR-011
Given a business date with handovers, settlements, transfers both ways and spec 0013 withdrawals paid from the safe,
when the day close is created, then each line's amount equals the sum of that kind of journal on the safe for the date,
and opening + inflows − outflows equals `expectedAmount`.

### AC-048: C6 money: a pending correction blocks the count and the resolution

Covers: FR-031
Given a `disputed` handover with a pending linked correction, when the treasurer counts or resolves it, then each
returns `409 handover-correction-pending` and nothing is posted; after the principal rejects the correction, the
treasurer's recount is accepted.

## Stories

| Story    | Title                                                                                     | Delivers                                                                  | Depends on                | Release | Size |
| -------- | ----------------------------------------------------------------------------------------- | ------------------------------------------------------------------------- | ------------------------- | ------- | ---- |
| ST-14.0  | Contract: custody, handover, day close and task operations (501 stubs, generated clients) | Contract                                                                  | —                         | v0.2.0  | M    |
| ST-14.1  | Backend: handover with a blind count, disputes and correction requests                    | AC-008–AC-018, AC-021, AC-022, AC-043, AC-048                             | ST-14.0, ST-14.6, ST-13.7 | v0.2.0  | L    |
| ST-14.2  | Backend: resolve with shortage or surplus, settlements                                    | AC-019, AC-020, AC-023, AC-024                                            | ST-14.1                   | v0.2.0  | M    |
| ST-14.3  | Backend: daily close, recount, lock and posting date                                      | AC-027–AC-035, AC-046                                                     | ST-14.0, ST-14.6          | v0.2.0  | L    |
| ST-14.4  | Backend: savings task list                                                                | AC-037, AC-038                                                            | ST-14.1, ST-14.3          | v0.2.0  | S    |
| ST-14.5  | Backend: closing report PDF                                                               | AC-036                                                                    | ST-14.3                   | v0.2.0  | M    |
| ST-14.6  | Backend: custody accounts, bank accounts, transfers, migrations and audit                 | AC-001–AC-007, AC-025, AC-026, AC-039–AC-042                              | ST-14.0                   | v0.2.0  | M    |
| ST-14.7  | Web: handover count, dispute and correction request screens                               | AC-009, AC-012, AC-044, AC-045 (handover), AC-048, UX-001, UX-002, UX-006 | ST-14.0                   | v0.2.0  | M    |
| ST-14.8  | Web: day close by denomination, lock and locked banner                                    | AC-029, AC-030, AC-033, AC-045 (close), UX-003, UX-004                    | ST-14.0                   | v0.2.0  | M    |
| ST-14.9  | Web: custody accounts, bank accounts, settlements, transfers and task list                | AC-005, AC-006, AC-037, AC-038, UX-005                                    | ST-14.0                   | v0.2.0  | M    |
| ST-14.10 | Ops: latency measurement on staging (NFR-003 measurement, no acceptance criterion)        | NFR-003 measurement                                                       | ST-14.1, ST-14.3          | v0.2.0  | S    |

## Rollout

- Flags: `finance.cash_custody` (custody accounts, handovers, settlements, transfers) and `finance.day_close` (close,
  lock, report, posting-date shift). With `finance.day_close` off, the posting date is always today and no day locks.
- Entitlement: module `finance`; off hides the menu, lapsed makes every operation read-only.
- Settings `finance.cash_denominations` and `finance.school_week` are seeded with the 0010 registry defaults and confirmed per
  unit during onboarding (spec 0016).
- Environments: development → staging (demo with synthetic data for a full week of handovers and closes) → production
  for the first Pilot unit, then the others after a clean week (ROADMAP ST-19.3).
- Backfill: the one-off task `finance-custody-init` creates the safe, suspense and posting calendar for units
  already active; it is idempotent through `event.Once`.
- Roll back: turn the flags off. Data stays (append-only); a turned-off day close leaves the lock pointer as it was, so
  turning it on again resumes from the latest locked date.

## Open Questions

- OQ-1: [NON-BLOCKING] Is the Rp50 coin (and are older emissions) still handled at the Pilot's desks? Default assumed: the
  default list in 0010; the unit adds a value in `finance.cash_denominations` if needed.
- OQ-2: [NON-BLOCKING] School week per Pilot unit (five or six days)? Default assumed: Monday to Saturday until onboarding
  confirms each unit.
- OQ-3: [NON-BLOCKING] How is a shortage written off when a staff member leaves without settling, and how is a surplus in
  suspense released? Default assumed: neither exists in v0.2.0; both stay visible until a later spec decides with the
  foundation.
- OQ-4: [NON-BLOCKING] Latency targets for count and lock (NFR-003). Default assumed: measured on staging (ST-14.10), set
  before v0.3.0 together with 0002's open latency question.
- OQ-5: [NON-BLOCKING] Should the principal be told of every day close or only of closes with a difference? Default assumed:
  every close (event always published); spec 0015 may filter.

- OQ-6: [NON-BLOCKING] Confirm with the foundation who can authorise a staff receivable and on what evidence before enabling that workflow.

- OQ-7: [NON-BLOCKING] Release v0.3.0, for 0019. The segregated receipt custody and bank verification contracts are built with spec 0019.
- OQ-8: [NON-BLOCKING] Release v0.3.0, for 0020. The gateway settlement destinations contracts are built with spec 0020.
- OQ-9: [NON-BLOCKING] Release v0.3.0, for 0021. The exit finance cutoff contracts are built with spec 0021.
- OQ-10: [NON-BLOCKING] Release v0.4.0, for 0027. The custody and close task source contracts are built with spec 0027.

## Changes

- 2026-12-05: first draft from 0001/R4–R6 and ROADMAP EP-14.

- 5 December 2026: aligned with specs 0001, 0005, 0007, 0010, 0011, 0013 and 0015 (posting calendar, closing series, cash settings and event payloads).

- 5 December 2026: closed real-world gaps from external-systems (shared savings eligibility and retention of original cash evidence).

- 5 December 2026: declared full data layouts (unit-qualified denomination count parent key).

- 6 December 2026: declared contracts requested by later specs (0019, 0020, 0021, 0027).

- 2026-12-07: added the Summary for approval and a Release column to the Stories table (ADR 0020 Pilot cut, Spec approval).
- 2026-12-07: corrections follow ADR 0020 Corrections: FR-011 self-correction removed; the holder of a disputed handover requests a
  correction (`requestHandoverCorrection`), 0001's flow approves it with a second person, a reversal, a new entry and a
  new receipt; FR-030 and FR-031 added; BR-003 reworded; `finance.deposit_corrected` and the `handover_correction`
  table removed; the open question on approving downward corrections is closed.
- 2026-12-07: `same-person-refused` is 0005's shared code with 0005's title; the local error row is removed (ADR 0020 Same-person refusal).
- 2026-12-07: FR-018 is declared the product's one business-day rule, referenced by 0011 (ADR 0020 Review fixes).
- 2026-12-07: the closing report number uses 0010's `finance.closing_report` format (ADR 0020 Review fixes).
- 2026-12-07: journal sources named per kind (0011); day close line `opening_balance_in` for 0016's opening balances (ADR 0020 Opening balances).
- 2026-12-07: AC-047 (measurement only) became the NFR-003 measurement of ST-14.10 (ADR 0020 Testable criteria).
- 2026-12-07: mutual links moved from Depends on to Integrates with (ADR 0020 Depends on).
- 2026-12-07: custody accounts are created when the `finance` activation is recorded (`entitlement.activation_scheduled`), and custody account reads and `createBankAccount` are preparation operations, so 0016's opening balances can be prepared before go-live (FR-001, FR-028, Events, AC-001); `withdrawal_awaiting_authorization` added to `SavingsTask` (0013/FR-025).

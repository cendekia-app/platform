# 0029 Savings payout

Status: Adopted for build under Fariz's delegation, 2026-12-24; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.5.0
Epics: EP-36
Modules: finance, engines/ledger
Depends on: 0001, 0005, 0006, 0007, 0009, 0010, 0011, 0012, 0013, 0014, 0026, 0028
Updated: 24 December 2026

## Objective

When a school hands savings back, at the end of a year or when a pupil leaves, every rupiah reaches a guardian who
confirms with their own PIN, and what nobody collects stays the pupil's money. The treasurer names the day and the
classes once, the principal approves it once, and the desk works through one list.

## Evidence and assumptions

- 0001/R11 asked for a payout with guardian confirmation, against the fraud case "payout not given to the guardian".
- Schools return savings on one day, class by class, before Lebaran or at the end of the year (0001 Open Questions).
- A savings balance changes only through ledger journals and never goes negative (0011/FR-003, 0013/BR-004).
- A guardian confirms at the desk with a 6-digit PIN; five failures lock it for 30 minutes (0007/FR-046–FR-049).
- People publishes a pupil's graduation, withdrawal, transfer out and reinstatement with the status entry ID (0007).
- Assumption: a payout is cash at a desk and pays the whole balance. A guardian who wants part of it uses a
  withdrawal (0013).

## Non-Goals

- Carrying a balance to another unit of the foundation. The leaving unit pays it out.
- Bank transfer, interest, a payout fee, or a homeroom teacher handing out cash in class.
- Writing off or moving a balance nobody collects. No operation exists for it.
- Confirmation in the guardian app. It follows guardian sign-in (0025).

## Requirements

- FR-001: When a treasurer plans a payout with a day and one or more classes, finance shall save it as waiting for the
  principal. If the day has passed, a class already has an unfinished payout, or none of the classes holds savings,
  then finance shall refuse it and save nothing.
- FR-002: When a principal who did not plan the payout approves it, finance shall open it. When the principal sends it
  back with a reason, or the treasurer cancels it before anyone was paid, finance shall end it without moving money.
- FR-003: While a payout is open and its day has come, finance shall list every pupil who is in one of its classes on
  that day, holds savings and was not yet paid in it.
- FR-004: When a pupil graduates, withdraws or transfers out, finance shall close a savings account with no balance,
  no deposit waiting to be counted and no debit request waiting for a guardian, and shall otherwise list the account
  as money to hand back, once per status entry, from the day the status entry takes effect. A daily sweep handles
  leavings dated ahead. This also runs while the finance entitlement has lapsed.
- FR-005: When that status entry is reversed, finance shall take an unpaid account off the list, and open again the
  account that the leaving had closed. The card stays blocked until someone issues a new one.
- FR-006: When a teller, from their own cash, or a treasurer, from the safe, pays a listed account with a guardian of
  the pupil and that guardian's PIN, finance shall in one transaction post the whole balance on the current posting
  day, number a receipt, record the guardian and staff member, and close the account when the pupil has left.
- FR-007: If the account is frozen or closed, has no balance, has a debit request waiting for a guardian, or has
  deposits waiting to be counted while the pupil has left, or if the cash is short or the balance is
  no longer the one shown to the guardian, then finance shall refuse the payment and post nothing.
- FR-008: If the PIN is wrong, unset or locked, or the guardian has no verified link to the pupil, then finance shall
  refuse the payment, post nothing and record the failed attempt without the PIN.
- FR-009: When a treasurer ends an open payout, finance shall keep every uncollected balance in savings as it was. A
  guardian who comes later needs a withdrawal (0013) or a new payout.
- FR-010: When a reader opens the payouts, finance shall show for each class the pupils, the money still to hand out
  and the money paid. A homeroom teacher shall see only their own classes.
- FR-011: When a paid line is opened as PDF, finance shall return the receipt with number, pupil, amount, day,
  guardian confirmation and staff member.
- FR-012: While a payout waits for the principal, or a pupil who left still has savings, finance shall show it in the
  savings task list of the person who can act on it.
- FR-013: When any of these writes succeeds, finance shall audit it in the same transaction without names or amounts.

## Business Rules

- BR-001: A payment is one balanced journal from the pupil's `student_savings` account to the paying `custody_cash`
  account, for the balance at that moment. The limits on withdrawals (0010) do not apply.
- BR-002: Nobody records that a guardian received money without that guardian's PIN.
- BR-003: The principal who approves a payout did not plan it.
- BR-004: Money nobody collected stays in the pupil's savings account.
- BR-005: An account is paid at most once in one payout.
- BR-006: The account of a pupil who left closes only at balance zero.
- BR-007: Payments and PIN failures are never updated or deleted.

## Quality Requirements

- NFR-001: The list for 1,000 pupils answers within 1 second at the 95th percentile.
- NFR-002: Two desks paying the same account at once pay it once.

### User Experience

- UX-001: The desk sees one list, "Siap dibayar", searched by pupil name, with class, reason and amount. A row that
  cannot be paid says why.
- UX-002: The payment sheet shows the amount, takes the guardian and hands the device over for the PIN, like a
  withdrawal. After paying it offers the receipt and returns to the list.
- UX-003: Everything works at 360 px, by keyboard and screen reader, and never by colour alone.

## Contract

### Operations (`finance`)

| Operation            | Method and path                                  | Permission                     |
| -------------------- | ------------------------------------------------ | ------------------------------ |
| `listPayoutBatches`  | `GET /savings/payout-batches`                    | `finance.payout.read`          |
| `createPayoutBatch`  | `POST /savings/payout-batches`                   | `finance.payout_batch.create`  |
| `getPayoutBatch`     | `GET /savings/payout-batches/{batchId}`          | `finance.payout.read`          |
| `approvePayoutBatch` | `POST /savings/payout-batches/{batchId}/approve` | `finance.payout_batch.approve` |
| `rejectPayoutBatch`  | `POST /savings/payout-batches/{batchId}/reject`  | `finance.payout_batch.approve` |
| `cancelPayoutBatch`  | `POST /savings/payout-batches/{batchId}/cancel`  | `finance.payout_batch.cancel`  |
| `closePayoutBatch`   | `POST /savings/payout-batches/{batchId}/close`   | `finance.payout_batch.close`   |
| `listDuePayouts`     | `GET /savings/due-payouts`                       | `finance.payout.read`          |
| `listPayouts`        | `GET /savings/payouts`                           | `finance.payout.read`          |
| `payPayout`          | `POST /savings/payouts`                          | `finance.payout_line.pay`      |
| `getPayout`          | `GET /savings/payouts/{payoutId}`                | `finance.payout.read`          |

Creating and paying take `Idempotency-Key`; the other writes take `If-Match`. Every operation sits behind the flag
`finance.payout`, off by default. `finance.payout_line.cancel` and `finance.payout_confirmation_code.create` (0005) are
not built.

### Errors

| Code                    | Status | Title                                            | When           |
| ----------------------- | ------ | ------------------------------------------------ | -------------- |
| `payout-date-past`      | 422    | Tanggal pembagian sudah lewat                    | FR-001         |
| `payout-class-missing`  | 422    | Salah satu rombel tidak ditemukan                | FR-001         |
| `payout-class-busy`     | 409    | Salah satu rombel masih punya pembagian berjalan | FR-001         |
| `payout-nothing`        | 422    | Belum ada tabungan di rombel ini                 | FR-001         |
| `payout-state`          | 409    | Status pembagian sudah berubah                   | FR-002, FR-009 |
| `payout-has-payments`   | 409    | Sudah ada tabungan yang dibayar                  | FR-002         |
| `payout-not-due`        | 409    | Murid ini belum bisa dibayar                     | FR-003, BR-005 |
| `account-frozen`        | 409    | Rekening sedang dibekukan                        | FR-007         |
| `debit-pending`         | 409    | Masih ada permintaan yang menunggu wali          | FR-007         |
| `deposit-pending`       | 409    | Masih ada setoran yang belum dihitung            | FR-007         |
| `nothing-to-pay`        | 409    | Saldo murid ini kosong                           | FR-007         |
| `payout-amount-changed` | 409    | Saldo murid berubah. Periksa lagi jumlahnya.     | FR-007         |

`same-person-refused`, `insufficient-cash`, `custody-account-not-yours`, `guardian-not-linked` and the PIN problems are
those of 0013.

### Events

`finance.savings_paid_out` with `payoutId`, `accountId`, `studentId`, `amount`, `postingDate` and `closed`, for the
audit trail and later notices. `finance.payout_requested` with `batch_id` and `pay_on` tells the principal that a plan
waits. A closed account also publishes `finance.savings_account_status_changed` (0001).

## Data

| Table                | Holds                                                                                       |
| -------------------- | ------------------------------------------------------------------------------------------- |
| `payout_batch`       | Day, status `waiting`, `open`, `closed`, `rejected` or `cancelled`, maker, checker, reason  |
| `payout_batch_class` | The classes of a payout                                                                     |
| `payout`             | One payment: account, batch or none, amount, journal, receipt, guardian, staff. Append-only |
| `payout_pin_failure` | A refused PIN: account, guardian, staff, outcome, time. Append-only                         |
| `savings_account`    | Gains `left_on`, `left_entry_id`, `left_reason`, `left_class_id`, `left_at`                 |

All carry `unit_id`, `FORCE ROW LEVEL SECURITY` and the tenancy policy.

## Behaviour

```mermaid
stateDiagram-v2
    [*] --> waiting: treasurer plans
    waiting --> open: principal approves
    waiting --> rejected: principal sends back
    waiting --> cancelled: treasurer cancels
    open --> cancelled: treasurer cancels, nobody paid
    open --> closed: treasurer ends it
```

Paying: replay by idempotency key; share the posting day; lock the savings account; check that it is listed; check
the state of FR-007; check the guardian link and PIN (people commits the attempt by itself); post the journal with
source `finance.savings_payout`; number the receipt; insert the payout; close the account when the pupil left; audit
and publish. The daily close counts it as `payout_out`, the reports as "Pencairan".

## Threat model

| Risk                                      | Control                                                        |
| ----------------------------------------- | -------------------------------------------------------------- |
| Staff keep a pupil's money                | BR-002, numbered receipt, blind day close (0012)               |
| Treasurer invents a payout                | BR-003, and every payment still needs a guardian's PIN         |
| Paying twice                              | Account lock, BR-005, idempotency key                          |
| Money of a pupil who left disappears      | FR-004, FR-012, BR-006, and the rollover warning (0028/FR-009) |
| Reading another unit's or class's savings | Row-level security; class relation of FR-010; audited reads    |

## Acceptance Criteria

- AC-001 (FR-001, FR-002, BR-003): a payout for a past day, a busy class or a class without savings is refused; the maker
  cannot approve; another principal opens it; the treasurer cannot cancel it after a payment.
- AC-002 (FR-003): before the day nothing is listed; on the day the classes' pupils with savings are, by name.
- AC-003 (FR-006, BR-001): a teller pays from their own cash with the guardian's PIN; the balance is zero, the teller's
  cash fell by it, and the journal, receipt and audit entry exist.
- AC-004 (FR-007, FR-008, BR-005): a frozen account, a waiting debit request, short cash, a wrong PIN, another pupil's
  guardian and a second payment post nothing.
- AC-005 (FR-004, FR-006, BR-006): a graduate without savings has the account closed; one with savings is listed, paid
  and then closed, and the active card stops working.
- AC-006 (FR-005): a reinstated pupil leaves the list and keeps the balance.
- AC-007 (FR-009, BR-004): ending a payout leaves uncollected balances unchanged.
- AC-008 (FR-010): a homeroom teacher sees only their class; another unit sees nothing.
- AC-009 (NFR-002): the same payment sent by two desks at once is posted once.
- AC-010: the daily close of the day expects the money the safe paid out.

## Open Questions

- For Fariz: 0010 registered `finance.payout_dates`, a list of days the principal approves in advance. The principal
  now approves the day together with the classes, so the setting stays unused. Keep it that way?
- For Fariz: may an adult pupil collect their own savings? Built as written: guardians only.

## Changes

- 25 December 2026: a leaving dated ahead keeps the account open until its day, when a daily sweep closes or lists it;
  paying locks the open payouts of the pupil, so ending a payout and paying from it cannot cross. Awaiting Fariz's review.
- 24 December 2026: rewritten around the school's payout day. (1) One payout covers several classes, so the principal
  approves once instead of once per class. (2) Pupils are read from the class on the day, not copied into lines.
  (3) A pupil who left is listed from the savings account instead of a one-line batch. (4) `finance.payout_dates` is not
  read. (5) The guardian app code is deferred to 0025. (6) Payments post with their own ledger source, because
  `finance.payout` already names payments to suppliers. (7) The nightly check of each payout against its journals, the
  printed list of a payout and the unit summary are dropped: every payment holds a foreign key to its journal, the
  ledger reconciliation covers the balances, and the page shows the figures per class. The money rules did not change: two people, the guardian's PIN,
  the whole balance, and nothing written off.
- 6 December 2026: declared contracts requested by later specs (0010, 0028).
- 5 December 2026: first draft from 0001/R11 and EP-36.

# 0013. Deductions, guardian approval and withdrawals

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.2.x
Epics: EP-15
Modules: finance (savings), engines/ledger, apps/frontend/web
Depends on: 0001 (accounts, freeze causes, receipts), 0005 (roles), 0006 (entitlement, flags), 0007 (people: guardians, PIN, leaving events), 0009 (audit), 0010 (settings, numbering), 0011 (ledger engine), 0012 (custody accounts, posting date, task list)
Integrates with: 0014 (reports and weekly signals), 0015 (notices), 0025 (app approval, v0.4.0), 0029 (payout batches, v0.5.0)
Updated: 2026-12-07

## Summary for approval

- **Decides:** no rupiah leaves a student's savings without the guardian's own PIN at the teller desk, for a purpose
  the principal approved, and never past zero. A withdrawal above the unit's `finance.withdrawal_authorization_above`
  setting also needs a treasurer's authorization before the guardian decides (maker-checker, [ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Approvals). Money held for a
  purpose leaves the safe only with the principal's approval. When a student leaves, the account is frozen for
  deposits, pending deductions are cancelled and the balance is paid out through the normal withdrawal flow; when a
  guardian link ends, the student's pending requests are cancelled (ADR 0020 Leavers). Every approved deduction or withdrawal gets
  a receipt numbered from 0010's `finance.receipt` series.
- **Leaves to later releases:** guardian approval in the app (0025, v0.4.0); deductions without approval for some
  categories; payout batches (0029, v0.5.0); the v0.3.0 and v0.4.0 contracts under Later-release module contracts.
  The whole spec ships in v0.2.x, targeted for the end of January 2027, before anyone needs a deduction.
- **Assumed defaults a reviewer may strike:** OQ-1 desk staff are never the requester, even in a one-person unit;
  OQ-2 a deduction expires after 14 days; OQ-3 withdrawals allowed with no maximum and no minimum balance; OQ-4 only
  the treasurer requests deductions; OQ-5 guardians are told by email where an address exists; OQ-6 the desk latency
  target is measured first; OQ-7 stamp duty confirmed per receipt purpose; OQ-10 the authorization threshold is
  Rp500.000; OQ-11 a leaver with no linked guardian is paid only after the operator links one. OQ-8 and OQ-9 only
  record later-release contracts.
- **Risks:** a guardian watched while typing the PIN (masked field, lockout, weekly failure report); a unit with one
  treasurer who is also the requester needs the principal as stand-in authorizer; leaver payouts depend on 0007
  publishing the leaving events.
- **Release split:** every story is v0.2.x.

## Objective

No rupiah leaves a student's savings without the guardian's own approval, for a purpose the principal approved, and
never past zero. A treasurer requests a deduction for one student or a whole class from a locked purpose list; the
guardian approves or declines it with their own PIN at the teller desk; a guardian withdraws cash the same way, and a
withdrawal above the unit's threshold is first authorized by a treasurer. A student who leaves gets their balance paid
out through a withdrawal. Money collected for a purpose leaves the safe only with the principal's approval. Success: at the Pilot, every deduction and
withdrawal posted has a guardian approval record, and no balance is negative (0001 goals; PRD "Guardian: approve
deductions").

## Evidence and assumptions

- Evidence: invented or inflated deductions are one of the foundation's fraud cases; the agreed controls are guardian
  approval, a locked purpose list and requester ≠ approver (0001 Design, "Fraud cases and controls"; 0001/R7–R10).
- Evidence: guardians have no login during the Pilot; they approve with a PIN at the teller desk, and app approval
  arrives with the mobile app in v0.4.0 (spec 0025; ROADMAP ST-15.3).
- Evidence: five wrong PINs lock approval for 30 minutes and a PIN reset is in person only (ROADMAP ST-15.3 C5).
- Evidence: a frozen account takes no deductions; a closed account takes nothing (ROADMAP ST-12.1 C6).
- Evidence: ADR 0020 Leavers (a leaver's account is frozen for deposits, pending deductions cancelled, the
  balance paid out through the withdrawal flow, pending approvals cancelled when a guardian link ends) and Approvals
  (guardian PIN at the desk; a treasurer as second approver above a unit threshold; the principal approves purposes).
- Assumption: in a per-class request every student is charged the same amount. If wrong: a per-student amount list is
  added to the class request (minor contract change).
- Assumption: the guardian PIN is 6 digits and spec 0007 stores it, verifies it and enforces the lockout. If wrong: the
  `pin` pattern changes with 0007.
- Assumption: every purpose's money is owed to a recipient (school revenue or a vendor) and leaves the safe as its own
  entry (0001 open question, suggested answer). If wrong: purposes booked as school revenue need a ledger account kind
  from spec 0011.

## Non-Goals

- Guardian approval in the app: spec 0025 (v0.4.0) adds an operation that calls this spec's approval use case with
  channel `guardian_app`; nothing in this spec's states changes.
- Deductions without approval for some categories, and approval limits per category: 0001/R7 makes them settings;
  in v0.2.0 every deduction needs approval (BR-003). A later spec adds the setting.
- Setting, resetting or unlocking a guardian PIN: spec 0007.
- Payout batches at year end: spec 0029 (v0.5.0). A leaver is paid out by a withdrawal of this spec (ADR 0020 Leavers).
- Interest, fees or loans on savings: never (ROADMAP EP-18).
- Reports of deductions and withdrawals: spec 0014.

## Requirements

Purpose list (maker-checker)

- FR-001: When an operator proposes a purpose with a name and an optional maximum amount, the system shall create it in status `proposed` with pending action `activate` (was 0001/R8).
- FR-002: When an operator requests deactivation of an `active` purpose, or reactivation of a `deactivated` one, the system shall set the purpose's pending action and leave its status unchanged until a decision (was 0001/R8).
- FR-003: When the principal approves a purpose's pending action, the system shall apply it (`proposed` or `deactivated` → `active`, `active` → `deactivated`) and clear the pending action; when the principal rejects it, the system shall record the reason, set a `proposed` purpose to `rejected` and leave any other status unchanged (was 0001/R8).
- FR-004: If the name of a new purpose equals, ignoring case and surrounding spaces, the name of a purpose of the unit that is not `rejected`, then the system shall refuse it with `purpose-name-taken`.
- FR-005: When a user lists purposes, the system shall return them ordered by name and `id`, with a default page size of 200, filtered by `status` when given.

Deduction requests

- FR-006: When a treasurer requests a deduction with an active purpose, an amount and a list of savings accounts, the system shall create one pending deduction per account in one batch (was 0001/R7).
- FR-007: When a treasurer requests a deduction with an active purpose, an amount and a class group, the system shall create one pending deduction for each student enrolled in the class group on the posting date whose account is `active`, and list each other student as skipped with the reason (was 0001/R7).
- FR-008: If the purpose is not `active`, the amount exceeds the purpose's maximum amount or the unit’s `finance.deduction_max_amount`, or the request names a purpose by free text, then the system shall refuse the whole request with `purpose-inactive`, `amount-above-purpose-limit`, `amount-above-deduction-limit` or `validation-failed` (was 0001/R7).
- FR-009: When a deduction is created, the system shall set its expiry to the creation time plus the unit's `finance.deduction_expiry_days` setting.

Guardian approval at the teller desk

- FR-010: When a teller or treasurer submits an approval for a pending deduction with channel `teller_pin`, a guardian of the student and that guardian's PIN, the system shall verify the PIN through the people contract and, if it is correct, post the deduction, record the approval and set the deduction to `approved` (was 0001/R9).
- FR-011: If the PIN is incorrect, not set or locked, then the system shall refuse with `pin-incorrect`, `pin-not-set` or `pin-locked` (with `Retry-After`), record the failed attempt, and leave the deduction `pending_approval` (was 0001/R9).
- FR-012: If the named guardian is not linked to the student, then the system shall refuse with `guardian-not-linked` without verifying the PIN.
- FR-013: When a guardian declines a pending deduction at the desk with their PIN, the system shall set it to `declined` and post nothing.
- FR-014: If at approval the balance is below the amount, the account is not `active`, or the purpose is no longer `active`, then the system shall refuse with `insufficient-balance`, `account-not-active` or `purpose-inactive`, post nothing and leave the deduction `pending_approval` (was 0001/R10).
- FR-015: When the requester, a treasurer or the principal cancels a pending deduction with a reason, the system shall set it to `cancelled`.
- FR-016: When a pending deduction or withdrawal passes its expiry, the system shall return it as `expired` in every response from that moment, refuse an authorization or approval with `request-expired`, and record the `expired` status (publishing `finance.deduction_expired` for a deduction) in the nightly step `finance.expire_debit_requests` of 0002's `reconcile` job.

Withdrawals

- FR-017: When a teller (from their own custody account) or a treasurer (from the safe) records a withdrawal request for a savings account with an amount, the system shall create it in `pending_approval`, or in `pending_authorization` under FR-029, expiring at the end of its posting date in Asia/Jakarta (was 0001/R10, ROADMAP ST-15.4).
- FR-018: If the account is `closed` or `frozen` with a cause other than `student_left`, then the system shall refuse the request with `account-not-active`; if it is not a leaver payout (FR-034) and the unit's `finance.withdrawals_enabled` is false or the amount exceeds `finance.withdrawal_max_amount`, then it shall refuse with `withdrawals-not-allowed` or `amount-above-withdrawal-limit`.
- FR-019: When a guardian approves a withdrawal in `pending_approval` at the desk with their PIN, the system shall apply FR-010 to FR-012 and post the withdrawal from the student's savings to the paying custody account; if the balance or the paying account's cash is short, it shall refuse with `insufficient-balance` or `insufficient-cash`; if the withdrawal is still `pending_authorization`, it shall refuse with `authorization-required` without verifying the PIN (was 0001/R9, 0001/R10).
- FR-020: When a guardian declines, or the requester cancels, a pending withdrawal, the system shall apply FR-013 or FR-015.

Payments to purpose recipients

- FR-021: When a treasurer records a payment of money held for a purpose, with an amount, the paying account (safe or bank), a recipient and a reference, the system shall create it in `pending_approval`.
- FR-022: When the principal approves a pending purpose payment, the system shall post it from the purpose's payable account to the paying account and set it to `paid`; when the principal rejects it with a reason, the system shall set it to `rejected` and post nothing.
- FR-023: If a purpose payment exceeds the purpose's payable balance or the paying account's cash at approval, then the system shall refuse with `exceeds-payable` or `insufficient-cash`.

Receipts, tasks and cross-cutting

- FR-024: When a deduction or withdrawal is approved, the system shall take a receipt number from series `finance.receipt` with `setting.NextNumber` (0010) in the approval transaction; when a user with read access requests the approved request as `application/pdf`, it shall return the receipt with that number, the student, amount, purpose or "Penarikan", posting date, approval channel and desk staff member (was 0001/R3 extended to debits).
- FR-025: When a principal or treasurer opens the savings task list (0012), the system shall add the kinds `purpose_change_awaiting_approval` and `purpose_payment_awaiting_approval` for the principal and `deduction_awaiting_guardian` and `withdrawal_awaiting_authorization` for the treasurer.
- FR-026: When any write of this spec commits, the system shall record an audit entry in the same transaction with actor, role, unit, action, target, source and old and new values; a failed PIN attempt shall be audited without the PIN.
- FR-027: If the unit's `finance` entitlement is off, then the system shall refuse every operation with `module-not-active`; if it has lapsed, then the system shall serve reads and refuse writes with `module-read-only`.
- FR-028: When a write is retried with the same `Idempotency-Key` and body, the system shall return the first response with `Idempotent-Replayed: true` and post nothing again.

Treasurer authorization of large withdrawals (ADR 0020 Approvals)

- FR-029: When a withdrawal request's amount is above the unit's `finance.withdrawal_authorization_above` setting, the system shall create it in `pending_authorization`; when a treasurer who did not request it authorizes it, the system shall record the authorization and move it to `pending_approval` for the guardian's decision at the desk.
- FR-030: If the authorizer is the requester, or the withdrawal is not `pending_authorization`, then the system shall refuse the authorization with `same-person-refused` or `request-not-pending`; a principal may authorize only a withdrawal that a treasurer requested.

Leavers and guardian links (ADR 0020 Leavers)

- FR-031: When `people.student_transferred` with direction `out`, `people.student_status_changed` with event `graduated` or `withdrawn`, or `roster.enrolment_changed` with change `ended`, a `reason` other than `entered_in_error`, and no other active enrolment of the student in the unit arrives (0007), the system shall, once per student and leaving, freeze the student's `active` savings account with cause `student_left` (0001), cancel the student's pending deductions with cause `student_left`, and keep pending withdrawals.
- FR-032: When `people.student_status_changed` with event `reinstated` arrives, the system shall unfreeze the student's account if it is `frozen` with cause `student_left`, and change nothing for any other status or cause.
- FR-033: When `people.guardian_unlinked` arrives, the system shall cancel every pending deduction and withdrawal of that student with cause `guardian_unlinked`, so remaining guardians decide on a new request.
- FR-034: When a withdrawal is requested for an account `frozen` with cause `student_left`, the system shall mark it a leaver payout, ignore `finance.withdrawals_enabled` and `finance.withdrawal_max_amount`, and apply FR-029 and the guardian's approval as for any withdrawal.

## Business Rules

- BR-001: The person who proposes a purpose change never decides it; the person who records a purpose payment never approves it; the staff member who requested a deduction or withdrawal never operates the desk for its approval and never authorizes it. Each is refused with 0005's shared `same-person-refused` (422) (was 0001/R9, ROADMAP ST-15.4 C3).
- BR-002: No operation lets a staff member record a guardian's approval or decline without that guardian's credential (PIN in v0.2.0); photos of signed slips are not accepted (was 0001/R9).
- BR-003: In v0.2.0 every deduction needs guardian approval before the balance moves (was 0001/R7).
- BR-004: No savings balance, custody balance or purpose payable balance is ever negative (was 0001/R10).
- BR-005: A purpose is never deleted and its name never changes, so every past entry keeps its label (was 0001/R8).
- BR-006: A deduction or withdrawal moves from `pending_approval` exactly once, to `approved`, `declined`, `expired` or `cancelled`; a withdrawal in `pending_authorization` moves exactly once, to `pending_approval`, `expired` or `cancelled`; the approval channel does not change the states or transitions.
- BR-007: A deduction is posted as student savings → the purpose's payable account; a withdrawal as student savings → the paying custody account; a purpose payment as payable account → the paying account. Every journal balances and is dated on the posting date of 0012/FR-018.
- BR-008: The PIN is never stored, logged, audited or echoed by finance.
- BR-009: Amounts are integer rupiah; a deduction or withdrawal line is at most Rp100.000.000.
- BR-010: A `frozen` savings account takes no deduction; it allows a withdrawal only when its freeze cause is `student_left` (the leaver's payout), and the balance of a leaver stays owed to the student until it is paid out (ADR 0020 Leavers, 0001/BR-005).

## Quality Requirements

- NFR-001: A receipt PDF renders in at most 2 seconds at p95 (set by: conventions.md, "Files, documents and long work").
- NFR-002: An expired request is never returned or accepted as pending after its expiry (0 cases), and its `expired` status is recorded by the nightly step that runs at 00:30 Asia/Jakarta (set by: this spec and 0002's three scheduler jobs).
- NFR-003: Latency of a desk approval (PIN verification and posting) at p95: threshold: unset (OQ-6). Measurement: 200 desk approvals under 0002's staging load profile, p95 recorded in the release notes (ST-15.11); no pass or fail until the threshold is set.
- NFR-004: The desk approval and request screens work at 360 CSS pixels wide (set by: ROADMAP case C12; width as in 0012/NFR-004).

## User Experience

- UX-001: The purpose picker is a list of active purposes only, most used first (0001 suggestions pattern); there is no free-text field.
- UX-002: The desk approval screen shows the student, purpose, amount and requester, and hands the device to the guardian for a 6-digit PIN field labelled "PIN wali" that masks digits; the staff member never sees the digits.
- UX-003: A wrong PIN shows "PIN salah. Sisa percobaan: {n}."; a lockout shows "PIN terkunci. Coba lagi pukul {jam}." and "Atur ulang PIN hanya di sekolah dengan petugas."
- UX-004: A class request shows, before submission, the number of students who will be charged, the total, and the skipped students with their reason.
- UX-005: When the request or approval fails on the network, the form keeps its values, shows "Belum terkirim. Coba lagi." and retries with the same `Idempotency-Key`; the PIN field is cleared and must be typed again.
- UX-006: A withdrawal awaiting authorization shows "Menunggu persetujuan bendahara" at the desk with no PIN field; the treasurer's task list offers "Setujui penarikan" with the student, amount and requester; a leaver payout is labelled "Pencairan saldo siswa keluar".

## Contract

Paths are relative to `/api/v1/finance`. The shared schemas `Id`, `Date`, `Instant`, `Version`, `Rupiah`,
`PositiveRupiah`, `Text200`, `Reason` and the page shape are those of [spec 0012](0012-cash-custody-and-daily-close.md#schemas).
As in 0012, every state-changing POST on an existing resource takes `If-Match`. Idempotency keys of money operations
are kept for good.

### Operations (`finance`)

| Operation                    | Method and path                                      | Permission                        | Idempotency   | Success              | Errors (codes)                                                                                                                                                                                                                    | Covers                         |
| ---------------------------- | ---------------------------------------------------- | --------------------------------- | ------------- | -------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------ |
| `listDeductionPurposes`      | `GET /savings/purposes`                              | `finance.purpose.read`            | —             | 200                  | —                                                                                                                                                                                                                                 | FR-005, UX-001                 |
| `createDeductionPurpose`     | `POST /savings/purposes`                             | `finance.purpose.propose`         | key           | 201                  | `purpose-name-taken`                                                                                                                                                                                                              | FR-001, FR-004                 |
| `requestPurposeDeactivation` | `POST /savings/purposes/{purposeId}/deactivate`      | `finance.purpose.propose`         | If-Match      | 200                  | `purpose-change-pending`, `purpose-state-invalid`                                                                                                                                                                                 | FR-002                         |
| `requestPurposeReactivation` | `POST /savings/purposes/{purposeId}/reactivate`      | `finance.purpose.propose`         | If-Match      | 200                  | `purpose-change-pending`, `purpose-state-invalid`, `purpose-name-taken`                                                                                                                                                           | FR-002, FR-004                 |
| `approvePurposeChange`       | `POST /savings/purposes/{purposeId}/approve`         | `finance.purpose.approve`         | If-Match      | 200                  | `no-pending-change`, `same-person-refused`                                                                                                                                                                                        | FR-003, BR-001                 |
| `rejectPurposeChange`        | `POST /savings/purposes/{purposeId}/reject`          | `finance.purpose.approve`         | If-Match      | 200                  | `no-pending-change`, `same-person-refused`                                                                                                                                                                                        | FR-003, BR-001                 |
| `createDeductions`           | `POST /savings/deductions`                           | `finance.deduction.create`        | key           | 201 `DeductionBatch` | `purpose-inactive`, `amount-above-purpose-limit`, `amount-above-deduction-limit`, `no-chargeable-students`                                                                                                                        | FR-006–FR-009                  |
| `listDeductions`             | `GET /savings/deductions`                            | `finance.deduction.read`          | —             | 200                  | —                                                                                                                                                                                                                                 | FR-006, FR-007                 |
| `getDeduction`               | `GET /savings/deductions/{deductionId}`              | `finance.deduction.read`          | —             | 200                  | `not-approved` (PDF only)                                                                                                                                                                                                         | FR-024                         |
| `approveDeduction`           | `POST /savings/deductions/{deductionId}/approve`     | `finance.deduction.approve`       | key, If-Match | 200                  | `pin-incorrect`, `pin-not-set`, `pin-locked`, `guardian-not-linked`, `insufficient-balance`, `account-not-active`, `purpose-inactive`, `request-expired`, `request-not-pending`, `same-person-refused`                            | FR-010–FR-012, FR-014, FR-016  |
| `declineDeduction`           | `POST /savings/deductions/{deductionId}/decline`     | `finance.deduction.approve`       | key, If-Match | 200                  | `pin-incorrect`, `pin-not-set`, `pin-locked`, `guardian-not-linked`, `request-not-pending`                                                                                                                                        | FR-013                         |
| `cancelDeduction`            | `POST /savings/deductions/{deductionId}/cancel`      | `finance.deduction.cancel`        | If-Match      | 200                  | `request-not-pending`                                                                                                                                                                                                             | FR-015                         |
| `createWithdrawal`           | `POST /savings/withdrawals`                          | `finance.withdrawal.create`       | key           | 201                  | `withdrawals-not-allowed`, `amount-above-withdrawal-limit`, `account-not-active`, `custody-account-not-yours`                                                                                                                     | FR-017, FR-018, FR-029, FR-034 |
| `listWithdrawals`            | `GET /savings/withdrawals`                           | `finance.withdrawal.read`         | —             | 200                  | —                                                                                                                                                                                                                                 | FR-017                         |
| `getWithdrawal`              | `GET /savings/withdrawals/{withdrawalId}`            | `finance.withdrawal.read`         | —             | 200                  | `not-approved` (PDF only)                                                                                                                                                                                                         | FR-024                         |
| `authorizeWithdrawal`        | `POST /savings/withdrawals/{withdrawalId}/authorize` | `finance.withdrawal.authorize`    | key, If-Match | 200                  | `same-person-refused`, `request-not-pending`, `request-expired`                                                                                                                                                                   | FR-029, FR-030, FR-016         |
| `approveWithdrawal`          | `POST /savings/withdrawals/{withdrawalId}/approve`   | `finance.withdrawal.approve`      | key, If-Match | 200                  | `pin-incorrect`, `pin-not-set`, `pin-locked`, `guardian-not-linked`, `insufficient-balance`, `insufficient-cash`, `account-not-active`, `authorization-required`, `request-expired`, `request-not-pending`, `same-person-refused` | FR-019, FR-016                 |
| `declineWithdrawal`          | `POST /savings/withdrawals/{withdrawalId}/decline`   | `finance.withdrawal.approve`      | key, If-Match | 200                  | `pin-incorrect`, `pin-not-set`, `pin-locked`, `guardian-not-linked`, `request-not-pending`                                                                                                                                        | FR-020                         |
| `cancelWithdrawal`           | `POST /savings/withdrawals/{withdrawalId}/cancel`    | `finance.withdrawal.cancel`       | If-Match      | 200                  | `request-not-pending`                                                                                                                                                                                                             | FR-020                         |
| `createPurposePayment`       | `POST /savings/purpose-payments`                     | `finance.purpose_payment.create`  | key           | 201                  | `purpose-state-invalid`, `transfer-pair-not-allowed`                                                                                                                                                                              | FR-021                         |
| `listPurposePayments`        | `GET /savings/purpose-payments`                      | `finance.purpose_payment.read`    | —             | 200                  | —                                                                                                                                                                                                                                 | FR-021                         |
| `approvePurposePayment`      | `POST /savings/purpose-payments/{paymentId}/approve` | `finance.purpose_payment.approve` | key, If-Match | 200                  | `exceeds-payable`, `insufficient-cash`, `request-not-pending`, `same-person-refused`                                                                                                                                              | FR-022, FR-023                 |
| `rejectPurposePayment`       | `POST /savings/purpose-payments/{paymentId}/reject`  | `finance.purpose_payment.approve` | If-Match      | 200                  | `request-not-pending`, `same-person-refused`                                                                                                                                                                                      | FR-022                         |

`getDeduction` and `getWithdrawal` return JSON, or the receipt with `Accept: application/pdf` when `approved`.
`authorizeWithdrawal` takes no body. `cancelWithdrawal` also cancels a withdrawal in `pending_authorization`; that is
how a treasurer declines to authorize it.

| Permission                        | operator | treasurer  | teller            | homeroom_teacher | principal | foundation_board |
| --------------------------------- | -------- | ---------- | ----------------- | ---------------- | --------- | ---------------- |
| `finance.purpose.read`            | yes      | yes        | yes               | yes              | yes       | yes (read)       |
| `finance.purpose.propose`         | yes      | —          | —                 | —                | —         | —                |
| `finance.purpose.approve`         | —        | —          | —                 | —                | yes       | —                |
| `finance.deduction.create`        | —        | yes        | —                 | —                | —         | —                |
| `finance.deduction.read`          | —        | yes        | yes               | own class        | yes       | yes (read)       |
| `finance.deduction.approve`       | —        | yes        | yes               | —                | —         | —                |
| `finance.deduction.cancel`        | —        | yes        | —                 | —                | yes       | —                |
| `finance.withdrawal.create`       | —        | yes (safe) | yes (own custody) | —                | —         | —                |
| `finance.withdrawal.read`         | —        | yes        | yes               | own class        | yes       | yes (read)       |
| `finance.withdrawal.approve`      | —        | yes        | yes               | —                | —         | —                |
| `finance.withdrawal.authorize`    | —        | yes        | —                 | —                | stand-in  | —                |
| `finance.withdrawal.cancel`       | —        | yes        | own request       | —                | —         | —                |
| `finance.purpose_payment.create`  | —        | yes        | —                 | —                | —         | —                |
| `finance.purpose_payment.read`    | —        | yes        | —                 | —                | yes       | yes (read)       |
| `finance.purpose_payment.approve` | —        | —          | —                 | —                | yes       | —                |

`approve` permissions mean "operate the desk where the guardian approves"; the approval itself is the guardian's PIN.
`finance.withdrawal.authorize` is the treasurer's second approval (FR-029); a principal holds it only to authorize a
withdrawal a treasurer requested (FR-030). This table mirrors the 0005 matrix.

Query parameters (all lists: `limit`, `cursor`):

- `listDeductionPurposes`: `status` (repeatable). Default limit 200. Order: `name`, then `id`.
- `listDeductions`: `status` (repeatable), `accountId`, `batchId`, `purposeId`, `classGroupId`. Order: `requestedAt`
  descending, then `id` descending.
- `listWithdrawals`: `status` (repeatable), `accountId`, `leaverPayout`. Same order.
- `listPurposePayments`: `status`, `purposeId`. Same order.

### Schemas

```yaml
components:
  schemas:
    DeductionPurpose:
      type: object
      required: [id, name, status, proposedBy, proposedAt, version]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        name: { type: string, minLength: 3, maxLength: 60, pattern: "^[^\\x00-\\x1f]*$" }
        maxAmount:
          {
            $ref: "#/components/schemas/PositiveRupiah",
            description: Cap per deduction; absent if none.,
          }
        status: { type: string, enum: [proposed, active, rejected, deactivated] }
        pendingAction: { type: string, enum: [activate, deactivate, reactivate] }
        payableBalance:
          $ref: "#/components/schemas/Rupiah"
          description: Collected and not yet paid out; present for treasurer and principal.
        proposedBy: { $ref: "#/components/schemas/Id" }
        proposedAt: { $ref: "#/components/schemas/Instant" }
        decidedBy: { $ref: "#/components/schemas/Id" }
        decidedAt: { $ref: "#/components/schemas/Instant" }
        decisionReason: { $ref: "#/components/schemas/Text200" }
        version: { $ref: "#/components/schemas/Version" }
    CreateDeductionPurposeRequest:
      type: object
      required: [name]
      additionalProperties: false
      properties:
        name:
          {
            type: string,
            minLength: 3,
            maxLength: 60,
            pattern: "^[^\\x00-\\x1f]*$",
            example: Buku LKS,
          }
        maxAmount: { type: integer, format: int64, minimum: 1, maximum: 100000000 }
    RejectRequest:
      type: object
      required: [reason]
      additionalProperties: false
      properties:
        reason: { $ref: "#/components/schemas/Reason" }
    CancelRequest:
      type: object
      required: [reason]
      additionalProperties: false
      properties:
        reason: { $ref: "#/components/schemas/Reason" }
    LineAmount: { type: integer, format: int64, minimum: 1, maximum: 100000000 }
    CreateDeductionsRequest:
      type: object
      required: [purposeId, amount]
      additionalProperties: false
      description: Exactly one of accountIds and classGroupId.
      oneOf:
        - required: [accountIds]
        - required: [classGroupId]
      properties:
        purposeId: { $ref: "#/components/schemas/Id" }
        amount: { $ref: "#/components/schemas/LineAmount" }
        accountIds:
          type: array
          minItems: 1
          maxItems: 60
          uniqueItems: true
          items: { $ref: "#/components/schemas/Id" }
        classGroupId: { $ref: "#/components/schemas/Id" }
        note: { $ref: "#/components/schemas/Text200" }
    Approval:
      type: object
      required: [channel, guardianId, decidedAt]
      properties:
        channel:
          type: string
          enum: [teller_pin, guardian_app]
          description: guardian_app arrives in v0.4.0 (spec 0025). Clients show an unknown channel as "lainnya".
        decision: { type: string, enum: [approved, declined] }
        guardianId: { $ref: "#/components/schemas/Id" }
        deskStaffId: { $ref: "#/components/schemas/Id", description: Present for teller_pin. }
        decidedAt: { $ref: "#/components/schemas/Instant" }
    DebitRequestStatus:
      type: string
      description: pending_authorization applies to withdrawals only (FR-029).
      enum: [pending_authorization, pending_approval, approved, declined, expired, cancelled]
    CancelCause:
      type: string
      description: Who or what cancelled the request (FR-015, FR-031, FR-033).
      enum: [requester, treasurer, student_left, guardian_unlinked]
    ReceiptNumber:
      type: string
      maxLength: 40
      description: From 0010's finance.receipt series, for example KW/2027/000123; present when approved.
    Deduction:
      type: object
      required:
        [
          id,
          batchId,
          accountId,
          studentId,
          purposeId,
          amount,
          status,
          requestedBy,
          requestedAt,
          expiresAt,
          version,
        ]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        batchId: { $ref: "#/components/schemas/Id" }
        accountId: { $ref: "#/components/schemas/Id" }
        studentId: { $ref: "#/components/schemas/Id" }
        studentName:
          { type: string, maxLength: 100, description: From the people contract, for the screen. }
        purposeId: { $ref: "#/components/schemas/Id" }
        purposeName: { type: string, maxLength: 60 }
        amount: { $ref: "#/components/schemas/LineAmount" }
        status: { $ref: "#/components/schemas/DebitRequestStatus" }
        approval: { $ref: "#/components/schemas/Approval" }
        postingDate: { $ref: "#/components/schemas/Date", description: Present when approved. }
        receiptNumber: { $ref: "#/components/schemas/ReceiptNumber" }
        cancelReason: { $ref: "#/components/schemas/Text200" }
        cancelCause: { $ref: "#/components/schemas/CancelCause" }
        requestedBy: { $ref: "#/components/schemas/Id" }
        requestedAt: { $ref: "#/components/schemas/Instant" }
        expiresAt: { $ref: "#/components/schemas/Instant" }
        version: { $ref: "#/components/schemas/Version" }
    SkippedStudent:
      type: object
      required: [studentId, reason]
      properties:
        studentId: { $ref: "#/components/schemas/Id" }
        reason: { type: string, enum: [no_account, account_frozen, account_closed] }
    DeductionBatch:
      type: object
      required: [id, purposeId, amount, count, total, deductions, skipped]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        purposeId: { $ref: "#/components/schemas/Id" }
        classGroupId: { $ref: "#/components/schemas/Id" }
        amount: { $ref: "#/components/schemas/LineAmount" }
        count: { type: integer, format: int32, minimum: 1, maximum: 60 }
        total: { type: integer, format: int64, minimum: 1, maximum: 6000000000 }
        deductions:
          {
            type: array,
            minItems: 1,
            maxItems: 60,
            items: { $ref: "#/components/schemas/Deduction" },
          }
        skipped:
          { type: array, maxItems: 60, items: { $ref: "#/components/schemas/SkippedStudent" } }
    DeskDecisionRequest:
      type: object
      required: [channel, guardianId, pin]
      additionalProperties: false
      properties:
        channel: { type: string, enum: [teller_pin] }
        guardianId: { $ref: "#/components/schemas/Id" }
        pin:
          {
            type: string,
            pattern: "^[0-9]{6}$",
            writeOnly: true,
            description: Never echoed,
            logged or stored.,
          }
    CreateWithdrawalRequest:
      type: object
      required: [accountId, amount, paidFromAccountId]
      additionalProperties: false
      properties:
        accountId: { $ref: "#/components/schemas/Id" }
        amount: { $ref: "#/components/schemas/LineAmount" }
        paidFromAccountId:
          $ref: "#/components/schemas/Id"
          description: The safe (treasurer) or the caller's own custody account (teller), from 0012.
        note: { $ref: "#/components/schemas/Text200" }
    Withdrawal:
      type: object
      required:
        [
          id,
          accountId,
          studentId,
          amount,
          paidFromAccountId,
          status,
          requestedBy,
          requestedAt,
          expiresAt,
          leaverPayout,
          authorizationRequired,
          version,
        ]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        accountId: { $ref: "#/components/schemas/Id" }
        studentId: { $ref: "#/components/schemas/Id" }
        studentName: { type: string, maxLength: 100 }
        amount: { $ref: "#/components/schemas/LineAmount" }
        paidFromAccountId: { $ref: "#/components/schemas/Id" }
        status: { $ref: "#/components/schemas/DebitRequestStatus" }
        approval: { $ref: "#/components/schemas/Approval" }
        postingDate: { $ref: "#/components/schemas/Date" }
        receiptNumber: { $ref: "#/components/schemas/ReceiptNumber" }
        leaverPayout:
          {
            type: boolean,
            description: True when paid from an account frozen with cause student_left (FR-034).,
          }
        authorizationRequired:
          { type: boolean, description: True when the amount was above the threshold (FR-029). }
        authorizedBy: { $ref: "#/components/schemas/Id" }
        authorizedAt: { $ref: "#/components/schemas/Instant" }
        note: { $ref: "#/components/schemas/Text200" }
        cancelReason: { $ref: "#/components/schemas/Text200" }
        cancelCause: { $ref: "#/components/schemas/CancelCause" }
        requestedBy: { $ref: "#/components/schemas/Id" }
        requestedAt: { $ref: "#/components/schemas/Instant" }
        expiresAt: { $ref: "#/components/schemas/Instant" }
        version: { $ref: "#/components/schemas/Version" }
    CreatePurposePaymentRequest:
      type: object
      required: [purposeId, amount, paidFromAccountId, recipient, reference]
      additionalProperties: false
      properties:
        purposeId: { $ref: "#/components/schemas/Id" }
        amount: { $ref: "#/components/schemas/PositiveRupiah" }
        paidFromAccountId:
          { $ref: "#/components/schemas/Id", description: The safe or a bank account. }
        recipient:
          {
            type: string,
            minLength: 3,
            maxLength: 100,
            pattern: "^[^\\x00-\\x1f]*$",
            example: Kantin sekolah,
          }
        reference: { type: string, minLength: 1, maxLength: 40, pattern: "^[^\\x00-\\x1f]*$" }
    PurposePayment:
      type: object
      required:
        [
          id,
          purposeId,
          amount,
          paidFromAccountId,
          recipient,
          reference,
          status,
          requestedBy,
          requestedAt,
          version,
        ]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        purposeId: { $ref: "#/components/schemas/Id" }
        amount: { $ref: "#/components/schemas/PositiveRupiah" }
        paidFromAccountId: { $ref: "#/components/schemas/Id" }
        recipient: { type: string, maxLength: 100 }
        reference: { type: string, maxLength: 40 }
        status: { type: string, enum: [pending_approval, paid, rejected] }
        postingDate: { $ref: "#/components/schemas/Date" }
        decisionReason: { $ref: "#/components/schemas/Text200" }
        requestedBy: { $ref: "#/components/schemas/Id" }
        requestedAt: { $ref: "#/components/schemas/Instant" }
        decidedBy: { $ref: "#/components/schemas/Id" }
        decidedAt: { $ref: "#/components/schemas/Instant" }
        version: { $ref: "#/components/schemas/Version" }
```

Pages: `DeductionPurposePage`, `DeductionPage`, `WithdrawalPage`, `PurposePaymentPage`, in the page shape of 0012.
Approve and decline requests take `DeskDecisionRequest`; reject and cancel take `RejectRequest` and `CancelRequest`;
`requestPurposeDeactivation`, `requestPurposeReactivation` and `approvePurposeChange` take no body. Every response
returns the resource in its new state.

### Errors

| Code                            | Status | Title (shown to users)                         | When                                                                                                                               |
| ------------------------------- | ------ | ---------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| `purpose-name-taken`            | 422    | Nama keperluan sudah ada                       | FR-004                                                                                                                             |
| `purpose-change-pending`        | 409    | Masih ada perubahan yang menunggu persetujuan  | A purpose already has a pending action                                                                                             |
| `purpose-state-invalid`         | 409    | Status keperluan tidak sesuai                  | Deactivate a non-active purpose, reactivate a non-deactivated one, or pay a rejected or proposed purpose                           |
| `no-pending-change`             | 409    | Tidak ada perubahan yang perlu disetujui       | Approve or reject without a pending action                                                                                         |
| `purpose-inactive`              | 409    | Keperluan ini tidak aktif                      | FR-008, FR-014                                                                                                                     |
| `amount-above-purpose-limit`    | 422    | Jumlah melebihi batas keperluan                | FR-008                                                                                                                             |
| `no-chargeable-students`        | 422    | Tidak ada siswa yang bisa dipotong             | A class request where every student is skipped                                                                                     |
| `pin-incorrect`                 | 422    | PIN salah                                      | FR-011; the problem carries `attemptsLeft` (integer)                                                                               |
| `pin-not-set`                   | 422    | Wali belum membuat PIN                         | FR-011                                                                                                                             |
| `pin-locked`                    | 429    | PIN terkunci sementara                         | FR-011; `Retry-After` in seconds and `lockedUntil` in the problem                                                                  |
| `guardian-not-linked`           | 422    | Wali ini tidak terdaftar untuk siswa tersebut  | FR-012                                                                                                                             |
| `insufficient-balance`          | 422    | Saldo tidak cukup                              | FR-014, FR-019 (shared with 0001 and 0012)                                                                                         |
| `insufficient-cash`             | 422    | Uang di kas tidak cukup                        | FR-019, FR-023 (defined in 0012)                                                                                                   |
| `account-not-active`            | 409    | Rekening tabungan tidak aktif                  | Frozen account for a deduction; closed account, or frozen with a cause other than `student_left`, for a withdrawal (BR-010)        |
| `request-expired`               | 409    | Permintaan sudah kedaluwarsa                   | FR-016                                                                                                                             |
| `request-not-pending`           | 409    | Permintaan ini sudah diproses                  | A decision on a request not `pending_approval`, an authorization on one not `pending_authorization`, or a cancel on one in neither |
| `authorization-required`        | 409    | Penarikan ini perlu persetujuan bendahara dulu | FR-019: desk approval of a withdrawal still `pending_authorization`                                                                |
| `withdrawals-not-allowed`       | 422    | Penarikan tidak diizinkan di unit ini          | FR-018                                                                                                                             |
| `amount-above-deduction-limit`  | 422    | Jumlah melebihi batas potongan sekolah         | FR-008                                                                                                                             |
| `amount-above-withdrawal-limit` | 422    | Jumlah melebihi batas penarikan                | FR-018                                                                                                                             |
| `custody-account-not-yours`     | 403    | Kas ini bukan milik Anda                       | A teller pays from a custody account other than their own                                                                          |
| `exceeds-payable`               | 422    | Jumlah melebihi dana keperluan yang terkumpul  | FR-023                                                                                                                             |
| `not-approved`                  | 409    | Bukti tersedia setelah disetujui               | Receipt PDF for a request not `approved`                                                                                           |

`transfer-pair-not-allowed` (0012) is returned when a purpose payment names a staff custody account. BR-001 refusals
use 0005's shared `422 same-person-refused` ("Persetujuan harus oleh orang lain"); this spec does not redefine it.

### Events

| Event                           | Published when                                    | Payload                  | Consumers                                                                               |
| ------------------------------- | ------------------------------------------------- | ------------------------ | --------------------------------------------------------------------------------------- |
| `finance.purpose_proposed`      | A purpose change becomes pending (FR-001, FR-002) | `PurposeProposedV1`      | notify (0015): eligible principal                                                       |
| `finance.deduction_requested`   | A deduction batch is created                      | `DeductionRequestedV1`   | notify (0015): eligible desk staff                                                      |
| `finance.deduction_approved`    | A deduction is approved and posted                | `DebitDecidedV1`         | notify (0015): the requester                                                            |
| `finance.deduction_declined`    | A deduction is declined                           | `DebitDecidedV1`         | notify (0015): the requester                                                            |
| `finance.deduction_expired`     | A deduction expires                               | `DebitDecidedV1`         | notify (0015): the requester                                                            |
| `finance.withdrawal_requested`  | A withdrawal request is recorded (FR-017)         | `WithdrawalRequestedV1`  | notify (0015): eligible desk staff, or the unit's treasurers when `needs_authorization` |
| `finance.withdrawal_authorized` | A treasurer authorizes a withdrawal (FR-029)      | `WithdrawalAuthorizedV1` | notify (0015): eligible desk staff                                                      |
| `finance.withdrawal_paid`       | A withdrawal is approved and posted               | `DebitDecidedV1`         | notify (0015): the requester                                                            |
| `finance.purpose_payment_paid`  | A purpose payment is approved and posted          | `PurposePaymentPaidV1`   | notify (0015): the requester                                                            |

The request event routes the approval. `finance.withdrawal_paid` records the posted withdrawal. Cancellations from
FR-031 and FR-033 publish nothing new: the cancelled request carries its `cancelCause`, and 0014 reads it.

Consumed (0007), each handled once per event with `event.Once` and inside the unit's tenancy:

| Event                           | Filter                                                                                                                                               | Handling       |
| ------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- | -------------- |
| `people.student_transferred`    | direction `out`                                                                                                                                      | FR-031         |
| `people.student_status_changed` | event `graduated` or `withdrawn`; event `reinstated`                                                                                                 | FR-031; FR-032 |
| `roster.enrolment_changed`      | change `ended`, `reason` not `entered_in_error`, and the student has no other enrolment in the unit (an enrolment entered in error is 0001/FR-001's) | FR-031         |
| `people.guardian_unlinked`      | any                                                                                                                                                  | FR-033         |

```yaml
components:
  schemas:
    PurposeProposedV1:
      type: object
      required: [schema_version, unit_id, purpose_id, requested_by, pending_action]
      properties:
        schema_version: { type: integer, enum: [1] }
        unit_id: { type: string, format: uuid }
        purpose_id: { type: string, format: uuid }
        requested_by: { type: string, format: uuid }
        pending_action: { type: string, enum: [activate, deactivate, reactivate] }
    WithdrawalRequestedV1:
      type: object
      required: [schema_version, unit_id, request_id, requested_by, account_id, amount]
      properties:
        schema_version: { type: integer, enum: [1] }
        unit_id: { type: string, format: uuid }
        request_id: { type: string, format: uuid }
        requested_by: { type: string, format: uuid }
        account_id: { type: string, format: uuid }
        amount: { type: integer, format: int64, minimum: 1 }
        needs_authorization: { type: boolean }
        leaver_payout: { type: boolean }
    WithdrawalAuthorizedV1:
      type: object
      required:
        [
          schema_version,
          unit_id,
          request_id,
          requested_by,
          account_id,
          amount,
          authorized_by,
          authorized_at,
        ]
      properties:
        schema_version: { type: integer, enum: [1] }
        unit_id: { type: string, format: uuid }
        request_id: { type: string, format: uuid }
        requested_by: { type: string, format: uuid }
        account_id: { type: string, format: uuid }
        amount: { type: integer, format: int64, minimum: 1 }
        authorized_by: { type: string, format: uuid }
        authorized_at: { type: string, format: date-time }
        leaver_payout: { type: boolean }
    DeductionRequestedV1:
      required:
        [
          schema_version,
          unit_id,
          batch_id,
          purpose_id,
          amount,
          count,
          deduction_ids,
          student_ids,
          requested_by,
        ]
      properties:
        schema_version: { type: integer, enum: [1] }
        unit_id: { type: string, format: uuid }
        requested_by: { $ref: "#/components/schemas/Id" }
        batch_id: { $ref: "#/components/schemas/Id" }
        purpose_id: { $ref: "#/components/schemas/Id" }
        amount: { $ref: "#/components/schemas/PositiveRupiah" }
        count: { type: integer, format: int32, minimum: 1, maximum: 60 }
        deduction_ids: { type: array, maxItems: 60, items: { $ref: "#/components/schemas/Id" } }
        student_ids: { type: array, maxItems: 60, items: { $ref: "#/components/schemas/Id" } }
    DebitDecidedV1:
      required:
        [
          schema_version,
          unit_id,
          request_id,
          kind,
          account_id,
          student_id,
          amount,
          status,
          requested_by,
        ]
      properties:
        schema_version: { type: integer, enum: [1] }
        unit_id: { type: string, format: uuid }
        requested_by: { $ref: "#/components/schemas/Id" }
        request_id: { $ref: "#/components/schemas/Id" }
        kind: { type: string, enum: [deduction, withdrawal] }
        account_id: { $ref: "#/components/schemas/Id" }
        student_id: { $ref: "#/components/schemas/Id" }
        purpose_id: { $ref: "#/components/schemas/Id" }
        amount: { $ref: "#/components/schemas/PositiveRupiah" }
        status: { type: string, enum: [approved, declined, expired] }
        channel: { type: string, enum: [teller_pin, guardian_app] }
        guardian_id: { $ref: "#/components/schemas/Id" }
        posting_date: { $ref: "#/components/schemas/Date" }
    PurposePaymentPaidV1:
      required:
        [
          schema_version,
          unit_id,
          payment_id,
          purpose_id,
          amount,
          paid_from_account_id,
          posting_date,
          approved_by,
          requested_by,
        ]
      properties:
        schema_version: { type: integer, enum: [1] }
        unit_id: { type: string, format: uuid }
        requested_by: { $ref: "#/components/schemas/Id" }
        payment_id: { $ref: "#/components/schemas/Id" }
        purpose_id: { $ref: "#/components/schemas/Id" }
        amount: { $ref: "#/components/schemas/PositiveRupiah" }
        paid_from_account_id: { $ref: "#/components/schemas/Id" }
        posting_date: { $ref: "#/components/schemas/Date" }
        approved_by: { $ref: "#/components/schemas/Id" }
```

### Module contracts

No new function in `finance/contract.go`. Inside finance, the approval use case takes the channel as data, so spec
0025 adds an operation, not a state:

```go
// GuardianDecision is a guardian's approval or decline, from any channel.
type GuardianDecision struct {
	Channel     domain.ApprovalChannel // teller_pin; guardian_app from v0.4.0
	GuardianID  value.ID
	DeskStaffID *value.ID // set for teller_pin
	Approve     bool
}

// DecideDebit applies one decision to a pending deduction or withdrawal (BR-006).
func (d *Debits) DecideDebit(ctx context.Context, requestID value.ID, version int32, dec GuardianDecision) (domain.DebitRequest, error)
```

Consumed:

| Contract       | Function                                                                                                                                         | Used for                                               |
| -------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------ |
| people (0007)  | `GuardiansOf(ctx, StudentID)`, `VerifyGuardianPINFor(ctx, GuardianID, pin, purpose)`, `Student(ctx, StudentID)`                                  | FR-010–FR-012; names on screens and receipts           |
| people (0007)  | `ErrPINIncorrect{AttemptsLeft}`, `ErrPINLocked{Until}`, `ErrPINNotSet` from `VerifyGuardianPINFor`; `PersonID` on `GuardianInfo` and `StaffInfo` | FR-011; BR-001 when the requester is also the guardian |
| roster (0007)  | `StudentsIn(ctx, ClassGroupID, date)`                                                                                                            | FR-007                                                 |
| access (0005)  | `Can(ctx, permission, target)`, `ClassGroupsOf(ctx, StaffID)`                                                                                    | Permissions; homeroom own class                        |
| audit (0009)   | `Record(ctx, tx, audit.Entry)`                                                                                                                   | FR-026                                                 |
| entitlement    | `Check(ctx, "finance", write)`                                                                                                                   | FR-027                                                 |
| setting (0010) | `Policy(ctx, key, on, &out)` for the keys below; `NextNumber(ctx, tx, "finance.receipt", on)`                                                    | FR-009, FR-018, FR-029; FR-024                         |
| finance (0001) | savings account freeze and unfreeze with a cause (inside the module), `SavingsAccountInfo.FrozenCause`                                           | FR-031, FR-032, BR-010                                 |
| document       | `RenderPDF(ctx, "finance/receipt", data)`                                                                                                        | FR-024                                                 |
| ledger (0011)  | `Post(ctx, tx, ledger.Journal)`, `Balance(ctx, AccountID, on)`                                                                                   | BR-007, BR-004                                         |
| finance (0012) | `PostingCalendar.PostingDate(ctx, tx)`, custody accounts, task list                                                                              | Posting date, paying accounts, FR-025                  |

Use the values and defaults from the [0010 policy registry](0010-settings-and-numbering.md#policy-registry-pilot).
Read `finance.deduction_expiry_days` into `int32`, `finance.withdrawals_enabled` into `bool` and the three amount
limits (`finance.deduction_max_amount`, `finance.withdrawal_max_amount` and `finance.withdrawal_authorization_above`)
into `setting.AmountLimit`. `finance.withdrawal_authorization_above` is declared in the 0010 registry (default
Rp500.000; "no limit" means authorization is never needed); the amount is compared on the request's posting date.

### Later-release module contracts

Each declaration applies starting with the indicated release and remains subject to that release’s activation and scope checks.

#### Release v0.3.0, for 0021

**Exit obligation evidence.** Provide scoped pending deductions, purpose obligations and withdrawal readiness to 0012's `ExitFinanceCutoff` within the finance owner. Register their approved history and source proof through 0008's `export.Source` and `ExitDisposition.Apply`. The exit snapshot uses the existing 0011 ledger reads and preserves active holds.

#### Release v0.4.0, for 0027

**Deduction approval task source.**

```go
PendingTasks(ctx context.Context, after *TaskKey, limit int32) ([]PendingTask, error)
ObserveTask(ctx context.Context, tx pgx.Tx, key TaskKey, lock bool) (*PendingTask, error)
CanActOnTask(ctx context.Context, tx pgx.Tx, key TaskKey, staffID value.ID) (bool, error)
TaskActors(ctx context.Context, tx pgx.Tx, key TaskKey, after value.ID, limit int32) ([]value.ID, error)
```

Expose one `deduction_approval` item per unexpired pending request and approval generation. Use existing maker exclusions and due times. Lock current approval state and keep any guardian-only task out of the staff queue. Implement the exact 0027 provider interface and register at composition using the `kernel/discovery` types defined in 0027.

## Data

Schema `finance`; every table follows 0012's rules (`unit_id … DEFAULT tenancy.current_unit()`, `ENABLE` and `FORCE`
row-level security, tenancy policy, grant to `cendekia_app`, foreign keys including `unit_id`, append-only tables with
`SELECT, INSERT` and the refuse-change trigger, an isolation test per table).

- `deduction_purpose` (SELECT, INSERT, UPDATE): `id uuid PK`; `unit_id`; `name text NOT NULL CHECK (length(name) BETWEEN 3 AND 60)`; `name_key text NOT NULL` (lower-cased, trimmed); `max_amount bigint CHECK (max_amount BETWEEN 1 AND 100000000)`; `status text NOT NULL CHECK (status IN ('proposed','active','rejected','deactivated'))`; `pending_action text CHECK (pending_action IN ('activate','deactivate','reactivate'))`; `payable_account_id uuid` (ledger account, set on first activation); `proposed_by uuid NOT NULL`; `proposed_at timestamptz NOT NULL`; `decided_by uuid`; `decided_at timestamptz`; `decision_reason text CHECK (length(decision_reason) <= 200)`; `version int NOT NULL DEFAULT 1`. Unique `(unit_id, name_key) WHERE status <> 'rejected'`. A trigger refuses any change to `name` (BR-005); no `DELETE` grant.
- `purpose_event` (SELECT, INSERT): `id uuid PK`; `unit_id`; `purpose_id uuid NOT NULL` FK; `kind text CHECK (kind IN ('proposed','approved','rejected'))`; `action text NOT NULL`; `actor uuid NOT NULL`; `reason text`; `at timestamptz NOT NULL DEFAULT now()`.
- `debit_batch` (SELECT, INSERT): `id uuid PK`; `unit_id`; `purpose_id uuid NOT NULL` FK; `amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 100000000)`; `class_group_id uuid`; `note text CHECK (length(note) <= 200)`; `created_by uuid NOT NULL`; `created_at timestamptz NOT NULL DEFAULT now()`.
- `debit_request` (SELECT, INSERT, UPDATE): `id uuid PK`; `unit_id`; `kind text CHECK (kind IN ('deduction','withdrawal'))`; `batch_id uuid` FK (deductions); `account_id uuid NOT NULL` FK to `savings_account`; `student_id uuid NOT NULL`; `purpose_id uuid` FK; `paid_from_account_id uuid` FK to `custody_account` (withdrawals); `amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 100000000)`; `status text NOT NULL CHECK (status IN ('pending_authorization','pending_approval','approved','declined','expired','cancelled'))`; `leaver_payout boolean NOT NULL DEFAULT false`; `authorization_required boolean NOT NULL DEFAULT false`; `authorized_by uuid`; `authorized_at timestamptz`; `receipt_number text`; `cancel_cause text CHECK (cancel_cause IN ('requester','treasurer','student_left','guardian_unlinked'))`; `requested_by uuid NOT NULL`; `requested_at timestamptz NOT NULL`; `expires_at timestamptz NOT NULL`; `decided_at timestamptz`; `posting_date date`; `journal_id uuid`; `cancel_reason text CHECK (length(cancel_reason) <= 200)`; `version int NOT NULL DEFAULT 1`; `CHECK ((kind = 'deduction') = (purpose_id IS NOT NULL AND batch_id IS NOT NULL))`; `CHECK ((kind = 'withdrawal') = (paid_from_account_id IS NOT NULL))`; `CHECK ((status = 'approved') = (journal_id IS NOT NULL AND receipt_number IS NOT NULL))`; `CHECK (kind = 'withdrawal' OR (NOT leaver_payout AND NOT authorization_required))`; `CHECK (status <> 'pending_authorization' OR authorization_required)`; `CHECK (authorized_by IS NULL OR authorization_required)`; `UNIQUE (unit_id, receipt_number)`.
- `debit_approval` (SELECT, INSERT): `id uuid PK`; `unit_id`; `request_id uuid NOT NULL` FK, `UNIQUE (unit_id, request_id)`; `channel text CHECK (channel IN ('teller_pin','guardian_app'))`; `decision text CHECK (decision IN ('approved','declined'))`; `guardian_id uuid NOT NULL`; `desk_staff_id uuid`; `decided_at timestamptz NOT NULL DEFAULT now()`; `CHECK ((channel = 'teller_pin') = (desk_staff_id IS NOT NULL))`.
- `pin_failure` (SELECT, INSERT): `id uuid PK`; `unit_id`; `request_id uuid NOT NULL` FK; `guardian_id uuid NOT NULL`; `desk_staff_id uuid NOT NULL`; `outcome text CHECK (outcome IN ('incorrect','locked','not_set'))`; `at timestamptz NOT NULL DEFAULT now()`. Written in its own transaction, so a refused approval still leaves the record.
- `purpose_payment` (SELECT, INSERT, UPDATE): `id uuid PK`; `unit_id`; `purpose_id uuid NOT NULL` FK; `amount bigint NOT NULL CHECK (amount > 0)`; `paid_from_account_id uuid NOT NULL` FK to `custody_account`; `recipient text NOT NULL CHECK (length(recipient) BETWEEN 3 AND 100)`; `reference text NOT NULL CHECK (length(reference) BETWEEN 1 AND 40)`; `status text CHECK (status IN ('pending_approval','paid','rejected'))`; `requested_by uuid NOT NULL`; `requested_at timestamptz NOT NULL`; `decided_by uuid`; `decided_at timestamptz`; `decision_reason text`; `posting_date date`; `journal_id uuid`; `version int NOT NULL DEFAULT 1`.

Indexes: `debit_request (unit_id, status, expires_at) WHERE status IN ('pending_authorization','pending_approval')` (expiry step);
`debit_request (unit_id, student_id) WHERE status IN ('pending_authorization','pending_approval')` (leavers and guardian links);
`debit_request (unit_id, account_id, requested_at DESC, id DESC)`; `debit_request (unit_id, batch_id)`;
`debit_request (unit_id, requested_by, decided_at)` and `pin_failure (unit_id, desk_staff_id, at)` for 0014's weekly
report; `purpose_payment (unit_id, status)`.

Ledger accounts (0011): one `payable_recipient` per purpose. Migration: one migration on empty tables before go-live;
no backfill.

Apply 0001/FR-023 before a new savings write. If regional clearance is missing, unresolved, stale or prohibited,
return `409 savings-not-cleared` without posting. Existing finance evidence and authorised reads follow 0006 and 0009. Retain original signed supporting records under the 0009 schedule and expire delivery copies independently.

Declare `UNIQUE (unit_id, id)` on `deduction_purpose`, `debit_batch` and `debit_request`. The
unit-qualified links are `purpose_event.purpose_id` and `debit_batch.purpose_id` to `deduction_purpose`,
`debit_request.batch_id` to `debit_batch`, `debit_request.account_id` to `savings_account`,
`debit_request.purpose_id` and `purpose_payment.purpose_id` to `deduction_purpose`,
both `paid_from_account_id` columns to `custody_account`, and `debit_approval.request_id` and
`pin_failure.request_id` to `debit_request`. Every link uses the unit plus its named column against the target’s `(unit_id, id)` key. For example,
`FOREIGN KEY (unit_id, request_id) REFERENCES finance.debit_request (unit_id, id)` applies to both
`debit_approval` and `pin_failure`. Each column retains its declared nullability.

## Behaviour

### Debit request state machine (deductions and withdrawals)

```mermaid
stateDiagram-v2
    [*] --> pending_approval: createDeductions, or createWithdrawal at or below the threshold
    [*] --> pending_authorization: createWithdrawal above the threshold
    pending_authorization --> pending_approval: treasurer authorizes
    pending_authorization --> cancelled: requester, treasurer, student left or guardian unlinked
    pending_authorization --> expired: expiry passes
    pending_approval --> approved: guardian approves (any channel), checks pass, journal posted
    pending_approval --> declined: guardian declines (any channel)
    pending_approval --> cancelled: requester, treasurer, student left or guardian unlinked
    pending_approval --> expired: expiry passes
    approved --> [*]
    declined --> [*]
    cancelled --> [*]
    expired --> [*]
```

- A refused approval (wrong PIN, short balance, inactive account or purpose) leaves the request `pending_approval`.
- Approval order in one transaction: read the request `FOR UPDATE`, check `If-Match` and status, check expiry, check
  BR-001, check the guardian link, verify the PIN, take the posting date (0012), check account status and purpose,
  check balances (`FOR UPDATE` on the savings account), post, insert `debit_approval`, update the request, write the
  audit entry and the outbox event. A PIN failure rolls back and is then recorded in `pin_failure` and the audit log.
- Two desks approving the same request at once: one succeeds, the other gets `412 version-conflict` or
  `409 request-not-pending`.
- A withdrawal's expiry is 23:59:59 Asia/Jakarta of its posting date at creation, so an authorization must happen the
  same day.
- Authorization order in one transaction: read the withdrawal `FOR UPDATE`, check `If-Match`, status and expiry, check
  that the caller is not the requester (and, for a principal, that the requester holds the treasurer role), record
  `authorized_by` and `authorized_at`, set `pending_approval`, write the audit entry and the outbox event.
- The receipt number is taken with `setting.NextNumber` after the journal posts and before the commit, so a rolled-back
  approval consumes no number.
- Leaving handlers run in one transaction per event: freeze (0001), cancel pending deductions with
  `cancel_cause = 'student_left'`, audit with the system as actor. A second leaving event for the same student finds the
  account already frozen and changes nothing.

### Purpose state machine

```mermaid
stateDiagram-v2
    [*] --> proposed: createDeductionPurpose (pending activate)
    proposed --> active: approve
    proposed --> rejected: reject
    active --> active: request deactivate, then reject
    active --> deactivated: request deactivate, then approve
    deactivated --> active: request reactivate, then approve
    rejected --> [*]
```

### Jobs

No scheduler job of its own. Reads treat a pending request past `expires_at` as `expired` (FR-016). The nightly step
`finance.expire_debit_requests` (registered with `job.NightlyStep` in 0002's `reconcile` job at 00:30 Asia/Jakarta)
persists `expired` for each unit in batches of 500, writes an audit entry with the system as actor and publishes
`finance.deduction_expired` for deductions. Idempotent: it selects only rows still pending in the database.

## Threat model

Assets: student savings balances, money held for purposes, the guardian's consent, the guardian PIN.

Actors: treasurer, teller, operator, principal (insiders); guardian; a staff member who is also a guardian; an
outsider with a stolen staff session.

| Abuse case                                                                     | Control                                                                                                                      |
| ------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------- |
| Treasurer invents a deduction and approves it                                  | Approval needs the guardian's PIN; no operation records approval without it (BR-002, FR-010)                                 |
| Desk staff watch or guess the guardian's PIN                                   | Masked field typed by the guardian; 5 wrong PINs lock for 30 minutes (0007); failures per desk staff in 0014's weekly report |
| Requester operates the desk for their own request                              | `same-person-refused` (BR-001)                                                                                               |
| Staff member who is also a guardian approves their own request for their child | Person link check between requester and guardian (BR-001, people `PersonID`)                                                 |
| Operator creates a fake purpose to drain balances                              | Principal approves every purpose change; operator cannot request deductions (FR-003, matrix)                                 |
| Purpose renamed to disguise past deductions                                    | Name immutable; deactivate only (BR-005)                                                                                     |
| Money collected for a purpose taken from the safe                              | Purpose payments need the principal; cash check; payable cannot go negative (FR-022, FR-023)                                 |
| Deduction over the balance                                                     | Balance check under row lock at approval (FR-014, BR-004)                                                                    |
| Old request approved months later                                              | Expiry and `request-expired` (FR-016)                                                                                        |
| Teller and a guardian collude on a large cash withdrawal                       | Treasurer authorization above `finance.withdrawal_authorization_above`; requester cannot authorize (FR-029, FR-030)          |
| A leaver's balance taken by a deduction after they leave                       | Account frozen on the leaving event; pending deductions cancelled; payout only by withdrawal (FR-031, BR-010)                |
| An unlinked guardian approves at the desk                                      | Pending requests cancelled on `people.guardian_unlinked`; link checked at approval (FR-033, FR-012)                          |
| Replay of an approval request                                                  | `Idempotency-Key`, `If-Match`, single transition (BR-006)                                                                    |
| PIN leaked in logs or audit                                                    | `writeOnly`, never logged, never audited (BR-008)                                                                            |
| Cross-unit approval with a forged `X-Unit-ID`                                  | Scope resolver and row-level security; another unit's request is `404`                                                       |

## Acceptance Criteria

### AC-001: C1 happy path: operator proposes, principal approves a purpose

Covers: FR-001, FR-003
Given an operator, when they propose "Buku LKS" with maximum Rp150.000, then it is `proposed` with pending action
`activate`; when the principal approves it, then it is `active` with no pending action and appears in the picker.

### AC-002: C3 permission: proposer cannot approve; treasurer cannot propose

Covers: BR-001, FR-001
Given a principal who also holds the operator role proposed a purpose, when they approve it, then the response is
`422 same-person-refused`; when a treasurer calls `createDeductionPurpose`, then the response is `403 forbidden`.

### AC-003: C1 happy path: deactivate keeps the label on past entries

Covers: FR-002, FR-003, BR-005
Given an active purpose used by approved deductions, when the operator requests deactivation and the principal
approves, then the purpose is `deactivated`, past deductions still show its name, and no operation can delete or
rename it (the database refuses an `UPDATE` of `name`).

### AC-004: C2 validation: duplicate name and reject

Covers: FR-004, FR-003
Given an active purpose "Buku LKS", when the operator proposes " buku lks ", then the response is
`422 purpose-name-taken`; given a proposed purpose, when the principal rejects it with a reason, then it is `rejected`
and its name can be proposed again.

### AC-005: C2 validation: purposes list order and filter

Covers: FR-005
Screen behaviour: UX-001
Given 3 active and 1 deactivated purposes, when a treasurer lists with `status=active`, then 3 items return ordered by
name, and the request form offers only those 3 with no free-text field.

### AC-006: C1 happy path: deduction for a whole class

Covers: FR-007, FR-009
Given class 7A has 30 students, 28 with active accounts, 1 frozen and 1 without an account, when the treasurer
requests Rp25.000 for "Buku LKS" for 7A, then 28 pending deductions are created in one batch with expiry 14 days
ahead, `skipped` lists the other 2 with `account_frozen` and `no_account`, and the total is Rp700.000.

### AC-007: C1 happy path: deduction for selected students

Covers: FR-006
Given 2 active accounts, when the treasurer requests Rp10.000 for them, then one batch with 2 pending deductions is
returned and `finance.deduction_requested` is in the outbox.

### AC-008: C2 validation: free text, inactive purpose or over the limit

Covers: FR-008
Given a treasurer, when a request has `purposeName` instead of `purposeId`, then the response is `422 validation-failed`; with a
deactivated purpose, then `409 purpose-inactive`; with Rp200.000 on a purpose capped at Rp150.000, then
`422 amount-above-purpose-limit`; in each case nothing is created.

### AC-009: C1 happy path: guardian approves at the desk

Covers: FR-010, BR-007
Given a pending Rp25.000 deduction and student balance Rp100.000, when the teller submits channel `teller_pin`, the
student's guardian and the correct PIN, then the deduction is `approved`, the balance is Rp75.000, the purpose's payable
is up Rp25.000, the approval records channel, guardian and desk staff, and `finance.deduction_approved` is in the outbox.

### AC-010: C3 permission: wrong PIN, lockout and missing PIN

Covers: FR-011
Screen behaviour: UX-003
Given a pending deduction, when a wrong PIN is entered, then the response is `422 pin-incorrect` with `attemptsLeft`,
a `pin_failure` row exists and the deduction is still pending; after the fifth wrong PIN the response is
`429 pin-locked` with `Retry-After` up to 1800; for a guardian with no PIN, `422 pin-not-set`.

### AC-011: C3 permission: guardian of another student

Covers: FR-012
Given guardian G is not linked to student S, when the teller submits G's correct PIN for S's deduction, then the
response is `422 guardian-not-linked` and the people contract's PIN check is not called.

### AC-012: C3 permission: staff cannot approve without the guardian's credential

Covers: BR-002
Given the full operation list of finance, when it is inspected by a contract test, then no operation changes a
deduction or withdrawal to `approved` or `declined` without a `pin` (v0.2.0) and every approval row has a
`guardian_id`.

### AC-013: C3 permission: requester cannot run the desk for their own request

Covers: BR-001
Given treasurer TR requested a deduction, when TR submits the guardian's correct PIN at the desk, then the response is
`422 same-person-refused`; when a teller submits it, then it is approved; given a requester whose person is the
guardian, when that guardian approves, then the response is `422 same-person-refused`.

### AC-014: C1 happy path: guardian declines

Covers: FR-013
Given a pending deduction, when the guardian declines with their PIN, then it is `declined`, nothing is posted and
`finance.deduction_declined` is in the outbox.

### AC-015: C6 money: approval above the balance is refused

Covers: FR-014, BR-004
Given balance Rp20.000 and a pending Rp25.000 deduction, when the guardian approves with the correct PIN, then the
response is `422 insufficient-balance`, the balance is unchanged and the deduction is still pending.

### AC-016: C6 money: frozen account or deactivated purpose at approval

Covers: FR-014
Given the account was frozen after the request, when the guardian approves, then the response is
`409 account-not-active`; given the purpose was deactivated after the request, then `409 purpose-inactive`.

### AC-017: C1 happy path: cancel a pending deduction

Covers: FR-015
Given a pending deduction, when the requester cancels with a reason, then it is `cancelled`; when anyone then approves
it, then the response is `409 request-not-pending`; given another pending deduction, when the principal cancels it with
a reason, then it is `cancelled`.

### AC-018: C5 concurrency: expiry

Covers: FR-016, FR-009, NFR-002
Given a deduction created 14 days ago at 08:00, when it is read one second after `expiresAt`, then its status is
`expired`; when an approval arrives at that moment, then the response is `409 request-expired` and nothing is posted; when the
nightly step runs at 00:30, then the row is `expired`, one `finance.deduction_expired` is in the outbox, and a second run
adds nothing.

### AC-019: C5 concurrency: two desks approve the same request

Covers: BR-006, FR-028
Given one pending deduction, when two desks submit approvals at the same moment, then exactly one journal is posted and
the other request gets `412 version-conflict` or `409 request-not-pending`; a retry with the first key returns the
first response with `Idempotent-Replayed: true`.

### AC-020: C1 happy path: withdrawal at the teller

Covers: FR-017, FR-019
Given balance Rp100.000 and the teller's custody Rp200.000, when the teller requests a Rp50.000 withdrawal paid from
their custody and the guardian approves with their PIN, then the balance is Rp50.000, the teller's custody is
Rp150.000, the withdrawal is `approved` with today's posting date, and `finance.withdrawal_paid` is in the outbox.

### AC-021: C6 money: withdrawal rules, closed account and short cash

Covers: FR-018, FR-019
Given `finance.withdrawals_enabled` true and `finance.withdrawal_max_amount` Rp50.000, when the teller requests Rp60.000, then the
response is `422 amount-above-withdrawal-limit`; with `allowed: false`, `422 withdrawals-not-allowed`; for a closed
account, `409 account-not-active`; given the teller's custody is Rp30.000, when the guardian approves Rp50.000, then
`422 insufficient-cash`.

### AC-022: C3 permission: teller pays only from own custody

Covers: FR-017
Given teller TL, when TL requests a withdrawal paid from the safe or another teller's account, then the response is
`403 custody-account-not-yours`.

### AC-023: C1 happy path: withdrawal declined, cancelled or expired at day end

Covers: FR-020, FR-016
Given a pending withdrawal, when the guardian declines with their PIN, then it is `declined`; given another, when the
teller cancels it, then it is `cancelled`; given one still pending at 23:59:59 WIB, then from 00:00 it reads `expired`
and after the 00:30 step its row is `expired`.

### AC-024: C1 happy path: purpose payment with principal approval

Covers: FR-021, FR-022
Given purpose "Buku LKS" with payable Rp700.000 and the safe at Rp900.000, when the treasurer records Rp700.000 to
"Toko Buku Ilmu" from the safe and the principal approves, then the payable is 0, the safe is Rp200.000, and the
payment is `paid`; when the principal rejects another with a reason, then it is `rejected` and nothing is posted.

### AC-025: C6 money: purpose payment over the payable or the cash

Covers: FR-023, BR-004
Given payable Rp100.000, when the principal approves a Rp150.000 payment, then the response is `422 exceeds-payable`;
given payable Rp100.000 and a bank balance of Rp50.000, when a Rp100.000 payment from that bank is approved, then
`422 insufficient-cash`.

### AC-026: C3 permission: the treasurer cannot approve a purpose payment

Covers: FR-022, BR-001
Given a pending purpose payment, when the treasurer approves it, then the response is `403 forbidden`; given a
principal who recorded it while acting as treasurer, then `422 same-person-refused`.

### AC-027: C11 reports: receipt for a deduction or withdrawal

Covers: FR-024, NFR-001
Given an approved deduction, when the teller requests it as `application/pdf`, then a receipt with student, amount,
purpose, posting date, channel "PIN di loket" and desk staff returns within 2 seconds at p95 over 50 runs; for a pending
one, `409 not-approved`.

### AC-028: C8 notice: tasks for principal and treasurer

Covers: FR-025
Given one pending purpose change, one pending purpose payment, three pending deductions and one withdrawal in
`pending_authorization` requested by a teller, when the principal opens the task list, then it contains the two
approval tasks; when the treasurer opens it, then it contains three `deduction_awaiting_guardian` tasks and one
`withdrawal_awaiting_authorization` task.

### AC-029: C7 audit: writes and PIN failures are audited without the PIN

Covers: FR-026, BR-008
Given each write of this spec and one wrong-PIN attempt, when they complete, then each has one audit entry with actor,
role, unit, action, target, source and old → new values; no audit entry, log line, problem body or table contains the
submitted PIN.

### AC-030: C9 entitlement: module off or lapsed

Covers: FR-027
Given `finance` lapsed, when the treasurer lists deductions, then the list returns; when they create one, then
`403 module-read-only`; given it is off, every operation returns `403 module-not-active`.

### AC-031: C4 tenancy: another unit's deduction

Covers: BR-006, FR-010
Given a teller of unit A and a pending deduction of unit B, when they approve it with `X-Unit-ID` of unit A, then the
response is `404 not-found` and nothing changes.

### AC-032: C6 money: property test on balances

Covers: BR-004, BR-007, BR-009, BR-003
Given random sequences of deposits, deduction requests, approvals, declines, withdrawals and purpose payments on the use
cases with in-memory fakes, when they run, then no savings, custody or payable balance is negative, every journal sums to 0, every
posted deduction has an approval row, and every amount is an integer within its bounds.

### AC-033: C10 weak network: retry keeps the form but not the PIN

Covers: FR-028
Screen behaviour: UX-005
Given a desk approval that fails on the network, when the teller presses "Coba lagi", then the student, amount and
guardian stay selected, the PIN field is empty and must be typed by the guardian again, and the retry uses the same
`Idempotency-Key`.

### AC-034: C12 usability: desk screen on a small phone

Covers: NFR-004
Screen behaviour: UX-002, UX-004
Given a 360 × 640 viewport, when the desk approval and class request screens render, then nothing scrolls
horizontally, the PIN field masks digits and is labelled "PIN wali" for screen readers, and the class request shows the
charged count, total and skipped students before submission.

### AC-036: C1 happy path: treasurer authorizes a large withdrawal

Covers: FR-029, FR-019
Screen behaviour: UX-006
Given `finance.withdrawal_authorization_above` Rp500.000 and balance Rp900.000, when teller TL requests Rp600.000 from
their custody, then the withdrawal is `pending_authorization` with `authorizationRequired` true and the desk shows
"Menunggu persetujuan bendahara" with no PIN field; when treasurer TR authorizes it, then it is `pending_approval` with
`authorizedBy` TR; when the guardian approves with their PIN, then it is `approved`; a Rp500.000 request goes straight
to `pending_approval`.

### AC-037: C3 permission: authorization refusals

Covers: FR-030, FR-019, BR-001
Given treasurer TR requested a Rp600.000 withdrawal from the safe, when TR authorizes it, then the response is
`422 same-person-refused`; when the principal authorizes it, then it is `pending_approval`; given teller TL's Rp600.000
request, when the principal authorizes it, then the response is `403 forbidden`; when the guardian approves it before
any authorization, then the response is `409 authorization-required` and no PIN check runs; when TR authorizes an
already authorized withdrawal, then `409 request-not-pending`.

### AC-038: C6 money: a student who leaves is frozen and pending deductions are cancelled

Covers: FR-031, BR-010
Given student S with balance Rp80.000, two pending deductions and one pending withdrawal, when
`people.student_status_changed` with event `graduated` arrives, then S's account is `frozen` with cause `student_left`,
both deductions are `cancelled` with cause `student_left`, the withdrawal stays pending, and the balance is still
Rp80.000; when the same event is delivered again, or `roster.enrolment_changed` with change `ended` follows, then
nothing changes; given student T enrolled in two classes of the unit, when one enrolment ends, then T's account stays
`active`; given student U whose only enrolment ends with `reason` `entered_in_error`, then U's account is not frozen and
U's pending deductions stay pending; when a deduction is requested for S, then S is skipped with `account_frozen`.

### AC-039: C6 money: reinstatement unfreezes only a leaver's freeze

Covers: FR-032
Given S frozen with cause `student_left`, when `people.student_status_changed` with event `reinstated` arrives, then
the account is `active`; given U frozen with cause `manual`, when U is reinstated, then U stays `frozen`.

### AC-040: C3 permission: an ended guardian link cancels pending requests

Covers: FR-033
Given student S with one pending deduction and one withdrawal in `pending_authorization`, when
`people.guardian_unlinked` arrives for S, then both are `cancelled` with cause `guardian_unlinked` and a later approval
returns `409 request-not-pending`.

### AC-041: C6 money: leaver payout

Covers: FR-034, FR-018, BR-010
Given S frozen with cause `student_left`, balance Rp80.000, `finance.withdrawals_enabled` false and
`finance.withdrawal_max_amount` Rp50.000, when the treasurer requests Rp80.000 from the safe, then the withdrawal is
created with `leaverPayout` true and, after the guardian's PIN, S's balance is 0 and the receipt is labelled
"Pencairan saldo siswa keluar"; when a deposit is then recorded for S, then the response is `409 account-frozen`
(0001); given V frozen with cause `manual`, when a withdrawal is requested, then the response is
`409 account-not-active`; given a leaver payout of Rp600.000 with the threshold at Rp500.000, then it starts in
`pending_authorization`.

### AC-042: C6 money: receipt numbers from the shared series

Covers: FR-024
Given the unit's `finance.receipt` series at `KW/2027/000041`, when a deduction and then a withdrawal are approved,
then they carry `KW/2027/000042` and `KW/2027/000043`; when an approval is refused with `insufficient-balance`, then no
number is consumed; two approvals at the same moment never share a number.

## Stories

| Story    | Title                                                                                          | Delivers                                       | Depends on            | Release | Size |
| -------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------- | --------------------- | ------- | ---- |
| ST-15.0  | Contract: purposes, deductions, withdrawals, purpose payments (501 stubs, generated clients)   | Contract                                       | 0012 ST-14.0          | v0.2.x  | M    |
| ST-15.1  | Backend: locked purpose list with maker-checker                                                | AC-001–AC-005                                  | ST-15.0               | v0.2.x  | M    |
| ST-15.2  | Backend: deduction requests per student and per class, expiry on read and nightly step         | AC-006–AC-008, AC-017, AC-018                  | ST-15.1               | v0.2.x  | M    |
| ST-15.3  | Backend: guardian approval and decline with a PIN at the desk                                  | AC-009–AC-016, AC-019, AC-029, AC-031, AC-032  | ST-15.2, 0007 PIN     | v0.2.x  | L    |
| ST-15.4  | Backend: withdrawals                                                                           | AC-020–AC-023                                  | ST-15.3, 0012 ST-14.6 | v0.2.x  | M    |
| ST-15.5  | Backend: purpose payments with principal approval                                              | AC-024–AC-026                                  | ST-15.1, 0012 ST-14.6 | v0.2.x  | M    |
| ST-15.6  | Backend: receipts, task kinds, entitlement                                                     | AC-027, AC-028, AC-030, AC-042                 | ST-15.3, 0012 ST-14.4 | v0.2.x  | S    |
| ST-15.7  | Web: purpose list, proposals and principal decisions                                           | AC-002, AC-005, UX-001                         | ST-15.0               | v0.2.x  | M    |
| ST-15.8  | Web: deduction request screens (student and class)                                             | AC-006, AC-008, UX-004                         | ST-15.0               | v0.2.x  | M    |
| ST-15.9  | Web: desk approval for deductions and withdrawals                                              | AC-010, AC-033, AC-034, UX-002, UX-003, UX-005 | ST-15.0               | v0.2.x  | L    |
| ST-15.10 | Web: purpose payments and receipts                                                             | AC-024, AC-027                                 | ST-15.0               | v0.2.x  | S    |
| ST-15.11 | Ops: desk latency measurement on staging                                                       | NFR-003 measurement                            | ST-15.3               | v0.2.x  | S    |
| ST-15.12 | Backend: leavers and ended guardian links (consume 0007 events, freeze, cancel, leaver payout) | AC-038–AC-041                                  | ST-15.4, 0001 ST-12.1 | v0.2.x  | M    |
| ST-15.13 | Backend: treasurer authorization above the unit threshold                                      | AC-036, AC-037                                 | ST-15.4               | v0.2.x  | M    |
| ST-15.14 | Web: authorization task, waiting state at the desk, leaver payout label                        | AC-036, UX-006                                 | ST-15.0               | v0.2.x  | S    |

## Rollout

- Flags: `finance.deduction` (purposes, deductions, purpose payments) and `finance.withdrawal`.
- Entitlement `finance`. The 0010 registry values consumed here are confirmed per unit
  at onboarding (spec 0016); guardians set their PIN in person before the flag turns on for their unit (0007).
- Development → staging (synthetic guardians and PINs) → the first Pilot unit, then the others after a clean week.
- Roll back: turn the flags off; pending requests stay and expire through the nightly step; approved ones are history.
  Leaving events keep freezing accounts while the flag is off, so no leaver can receive a deposit.

## Open Questions

- OQ-1: [NON-BLOCKING] Should desk staff ≠ requester (BR-001) hold in a unit where one person is both treasurer and
  teller? Default assumed: yes; the principal can operate the desk only if spec 0005 grants it, which it does not by
  default.
- OQ-2: [NON-BLOCKING] Expiry of a pending deduction at the Pilot. Default assumed: 14 days.
- OQ-3: [NON-BLOCKING] Withdrawal rules at the Pilot (allowed at all, maximum per withdrawal, minimum balance to keep).
  Default assumed: allowed, no maximum, no minimum.
- OQ-4: [NON-BLOCKING] May a homeroom teacher request a deduction for their own class? Default assumed: no; only the
  treasurer requests in v0.2.x (ROADMAP ST-15.2).
- OQ-5: [NON-BLOCKING] Is a guardian told of a pending request by email where an address exists (0015), or only at the
  desk? Default assumed: email where an address exists, desk otherwise.
- OQ-6: [NON-BLOCKING] Desk approval latency target (NFR-003). Default assumed: measured on staging (ST-15.11), set
  before v0.3.0.
- OQ-7: [NON-BLOCKING] Confirm which receipt purposes require a documented stamp duty treatment. Fee and committee levy
  policy belongs to EP-26 (v0.3.0) and EP-71 (v1.0.0).
- OQ-8: [NON-BLOCKING] Release v0.3.0, for 0021. The exit obligation evidence contracts are built with spec 0021.
- OQ-9: [NON-BLOCKING] Release v0.4.0, for 0027. The deduction approval task source contracts are built with spec 0027.
- OQ-10: [NON-BLOCKING] Authorization threshold `finance.withdrawal_authorization_above` at the Pilot. Default assumed:
  Rp500.000 per withdrawal, set per unit at onboarding (0016).
- OQ-11: [NON-BLOCKING] How is a leaver with no linked guardian paid (for example a student who withdrew after the only
  guardian link ended)? Default assumed: the operator links a guardian in people (0007) first; no payout without a
  guardian's PIN.

## Changes

- 2026-12-05: first draft from 0001/R7–R10 and ROADMAP EP-15.

- 5 December 2026: aligned with specs 0005, 0007, 0010, 0012 and 0015 (guardian approval, policy keys and request and decision events).

- 5 December 2026: closed real-world gaps from external-systems (shared savings eligibility and retention of original cash evidence).

- 5 December 2026: declared full data layouts (unit-qualified purpose, batch and debit-request keys).

- 6 December 2026: declared contracts requested by later specs (0021, 0027).

- 2026-12-07: ADR 0020 Leavers: consume the leaving events of 0007; freeze the account with cause `student_left`, cancel pending deductions, and pay the leaver out through a withdrawal (FR-031–FR-034, BR-010, AC-038–AC-041, ST-15.12).
- 2026-12-07: ADR 0020 Leavers: a frozen account allows a withdrawal only for a leaver's payout, matching 0001/BR-005 (FR-018, error `account-not-active`).
- 2026-12-07: ADR 0020 Approvals: treasurer authorization above the unit setting `finance.withdrawal_authorization_above`, declared in the 0010 registry (FR-029, FR-030, `authorizeWithdrawal`, AC-036, AC-037, ST-15.13, ST-15.14).
- 2026-12-07: shared `same-person-refused` from 0005; the local error row with a different title removed (BR-001).
- 2026-12-07: the 15-minute expiry job replaced by expiry on read plus a nightly step of 0002's `reconcile` job (FR-016, NFR-002, AC-018, AC-023).
- 2026-12-07: receipt numbers from 0010's `finance.receipt` series (FR-024, `receiptNumber`, `receipt_number`, AC-042).
- 2026-12-07: the desk latency AC replaced by an NFR-003 measurement in ST-15.11.
- 2026-12-07: the whole spec moves to Release v0.2.x; Integrates with line, Summary for approval, numbered open questions and the stories' Release column added; the permission table mirrors 0005.
- 2026-12-07: FR-015 lets the principal cancel a deduction, as the matrices grant (AC-017); an enrolment ended with `reason` `entered_in_error` is not a leaver (FR-031, consumed events, AC-038); `approveWithdrawal` and `declineWithdrawal` list their error codes; `createDeductions` returns a `DeductionBatch`; `finance.withdrawal_authorized` carries its own `WithdrawalAuthorizedV1` with `authorized_by` and `authorized_at`.
- 2026-12-07: the expiry step is named `finance.expire_debit_requests`, the one naming form of 0002's step table.

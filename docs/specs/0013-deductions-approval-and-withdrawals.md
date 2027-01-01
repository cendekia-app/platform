# 0013. Deductions, guardian approval and withdrawals

Status: Approved by Fariz, 2026-12-19
Owner: Fariz
Lane: 3
Release: v0.2.0
Epics: EP-15
Modules: finance (savings), engines/ledger, apps/frontend/web
Depends on: 0001 (accounts, receipts), 0005 (roles), 0006 (entitlement, flags), 0007 (people: guardians, PIN), 0009 (audit), 0010 (settings), 0011 (ledger engine), 0012 (custody accounts, posting date, task list)
Updated: 2026-12-05

## Objective

No rupiah leaves a student's savings without the guardian's own approval, for a purpose the principal approved, and
never past zero. A treasurer requests a deduction for one student or a whole class from a locked purpose list; the
guardian approves or declines it with their own PIN at the teller desk; a guardian withdraws cash the same way. Money
collected for a purpose leaves the safe only with the principal's approval. Success: at the Pilot, every deduction and
withdrawal posted has a guardian approval record, and no balance is negative (0001 goals; PRD "Guardian: approve
deductions").

## Evidence and assumptions

- Evidence: invented or inflated deductions are one of the foundation's fraud cases; the agreed controls are guardian
  approval, a locked purpose list and requester ≠ approver (0001 Design, "Fraud cases and controls"; 0001/R7–R10).
- Evidence: guardians have no login during the Pilot; they approve with a PIN at the teller desk, and app approval
  arrives with the mobile app in v0.4.0 (spec 0025; ROADMAP ST-15.3).
- Evidence: five wrong PINs lock approval for 30 minutes and a PIN reset is in person only (ROADMAP ST-15.3 C5).
- Evidence: a frozen account takes no deductions; a closed account takes nothing (ROADMAP ST-12.1 C6).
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
- Payout batches at year end: spec 0029 (v0.5.0).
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
- FR-015: When the requester or a treasurer cancels a pending deduction with a reason, the system shall set it to `cancelled`.
- FR-016: When a pending deduction or withdrawal passes its expiry, the system shall set it to `expired` within 15 minutes, and an approval submitted after the expiry shall be refused with `request-expired`.

Withdrawals

- FR-017: When a teller (from their own custody account) or a treasurer (from the safe) records a withdrawal request for a savings account with an amount, the system shall create it in `pending_approval`, expiring at the end of its posting date in Asia/Jakarta (was 0001/R10, ROADMAP ST-15.4). The request does not require a class-group placement on the posting day: the system verifies through people that the account's pupil is active in the unit today (Asia/Jakarta), records the posting-day class group when one exists, and otherwise records no class group (`class_group_id` NULL) without borrowing an earlier or later class. A pupil who is absent, inactive or outside the unit is refused with `422 student-not-registered`. Cash custody, permissions, maker exclusion, guardian link and PIN checks, and second-person approval still apply (CDK-20).
- FR-018: If the unit's `finance.withdrawals_enabled` is false or the amount exceeds `finance.withdrawal_max_amount`, or the account is `closed`, then the system shall refuse the request with `withdrawals-not-allowed`, `amount-above-withdrawal-limit` or `account-not-active`.
- FR-019: When a guardian approves a pending withdrawal at the desk with their PIN, the system shall apply FR-010 to FR-012 and post the withdrawal from the student's savings to the paying custody account; if the balance or the paying account's cash is short, it shall refuse with `insufficient-balance` or `insufficient-cash` (was 0001/R9, 0001/R10).
- FR-020: When a guardian declines, or the requester cancels, a pending withdrawal, the system shall apply FR-013 or FR-015.

Payments to purpose recipients

- FR-021: When a treasurer records a payment of money held for a purpose, with an amount, the paying account (safe or bank), a recipient and a reference, the system shall create it in `pending_approval`.
- FR-022: When the principal approves a pending purpose payment, the system shall post it from the purpose's payable account to the paying account and set it to `paid`; when the principal rejects it with a reason, the system shall set it to `rejected` and post nothing.
- FR-023: If a purpose payment exceeds the purpose's payable balance or the paying account's cash at approval, then the system shall refuse with `exceeds-payable` or `insufficient-cash`.

Receipts, tasks and cross-cutting

- FR-024: When a user with read access requests an `approved` deduction or withdrawal as `application/pdf`, the system shall return a receipt with the student, amount, purpose or "Penarikan", posting date, approval channel and desk staff member (was 0001/R3 extended to debits).
- FR-025: When a principal or treasurer opens the savings task list (0012), the system shall add the kinds `purpose_change_awaiting_approval` and `purpose_payment_awaiting_approval` for the principal and `deduction_awaiting_guardian` for the treasurer.
- FR-026: When any write of this spec commits, the system shall record an audit entry in the same transaction with actor, role, unit, action, target, source and old and new values; a failed PIN attempt shall be audited without the PIN.
- FR-027: If the unit's `finance` entitlement is off, then the system shall refuse every operation with `module-not-active`; if it has lapsed, then the system shall serve reads and refuse writes with `module-read-only`.
- FR-028: When a write is retried with the same `Idempotency-Key` and body, the system shall return the first response with `Idempotent-Replayed: true` and post nothing again.

## Business Rules

- BR-001: The person who proposes a purpose change never decides it; the person who records a purpose payment never approves it; the staff member who requested a deduction or withdrawal never operates the desk for its approval. Each is refused with `same-person-refused` (was 0001/R9, ROADMAP ST-15.4 C3).
- BR-002: No operation lets a staff member record a guardian's approval or decline without that guardian's credential (PIN in v0.2.0); photos of signed slips are not accepted (was 0001/R9).
- BR-003: In v0.2.0 every deduction needs guardian approval before the balance moves (was 0001/R7).
- BR-004: No savings balance, custody balance or purpose payable balance is ever negative (was 0001/R10).
- BR-005: A purpose is never deleted and its name never changes, so every past entry keeps its label (was 0001/R8).
- BR-006: A deduction or withdrawal moves from `pending_approval` exactly once, to `approved`, `declined`, `expired` or `cancelled`; the approval channel does not change the states or transitions.
- BR-007: A deduction is posted as student savings → the purpose's payable account; a withdrawal as student savings → the paying custody account; a purpose payment as payable account → the paying account. Every journal balances and is dated on the posting date of 0012/FR-018.
- BR-008: The PIN is never stored, logged, audited or echoed by finance.
- BR-009: Amounts are integer rupiah; a deduction or withdrawal line is at most Rp100.000.000.

## Quality Requirements

- NFR-001: A receipt PDF renders in at most 2 seconds at p95 (set by: conventions.md, "Files, documents and long work").
- NFR-002: Expired requests leave `pending_approval` within 15 minutes of their expiry (set by: this spec, so a guardian at the desk never sees an expired request as pending for longer than one job interval).
- NFR-003: Latency of a desk approval (PIN verification and posting) at p95: threshold: unset (Open Questions).
- NFR-004: The desk approval and request screens work at 360 CSS pixels wide (set by: ROADMAP case C12; width as in 0012/NFR-004).

## User Experience

- UX-001: The purpose picker is a list of active purposes only, most used first (0001 suggestions pattern); there is no free-text field.
- UX-002: The desk approval screen shows the student, purpose, amount and requester, and hands the device to the guardian for a 6-digit PIN field labelled "PIN wali" that masks digits; the staff member never sees the digits.
- UX-003: A wrong PIN shows "PIN salah. Sisa percobaan: {n}."; a lockout shows "PIN terkunci. Coba lagi pukul {jam}." and "Atur ulang PIN hanya di sekolah dengan petugas."
- UX-004: A class request shows, before submission, the number of students who will be charged, the total, and the skipped students with their reason.
- UX-005: When the request or approval fails on the network, the form keeps its values, shows "Belum terkirim. Coba lagi." and retries with the same `Idempotency-Key`; the PIN field is cleared and must be typed again.

## Contract

Paths are relative to `/api/v1/finance`. The shared schemas `Id`, `Date`, `Instant`, `Version`, `Rupiah`,
`PositiveRupiah`, `Text200`, `Reason` and the page shape are those of [spec 0012](0012-cash-custody-and-daily-close.md#schemas).
As in 0012, every state-changing POST on an existing resource takes `If-Match`. Idempotency keys of money operations
are kept for good.

### Operations (`finance`)

| Operation                    | Method and path                                      | Permission                        | Idempotency   | Success | Errors (codes)                                                                                                                                                                                         | Covers                        |
| ---------------------------- | ---------------------------------------------------- | --------------------------------- | ------------- | ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------- |
| `listDeductionPurposes`      | `GET /savings/purposes`                              | `finance.purpose.read`            | —             | 200     | —                                                                                                                                                                                                      | FR-005, UX-001                |
| `createDeductionPurpose`     | `POST /savings/purposes`                             | `finance.purpose.propose`         | key           | 201     | `purpose-name-taken`                                                                                                                                                                                   | FR-001, FR-004                |
| `requestPurposeDeactivation` | `POST /savings/purposes/{purposeId}/deactivate`      | `finance.purpose.propose`         | If-Match      | 200     | `purpose-change-pending`, `purpose-state-invalid`                                                                                                                                                      | FR-002                        |
| `requestPurposeReactivation` | `POST /savings/purposes/{purposeId}/reactivate`      | `finance.purpose.propose`         | If-Match      | 200     | `purpose-change-pending`, `purpose-state-invalid`, `purpose-name-taken`                                                                                                                                | FR-002, FR-004                |
| `approvePurposeChange`       | `POST /savings/purposes/{purposeId}/approve`         | `finance.purpose.approve`         | If-Match      | 200     | `no-pending-change`, `same-person-refused`                                                                                                                                                             | FR-003, BR-001                |
| `rejectPurposeChange`        | `POST /savings/purposes/{purposeId}/reject`          | `finance.purpose.approve`         | If-Match      | 200     | `no-pending-change`, `same-person-refused`                                                                                                                                                             | FR-003, BR-001                |
| `createDeductions`           | `POST /savings/deductions`                           | `finance.deduction.create`        | key           | 201     | `purpose-inactive`, `amount-above-purpose-limit`, `amount-above-deduction-limit`, `no-chargeable-students`                                                                                             | FR-006–FR-009                 |
| `listDeductions`             | `GET /savings/deductions`                            | `finance.deduction.read`          | —             | 200     | —                                                                                                                                                                                                      | FR-006, FR-007                |
| `getDeduction`               | `GET /savings/deductions/{deductionId}`              | `finance.deduction.read`          | —             | 200     | `not-approved` (PDF only)                                                                                                                                                                              | FR-024                        |
| `approveDeduction`           | `POST /savings/deductions/{deductionId}/approve`     | `finance.deduction.approve`       | key, If-Match | 200     | `pin-incorrect`, `pin-not-set`, `pin-locked`, `guardian-not-linked`, `insufficient-balance`, `account-not-active`, `purpose-inactive`, `request-expired`, `request-not-pending`, `same-person-refused` | FR-010–FR-012, FR-014, FR-016 |
| `declineDeduction`           | `POST /savings/deductions/{deductionId}/decline`     | `finance.deduction.approve`       | key, If-Match | 200     | `pin-incorrect`, `pin-not-set`, `pin-locked`, `guardian-not-linked`, `request-not-pending`                                                                                                             | FR-013                        |
| `cancelDeduction`            | `POST /savings/deductions/{deductionId}/cancel`      | `finance.deduction.cancel`        | If-Match      | 200     | `request-not-pending`                                                                                                                                                                                  | FR-015                        |
| `createWithdrawal`           | `POST /savings/withdrawals`                          | `finance.withdrawal.create`       | key           | 201     | `withdrawals-not-allowed`, `amount-above-withdrawal-limit`, `account-not-active`, `student-not-registered`, `student-status-unavailable`, `custody-account-not-yours`                                  | FR-017, FR-018                |
| `listWithdrawals`            | `GET /savings/withdrawals`                           | `finance.withdrawal.read`         | —             | 200     | —                                                                                                                                                                                                      | FR-017                        |
| `getWithdrawal`              | `GET /savings/withdrawals/{withdrawalId}`            | `finance.withdrawal.read`         | —             | 200     | `not-approved` (PDF only)                                                                                                                                                                              | FR-024                        |
| `approveWithdrawal`          | `POST /savings/withdrawals/{withdrawalId}/approve`   | `finance.withdrawal.approve`      | key, If-Match | 200     | as `approveDeduction` without `purpose-inactive`, plus `insufficient-cash`                                                                                                                             | FR-019                        |
| `declineWithdrawal`          | `POST /savings/withdrawals/{withdrawalId}/decline`   | `finance.withdrawal.approve`      | key, If-Match | 200     | as `declineDeduction`                                                                                                                                                                                  | FR-020                        |
| `cancelWithdrawal`           | `POST /savings/withdrawals/{withdrawalId}/cancel`    | `finance.withdrawal.cancel`       | If-Match      | 200     | `request-not-pending`                                                                                                                                                                                  | FR-020                        |
| `createPurposePayment`       | `POST /savings/purpose-payments`                     | `finance.purpose_payment.create`  | key           | 201     | `purpose-state-invalid`, `transfer-pair-not-allowed`                                                                                                                                                   | FR-021                        |
| `listPurposePayments`        | `GET /savings/purpose-payments`                      | `finance.purpose_payment.read`    | —             | 200     | —                                                                                                                                                                                                      | FR-021                        |
| `approvePurposePayment`      | `POST /savings/purpose-payments/{paymentId}/approve` | `finance.purpose_payment.approve` | key, If-Match | 200     | `exceeds-payable`, `insufficient-cash`, `request-not-pending`, `same-person-refused`                                                                                                                   | FR-022, FR-023                |
| `rejectPurposePayment`       | `POST /savings/purpose-payments/{paymentId}/reject`  | `finance.purpose_payment.approve` | If-Match      | 200     | `request-not-pending`, `same-person-refused`                                                                                                                                                           | FR-022                        |

`getDeduction` and `getWithdrawal` return JSON, or the receipt with `Accept: application/pdf` when `approved`.

| Permission                        | operator | treasurer  | teller            | homeroom_teacher | principal | foundation_board |
| --------------------------------- | -------- | ---------- | ----------------- | ---------------- | --------- | ---------------- |
| `finance.purpose.read`            | yes      | yes        | yes               | yes              | yes       | yes (read)       |
| `finance.purpose.propose`         | yes      | —          | —                 | —                | —         | —                |
| `finance.purpose.approve`         | —        | —          | —                 | —                | yes       | —                |
| `finance.deduction.create`        | —        | yes        | —                 | —                | —         | —                |
| `finance.deduction.read`          | —        | yes        | yes               | own class        | yes       | yes (read)       |
| `finance.deduction.approve`       | —        | yes        | yes               | —                | —         | —                |
| `finance.deduction.cancel`        | —        | yes        | —                 | —                | —         | —                |
| `finance.withdrawal.create`       | —        | yes (safe) | yes (own custody) | —                | —         | —                |
| `finance.withdrawal.read`         | —        | yes        | yes               | own class        | yes       | yes (read)       |
| `finance.withdrawal.approve`      | —        | yes        | yes               | —                | —         | —                |
| `finance.withdrawal.cancel`       | —        | yes        | own request       | —                | —         | —                |
| `finance.purpose_payment.create`  | —        | yes        | —                 | —                | —         | —                |
| `finance.purpose_payment.read`    | —        | yes        | —                 | —                | yes       | yes (read)       |
| `finance.purpose_payment.approve` | —        | —          | —                 | —                | yes       | —                |

`approve` permissions mean "operate the desk where the guardian approves"; the approval itself is the guardian's PIN.

Query parameters (all lists: `limit`, `cursor`):

- `listDeductionPurposes`: `status` (repeatable). Default limit 200. Order: `name`, then `id`.
- `listDeductions`: `status` (repeatable), `accountId`, `batchId`, `purposeId`, `classGroupId`. Order: `requestedAt`
  descending, then `id` descending.
- `listWithdrawals`: `status`, `accountId`. Same order.
- `listPurposePayments`: `status`, `purposeId`. Same order.

### Schemas

```yaml
components:
  schemas:
    DeductionPurpose:
      type: object
      required: [id, name, status, useCount, proposedBy, proposedAt, version]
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
        useCount:
          { type: integer, format: int32, minimum: 0, description: Approved deductions so far. }
        proposedByName: { $ref: "#/components/schemas/Text200" }
        proposedByYou:
          {
            type: boolean,
            description: The caller proposed it; absent when that could not be checked.,
          }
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
      enum: [pending_approval, approved, declined, expired, cancelled]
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
        cancelReason: { $ref: "#/components/schemas/Text200" }
        requestedBy: { $ref: "#/components/schemas/Id" }
        requestedAt: { $ref: "#/components/schemas/Instant" }
        expiresAt: { $ref: "#/components/schemas/Instant" }
        requestedByName: { $ref: "#/components/schemas/Text200" }
        requestedByYou:
          {
            type: boolean,
            description: The caller recorded it; absent when that could not be checked.,
          }
        receiptNumber: { type: string, maxLength: 100, description: Present when approved. }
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
        note: { $ref: "#/components/schemas/Text200" }
        cancelReason: { $ref: "#/components/schemas/Text200" }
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
        requestedByName: { $ref: "#/components/schemas/Text200" }
        requestedByYou:
          {
            type: boolean,
            description: The caller recorded it; absent when that could not be checked.,
          }
        version: { $ref: "#/components/schemas/Version" }
```

Pages: `DeductionPurposePage`, `DeductionPage`, `WithdrawalPage`, `PurposePaymentPage`, in the page shape of 0012.
Approve and decline requests take `DeskDecisionRequest`; reject and cancel take `RejectRequest` and `CancelRequest`;
`requestPurposeDeactivation`, `requestPurposeReactivation` and `approvePurposeChange` take no body. Every response
returns the resource in its new state.

### Errors

| Code                            | Status | Title (shown to users)                                      | When                                                                                                     |
| ------------------------------- | ------ | ----------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `purpose-name-taken`            | 422    | Nama keperluan sudah ada                                    | FR-004                                                                                                   |
| `purpose-change-pending`        | 409    | Masih ada perubahan yang menunggu persetujuan               | A purpose already has a pending action                                                                   |
| `purpose-state-invalid`         | 409    | Status keperluan tidak sesuai                               | Deactivate a non-active purpose, reactivate a non-deactivated one, or pay a rejected or proposed purpose |
| `no-pending-change`             | 409    | Tidak ada perubahan yang perlu disetujui                    | Approve or reject without a pending action                                                               |
| `same-person-refused`           | 422    | Orang yang sama tidak boleh menyetujui                      | BR-001 (shared with 0012)                                                                                |
| `purpose-inactive`              | 409    | Keperluan ini tidak aktif                                   | FR-008, FR-014                                                                                           |
| `amount-above-purpose-limit`    | 422    | Jumlah melebihi batas keperluan                             | FR-008                                                                                                   |
| `no-chargeable-students`        | 422    | Tidak ada siswa yang bisa dipotong                          | A class request where every student is skipped                                                           |
| `pin-incorrect`                 | 422    | PIN salah                                                   | FR-011; the problem carries `attemptsLeft` (integer)                                                     |
| `pin-not-set`                   | 422    | Wali belum membuat PIN                                      | FR-011                                                                                                   |
| `pin-locked`                    | 429    | PIN terkunci sementara                                      | FR-011; `Retry-After` in seconds and `lockedUntil` in the problem                                        |
| `guardian-not-linked`           | 422    | Wali ini tidak terdaftar untuk siswa tersebut               | FR-012                                                                                                   |
| `insufficient-balance`          | 422    | Saldo tidak cukup                                           | FR-014, FR-019 (shared with 0001 and 0012)                                                               |
| `insufficient-cash`             | 422    | Uang di kas tidak cukup                                     | FR-019, FR-023 (defined in 0012)                                                                         |
| `account-not-active`            | 409    | Rekening tabungan tidak aktif                               | Frozen account for a deduction; closed account for any debit                                             |
| `request-expired`               | 409    | Permintaan sudah kedaluwarsa                                | FR-016                                                                                                   |
| `request-not-pending`           | 409    | Permintaan ini sudah diproses                               | Any decision or cancel on a request not `pending_approval`                                               |
| `student-not-registered`        | 422    | Murid belum terdaftar di sekolah ini                        | Withdrawal request for a pupil absent, inactive or outside the unit today (FR-017)                       |
| `student-status-unavailable`    | 503    | Status murid belum bisa diperiksa. Coba lagi sebentar lagi. | People lookup unavailable (FR-017)                                                                       |
| `withdrawals-not-allowed`       | 422    | Penarikan tidak diizinkan di unit ini                       | FR-018                                                                                                   |
| `amount-above-deduction-limit`  | 422    | Jumlah melebihi batas potongan sekolah                      | FR-008                                                                                                   |
| `amount-above-withdrawal-limit` | 422    | Jumlah melebihi batas penarikan                             | FR-018                                                                                                   |
| `custody-account-not-yours`     | 403    | Kas ini bukan milik Anda                                    | A teller pays from a custody account other than their own                                                |
| `exceeds-payable`               | 422    | Jumlah melebihi dana keperluan yang terkumpul               | FR-023                                                                                                   |
| `not-approved`                  | 409    | Bukti tersedia setelah disetujui                            | Receipt PDF for a request not `approved`                                                                 |

`transfer-pair-not-allowed` (0012) is returned when a purpose payment names a staff custody account.

### Events

| Event                          | Published when                                    | Payload                 | Consumers                          |
| ------------------------------ | ------------------------------------------------- | ----------------------- | ---------------------------------- |
| `finance.purpose_proposed`     | A purpose change becomes pending (FR-001, FR-002) | `PurposeProposedV1`     | notify (0015): eligible principal  |
| `finance.deduction_requested`  | A deduction batch is created                      | `DeductionRequestedV1`  | notify (0015): eligible desk staff |
| `finance.deduction_approved`   | A deduction is approved and posted                | `DebitDecidedV1`        | notify (0015): the requester       |
| `finance.deduction_declined`   | A deduction is declined                           | `DebitDecidedV1`        | notify (0015): the requester       |
| `finance.deduction_expired`    | A deduction expires                               | `DebitDecidedV1`        | notify (0015): the requester       |
| `finance.withdrawal_requested` | A withdrawal request is recorded (FR-017)         | `WithdrawalRequestedV1` | notify (0015): eligible desk staff |
| `finance.withdrawal_paid`      | A withdrawal is approved and posted               | `DebitDecidedV1`        | notify (0015): the requester       |
| `finance.purpose_payment_paid` | A purpose payment is approved and posted          | `PurposePaymentPaidV1`  | notify (0015): the requester       |

The request event routes the approval. `finance.withdrawal_paid` records the posted withdrawal.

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
| setting (0010) | `Policy(ctx, key, on, &out)` for the keys below                                                                                                  | FR-009, FR-018                                         |
| document       | `RenderPDF(ctx, "finance/receipt", data)`                                                                                                        | FR-024                                                 |
| ledger (0011)  | `Post(ctx, tx, ledger.Journal)`, `Balance(ctx, AccountID, on)`                                                                                   | BR-007, BR-004                                         |
| finance (0012) | `PostingCalendar.PostingDate(ctx, tx)`, custody accounts, task list                                                                              | Posting date, paying accounts, FR-025                  |

Use the values and defaults from the [0010 policy registry](0010-settings-and-numbering.md#policy-registry-pilot).
Read `finance.deduction_expiry_days` into `int32`, `finance.withdrawals_enabled` into `bool` and the two amount
limits (`finance.deduction_max_amount` and `finance.withdrawal_max_amount`) into `setting.AmountLimit`.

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
- `debit_request` (SELECT, INSERT, UPDATE): `id uuid PK`; `unit_id`; `kind text CHECK (kind IN ('deduction','withdrawal'))`; `batch_id uuid` FK (deductions); `account_id uuid NOT NULL` FK to `savings_account`; `student_id uuid NOT NULL`; `class_group_id uuid` (the posting-day class group when one exists; NULL for a withdrawal whose pupil has no placement on that day); `purpose_id uuid` FK; `paid_from_account_id uuid` FK to `custody_account` (withdrawals); `amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 100000000)`; `status text NOT NULL CHECK (status IN ('pending_approval','approved','declined','expired','cancelled'))`; `requested_by uuid NOT NULL`; `requested_at timestamptz NOT NULL`; `expires_at timestamptz NOT NULL`; `decided_at timestamptz`; `posting_date date`; `journal_id uuid`; `cancel_reason text CHECK (length(cancel_reason) <= 200)`; `version int NOT NULL DEFAULT 1`; `CHECK ((kind = 'deduction') = (purpose_id IS NOT NULL AND batch_id IS NOT NULL))`; `CHECK ((kind = 'withdrawal') = (paid_from_account_id IS NOT NULL))`; `CHECK ((status = 'approved') = (journal_id IS NOT NULL))`.
- `debit_approval` (SELECT, INSERT): `id uuid PK`; `unit_id`; `request_id uuid NOT NULL` FK, `UNIQUE (unit_id, request_id)`; `channel text CHECK (channel IN ('teller_pin','guardian_app'))`; `decision text CHECK (decision IN ('approved','declined'))`; `guardian_id uuid NOT NULL`; `desk_staff_id uuid`; `decided_at timestamptz NOT NULL DEFAULT now()`; `CHECK ((channel = 'teller_pin') = (desk_staff_id IS NOT NULL))`.
- `pin_failure` (SELECT, INSERT): `id uuid PK`; `unit_id`; `request_id uuid NOT NULL` FK; `guardian_id uuid NOT NULL`; `desk_staff_id uuid NOT NULL`; `outcome text CHECK (outcome IN ('incorrect','locked','not_set'))`; `at timestamptz NOT NULL DEFAULT now()`. Written in its own transaction, so a refused approval still leaves the record.
- `purpose_payment` (SELECT, INSERT, UPDATE): `id uuid PK`; `unit_id`; `purpose_id uuid NOT NULL` FK; `amount bigint NOT NULL CHECK (amount > 0)`; `paid_from_account_id uuid NOT NULL` FK to `custody_account`; `recipient text NOT NULL CHECK (length(recipient) BETWEEN 3 AND 100)`; `reference text NOT NULL CHECK (length(reference) BETWEEN 1 AND 40)`; `status text CHECK (status IN ('pending_approval','paid','rejected'))`; `requested_by uuid NOT NULL`; `requested_at timestamptz NOT NULL`; `decided_by uuid`; `decided_at timestamptz`; `decision_reason text`; `posting_date date`; `journal_id uuid`; `version int NOT NULL DEFAULT 1`.

Indexes: `debit_request (unit_id, status, expires_at) WHERE status = 'pending_approval'` (expiry job);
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
    [*] --> pending_approval: createDeductions or createWithdrawal
    pending_approval --> approved: guardian approves (any channel), checks pass, journal posted
    pending_approval --> declined: guardian declines (any channel)
    pending_approval --> cancelled: requester or treasurer cancels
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
- A withdrawal expires at 00:00 Asia/Jakarta on the day after the posting date determined at creation.
- A request with `class_group_id` NULL is not listed, opened or printed for a homeroom teacher's own-class relation.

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

`finance.expire_debit_requests`: every 15 minutes, all day, Asia/Jakarta. For each unit, sets pending requests past
`expires_at` to `expired` in batches of 500, writes an audit entry with the system as actor and publishes
`finance.deduction_expired` for deductions. Idempotent: it selects only `pending_approval` rows.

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
it, then the response is `409 request-not-pending`.

### AC-018: C5 concurrency: expiry

Covers: FR-016, FR-009, NFR-002
Given a deduction created 14 days ago at 08:00, when the expiry job runs within 15 minutes after its expiry, then it is
`expired` and `finance.deduction_expired` is in the outbox; when an approval arrives after `expiresAt` and before the
job, then the response is `409 request-expired`.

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
teller cancels it, then it is `cancelled`; given one still pending at 23:59:59 WIB, then by 00:15 it is `expired`.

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
Given one pending purpose change, one pending purpose payment and three pending deductions, when the principal opens
the task list, then it contains the two approval tasks; when the treasurer opens it, then it contains three
`deduction_awaiting_guardian` tasks.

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

### AC-035: C1 happy path: desk latency is measured

Covers: NFR-003
Given the staging load profile of spec 0002, when 200 desk approvals run, then their p95 latency is recorded in the
release notes for the threshold decision.

## Stories

| Story    | Title                                                                                        | Delivers                                       | Depends on            | Size |
| -------- | -------------------------------------------------------------------------------------------- | ---------------------------------------------- | --------------------- | ---- |
| ST-15.0  | Contract: purposes, deductions, withdrawals, purpose payments (501 stubs, generated clients) | Contract                                       | 0012 ST-14.0          | M    |
| ST-15.1  | Backend: locked purpose list with maker-checker                                              | AC-001–AC-005                                  | ST-15.0               | M    |
| ST-15.2  | Backend: deduction requests per student and per class, expiry job                            | AC-006–AC-008, AC-017, AC-018                  | ST-15.1               | M    |
| ST-15.3  | Backend: guardian approval and decline with a PIN at the desk                                | AC-009–AC-016, AC-019, AC-029, AC-031, AC-032  | ST-15.2, 0007 PIN     | L    |
| ST-15.4  | Backend: withdrawals                                                                         | AC-020–AC-023                                  | ST-15.3, 0012 ST-14.6 | M    |
| ST-15.5  | Backend: purpose payments with principal approval                                            | AC-024–AC-026                                  | ST-15.1, 0012 ST-14.6 | M    |
| ST-15.6  | Backend: receipts, task kinds, entitlement                                                   | AC-027, AC-028, AC-030                         | ST-15.3, 0012 ST-14.4 | S    |
| ST-15.7  | Web: purpose list, proposals and principal decisions                                         | AC-002, AC-005, UX-001                         | ST-15.0               | M    |
| ST-15.8  | Web: deduction request screens (student and class)                                           | AC-006, AC-008, UX-004                         | ST-15.0               | M    |
| ST-15.9  | Web: desk approval for deductions and withdrawals                                            | AC-010, AC-033, AC-034, UX-002, UX-003, UX-005 | ST-15.0               | L    |
| ST-15.10 | Web: purpose payments and receipts                                                           | AC-024, AC-027                                 | ST-15.0               | S    |
| ST-15.11 | Ops: desk latency measurement on staging                                                     | AC-035                                         | ST-15.3               | S    |

## Rollout

- Flags: `finance.deduction` (purposes, deductions, purpose payments) and `finance.withdrawal`.
- Entitlement `finance`. The 0010 registry values consumed here are confirmed per unit
  at onboarding (spec 0016); guardians set their PIN in person before the flag turns on for their unit (0007).
- Development → staging (synthetic guardians and PINs) → the first Pilot unit, then the others after a clean week.
- Roll back: turn the flags off; pending requests stay and expire through the job; approved ones are history.

## Open Questions

- [NON-BLOCKING] Should desk staff ≠ requester (BR-001) hold in a unit where one person is both treasurer and teller?
  Default assumed: yes; the principal can operate the desk only if spec 0005 grants it, which it does not by default.
- [NON-BLOCKING] Expiry of a pending deduction at the Pilot. Default assumed: 14 days.
- [NON-BLOCKING] Withdrawal rules at the Pilot (allowed at all, maximum per withdrawal, minimum balance to keep).
  Default assumed: allowed, no maximum, no minimum.
- [NON-BLOCKING] May a homeroom teacher request a deduction for their own class? Default assumed: no; only the
  treasurer requests in v0.2.0 (ROADMAP ST-15.2).
- [NON-BLOCKING] Is a guardian told of a pending request by email where an address exists (0015), or only at the desk?
  Default assumed: email where an address exists, desk otherwise.
- [NON-BLOCKING] Desk approval latency target (NFR-003). Default assumed: measured on staging (AC-035), set before
  v0.3.0.

- [NON-BLOCKING] Confirm which receipt purposes require a documented stamp duty treatment. Fee and committee levy policy belongs to EP-26 (v0.3.0) and EP-71 (v1.0.0).

- [NON-BLOCKING] Release v0.3.0, for 0021. The exit obligation evidence contracts are built with spec 0021.
- [NON-BLOCKING] Release v0.4.0, for 0027. The deduction approval task source contracts are built with spec 0027.

## Changes

- 2026-12-05: first draft from 0001/R7–R10 and ROADMAP EP-15.

- 5 December 2026: aligned with specs 0005, 0007, 0010, 0012 and 0015 (guardian approval, policy keys and request and decision events).

- 5 December 2026: closed real-world gaps from external-systems (shared savings eligibility and retention of original cash evidence).

- 5 December 2026: declared full data layouts (unit-qualified purpose, batch and debit-request keys).

- 6 December 2026: declared contracts requested by later specs (0021, 0027).

- 23 December 2026 (revised under Fariz's delegation, awaiting his review): deductions, purposes and purpose payments
  name who asked and say whether it was the caller, so a screen can explain BR-001 before the person tries; deductions
  carry their receipt number and purposes their use count (UX-001). Reads that name a student are recorded (0009
  FR-010). No rule about who may do what changed.

# 0051. Subscription invoices

Status: Adopted for build under Fariz's delegation, 24 December 2026; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.3.0
Epics: EP-25
Modules: billing, entitlement, people, org, access, apps/frontend/web, apps/frontend/admin
Depends on: 0006 (agreements), 0007 (student status), 0009 (audit), 0032 (plans)
Updated: 2026-12-24

## Objective

Cendekia bills a foundation for the months its schools used, and the school can check every rupiah. This is the first part
of [0018](0018-billing-and-metering.md): meter, invoice, payment by bank transfer. The rest of 0018 stays a draft.

## Evidence and assumptions

- The [PRD](../../PRD.md) prices active students per month, invoices each semester and sets a floor per unit and month.
  A plan (0032) already holds the rate, the term multiplier, the floor and the onboarding fee.
- `people` keeps every status change of a student with its effective day. The number of active students on a past day can
  therefore be worked out at any time, so no daily counting job is needed, and a late correction is counted right.
- An agreement (0006) holds the period of every module per unit. A unit is billed on the days it may use at least one module
  besides the core data, which the PRD gives free with any module.

## Non-Goals

- Tax lines and tax invoices, virtual accounts, credit notes, advance payment, reminders, and turning a school read-only
  for an unpaid invoice. 0018 describes them; they wait for the open questions below or for a school that needs them.
- Anything about the money of a school. Cendekia's invoices never touch a school's ledger.

## Requirements

- FR-001: When console staff choose an agreement and a range of whole months, billing shall show per unit and month the
  student days, the days covered, the average number of students, the rate and the amount, before anything is saved.
- FR-002: When console staff issue the invoice, billing shall store its lines, total, due day and the names of the
  foundation and units as they are, and give it the next number of the year. An issued invoice never changes.
- FR-003: Billing shall refuse a month that has not ended, lies outside the agreement or is already on an invoice of the
  agreement, and an invoice without an amount. If the onboarding fee was billed after the preview, FR-004 applies.
- FR-004: If the amount differs from the amount the person saw in the preview, then billing shall refuse to issue.
- FR-005: When a transfer has arrived, console staff shall record its amount, day and bank reference. Several transfers may
  pay one invoice. Billing shall refuse more than what is still due.
- FR-006: When a payment was recorded by mistake, console staff shall reverse it with a reason. Both rows stay.
- FR-007: When an invoice is wrong and has no payment, console staff may cancel it with a reason. Its months can then be
  billed again. The number is not used again. A pupil status corrected after the issue changes nothing by itself: staff
  reverse the payment, cancel and issue again.
- FR-008: The principal, treasurer and foundation board shall see the invoices of their foundation with the lines and
  payments, but only when they may read every unit on the invoice.
- FR-009: Every issue, cancellation, payment and reversal shall be recorded in the audit trail.
- FR-010: While `billing.subscription_invoices` is off for a unit, billing shall refuse to issue an invoice with that unit.

## Business Rules

- BR-001: Usage of a unit in a month = student days × rate × multiplier ÷ days in the month, rounded once to whole rupiah,
  half up.
- BR-002: The floor of a unit in a month = floor × days covered ÷ days in the month, rounded the same way. If usage is lower,
  a second line `Biaya minimum` adds the difference.
- BR-003: The onboarding fee of a plan is one line on the first invoice of the agreement that is not cancelled.
- BR-004: State: `cancelled`, else `paid` when nothing is due, else `overdue` after the due day, else `partial` or `open`.
- BR-005: A payment day is not in the future. The due day is at most 90 days after the day of issue.

## Quality Requirements

- NFR-001: All amounts are whole rupiah in integers; a result above 2^53 − 1 is refused.
- NFR-002: An invoice holds counts only, never a student's name or ID.
- NFR-003: Two people who issue, pay or cancel at the same moment never bill a month twice or take more than is due.

### User Experience

- UX-001: The console page `Tagihan langganan` lists invoices by state and has `Buat tagihan`: agreement, months, preview, due
  day, issue. The invoice page records and reverses payments.
- UX-002: The school's page `Tagihan Cendekia` shows what is due first, then the list; an invoice opens with its
  calculation per unit and prints on A4.

## Contract

| Operation                | Method and path                                                 | Permission                            | Problems                                                          |
| ------------------------ | --------------------------------------------------------------- | ------------------------------------- | ----------------------------------------------------------------- |
| `listInvoices`           | GET /invoices                                                   | `billing.subscription_invoice.read`   |                                                                   |
| `getInvoice`             | GET /invoices/{invoiceId}                                       | `billing.subscription_invoice.read`   | `not-found`                                                       |
| `listFoundationInvoices` | GET /foundation/invoices                                        | `billing.subscription_invoice.read`   |                                                                   |
| `getFoundationInvoice`   | GET /foundation/invoices/{invoiceId}                            | `billing.subscription_invoice.read`   | `not-found`                                                       |
| `listConsoleInvoices`    | GET /console/invoices                                           | `billing.subscription_invoice.read`   |                                                                   |
| `getConsoleInvoice`      | GET /console/invoices/{invoiceId}                               | `billing.subscription_invoice.read`   | `not-found`                                                       |
| `previewInvoice`         | GET /console/agreements/{agreementId}/invoice-preview           | `billing.subscription_close.read`     | `month-open`, `month-outside-agreement`, `month-billed`           |
| `issueInvoice`           | POST /console/invoices                                          | `billing.subscription_close.create`   | the same, `usage-changed`, `nothing-to-bill`, `invoices-off`      |
| `cancelInvoice`          | POST /console/invoices/{invoiceId}/cancel                       | `billing.subscription_invoice.cancel` | `invoice-paid`, `invoice-cancelled`                               |
| `recordInvoicePayment`   | POST /console/invoices/{invoiceId}/payments                     | `billing.subscription_receipt.create` | `payment-exceeds-due`, `invoice-cancelled`, `bank-reference-used` |
| `reverseInvoicePayment`  | POST /console/invoices/{invoiceId}/payments/{paymentId}/reverse | `billing.subscription_receipt.create` | `payment-reversed`                                                |

## Data

`billing.invoice`, `invoice_line`, `invoice_month` (one row per agreement and month, removed when the invoice is
cancelled), `invoice_payment` (append-only, a reversal is a negative row) and `invoice_counter`. Schools read the first,
second and fourth; only the console login writes.

## Threat model

| Threat                                          | Answer                                                                            |
| ----------------------------------------------- | --------------------------------------------------------------------------------- |
| A school sees what another school pays          | A row policy on the units of the invoice, tested with two units of one foundation |
| A month is billed twice                         | A unique row per agreement and month, written in the same transaction             |
| A payment is recorded twice by a repeated click | An idempotency key per request, and one use of a bank reference per invoice       |
| Counts reveal a person                          | Only totals per unit and month leave `people`                                     |

## Acceptance Criteria

- AC-001 (FR-001, BR-001, BR-002): 100 students for 15 of 30 days at Rp2.500 give Rp125.000, and a floor of Rp150.000 gives
  Rp75.000 for those days, so no floor line.
- AC-002 (FR-001): a student who left on the 11th counts for 10 days; a reinstated student counts again from that day.
- AC-003 (FR-002, FR-003, NFR-003): of two people who issue the same month at once, one succeeds and one gets `month-billed`.
- AC-004 (FR-004): a change in the total between preview and issue gives `usage-changed` and no invoice.
- AC-005 (FR-005, FR-006, BR-004): two part payments make an invoice paid, one rupiah more is refused, and a reversal makes it
  partial again.
- AC-006 (FR-007): a cancelled invoice frees its months, and an invoice with a payment is not cancelled.
- AC-007 (FR-008): the treasurer of one of two billed units sees no invoice; the board sees it.
- AC-008 (UX-001, UX-002): console staff issue an invoice and record a payment, and the principal reads it, at 360 and
  1280 px on the real API.

## Rollout

`billing.subscription_invoices` is off. It stays off until Fariz answers the first two questions.

## Open Questions

- [BLOCKING] Does Cendekia charge PPN, and from which day? Without an answer an invoice says nothing about tax, so no real
  invoice may leave. A tax adviser decides (0018).
- [BLOCKING] Are invoices sent after the months were used, as built, or in advance?
- [NON-BLOCKING] Should a second person confirm a payment? Assumed: no, as with credit top-ups, because every payment is
  audited and can be reversed.

## Changes

- 2026-12-24: First version, taken from 0018 with these changes: students are counted from the status history instead of by
  a daily job; one person records a payment; a wrong invoice is cancelled as long as it has no payment.
- 2026-12-25: The onboarding fee is checked again under the lock, so two invoices issued together never both carry it.
- 2026-12-25: The board reads invoices through its foundation (`/foundation/invoices`), because a request for one school
  never shows an invoice for several schools. A cancelled invoice gives the onboarding fee back also to an invoice that is
  being issued at that moment.

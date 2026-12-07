# 0018. Billing and metering

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.3.0
Epics: EP-25
Modules: billing, entitlement, people, org, access, auth, document, audit, notify, apps/backend/adapters, apps/frontend/web, apps/frontend/admin
Depends on: 0003 (identity), 0004 (organisation and files), 0005 (access), 0006 (entitlement; quota and metering, v0.3.0), 0007 (student status), 0009 (audit), 0010 (numbering pattern), 0015 (notices), 0016 (usage report reference), 0020 (provider adapter)
Integrates with: 0017 (consumes the paid handoff this spec defines), 0021 (exit-export dataset)
Updated: 2026-12-07

## Summary for approval

- **Decides:** Cendekia invoices a foundation or single school for its signed subscription from daily counts of
  active students per unit and module, never from pupil records. Every rupiah traces from student-days to the signed
  rate, tax decision, invoice, settlement and any credit in Cendekia's own receivables book. Receipts, adjustments,
  holds and agreements each need a second Cendekia reviewer (same-person refusal of 0005). Dunning moves an unpaid
  account to grace, then read-only, then lapse through 0006.
- **Leaves out:** school money and pupil fees (0019, 0020); tax filing and accounting production; multi-currency.
- **Assumed defaults a reviewer may strike:** grace D+1–D+7, read-only D+8–D+14, lapse D+15; number formats from
  0010; prepaid extras at an approved dated tariff.
- **Risks:** tax treatment not yet approved (BLOCKING, fiscal gate refuses issue meanwhile); provider choice shared
  with 0020; metering from incomplete counts (enters review, never rounded to zero).
- **Release split:** every story is v0.3.0.

## Objective

A foundation or single school receives a Cendekia invoice for its authorised subscription, with monthly unit and module usage it can reconcile without disclosing pupil records. Cendekia finance can prove every rupiah from active student-days to the signed rate, the tax decision, amount due, settlement and any credit, while the education units retain their own separate books. The first monthly close is accepted when all issued invoices reconcile to the Cendekia commercial subledger and all paid or read-only decisions trace to verified evidence and one effective entitlement change.

## Evidence and assumptions

- The [PRD pricing section](../../PRD.md#what-roughly-what-does-this-look-like-in-the-product) prices active students per module per month. Pilot pricing is Rp2.500 per student per month. Commercial offers use two years ×0.9, one year ×1.0, or one semester ×1.3 plus Rp1.500.000 onboarding credited on upgrade. There is no monthly plan. The monthly unit floor is Rp150.000. The signed contract determines billable boundaries and due dates. [EP-25](../ROADMAP.md#v030-commercial-launch--next) names semester invoices and prepaid credits.
- Published commercial discounts are 10% for 3–5 modules and 15% for 6–11, and 10% for 501–1.500 students and 20% above that. Rate-card proposals need Fariz’s acceptance before activation. Preserve the signed Pilot Term 1 amount Rp6.000.000 and its evidenced collection status. [PRD pricing](../../PRD.md)
- A _yayasan_ (foundation) may contract for several units, including a _sekolah_ (school) and _madrasah_ (Islamic school). The subscription debtor is the named legal entity. Unit and module usage remains itemised. July–June academic years and two semesters inform contractual semester dates; July rollover never resets banking, arrears or tax periods. Dapodik and EMIS identifiers remain in org/people workflows and are excluded from usage evidence. [Unit and calendar practice](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- PPN on Cendekia's SaaS depends on the actual seller, taxable status, legal character of the supply, applicable place, buyer/collector, tax point, exemptions and evidence. A buyer's foundation status alone does not determine PPN treatment, and a school service exemption cannot be inferred for its SaaS supplier. PMK 131/2024 describes a 12% rate and an 11/12 alternate base for relevant non-luxury transactions. That can yield an effective 11% for an eligible ordinary taxable supply, subject to other rules and a tax adviser's sign-off. No rate is hard-coded or assumed for an unsupported case. [PMK 131/2024](https://jdih.kemenkeu.go.id/dok/pmk-131-tahun-2024/summary) · [External tax and retention](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- An authorised finance operator records an official _faktur pajak_ (tax invoice) or approved adjustment from Coretax/e-Faktur using the applicable channel, tax timing and official identifiers. A Cendekia commercial invoice and settlement acknowledgement have separate purposes and numbering. For public procurement, produce approved invoice/procurement fields only and keep BOSP/SIPLah eligibility and official submission with the school. [Coretax guidance](https://www.pajak.go.id/id/coretaxpedia/cara-membuat-faktur) · [Coretax advance and final invoices](https://pajak.go.id/id/artikel/cara-membuat-faktur-pajak-uang-muka-dan-pelunasan-di-coretax-djp) · [ARKAS/SIPLah context](../architecture/external-systems.md#siplah)
- Here Cendekia is the merchant for its **own** earned subscription receipts. Its VA and corporate bank account therefore use the provider adapter contract but never the school's binding, payout balance, ARKAS funds or Savings ledger. [Bank rails and merchant context](../architecture/external-systems.md#banks-virtual-accounts-qris-and-gateways)

## Non-Goals

- Pupil fees, school receivables, guardian receipts, school payment gateways or money held for students (0019, 0020). Cendekia does not take or settle school money.
- Production accounting, filing, PPN advice, statutory chart of accounts, direct fiscal submission, and executing refunds from Cendekia bank accounts. Billing is Cendekia's AR subledger, with immutable evidence and authorised accounting handoff.
- Automatic PPh withholding determination, multi-currency billing, third-party collector remittance inference, and treating an estimated withholding amount as payment. Retain differences for tax/finance review.
- SIPLah seller eligibility and ARKAS submission (v0.7.0). Extras draw from a distinct prepaid at-cost balance; delivery of the extra belongs to its owning module.
- Creating a trial or redoing identity and authority review (0017), or changing failure/acceptance measurement in 0016.

## Requirements

### Agreements and meter

- FR-001: When Cendekia finance prepares a billable agreement or 0017 requests an approved quote, the system shall bind legal debtor, authorised unit set, effective term and invoice dates, activation start and stop, immutable rate revision, allowed modules, signed approval evidence, credit terms and tax profile. A different authorised approver shall approve the commercial contract. No estimate, publication proposal or unsigned Pilot rate shall create financial or entitlement effects.
- FR-002: When the authenticated 0017 handoff arrives, the system shall reuse its immutable conversion ID with the exact foundation, approved unit set, quote and version. It shall create one commercial offer and, after the 0018 approval and initial cleared funding condition, set a prospective effective paid agreement and activate only eligible entitlements in 0006. It shall report effective paid state to 0017 and keep trial expiry unchanged until the handoff completes.
- FR-003: When the billing day ends in Asia/Jakarta, the system shall record one versioned aggregate of active students per unit and day from the scoped 0007 count, plus the historical entitlement coverage, agreement rate key, cap and completeness evidence. It shall not use `StudentCap` as measured enrollment. If counts or coverage cannot be proved, then the system shall keep the day incomplete and prevent affected issuance.
- FR-004: When estimating or calculating a closed subscription month, the system shall charge only eligible active student-days for each module and unit, prorated by calendar days in that month. It shall separate trial, fully lapsed, read-only and outside-contract days and use the contract's signed effective rate/term/discount rules. It shall expose the calculation and frozen input revisions without sending student identifiers. [PRD pricing](../../PRD.md)

### Invoices, tax and credits

- FR-005: When an approved signed invoice boundary is reached, the system shall issue one immutable commercial invoice for its foundation, with contracted unit/module slices, term, signed period, taxes, due date and billing contact reference. Freeze monthly metering as evidence for those signed periods. A month-only subscription is invalid. Each eligible service slice shall be charged once.
- FR-006: If the legal debtor, approved effective PPN profile, required tax point/evidence, currency, invoice floor or mandatory purchase references are unresolved, then the system shall hold issuance for review. When a taxable invoice or credit is issued, the system shall snapshot tax classification, base, rate, tax point and rounding and require the prescribed official Coretax/e-Faktur linkage. [Tax and public procurement context](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- FR-007: When authorised finance records official tax evidence, the system shall verify it belongs to the commercial invoice or credit, correct legal recipient and period, and append the issued, replacement or cancellation reference. It shall never generate an official fiscal identifier or claim tax remittance from bank evidence alone. If the approval or authorised file is unavailable, then the fiscal status remains pending or in review. [Coretax](../architecture/external-systems.md#coretax-djp)
- FR-008: When finance proposes an adjustment to an issued invoice, the system shall require an original invoice/line, reason and exact evidence. It shall calculate allowable credit and tax from the approved rule and original terms. A different reviewer shall approve a numbered credit note. It shall reduce open receivable first and create separately traceable customer credit for any remainder, with the official tax adjustment workflow where required.
- FR-009: When approved prepaid or customer credit is applied to an invoice of the same liable entity, the system shall post the documented liability release against receivable under lock. It shall refuse over-application, another foundation, unverified funds or a change of tax treatment without approval. Store all original receipts and adjustments rather than editing invoice totals.

### Receipts, dunning and access

- FR-010: When an authorised client requests a VA, the system shall create or reuse a fixed IDR instruction based on the current eligible amount due through the 0020 adapter shape with Cendekia's separate merchant binding. If provider issuance times out, then the system shall recover the same intent by its stable key and show pending rather than producing another VA. [Provider and bank rails](../architecture/external-systems.md#banks-virtual-accounts-qris-and-gateways)
- FR-011: When Cendekia finance verifies a transfer in its corporate bank account or receives a provider-confirmed VA capture, the system shall record the canonical credit once. It shall apply eligible whole rupiah to the intended commercial invoice, record partial payments and hold excess or unknown credit as unapplied customer funds or pending attribution. A screenshot, redirect, callback alone or ambiguous statement reference shall not mark an invoice paid.
- FR-012: When the VA provider sends a callback or settles captured funds, the system shall verify signature and replay rules with the independent corporate binding, resolve provider-confirmed evidence, and reconcile gross, processor expense and realised bank net in Cendekia's book. If insufficient provider or bank proof, then it shall keep a review exception without creating a second corporate receipt. 0020's school records and routes receive none of this money.
- FR-013: When the due, grace or read-only deadline of an undisputed collectible invoice passes, the system shall send bounded reminders, retain the approved grace period, make affected paid features read-only, and request effective lapse through 0006. Lapse shall preserve required history/export and billing access. A verified resolution may restore access only inside effective contract dates and existing activation gates. When an independently approved hold is recorded or released, the system shall preserve the evidence and recompute only the affected collectible obligation. Disputed, tax-held or unsettled ambiguous amounts shall not suspend a feature by themselves.
- FR-014: When permitted finance staff review a foundation, the system shall show rate and agreement revisions, meter completeness, invoices, receivables, evidence and collection stage, with a same-foundation/month 0016 report reference only if it exists and the caller can read it. An authorised client shall see its complete approved commercial scope, not other entities or operator-only evidence.
- FR-015: When a financial, billing access or permission-changing action commits, the system shall audit scoped actor, source, decision and safe changes, and append the relevant journals and event exactly once. When a dependency fails before commit, it shall preserve the last durable state and report retry or review without creating an official invoice, paid allocation or entitlement outcome.
- FR-016: If the billing rollout is off, then the system shall refuse new issue, agreement activation and collection instructions. It shall keep authorised commercial reads, signed intake and accounting of pre-existing verified funds available under the approved drain policy. If a school feature is inactive or lapsed, then billing access shall never reactivate the feature except through 0006's valid conditions.

### Onboarding charge and extras

- FR-017: When an eligible semester agreement starts or upgrades, the system shall post the one-time onboarding charge or linked credit under an exclusive source claim, using the pricing and tax treatment above.
- FR-018: When an extra is purchased or consumed, the system shall fund or debit the same debtor's dedicated prepaid balance at cost, using verified funding and idempotent supplier references.

### User experience

- UX-001: An authorised client sees `Tagihan Cendekia`, `Pemakaian per satuan pendidikan`, quantity in `murid aktif`, whole rupiah, the service dates, due date, fiscal status, and `Lihat cara bayar`. A missing meter, provider result or tax document says what is still pending without exposing internal details.
- UX-002: Staff see `Tutup periode`, `Periksa pembayaran`, `Saldo belum dialokasikan`, `Ajukan nota kredit` and `Pemeriksaan pajak`. Show gross, verified receipt, unapplied, fees, outstanding and explicit scope dates. Paid, partial, overdue, read-only and lapse are separate status labels.
- UX-003: Key views work at 360 CSS pixels, 200% zoom, by keyboard and screen reader. A dropped response says `Belum ada konfirmasi. Periksa lagi.` and retains the submission key. Status labels use text even when colour is available.

## Business Rules

- BR-001: One legal debtor owns an agreement, price version and invoice. A unit or module may be billed only by one effective agreement on any covered day. Pricing, due windows and tax profiles are versioned and fixed on issue. No rate or term changes retroactively.
- BR-002: Count one eligible active student record per unit/day under 0007, requiring an active enrolled identity. One unit snapshot never counts the same record twice. A documented simultaneous enrolment in two authorised units may count once in each when the signed unit-based contract permits. Never infer foundation-wide identity using NISN or NIK. Flag ambiguous transfer overlap for review instead of silently multiplying charges.
- BR-003: Integer rupiah, checked integral intermediate amounts and deterministic rounding apply everywhere. Never substitute tax law, the student's cap or a proposed rate for a missing signed input. A committed currency balance and receivable cannot go below zero.
- BR-004: Billing data lives in the Cendekia-owned `billing` schema, with platform/console accounting scope. Tenant finance schemas and the 0011 tenant ledger contain no Cendekia receivable, cash, tax or provider expense. Settled school merchant money never enters this book.
- BR-005: A canonical verified payment or settlement cannot be recognised twice. Credit, payment, adjustment and receipt evidence is append-only and shares scoped idempotency. An unapplied liability may be restricted to its known corporate payer until independent proof resolves it. Correct mistakes with new counter-postings referencing the original.
- BR-006: A Cendekia finance maker may not approve their own contract, manual receipt, settlement match or credit. Client viewers must be authorised for the complete commercial scope of an invoice. An indivisible foundation invoice is never exposed merely because the viewer can read one unit.
- BR-007: Billing school dates use Asia/Jakarta. Financial evidence preserves UTC provider instants, bank dates, issue dates, service windows and tax points independently. Dunning cannot change approved fee rates, write off due money or expand scope.
- BR-008: Financial projections, approved quotes and report cutoffs include only scoped aggregate counts. Never include pupil names, national IDs, guardian contacts or school merchant credentials in a billing event, invoice or export.

## Quality Requirements

- NFR-001: On staging with 50 foundations, 250 units and 12 module categories, the daily meter and one closed contract-period issue run shall each complete within 10 minutes after inputs are available at p95. Scoped first-page reads shall complete within 750 ms p95. Draft targets set by this spec.
- NFR-002: Across 1,000 synthetic retries, concurrent closes, payment races and credit attempts, there shall be zero overlapping charges, duplicate cash, negative recorded due or cross-foundation disclosures. Draft target set by this spec.
- NFR-003: Console and client critical paths shall meet WCAG 2.2 AA at 360 CSS pixels and 200% zoom (roadmap target). Invoice PDF renders under 2 seconds p95 for up to 250 aggregated lines; larger invoices use an async artifact.

## Contract

### Operations (`billing`)

| Operation                         | Method and path                                                             | Permission                                                                                                    | Idempotency               | Success                               | Errors (codes)                                                                                                           | Covers                         |
| --------------------------------- | --------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- | ------------------------- | ------------------------------------- | ------------------------------------------------------------------------------------------------------------------------ | ------------------------------ |
| `listSubscriptionInvoices`        | `GET /foundation/subscription-invoices`                                     | `billing.subscription_invoice.read` (complete commercial scope)                                               | —                         | 200 SubscriptionInvoicePage           | `billing-audit-unavailable`                                                                                              | FR-014                         |
| `getSubscriptionInvoice`          | `GET /foundation/subscription-invoices/{subscriptionInvoiceId}`             | `billing.subscription_invoice.read` (complete commercial scope)                                               | —                         | 200 SubscriptionInvoice or PDF        | `billing-audit-unavailable`, `billing-document-pending`                                                                  | FR-005, FR-007, FR-014         |
| `getSubscriptionTaxDocument`      | `GET /foundation/subscription-tax-documents/{subscriptionTaxDocumentId}`    | `billing.subscription_tax.read` (complete commercial scope, tax recipient)                                    | —                         | 200 SubscriptionTaxDocumentAccess     | `billing-audit-unavailable`, `billing-document-pending`                                                                  | FR-007, FR-014                 |
| `listSubscriptionUsage`           | `GET /foundation/subscription-usage`                                        | `billing.subscription_usage.read` (complete commercial scope)                                                 | —                         | 200 SubscriptionUsagePage             | `billing-audit-unavailable`                                                                                              | FR-003, FR-004, FR-014         |
| `getSubscriptionCollectionStatus` | `GET /foundation/subscription-collection-status`                            | `billing.subscription_status.read` (complete commercial scope)                                                | —                         | 200 SubscriptionCollectionStatus      | `billing-audit-unavailable`                                                                                              | FR-013, FR-014, FR-016         |
| `createSubscriptionVA`            | `POST /subscription-payment-instructions`                                   | `billing.subscription_payment_instruction.create` (designated billing unit and complete commercial authority) | key forever               | 202 SubscriptionVA                    | `billing-payment-ineligible`, `billing-paused`, `billing-temporary`                                                      | FR-010, FR-016                 |
| `getSubscriptionVA`               | `GET /subscription-payment-instructions/{subscriptionPaymentInstructionId}` | `billing.subscription_payment_instruction.read` (same relation)                                               | —                         | 200 SubscriptionVA                    | `billing-audit-unavailable`                                                                                              | FR-010, FR-014, FR-016         |
| `listConsoleSubscriptionAccounts` | `GET /console/subscription-accounts`                                        | `billing.subscription_account.read`                                                                           | —                         | 200 SubscriptionAccountPage           | `billing-audit-unavailable`                                                                                              | FR-014, FR-016                 |
| `listConsoleSubscriptionInvoices` | `GET /console/subscription-invoices`                                        | `billing.subscription_invoice.read` (console debtor scope)                                                    | —                         | 200 SubscriptionInvoicePage           | `billing-audit-unavailable`                                                                                              | FR-014                         |
| `getConsoleSubscriptionInvoice`   | `GET /console/subscription-invoices/{subscriptionInvoiceId}`                | `billing.subscription_invoice.read` (console debtor scope)                                                    | —                         | 200 ConsoleSubscriptionInvoice or PDF | `billing-audit-unavailable`, `billing-document-pending`                                                                  | FR-005–FR-007, FR-014          |
| `createSubscriptionAgreement`     | `POST /console/subscription-agreements`                                     | `billing.subscription_agreement.create`                                                                       | key forever               | 201 SubscriptionAgreement             | `billing-agreement-invalid`, `billing-paused`, `billing-temporary`                                                       | FR-001, FR-002                 |
| `decideSubscriptionAgreement`     | `POST /console/subscription-agreements/{subscriptionAgreementId}/decide`    | `billing.subscription_agreement.decide` (distinct reviewer)                                                   | key forever + version     | 200 SubscriptionAgreement             | `same-person-refused`, `billing-agreement-invalid`, `billing-state-conflict`, `billing-paused`, `billing-temporary`      | FR-001, FR-002, FR-015         |
| `listSubscriptionAgreements`      | `GET /console/subscription-agreements`                                      | `billing.subscription_agreement.read`                                                                         | —                         | 200 SubscriptionAgreementPage         | `billing-audit-unavailable`                                                                                              | FR-001, FR-014                 |
| `createSubscriptionClose`         | `POST /console/subscription-closes`                                         | `billing.subscription_close.create`                                                                           | key forever               | 202 SubscriptionClose                 | `billing-meter-incomplete`, `billing-period-conflict`, `billing-paused`, `billing-temporary`                             | FR-003–FR-006                  |
| `getSubscriptionClose`            | `GET /console/subscription-closes/{subscriptionCloseId}`                    | `billing.subscription_close.read`                                                                             | —                         | 200 SubscriptionClose                 | `billing-audit-unavailable`                                                                                              | FR-003, FR-005, FR-006, FR-014 |
| `recordSubscriptionTaxEvidence`   | `POST /console/subscription-tax-documents`                                  | `billing.subscription_tax.record` (tax operator)                                                              | key forever               | 201 SubscriptionTaxDocument           | `billing-tax-review`, `billing-document-invalid`, `billing-temporary`                                                    | FR-006, FR-007, FR-015         |
| `listSubscriptionReceipts`        | `GET /console/subscription-receipts`                                        | `billing.subscription_receipt.read`                                                                           | —                         | 200 SubscriptionReceiptPage           | `billing-audit-unavailable`                                                                                              | FR-011–FR-014                  |
| `proposeSubscriptionReceipt`      | `POST /console/subscription-receipts`                                       | `billing.subscription_receipt.propose`                                                                        | key forever               | 201 SubscriptionReceipt               | `billing-payment-ineligible`, `billing-credit-duplicate`, `billing-document-invalid`, `billing-temporary`                | FR-011, FR-012                 |
| `decideSubscriptionReceipt`       | `POST /console/subscription-receipts/{subscriptionReceiptId}/decide`        | `billing.subscription_receipt.decide` (distinct reviewer)                                                     | key forever + version     | 200 SubscriptionReceipt               | `same-person-refused`, `billing-credit-duplicate`, `billing-state-conflict`, `billing-temporary`                         | FR-011, FR-012, FR-015         |
| `listSubscriptionAdjustments`     | `GET /console/subscription-adjustments`                                     | `billing.subscription_adjustment.read`                                                                        | —                         | 200 SubscriptionAdjustmentPage        | `billing-audit-unavailable`                                                                                              | FR-008, FR-009, FR-014         |
| `proposeSubscriptionAdjustment`   | `POST /console/subscription-adjustments`                                    | `billing.subscription_adjustment.propose`                                                                     | key forever               | 201 SubscriptionAdjustment            | `billing-adjustment-invalid`, `billing-tax-review`, `billing-state-conflict`                                             | FR-008, FR-009                 |
| `decideSubscriptionAdjustment`    | `POST /console/subscription-adjustments/{subscriptionAdjustmentId}/decide`  | `billing.subscription_adjustment.decide` (distinct reviewer)                                                  | key forever + version     | 200 SubscriptionAdjustment            | `same-person-refused`, `billing-adjustment-invalid`, `billing-tax-review`, `billing-state-conflict`, `billing-temporary` | FR-008, FR-009, FR-015         |
| `createSubscriptionHold`          | `POST /console/subscription-invoices/{subscriptionInvoiceId}/holds`         | `billing.subscription_hold.create`                                                                            | key forever               | 201 SubscriptionHold                  | `billing-state-conflict`, `billing-document-invalid`                                                                     | FR-006, FR-013, FR-015         |
| `decideSubscriptionHold`          | `POST /console/subscription-holds/{subscriptionHoldId}/decide`              | `billing.subscription_hold.decide` (distinct reviewer)                                                        | key forever + version     | 200 SubscriptionHold                  | `same-person-refused`, `billing-state-conflict`, `billing-temporary`                                                     | FR-013, FR-015                 |
| `listSubscriptionSettlements`     | `GET /console/subscription-settlements`                                     | `billing.subscription_settlement.read`                                                                        | —                         | 200 SubscriptionSettlementPage        | `billing-audit-unavailable`                                                                                              | FR-012, FR-014                 |
| `receiveSubscriptionGatewayEvent` | `POST /subscription-gateway-events/{billingBindingId}`                      | `billing.subscription_gateway_event.receive` (verified corporate principal)                                   | provider identity forever | 202 SubscriptionGatewayAck            | `billing-signature-invalid`, `billing-gateway-event-invalid`, `billing-state-conflict`, `billing-temporary`              | FR-011, FR-012, FR-016         |

All operations use tag `billing`. Foundation GETs require `X-Foundation-ID` and commercial authority for
every billed unit. The two client VA routes require `X-Unit-ID` for the designated billing unit and recheck
foundation payment authority. Console reads and writes use explicit account/debtor scope granted separately
from support access. The webhook uses no caller-supplied unit/foundation header and only the corporate
merchant-resolved service actor. The opaque binding ID alone grants no access. Any other client or mixed
unit resource returns the shared appropriate 403 or 404 before providing readable evidence.

Seed `billing.subscription_invoice.read`, `billing.subscription_usage.read` and
`billing.subscription_status.read` to recognised commercial viewers of the complete invoiced set.
Grant `billing.subscription_tax.read` only to the named buyer fiscal representative for that set.
The designated billing-unit payer can create payment instructions. Named console finance operators can
propose contracts, receipts, holds and credits, and a distinct reviewer can decide each one. Tax record write
is separately scoped. Only verified corporate service actors can accept gateway ingress and apply scheduled
bookkeeping, metering and dunning. Neither an ordinary teller nor a school guardian receives a billing grant.

POST takes `Idempotency-Key` except provider replay, with permanent successful money keys. Decisions also
take `If-Match`. Scope and document access are rechecked on replay. 202 includes a `Location` poll path.
Only invoice GETs offer `Accept: application/pdf`. If a large artifact is not ready, answer
`billing-document-pending` with `Retry-After`; a unique background artifact work item from invoice issue
or renderer recovery creates it. It does not reissue the commercial invoice. Link tax artifacts only after
verified disclosure authority. Responses containing billing detail are `private, no-store`.

| Operation                       | Summary                                   | Description                                                             |
| ------------------------------- | ----------------------------------------- | ----------------------------------------------------------------------- |
| listSubscriptionInvoices        | Lihat tagihan Cendekia                    | List invoices in the caller's approved foundation billing scope.        |
| getSubscriptionInvoice          | Buka tagihan Cendekia                     | Read invoice totals, lines and safe fiscal status.                      |
| getSubscriptionTaxDocument      | Unduh dokumen pajak                       | Issue a short-lived link for a verified fiscal document.                |
| listSubscriptionUsage           | Lihat pemakaian langganan                 | List scoped aggregate monthly unit and module usage.                    |
| getSubscriptionCollectionStatus | Lihat status langganan                    | Read access and collection deadlines.                                   |
| createSubscriptionVA            | Buat VA tagihan Cendekia                  | Queue a fixed subscription payment instruction.                         |
| getSubscriptionVA               | Periksa VA langganan                      | Read corporate payment instruction status.                              |
| listConsoleSubscriptionAccounts | Lihat akun penagihan                      | List approved debtors and collection summaries.                         |
| listConsoleSubscriptionInvoices | Lihat daftar tagihan langganan            | List console invoices under debtor permissions.                         |
| getConsoleSubscriptionInvoice   | Periksa rincian tagihan langganan         | Read protected invoice information and optional Pilot report reference. |
| createSubscriptionAgreement     | Catat usulan perjanjian                   | Create a pending subscription agreement with signed proof references.   |
| decideSubscriptionAgreement     | Putuskan perjanjian langganan             | Approve or reject the proposal and schedule eligible activation.        |
| listSubscriptionAgreements      | Lihat perjanjian langganan                | List approved or proposed contracts and their scope.                    |
| createSubscriptionClose         | Tutup periode tagihan                     | Queue evidence validation and commercial issuance.                      |
| getSubscriptionClose            | Lihat proses tutup periode                | Read the committed result or review reason.                             |
| recordSubscriptionTaxEvidence   | Catat bukti pajak                         | Append approved fiscal document evidence.                               |
| listSubscriptionReceipts        | Lihat penerimaan langganan                | List corporate cash, clearing and unapplied receipts.                   |
| proposeSubscriptionReceipt      | Ajukan pencatatan penerimaan              | Propose verified corporate bank evidence or provider settlement proof.  |
| decideSubscriptionReceipt       | Putuskan pencatatan penerimaan            | Independently decide the proposed corporate receipt.                    |
| listSubscriptionAdjustments     | Lihat penyesuaian tagihan                 | List credit notes and applications of customer credit.                  |
| proposeSubscriptionAdjustment   | Ajukan penyesuaian tagihan                | Propose a credit note or application of verified credit.                |
| decideSubscriptionAdjustment    | Putuskan penyesuaian tagihan              | Approve or reject and post the resulting entries.                       |
| createSubscriptionHold          | Ajukan penundaan penagihan                | Record an evidence-bound proposed collection hold.                      |
| decideSubscriptionHold          | Putuskan penundaan penagihan              | Independently approve, reject or release the hold.                      |
| listSubscriptionSettlements     | Lihat setoran penyedia                    | List corporate provider settlement proofs.                              |
| receiveSubscriptionGatewayEvent | Terima pemberitahuan pembayaran langganan | Accept a verified corporate event idempotently.                         |

List filters are the corresponding query components. Fixed order is `issuedOn DESC,id DESC` for invoices,
`month DESC,id DESC` for usage, `createdAt DESC,id DESC` for accounts, agreements, receipts and adjustments,
and `statementOn DESC,id DESC` for settlements. Cursor binds the verified actor, effective scope, filters and
last key. All path IDs use `SubscriptionID`. GETs have no body. The webhook consumes the bounded signed body
as bytes using its certified provider profile. Each other POST uses its eponymous create or evidence schema,
with `SubscriptionDecision` for agreement, receipt and adjustment approvals. No buyer secret, raw proof or provider credentials
appear in any user response.

### Schemas

```yaml
components:
  schemas:
    SubscriptionID: { type: string, format: uuid, maxLength: 36 }
    SubscriptionDay: { type: string, format: date, maxLength: 10 }
    SubscriptionInstant: { type: string, format: date-time, maxLength: 35 }
    SubscriptionMonth:
      { type: string, minLength: 7, maxLength: 7, pattern: "^[0-9]{4}-(0[1-9]|1[0-2])$" }
    SubscriptionAmount: { type: integer, format: int64, minimum: 0, maximum: 9007199254740991 }
    SubscriptionPositiveAmount:
      { type: integer, format: int64, minimum: 1, maximum: 9007199254740991 }
    SubscriptionCount: { type: integer, format: int32, minimum: 0 }
    SubscriptionVersion: { type: integer, format: int32, minimum: 1 }
    SubscriptionText: { type: string, minLength: 1, maxLength: 160, pattern: '^[^\x00-\x1F\x7F]+$' }
    SubscriptionReference:
      { type: string, minLength: 1, maxLength: 96, pattern: "^[A-Za-z0-9._/-]+$" }
    SubscriptionModuleKey:
      { type: string, minLength: 1, maxLength: 31, pattern: "^[a-z][a-z0-9_]+$" }
    SubscriptionURL: { type: string, format: uri, maxLength: 2048 }
    SubscriptionCursor:
      { type: string, minLength: 16, maxLength: 512, pattern: "^[A-Za-z0-9_.-]+$" }
    SubscriptionKey: { type: string, minLength: 1, maxLength: 64, pattern: "^[A-Za-z0-9_-]+$" }
    SubscriptionETag: { type: string, maxLength: 12, pattern: '^"[1-9][0-9]{0,9}"$' }
    SubscriptionGatewayBody: { type: string, format: binary, maxLength: 262144 }
    SubscriptionPDF: { type: string, format: binary, contentMediaType: application/pdf }
    SubscriptionTerm: { type: string, maxLength: 12, enum: [two_years, one_year, one_semester] }
    SubscriptionInvoiceState:
      { type: string, maxLength: 9, enum: [issued, part_paid, paid, credited] }
    SubscriptionCollectionStage:
      { type: string, maxLength: 9, enum: [current, grace, read_only, lapsed, tax_hold, disputed] }
    SubscriptionAgreementStatus:
      {
        type: string,
        maxLength: 16,
        enum: [proposed, approved, awaiting_funding, effective, rejected, ended],
      }
    SubscriptionCloseStatus:
      {
        type: string,
        maxLength: 15,
        enum: [queued, running, incomplete, issued, review_required, failed],
      }
    SubscriptionEvidenceType:
      { type: string, maxLength: 12, enum: [original, replacement, cancellation, adjustment] }
    SubscriptionTaxState: { type: string, maxLength: 8, enum: [not_due, pending, verified, review] }
    SubscriptionReceiptKind:
      {
        type: string,
        maxLength: 19,
        enum:
          [
            corporate_transfer,
            va_capture,
            gateway_settlement,
            receipt_reversal,
            receipt_attribution,
          ],
      }
    SubscriptionReceiptStatus:
      {
        type: string,
        maxLength: 15,
        enum:
          [
            proposed,
            approved,
            rejected,
            unapplied,
            part_applied,
            applied,
            settled,
            review_required,
            reversed,
          ],
      }
    SubscriptionSettlementStatus:
      { type: string, maxLength: 17, enum: [awaiting_evidence, settled, review_required] }
    SubscriptionAdjustmentKind:
      { type: string, maxLength: 20, enum: [credit_note, apply_prepaid_credit] }
    SubscriptionAdjustmentStatus:
      { type: string, maxLength: 10, enum: [proposed, approved, rejected, posted, tax_review] }
    SubscriptionDecisionKind: { type: string, maxLength: 7, enum: [approve, reject] }
    SubscriptionDecisionReason:
      {
        type: string,
        maxLength: 21,
        enum: [evidence_confirmed, evidence_insufficient, scope_changed, policy_mismatch],
      }
    SubscriptionVAStatus:
      { type: string, maxLength: 9, enum: [preparing, ready, expired, failed, suspended] }
    SubscriptionHeaders:
      type: object
      additionalProperties: false
      properties:
        X-Foundation-ID: { $ref: "#/components/schemas/SubscriptionID" }
        X-Unit-ID: { $ref: "#/components/schemas/SubscriptionID" }
        Idempotency-Key: { $ref: "#/components/schemas/SubscriptionKey" }
        If-Match: { $ref: "#/components/schemas/SubscriptionETag" }
    SubscriptionInvoiceQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/SubscriptionCursor" }
        from: { $ref: "#/components/schemas/SubscriptionDay" }
        to: { $ref: "#/components/schemas/SubscriptionDay" }
        status: { $ref: "#/components/schemas/SubscriptionInvoiceState" }
    ConsoleSubscriptionInvoiceQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/SubscriptionCursor" }
        foundationId: { $ref: "#/components/schemas/SubscriptionID" }
        from: { $ref: "#/components/schemas/SubscriptionDay" }
        to: { $ref: "#/components/schemas/SubscriptionDay" }
        status: { $ref: "#/components/schemas/SubscriptionInvoiceState" }
    SubscriptionUsageQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/SubscriptionCursor" }
        fromMonth: { $ref: "#/components/schemas/SubscriptionMonth" }
        toMonth: { $ref: "#/components/schemas/SubscriptionMonth" }
        moduleKey: { $ref: "#/components/schemas/SubscriptionModuleKey" }
    SubscriptionAccountQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/SubscriptionCursor" }
        stage: { $ref: "#/components/schemas/SubscriptionCollectionStage" }
    SubscriptionAgreementQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/SubscriptionCursor" }
        foundationId: { $ref: "#/components/schemas/SubscriptionID" }
        status: { $ref: "#/components/schemas/SubscriptionAgreementStatus" }
    SubscriptionReceiptQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/SubscriptionCursor" }
        foundationId: { $ref: "#/components/schemas/SubscriptionID" }
        status: { $ref: "#/components/schemas/SubscriptionReceiptStatus" }
    SubscriptionAdjustmentQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/SubscriptionCursor" }
        subscriptionInvoiceId: { $ref: "#/components/schemas/SubscriptionID" }
        status: { $ref: "#/components/schemas/SubscriptionAdjustmentStatus" }
    SubscriptionSettlementQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/SubscriptionCursor" }
        from: { $ref: "#/components/schemas/SubscriptionDay" }
        to: { $ref: "#/components/schemas/SubscriptionDay" }
        status: { $ref: "#/components/schemas/SubscriptionSettlementStatus" }
    SubscriptionUsage:
      type: object
      additionalProperties: false
      required:
        [
          id,
          month,
          unitId,
          unitLabel,
          moduleKey,
          studentDays,
          billableStudentDays,
          coveredDays,
          daysInMonth,
          monthCloseComplete,
          rateRevision,
          rateAmount,
        ]
      properties:
        id: { $ref: "#/components/schemas/SubscriptionID" }
        month: { $ref: "#/components/schemas/SubscriptionMonth" }
        unitId: { $ref: "#/components/schemas/SubscriptionID" }
        unitLabel: { $ref: "#/components/schemas/SubscriptionText" }
        moduleKey: { $ref: "#/components/schemas/SubscriptionModuleKey" }
        studentDays: { $ref: "#/components/schemas/SubscriptionCount" }
        billableStudentDays: { $ref: "#/components/schemas/SubscriptionCount" }
        coveredDays: { $ref: "#/components/schemas/SubscriptionCount" }
        daysInMonth: { type: integer, format: int32, minimum: 28, maximum: 31 }
        monthCloseComplete: { type: boolean }
        amount: { $ref: "#/components/schemas/SubscriptionAmount" }
        rateAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        rateRevision: { $ref: "#/components/schemas/SubscriptionVersion" }
    SubscriptionLineKind:
      {
        type: string,
        maxLength: 20,
        enum: [usage, unit_floor, onboarding, onboarding_credit, prepaid_extras],
      }
    SubscriptionBillingPeriod:
      type: object
      additionalProperties: false
      required: [startsOn, endsOn, invoiceOn, dueOn]
      properties:
        startsOn: { $ref: "#/components/schemas/SubscriptionDay" }
        endsOn: { $ref: "#/components/schemas/SubscriptionDay" }
        invoiceOn: { $ref: "#/components/schemas/SubscriptionDay" }
        dueOn: { $ref: "#/components/schemas/SubscriptionDay" }
    SubscriptionBillingPeriods:
      type: array
      minItems: 1
      maxItems: 4
      items: { $ref: "#/components/schemas/SubscriptionBillingPeriod" }
    SubscriptionInvoiceLine:
      type: object
      additionalProperties: false
      required: [id, kind, description, amount, taxBaseAmount, taxAmount, totalAmount]
      properties:
        id: { $ref: "#/components/schemas/SubscriptionID" }
        kind: { $ref: "#/components/schemas/SubscriptionLineKind" }
        originalInvoiceLineId: { $ref: "#/components/schemas/SubscriptionID" }
        description: { $ref: "#/components/schemas/SubscriptionText" }
        usageId: { $ref: "#/components/schemas/SubscriptionID" }
        unitId: { $ref: "#/components/schemas/SubscriptionID" }
        moduleKey: { $ref: "#/components/schemas/SubscriptionModuleKey" }
        amount: { $ref: "#/components/schemas/SubscriptionAmount" }
        taxBaseAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        taxAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        totalAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
    SubscriptionInvoice:
      type: object
      additionalProperties: false
      required:
        [
          id,
          number,
          foundationLabel,
          agreementId,
          term,
          coversFrom,
          coversThrough,
          issuedOn,
          dueOn,
          status,
          taxStatus,
          subtotalAmount,
          taxBaseAmount,
          taxAmount,
          totalAmount,
          paidAmount,
          creditedAmount,
          balance,
          lineCount,
          pdfAvailable,
          version,
        ]
      properties:
        id: { $ref: "#/components/schemas/SubscriptionID" }
        number: { $ref: "#/components/schemas/SubscriptionText" }
        foundationLabel: { $ref: "#/components/schemas/SubscriptionText" }
        agreementId: { $ref: "#/components/schemas/SubscriptionID" }
        term: { $ref: "#/components/schemas/SubscriptionTerm" }
        coversFrom: { $ref: "#/components/schemas/SubscriptionDay" }
        coversThrough: { $ref: "#/components/schemas/SubscriptionDay" }
        issuedOn: { $ref: "#/components/schemas/SubscriptionDay" }
        dueOn: { $ref: "#/components/schemas/SubscriptionDay" }
        status: { $ref: "#/components/schemas/SubscriptionInvoiceState" }
        taxStatus: { $ref: "#/components/schemas/SubscriptionTaxState" }
        subtotalAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        taxBaseAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        taxAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        totalAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        paidAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        creditedAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        balance: { $ref: "#/components/schemas/SubscriptionAmount" }
        lineCount: { $ref: "#/components/schemas/SubscriptionCount" }
        lines:
          {
            type: array,
            minItems: 0,
            maxItems: 250,
            items: { $ref: "#/components/schemas/SubscriptionInvoiceLine" },
          }
        pdfAvailable: { type: boolean }
        taxDocumentIds:
          { type: array, maxItems: 20, items: { $ref: "#/components/schemas/SubscriptionID" } }
        version: { $ref: "#/components/schemas/SubscriptionVersion" }
    ConsoleSubscriptionInvoice:
      type: object
      additionalProperties: false
      required: [invoice, foundationId, taxProfileId, usageReportIds, reviewReasons]
      properties:
        invoice: { $ref: "#/components/schemas/SubscriptionInvoice" }
        foundationId: { $ref: "#/components/schemas/SubscriptionID" }
        taxProfileId: { $ref: "#/components/schemas/SubscriptionID" }
        usageReportIds:
          {
            type: array,
            minItems: 0,
            maxItems: 12,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/SubscriptionID" },
          }
        reviewReasons:
          {
            type: array,
            minItems: 0,
            maxItems: 12,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/SubscriptionReference" },
          }
        holds:
          { type: array, maxItems: 10, items: { $ref: "#/components/schemas/SubscriptionHold" } }
    SubscriptionCollectionStatus:
      type: object
      additionalProperties: false
      required: [stage, balance, affectedModuleKeys, asOf]
      properties:
        stage: { $ref: "#/components/schemas/SubscriptionCollectionStage" }
        balance: { $ref: "#/components/schemas/SubscriptionAmount" }
        dueOn: { $ref: "#/components/schemas/SubscriptionDay" }
        graceThrough: { $ref: "#/components/schemas/SubscriptionDay" }
        readOnlyOn: { $ref: "#/components/schemas/SubscriptionDay" }
        lapseOn: { $ref: "#/components/schemas/SubscriptionDay" }
        affectedModuleKeys:
          {
            type: array,
            minItems: 0,
            maxItems: 12,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/SubscriptionModuleKey" },
          }
        asOf: { $ref: "#/components/schemas/SubscriptionDay" }
    SubscriptionAccount:
      type: object
      additionalProperties: false
      required: [id, foundationId, debtorLabel, stage, balance, availableCreditAmount, createdAt]
      properties:
        id: { $ref: "#/components/schemas/SubscriptionID" }
        foundationId: { $ref: "#/components/schemas/SubscriptionID" }
        debtorLabel: { $ref: "#/components/schemas/SubscriptionText" }
        stage: { $ref: "#/components/schemas/SubscriptionCollectionStage" }
        balance: { $ref: "#/components/schemas/SubscriptionAmount" }
        availableCreditAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        createdAt: { $ref: "#/components/schemas/SubscriptionInstant" }
    SubscriptionAgreementCreate:
      type: object
      additionalProperties: false
      required:
        [
          foundationId,
          approvedUnitIds,
          moduleKeys,
          rateCardId,
          rateRevision,
          taxProfileId,
          contractUploadId,
          billToProfileId,
          startsOn,
          endsOn,
          term,
          billingPeriods,
          studentCap,
          commercialQuoteId,
        ]
      properties:
        foundationId: { $ref: "#/components/schemas/SubscriptionID" }
        approvedUnitIds:
          {
            type: array,
            minItems: 1,
            maxItems: 250,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/SubscriptionID" },
          }
        moduleKeys:
          {
            type: array,
            minItems: 1,
            maxItems: 12,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/SubscriptionModuleKey" },
          }
        rateCardId: { $ref: "#/components/schemas/SubscriptionID" }
        rateRevision: { $ref: "#/components/schemas/SubscriptionVersion" }
        taxProfileId: { $ref: "#/components/schemas/SubscriptionID" }
        contractUploadId: { $ref: "#/components/schemas/SubscriptionID" }
        billToProfileId: { $ref: "#/components/schemas/SubscriptionID" }
        startsOn: { $ref: "#/components/schemas/SubscriptionDay" }
        endsOn: { $ref: "#/components/schemas/SubscriptionDay" }
        term: { $ref: "#/components/schemas/SubscriptionTerm" }
        billingPeriods: { $ref: "#/components/schemas/SubscriptionBillingPeriods" }
        studentCap: { type: integer, format: int32, minimum: 1, maximum: 100000 }
        commercialQuoteId: { $ref: "#/components/schemas/SubscriptionID" }
    SubscriptionAgreement:
      type: object
      additionalProperties: false
      required:
        [
          id,
          foundationId,
          approvedUnitIds,
          moduleKeys,
          rateCardId,
          rateRevision,
          taxProfileId,
          billToProfileId,
          startsOn,
          endsOn,
          term,
          billingPeriods,
          studentCap,
          commercialQuoteId,
          status,
          version,
          createdAt,
        ]
      properties:
        id: { $ref: "#/components/schemas/SubscriptionID" }
        foundationId: { $ref: "#/components/schemas/SubscriptionID" }
        approvedUnitIds:
          {
            type: array,
            minItems: 1,
            maxItems: 250,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/SubscriptionID" },
          }
        moduleKeys:
          {
            type: array,
            minItems: 1,
            maxItems: 12,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/SubscriptionModuleKey" },
          }
        rateCardId: { $ref: "#/components/schemas/SubscriptionID" }
        rateRevision: { $ref: "#/components/schemas/SubscriptionVersion" }
        taxProfileId: { $ref: "#/components/schemas/SubscriptionID" }
        contractUploadId: { $ref: "#/components/schemas/SubscriptionID" }
        billToProfileId: { $ref: "#/components/schemas/SubscriptionID" }
        startsOn: { $ref: "#/components/schemas/SubscriptionDay" }
        endsOn: { $ref: "#/components/schemas/SubscriptionDay" }
        term: { $ref: "#/components/schemas/SubscriptionTerm" }
        billingPeriods: { $ref: "#/components/schemas/SubscriptionBillingPeriods" }
        studentCap: { type: integer, format: int32, minimum: 1, maximum: 100000 }
        commercialQuoteId: { $ref: "#/components/schemas/SubscriptionID" }
        status: { $ref: "#/components/schemas/SubscriptionAgreementStatus" }
        version: { $ref: "#/components/schemas/SubscriptionVersion" }
        createdAt: { $ref: "#/components/schemas/SubscriptionInstant" }
    SubscriptionDecision:
      type: object
      additionalProperties: false
      required: [decision, reason]
      properties:
        decision: { $ref: "#/components/schemas/SubscriptionDecisionKind" }
        reason: { $ref: "#/components/schemas/SubscriptionDecisionReason" }
    SubscriptionCloseCreate:
      type: object
      additionalProperties: false
      required: [agreementId, billingPeriodIndex, fromMonth, throughMonth]
      properties:
        billingPeriodIndex: { type: integer, format: int32, minimum: 0, maximum: 3 }
        agreementId: { $ref: "#/components/schemas/SubscriptionID" }
        fromMonth: { $ref: "#/components/schemas/SubscriptionMonth" }
        throughMonth: { $ref: "#/components/schemas/SubscriptionMonth" }
    SubscriptionClose:
      type: object
      additionalProperties: false
      required:
        [
          id,
          agreementId,
          billingPeriodIndex,
          fromMonth,
          throughMonth,
          status,
          missingDayCount,
          createdAt,
          version,
        ]
      properties:
        id: { $ref: "#/components/schemas/SubscriptionID" }
        billingPeriodIndex: { type: integer, format: int32, minimum: 0, maximum: 3 }
        agreementId: { $ref: "#/components/schemas/SubscriptionID" }
        fromMonth: { $ref: "#/components/schemas/SubscriptionMonth" }
        throughMonth: { $ref: "#/components/schemas/SubscriptionMonth" }
        status: { $ref: "#/components/schemas/SubscriptionCloseStatus" }
        invoiceId: { $ref: "#/components/schemas/SubscriptionID" }
        missingDayCount: { $ref: "#/components/schemas/SubscriptionCount" }
        createdAt: { $ref: "#/components/schemas/SubscriptionInstant" }
        version: { $ref: "#/components/schemas/SubscriptionVersion" }
    SubscriptionVACreate:
      type: object
      additionalProperties: false
      required: [subscriptionInvoiceId, invoiceVersion]
      properties:
        subscriptionInvoiceId: { $ref: "#/components/schemas/SubscriptionID" }
        invoiceVersion: { $ref: "#/components/schemas/SubscriptionVersion" }
    SubscriptionVA:
      type: object
      additionalProperties: false
      required: [id, subscriptionInvoiceId, status, amount, merchantDisplay, createdAt, version]
      properties:
        id: { $ref: "#/components/schemas/SubscriptionID" }
        subscriptionInvoiceId: { $ref: "#/components/schemas/SubscriptionID" }
        status: { $ref: "#/components/schemas/SubscriptionVAStatus" }
        amount: { $ref: "#/components/schemas/SubscriptionAmount" }
        virtualAccount: { type: string, minLength: 4, maxLength: 40, pattern: "^[0-9]+$" }
        merchantDisplay: { $ref: "#/components/schemas/SubscriptionText" }
        bankDisplay: { $ref: "#/components/schemas/SubscriptionText" }
        expiresAt: { $ref: "#/components/schemas/SubscriptionInstant" }
        createdAt: { $ref: "#/components/schemas/SubscriptionInstant" }
        version: { $ref: "#/components/schemas/SubscriptionVersion" }
    SubscriptionTaxEvidenceCreate:
      type: object
      additionalProperties: false
      required:
        [subscriptionInvoiceId, kind, officialReference, issueOn, taxPointOn, evidenceUploadId]
      properties:
        subscriptionInvoiceId: { $ref: "#/components/schemas/SubscriptionID" }
        adjustmentId: { $ref: "#/components/schemas/SubscriptionID" }
        kind: { $ref: "#/components/schemas/SubscriptionEvidenceType" }
        officialReference: { $ref: "#/components/schemas/SubscriptionReference" }
        issueOn: { $ref: "#/components/schemas/SubscriptionDay" }
        taxPointOn: { $ref: "#/components/schemas/SubscriptionDay" }
        evidenceUploadId: { $ref: "#/components/schemas/SubscriptionID" }
        replacesId: { $ref: "#/components/schemas/SubscriptionID" }
    SubscriptionTaxDocument:
      type: object
      additionalProperties: false
      required: [id, subscriptionInvoiceId, kind, status, issueOn, taxPointOn]
      properties:
        id: { $ref: "#/components/schemas/SubscriptionID" }
        subscriptionInvoiceId: { $ref: "#/components/schemas/SubscriptionID" }
        adjustmentId: { $ref: "#/components/schemas/SubscriptionID" }
        kind: { $ref: "#/components/schemas/SubscriptionEvidenceType" }
        status: { $ref: "#/components/schemas/SubscriptionTaxState" }
        issueOn: { $ref: "#/components/schemas/SubscriptionDay" }
        taxPointOn: { $ref: "#/components/schemas/SubscriptionDay" }
        replacesId: { $ref: "#/components/schemas/SubscriptionID" }
    SubscriptionTaxDocumentAccess:
      type: object
      additionalProperties: false
      required: [document, downloadUrl, expiresAt]
      properties:
        document: { $ref: "#/components/schemas/SubscriptionTaxDocument" }
        downloadUrl: { $ref: "#/components/schemas/SubscriptionURL" }
        expiresAt: { $ref: "#/components/schemas/SubscriptionInstant" }
    SubscriptionReceiptPropose:
      type: object
      additionalProperties: false
      required: [kind, evidenceUploadId]
      properties:
        originalReceiptId: { $ref: "#/components/schemas/SubscriptionID" }
        kind: { $ref: "#/components/schemas/SubscriptionReceiptKind" }
        corporateBankAccountId: { $ref: "#/components/schemas/SubscriptionID" }
        bankCreditReference: { $ref: "#/components/schemas/SubscriptionReference" }
        bankOn: { $ref: "#/components/schemas/SubscriptionDay" }
        amount: { $ref: "#/components/schemas/SubscriptionPositiveAmount" }
        foundationId: { $ref: "#/components/schemas/SubscriptionID" }
        subscriptionInvoiceId: { $ref: "#/components/schemas/SubscriptionID" }
        subscriptionSettlementId: { $ref: "#/components/schemas/SubscriptionID" }
        evidenceUploadId: { $ref: "#/components/schemas/SubscriptionID" }
    SubscriptionReceipt:
      type: object
      additionalProperties: false
      required: [id, kind, status, amount, appliedAmount, unappliedAmount, createdAt, version]
      properties:
        originalReceiptId: { $ref: "#/components/schemas/SubscriptionID" }
        id: { $ref: "#/components/schemas/SubscriptionID" }
        kind: { $ref: "#/components/schemas/SubscriptionReceiptKind" }
        status: { $ref: "#/components/schemas/SubscriptionReceiptStatus" }
        foundationId: { $ref: "#/components/schemas/SubscriptionID" }
        subscriptionInvoiceId: { $ref: "#/components/schemas/SubscriptionID" }
        subscriptionSettlementId: { $ref: "#/components/schemas/SubscriptionID" }
        amount: { $ref: "#/components/schemas/SubscriptionAmount" }
        appliedAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        unappliedAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        bankOn: { $ref: "#/components/schemas/SubscriptionDay" }
        postedOn: { $ref: "#/components/schemas/SubscriptionDay" }
        createdAt: { $ref: "#/components/schemas/SubscriptionInstant" }
        version: { $ref: "#/components/schemas/SubscriptionVersion" }
    SubscriptionCreditLine:
      type: object
      additionalProperties: false
      required: [invoiceLineId, netCreditAmount]
      properties:
        invoiceLineId: { $ref: "#/components/schemas/SubscriptionID" }
        netCreditAmount: { $ref: "#/components/schemas/SubscriptionPositiveAmount" }
    SubscriptionAdjustmentPropose:
      type: object
      additionalProperties: false
      required: [kind, subscriptionInvoiceId, reason, evidenceUploadId]
      properties:
        kind: { $ref: "#/components/schemas/SubscriptionAdjustmentKind" }
        subscriptionInvoiceId: { $ref: "#/components/schemas/SubscriptionID" }
        creditLines:
          {
            type: array,
            minItems: 1,
            maxItems: 250,
            items: { $ref: "#/components/schemas/SubscriptionCreditLine" },
          }
        creditSourceId: { $ref: "#/components/schemas/SubscriptionID" }
        applyAmount: { $ref: "#/components/schemas/SubscriptionPositiveAmount" }
        reason: { $ref: "#/components/schemas/SubscriptionReference" }
        evidenceUploadId: { $ref: "#/components/schemas/SubscriptionID" }
    SubscriptionAdjustment:
      type: object
      additionalProperties: false
      required: [id, subscriptionInvoiceId, kind, status, createdAt, version]
      properties:
        id: { $ref: "#/components/schemas/SubscriptionID" }
        subscriptionInvoiceId: { $ref: "#/components/schemas/SubscriptionID" }
        kind: { $ref: "#/components/schemas/SubscriptionAdjustmentKind" }
        status: { $ref: "#/components/schemas/SubscriptionAdjustmentStatus" }
        netAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        taxAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        totalAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        creditSourceId: { $ref: "#/components/schemas/SubscriptionID" }
        number: { $ref: "#/components/schemas/SubscriptionText" }
        createdAt: { $ref: "#/components/schemas/SubscriptionInstant" }
        postedOn: { $ref: "#/components/schemas/SubscriptionDay" }
        version: { $ref: "#/components/schemas/SubscriptionVersion" }
    SubscriptionHoldCreate:
      type: object
      additionalProperties: false
      required: [reason, evidenceUploadId, reviewOn]
      properties:
        reason:
          {
            type: string,
            maxLength: 21,
            enum: [fiscal_document, commercial_dispute, attribution_pending],
          }
        evidenceUploadId: { $ref: "#/components/schemas/SubscriptionID" }
        reviewOn: { $ref: "#/components/schemas/SubscriptionDay" }
    SubscriptionHoldDecision:
      type: object
      additionalProperties: false
      required: [decision, reason]
      properties:
        decision: { type: string, maxLength: 7, enum: [approve, reject, release] }
        reason: { $ref: "#/components/schemas/SubscriptionDecisionReason" }
        resolutionEvidenceUploadId: { $ref: "#/components/schemas/SubscriptionID" }
    SubscriptionHold:
      type: object
      additionalProperties: false
      required: [id, subscriptionInvoiceId, status, reason, reviewOn, version]
      properties:
        id: { $ref: "#/components/schemas/SubscriptionID" }
        subscriptionInvoiceId: { $ref: "#/components/schemas/SubscriptionID" }
        status: { type: string, maxLength: 9, enum: [proposed, approved, rejected, released] }
        reason:
          {
            type: string,
            maxLength: 21,
            enum: [fiscal_document, commercial_dispute, attribution_pending],
          }
        reviewOn: { $ref: "#/components/schemas/SubscriptionDay" }
        version: { $ref: "#/components/schemas/SubscriptionVersion" }
    SubscriptionSettlement:
      type: object
      additionalProperties: false
      required: [id, statementOn, status, grossAmount, expenseAmount, netAmount, createdAt, version]
      properties:
        id: { $ref: "#/components/schemas/SubscriptionID" }
        statementOn: { $ref: "#/components/schemas/SubscriptionDay" }
        bankOn: { $ref: "#/components/schemas/SubscriptionDay" }
        status: { $ref: "#/components/schemas/SubscriptionSettlementStatus" }
        grossAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        expenseAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        netAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        bankCreditAmount: { $ref: "#/components/schemas/SubscriptionAmount" }
        createdAt: { $ref: "#/components/schemas/SubscriptionInstant" }
        version: { $ref: "#/components/schemas/SubscriptionVersion" }
    SubscriptionGatewayAck:
      type: object
      additionalProperties: false
      required: [status]
      properties:
        status: { type: string, maxLength: 16, enum: [accepted, already_accepted] }
    SubscriptionProblemField:
      type: object
      additionalProperties: false
      required: [location, message]
      properties:
        location: { $ref: "#/components/schemas/SubscriptionText" }
        message: { $ref: "#/components/schemas/SubscriptionText" }
    SubscriptionProblem:
      type: object
      additionalProperties: false
      required: [type, title, status]
      properties:
        type: { type: string, format: uri, maxLength: 200 }
        title: { $ref: "#/components/schemas/SubscriptionText" }
        status: { type: integer, format: int32, minimum: 400, maximum: 599 }
        detail: { $ref: "#/components/schemas/SubscriptionText" }
        errors:
          {
            type: array,
            minItems: 0,
            maxItems: 40,
            items: { $ref: "#/components/schemas/SubscriptionProblemField" },
          }
        currentVersion: { $ref: "#/components/schemas/SubscriptionVersion" }
    SubscriptionInvoicePage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/SubscriptionInvoice" },
          }
        nextCursor: { $ref: "#/components/schemas/SubscriptionCursor" }
    SubscriptionUsagePage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/SubscriptionUsage" },
          }
        nextCursor: { $ref: "#/components/schemas/SubscriptionCursor" }
    SubscriptionAccountPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/SubscriptionAccount" },
          }
        nextCursor: { $ref: "#/components/schemas/SubscriptionCursor" }
    SubscriptionAgreementPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/SubscriptionAgreement" },
          }
        nextCursor: { $ref: "#/components/schemas/SubscriptionCursor" }
    SubscriptionReceiptPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/SubscriptionReceipt" },
          }
        nextCursor: { $ref: "#/components/schemas/SubscriptionCursor" }
    SubscriptionAdjustmentPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/SubscriptionAdjustment" },
          }
        nextCursor: { $ref: "#/components/schemas/SubscriptionCursor" }
    SubscriptionSettlementPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/SubscriptionSettlement" },
          }
        nextCursor: { $ref: "#/components/schemas/SubscriptionCursor" }
```

The create bodies are `SubscriptionVACreate`, `SubscriptionAgreementCreate`, `SubscriptionDecision`,
`SubscriptionCloseCreate`, `SubscriptionTaxEvidenceCreate`, `SubscriptionReceiptPropose`,
`SubscriptionAdjustmentPropose`, `SubscriptionHoldCreate` and `SubscriptionHoldDecision`. `SubscriptionAgreementCreate` references an approved rate card,
signed quote/contract, effective tax profile, legal recipient and approved unit set. It takes no raw rate,
bank destination or requested status. Approved agreement fixtures and pricing revisions are separately
published under the company finance approval policy. A quote request from 0017 uses the internal interface,
not a console shortcut.

`SubscriptionReceiptPropose` permits a corporate transfer, gateway settlement, original receipt correction or debtor attribution.
A transfer or settlement requires corporate bank account, credit reference, bank day and amount. A settlement
also needs its batch ID and must match provider evidence without naming an invoice. A transfer names a debtor
or invoice only when proven. A reversal names one posted original and a contextually valid counter-entry;
the server derives the exact inverse and rejects caller-specified replacement cash amounts. Attribution names
one verified unattributed original plus independently confirmed foundation, without new bank evidence, and relabels
its liability once. The worker alone creates VA capture receipt records. A hold release requires official
resolution evidence and independently authorised review. Review dates are 1–30 days after proposal. `SubscriptionAdjustmentPropose` with `credit_note`
requires nonempty unique original line IDs and no prepaid amount or source. `apply_prepaid_credit` requires
one available credit source and amount, with no credit line request. An evidence upload must have the
matching console billing purpose, verified type and claim owner. Accept PDF up to 10 MiB, or an approved
bank or fiscal format as specified by the owner, with no executable content. Membership alone never
grants fiscal file access. Invoice JSON carries at most its first 250 lines, indicates full `lineCount` and
offers complete PDF after artifact generation. A missing verified fiscal file is pending, not replaced by a
commercial PDF. Use signed downloads of at most 15 minutes after audit. Date and month filters cover at most
one calendar year per request.

### Errors

| Code                            | Status | Title (shown to users)                       | When                                                                             |
| ------------------------------- | ------ | -------------------------------------------- | -------------------------------------------------------------------------------- |
| `billing-agreement-invalid`     | 422    | Bukti dan cakupan perjanjian belum lengkap   | Invalid quote, debtor, authority, term, effective scope or overlapping coverage. |
| `billing-meter-incomplete`      | 409    | Pemakaian periode ini belum lengkap          | Count, cap, coverage, tax or signed rate input is not yet proved.                |
| `billing-period-conflict`       | 409    | Periode tagihan sudah diproses               | Conflicting close, term or immutable previously issued slice.                    |
| `billing-payment-ineligible`    | 422    | Cara bayar ini belum dapat digunakan         | Unpayable invoice, currency, amount, account or insufficient proof.              |
| `billing-credit-duplicate`      | 409    | Dana masuk ini sudah tercatat                | Canonical corporate credit already claimed by another operation.                 |
| `billing-adjustment-invalid`    | 422    | Periksa jumlah dan sumber penyesuaian        | Excess credit/application, stale source, wrong scope or forbidden target.        |
| `billing-tax-review`            | 422    | Bukti pajak perlu diperiksa                  | Unsupported tax rule, missing fiscal evidence or wrong official scope or dates.  |
| `billing-document-invalid`      | 422    | Berkas bukti belum dapat digunakan           | Wrong document purpose, expiry, type, amount or link.                            |
| `billing-document-pending`      | 409    | Dokumen masih disiapkan                      | Official or commercial artifact not yet available.                               |
| `billing-signature-invalid`     | 401    | Pemberitahuan pembayaran tidak terverifikasi | Corporate binding, freshness, signature or merchant check fails.                 |
| `billing-gateway-event-invalid` | 400    | Pemberitahuan pembayaran tidak dapat dibaca  | Invalid signed representation, unknown profile, oversized or malformed envelope. |
| `billing-state-conflict`        | 409    | Status sudah berubah. Muat ulang halaman     | State conflict, conflicting provider evidence or repeated decision.              |
| `same-person-refused`           | 422    | Persetujuan harus oleh orang lain            | Maker and checker share the same account or staff identity.                      |
| `billing-paused`                | 403    | Perubahan penagihan sedang dijeda            | Launch or accounting pause prohibits requested new work.                         |
| `billing-temporary`             | 503    | Perubahan belum terkonfirmasi. Coba lagi     | Required service or transaction is temporarily unavailable.                      |
| `billing-audit-unavailable`     | 503    | Pencatatan akses belum tersedia. Coba lagi   | Required access audit failed.                                                    |

Common permissions, not-found, idempotency and version problems apply. A foundation viewer must have legal
commercial access to every covered unit to read an indivisible invoice or named tax artifact. A partial unit
grant does not disclose the remainder indirectly through totals, receipts, usage or numbering searches.

### Events

| Event                                     | Published when                                  | Payload                         | Consumers                    |
| ----------------------------------------- | ----------------------------------------------- | ------------------------------- | ---------------------------- |
| `billing.subscription_invoice_issued`     | Commercial invoice and journal commit           | SubscriptionInvoiceIssuedV1     | Future accounting reporting. |
| `billing.subscription_receipt_posted`     | Verified corporate receipt journal commits      | SubscriptionReceiptPostedV1     | Future accounting reporting. |
| `billing.subscription_credit_posted`      | Credit note or claim application commits        | SubscriptionCreditPostedV1      | Future accounting reporting. |
| `billing.subscription_collection_changed` | Effective dunning decision commits through 0006 | SubscriptionCollectionChangedV1 | Future platform reporting.   |

```yaml
components:
  schemas:
    SubscriptionEventID: { type: string, format: uuid, maxLength: 36 }
    SubscriptionEventDay: { type: string, format: date, maxLength: 10 }
    SubscriptionEventAmount: { type: integer, format: int64, minimum: 0, maximum: 9007199254740991 }
    SubscriptionInvoiceIssuedV1:
      type: object
      required: [foundation_id, agreement_id, invoice_id, issued_on, total_amount, tax_amount]
      properties:
        foundation_id: { $ref: "#/components/schemas/SubscriptionEventID" }
        agreement_id: { $ref: "#/components/schemas/SubscriptionEventID" }
        invoice_id: { $ref: "#/components/schemas/SubscriptionEventID" }
        issued_on: { $ref: "#/components/schemas/SubscriptionEventDay" }
        total_amount: { $ref: "#/components/schemas/SubscriptionEventAmount" }
        tax_amount: { $ref: "#/components/schemas/SubscriptionEventAmount" }
    SubscriptionReceiptPostedV1:
      type: object
      required: [receipt_id, posted_on, amount, applied_amount]
      properties:
        foundation_id: { $ref: "#/components/schemas/SubscriptionEventID" }
        receipt_id: { $ref: "#/components/schemas/SubscriptionEventID" }
        invoice_id: { $ref: "#/components/schemas/SubscriptionEventID" }
        posted_on: { $ref: "#/components/schemas/SubscriptionEventDay" }
        amount: { $ref: "#/components/schemas/SubscriptionEventAmount" }
        applied_amount: { $ref: "#/components/schemas/SubscriptionEventAmount" }
    SubscriptionCreditPostedV1:
      type: object
      required: [foundation_id, invoice_id, adjustment_id, posted_on, amount]
      properties:
        foundation_id: { $ref: "#/components/schemas/SubscriptionEventID" }
        invoice_id: { $ref: "#/components/schemas/SubscriptionEventID" }
        adjustment_id: { $ref: "#/components/schemas/SubscriptionEventID" }
        posted_on: { $ref: "#/components/schemas/SubscriptionEventDay" }
        amount: { $ref: "#/components/schemas/SubscriptionEventAmount" }
    SubscriptionCollectionChangedV1:
      type: object
      required: [foundation_id, agreement_id, effective_on, stage]
      properties:
        foundation_id: { $ref: "#/components/schemas/SubscriptionEventID" }
        agreement_id: { $ref: "#/components/schemas/SubscriptionEventID" }
        effective_on: { $ref: "#/components/schemas/SubscriptionEventDay" }
        stage:
          {
            type: string,
            maxLength: 10,
            enum: [current, grace, read_only, lapsed, tax_hold, disputed],
          }
```

Write through the outbox atomically. Published facts exclude student identity, buyer tax identifiers,
bank/merchant data and contacts. Consumers use `event.Once`.

**Consumed events.** [0006 `entitlement.module_activated` and `entitlement.module_lapsed`](0006-entitlement-and-feature-flags.md#events)
use the exact `ModuleActivatedV1` and `ModuleLapsedV1` owner shapes, including their source effective dates.
Deduplicate by event ID and schedule a scoped meter review for affected open days using the historical entitlement
contract below. Subscription events are hints for reconciliation, never roll-forward cash or invoice evidence.
Claims coming from 0017 and verified effective status back to 0017 use their Go boundary. Do not subscribe to
school merchant events.

### Module contracts

#### Exposed to self-serve onboarding

```go
type SignupEstimateQuery struct {
    CatalogueRevision int32
    StudentCount, UnitCount, TermMonths int32
    ModuleKeys []string
}
type SignupPriceEstimate struct {
    CatalogueRevision int32
    StudentCount, UnitCount, TermMonths int32
    EstimatedMonthlyAmount, EstimatedTermAmount value.Rupiah
    EffectiveOn value.Date
}
type SignupBilling interface {
    PublishedSignupEstimate(ctx context.Context, in SignupEstimateQuery) (SignupPriceEstimate, error)
    BeginSignupConversion(ctx context.Context, tx pgx.Tx, in SignupConversionHandoff) (value.ID, error)
    SignupPaidAgreementState(ctx context.Context, conversionID value.ID) (SignupPaidAgreement, bool, error)
}
```

Reuse `SignupConversionHandoff` and `SignupPaidAgreement` exactly as declared in [0017](0017-self-serve-sign-up.md#module-contracts).
`BeginSignupConversion` checks exact owner/quote/version/units and returns the stable billing reference, without
collecting funds. `SignupPaidAgreementState` returns true only for the accepted effective paid agreement and
funding condition of the same conversion. Call 0017's existing
`RecordSignupPaidAgreement(ctx context.Context, tx pgx.Tx, in SignupPaidAgreement) error` in the verified
effective transition. The 0006 grant and this record use one transaction where supported. A separately retried
handoff must be sourced from the committed effective grant and its same IDs.

#### Exposed to prepaid extras consumers

```go
type ExtrasReservation struct {
    ID value.ID
    ReservedAmount value.Rupiah
    TariffRevision int32
}
type PrepaidExtras interface {
    ReserveExtra(ctx context.Context, featureKey, sourceKey string, quantity int32) (ExtrasReservation, error)
    SettleExtra(ctx context.Context, reservationID value.ID, providerReference string, confirmedAmount value.Rupiah) (value.ID, error)
    ReleaseExtra(ctx context.Context, reservationID value.ID, evidenceID value.ID) error
}
```

The unit scope resolves the debtor from the active agreement. Only an authorised owning-module job may
use its feature key. All result amounts are integers. The confirmed amount cannot exceed the approved
reservation without a new review. Concurrent reservation, capture or release takes the wallet lock
before changing availability. A terminal disposition is exclusive and replayable.

#### Processor adapter

Use the exact [0020 `PaymentGateway` signatures and request/response structs](0020-payment-collection.md#outside-system-adapter),
with adapter instances bound to Cendekia's platform merchant credential and account. Use `Issue`,
`FindInstruction`, `VerifyWebhook`, `Capture`, `Settlement` and `ListChanges` as declared. Set
`GatewayIssueRequest.Channel` to `invoice_va`, `Purpose` to `cendekia_subscription`, `StudentReference`
zero, `Amount` to the corporate due snapshot and `RequestKey` to the immutable instruction. Permit only
bindings with this exact purpose and IDR destination. No refund or payout method is called by 0018.
The implementation can place shared neutral adapter types at the public adapter boundary. The finance
0020 repositories, settlement claims, events and tenant cash accounts are outside that boundary.

Inbound operator documents use a verified console upload in 0004, separately from tenant documents.
For VA evidence, a provider-specific profile fixes signed headers, action, canonical merchant, allowed statuses,
event identity and safe expiry. On a stale event, acknowledge only an exact previously authenticated digest
within approved retained-key policy. A new stale claim requires authenticated inquiry. The 0020 wire format
remains provider-owned. A browser success return never proves a receipt.

#### Module contracts consumed

| Owner                       | Contract or Go signature                                                                                                                                                                                                                                                                                             | Use                                                                          |
| --------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| 0003 auth                   | `Subject(ctx context.Context) (auth.AccountID, bool)`                                                                                                                                                                                                                                                                | Signed caller; actor remains distinct from platform merchant.                |
| 0004 org/document           | `UnitsOfFoundation(ctx context.Context, f org.FoundationID) ([]org.UnitInfo, error)`, `FoundationContacts(ctx context.Context, f org.FoundationID) (org.FoundationContacts, error)`, `ClaimUpload(ctx context.Context, tx pgx.Tx, target *org.UnitID, upload value.ID, purpose string) (document.StoredFile, error)` | Scope and protected corporate evidence.                                      |
| 0005 access                 | `Can(ctx context.Context, permission string, target access.Target) error`                                                                                                                                                                                                                                            | Explicit finance and client scope.                                           |
| 0006 entitlement            | `StudentCap(ctx context.Context, foundation org.FoundationID, on value.Date) (int32, error)`, `State(ctx context.Context, unit org.UnitID, module string, on value.Date) (entitlement.State, error)`                                                                                                                 | Validate quota metadata and operational access, never meter from cap.        |
| 0009 audit                  | `Record(ctx context.Context, tx pgx.Tx, e audit.Entry) error`, `RecordRead(ctx context.Context, r audit.Read) error`                                                                                                                                                                                                 | Atomic change and disclosure audit with the commercial scope addition below. |
| 0017 billing                | `RecordSignupPaidAgreement(ctx context.Context, tx pgx.Tx, in SignupPaidAgreement) error`                                                                                                                                                                                                                            | Verified onboarding completion.                                              |
| 0020 outside-system adapter | `PaymentGateway`, unchanged                                                                                                                                                                                                                                                                                          | Separate merchant verification, VA and reconciliation.                       |

Use the actual document contract
`ClaimUpload(ctx context.Context, tx pgx.Tx, target *org.UnitID, upload value.ID, purpose string) (document.StoredFile, error)`,
`DownloadURL(ctx context.Context, key string) (string, error)`, and
`RenderPDF(ctx context.Context, template string, data any) ([]byte, error)`.
Use nil target and a named guarded billing console evidence purpose for corporate claims. Enforce purpose and
authority before asking for a link. 0004's protected object lifecycle stays in document. Do not issue links to
unverified evidence or scoped data the caller cannot access.

Declarations for subscription billing follow.

- **0005 access (declared in spec 0005).** Seed exact client, corporate machine and console permissions.
  Add `CommercialBillingScope(ctx context.Context, foundation org.FoundationID, units []org.UnitID, action string) error`.
  Verify authority for the complete billed set and separate scoped grant of corporate billing reviewer,
  tax, payer or service capabilities. A support grant or a board title alone is insufficient. Enforce
  maker/checker from console subject and human staff identity.
- **0006 entitlement (declared in spec 0006).** Add
  `BillingCoverageOn(ctx context.Context, unit org.UnitID, on value.Date) (BillingCoverageSnapshot, error)`,
  `ApplyPaidSubscription(ctx context.Context, tx pgx.Tx, in PaidSubscriptionGrant) error` and
  `ApplySubscriptionCollectionStage(ctx context.Context, tx pgx.Tx, in CollectionStageDecision) error`.
  Snapshot returns historical effective features, eligible trial/paid source, state, agreement/activation
  references, cap revision and version of the scoped coverage. Grant consumes stable agreement/transition
  ID, actual scope, prospective dates/cap and approved features. Stage decision uses verified agreement,
  units and modules affected, reason, effective day and idempotent decision ID. It must preserve free core,
  read-only/export rules and existing independent feature guards. Do not extend an expired contract or
  bypass an activation guard. A later approved prospective agreement may supersede prior state.
- **0007 people (declared in spec 0007).** Add
  `ActiveStudentCountOn(ctx context.Context, unit org.UnitID, on value.Date) (ActiveStudentDayCount, error)`.
  This returns count, rule revision, source watermark/known-as-at cutoff and completeness for a scoped end-of-day
  active roster. Define historical status, inclusion, overlap and backdated-correction evidence in people. Return
  aggregate and exception counts only. The existing current foundation count and cap enforcement stay unchanged.
- **0009 audit (declared in spec 0009).** Extend platform audit read/write casing for scoped commercial debtor
  ID and Cendekia merchant service actors. Store billing action, audit attachment category, old/new safe state
  and opaque correlation, without raw accounts, buyer tax identifier values or child data. Existing audit signatures
  remain.
- **0010 numbering (declared in spec 0010).** Add
  `NextBillingNumber(ctx context.Context, tx pgx.Tx, sellerID value.ID, series string, on value.Date) (string, error)`.
  A platform seller-scoped commercial sequence is atomic and append-only, separate from `finance.receipt`.
  Series cover commercial invoice, credit note and receipt, never fiscal identifiers. The series codes and default
  formats (`billing.invoice`, `billing.credit_note`, `billing.receipt`) live in 0010.
- **0015 notifications (declared in spec 0015).** Add
  `EnqueueSubscriptionNotice(ctx context.Context, tx pgx.Tx, in SubscriptionNotice) error` for verified foundation
  billing contact and approved client role inbox. Store event kind, invoice/contract ID and bounded dedupe
  key, with current contact resolution inside the delivery boundary. Templates cover issue, due reminder,
  grace, read-only, lapse and restored access. No attachments or protected tax evidence in notification bodies.
- **0016 client report (declared in spec 0016).** Add
  `FindClientUsageReport(ctx context.Context, foundation org.FoundationID, month string) (value.ID, bool, error)`
  under the existing console report/read scope. Same debtor and month only. Return an opaque report ID
  after verifying existing `billing.client_report.read`. 0016 reports include activity/success metrics and
  cannot replace settled billing evidence or meter quantity. No new reader for the assisted report contents
  is implied.

## Data

The `billing` schema is Cendekia's commercial subledger. It carries `seller_id` and, where applicable,
`foundation_id`, with no tenant default. Enable and force RLS on every commercial table. Named billing console
roles and corporate jobs use narrowly authorised seller/debtor policy. Client projections allow reads only with
complete commercial scope. The designated billing unit and authorised actor can submit VA intents through billing
with the verified foundation correlation. A school finance session cannot post books. Composite FKs include
`seller_id` and applicable `foundation_id`. Protect corporate unattributed receipts under seller scope until
verified attribution. UUIDs are server-issued. Amounts are `bigint`, school days `date`, instants
`timestamptz`, versions `integer NOT NULL DEFAULT 1`.

| Table                                                                               | Columns, constraints and indexes                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | Scoped grants                                                                                |
| ----------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `subscription_account`                                                              | `id uuid PK, seller_id uuid, foundation_id uuid, billing_unit_id uuid, encrypted_debtor_profile_ref bytea, buyer_class text, version, created_at`. Unique seller/foundation and current billing unit. Buyer tax identity and contacts stay in the restricted profile.                                                                                                                                                                                                                                                                                                                                 | Console SELECT/INSERT and controlled fields UPDATE; complete-scope client projection SELECT. |
| `subscription_rate_card`, `subscription_tax_profile`                                | Immutable IDs/revisions, effective intervals, owner decision, signed evidence. Rate lines carry eligible module/bundle, amount, proration and floor terms. Fiscal profile records seller, buyer/collector class, classification, integer DPP/rate/rounding, tax point and evidence prerequisites. No overlapping active revisions for the same rule key.                                                                                                                                                                                                                                              | Finance SELECT, INSERT only; approved estimate projection SELECT.                            |
| `subscription_agreement`                                                            | `id uuid PK, foundation_id uuid, commercial_quote_id uuid, conversion_id uuid NULL, rate_card_id uuid, rate_revision int, tax_profile_id uuid, bill_to_profile_id uuid, contract_evidence_id uuid, term text, starts_on date, ends_on date, student_cap int, initial_funding_rule text, maker_subject uuid, checker_subject uuid NULL, status text, version, created_at`. Unique conversion and quote activation keys. No overlapping effective billing intervals for the same foundation. Child scope tables carry approved unit/module dates. Approval and amendments append in effective versions. | Console SELECT, INSERT and workflow UPDATE; evidence append-only.                            |
| `subscription_meter_day`                                                            | `id uuid PK, foundation_id uuid, unit_id uuid, school_day date, people_count int, cap_snapshot int NULL, people_revision int, roster_watermark text, entitlement_watermark text, feature_keys text[], completeness text, meter_revision int, captured_at`. Unique seller/unit/day/revision. Revised snapshots retain source and reviewer evidence. Index foundation/day/unit/revision.                                                                                                                                                                                                                | System SELECT, INSERT; scoped aggregate projection SELECT.                                   |
| `subscription_usage_slice`                                                          | `id uuid PK, agreement_id uuid, foundation_id uuid, unit_id uuid, month date, module_key text, rate_revision int, student_days int, billable_student_days int, covered_days int, month_days int, net_amount bigint, meter_revision_digest bytea, calculation_version int, created_at`. Unique scoped inputs revision; billed slices immutable. Index foundation/month/id.                                                                                                                                                                                                                             | Finance/system SELECT, INSERT; eligible client projection SELECT.                            |
| `subscription_close` and `subscription_invoice_month`                               | Close `id uuid PK, agreement_id uuid, foundation_id uuid, term text, from_month date, through_month date, input_digest bytea, version, status text, missing_day_count int, invoice_id uuid NULL, created_at`, unique live scope and deterministic final close key. Month evidence unique seller/foundation/agreement/month/close; signed day claims arbitrate any boundary splits.                                                                                                                                                                                                                    | Scoped jobs SELECT, INSERT, workflow UPDATE. Month claim append-only.                        |
| `subscription_invoice`, `subscription_invoice_line`, `subscription_invoice_balance` | Invoice `id uuid PK, agreement_id uuid, close_id uuid, foundation_id uuid, number text, service_from date, service_through date, issued_on date, due_on date, subtotal bigint, dpp bigint, ppn bigint, total bigint, tax_profile_id uuid, tax_point_on date NULL, party_snapshot_id uuid, journal_id uuid, created_at`. Unique seller/number and close. Line stores optional usage slice, immutable rate, aggregate quantity, net/base/tax amounts and kind. Balance stores cumulative paid/credited, balance and revision.                                                                           | Evidence SELECT, INSERT; balance projection UPDATE by scoped posting worker.                 |
| `subscription_billing_period`, `subscription_usage_claim`                           | `id uuid PK, agreement_id uuid, period_index int, starts_on date, ends_on date, invoice_on date, due_on date, frozen_at timestamptz`; unique agreement/period and non-overlapping coverage. Usage claim `seller_id uuid, unit_id uuid, school_day date, charge_key text, close_id uuid, billing_period_id uuid` unique on seller/unit/day/charge. Prevent a duplicate claim across amendments.                                                                                                                                                                                                        | Scoped finance and close jobs, SELECT and INSERT.                                            |
| `subscription_onboarding_credit`                                                    | `id uuid PK, foundation_id uuid, original_invoice_line_id uuid, upgrade_agreement_id uuid, amount bigint, applied_amount bigint, evidence_id uuid, journal_id uuid`; unique original fee line, once across upgrades. Append applications and reversals tied to the same claim.                                                                                                                                                                                                                                                                                                                        | Corporate finance SELECT and INSERT.                                                         |
| `subscription_extras_wallet`, `subscription_extras_entry`                           | Wallet unique seller/debtor, with scoped balance and reserved amount. Entries store wallet, verified funding or supplier cost source, reservation, immutable tariff revision, feature, recognised consumption, release and journal reference. Unique wallet/kind/source, one terminal disposition per reservation. Non-negative integer balances.                                                                                                                                                                                                                                                     | Scoped job and finance SELECT, INSERT and wallet projection UPDATE.                          |
| `subscription_tax_document`                                                         | `id uuid PK, invoice_id uuid, adjustment_id uuid NULL, official_reference_digest bytea, encrypted_official_reference bytea, kind text, tax_point_on date, issue_on date, verified_by uuid, file_evidence_id uuid, supersedes_id uuid NULL, created_at`. Unique applicable seller/reference and append-only replacement chain.                                                                                                                                                                                                                                                                         | Tax console SELECT, INSERT; scoped safe client projection and audited link.                  |
| `subscription_payment_instruction`, `subscription_inbound_event`                    | Intent `id uuid PK, invoice_id uuid, binding_id uuid, version int, amount bigint, invoice_version int, status text, expires_at, instrument_ciphertext bytea NULL, provider_object_digest bytea NULL, created_at`; unique active amount/version and provider object. Ingress holds binding, canonical event key, verified envelope digest, encrypted resource reference and dates, unique binding/event.                                                                                                                                                                                               | Scoped SELECT, INSERT and worker intent UPDATE; event evidence append-only.                  |
| `subscription_receipt`, `subscription_allocation`                                   | Receipt `id uuid PK, foundation_id uuid NULL, invoice_id uuid NULL, kind text, status text, amount bigint, bank_account_id uuid NULL, capture_digest bytea NULL, bank_credit_digest bytea NULL, bank_on date NULL, posted_on date NULL, evidence_id uuid, maker_subject uuid NULL, checker_subject uuid NULL, journal_id uuid NULL, created_at, version`. Canonical bank-credit claim unique seller/account/credit ID across receipts and settlement. Corporate provider capture unique binding/payment. Allocation is immutable receipt/invoice/amount evidence.                                     | Receipt proposal and projection fields mutable by workflow; evidence SELECT, INSERT.         |
| `subscription_settlement`                                                           | `id uuid PK, binding_id uuid, provider_batch_digest bytea, statement_on date, bank_on date NULL, gross bigint, expense bigint, net bigint, bank_credit_evidence_id uuid NULL, journal_id uuid NULL, status text, version, created_at`. Unique corporate binding/batch and incoming bank credit claim. Append batch evidence revisions and unique settled-capture claims.                                                                                                                                                                                                                              | Evidence SELECT, INSERT; scoped settlement status projection UPDATE.                         |
| `subscription_adjustment`                                                           | `id uuid PK, invoice_id uuid, credit_source_id uuid NULL, kind text, net_amount bigint NULL, tax_amount bigint NULL, amount bigint NULL, number text NULL, evidence_id uuid, status text, maker_subject uuid, checker_subject uuid NULL, journal_id uuid NULL, posted_on date NULL, version`. Append line selections and approved results. Customer liabilities use immutable origination and consumption entries, with locked availability projection.                                                                                                                                               | Proposal and status UPDATE; committed financial proof SELECT, INSERT.                        |
| `subscription_collection_decision`, `subscription_notice`                           | Append verified stage, agreement, unit/feature coverage, effective-day, 0006 decision ID and evidence provenance. Unique agreement/decision ID. Notice unique invoice/recipient/stage/date. Store review hold reason and associated invoice authority as versioned protected evidence.                                                                                                                                                                                                                                                                                                                | Scoped jobs SELECT, INSERT; authorised state projection SELECT.                              |
| `corporate_ar_journal`, `corporate_ar_posting`                                      | Journal `id uuid PK, seller_id uuid, source text, source_id uuid, foundation_id uuid NULL, posted_on date, recorded_at, reversal_of uuid NULL, audit_id uuid`; unique seller/source/source ID and one reversal per original. Postings carry account kind, scoped party and exact debit/credit, with a balanced sum. Locked normal-side balance projection prevents negative customer liability and AR. This is a billed-amount control book, including a billed tax control, separate from statutory filing.                                                                                          | SELECT and narrow balanced posting function INSERT; no UPDATE or DELETE of entries.          |
| `idempotency`, `outbox`, `subscription_work`                                        | Existing billing patterns. Bind permanent money keys to corporate scope, command, source and canonical digest. Store durable encrypted provider references only for authoritative inquiry. Work item state covers lease, retry and safe failure code.                                                                                                                                                                                                                                                                                                                                                 | Scoped job/actor actions and transactional outbox grants.                                    |

Migrate additively. Load historical invoices, balances and terms only through a separately accepted reconciliation and
unique historic source, then exclude them from issuance. Preserve signed IDs, amounts and audit data. Store applicable
tax books and original evidence for the legal archive period and place, including the ten-year KUP rule where
applicable, independently of generated link expiration. Support legal holds and audited recovery. [Records and tax](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

## Behaviour

### Contract and daily metering

```mermaid
sequenceDiagram
    actor Finance as Cendekia finance
    participant Billing as Corporate billing
    participant People as Scoped people counts
    participant Ent as Entitlements
    participant PJP as Corporate merchant provider
    participant Bank as Cendekia corporate bank
    Finance->>Billing: Approve signed agreement and pricing
    Billing->>Ent: Schedule eligible paid features and cap
    Billing->>People: Collect aggregate count for closed school day
    Billing->>Ent: Collect historical paid coverage
    Billing->>Billing: Freeze month slices and issue
    Billing->>PJP: Request fixed subscription VA
    PJP-->>Billing: Signed event and confirmed capture
    PJP->>Bank: Settle net
    Billing->>Bank: Match canonical bank evidence
    Billing->>Billing: Post settlement and reconcile AR
    Billing->>Ent: Apply scoped collection or restore decision
```

Independent approval fixes legal debtor, scope, term, rate, authority, effective dates, tax profile and funding
condition. A paid plan may be effective on approved credit terms for invoicing in arrears. A signed advance
condition requires cleared eligible corporate funds and approved fiscal evidence. An actual pre-invoice advance enters the verified corporate funds liability and can be reserved once for the specific initial funding condition. Apply it to the first eligible invoice under the approved workflow and tax timing. No advance VA is issued before a verified invoice exists. No unpaid notice
or synthetic invoice proves an advance. Return canonical 0017 outcome only after approved paid grant and scope
are effective. Cadence changes start at the next unbilled boundary; amendments affect only prospective eligible
dates.

In the `billing.daily_usage` step of 0002's nightly `reconcile` job (00:30 Asia/Jakarta), read the previous closed date's end-of-day count and historical coverage. Store source
cutoff and revisions. Count an eligible active enrolment once per scoped unit, and distinguish effective exits
and intra-foundation transfer continuity from documented dual enrolment. Store the real count and distinct cap
even when actual exceeds cap. Incomplete, suspicious overlap or unsupported coverage enters review; never round
missing data to zero. A provable measured zero is allowed. Retry the same source work or append a verified
correction. Recompute open slices only. Preserve immutable old versions and their financial references.

For each signed rate bucket in each month, sum per-day active seats multiplied by signed monthly rate and approved
commercial factors for eligible days. Divide by the actual count of calendar days in that month and round
once per unit, module and signed rate bucket to whole rupiah using commercial half-up rounding approved in the
contract. No floats, use checked integer numerators and denominators. Include active paid and access-enabled
grace days; exclude trial, out-of-term and read-only/lapsed billing dates in this draft. Report excluded usage
separately. A bundle replaces overlapping priced components for its covered unit/day bucket. Apply an approved
unit-month floor once after discounts, prorated by the union of eligible paid days. Show any floor difference
as a distinct line. Apply the signed term multiplier to the baseline before the floor. Store the multiplier as 9/10, 1/1 or 13/10 and round integer rupiah half-up once per unit-month usage bucket before the floor. The floor is Rp150.000 per eligible unit-month. A cap or a draft calculator price never replaces these inputs.

Example: 100 active Savings seats for 15 of 30 days at the Rp2.500 Pilot rate yield Rp125.000 before tax.
The prorated Rp150.000 monthly unit floor is Rp75.000. Use the actual signed Pilot terms on its invoices.

Freeze metering each month. Issue when the agreement reaches a signed billing boundary, using standard
semester instalments where the agreement specifies them. An initial onboarding or advance invoice can
issue at its separate signed boundary. Lock every covered
foundation/month before issuing and claim each chargeable service slice, even after a rate revision. A repeat close with the same scope and input
returns original invoice IDs. Reserve commercial number, original lines, book journal and audit in one
transaction. Pre-issue amendments supersede draft calculation. Downward correction to issued amounts uses
a credited note. If late evidence shows underbilling, carry the reviewed case to a separately approved future
adjustment; no automatic retroactive charge.

### Signed terms and commercial schedules

The approved rate revision identifies Pilot or commercial provenance. In displayed invoice lines, amounts are unsigned. A line of kind `onboarding_credit` and its tax component subtract from the invoice totals and require an original invoice line ID. Use the Pilot agreement's actual
signed baseline. Apply two-year, one-year and one-semester commercial multipliers only to commercial
pricing. Under the PRD's standard semester instalments the 24-, 12- and 6-month terms have four, two and
one periods respectively. Agreement creation snapshots the signed, ordered billing periods shown to the
payer, with inclusive non-overlapping coverage, issue dates and due dates. The same period cannot be
rescheduled once billed. No month-to-month subscription can be accepted. Validate each close's
`billingPeriodIndex` (zero-based) and metering months against that schedule. An early advance or the
onboarding fee never claims usage twice. A partial first or last semester preserves the actual service
dates and month proration. An upgrade supersedes future coverage only, and monthly usage is claimed per
signed effective slice. When splitting a unit's month between two effective price schedules, calculate
one floor from the union of billable days and allocate the floor difference by covered days,
with any rounding remainder assigned to the latest slice. Operator review is required if schedule
evidence cannot account for all covered days.

### Onboarding and prepaid extras

For a new one-semester agreement, create a one-time Rp1.500.000 onboarding line tied to its agreement,
separate from usage and the floor. On an approved upgrade from that agreement to a longer commercial term, apply that fee as an onboarding credit once
against the upgraded agreement of the same debtor. Lock the original fee line and upgraded agreement,
claim the source line once, and retain the source invoice and remaining credit if the upgraded receivable
is smaller. A reversal uses a compensating entry linked to that claim. Show the onboarding charge and
upgrade credit independently. Finance must approve the tax treatment for both entries before issue.

Extras such as WhatsApp, SMS and AI consume prepaid credits at cost. Verified funds fund a separate
extras balance for the legal debtor via approved receipt allocation to the extras liability. Each extra reserves against the authorised tariff revision, records
confirmed consumption at supplier cost using an idempotent usage reference, and releases unused
reservations. No overdraw, markup, cross-debtor use or transfer into subscription credit. Uncertain
delivery retains its reservation pending reconciliation. Funding and consumption post to corporate books,
and the foundation can reconcile opening, funding, consumption, releases and closing balance in usage.
Owning modules call a scoped billing extras port with approved feature, stable supplier reference and
cost basis. A replay with changed evidence conflicts. Return the stable reservation and settlement ID to
the caller. Unused credits remain a liability; a subscription credit note never draws on them. Use the approved fiscal profile for prepayments and
consumption. [PRD pricing](../../PRD.md)

### PPN and Coretax

Approve fiscal classification and timing before a billing cohort. Tax adviser signs seller/PKP, domestically
taxable SaaS versus any different supply treatment, buyer/collector and statutory DPP, rate, rounding, tax
point, advance and cancellation/credit treatment. Where approved, use the applicable 12% with 11/12 base
calculation and verify against official evidence rather than a global 11% display multiplier. Preserve official
tax base and actual rounded PPN independently of commercial amount and date. Unknown treatment fails closed.
Withholding is separate evidence and does not automatically discharge an invoice. A transaction legally treated as
tax-free, non-taxable or subject to different collection follows only its approved current profile.

Use the applicable Coretax/e-Faktur or DJP-authorised channel under the fiscal operator's credential. Compare
the verified official record to the original debtor, invoice/credit, revised tax point and amount. Attach official
proof, and link replacements or cancellations in a new record. Never amend the historic commercial snapshot in
place. A buyer-specific tax documentation or collection condition remains a hold until authorised proof is
available. BOSP-ready commercial records carry verified purchase/contract references, supply period, billable
items and legal party/tax fields, without implying use of BOSP is permitted for every customer.
[PPN rule](https://jdih.kemenkeu.go.id/dok/pmk-131-tahun-2024/summary) · [DJP Coretax](https://www.pajak.go.id/id/coretaxpedia/cara-membuat-faktur) · [Procurement](../architecture/external-systems.md#siplah)

### Corporate cash and corrections

```mermaid
stateDiagram-v2
    [*] --> Issued
    Issued --> PartPaid: verified partial allocation
    Issued --> Paid: verified invoice fully covered
    Issued --> Credited: full approved credit
    PartPaid --> Paid: remaining balance covered
    PartPaid --> Credited: full credit with liability remainder
    Paid --> Credited: full approved credit note
    PartPaid --> Issued: approved correction restores due
    Paid --> PartPaid: approved correction restores partial due
    Paid --> Issued: approved correction restores full due
```

Prepare one fixed VA for the current business invoice revision and open balance, then issue outside DB locks.
Recover provider truth by the same stable intent key after timeout. Hide a stale amount on read and require a
new instruction; never trust provider return navigation as proof. The corporate ingress verifies raw signature,
environment, merchant identity, supported event key and freshness before durable acknowledgement. Authenticate
inquiry independently of callback bodies. Deduplicate canonical corporate capture independent of provider
event retries. Replay after a confirmed final result cannot downgrade a receipt.

Direct bank proof contains identity, date, original reference and exact corporate amount, checked
against the receiving corporate account. Payer-provided evidence alone cannot close AR. A verified incoming
fund with unknown payer is an unattributed liability; identify the actual account through independently
reviewed evidence before it can be applied. For a verified known customer allocate the open amount and preserve
partial/excess cash separately. A reserved bank credit may be either a direct receipt or a corporate gateway
settlement proof, never both. Match provider gross, documented merchant expense and net against one canonical
bank credit and immutable capture claims. Equal amounts without attributable proof, a split or negative settlement,
unconfirmed refunds and unknown fees remain review cases. Journal dates are the open Cendekia corporate close
date, with external bank and provider dates stored separately.

| Corporate fact                 | Debit                                                              | Credit                                                         |
| ------------------------------ | ------------------------------------------------------------------ | -------------------------------------------------------------- |
| Commercial invoice             | Corporate trade receivable gross                                   | Billed-services control net plus applicable billed tax control |
| Direct confirmed funds         | Corporate bank gross                                               | Applied AR plus unapplied receipt liability for remainder      |
| Confirmed corporate VA         | Corporate provider clearing gross                                  | Applied AR plus unapplied receipt liability for remainder      |
| Verified VA settlement         | Corporate bank net and actual processor expense                    | Corporate provider clearing gross                              |
| Approved credit note           | Billed-services control and eligible billed tax control adjustment | Open AR first, customer credit liability for any excess        |
| Apply verified existing credit | Scoped customer liability                                          | Same debtor's AR                                               |
| Genuine posting correction     | Exact original credits                                             | Exact original debits linked to original journal               |

Reconcile corporate AR against commercial due, bank proof against direct receipts and settlements, provider
clearing against captures not yet settled, and prepaid/unapplied liability against its outstanding evidence.
No tenant ledger entry, school instrument or guardian receipt participates. Billed-services and billed tax
control are exported to the approved corporate accounting process. Revenue recognition and tax remittance
remain outside the operational book.

A credit note caps eligible pre-tax line reductions to the remaining original amount after earlier credits.
Compute associated fiscal change from the applicable approved rule and evidence. Apply to open due first. If
the amount exceeds the open due, carry it as the same debtor's earmarked credit, not as a negative invoice.
Apply verified prepaid funds only with approved proof that any advance tax treatment has been handled.
Correct a mistaken payment by a separate maker-checked reversal from the original receipt, with authoritative
bank or provider proof, only after associated consumption and settlement constraints are satisfied. Preserve
its number and canonical key. A complex settled reversal outside the approved path remains in corporate
accounting review and does not invent a bank movement.

Lock account and agreement, period or invoice balance, canonical receipt/credit and book sources in stable
order. No outside inquiry inside posting locks. Ledger, allocation, credit/evidence result, activity log and
outbox commit together, and exact authorised replay checks effective scope before returning the prior result.
If a failure leaves durable provider proof without a journal, process the same business ID on retry.

### Dunning and paid activation

```mermaid
stateDiagram-v2
    [*] --> Current
    Current --> Grace: collectible amount past due
    Grace --> ReadOnly: grace deadline
    ReadOnly --> Lapsed: suspension deadline
    Grace --> Current: verified due cleared
    ReadOnly --> Current: approved active restoration
    Lapsed --> Current: valid paid grant
    Grace --> Disputed: approved hold
    ReadOnly --> Disputed: approved hold
    Disputed --> Grace: hold clears during grace
    Disputed --> ReadOnly: hold clears during read only
    Disputed --> Lapsed: hold clears after lapse date
    Disputed --> Current: no collectible amount remains
```

Default signed terms proposed for review: due date as stated in the agreement, pre-due notice three days
before, D+1 through D+7 grace, D+8 through D+14 read-only, D+15 lapse. Dates use Asia/Jakarta. The `billing.invoice_reminders` step of 0002's nightly
`reconcile` job sends the notices and applies the transitions for deadlines that passed; reads check the deadlines
too, so a late step never extends access.
Apply the severity from all active, positive, undisputed due invoices for affected grants, not from one late
notice or payment acknowledgement. Apply 0006 read-only first and preserve historical reads and export after
lapse. Always keep billing status and allowed payment paths accessible when only a paid school module lapses.
Core and independent lawful availability stay under their own rules. Notices and collection decisions are
idempotent by source and effective day. Initial collection hold causes are required fiscal evidence, credible commercial dispute, or unverified attribution awaiting independent evidence. Staff holds require independent approval, record a review due date and stay visible until a verified release. At a review deadline enqueue escalation; never suspend based only on expiry of the review deadline while the dispute is unresolved. Do not pause collection because a user uploaded proof.
Resolve held overdue evidence through finance without reusing unaffected entitlements.

On verified clearance restore only still-effective approved scope and if other eligible due does not block it.
A completed 0017 payment handoff updates canonical effective start and status from 0006. Lapsed days never bill
retroactively. If merchant issue is disabled, drain previously verified order evidence and posted liabilities
under guarded scope without creating new VA instructions. Continue protected read, corporate reconciliation
and approved corrections and export according to policy.

## Threat model

Assets include signed rates, aggregate usage evidence, buyer fiscal documents, corporate bank proof, AR
journals and entitlement transitions. Actors include corporate finance, tax operators, authorised foundation
viewers, system workers, provider service principals and untrusted callers.

| Abuse or failure                                                        | Control                                                                                                     |
| ----------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| Retrospective Pilot rate switch, excessive meter or duplicate invoice   | Immutable signed revision, aggregate source cutoffs, unique month claims and independent contract approval. |
| Board or unit staff exposes unrelated commercial data                   | Full commercial scope and explicit fiscal role, not just one-unit membership.                               |
| Fake provider notification, bank slip or replay closes receivable twice | Dedicated merchant signature/inquiry, independent bank review and permanent canonical claims.               |
| Corporate capture pollutes school custody                               | Separate provider binding, event route, book schema, role and canonical evidence.                           |
| Maker fabricates a credit or tax exemption                              | Distinct reviewer, original line cap, approved tax profile and verified official links.                     |
| Unpaid or disputed invoice suspends unrelated modules                   | Scope-specific effective 0006 decisions, bounded documented holds, free core and export protection.         |
| Failed posting leaves a paid display or activates paid access           | Atomic book, audit and outbox, verified 0006 grant and 0017 handoff.                                        |
| Billing usage or PDF discloses pupil data or taxpayer evidence          | Only aggregates cross people boundary, least privilege publication and disclosure audit.                    |

## Acceptance Criteria

### AC-001: C1 happy path: contract-period corporate invoice

Covers: FR-001, FR-003, FR-004, FR-005, FR-014, BR-001, BR-002, BR-006, UX-001

Given a signed two-year agreement with semester billing with two approved units and cleared source evidence, When the close runs, Then one foundation invoice contains the frozen unit and module lines, eligible counts, due date and validated tax components. The complete-scope payer sees it and the units' separate school balance sheets are unchanged.

### AC-002: C2 validation: unsigned Pilot rate and term conflict

Covers: FR-001, FR-004, FR-005, BR-001, BR-003

Given a signed Pilot rate of Rp2.500, When a user tries to substitute a different price or bypass the contracted issue boundary, Then issuance is refused and the signed agreement and its prior invoice remain intact. A quote offering a monthly subscription is invalid.

### AC-003: C6 money and limits: monthly proration and floor

Covers: FR-003, FR-004, FR-005, BR-002, BR-003, BR-007, UX-001

Given 100 active seats for 15 of 30 days at the Pilot rate of Rp2.500, When the close calculates usage, Then usage is Rp125.000 and exceeds the prorated Rp75.000 floor. Leap months, mid-month activation, bundle overlap, grace and read-only days follow the same rules and do not bill a student-day twice.

### AC-004: C2 validation: real count differs from agreed cap

Covers: FR-003, FR-004, FR-005, BR-002, BR-003, BR-008

Given a cap of 500, a complete count of 425, a missing day and a suspicious duplicated transfer record, When metering runs, Then the source count is 425 rather than 500, and the incomplete or ambiguous days stop automatic issue instead of becoming zero or duplicates.

### AC-005: C4 tenancy: invoice, VA and reports need complete scope

Covers: FR-005, FR-007, FR-010, FR-011, FR-014, FR-015, BR-004, BR-006, BR-008

Given a foundation invoice for two units, a role authorised only for one unit and calls from another foundation, When those actors query the invoice, tax file, usage report or attempt VA creation using known IDs, Then it returns scoped 403/404 without revealing invoice amount or existence beyond the caller's rights. SQL policy tests prove a tenant cannot write corporate books.

### AC-006: C3 permission: independent commercial approver

Covers: FR-001, FR-006, FR-008, FR-009, FR-011, FR-013, FR-015, BR-006, UX-002

Given a maker also has a second login or ordinary support permission, When the same staff person tries to approve their own agreement, receipt, notice hold or credit, Then the action fails and creates no journal, access change or approved fiscal status. An assigned tax operator can only use their fiscal capability.

### AC-007: C5 concurrency: close retry and immutable history

Covers: FR-003, FR-004, FR-005, FR-015, BR-001, BR-005, NFR-002

Given two close requests and a crash after invoice number reservation, When workers retry the same foundation months, Then one invoice/number and journal commit after recovery, and a different term cannot claim those months. A later roster correction appends evidence and does not overwrite issued amounts.

### AC-008: C2 validation: missing approved fiscal classification

Covers: FR-005, FR-006, FR-007, FR-008, FR-013, BR-003, BR-007

Given a yayasan buyer, an unresolved PKP/collector status, a stale tax profile or fiscal document for a different buyer, When finance issues or links official evidence, Then no invoice or credit posts with guessed PPN, no wrong official document is exposed, and a required tax hold prevents dunning. A verified replacement links the original with preserved history.

### AC-009: C6 money and limits: approved PPN illustration

Covers: FR-005, FR-006, FR-007, FR-008, BR-003, UX-002

Given approved ordinary taxable treatment for a Rp1.200.000 net service under the applicable 12% × 11/12 profile, When corporate billing issues and records verified official evidence, Then DPP Rp1.100.000, PPN Rp132.000 and total Rp1.332.000 are separate whole-rupiah fields, and the commercial number is independent from Coretax. Different approved profile terms take their own values rather than assuming that example.

### AC-010: C10 weakness: corporate VA issuance retry

Covers: FR-010, FR-011, FR-012, FR-015, FR-016, BR-004, BR-005, UX-001, UX-003

Given a corporate VA request whose provider response is lost, When retry uses the same key and checks provider data, Then the system returns the same verified intent or pending without duplicate VAs. An unauthenticated redirect or school-merchant webhook cannot record Cendekia income or open another customer's billing account.

### AC-011: C5 concurrency: corporate replay and settlement

Covers: FR-010, FR-011, FR-012, FR-015, BR-004, BR-005, NFR-002

Given callback, polling and manual bank proof for one corporate capture and remittance, When concurrent workers process them, Then exactly one gross capture and one net settlement post with documented expense. A reused bank credit, altered signed payload or mismatch in processor expense creates review, without double credit or changing the original allocation.

### AC-012: C6 money and limits: part payment, excess and unattributed cash

Covers: FR-009, FR-011, FR-012, FR-015, BR-003, BR-004, BR-005

Given a Rp150.000 invoice, verified transfers of Rp100.000 then Rp70.000, and a separate real incoming transfer with unknown payer, When finance confirms them, Then the first invoice has Rp50.000 due after the first receipt and zero after the second, its owner has Rp20.000 of credit, and the unknown fund remains an unattributed corporate liability rather than payment to any school. Approved attribution consumes only that real liability and books no second cash.

### AC-013: C6 money and limits: credit without negative receivable

Covers: FR-006, FR-007, FR-008, FR-009, FR-015, BR-003, BR-005, BR-006

Given a paid or partially paid invoice with a verified original taxable line, When an independently approved credit reduces it, Then only the remaining open amount reduces AR and excess is the same debtor's liability. Credit above the remaining original line, a second use of prepaid balance, different recipient, or wrong tax adjustment evidence is refused.

### AC-014: C8 notice: reminders and holds

Covers: FR-006, FR-013, FR-014, FR-015, BR-006, BR-007, UX-002

Given an unpaid valid invoice, an approved tax hold and a separate disputed invoice, When the reminder worker repeats and an unauthorised reviewer tries to change a hold, Then only the unheld collectible obligation drives notices or access, each eligible reminder reaches the verified contact once, and a stale hold deadline requests review without suspending a still-disputed payer.

### AC-015: C9 entitlement: grace then read-only, lapse and restoration

Covers: FR-002, FR-013, FR-014, FR-016, BR-001, BR-006, BR-007, UX-001, UX-002

Given defaults and an undisputed unpaid amount due on day D, When the date reaches D+1, D+8 and D+15, Then affected paid modules are respectively in grace, read-only and lapsed with history/export preserved. When cleared funds arrive in an effective eligible agreement, Then 0006 may restore prospectively. Core, unaffiliated units and expired agreements never gain or lose unrelated rights.

### AC-016: C7 audit: signed book and fiscal disclosure

Covers: FR-001, FR-007, FR-008, FR-009, FR-011, FR-012, FR-014, FR-015, BR-004, BR-005, BR-008

Given an invoice, verified transfer, approved credit and fiscal download, When the scoped actors commit or read them, Then append-only corporate journals, links and audit records identify scope, action and evidence without student or taxpayer identifier leakage. Failure to commit required audit yields no journal or protected download.

### AC-017: C11 reports and export: scoped link to 0016

Covers: FR-003, FR-004, FR-005, FR-014, FR-015, BR-006, BR-008, UX-001, UX-002

Given a same-foundation/month 0016 report and a second report from another foundation, When a console financial viewer with 0016 read opens billing, Then only their approved report reference links correctly and usage totals still come from the frozen financial input. A client invoice PDF contains billed lines, due/tax status and no protected assisted metrics or child data.

### AC-018: C10 dependency failure: missing official artifacts and replay

Covers: FR-003, FR-005, FR-006, FR-007, FR-010, FR-011, FR-012, FR-015, FR-016, NFR-002, UX-003

Given a bank evidence failure, lost close response or unavailable renderer/Coretax proof, When finance retries authorized work, Then the same source key yields at most one commercial result, pending status remains visible, and proof is not fabricated. Authorized pre-existing verified money remains recoverable while the billing launch flag is paused.

### AC-019: C5 concurrency: 0017 paid handoff

Covers: FR-001, FR-002, FR-005, FR-013, FR-015, FR-016, BR-001, BR-005

Given a verified trial with quote and exact scope, simultaneous handoff retries, and a subsequent failed or effective grant, When 0018 handles them, Then one offer and at most one effective agreement bind to the conversion. An incorrect foundation, stale quote or rotated unit set cannot activate paid. On a failed grant the original trial remains until its normal expiry.

### AC-020: C12 usability and performance: billing work at scale

Covers: FR-003, FR-005, FR-010, FR-013, FR-014, NFR-001, NFR-003, UX-001, UX-002, UX-003

Given the specified staging workload and an authorised operator using keyboard, screen reader, 360 CSS pixels and
200% zoom, When they review usage, invoice and payment state, Then headings, statuses, due and amount are
readable in Indonesian, retry preserves the safe command key and the close, list and small-PDF p95 budgets hold.

### AC-023: C6 money and limits: onboarding credit and extras funding

Covers: FR-017, FR-018
Given a one-semester agreement at ×1.3, a paid onboarding line and an approved one-year upgrade at ×1.0,
When upgrade and extra consumption commands are replayed, Then exactly one Rp1.500.000 linked credit
and one at-cost debit post, and an extra with insufficient prepaid funds never creates a debit.

## Stories

| Story    | Title                                                                   | Delivers                                              | Depends on                       | Size |
| -------- | ----------------------------------------------------------------------- | ----------------------------------------------------- | -------------------------------- | ---- |
| ST-25.0  | Contract: corporate billing routes with 501 responses                   | Contract, AC-002, AC-005 request boundaries           | —                                | S    |
| ST-25.1  | Backend: seller book, protected scopes and approval                     | AC-005, AC-006, AC-016                                | ST-25.0, 0005 and 0009 additions | M    |
| ST-25.2  | Backend: agreement, quote, 0017 and 0006 transition                     | AC-001, AC-002, AC-006, AC-019                        | ST-25.1, 0006 addition           | M    |
| ST-25.3  | Backend: scoped daily counts, calculation and contract-period close     | AC-001–AC-004, AC-007, AC-020                         | ST-25.2, 0007 and 0010 additions | M    |
| ST-25.4  | Backend: fiscal gate, official evidence and PDF                         | AC-008, AC-009, AC-017, AC-018                        | ST-25.3, approved tax profile    | M    |
| ST-25.5  | Backend: corporate VA, verified ingress and capture                     | AC-010, AC-011, AC-018                                | ST-25.1, 0020 shared adapter     | M    |
| ST-25.6  | Backend: corporate bank evidence, receipts and settlement               | AC-006, AC-011, AC-012, AC-016                        | ST-25.5                          | M    |
| ST-25.7  | Backend: credit notes, liability consumption and authorised corrections | AC-006, AC-013, AC-016, AC-023                        | ST-25.4, ST-25.6                 | M    |
| ST-25.8  | Backend: notices, hold, dunning and prospective restore                 | AC-006, AC-014, AC-015, AC-019                        | ST-25.2, ST-25.6, 0015 addition  | M    |
| ST-25.9  | Backend: aggregate report and scoped 0016 metadata                      | AC-005, AC-017                                        | ST-25.3, 0016 report reference   | S    |
| ST-25.10 | Web: client commercial usage, invoice and payment                       | AC-001, AC-005, AC-010, AC-015, AC-020                | ST-25.0                          | M    |
| ST-25.11 | Console: contracts, meter, ledger review and dunning                    | AC-006–AC-009, AC-012–AC-018, AC-020                  | ST-25.0                          | M    |
| ST-25.12 | Staging: metering shadow close and bank/tax/dunning rehearsal           | AC-002, AC-007, AC-009, AC-011, AC-015, AC-018–AC-020 | ST-25.3–ST-25.11                 | S    |

## Rollout

Use `billing.subscription_billing` as the launch control. Keep issue, corporate VA activation and dunning writes
dark while validating approved terms and test merchant scope. Run one synthetic month with start/stop changes,
one signed semester fixture and separately verified tax, credit and restoration flows. Shadow compare the real
approved first agreement to its historical roster/day cutoffs, historical cutover, 0016 reports and corporate bank.
Enable only reviewed agreements and tax profiles. Retain issued invoices and their signed terms.
Pause issuance or instructions for payment/accounting incidents. Keep authoritative read, drain and reconciliation
for earlier corporate transactions, with existing entitlement and data exit protections.

## Open Questions

- [BLOCKING] Which approved rate-card revision, signed payment dates, advance arrangements, discount composition and dunning periods apply to the first commercial cohort? Fariz approves evidence before quoting or issuing. Decides: Fariz. By: before ST-25.2 issues a real quote. Meanwhile ST-25.0 models rate cards, dates and dunning periods as versioned data with the defaults in Behaviour.
- [BLOCKING] What are the seller's PKP/PMSE and SaaS PPN classification, applicable buyer/collector and withholding treatment, tax points for signed instalments and prepaid amounts, official Coretax/e-Faktur adjustments, rounding and retention? Obtain Indonesian tax adviser approval and the fiscal workflow before taxable issue. Decides: Fariz on the advice of an Indonesian tax adviser he appoints. By: before ST-25.4 starts (it can stop that backend story). Meanwhile ST-25.0 carries the tax profile as an approved, versioned record and the fiscal gate refuses issue while none is approved.
- [BLOCKING] Which authorised provider and independent Cendekia merchant and bank identities supply signed inquiries, canonical credit/settlement proof and net fees, and who approves corporate AR/accounting reconciliation, opening balances and public procurement invoice requirements? Do not reuse a unit's merchant or deploy unsupported settlement. Decides: Fariz. By: before ST-25.5 connects to a live provider. Meanwhile ST-25.0 uses 0020's provider-neutral adapter port and a sandbox fixture.
- [NON-BLOCKING] Which supplier feeds substantiate landed cost for prepaid extras? Default assumed: use an approved dated tariff revision and verified usage reference; block an extra if cost or funds are unavailable.

## Changes

- 2026-12-05: Corrected Pilot pricing and signed terms, added the unit-month floor, onboarding credit and at-cost prepaid extras.

- 2026-12-05: Drafted EP-25 agreements, student-day metering, signed-period issue, Coretax evidence, Cendekia collections, credits, dunning and 0017 conversion.

- 6 December 2026: declared contracts requested by later specs (0005, 0006, 0007, 0009, 0010, 0015, 0016).
- 2026-12-07: daily metering runs as the `billing.daily_usage` step of 0002's `reconcile` job at 00:30, not at 02:00 (the restore-drill slot); reminders as the `billing.invoice_reminders` step ([ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Scheduler jobs).
- 2026-12-07: billing number series and their default formats are declared in 0010 (ADR 0020 Numbering formats).
- 2026-12-07: FR-030 and FR-031 renumbered FR-017 and FR-018 and moved before the UX requirements (ADR 0020 Review fixes).
- 2026-12-07: each BLOCKING question names who decides, by when, and what the contract story assumes meanwhile.
- 2026-12-07: Summary for approval added.

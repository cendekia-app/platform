# 0020. Payment collection

Status: Adopted for build under Fariz's delegation, 2026-12-26; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.3.0
Epics: EP-27
Modules: finance, importer, org, document, auth, access, privacy, entitlement, audit, notify, engines/ledger, apps/backend/adapters, apps/frontend/web
Depends on: 0019 (fee charges, allocations, receipts and confirmed-payment port), 0003 (identity), 0004 (scope and upload), 0005 (permissions), 0006 (entitlement), 0007 (students), 0008 (proposed bank import), 0009 (audit and proposed child authority), 0011 (ledger and proposed kinds), 0012 (posting calendar and custody), 0015 (proposed staff notice), 0001 (optional savings top-up only)
Updated: 2026-12-27

## Objective

A treasurer can import transfers from the school bank, review possible bills and issue receipts without a provider. A guardian can pay an authorised school bill by virtual account (VA) or invoice-specific dynamic QRIS into the school's provider arrangement, see whether the school recorded it, and open the numbered receipt. A treasurer can prove the path from verified provider credit to invoice allocation or suspense, provider settlement and the school's bank statement. At the first live unit, every provider-paid reference must resolve to one capture or a named exception, and every batch marked reconciled must explain every rupiah of gross receipts, refunds, provider fees and bank credit.

## Evidence and assumptions

- Bank payment products can identify either the payer or a particular bill. The acquiring provider controls merchant opening, channel capabilities and settlement. A unit runs under its own verified destination and capability profile even where its _yayasan_ (foundation) negotiates the commercial agreement. [Payment rails and examples](../architecture/external-systems.md#banks-virtual-accounts-qris-and-gateways)
- From 1 October 2026, education QRIS has a merchant discount rate (MDR) of zero through Rp100.000 inclusive and 0.6% above it. See the [17 August announcement](https://www.bi.go.id/id/publikasi/ruang-media/news-release/Pages/sp_2815926.aspx) and [19 October table](https://www.bi.go.id/id/publikasi/ruang-media/cerita-bi/Pages/mdr-qris.aspx). The merchant bears the MDR. Confirm categorisation, effective schedule, rounding and other provider charges against the PJP agreement. Use Bank Indonesia's payment-industry rules and applicable SNAP requirements when selecting a _Penyedia Jasa Pembayaran_ (PJP, payment service provider). [BI QRIS and MDR](https://www.bi.go.id/id/fungsi-utama/sistem-pembayaran/ritel/kanal-layanan/qris/default.aspx) · [BI payment industry](https://www.bi.go.id/id/publikasi/peraturan/pages/pbi_102025.aspx) · [BI SNAP](https://www.bi.go.id/en/layanan/standar/snap/default.aspx)
- 0019 owns the public-unit compulsory-fee block, lawful private plans, _tahun ajaran_ (school year) and receipt numbering. A private _madrasah_ (Islamic school) and a _sekolah_ (school) can have different authority within one foundation. School years usually run July to June with two semesters. Payment eligibility uses 0019's actual unit and invoice dates. A payment in a later semester still applies to the original invoice when authority permits it. Dapodik and EMIS numbers belong to official matching workflows and are never payment credentials. [Finance and child data rules](../architecture/external-systems.md#5-regulations-and-required-spec-coverage) · [Calendars and unit practice](../architecture/external-systems.md#6-field-practices-the-specs-must-model) · [Identifiers](../architecture/external-systems.md#4-identifiers)
- The school issues the _kuitansi_ (receipt) for a recorded allocation. A bank confirmation, QR scan or screenshot proves neither Cendekia recorded an invoice payment nor the provider settled it. [Receipt and settlement evidence](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- The first provider must support authenticated enquiries, signed callbacks with stable identifiers, and documented settlement and refund evidence. Launch assumes one configured provider per unit, one unambiguous merchant account per unit and environment, and one bank credit per positive net settlement batch. The provider and bank formats remain subject to approval.

### Field evidence and first release

Checked 26 December 2026. Dates below are publication dates or school years where supplied. Provider and
bookkeeping guides apply across school years.

- [SMA Hang Tuah 5](https://smahangtuah5.sch.id/keuangan/) (2025/26) asks families to send proof to the treasurer.
  [SIT Nurul Fikri](https://ppdb.nurulfikri.sch.id/file/Daul.pdf) (undated) asks them to keep the ATM slip.
  [Southland Boys' High School](https://www.sbhs.school.nz/fees-and-finance) (undated, New Zealand) asks for a payment purpose.
  A slip helps the school find the right bill. Only a verified incoming credit can pay it.
- [Zoho Books](https://www.zoho.com/us/books/help/banking/matching-transactions.html) separates suggestions from matches.
  [QuickBooks](https://quickbooks.intuit.com/learn-support/en-us/help-article/bank-feeds/match-online-bank-transactions-quickbooks-online/L6qyw0PvP_US_en_US)
  lets staff find another match. [Wave](https://support.waveapps.com/hc/en-us/articles/115000423886-Resolve-duplicate-transactions-imported-from-your-bank)
  documents duplicate imports after manual entry. These undated guides inform the queue, explicit choice and shared credit claim.
- [Xendit](https://www.xendit.co/id/company/xendit-licenses-2/) (28 August 2026) distinguishes
  [one-time and reusable VAs](https://docs.xendit.co/docs/migrate-direct-per-method-apis-to-v3) and
  [channel-specific settlement timing](https://docs.xendit.co/docs/settlements-overview).
  [Midtrans](https://midtrans.com/id/keamanan) documents [signed notifications and status enquiries](https://docs.midtrans.com/docs/https-notification-webhooks).
  Its [regular merchant FAQ](https://docs.midtrans.com/docs/what-is-the-applicable-transaction-fee-for-qris) does not set the education tariff.
  Both providers report BI licensing. Verify merchant eligibility and terms with the selected provider before rollout.
- The following scope governs the earlier draft below. Deliver direct credits first, then invoice-specific VA and dynamic
  QRIS with a local stand-in, then settlement and unapplied refunds, then reconciliation. Defer reusable pupil VAs
  (ambiguous allocation), savings top-ups (different custody), applied refunds (no approved return contract) and
  provider-specific bank formats (no verified samples). Their draft contracts, including FR-017 and AC-019, remain
  design notes only. The proposed 0019 confirmation port is absent. Finance owns both flows and can reuse its locked
  allocation and receipt transaction. Keep production rails off until the school and provider sign off.

### Invoice payments in the local provider trial

This section replaces the draft wire details and asynchronous enquiry design below for the stand-in only.
No real merchant or payment credential works in the trial. There is no provider in the production wiring.

- Checked 26 December 2026. [SIT Nurul Fikri](https://ppdb.nurulfikri.sch.id/tata_cara_bayar_spp)
  (2026/27) has families enter a VA and amount. [Insan Kamil](https://www.insankamil.sch.id/informasi/smart-billing)
  (undated) uses a recurring pupil number. Show a copyable account and payee, keep pupil numbers out of new references.
- [School Bytes at Farrer](https://www.farrer.nsw.edu.au/student-and-parent-support/student-accounts/) (undated)
  and [QParents at Sunshine Beach](https://sunshinebeachhigh.eq.edu.au/support-and-resources/payments)
  (12 December 2025) allow part payment. [Compass at Somerville](https://www.somervillesc.vic.edu.au/wp-content/uploads/2026/02/Invoice_SAMPLE-Y7.pdf)
  (Year 7 example) shows the remaining balance and a receipt. Keep both visible after payment.
- [Xendit QRIS](https://docs.xendit.co/docs/qris) and [Midtrans VA](https://docs.midtrans.com/docs/coreapi-core-api-bank-transfer-integration)
  document different expiry conventions. Display the actual provider deadline. Uji coba identifiers and QR symbols
  have no value outside the stand-in. Never send a pupil name, identity or school memo to the payment adapter.

FR-021 and UX-005. In the family portal the guardian opens one child's bills, checks the balance, and chooses VA or
QRIS. Show the school merchant, amount and local expiry with an accessible alternative to scanning. Refresh the
status from the server. A verified allocation opens a numbered school receipt. A browser action cannot mark a bill
paid. A school without an active private fee rule, approved school bank destination and enabled provider cannot issue.
Check the child afresh via X-Child-ID for every read, issuance and replay, with no staff, pupil or foundation override.
Family responses are private and audit is required. Staff never read a VA or QR through the capture list.

FR-022. Use an opaque instruction ID as the provider request key and one economic credit per provider payment ID.
A VA permits a part payment. Apply at most the original unpaid amount and the current balance, whichever is lower.
A fixed QR must pay its exact quoted amount. A second payment, an expired instruction at provider receipt time,
changed QR balance, inactive entitlement, withdrawn authority or missing billing permission leaves money in suspense.
Before applying even a partial VA payment, reserve the full amount of this pupil's receipts awaiting replacement
after a billing error across all their bills. If the proposed allocation would leave too little due, record the
entire new payment in gateway suspense as unavailable. Issue no receipt. A repeat uses the same capture.
A delayed notification of an on-time credit can still pay. Use the first open posting day and keep the actual instant.
On a verified credit debit fee clearing and credit gateway suspense. On application debit that suspense and credit
the pupil receivable. Reuse 0019 for the receipt and allocations. A desk correction cannot reverse an online payment.

FR-023. The signed event from the in-process stand-in is its authoritative payment record. Check the binding, raw
bytes, freshness, IDR, instruction identity and quoted terms before applying any payment. A repeat with changed facts
leaves the first event unchanged and records a discrepancy. An invalid signature or merchant creates nothing.
Return success only after the atomic evidence, audit and postings commit. On storage failure the provider must retry.
For an external provider retain the draft inbox, authenticated enquiry, key rotation and durable dispatch requirements.
The stand-in has no network or external side effect. It can reproduce a lost instruction by its request ID.

| Operation                   | Method and path under finance                          | Access and result                                                                 |
| --------------------------- | ------------------------------------------------------ | --------------------------------------------------------------------------------- |
| getChildBills               | GET /family/bills                                      | Guardian, family scope, bills and receipt summaries for this child                |
| createCollectionInstruction | POST /collection-instructions                          | Guardian, Idempotency-Key, invoiceId, version and channel, instruction and expiry |
| getCollectionInstruction    | GET /collection-instructions/{collectionInstructionId} | Guardian, same child, status and any applied receipt                              |
| receiveCollectionWebhook    | POST /gateway-webhooks/{collectionBindingId}           | Provider signature over a bounded event, 204 after commit                         |
| listGatewayPayments         | GET /gateway-payments                                  | Treasurer or principal, gross, applied, held and reason                           |

A missing child or target returns 404. Use existing 0019 titles for denied access, stale version and reused key.
An invalid signature returns 401 "Pemberitahuan pembayaran tidak sah". Unavailable issuance returns 503
"Petunjuk pembayaran belum tersedia. Coba lagi". History stays available on lapse. Issuance and application
require finance.fees and finance.online_payments. Guardian views require finance.guardian_fee_web.

AC-024 supersedes AC-008 for per-invoice VA. A part payment issues a receipt for its share only. Overpayment leaves
exact excess for review. A second event for the same payment cannot allocate it again. A conflicting signed event
must leave the journal unchanged. A QR amount mismatch never creates a receipt. The no-network trial tests
AC-001–007, AC-017–018 and AC-020–021 with this scope. External delivery and performance remain rollout gates.

### School settlement and return of excess in the local trial

The following trial contract takes precedence over draft payout and refund wire formats below. Checked on
26 December 2026 for 2026/27. [Xendit transaction reports](https://docs.xendit.co/docs/transactions-report)
show the gross amount, fees, taxes and net. [Stripe payout reconciliation](https://docs.stripe.com/reports/payout-reconciliation)
and [Midtrans reports](https://docs.midtrans.com/docs/transactions-page-reporting-operations) distinguish a provider
record from a bank deposit or a completed refund. The treasurer needs the specific line in the school's statement.
The principal needs the reason, the original channel, the amount still available and who made the request.
The school handles the actual refund with its provider. No Cendekia command instructs a transfer.

FR-024. The trial provider supplies a verified report for its own binding, IDR and school day. An immutable
batch names the provider payments, documented cost per payment including any tax, completed refunds withheld,
net amount, school bank, date and bank reference. Only match a unique imported credit with the exact bank,
reference digest, date and amount. Accept either arrival order. The first provider instruction dedicates its
bank to settlement. Ordinary desk claims and invoice suggestions must then exclude it. Never adopt a previously
claimed line. Keep missing lines, duplicate use, conflicting evidence, unsupported debits or channels, bad
arithmetic and a cost outside the agreed schedule visible for review. The trial accepts one positive credit
per batch and withheld refunds only. Compare education QRIS per payment under BR-002 using whole rupiah. Require
exact divisibility until the provider confirms a rounding rule. For VA record the reported cost without
inventing a tariff. Do not infer a successful settlement from a paid bill.

FR-025. The treasurer selects one undisputed capture and enters a reason and an amount no greater than
unallocated funds less outstanding reservations and completed returns. Keep the hold during review and after
approval. A distinct principal decides against the version shown. On approval the school uses the request
ID in the merchant console. Only original-channel returns supported by the binding are available. No bank
details can be entered. Only a verified terminal failure or rejection releases a reservation. On confirmed
success check the original payment, binding, amount and approval reference and book the payable once. Never
put the money back on an invoice. Use the journals under "Journals, settlement and refunds". A withheld
return clears that payable once in a matched settlement. Keep unexpected confirmations for review.

| Operation                  | Method and path under finance                        | Access and result                                                 |
| -------------------------- | ---------------------------------------------------- | ----------------------------------------------------------------- |
| listCollectionRefunds      | GET /collection-refunds                              | Treasurer or principal, optional pending filter before pagination |
| createCollectionRefund     | POST /collection-refunds                             | Treasurer, captureId, amount and reason, permanent key            |
| decideCollectionRefund     | POST /collection-refunds/{collectionRefundId}/decide | Principal, version, decision, permanent key                       |
| listGatewaySettlements     | GET /gateway-settlements                             | Treasurer or principal, gross, costs, returns, net and bank match |
| retryGatewayReconciliation | POST /gateway-reconciliations/retry                  | Treasurer, report day and permanent key, verified evidence only   |

Use the existing fee conflict, access, missing target and audit errors. Refuse a maker deciding with 403
"Pengembalian dana perlu disetujui orang lain". Use 409 "Jumlah yang bisa dikembalikan sudah berubah"
when the amount is no longer available. AC-010–014, AC-017–018 and AC-020 apply to this scope. In AC-014 a
separate debit remains an exception even when it arrives first. A future provider needs its own verified
funding method and documentation of the refund window before enabling it for schools.

### Reconciliation evidence for 2026/27

Checked on 27 December 2026. The guidance below describes processes and does not set tariffs for schools.

- [An Indonesian madrasah, 10 October 2026](https://www.mimurnisundra.sch.id/pengumuman/mi-murni-permudah-sistem-pembayaran-digital-melalui-aplikasi-skoolink-dan-virtual-account/)
  accepts cash, a manual transfer confirmed with pupil details and a VA with automatic processing. A parent needs the
  actual receipt. A school needs to distinguish unmatched bank money from a completed bill without requesting another
  chat message or disclosing a child's name in the review queue.
- [A senior school's fee page](https://smahangtuah5.sch.id/keuangan/) separates the transfer instructions for one set
  of bills from an app for SPP. The page includes 2025/26 materials and lacks a publication date. A treasurer needs
  to separate manual and provider credits on the bank statement before trying to explain a difference.
- [England's academy trust accounting guide, 23 October 2024](https://www.gov.uk/government/publications/academy-trust-management-accounting/academy-trust-management-accounting-good-practice-guide)
  recommends independent review of reconciliations and retaining the evidence. Give the principal a dated read-only
  result. A later retry must preserve what they saw the first time.
- [Midtrans reporting](https://docs.midtrans.com/docs/transactions-page-reporting-operations) separates transaction,
  settlement and refund dates. [Stripe's payout report](https://docs.stripe.com/reports/payout-reconciliation)
  distinguishes the date a payout affects the merchant balance from receipt by the bank. Neither page states a school year.
  [Xendit's transaction report, updated 18 December 2026](https://docs.xendit.co/docs/transactions-report)
  distinguishes individual fees and refunds. Use dated evidence and check the batch against its actual bank credit.
  A single daily net can hide unrelated differences.

### Trial scope for nightly review (D94)

For 1d this section takes precedence over the original FR-012, C8, C11 and corresponding examples. The job compares
the evidence that the school has actually received. It runs with the existing restricted reconciliation login. That
login cannot access a merchant account, accept a webhook, import a statement or post a journal. The trial has no live
report source. Only an explicit authorised retry can read the stand-in and import verified evidence, through D93.
Do not declare a day complete merely because the provider was unreachable or the cashbook balanced.

- FR-012a. For each school with a collection instruction through the last complete school day, retain an immutable
  check through that day. A new review may include a late receipt, a later import of the original bank credit or a
  correction to the report. Retain the first version and its clock time. Use the provider payment day, report day and
  statement day. Compare the journals linked to those facts even when their posting day had to move to an open day.
  Compare each payment with its actual 0019 receipt and allocations. Compare each journal separately so that one
  wrong leg cannot cancel an equal opposite error on another payment.
- FR-012b. A verified report for a day is evidence even when it is empty. Without that evidence show an incomplete
  day, never a zero difference. Identify the provider payment, refund, batch or bank line needing attention, the
  expected amount and the observed amount where known. Distinguish missing evidence from conflicting evidence.
  Payments held for the family and money in transit are separate from posted school receipts.
- FR-012c. The treasurer opens the latest check, investigates the named reference and imports the missing statement
  or retries a report day. Use the existing permanent key on an uncertain outcome. A successful retry records a new
  check in the same transaction. A principal can read the same dated evidence without an import action. A day with
  an outstanding exception appears once in the staff review list. A revision replaces that notice without erasing
  earlier checks. No names, bank references, external alerts or family links. A guardian sees only 0019 receipts.
- BR-008. Fees, withheld returns and school bank deposits must explain each settled gross amount. A disputed event,
  a missing report, an unconfirmed refund or an unmatched statement must keep the review open regardless of totals.
  A read, a download and the nightly job never create financial entries. Scope and audit staff reads as for D93.
- NFR-003. Review one unit in a repeatable-read transaction on the existing bounded nightly schedule. One unit's
  failure must not interrupt other units. Use integer rupiah throughout and reject totals outside the exact range.

| Operation                  | Method under finance                | Result and authority                                                                                                                         |
| -------------------------- | ----------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| listGatewayReconciliations | GET /gateway-reconciliations        | GatewayReconciliationPage under finance.gateway_reconciliation.read. Latest per day, or all versions with history=true. Standard fee cursor. |
| retryGatewayReconciliation | POST /gateway-reconciliations/retry | Existing D93 day and permanent key, result after report import and a fresh comparison.                                                       |

An inactive feature, missing permission or failed audit uses the same refusal as D93. Reviewers see the original
reference, missing or conflicting amounts and a count for every check. Return at most the first 100 discrepancies in
reference order per check, with a visible count for any overflow. The immutable finance.gateway_reconciliation
row retains the day, source, time, evidence coverage and totals behind the same tenant policy. A job cannot
assert provider coverage. No extra permission is granted to guardians. Export only these scoped facts.

AC-015 and AC-016 apply as scoped here. Simulate missing evidence twice on the nightly login. Expect one dated
staff notice, never a false match. Retry the provider, confirm the missing bank line and run again. Expect a
matched net, one settlement journal and the original incomplete checks still available. A tampered bank amount
must name its batch and the two amounts. Confirm denied family reads, school isolation and no guardian changes.

## Non-Goals

- Fee assessment, manual cash, ordinary confirmed direct school bank transfers and original fee receipt rendering belong to [0019](0019-student-fees.md). Cendekia SaaS billing and online donations are separate.
- The school controls merchant disbursements and executes refunds with its provider. Cendekia produces an approved request record and accounts for provider-confirmed outcomes. Platform wallets, payouts, refund destinations typed by staff, convenience surcharges and cross-unit allocations are outside EP-27.
- Provider-specific wire profiles and credentials follow provider selection. The common product interface and ledger contract do not depend on a provider field name.
- Bank files provide evidence for this feature. They do not turn general deposits or a payer-uploaded slip into paid invoices. Multi-bank and cross-currency netting, negative settlement batches and chargeback automation are excluded. Keep such evidence in review.

## Requirements

### Merchant and instructions

- FR-001: When a unit requests a new payment instruction, the system shall require active fee authority, its own verified production merchant binding, an approved school bank destination, and the applicable channel capability. Public units and units without verified collection authority shall have no compulsory collection channel. A valid late or disputed credit shall still be accounted for without creating an unauthorised fee. [School financing and committee rules](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- FR-002: When an authorised guardian requests an instruction for a current child and positive 0019 invoice balance, the system shall create or reuse one static VA for that pupil, or issue a new provider VA or dynamic QRIS for the invoice's current balance and the approved expiry. Invoice-specific instructions bind to one invoice ID. Static VA usage shows the selected invoice's current balance with the unit's payment allocation rule. The server derives the student, amount, merchant and payee. [Payment rails](../architecture/external-systems.md#banks-virtual-accounts-qris-and-gateways)
- FR-003: If provider issuance fails, times out or has an uncertain outcome, then the system shall retain the instruction request and reconcile it by its stable provider request key. It shall show pending, failed or expired status without inventing payable details. A replay shall neither open a second VA nor issue a second QR. A fixed amount different from the current balance at request time shall be refused or refreshed before the first dispatch.
- FR-004: When a guardian reads an instruction or linked payment, the system shall recheck current verified authority over the particular child and the original unit. It shall show merchant name, channel, amount, expiry where applicable, instructions and actual progress, with an applied receipt ID only after 0019 commits. It shall disclose no evidence references or unrelated bank data. [UU PDP and authority](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

### Ingress, capture and applications

- FR-005: When the provider sends a callback, the system shall bound the raw request, verify the signed raw bytes with the selected binding's accepted key, apply that provider's replay policy, and confirm merchant, environment and event identity before entering unit scope. An invalid callback shall create no tenant records. A valid retry of recorded processing input shall return the prior acknowledgement. A different payload with the same event identity shall be quarantined for authenticated enquiry. [Provider access and settlement](../architecture/external-systems.md#banks-virtual-accounts-qris-and-gateways)
- FR-006: When a valid event or authenticated enquiry confirms real IDR funds, the system shall create at most one durable capture per provider payment ID, post gross received to school fee clearing and collection suspense, and retain actual received time and posting day. It shall not turn pending, failed, unsigned, conflicting or browser-return evidence into money. A verified aggregate remittance is not an individual capture.
- FR-007: When a capture matches an authorised 0019 fee target, the system shall apply up to current positive invoice balances, using the original invoice for per-invoice instructions and the oldest due eligible invoices of the mapped pupil for a static VA. It shall call the unchanged 0019 confirmed port and release suspense for the same applied portion in one transaction. It shall retain overpayment, late, unidentified, disputed reference, unsupported fixed-amount QRIS mismatch and already-paid portions in a named exception queue. No 0019 receipt exists for a portion that remains unallocated.
- FR-008: When a treasurer proposes handling an unallocated amount, the system shall require amount, original payment and approved action: apply to specified same-pupil 0019 targets with evidence, or propose refund via FR-013. A different principal shall approve or reject an application under the current version and amount locks. The system shall never let a manual resolution bypass unit, current pupil authority, outstanding balance, public fee rules or original instrument restrictions.
- FR-009: If a duplicate economic credit, insufficient outstanding, hold, ambiguous settlement, inactive fee authority or 0019 denial is detected, then the system shall preserve the provider evidence without a second bank credit, fee receipt or invented allocation. It shall expose a review reason and make retry atomic across suspense, fee application, audit and outbox.

### Direct transfers

- FR-018: When a treasurer imports up to 200 credits from one active school account, the system shall check the
  statement suffix against the single matching active account, validate all rows before commit and store immutable
  evidence once per canonical credit. Reuse identical rows. Reject the whole batch if the day or amount disagrees,
  including disagreement with an existing desk claim. No import changes a balance.
- FR-019: When a treasurer or principal opens the queue, show the bank, day, reference suffix, amount and whether
  it is claimed. Suggest a bill only if exactly one current unpaid balance equals the amount. Never infer identity
  from a payer's name. Hide a pupil's name when processing is restricted.
- FR-020: When the treasurer verifies the reference, destination, amount, pupil and bill, recheck the invoice version,
  authority, child, custody, blind count, open day, holds and shared credit claim in the 0019 transaction. Accept
  one whole credit against one invoice, including partial payment. Ambiguous lines stay pending until selected.
  Split payments use the existing multi-bill counter. A matching counter claim resolves the same line.
- UX-004: At the desk after downloading the statement, a treasurer needs to know which credits still lack a receipt.
  On a phone or desktop show outstanding lines first. Let them pick a different pupil by class and search, review
  the receipt amount and confirm, then open the numbered receipt. A principal checks unresolved lines without
  edit controls. Guardians see only their existing 0019 receipts. A dropped response keeps the submission key.

### Settlement and reconciliation

- FR-010: When the unit supplies an approved bank statement file, the system shall request a scoped bank import with the correct source profile, persist immutable canonical bank entry evidence and expose progress. A duplicate entry shall be recognised across files and retries. A missing amount, unstable bank identity, wrong account or unapproved or malformed file shall freeze that import without posting. [Bank settlement and school proof](../architecture/external-systems.md#banks-virtual-accounts-qris-and-gateways)
- FR-011: When a confirmed settled batch reconciles to one uniquely attributable school bank credit, the system shall check provider payment and refund lines, gross, actual fees including any reported tax, net, bank credit, and a shared canonical bank credit claim. It shall post net to the school fee bank, documented fees to school expense, and the corresponding clearing and refund payable entries in one transaction. If the observed QRIS education MDR conflicts with approved rates or rounding, then it shall report the discrepancy and withhold automatic posting until evidence is corrected. No merchant expense shall reduce an invoice allocation. [BI QRIS pricing](https://www.bi.go.id/id/fungsi-utama/sistem-pembayaran/ritel/kanal-layanan/qris/default.aspx)
- FR-012: When the daily job closes the provider evidence window for a school day or a permitted treasurer requests a retry, the system shall fetch missing captures, refund and settlement evidence, compare posted clearing, suspense, bank credits, fee allocations and 0019 receipts, and report a versioned summary with exception totals and source identifiers. It shall keep missing files or provider timeouts visible as incomplete, resume with stable keys, and enqueue one aggregate staff notice per unit/day when review is required. A successful re-run shall preserve prior evidence and shall not repeat journals.

### Refunds, audit and rollout

- FR-013: When a treasurer requests a return of available funds, the system shall reserve the specified amount on one original capture and route it to a different principal for approval. A refund request shall be limited to unallocated funds initially. If the applied-refund gate is enabled after the 0019 extension is approved, then the system shall also accept a full remaining applied refund with the original fee payment ID. The request shall require sufficient undisputed balance and provider support for the original rail. Principals shall never enter a substitute destination.
- FR-014: When the school submits an approved refund in the provider's merchant console, the system shall correlate the authenticated provider refund and the original capture with the approved reference and amount. It shall keep a pending or uncertain reservation, release it only on confirmed failure or a rejected proposal, and post a confirmed completed refund exactly once. An applied refund shall use the proposed 0019 extension to restore affected invoice balances and issue the linked correction receipt. A provider refund that cannot be matched or posted shall remain in review. [Custody and proof](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- FR-015: When tenant data or balances are written, the system shall audit actor, role, unit, time, source and allowed old and new values. It shall audit access to protected payment and exception data before serving it. It shall allow finance staff to navigate and export scoped reconciliation totals without personal or credential data. [PDP and financial archives](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- FR-016: If the parent module or fee feature is inactive, lapsed or rollout is paused, then the system shall refuse new fee instructions and operator money changes under the existing entitlement semantics and keep permitted historical reads. It shall continue authenticated evidence intake and safety accounting for funds already received or approved refunds, holding unapplied funds and preventing new fee allocations while writes are disabled. Each such action shall be recorded under a scoped system actor.
- FR-017: While optional savings VA top-up is enabled, when a guardian requests a VA for an eligible enrolled pupil's existing savings account, the system shall use separate merchant routing and bank custody, and shall credit savings once only after verified settlement via the proposed 0001 contract. It shall refuse unauthorised, ambiguous, frozen, closed or ineligible top-ups and keep mismatches in dedicated suspense. School fees never enter Savings and the student receives the full settled qualifying top-up amount. [Savings and OJK products](../architecture/external-systems.md#school-held-savings-simpel-and-kejar)

### User experience

- UX-001: A guardian sees `Bayar lewat VA`, `Bayar dengan QRIS`, `Menyiapkan cara bayar`, `Menunggu pembayaran`, `Pembayaran sedang diperiksa`, `Tercatat sebagian` or `Pembayaran tercatat` with current amount and dates. An expired instruction offers `Buat cara bayar baru`. A recorded allocation links to `Lihat kuitansi`. Partial or excess text tells the guardian which amount remains under review.
- UX-002: A treasurer sees `Dana belum teralokasi`, `Cocokkan pembayaran`, `Minta pengembalian`, `Menunggu persetujuan` and `Cocokkan dana masuk`. Reconciliation shows gross, actual fees, refunds withheld, net, expected day, bank day and a difference in whole rupiah such as `Rp150.000`.
- UX-003: A dropped response shows `Status belum diketahui. Periksa lagi.` and retains the same request key. Critical screens support 360 CSS pixels and 200% zoom with keyboard and screen reader. A QR payload has merchant and amount text alongside it, a readable expiration, and available VA instructions if separately authorised.

## Business Rules

- BR-001: One tenant owns the configured merchant and bank settlement destination. Merchant key, environment, stream and verified provider identifier must agree. Client metadata, NISN or registry identity cannot choose the scope.
- BR-002: All money is integer rupiah. For approved education QRIS from 1 October 2026 the expected MDR is zero through Rp100.000 inclusive, otherwise 60 basis points with the provider's approved integer rounding per transaction and its effective date. A settlement must balance to actual documented values. A discrepancy never silently changes the ledger or guardian balance.
- BR-003: Each provider payment, bank credit, refund and settlement has a canonical identity. Financial actions retain scoped keys permanently. Ledger facts remain append-only. Each amount is either captured and unapplied, applied, or refunded, with pending reservations excluded from availability. No branch uses a negative normal balance.
- BR-004: The immutable `CollectionOrderID` passed to 0019 identifies one payment application. Instructions and captures have separate IDs. 0019 keeps its receipt and allocation contract. A partly applied capture retains a suspense remainder. The default release allows at most one applied order per capture and permits refunds of its unapplied remainder.
- BR-005: The approver of a match or refund differs from its maker by both account and staff person. An approved decision never changes evidence amount, bank destination or target. New evidence that changes a decision requires a new reviewed action.
- BR-006: Actual provider, received and bank instants are preserved in UTC. School dates and reconciliation cut-offs use Asia/Jakarta. Journal date follows the open day in 0012. A late receipt never changes a locked day or a previous academic term's invoice.
- BR-007: Receipt numbers, official child IDs, full VA strings, payloads and provider credentials stay out of public logs, events and report exports. Only the authorised instruction read shows a full active payment instrument. No statutory archive or claim is discarded on expiry or loss of entitlement.
- BR-008: A settlement bank credit cannot also be booked as a 0019 desk transfer even if the amount is accurate. Gateway processing requires a shared bank-credit registry, an enforced merchant-only account exclusion and verified canonical matching. Direct-to-bank individual provider credits are outside the initial clearing flow.

## Quality Requirements

- NFR-001: On the staging baseline with 1,000 daily captures and 10 concurrent guardians, local instruction status reads shall complete within 750 milliseconds at p95 and durable verified callback acceptance within 2 seconds at p95. Provider creation runs asynchronously. Draft targets set by this spec.
- NFR-002: With 1,000 captures, 200 refunds and 50 provider settlement batches, the local reconciliation scan shall finish within 5 minutes at p95 after inputs are available. Across 1,000 replay and race trials there shall be zero duplicate postings, negative balances or cross-unit matches. Draft targets set by this spec.
- NFR-003: Guardian and treasurer critical paths shall meet WCAG 2.2 AA at 360 CSS pixels and 200% zoom (roadmap target). The integration shall accept webhook bodies up to 256 KiB and supported bank statements up to 5 MiB or 10,000 rows before parsing.

## Contract

### Direct bank credits (`finance`)

| Operation               | Method and path                            | Permission                                                                  | Idempotency                     | Success                    | Errors                                                          | Covers |
| ----------------------- | ------------------------------------------ | --------------------------------------------------------------------------- | ------------------------------- | -------------------------- | --------------------------------------------------------------- | ------ |
| importFeeStatement      | POST /fee-statements                       | finance.gateway_bank_import.create                                          | permanent key                   | 201 added, repeated counts | bank-statement-invalid, bank-statement-conflict                 | FR-018 |
| listFeeStatementLines   | GET /fee-statement-lines                   | finance.gateway_bank_import.read                                            | read                            | 200 page                   | audit-unavailable                                               | FR-019 |
| confirmFeeStatementLine | POST /fee-statement-lines/{lineId}/confirm | finance.fee_payment.record (treasurer bank only, also require import grant) | permanent key, invoice If-Match | 201 FeePayment             | bank-credit-unverified, bank-credit-duplicate, version-conflict | FR-020 |

The UTF-8 CSV profile is `rekening,tanggal,referensi,jumlah` (last four digits, ISO school day, 4–64 ASCII letters,
digits, hyphen or underscore beginning with an alphanumeric, positive integer rupiah up to 100000000). Only incoming
credits qualify. Send the selected bankAccountId (UUID) and 1–200 structured lines (accountLast4, receivedOn, reference,
amount). Reject future dates, extra columns and free text. A 64 KiB file bound keeps this synchronous. No raw file is kept.
A 422 bank-statement-invalid says "Periksa rekening, tanggal, referensi, dan jumlah di berkas mutasi".
A 409 bank-statement-conflict says "Tanggal atau jumlah berbeda untuk referensi yang sama. Periksa mutasi bank".
List by descending UUID with limit 1–200, cursor, optional reference suffix (1–4 characters) and status pending, claimed or all. Each line carries id, bank label,
last four digits, day, last four reference characters, amount, status and optional suggested FeeInvoice.
Confirm with feeInvoiceId, reference and checked=true. Reuse the existing fee payment event.
The finance.fee_statement_line table holds the scoped account, digest, suffix, date, amount and importer.
When the account and digest match, fee_statement_claim links it to fee_bank_credit without exposing desk evidence.
If a later counter posting disagrees with an imported date or amount, keep the discrepancy visible in the pending
queue with status conflict. Neither the import nor this link can change the books or authorise another payment. Lists and writes use the fee audit trail. The family role has no table grants.
The school copy excludes raw references. Enable finance.bank_statements separately and require finance.fees for writes.

### Operations (`finance`)

| Operation                     | Method and path                                               | Permission                                                              | Idempotency                     | Success                       | Errors (codes)                                                                                              | Covers                         |
| ----------------------------- | ------------------------------------------------------------- | ----------------------------------------------------------------------- | ------------------------------- | ----------------------------- | ----------------------------------------------------------------------------------------------------------- | ------------------------------ |
| `getCollectionCapabilities`   | GET /collection-capabilities                                  | `finance.collection_capability.read` (verified guardian in unit)        | —                               | 200 CollectionCapabilities    | `collection-not-ready`                                                                                      | FR-001                         |
| `createCollectionInstruction` | POST /collection-instructions                                 | `finance.collection_instruction.create` (guardian: own child)           | key forever                     | 202 CollectionInstruction     | `collection-not-ready`, `collection-invoice-unpayable`, `collection-temporary`                              | FR-001, FR-002, FR-003, FR-004 |
| `getCollectionInstruction`    | GET /collection-instructions/{collectionInstructionId}        | `finance.collection_instruction.read` (guardian: own child)             | —                               | 200 CollectionInstruction     | `audit-unavailable`                                                                                         | FR-003, FR-004                 |
| `listGatewayPayments`         | GET /gateway-payments                                         | `finance.gateway_payment.read`                                          | —                               | 200 GatewayPaymentPage        | `audit-unavailable`                                                                                         | FR-006, FR-007, FR-015         |
| `getGatewayPayment`           | GET /gateway-payments/{gatewayPaymentId}                      | `finance.gateway_payment.read`                                          | —                               | 200 GatewayPayment            | `audit-unavailable`                                                                                         | FR-006, FR-007, FR-015         |
| `listCollectionExceptions`    | GET /collection-exceptions                                    | `finance.collection_exception.read`                                     | —                               | 200 CollectionExceptionPage   | `audit-unavailable`                                                                                         | FR-007, FR-008, FR-009, FR-015 |
| `proposeCollectionMatch`      | POST /collection-exceptions/{collectionExceptionId}/matches   | `finance.collection_match.propose`                                      | key forever                     | 201 CollectionMatch           | `collection-allocation-invalid`, `collection-state-conflict`, `collection-temporary`                        | FR-008, FR-009                 |
| `getCollectionMatch`          | GET /collection-matches/{collectionMatchId}                   | `finance.collection_match.read`                                         | —                               | 200 CollectionMatch           | `audit-unavailable`                                                                                         | FR-008, FR-015                 |
| `decideCollectionMatch`       | POST /collection-matches/{collectionMatchId}/decide           | `finance.collection_match.decide` (principal: distinct maker)           | key forever + version           | 200 CollectionMatch           | `same-person-refused`, `collection-allocation-invalid`, `collection-state-conflict`, `collection-temporary` | FR-008, FR-009                 |
| `listCollectionRefunds`       | GET /collection-refunds                                       | `finance.collection_refund.read`                                        | —                               | 200 CollectionRefundPage      | `audit-unavailable`                                                                                         | FR-013, FR-014, FR-015         |
| `createCollectionRefund`      | POST /collection-refunds                                      | `finance.collection_refund.create`                                      | key forever                     | 201 CollectionRefund          | `refund-ineligible`, `collection-state-conflict`, `collection-temporary`                                    | FR-013                         |
| `decideCollectionRefund`      | POST /collection-refunds/{collectionRefundId}/decide          | `finance.collection_refund.decide` (principal: distinct maker)          | key forever + version           | 200 CollectionRefund          | `same-person-refused`, `refund-ineligible`, `collection-state-conflict`, `collection-temporary`             | FR-013, FR-014                 |
| `createGatewayBankImport`     | POST /gateway-bank-imports                                    | `finance.gateway_bank_import.create`                                    | key                             | 202 GatewayBankImport         | `bank-statement-invalid`, `collection-temporary`                                                            | FR-010                         |
| `getGatewayBankImport`        | GET /gateway-bank-imports/{gatewayBankImportId}               | `finance.gateway_bank_import.read`                                      | —                               | 200 GatewayBankImport         | `audit-unavailable`                                                                                         | FR-010, FR-015                 |
| `listGatewaySettlements`      | GET /gateway-settlements                                      | `finance.gateway_settlement.read`                                       | —                               | 200 GatewaySettlementPage     | `audit-unavailable`                                                                                         | FR-011, FR-015                 |
| `listGatewayReconciliations`  | GET /gateway-reconciliations                                  | `finance.gateway_reconciliation.read`                                   | —                               | 200 GatewayReconciliationPage | `audit-unavailable`                                                                                         | FR-012, FR-015                 |
| `getGatewayReconciliation`    | GET /gateway-reconciliations/{gatewayReconciliationId}        | `finance.gateway_reconciliation.read`                                   | —                               | 200 GatewayReconciliation     | `audit-unavailable`                                                                                         | FR-012, FR-015                 |
| `retryGatewayReconciliation`  | POST /gateway-reconciliations/{gatewayReconciliationId}/retry | `finance.gateway_reconciliation.retry`                                  | key forever                     | 202 GatewayReconciliation     | `collection-state-conflict`, `collection-temporary`                                                         | FR-012                         |
| `receiveCollectionWebhook`    | POST /gateway-webhooks/{collectionBindingId}                  | `finance.gateway_event.receive` (verified binding service principal)    | provider event identity forever | 202 GatewayEventAck           | `gateway-event-invalid`, `gateway-signature-invalid`, `gateway-event-conflict`, `collection-temporary`      | FR-005, FR-006, FR-016         |
| `createSavingsVAInstruction`  | POST /savings-va-instructions                                 | `finance.savings_va_instruction.create` (guardian: own child, optional) | key forever                     | 202 CollectionInstruction     | `collection-not-ready`, `savings-topup-ineligible`, `collection-temporary`                                  | FR-003, FR-017                 |

All user routes use `X-Unit-ID`. Every POST takes `Idempotency-Key` except the webhook, whose derived provider event
key is mandatory. The two decision operations also take `If-Match`. 202 creation/retry includes a `Location`
for the corresponding read. An authenticated 0019 invoice or receipt link uses its own existing route. An optional
savings instruction is polled through `getCollectionInstruction` under savings-specific entitlement and scope.

The webhook uses only the opaque binding ID to select candidate verification material from the inbound service
registry. It refuses user credentials and `X-Unit-ID`. After signature, route, merchant and environment checks,
the resolver issues a one-unit service scope with `finance.gateway_event.receive`. The opaque binding ID grants
no access by itself. Only exact configured media types and the provider's signed identity/time profile are accepted.
The provider-approved wire profile defines signature header names, verifier algorithm and actual acknowledgement
mapping. The stable internal envelope and documented default acknowledgement boundary use the schemas below.
Verified callbacks still record inbound evidence when a paid user route is disabled.

All operations carry the `finance` tag.

| Operation                     | Summary                                  | Description                                                            |
| ----------------------------- | ---------------------------------------- | ---------------------------------------------------------------------- |
| `getCollectionCapabilities`   | Lihat cara bayar yang tersedia           | Return approved channels for the selected unit.                        |
| `createCollectionInstruction` | Buat cara bayar tagihan                  | Queue verified instrument creation for an eligible invoice.            |
| `getCollectionInstruction`    | Periksa status pembayaran                | Read the instrument and confirmed progress for an authorised child.    |
| `listGatewayPayments`         | Lihat pembayaran daring                  | List verified captures and amounts by status.                          |
| `getGatewayPayment`           | Lihat rincian pembayaran daring          | Read the capture and linked school receipt or exception.               |
| `listCollectionExceptions`    | Lihat pembayaran yang perlu diperiksa    | List finance exceptions that need review.                              |
| `proposeCollectionMatch`      | Ajukan pencocokan pembayaran             | Reserve funds for one proposed fee allocation.                         |
| `getCollectionMatch`          | Lihat usulan pencocokan                  | Read the reserved decision and target IDs.                             |
| `decideCollectionMatch`       | Putuskan pencocokan pembayaran           | Approve or reject a reserved allocation.                               |
| `listCollectionRefunds`       | Lihat pengembalian dana                  | List scoped refund requests and outcomes.                              |
| `createCollectionRefund`      | Minta pengembalian dana                  | Reserve refundable funds for review.                                   |
| `decideCollectionRefund`      | Putuskan pengembalian dana               | Approve or reject a proposed refund.                                   |
| `createGatewayBankImport`     | Mulai impor rekening koran               | Queue validation of a statement for the authorised school destination. |
| `getGatewayBankImport`        | Lihat hasil impor rekening koran         | Read import progress and duplicate or invalid row counts.              |
| `listGatewaySettlements`      | Lihat dana masuk dari penyedia           | List provider settlement evidence and posting states.                  |
| `listGatewayReconciliations`  | Lihat rekonsiliasi pembayaran            | List reconciliation runs and totals.                                   |
| `getGatewayReconciliation`    | Lihat rincian rekonsiliasi               | Read one scoped run, totals and review counts.                         |
| `retryGatewayReconciliation`  | Ulangi rekonsiliasi                      | Queue another attempt at the same evidence date.                       |
| `receiveCollectionWebhook`    | Terima pemberitahuan penyedia pembayaran | Durably accept and deduplicate a provider-signed callback.             |
| `createSavingsVAInstruction`  | Buat VA untuk tabungan                   | Queue an optional settled-funds savings instruction.                   |

Seed these permissions in 0005. Guardian permissions allow only the three collection capability/instruction routes
and optional Savings creation, with a current verified child relation on child-specific data. Treasurer reads all
staff routes and proposes matches, creates refunds and bank imports, and retries reconciliation. Principal reads
staff views and decides matches and refunds. Machine actors have only the narrowly routed ingress and scheduled
processing actions. Board and console support receive no routes here. For 0008 exports use the existing job rights
and `finance.gateway_reconciliation.read`. A teller or sibling unit can never use the exception queue.

The create request bodies map to `CollectionInstructionCreate`, `SavingsVAInstructionCreate`,
`CollectionMatchCreate`, `CollectionDecision` (both decision routes), `CollectionRefundCreate` and
`GatewayBankImportCreate`. Reconciliation retry accepts `CollectionEmpty` or an omitted body. The webhook body
uses `GatewayWebhookBody` as uninterpreted provider bytes. All GETs have no body and all path IDs use
`CollectionID`. Fee installation passes existing 0019 receipt, invoice and allocation IDs unchanged.

Paginate using each query's `limit` and `cursor`. Bind the cursor to unit, actor, filters, and the last sort key.
Collection responses containing protected data are `private, no-store`.

| Lists          | Query schema               | Order                                                |
| -------------- | -------------------------- | ---------------------------------------------------- |
| Captures       | GatewayPaymentQuery        | receivedAt descending, id descending                 |
| Exceptions     | CollectionExceptionQuery   | createdAt ascending, id ascending                    |
| Refunds        | CollectionRefundQuery      | createdAt descending, id descending                  |
| Settlements    | GatewaySettlementQuery     | statementOn descending, id descending                |
| Reconciliation | GatewayReconciliationQuery | asOf descending, createdAt descending, id descending |

### Schemas

The following OpenAPI 3.1 components define stable product payloads. Role checks and adapter configuration apply
cross-field constraints in Behaviour. Absent optional fields are omitted in responses. Gateway signature headers are
opaque to the product API and follow the selected wire profile. Neither gateway action nor QR display is trusted to
set an invoice's state.

```yaml
components:
  schemas:
    CollectionID: { type: string, format: uuid, maxLength: 36 }
    CollectionDate: { type: string, format: date, maxLength: 10 }
    CollectionInstant: { type: string, format: date-time, maxLength: 35 }
    CollectionAmount: { type: integer, format: int64, minimum: 0, maximum: 9007199254740991 }
    CollectionPositiveAmount: { type: integer, format: int64, minimum: 1, maximum: 100000000 }
    CollectionDeltaAmount:
      { type: integer, format: int64, minimum: -9007199254740991, maximum: 9007199254740991 }
    CollectionCount: { type: integer, format: int32, minimum: 0 }
    CollectionVersion: { type: integer, format: int32, minimum: 1 }
    CollectionText: { type: string, minLength: 1, maxLength: 150, pattern: '^[^\x00-\x1F\x7F]+$' }
    CollectionReference: { type: string, minLength: 1, maxLength: 96, pattern: "^[A-Za-z0-9._-]+$" }
    CollectionCursor: { type: string, minLength: 16, maxLength: 512, pattern: "^[A-Za-z0-9_.-]+$" }
    CollectionKey: { type: string, minLength: 1, maxLength: 64, pattern: "^[A-Za-z0-9_-]+$" }
    CollectionETag: { type: string, maxLength: 12, pattern: '^"[1-9][0-9]{0,9}"$' }
    GatewayWebhookBody: { type: string, format: binary, maxLength: 262144 }
    CollectionPurpose: { type: string, maxLength: 7, enum: [fee, savings] }
    CollectionChannel: { type: string, maxLength: 12, enum: [static_va, invoice_va, dynamic_qris] }
    CollectionInstructionState:
      { type: string, maxLength: 9, enum: [preparing, ready, expired, failed, suspended] }
    CollectionProgress:
      {
        type: string,
        maxLength: 16,
        enum: [awaiting_payment, under_review, applied_partial, applied, refunded],
      }
    GatewayPaymentState:
      {
        type: string,
        maxLength: 15,
        enum: [captured, applied_partial, applied, refund_pending, refunded, under_review],
      }
    CollectionExceptionReason:
      {
        type: string,
        maxLength: 26,
        enum:
          [
            unknown_reference,
            expired_instruction,
            fixed_amount_mismatch,
            overpayment,
            invoice_closed,
            authority_unavailable,
            bank_credit_conflict,
            settlement_difference,
            unexpected_refund,
            invalid_savings_account,
            unexpected_provider_status,
            missing_bank_evidence,
          ],
      }
    CollectionExceptionState: { type: string, maxLength: 8, enum: [open, reserved, resolved] }
    CollectionMatchState:
      { type: string, maxLength: 12, enum: [proposed, applied, rejected, needs_review] }
    CollectionRefundState:
      {
        type: string,
        maxLength: 12,
        enum: [proposed, approved, submitted, confirmed, posted, rejected, failed, needs_review],
      }
    GatewayBankImportState:
      { type: string, maxLength: 9, enum: [queued, running, succeeded, failed] }
    GatewaySettlementState:
      { type: string, maxLength: 17, enum: [awaiting_evidence, reconciled, needs_review] }
    GatewayReconciliationState:
      {
        type: string,
        maxLength: 12,
        enum: [queued, running, incomplete, matched, needs_review, failed],
      }
    CollectionReviewDecision: { type: string, maxLength: 7, enum: [approve, reject] }
    CollectionReviewReason:
      {
        type: string,
        maxLength: 21,
        enum: [evidence_verified, evidence_insufficient, amount_changed, policy_mismatch],
      }
    CollectionRefundTarget: { type: string, maxLength: 11, enum: [unallocated, applied] }
    CollectionRefundReason:
      { type: string, maxLength: 13, enum: [overpayment, unmatched, duplicate, wrong_payment] }
    CollectionEmpty:
      type: object
      additionalProperties: false
    CollectionHeaders:
      type: object
      additionalProperties: false
      properties:
        X-Unit-ID: { $ref: "#/components/schemas/CollectionID" }
        If-Match: { $ref: "#/components/schemas/CollectionETag" }
        Idempotency-Key: { $ref: "#/components/schemas/CollectionKey" }
    GatewayPaymentQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/CollectionCursor" }
        from: { $ref: "#/components/schemas/CollectionDate" }
        to: { $ref: "#/components/schemas/CollectionDate" }
        channel: { $ref: "#/components/schemas/CollectionChannel" }
        status: { $ref: "#/components/schemas/GatewayPaymentState" }
    CollectionExceptionQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/CollectionCursor" }
        status: { $ref: "#/components/schemas/CollectionExceptionState" }
        reason: { $ref: "#/components/schemas/CollectionExceptionReason" }
        gatewayPaymentId: { $ref: "#/components/schemas/CollectionID" }
    CollectionRefundQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/CollectionCursor" }
        status: { $ref: "#/components/schemas/CollectionRefundState" }
        gatewayPaymentId: { $ref: "#/components/schemas/CollectionID" }
    GatewaySettlementQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/CollectionCursor" }
        from: { $ref: "#/components/schemas/CollectionDate" }
        to: { $ref: "#/components/schemas/CollectionDate" }
        status: { $ref: "#/components/schemas/GatewaySettlementState" }
    GatewayReconciliationQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/CollectionCursor" }
        from: { $ref: "#/components/schemas/CollectionDate" }
        to: { $ref: "#/components/schemas/CollectionDate" }
        status: { $ref: "#/components/schemas/GatewayReconciliationState" }
    CollectionCapabilities:
      type: object
      additionalProperties: false
      required: [channels, savingsTopupAvailable]
      properties:
        channels:
          {
            type: array,
            minItems: 0,
            maxItems: 3,
            items: { $ref: "#/components/schemas/CollectionChannel" },
          }
        merchantDisplay: { $ref: "#/components/schemas/CollectionText" }
        savingsTopupAvailable: { type: boolean }
    CollectionInstructionCreate:
      type: object
      additionalProperties: false
      required: [feeInvoiceId, channel, invoiceVersion]
      properties:
        feeInvoiceId: { $ref: "#/components/schemas/CollectionID" }
        channel: { $ref: "#/components/schemas/CollectionChannel" }
        invoiceVersion: { $ref: "#/components/schemas/CollectionVersion" }
    SavingsVAInstructionCreate:
      type: object
      additionalProperties: false
      required: [savingsAccountId, amount]
      properties:
        savingsAccountId: { $ref: "#/components/schemas/CollectionID" }
        amount: { $ref: "#/components/schemas/CollectionPositiveAmount" }
    CollectionInstrument:
      type: object
      additionalProperties: false
      properties:
        bankDisplay: { $ref: "#/components/schemas/CollectionText" }
        virtualAccount: { type: string, minLength: 4, maxLength: 40, pattern: "^[0-9]+$" }
        qrPayload: { type: string, minLength: 1, maxLength: 2048, pattern: '^[^\x00-\x1F\x7F]+$' }
    CollectionInstruction:
      type: object
      additionalProperties: false
      required:
        [
          id,
          purpose,
          channel,
          status,
          progress,
          merchantDisplay,
          requestedAmount,
          receivedAmount,
          appliedAmount,
          unallocatedAmount,
          refundedAmount,
          createdAt,
          receiptIds,
          version,
        ]
      properties:
        id: { $ref: "#/components/schemas/CollectionID" }
        purpose: { $ref: "#/components/schemas/CollectionPurpose" }
        feeInvoiceId: { $ref: "#/components/schemas/CollectionID" }
        savingsAccountId: { $ref: "#/components/schemas/CollectionID" }
        channel: { $ref: "#/components/schemas/CollectionChannel" }
        status: { $ref: "#/components/schemas/CollectionInstructionState" }
        progress: { $ref: "#/components/schemas/CollectionProgress" }
        merchantDisplay: { $ref: "#/components/schemas/CollectionText" }
        requestedAmount: { $ref: "#/components/schemas/CollectionAmount" }
        receivedAmount: { $ref: "#/components/schemas/CollectionAmount" }
        appliedAmount: { $ref: "#/components/schemas/CollectionAmount" }
        unallocatedAmount: { $ref: "#/components/schemas/CollectionAmount" }
        refundedAmount: { $ref: "#/components/schemas/CollectionAmount" }
        createdAt: { $ref: "#/components/schemas/CollectionInstant" }
        expiresAt: { $ref: "#/components/schemas/CollectionInstant" }
        instrument: { $ref: "#/components/schemas/CollectionInstrument" }
        receiptIds:
          {
            type: array,
            minItems: 0,
            maxItems: 12,
            items: { $ref: "#/components/schemas/CollectionID" },
          }
        version: { $ref: "#/components/schemas/CollectionVersion" }
    GatewayPayment:
      type: object
      additionalProperties: false
      required:
        [
          id,
          channel,
          purpose,
          status,
          receivedAt,
          postedOn,
          amount,
          appliedAmount,
          availableAmount,
          reservedAmount,
          refundedAmount,
          version,
        ]
      properties:
        id: { $ref: "#/components/schemas/CollectionID" }
        collectionInstructionId: { $ref: "#/components/schemas/CollectionID" }
        channel: { $ref: "#/components/schemas/CollectionChannel" }
        purpose: { $ref: "#/components/schemas/CollectionPurpose" }
        status: { $ref: "#/components/schemas/GatewayPaymentState" }
        receivedAt: { $ref: "#/components/schemas/CollectionInstant" }
        postedOn: { $ref: "#/components/schemas/CollectionDate" }
        amount: { $ref: "#/components/schemas/CollectionAmount" }
        appliedAmount: { $ref: "#/components/schemas/CollectionAmount" }
        availableAmount: { $ref: "#/components/schemas/CollectionAmount" }
        reservedAmount: { $ref: "#/components/schemas/CollectionAmount" }
        refundedAmount: { $ref: "#/components/schemas/CollectionAmount" }
        feePaymentId: { $ref: "#/components/schemas/CollectionID" }
        receiptId: { $ref: "#/components/schemas/CollectionID" }
        exceptionId: { $ref: "#/components/schemas/CollectionID" }
        version: { $ref: "#/components/schemas/CollectionVersion" }
    CollectionException:
      type: object
      additionalProperties: false
      required: [id, reason, status, amount, availableAmount, createdAt, version]
      properties:
        id: { $ref: "#/components/schemas/CollectionID" }
        gatewayPaymentId: { $ref: "#/components/schemas/CollectionID" }
        settlementId: { $ref: "#/components/schemas/CollectionID" }
        reason: { $ref: "#/components/schemas/CollectionExceptionReason" }
        status: { $ref: "#/components/schemas/CollectionExceptionState" }
        amount: { $ref: "#/components/schemas/CollectionAmount" }
        availableAmount: { $ref: "#/components/schemas/CollectionAmount" }
        pendingMatchId: { $ref: "#/components/schemas/CollectionID" }
        createdAt: { $ref: "#/components/schemas/CollectionInstant" }
        version: { $ref: "#/components/schemas/CollectionVersion" }
    CollectionAllocation:
      type: object
      additionalProperties: false
      required: [feeInvoiceId, amount]
      properties:
        feeInvoiceId: { $ref: "#/components/schemas/CollectionID" }
        amount: { $ref: "#/components/schemas/CollectionPositiveAmount" }
    CollectionMatchCreate:
      type: object
      additionalProperties: false
      required: [allocations, evidenceReference, exceptionVersion]
      properties:
        allocations:
          {
            type: array,
            minItems: 1,
            maxItems: 12,
            items: { $ref: "#/components/schemas/CollectionAllocation" },
          }
        evidenceReference: { $ref: "#/components/schemas/CollectionReference" }
        exceptionVersion: { $ref: "#/components/schemas/CollectionVersion" }
    CollectionMatch:
      type: object
      additionalProperties: false
      required: [id, exceptionId, gatewayPaymentId, status, allocations, amount, createdAt, version]
      properties:
        id: { $ref: "#/components/schemas/CollectionID" }
        exceptionId: { $ref: "#/components/schemas/CollectionID" }
        gatewayPaymentId: { $ref: "#/components/schemas/CollectionID" }
        status: { $ref: "#/components/schemas/CollectionMatchState" }
        allocations:
          {
            type: array,
            minItems: 1,
            maxItems: 12,
            items: { $ref: "#/components/schemas/CollectionAllocation" },
          }
        amount: { $ref: "#/components/schemas/CollectionPositiveAmount" }
        receiptId: { $ref: "#/components/schemas/CollectionID" }
        createdAt: { $ref: "#/components/schemas/CollectionInstant" }
        version: { $ref: "#/components/schemas/CollectionVersion" }
    CollectionDecision:
      type: object
      additionalProperties: false
      required: [decision, reason]
      properties:
        decision: { $ref: "#/components/schemas/CollectionReviewDecision" }
        reason: { $ref: "#/components/schemas/CollectionReviewReason" }
    CollectionRefundCreate:
      type: object
      additionalProperties: false
      required: [gatewayPaymentId, target, amount, reason, evidenceReference, paymentVersion]
      properties:
        gatewayPaymentId: { $ref: "#/components/schemas/CollectionID" }
        target: { $ref: "#/components/schemas/CollectionRefundTarget" }
        feePaymentId: { $ref: "#/components/schemas/CollectionID" }
        amount: { $ref: "#/components/schemas/CollectionPositiveAmount" }
        reason: { $ref: "#/components/schemas/CollectionRefundReason" }
        evidenceReference: { $ref: "#/components/schemas/CollectionReference" }
        paymentVersion: { $ref: "#/components/schemas/CollectionVersion" }
    CollectionRefund:
      type: object
      additionalProperties: false
      required: [id, gatewayPaymentId, target, amount, status, createdAt, version]
      properties:
        id: { $ref: "#/components/schemas/CollectionID" }
        gatewayPaymentId: { $ref: "#/components/schemas/CollectionID" }
        feePaymentId: { $ref: "#/components/schemas/CollectionID" }
        target: { $ref: "#/components/schemas/CollectionRefundTarget" }
        amount: { $ref: "#/components/schemas/CollectionPositiveAmount" }
        status: { $ref: "#/components/schemas/CollectionRefundState" }
        createdAt: { $ref: "#/components/schemas/CollectionInstant" }
        confirmedAt: { $ref: "#/components/schemas/CollectionInstant" }
        postedOn: { $ref: "#/components/schemas/CollectionDate" }
        correctionReceiptId: { $ref: "#/components/schemas/CollectionID" }
        approvalReference: { $ref: "#/components/schemas/CollectionReference" }
        version: { $ref: "#/components/schemas/CollectionVersion" }
    GatewayBankImportCreate:
      type: object
      additionalProperties: false
      required: [uploadId, schoolBankAccountId, profileId]
      properties:
        uploadId: { $ref: "#/components/schemas/CollectionID" }
        schoolBankAccountId: { $ref: "#/components/schemas/CollectionID" }
        profileId: { $ref: "#/components/schemas/CollectionID" }
    GatewayBankImport:
      type: object
      additionalProperties: false
      required:
        [
          id,
          schoolBankAccountId,
          status,
          progress,
          parsedCount,
          duplicateCount,
          invalidCount,
          createdAt,
          version,
        ]
      properties:
        id: { $ref: "#/components/schemas/CollectionID" }
        schoolBankAccountId: { $ref: "#/components/schemas/CollectionID" }
        status: { $ref: "#/components/schemas/GatewayBankImportState" }
        progress: { type: integer, format: int32, minimum: 0, maximum: 100 }
        parsedCount: { $ref: "#/components/schemas/CollectionCount" }
        duplicateCount: { $ref: "#/components/schemas/CollectionCount" }
        invalidCount: { $ref: "#/components/schemas/CollectionCount" }
        firstErrorRow: { $ref: "#/components/schemas/CollectionCount" }
        createdAt: { $ref: "#/components/schemas/CollectionInstant" }
        version: { $ref: "#/components/schemas/CollectionVersion" }
    GatewaySettlement:
      type: object
      additionalProperties: false
      required:
        [id, statementOn, status, grossAmount, feeAmount, withheldRefundAmount, netAmount, version]
      properties:
        id: { $ref: "#/components/schemas/CollectionID" }
        statementOn: { $ref: "#/components/schemas/CollectionDate" }
        bankOn: { $ref: "#/components/schemas/CollectionDate" }
        postedOn: { $ref: "#/components/schemas/CollectionDate" }
        status: { $ref: "#/components/schemas/GatewaySettlementState" }
        grossAmount: { $ref: "#/components/schemas/CollectionAmount" }
        feeAmount: { $ref: "#/components/schemas/CollectionAmount" }
        withheldRefundAmount: { $ref: "#/components/schemas/CollectionAmount" }
        netAmount: { $ref: "#/components/schemas/CollectionAmount" }
        bankCreditAmount: { $ref: "#/components/schemas/CollectionAmount" }
        differenceAmount: { $ref: "#/components/schemas/CollectionDeltaAmount" }
        exceptionId: { $ref: "#/components/schemas/CollectionID" }
        version: { $ref: "#/components/schemas/CollectionVersion" }
    GatewayReconciliation:
      type: object
      additionalProperties: false
      required:
        [id, asOf, status, paymentCount, settlementCount, exceptionCount, createdAt, version]
      properties:
        id: { $ref: "#/components/schemas/CollectionID" }
        asOf: { $ref: "#/components/schemas/CollectionDate" }
        status: { $ref: "#/components/schemas/GatewayReconciliationState" }
        paymentCount: { $ref: "#/components/schemas/CollectionCount" }
        settlementCount: { $ref: "#/components/schemas/CollectionCount" }
        exceptionCount: { $ref: "#/components/schemas/CollectionCount" }
        grossAmount: { $ref: "#/components/schemas/CollectionAmount" }
        feeAmount: { $ref: "#/components/schemas/CollectionAmount" }
        withheldRefundAmount: { $ref: "#/components/schemas/CollectionAmount" }
        netAmount: { $ref: "#/components/schemas/CollectionAmount" }
        bankCreditAmount: { $ref: "#/components/schemas/CollectionAmount" }
        differenceAmount: { $ref: "#/components/schemas/CollectionDeltaAmount" }
        suspenseAmount: { $ref: "#/components/schemas/CollectionAmount" }
        clearingAmount: { $ref: "#/components/schemas/CollectionAmount" }
        refundPayableAmount: { $ref: "#/components/schemas/CollectionAmount" }
        createdAt: { $ref: "#/components/schemas/CollectionInstant" }
        finishedAt: { $ref: "#/components/schemas/CollectionInstant" }
        version: { $ref: "#/components/schemas/CollectionVersion" }
    GatewayEventAck:
      type: object
      additionalProperties: false
      required: [status]
      properties:
        status: { type: string, maxLength: 16, enum: [accepted, already_accepted] }
    CollectionProblemField:
      type: object
      additionalProperties: false
      required: [location, message]
      properties:
        location: { $ref: "#/components/schemas/CollectionText" }
        message: { $ref: "#/components/schemas/CollectionText" }
    CollectionProblem:
      type: object
      additionalProperties: false
      required: [type, title, status]
      properties:
        type: { type: string, format: uri, maxLength: 200 }
        title: { $ref: "#/components/schemas/CollectionText" }
        status: { type: integer, format: int32, minimum: 400, maximum: 599 }
        detail: { $ref: "#/components/schemas/CollectionText" }
        errors:
          {
            type: array,
            minItems: 0,
            maxItems: 40,
            items: { $ref: "#/components/schemas/CollectionProblemField" },
          }
        currentVersion: { $ref: "#/components/schemas/CollectionVersion" }
    GatewayPaymentPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/GatewayPayment" },
          }
        nextCursor: { $ref: "#/components/schemas/CollectionCursor" }
    CollectionExceptionPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/CollectionException" },
          }
        nextCursor: { $ref: "#/components/schemas/CollectionCursor" }
    CollectionRefundPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/CollectionRefund" },
          }
        nextCursor: { $ref: "#/components/schemas/CollectionCursor" }
    GatewaySettlementPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/GatewaySettlement" },
          }
        nextCursor: { $ref: "#/components/schemas/CollectionCursor" }
    GatewayReconciliationPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/GatewayReconciliation" },
          }
        nextCursor: { $ref: "#/components/schemas/CollectionCursor" }
```

`CollectionInstructionCreate` and the savings body never accept a payer-selected merchant. A ready instrument contains
one VA with bank label or one dynamic QR payload, according to channel. Fixed instructions have an expiry.
Progress is scoped to the selected invoice. Static VA money under review appears to staff until attributed to the
pupil and invoice with verified evidence. `receiptIds` carries the twelve most recent linked receipt IDs; complete
fee history is 0019's guardian receipt list. No instrument is exposed after expiry, suspension, cleared balance or withdrawal of current access.

Only an applied refund includes `feePaymentId`. Approval requires `evidence_verified`. Rejection requires one of
the other reasons. Match allocation IDs are unique and the cap is the available portion. Report date ranges are at
most 366 days and cannot end after today. Omitted bounds use the last 30 school dates including today.
`profileId` is the unit's approved statement profile. Use document purpose `collection.bank_statement` and accept
CSV or XLSX under the registered profile and limits. A version conflict returns the current version.

### Errors

| Code                            | Status | Title (shown to users)                            | When                                                                             |
| ------------------------------- | ------ | ------------------------------------------------- | -------------------------------------------------------------------------------- |
| `collection-not-ready`          | 422    | Cara bayar ini belum tersedia                     | Merchant, authority, account, channel or optional flag forbids creation.         |
| `collection-invoice-unpayable`  | 409    | Periksa kembali sisa tagihan                      | The invoice is paid, waived, stale, not collectible or outside provider limits.  |
| `collection-state-conflict`     | 409    | Status sudah berubah. Muat ulang halaman          | Current monetary or report state forbids the action.                             |
| `collection-allocation-invalid` | 422    | Periksa jumlah dan tujuan pencocokan              | Unavailable amount, repeated invoice, wrong fixed invoice or different pupil.    |
| `same-person-refused`           | 422    | Persetujuan harus dilakukan petugas lain          | Shared maker and checker account or staff person.                                |
| `refund-ineligible`             | 422    | Dana ini belum bisa dikembalikan                  | Unsupported target, amount, confirmation or rail.                                |
| `bank-statement-invalid`        | 422    | Periksa format dan rekening pada berkas           | Upload, profile or scope is invalid. Deferred parser failures appear on the job. |
| `gateway-signature-invalid`     | 401    | Pemberitahuan tidak terverifikasi                 | Binding, signature, merchant or freshness check fails.                           |
| `gateway-event-invalid`         | 400    | Pemberitahuan tidak dapat dibaca                  | Unsupported media type, oversized body or malformed verified envelope.           |
| `gateway-event-conflict`        | 409    | Pemberitahuan perlu diperiksa                     | Signed event reuses its identity with conflicting content.                       |
| `collection-temporary`          | 503    | Layanan belum tersedia. Coba lagi                 | Durable work or required dependency is unavailable. Use the same key for retry.  |
| `audit-unavailable`             | 503    | Pencatatan akses belum tersedia. Coba lagi        | Required access audit failed.                                                    |
| `collection-read-only`          | 403    | Pembayaran hanya dapat dilihat saat ini           | Rollout paused user writes.                                                      |
| `savings-topup-ineligible`      | 422    | Tabungan ini belum bisa menerima setoran lewat VA | Savings rules or account state block the optional top-up.                        |

Shared problems apply to scope, permission, entitlement, version and replay. Another unit's record, a missing
current child relation or an out-of-relation receipt returns `not-found` inside an otherwise permitted unit.
The scope resolver returns `no-membership` for a forged unit header before fetching a resource.

### Events

| Event                                      | Published when                              | Payload                          | Consumers                   |
| ------------------------------------------ | ------------------------------------------- | -------------------------------- | --------------------------- |
| `finance.gateway_payment_captured`         | Gross capture and suspense post             | GatewayPaymentCapturedV1         | Later finance reporting.    |
| `finance.gateway_settlement_reconciled`    | Bank evidence and settlement journal commit | GatewaySettlementReconciledV1    | Later accounting reporting. |
| `finance.collection_refund_posted`         | Verified refund posting commits             | CollectionRefundPostedV1         | Later accounting reporting. |
| `finance.gateway_reconciliation_completed` | A scoped run finishes                       | GatewayReconciliationCompletedV1 | Later finance reporting.    |

```yaml
components:
  schemas:
    CollectionEventID: { type: string, format: uuid, maxLength: 36 }
    CollectionEventDate: { type: string, format: date, maxLength: 10 }
    CollectionEventAmount: { type: integer, format: int64, minimum: 0, maximum: 9007199254740991 }
    GatewayPaymentCapturedV1:
      type: object
      required: [unit_id, gateway_payment_id, purpose, amount, posted_on]
      properties:
        unit_id: { $ref: "#/components/schemas/CollectionEventID" }
        gateway_payment_id: { $ref: "#/components/schemas/CollectionEventID" }
        purpose: { type: string, maxLength: 7, enum: [fee, savings] }
        amount: { $ref: "#/components/schemas/CollectionEventAmount" }
        posted_on: { $ref: "#/components/schemas/CollectionEventDate" }
    GatewaySettlementReconciledV1:
      type: object
      required:
        [
          unit_id,
          settlement_id,
          gross_amount,
          fee_amount,
          withheld_refund_amount,
          net_amount,
          posted_on,
        ]
      properties:
        unit_id: { $ref: "#/components/schemas/CollectionEventID" }
        settlement_id: { $ref: "#/components/schemas/CollectionEventID" }
        gross_amount: { $ref: "#/components/schemas/CollectionEventAmount" }
        fee_amount: { $ref: "#/components/schemas/CollectionEventAmount" }
        withheld_refund_amount: { $ref: "#/components/schemas/CollectionEventAmount" }
        net_amount: { $ref: "#/components/schemas/CollectionEventAmount" }
        posted_on: { $ref: "#/components/schemas/CollectionEventDate" }
    CollectionRefundPostedV1:
      type: object
      required: [unit_id, refund_id, gateway_payment_id, amount, posted_on]
      properties:
        unit_id: { $ref: "#/components/schemas/CollectionEventID" }
        refund_id: { $ref: "#/components/schemas/CollectionEventID" }
        gateway_payment_id: { $ref: "#/components/schemas/CollectionEventID" }
        amount: { $ref: "#/components/schemas/CollectionEventAmount" }
        posted_on: { $ref: "#/components/schemas/CollectionEventDate" }
        correction_receipt_id: { $ref: "#/components/schemas/CollectionEventID" }
    GatewayReconciliationCompletedV1:
      type: object
      required: [unit_id, run_id, as_of, status, exception_count]
      properties:
        unit_id: { $ref: "#/components/schemas/CollectionEventID" }
        run_id: { $ref: "#/components/schemas/CollectionEventID" }
        as_of: { $ref: "#/components/schemas/CollectionEventDate" }
        status: { type: string, maxLength: 12, enum: [incomplete, matched, needs_review, failed] }
        exception_count: { type: integer, format: int32, minimum: 0 }
```

Publish in the transactional outbox. Consumers claim the event ID with `event.Once`. Payloads carry no child
names, proof, national IDs, VA numbers, QR data or provider credentials.

**Consumed events.** `finance.fee_correction_applied` (`FeeCorrectionAppliedV1`, [0019 Events](0019-student-fees.md#events)).
On `invoice_credit` re-evaluate live instructions for the invoice. On `payment_reversal` for an online payment,
schedule a reconciliation review of the capture. Other kinds are no-ops. Claim the event and queue work in
one transaction. The confirmed port stores receipt IDs synchronously. The integration consumes no other owner event.

### Module contracts

#### Exposed

```go
type CollectionReconciliationSummary struct {
    RunID value.ID
    AsOf value.Date
    Status string
    GrossAmount, FeeAmount, WithheldRefundAmount, NetAmount, BankCreditAmount value.Rupiah
    DifferenceAmount value.Rupiah
    ExceptionCount int32
}

type CollectionReader interface {
    GatewayReconciliation(ctx context.Context, runID value.ID) (CollectionReconciliationSummary, error)
}
```

The finance read requires `finance.gateway_reconciliation.read`. Register an export source under the existing
`kernel/export.Source` contract with name `finance.gateway_reconciliations`. Use the same filters and sort
as the GET list. Output one row per run with school date, status, totals and exception count. Missing verified
amounts remain empty. Exports inherit 0008 file and permissions handling and contain no payment instruments,
national IDs, merchant or bank references or names.

#### Release v0.3.0, for 0021

**Gateway exit evidence.** Register the approved capture, application, refund and settlement histories, bank
evidence and reconciliation proofs as 0008 `export.Source` implementations. Read inside `WithExitSnapshot`
using the approved dataset grant, unit and cutoff. Supply accepted settlements and unresolved capture,
settlement and refund posting exceptions to 0012's `ExitFinanceCutoff` within finance. Use the existing 0011
transaction-bound ledger reads. Preserve distinct gross, fee, refund, net and bank amounts in integer rupiah.
Register `ExitDisposition.Apply(ctx context.Context, instruction DispositionInstruction) (DispositionEvidence, error)`
for eligible gateway cohorts using the 0008 types. Preserve active holds, original proofs and append-only books.
Exclude credentials and payment instruments from the package.

#### Release v0.4.0, for 0027

**Gateway payment search source.** Register `gateway_payment` using the 0027 `kernel/discovery` types.

```go
SearchRecords(ctx context.Context, q SearchQuery) ([]Hit, error)
```

Use `getGatewayPayment` scope, `finance.gateway_payment.read` and the applicable payment-flow checks.
Search verified captures by local payment ID. Return only the owner-approved state and permitted amount in
integer rupiah. Omit provider-only or unverified attempts and provider references.

#### Outside-system adapter

The use case owns this port. A provider adapter resolves endpoints and credentials from the binding's approved
configuration. Each binding declares exact merchant and environment, IDR account, channel capability, effective
fee schedule, report format and authenticated ingress profile. Tenant requests cannot modify this configuration.

```go
type GatewayBinding struct {
    ID value.ID
    Environment, MerchantReference string
}
type GatewayIssueRequest struct {
    RequestKey value.ID
    Channel, Purpose string
    StudentReference value.ID          // opaque mapping ID; zero for fixed invoices
    Amount *value.Rupiah               // nil for reusable variable amount
    ExpiresAt *time.Time
}
type GatewayInstrument struct {
    Reference, Channel string
    VirtualAccount, BankDisplay, QRPayload string
    ExpiresAt *time.Time
}
type VerifiedGatewayEvent struct {
    EventReference, MerchantReference, Environment string
    ResourceKind, ResourceReference string // payment | refund | settlement
    SignedAt time.Time
    PayloadDigest [32]byte
}
type GatewayCapture struct {
    Reference, InstrumentReference, MerchantReference, Channel, Currency, Status string
    GrossAmount value.Rupiah
    ReceivedAt time.Time
}
type GatewayRefund struct {
    Reference, OriginalPaymentReference, ApprovalReference, Currency, Status string
    Amount value.Rupiah
    ConfirmedAt *time.Time
}
type GatewaySettlementLine struct {
    Reference, Kind, RelatedReference string // capture | fee | refund
    Amount value.Rupiah
    FeeComponent string // mdr | provider | tax or empty
}
type GatewaySettlement struct {
    Reference, DestinationReference, Currency, Status string
    StatementOn value.Date
    GrossAmount, FeeAmount, WithheldRefundAmount, NetAmount value.Rupiah
    Lines []GatewaySettlementLine
    BankCreditReference string // canonical where supplied
}
type GatewayChange struct {
    Kind, ResourceReference string
}
type GatewayChangePage struct {
    Items []GatewayChange
    NextCursor string
}
type PaymentGateway interface {
    Issue(ctx context.Context, binding GatewayBinding, req GatewayIssueRequest) (GatewayInstrument, error)
    FindInstruction(ctx context.Context, binding GatewayBinding, key value.ID) (GatewayInstrument, bool, error)
    VerifyWebhook(ctx context.Context, binding GatewayBinding, header http.Header, body []byte, now time.Time) (VerifiedGatewayEvent, error)
    Capture(ctx context.Context, binding GatewayBinding, reference string) (GatewayCapture, error)
    Refund(ctx context.Context, binding GatewayBinding, reference string) (GatewayRefund, error)
    Settlement(ctx context.Context, binding GatewayBinding, reference string) (GatewaySettlement, error)
    ListChanges(ctx context.Context, binding GatewayBinding, from, to time.Time, cursor string) (GatewayChangePage, error)
}
```

`Issue` is idempotent by request key or provably queryable before retry. Return instruments only for the exact
verified request. `VerifyWebhook` authenticates the signed bytes, merchant and environment and returns durable
routing identity and digest. The use case applies the bound freshness and duplicate rule after verification.
Workers query provider objects with merchant-scoped credentials independently of browser or callback input.
Normalised capture and refund statuses are pending, confirmed or failed; settlements are reported or paid.
Unknown values cannot post. Distinguish transient, permanent, unknown-outcome and unverifiable responses.
No port initiates refunds, bank transfers or settlement.

#### Module contracts consumed

| Owner                  | Go signature or contract                                                                                                                                                                                                                                                                                                                                                              | Use                                                                |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------ |
| 0003 `auth`            | `Subject(ctx context.Context) (auth.AccountID, bool)`                                                                                                                                                                                                                                                                                                                                 | Verified actor.                                                    |
| 0004 `org`, `document` | `Unit(ctx context.Context, id org.UnitID) (org.UnitInfo, error)`; `ClaimUpload(ctx context.Context, tx pgx.Tx, target *org.UnitID, upload value.ID, purpose string) (document.StoredFile, error)`                                                                                                                                                                                     | Unit metadata and claimed statement upload.                        |
| 0005 `access`          | `Can(ctx context.Context, permission string, target access.Target) error`; `CurrentStaff(ctx context.Context) (value.ID, error)`; `HoldersOf(ctx context.Context, permission string, target access.Target) ([]value.ID, error)`                                                                                                                                                       | Scope, maker and checker, recipient selection.                     |
| 0006 `entitlement`     | `Check(ctx context.Context, module string, write bool) error`                                                                                                                                                                                                                                                                                                                         | Parent finance guard.                                              |
| 0008 `kernel/export`   | `Source.Rows(ctx context.Context, filters map[string]string, yield func(row []any) error) error` and existing source methods                                                                                                                                                                                                                                                          | Scoped reconciliation export.                                      |
| 0009 `audit`           | `Record(ctx context.Context, tx pgx.Tx, e audit.Entry) error`; `RecordRead(ctx context.Context, r audit.Read) error`                                                                                                                                                                                                                                                                  | Atomic changes and protected reads.                                |
| 0011 `ledger`          | `Book.EnsureAccount(ctx context.Context, tx pgx.Tx, s ledger.AccountSpec) (ledger.AccountID, error)`; `Book.Post(ctx context.Context, tx pgx.Tx, j ledger.Journal) (ledger.JournalID, error)`; `Book.Reverse(ctx context.Context, tx pgx.Tx, id ledger.JournalID, reason string, on value.Date, a ledger.Approval) (ledger.JournalID, error)`; `Book.JournalBySource`; `Book.Account` | Posting and reconciliation under shared invariants.                |
| 0012 internal finance  | `PostingCalendar.PostingDate(ctx context.Context, tx pgx.Tx) (value.Date, error)`                                                                                                                                                                                                                                                                                                     | Shared serialised date for journals.                               |
| 0015 `notify`          | `Enqueue(ctx context.Context, tx pgx.Tx, m notify.Message) error`                                                                                                                                                                                                                                                                                                                     | Staff in-app notice.                                               |
| 0019 finance           | `PayableFeeInvoice(ctx context.Context, invoiceID value.ID) (FeePayable, error)` under staff fee-read rights; `PostConfirmedFeePayment(ctx context.Context, tx pgx.Tx, input ConfirmedFeePayment) (RecordedFeePayment, error)`                                                                                                                                                        | Existing amount read and immutable allocation/receipt transaction. |

Use the Pilot contracts declared for 0019 exactly for fee authority and access: `org.FeeAuthority(ctx, tx, on)`,
`access.GuardianFeeStudents(ctx, on)`, `entitlement.CheckFeature(ctx, "finance", "fees", write)` and
`privacy.CheckChildFeeProcessing(ctx, tx, studentID, purpose)`. Guardian routes do not grant staff invoice
permission. Use the narrow scoped projection declared by 0019. 0019 continues owning the existing four fee tables
and its receipt series.

Use the immutable local application ID as `ConfirmedFeePayment.CollectionOrderID`. Provide `ReceivedOn` from
the verified instant in Asia/Jakarta, and `Allocations []FeeAllocation` with each exact `InvoiceID` and `Amount`.
Use nil `BankCredit` for a provider clearing payment. An aggregate remittance is never a 0019
`VerifiedBankCredit` for an individual payment. Record the port's `PaymentID`, `ReceiptID`, `JournalID` and
`PostedOn` verbatim. A successful port replay with the same application ID returns the original result.

The Pilot owner specs declare the following additions for v0.3.0.

- **0004 tenancy (declared in spec 0004).** Add
  `WithVerifiedCollectionScope(ctx context.Context, attestation VerifiedCollectionBinding, work func(context.Context) error) error`.
  The server-only attestation binds the verified merchant and environment to the unit and scoped machine
  permission. Scheduled work obtains scope from persisted verified binding IDs, never from a user header.
- **0005 access (declared in spec 0005).** Seed these exact permissions and the current guardian, maker and
  verified machine relations. Reuse 0019's verified guardian binding function unchanged.
- **0008 importer (declared in spec 0008).** Add
  `StartBankStatementImport(ctx context.Context, tx pgx.Tx, in BankStatementInput) (value.ID, error)`,
  `BankStatementImport(ctx context.Context, id value.ID) (BankStatementProgress, error)`, and
  `BankStatementCredits(ctx context.Context, id value.ID, cursor string, limit int32) (BankStatementCreditPage, error)`.
  Input carries the scoped bank account and approved format IDs plus `document.StoredFile`. The result contains
  progress and row counts, and the immutable completed page gives evidence ID, school bank ID, canonical bank
  transaction identity, booked day, credit/debit direction and integer amount. The parser validates a complete
  file before publishing rows. Raw descriptions stay in the importer's restricted archive.
- **0011 ledger (declared in spec 0011).** Alongside 0019's `fee_bank/bank_account` and
  `fee_clearing/unit`, add `fee_gateway_suspense/unit` and `fee_refund_payable/unit` credit-normal, and
  `fee_gateway_expense/unit` debit-normal. Register `finance.gateway_capture`, `finance.gateway_application`,
  `finance.gateway_settlement`, `finance.gateway_refund`, `finance.gateway_refund_debit`. Scope optional
  Savings clearing, suspense, expense and refund payable separately with the same respective sides. Extend kind
  and holder checks, append-only grants and reconciliation rules. No added kind allows a negative balance.
- **0012 custody (declared in spec 0012).** Add
  `GatewaySettlementDestination(ctx context.Context, tx pgx.Tx, bankID value.ID, purpose string) (ledger.AccountSpec, error)`.
  Return the approved unit-owned destination with the correct feature stream. Provide the provider-settlement
  marker for counter and reconciliation use. Make separate fee and Savings balances enforceable.
- **0015 notify (declared in spec 0015).** Register `gateway_reconciliation_review` as in-app staff only,
  with school day and exception count plus protected navigation to the relevant reconciliation. The signature
  of `Enqueue` stays unchanged.
- **0001 Savings (declared in spec 0001, optional).** Add
  `SavingsTopUpTarget(ctx context.Context, tx pgx.Tx, accountID value.ID) (SavingsTopUpTarget, error)` and
  `PostSettledSavingsTopUp(ctx context.Context, tx pgx.Tx, in SettledSavingsTopUp) (SettledSavingsReceipt, error)`.
  Target returns its pupil ID and verifies unit, registered enrolment, regional clearance, savings entitlement,
  current account state and no open payout/closure. Input carries source capture ID, account ID, settled day,
  full settled principal, and scoped savings suspense account. Credit the existing savings liability exactly
  once and return receipt, journal and posting day through Savings' ordinary receipt process.

0019 declares the following internal extensions. The applied refund remains gated.

- **0019 fee projection (declared in spec 0019).** Add
  `SnapshotCollectibleFees(ctx context.Context, tx pgx.Tx, in CollectionFeeQuery) ([]CollectionFeeTarget, error)`.
  Input has exactly one existing invoice ID or pupil ID. Purpose is guardian instructions, automated matching or
  staff-reviewed matching. Enforce the respective verified caller scope and child processing authority. Return
  scoped pupil, invoice, due day, payable balance, version and collectibility; for pupil return up to twelve
  oldest unpaid eligible invoices ordered by due day, ID. State is locked consistently with 0019 at posting.
  Every member of an explicitly approved allocation is individually rechecked. This supplements
  `FeeReader` and avoids widening staff permissions.
- **0019 bank claim (declared in spec 0019).** Add
  `ClaimSettlementCredit(ctx context.Context, tx pgx.Tx, credit VerifiedBankCredit, settlementID value.ID) error`.
  Reuse canonical scoped `fee_bank_credit` uniqueness. Record claim owner `gateway_settlement` without making
  an individual fee payment. Original import evidence is carried by `EvidenceID`. Identical owner and evidence
  retries are safe. A pre-existing manual or conflicting claim refuses the entire settlement; the finance review
  must correct the existing classification before booking anything else. Apply the provider-only destination
  rule in desk validation, including retries and manual reclassifications.
- **0019 applied refund (declared in spec 0019, gated).** Add
  `PostConfirmedFeeRefund(ctx context.Context, tx pgx.Tx, in ConfirmedFeeRefund) (RecordedFeeRefund, error)`.
  Input carries the internal refund ID, original payment ID, verified amount and date, principal approval evidence
  and the resolved refund-payable account as the credit destination. Validate full original
  remaining applied amount, post restoring original invoice allocations with debit to receivable and credit to
  refund payable, link original receipt, create the separately numbered correction receipt and audit. Expose the refund link in the original receipt read without modifying the issued snapshot. Return
  `CorrectionReceiptID, JournalID value.ID` and `PostedOn value.Date`. Keep credits/waivers independent. An
  authorised full refund reopens the receivable unless a separate 0019 credit has lawfully reduced it. If this
  extension is deferred, keep the applied refund flag off and support only the unapplied refund path.

## Data

Tenant tables are in `finance` unless noted. They carry `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`,
`ENABLE` and `FORCE ROW LEVEL SECURITY` with ADR 0006's unit policy. The machine resolver sets exactly one verified
unit. Binding lookup before verification uses a limited platform routing index with opaque candidate ID and secret
reference. Its privileged lookup cannot query tenant financial rows. There are no foundation-wide write scopes or
support overrides. Every local FK is `(unit_id,id)` into a matching unique key. External module IDs are validated by
contract. UUID IDs are server-generated. Timeline instants use `timestamptz`, school dates `date`, money `bigint`,
digests `bytea`, versions `integer NOT NULL DEFAULT 1`. Unique indexes below include unit first unless otherwise
stated. Deny `UPDATE` and `DELETE` of journals and immutable financial evidence. Use append-only grants and the 0011
triggers for these rows. Versioned projections are separately mutable.

| Table                                    | Columns, keys and indexes                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Grant                                                                                                    |
| ---------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `collection_binding`                     | `id uuid PK, provider text, environment text, purpose text, merchant_digest bytea, merchant_display text, encrypted_merchant_ref bytea, bank_account_id uuid, vault_key_ref text, capability_profile jsonb, profile_version int, starts_on date, ends_on date NULL, lifecycle text`. One live fee binding per unit, one optional Savings binding. Platform-side uniqueness of provider/environment/merchant digest prevents a merchant from mapping to two units. Retain retired bindings for authenticated late evidence.                                                                                                                                                                                                                                                                                                                                                                           | Scoped SELECT on safe fields. No ordinary user write.                                                    |
| `gateway_instruction`                    | `id uuid PK, binding_id uuid, fee_invoice_id uuid NULL, student_id uuid, savings_account_id uuid NULL, provider_instrument_id uuid NULL, channel text, purpose text, invoice_version int NULL, requested_amount bigint, status text, expires_at timestamptz NULL, provider_request_key uuid, provisioned_at timestamptz NULL, requested_by uuid, created_at, version`. Unique request key. At most one live fixed request per binding, channel and invoice version; archive/suspend old intent before issuing new. Exactly one of invoice or Savings account is set.                                                                                                                                                                                                                                                                                                                                 | SELECT, INSERT and scoped state/provision fields UPDATE.                                                 |
| `gateway_instrument`                     | `id uuid PK, binding_id uuid, student_id uuid, provider_reference_digest bytea NULL, encrypted_instrument bytea NULL, stable_key uuid, channel text, state text, expires_at timestamptz NULL, created_at, version`. Unique binding/provider reference; one reusable static VA per binding/pupil. Unique stable key. Fixed intents refer one instrument each. Never recycle a retired VA to a different pupil.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | SELECT, INSERT and state/provision fields UPDATE for scoped worker.                                      |
| `gateway_inbound_event`                  | `id uuid PK, binding_id uuid, event_digest bytea, payload_digest bytea, resource_kind text, encrypted_resource_reference bytea, signed_at, received_at, key_revision int, verifier_profile_version int`. Unique binding/event digest. Collision evidence uses a separate immutable append row with the conflicting digest. No raw request body retention by default.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | SELECT, INSERT.                                                                                          |
| `gateway_work`                           | `id uuid PK, binding_id uuid, origin text, source_id uuid, operation text, state text, attempts int, run_after, lease_until NULL, last_error_code text NULL, version`. Unique binding and origin/source/operation combination; index on state/run_after/id. Expired leases replay with the original business key.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | SELECT, INSERT and worker state UPDATE.                                                                  |
| `gateway_capture`                        | `id uuid PK, binding_id uuid, provider_payment_digest bytea, encrypted_provider_reference bytea, instrument_id uuid NULL, instruction_id uuid NULL, student_id uuid NULL, purpose text, channel text, currency text CHECK (currency='IDR'), gross_amount bigint CHECK (gross_amount>0), received_at, received_on date, posted_on date, journal_id uuid, origin_event_id uuid NULL, created_at`. Unique binding/provider payment digest. Index received_at/id and binding/instrument/received_at. Original verified amount never edited.                                                                                                                                                                                                                                                                                                                                                              | SELECT, INSERT.                                                                                          |
| `gateway_capture_balance`                | `capture_id uuid PK, applied_amount bigint, refunded_amount bigint, reserved_match_amount bigint, reserved_suspense_refund_amount bigint, reserved_applied_refund_amount bigint, current_exception_id uuid NULL, version, updated_at`. Each non-negative. Check arithmetic against the immutable capture under row lock, including separate applied refund tracking. Regenerate from immutable posts and active reservations.                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | SELECT, INSERT, UPDATE projection only.                                                                  |
| `gateway_application`                    | `id uuid PK, capture_id uuid, match_id uuid NULL, fee_payment_id uuid, receipt_id uuid, fee_journal_id uuid, suspense_release_journal_id uuid, posted_on date, applied_amount bigint, created_at`. Unique capture and fee payment. ID is the immutable 0019 CollectionOrderID. Each input digest includes original received day and all allocations, and is retained with its idempotency record.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | SELECT, INSERT.                                                                                          |
| `gateway_exception`                      | `id uuid PK, capture_id uuid NULL, settlement_id uuid NULL, evidence_work_id uuid NULL, reason text, status text, original_amount bigint, created_at, resolved_at NULL, version`. Exactly one parent. Unique active reason/parent; index status/created_at/id. A review is resolved only through documented correction, receipt or posted refund linked to the exception, or corrected settlement evidence.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | SELECT, INSERT and projection state UPDATE.                                                              |
| `gateway_match` and `gateway_match_item` | Match `id uuid PK, exception_id uuid, capture_id uuid, amount bigint, evidence_reference text, status text, maker_subject uuid, maker_staff uuid, checker_subject uuid NULL, checker_staff uuid NULL, decision_reason text NULL, created_at, decided_at NULL, version`. Item `match_id uuid, invoice_id uuid, amount bigint`, PK (unit,match,invoice). Exactly one live match per capture; items total the requested amount.                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | SELECT, INSERT; UPDATE match decision fields only, no item updates.                                      |
| `gateway_refund`                         | `id uuid PK, capture_id uuid, fee_payment_id uuid NULL, target text, amount bigint, reason text, evidence_reference text, status text, maker_subject uuid, maker_staff uuid, checker_subject uuid NULL, checker_staff uuid NULL, decision_reason text NULL, provider_refund_digest bytea NULL, encrypted_provider_refund_ref bytea NULL, confirmed_at NULL, journal_id uuid NULL, correction_receipt_id uuid NULL, posted_on date NULL, created_at, version`. Internal ID converted to provider approval reference, unique per binding for external refund identity. Distinct refund facts append in `gateway_refund_observation`, unique by binding/refund and evidence digest. Only one full applied refund per original fee payment; failed/rejected requests remain history. Index status/created_at/id.                                                                                         | SELECT, INSERT and decision/link/status UPDATE; observation SELECT, INSERT.                              |
| `gateway_bank_import`                    | `id uuid PK, binding_id uuid, bank_account_id uuid, profile_id uuid, importer_job_id uuid, upload_id uuid, requested_by uuid, created_at`. Unique upload/job IDs. Importer's job owns progress and validation errors. Canonical bank statement movement evidence remains owned by importer. Finance stores only evidence IDs when claimed.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | SELECT, INSERT.                                                                                          |
| `gateway_settlement`                     | `id uuid PK, binding_id uuid, provider_batch_digest bytea, encrypted_provider_batch_ref bytea, bank_account_id uuid, statement_on date, status text, matched_observation_id uuid NULL, bank_evidence_id uuid NULL, journal_id uuid NULL, posted_on date NULL, version`. Unique binding/batch and unique non-null bank credit evidence. Immutable `gateway_settlement_observation` holds observation ID, batch ID, evidence digest, retrieved instant, gross, fees, refund withheld and net amounts, provider status and fee schedule revision. Immutable `gateway_settlement_line` stores observation, kind, typed source reference digest, amount, fee component and provider line key. Unique line key within observation. On posting, reserve each capture/refund settlement component in an append-only claim with unique scope, component kind and resource ID. No duplicate settlement claims. | SELECT, INSERT and settlement status/link fields UPDATE; all observation/line/claim rows SELECT, INSERT. |
| `gateway_refund_bank_debit`              | `id uuid PK, binding_id uuid, refund_id uuid, bank_evidence_id uuid, debit_digest bytea, amount bigint, journal_id uuid, posted_on date`. Unique refund and canonical bank debit per account. A single refund may be discharged through either this row or a settlement component claim, under the refund lock.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | SELECT, INSERT.                                                                                          |
| `gateway_reconciliation_run`             | `id uuid PK, binding_id uuid, as_of date, attempt int, status text, source_cursor text NULL, source_digest bytea NULL, counts jsonb, totals jsonb, failure_code text NULL, created_at, finished_at NULL, version`. Partial unique live binding/as_of; history unique binding/as_of/attempt. Index as_of/created_at/id. `gateway_reconciliation_notice` unique unit/day/recipient.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | SELECT, INSERT and lease/progress/finish UPDATE; completed runs immutable. Notice SELECT, INSERT.        |
| `idempotency`, `outbox`                  | Existing finance store. Scope API replay by unit, subject, operation, target and request digest. Store references to a response projection; recheck access when rehydrating. Permanent keys, business unique IDs and replay digests never expire while proof must remain.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Existing finance grants.                                                                                 |

Provider external IDs and stable references use domain-separated digests and encrypted identifiers where report
inquiry needs exact text. Key rotation preserves old dedupe recognition. Keep verified signed envelope metadata and
canonical records, with raw evidence only when required by an approved policy. Keep banking archives and applicable
tax proof for their legal period and location; shorter expiry for downloaded files does not erase underlying proof.
[Financial records and PDP](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

Migration adds the tables and ledger postings without editing old journals, applicant or balance rows. Install owner
permissions and merchant binding schema before shadow reconciliation. No automatic imports of pre-Cendekia bank
transactions as new receipts. A school-approved cutover date, opening provider clearing and identifiable legacy
items are required. Post any documented opening journal as a separate reviewed migration with a unique source
reference under the approved ledger rules, or launch at zero clearing after legacy provider batches finish.

## Behaviour

### Provision and verify

```mermaid
stateDiagram-v2
    [*] --> Preparing
    Preparing --> Ready: provider reference verified
    Preparing --> Failed: definitive rejection
    Preparing --> Suspended: scope or authority withdrawn
    Ready --> Expired: fixed expiry or superseded quote
    Ready --> Suspended: channel or authority withdrawn
    Suspended --> [*]
    Expired --> [*]
    Failed --> [*]
```

```mermaid
sequenceDiagram
    actor Guardian
    participant Fees as School web and finance
    participant PJP as School payment provider
    participant Inbox as Verified ingress and queue
    participant Ledger as Collection ledger and fee allocation
    participant Bank as School bank and statement
    Guardian->>Fees: Request VA or dynamic QR for invoice
    Fees-->>Guardian: Pending instruction and status URL
    Fees->>PJP: Issue with stable provisioning key
    PJP-->>Fees: Merchant instrument and expiry
    Guardian->>PJP: Pay using provider rail
    PJP->>Inbox: Signed event
    Inbox-->>PJP: Acknowledge durable acceptance
    Inbox->>PJP: Fetch canonical payment status and amount
    Inbox->>Ledger: Capture gross, then apply eligible portion
    Ledger-->>Fees: 0019 receipt ID and remainder
    Guardian->>Fees: Read authorised status and receipt
    PJP->>Bank: Settle net to school
    Bank-->>Fees: Canonical statement credit
    Fees->>Ledger: Match provider batch, fees, refunds and bank credit
```

A guardian session first proves membership, current child binding and purpose-specific processing authority.
Scope before reading even instrument type or a cached response. Capability reads return no fee channels when only Savings is active. Instruction polling checks the instrument purpose and its own entitlement. A staff receipt uses 0019 access. When issuing
an invoice VA or dynamic QR, validate the current invoice version and amount before accepting the request and
recheck before first provider dispatch. Never change the amount of a live fixed instrument. If the balance changed,
suspend the old intent locally and ask the guardian to request a new one. Ask the provider for a fresh instruction
only after query or idempotent replay proves the earlier issuance outcome. On a transient or unknown result,
retry at 1, 5, 15 and 60 minutes, then resume in the daily job or mark review when the fixed expiry elapsed.
On a definitive decline return failed. No HTTP worker waits inside a DB transaction for a provider session.

For static VA, serialise on binding and pupil when creating its persistent mapping. Any subsequent invoice
instruction for that pupil points to the same internal instrument. The school's statement of allocation shows
oldest payable invoices first. A fresh request never recycles an old pupil's VA for another pupil. Local suspension
hides display and automatic allocation. The school retires the provider instrument in its merchant console where
available. Continued provider credits to a suspended route are still verified and put in suspense.

Accept only the route's approved provider representation up to 256 KiB including any decompressed bytes.
Require an authenticated provider merchant and exact environment plus event ID and signed time or a provider
profile equivalent with documented freshness. For the default profile allow a 5-minute freshness window with
clock drift included. A stale event can acknowledge a previously accepted exact identity and digest only after
signature verification with retained accepted keys. New stale evidence needs an authenticated enquiry or
reconciliation pull. Never verify a parsed/re-serialized body or a credential selected from unauthenticated
payload content. A newly conflicting signed event is quarantined and checked through an authenticated inquiry;
an unsigned event/redirect cannot create the capture. Use constant-time verification where the algorithm
requires it. Restrict raw bytes and keys to the adapter. Generic failures disclose no binding existence.

Resolve the verified unit and atomically store the immutable event, audit and queued work before acknowledgement.
No provider fetch runs before signature acceptance unless a separate authenticated daily/scheduled inquiry ran.
The worker verifies canonical capture scope and final paid state against the provider. It derives the IDR amount
and source date from authenticated evidence. A duplicate webhook and a poll referring to one provider payment
yield one capture under the unique identity. A later failed/pending status cannot downgrade a confirmed capture.
Conflicting final facts hold the attempt for reconciliation and never overwrite original evidence.

### Capture and allocation

For a known collectible target, the worker locks the existing 0019 invoices in ascending ID order, then calculates
the application in due day/ID order. A static VA allocates at most twelve oldest positive balances for its pupil
with current fee authority. Fixed invoice VA applies only to its original invoice and accepts partial payment
only when the chosen provider supports variable or partial collection for it. A dynamic QR is a fixed amount:
an unexpected positive amount that differs from its issued amount goes to suspense. If the fixed amount
matched the request but the invoice balance fell while payment was in flight, apply up to current collectible
balance if authority is still valid and hold the remainder. Compare received time to instrument expiry; arrival
of a callback after expiry does not make a timely payment late. Credits after expiry or to a suspended/mismatched
instrument need review.

Capture (FR-006) commits first, with no dependency on a fee application. A later application transaction locks the
capture and target state, calls 0019 using the internal system scope and immutable application ID, then releases
exactly that amount from suspense. If 0019 rejects, roll back the entire application and leave capture evidence.
When the installed 0019 authority guard blocks a real receipt for a public or unverified unit, no invoice is
created or paid. Only refund or confirmed evidence resolution remains available.

Apply no more than once per capture in the default release. An excess after partial application is refundable
unallocated money, never a new family balance. An unidentified capture awaiting its first application can be
proposed against authorised existing invoices for one pupil, with approved school evidence linking the payer and
target. Confirm a fixed-instrument allocation still points to the original invoice and a static VA still belongs
to the originally bound pupil. Never remap an existing fixed VA or QR to a different pupil. Reserve the intended
amount while reviewing. Reject a new proposal against a capture that already has a successful application, including its overpayment remainder. Rejected or failed-to-apply matches release it. Get a new proposal on changed terms rather
than silently replacing its target.

For each capture compute available suspense as gross minus net applied, total posted refunds, pending match
reservations and pending suspense refund reservations. A posted applied refund reduces net applied by the same
amount it adds to refunded, so it never increases the unallocated balance. An applied refund reservation reduces
available applied funds only. A verified pending provider status changes no posted totals. Enforce these formulas and
non-negative balances under the capture lock. Preserve original applied amounts in immutable application rows.

At each transaction, check persisted idempotency key before business writes; recheck read access before replay.
Use one scoped `InTenantBatch`, posting calendar first among shared ledger locks, relationship/authority reads,
then sorted invoice row locks and canonical bank claims as required by 0019. Capture locks precede nested
application-specific work. Other 0020 settlement and refund commands use the same shared order, then the affected
capture IDs ascending where needed and ledger locks in engine order. No 0019 counter handler waits for a 0020
capture lock after acquiring a fee invoice lock. A retry after deadlock keeps the same source IDs. Enforce checked
sums before funds are reserved, and never split a duplicate or conflicting capture into different source IDs.

### Journals, settlement and refunds

| Fact                               | Debit                                                                                           | Credit                                  | Guard and idempotency                                                                                                                |
| ---------------------------------- | ----------------------------------------------------------------------------------------------- | --------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| Provider paid capture              | Fee clearing                                                                                    | Fee gateway suspense                    | Unique capture ID and provider payment, gross principal.                                                                             |
| Applied fee from capture           | Fee clearing, then fee gateway suspense                                                         | Pupil fee receivable, then fee clearing | Existing 0019 journal first, then equal release journal in same transaction. Same application ID and gross applied portion.          |
| Confirmed unapplied refund         | Fee gateway suspense                                                                            | Fee refund payable                      | Verified provider refund and approved hold of equal amount. Unique refund ID.                                                        |
| Confirmed applied refund (gated)   | Pupil fee receivable                                                                            | Fee refund payable                      | Proposed 0019 refund extension restores original applied amount, with unique refund ID and linked correction receipt.                |
| Net bank settlement                | Fee bank for net; gateway expense for actual fees; refund payable for verified withheld refunds | Fee clearing for verified gross         | One batch journal, confirmed paid status, complete included lines and unique reconciled bank credit. Omit zero legs.                 |
| Separate provider debit for refund | Fee refund payable                                                                              | Fee bank                                | Approved and confirmed refund plus one matched, distinct bank debit. A refund settled by withholding cannot also use a debit.        |
| Optional settled Savings capture   | Savings suspense                                                                                | Student savings liability               | After matched Savings settlement, use existing Savings receipt and dedicated posted principal. No fee receipts or unit-fee clearing. |

Example: capture Rp150.000 and bill Rp125.000. Clearing is Rp150.000, Rp125.000 of receivable is paid and
suspense holds Rp25.000. If approved education QRIS MDR is Rp900 and the whole capture is remitted before any
refund, the school receives Rp149.100 and records Rp900 expense. If an eligible refund of Rp25.000 is confirmed
first and withheld in that same batch, the school receives Rp124.100, with Rp25.000 debited from refund payable,
Rp900 charged as expense and Rp150.000 cleared. The invoice remains paid Rp125.000 in both cases.
A confirmation from the real selected provider supplies the actual rounding and permitted fee components.

Compare settlement details to the immutable capture and verified refund evidence by provider IDs and binding.
Each capture's gross and each withheld refund may settle only once. Check that gross minus documented fee
components minus confirmed withheld refunds equals the provider net. MDR comparisons use transaction gross and
effective approved terms per transaction. Match the net to the verified bank credit in the configured account by
canonical destination and reference; if the provider does not supply the reference, only a documented profile
pairing with known settlement date bounds, currency and additional bank identifier may match automatically.
Equal amounts alone never prove a match. Ambiguous, split, conflicting, missing and negative settlements remain
exceptions. A zero-net case may post clearing against proven fees and refunds without a bank leg only if the
approved provider profile can prove final zero net. Require double-entry validation and separate non-negative
balances. Unknown fee, mismatch, mixed purpose, duplicate bank credit or incomplete evidence prohibits automatic post.

Claim the unique incoming bank credit through the 0019 registry before the settlement journal posts.
An existing counter claim yields a finance exception and no second credit. A settlement evidence revision after
posting needs a reviewed ledger reversal/correction and new statement evidence, never a rewrite of financial rows.
Manual refunds use the approved original-provider destination. The school enters the internal approval reference
in the merchant console or provides a verified provider reference linkage through the approved operating
process. Acceptance requires an exact original payment, reference, merchant, currency and amount match. A
reference can correspond to at most one Cendekia refund. Pending and unknown statuses keep the hold while
enquiry and periodic reconciliation progress. A documented definitive failure releases the hold. An unapproved
provider refund remains review evidence, prevents marking the affected batch reconciled and cannot secretly
reopen receivables. A confirmed-but-unposted refund preserves the provider proof and retries the same posting
until prerequisites are resolved. Show a correction receipt only after the applied-refund extension commits.
Unapplied refunds use the approved refund record, provider proof and staff receipt evidence without a fictitious
original invoice receipt.

```mermaid
stateDiagram-v2
    [*] --> Proposed
    Proposed --> Rejected: independent decision releases hold
    Proposed --> Approved: distinct checker
    Approved --> Submitted: verified provider correlation
    Submitted --> Confirmed: provider proves return
    Submitted --> Failed: definitive failure releases hold
    Approved --> NeedsReview: unknown or incompatible evidence
    Confirmed --> Posted: journals and any correction receipt commit
    Confirmed --> NeedsReview: posting prerequisites fail
    NeedsReview --> Confirmed: authoritative proof and prerequisites recovered
    NeedsReview --> Failed: definitive provider failure
```

### Daily jobs and optional Savings

Run daily after 05:00 Asia/Jakarta for the prior school day and retain the provider's actual time/window
boundary. A settlement that has not reached the contractually expected date is pending. Report missing bank/provider evidence as an exception once that due window expires. Keep all needed binding references, including retired ones with pending balances. Process bounded,
checkpointed provider pages and compare confirmations, refunds, settled batches, bank proof, eligible 0019
allocations and receipts against scoped journals. The unit-level proof is clearing = posted gross less gross settled; gateway suspense = unallocated gross less posted suspense refunds; refund payable = confirmed posted refunds less released funding. Include reservations separately as encumbrances. A receipt total mismatch or any inconsistent side bars a matched run. A read-only comparison builds a versioned report from a single
consistent snapshot after its writes. If a source is unavailable, preserve the current cursor and mark incomplete.
Keep open review rows across retry attempts and keep prior terminal snapshots immutable. A notice includes count
and period, uses one unit/day/recipient dedupe key, and can be retried without reposting settlements. Applying
confirmed earlier provider facts uses today's open ledger day if the original day is locked. Record separately
the actual school date for aging and the accounting posting day for ledger reconciliation.

If fee rollout or entitlement suspends writes, stop new instruments, matching decisions and refund requests.
Keep the signed ingress open for verified former binding obligations. Record real money in scoped suspense and
allow provider-evidence reconciliation and posting of existing settlements and previously authorised refunds
under a narrowly scoped system actor. Do not apply new money to a bill while fee writes are disabled. If no
operator write is allowed for aged suspense, the school's named offboarding owner works in the provider console
with documented proof. The platform retains the exception and account balances for supervised review.

Leave `finance.savings_va_topup` off unless a dedicated binding and bank, local legal and Savings activation
clearance, current 0001 contract and approved provider support are proved. Optional uses a fixed VA per top-up
request. Capture receives the same verified/pending semantics into dedicated Savings clearing and suspense.
Settlement pairs its dedicated merchant and bank evidence. Only after that match and rechecking an eligible
account may the 0001 post move full student principal out of Savings suspense to Savings liability. The school
absorbs provider expense using its own accounting; no customer charge, interest, school-fee allocation or payout
is attached. Ineligible or ambiguous top-ups remain separate suspense for supervised return through the original
rail. If election of a Savings instrument is off, no user can send new instructions through this route.

## Threat model

Assets include merchant routing and signing material, national-identity-free pupil mappings, bank evidence,
school clearing and suspense journals, and protected receipts. Actors include authorised guardians, treasury,
principal approvers, provider service principals, scheduled workers and untrusted external callers.

| Abuse or failure                                                                 | Control and proof                                                                                                                                        |
| -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Spoofed or replayed callback inflates a pupil's paid balance                     | Verify binding and signed raw bytes, confirm via authenticated inquiry, lock unique event/payment keys, no redirect trust. AC-005 and AC-006.            |
| Legitimate payment sent to a different foundation unit                           | Merchant/environment uniqueness, one unit before lookup, RLS and pinned invoice/mapping. AC-003 and AC-010.                                              |
| Two workers post the same deposit or settlement                                  | Permanent capture, application, refund and bank claims plus transactionally coupled journals. AC-006, AC-011 and AC-014.                                 |
| Staff hide a public levy as an online payment                                    | Authoritative fee rule at creation and matching; actual valid unallocated credits go to suspense. AC-002 and AC-017.                                     |
| Staff reuse KIP, receipt or register evidence to reveal a pupil's identity       | Scoped child authority check before every read and dispatch; no national ID, shared merchant credential or receipt reference as auth. AC-003 and AC-004. |
| Staff change a refund destination or over-refund                                 | Original rail only, reviewer separation, verified provider object, unique reservation and funding claim. AC-012, AC-013 and AC-014.                      |
| Approved merchant expense is passed through to guardian or hidden in suspense    | No payer surcharge, expected MDR check, gross principal allocation and actual settlement fee journal. AC-010 and AC-011.                                 |
| Ledger failure after acknowledgement produces paid UI or destroys money evidence | Durable capture intake, separate verified provider proof, balanced atomic posting, repeatable reports. AC-007 and AC-015.                                |
| Bank file injects duplicates or wrong account evidence                           | Restricted format and account allowlist, canonical scoped bank IDs, whole-file validation, shared claim. AC-009 and AC-011.                              |
| Optional Savings mixes principal with fees or an unclaimed payout                | Separate routing and custody, after-settlement guard and 0001 proof, refundable suspense only. AC-019.                                                   |

## Acceptance Criteria

### AC-001: C1 happy path: invoice instructions and school receipt

Covers: FR-001, FR-002, FR-003, FR-004, FR-006, FR-007, BR-004, BR-006, UX-001

Given one authorised private MI with a positive v0.3 fee bill and enabled invoice VA and dynamic QRIS, When a verified guardian requests each supported channel and pays one of them, Then the provider instructions bind the selected invoice and its amount, only one relevant payment allocation commits on a verified credit, and the guardian can open the unchanged 0019 numbered receipt.

### AC-002: C2 validation: public and unverified unit restrictions

Covers: FR-001, FR-002, FR-007, FR-009, BR-001, UX-001

Given a state madrasah, a public SD, and a private unit without current collection authority or approved merchant evidence, When a guardian or worker attempts to open a compulsory collection or attach a genuine late credit to a bill, Then issuance and allocation are refused, the verified receipt of money stays in unit suspense with a review reason, and no compulsory invoice or 0019 receipt is created by 0020.

### AC-003: C4 tenancy: merchant binding and household isolation

Covers: FR-001, FR-002, FR-004, FR-005, FR-008, FR-010, FR-015, FR-017, BR-001, BR-007

Given two units in one foundation, When a guardian or treasury session guesses a different unit's instruction, statement or capture ID, forges a unit header, or a signed callback names the wrong merchant for an otherwise valid route, Then no foreign data or journal is accessible. A correctly scoped cross-unit ID returns 404 and a forged membership returns 403. DB application role tests prove isolated read and write for each table.

### AC-004: C3 permission: withdrawn guardian authority and role gates

Covers: FR-002, FR-004, FR-008, FR-013, FR-015, BR-005, BR-007, UX-001

Given a former guardian link, an unrelated guardian and a teller, When they request payment payloads, receipt IDs or refund and allocation actions outside their rights, Then access fails without leaking amounts, authority history or bank evidence. The treasurer's permitted operations remain visible and a prior idempotency key grants no subsequent access.

### AC-005: C2 validation: authentic ingress

Covers: FR-005, FR-006, BR-001, BR-003, BR-007, NFR-003

Given invalid, missing, stale or mismatched signatures, an oversized body and a browser redirect, When ingress or the confirmation worker sees those inputs, Then none creates a capture or paid status. Given a properly signed fresh event for the selected merchant, When the request commits immutable inbox and work, Then it is acknowledged without waiting for a provider query.

### AC-006: C5 concurrency: event and payment replay

Covers: FR-005, FR-006, FR-007, FR-009, BR-003, BR-004, NFR-002

Given a verified provider event and an inquiry naming one capture, When they are processed in parallel and the event is retried after restart, Then one gross journal and one application are recorded. When a different signed payload repeats the same identity, Then it creates a quarantined observation, does not mutate the original, and triggers an authenticated check.

### AC-007: C10 external failure: issuance and durable processing

Covers: FR-003, FR-005, FR-006, FR-009, FR-012, BR-003, NFR-001, UX-001, UX-003

Given the provider created the VA but its response was lost, When requests and jobs retry with the same provisioning key, Then only the existing confirmed VA can be returned and the guardian sees preparing until known. Given the inbox cannot commit, When the callback is received, Then the response is retryable and there is no false posted balance. If the inquiry is down after durable acceptance, evidence remains queued.

### AC-008: C6 money and limits: static VA partial and excess

Covers: FR-002, FR-004, FR-006, FR-007, FR-008, FR-009, BR-003, BR-004, UX-001, UX-002

Given a static VA for one pupil and current balances ordered by due date, When a partial payment arrives, Then the oldest bills take only their actual allocated portion. When an excess arrives, Then the cap is current unpaid across at most twelve bills, the remainder stays in suspense, and a single capture produces at most one 0019 recorded application. A duplicate invoice, another pupil, a closed bill or a claimed excess cannot be allocated through manual review.

### AC-009: C2 validation: bank file shape, account and duplicates

Covers: FR-010, FR-011, FR-012, BR-001, BR-003, BR-008, NFR-003

Given one transaction listed in two authorised statement extracts and a failed extract with the wrong bank account, oversized data or unstable canonical IDs, When the treasurer uploads them, Then the valid evidence identity is reused and the invalid file produces no published bank evidence, settlement or accounting entry.

### AC-010: C6 money and limits: education MDR and real net

Covers: FR-006, FR-007, FR-011, BR-001, BR-002, BR-006, UX-002

Given an education-category Rp150.000 QRIS capture and a provider-confirmed compliant Rp900 MDR with no extra fee, When the matching bank shows Rp149.100, Then settlement posts bank Rp149.100 and expense Rp900 against gross clearing Rp150.000 and the bill still receives Rp150.000 principal if payable. A fee or net mismatch, distinct merchant, or identical bank amount without attributable evidence cannot settle automatically.

### AC-011: C5 concurrency: cross-path bank credit and settlement

Covers: FR-009, FR-010, FR-011, FR-012, BR-003, BR-008, NFR-002

Given two settlement workers and a counter attempt competing for one canonical incoming credit, When all try to commit and one holds the claim, Then only one bank posting can succeed. If 0019 already holds the credit, 0020 reports conflict without another credit. A second batch cannot consume the same capture gross or withheld refund.

### AC-012: C3 permission: match and refund checker separation

Covers: FR-008, FR-009, FR-013, FR-014, BR-005, UX-002

Given a treasury request and a principal account belonging to the same staff person, When the maker tries to approve either type of request, or an approver sends a stale If-Match, Then the action is refused, shifts no reserved money and emits no successful journal. A different principal may reject and release the matching or refund hold.

### AC-013: C6 money and limits: refunds against original rail

Covers: FR-007, FR-008, FR-013, FR-014, BR-003, BR-004, BR-005, UX-002

Given a Rp25.000 suspense remainder and no destination overrides allowed, When the school approves and the provider confirms Rp20.000 returned through the original rail, Then only Rp20.000 transfers from suspense to refund payable, Rp5.000 stays available and no fee receipt is invented. An unapproved provider refund, mismatched amount, or request above available funds goes to review or is refused without silently changing the invoice.

### AC-014: C5 concurrency: refund confirmation and discharge

Covers: FR-013, FR-014, FR-011, BR-003, BR-005, NFR-002

Given an approved original-provider refund, two identical verified confirmations and competing withholding and separate debit evidence, When workers race, Then one refund posts and its funding liability is discharged once. With the applied-refund flag off, an applied request is refused. With the extension enabled, one full remaining applied refund restores original receivable allocations and yields one correction receipt.

### AC-015: C11 reports and export: daily proof and retry

Covers: FR-009, FR-010, FR-011, FR-012, FR-015, BR-006, BR-007, NFR-002, UX-002

Given simulations with a missing report, one settled batch, incomplete evidence and a locked earlier school day, When the morning job runs and the treasurer retries after evidence arrives, Then the first run remains immutable and incomplete, later runs reconcile or show concrete exceptions, and journals use the open date while original evidence dates remain visible. An export matches the scoped report and changes no journal.

### AC-016: C8 notice: review alert and status projection

Covers: FR-004, FR-007, FR-012, FR-015, BR-007, UX-001, UX-002

Given a late or unmatched credit and a reconciliation notification retry, When staff and a linked guardian view their respective routes, Then staff see the queue and one aggregate in-app notice per day, and the guardian sees only the attributed status and any actual applied receipt for their child. No notice reveals proof or identity details.

### AC-017: C9 entitlement: safe drain while paused

Covers: FR-001, FR-003, FR-004, FR-005, FR-006, FR-007, FR-014, FR-016, BR-003

Given a lapsed or disabled unit with instructions in flight, When users try to perform new money changes and an authenticated capture or already approved refund arrives, Then user writes receive the relevant 403, permitted history stays readable under the entitlement rules, and signed money evidence can post in the drain workflow without a new invoice application. The provider transaction remains traceable.

### AC-018: C7 audit: restrictive evidence and fail-closed reads

Covers: FR-004, FR-005, FR-008, FR-010, FR-012, FR-013, FR-014, FR-015, BR-007

Given a protected payment detail, statement file and refund approval, When a scoped actor or service reads and writes them, Then the audit trail contains actor, role, unit, action, IDs and allowed changes with no VA, QR, secret or child vulnerability details. Failed required audit returns no read or committed financial change. Dropped exports never extend access to another unit.

### AC-019: C6 money and limits: optional settled Savings VA

Covers: FR-003, FR-005, FR-006, FR-011, FR-014, FR-016, FR-017, BR-001, BR-002, BR-003, BR-007

Given a dedicated Savings route and a still-eligible account, When a VA credit first arrives and later settles, Then Savings increases exactly once only after settlement, with no deduction for expense and no fee posting. With the flag disabled, a mismatched amount, an inactive account, an unverified guardian, or expired regional permission, Then no new top-up posts and real funds evidence remains in dedicated review.

### AC-020: C12 usability: accessible instructions and review

Covers: FR-002, FR-003, FR-004, FR-012, FR-015, NFR-001, NFR-003, UX-001, UX-002, UX-003

Given the staging dataset and guardians using a narrow phone and keyboard and screen reader, When they issue an instruction, lose a response and recover it, and staff review an exception, Then readable amounts, merchant, channel, expiry and status announcements remain available at 200% zoom, the UI keeps the original key, and measured GET and callback p95 meet their budgets.

### AC-021: C2 validation: fixed amount and stale target race

Covers: FR-002, FR-003, FR-007, FR-008, FR-009, BR-004, BR-006

Given a fixed QR or VA whose prior invoice has since changed or whose deadline has passed, When staff or the provider supplies fixed-amount evidence, Then an issued QR of the wrong amount, late credit or missing authority goes to suspense and cannot be sent to another pupil's invoice. On-time callback delay alone does not make a payment late. Version drift before first issuance does not create a payable with the stale amount.

### AC-022: C1, C2, C5, C6 direct credits

Covers: FR-018, FR-019, FR-020, UX-004, BR-003

Given a file with overlapping lines and two identical bill amounts, when uploaded twice then the same credit appears
once and ambiguity gets no suggestion. Given a unique match, when checked against the bank and confirmed twice
then one payment, journal and receipt exist. A stale version, another reference, conflicting file, racing counter
or reused key with a different body cannot create a second receipt or change the evidence.

### AC-023: C3, C4, C9, C12 statement privacy

Covers: FR-015, FR-016, FR-018, FR-019, FR-020, UX-004

Given a private authorised test school, when a principal opens the queue then only inspection is available.
Another unit cannot confirm a line, a teller cannot import or confirm, and a family cannot read the table.
A lapsed module remains readable. A paused rollout denies access. A failed request keeps the form at phone width.

## Stories

| Story    | Title                                                                              | Delivers                                                   | Depends on                                          | Size |
| -------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------- | --------------------------------------------------- | ---- |
| ST-27.0  | Contract: operations with 501 responses and the provider-neutral boundaries        | Contract, AC-002, AC-003, AC-005 request and problem cases | —                                                   | S    |
| ST-27.1  | Backend: merchant registry, scoped storage and provider provisioning lifecycle     | AC-001–AC-004, AC-007, AC-021                              | ST-27.0, 0004 and 0005 additions                    | M    |
| ST-27.2  | Backend: verified ingress, inquiry and append-only capture                         | AC-003, AC-005, AC-006, AC-007, AC-017                     | ST-27.1, 0011 addition                              | M    |
| ST-27.3  | Backend: static and invoice allocation, exception proposals, existing fee receipts | AC-001, AC-002, AC-008, AC-012, AC-021                     | ST-27.2, 0019 fee projection                        | M    |
| ST-27.4  | Backend: statement import and canonical evidence                                   | AC-003, AC-009, AC-011, AC-018                             | ST-27.1, 0008 and 0012 additions                    | M    |
| ST-27.5  | Backend: provider settlements, expense verification and bank claims                | AC-010, AC-011, AC-015                                     | ST-27.2, ST-27.4, 0019 bank claim                   | M    |
| ST-27.6  | Backend: original-rail refund approval, confirmation and funding journal           | AC-012–AC-014, AC-017                                      | ST-27.2, ST-27.5                                    | M    |
| ST-27.7  | Backend: applied refunds under flag                                                | AC-013, AC-014                                             | ST-27.6, approved 0019 refund extension             | S    |
| ST-27.8  | Backend: daily reconciliation, user retry, outbox and aggregate export             | AC-007, AC-015, AC-016, AC-018                             | ST-27.3, ST-27.5, ST-27.6, 0015 addition            | M    |
| ST-27.9  | Adapter: first provider's certified wire profile and contract fixtures             | AC-005, AC-006, AC-007, AC-009, AC-010, AC-014             | ST-27.0, provider selection                         | M    |
| ST-27.10 | Web: scoped VA and QRIS screens, progress and receipt link                         | AC-001–AC-004, AC-007, AC-020                              | ST-27.0                                             | M    |
| ST-27.11 | Web: staff exceptions, refund queue, statement and reconciliation                  | AC-008–AC-016, AC-018, AC-020                              | ST-27.0                                             | M    |
| ST-27.12 | Optional: dedicated settled Savings VA top-up                                      | AC-019                                                     | ST-27.5, ST-27.6, 0001 extension and legal approval | M    |
| ST-27.13 | Staging: provider shadow reconciliation, cutover and drain exercise                | AC-006, AC-007, AC-011, AC-014–AC-018, AC-020              | ST-27.8–ST-27.11                                    | S    |

## Rollout

Use `finance.gateway_collection` as the per-unit launch and pause flag. `finance.gateway_applied_refunds`
and `finance.savings_va_topup` start off. A merchant profile and school fee policy are verified data, independent
of rollout flags. Run additive migrations and deploy contract handlers dark. Test protected child binding, witnessed
school merchant enrollment, direct bank deposit, settled refund, key rotation and retry using synthetic staging
accounts. Shadow validate one provider's exported statements before reporting a live batch. Enable the first private
unit's one certified rail after a supervised first collection, settlement and bank reconciliation exercise. Add
the second rail only after its independent fixed or static matching proof. Public or unverified units receive
no fee instructions. Never enable guardian access on email-domain or unverified account links.

Pause new instructions and user money changes when the school requests it or evidence breaks. Keep the old
binding, keys within approved overlap, provider inquiry credentials and scheduled safety processing until outstanding
credits, refunds and settlement proofs are accounted for or formally transferred to school offboarding.
Rotate instruments and resource access on merchant changes while keeping canonical evidence and historical
receipts. Revert a ledger mistake through approved reversing entries. Existing counter operation under 0019
is independent of gateway rollout.

## Open Questions

- [BLOCKING] Which authorised provider and first unit have approved merchant KYC, canonical payment/bank IDs, signed webhook profile, certified channels, definitive refund evidence and an agreed settlement report and bank format? No live instruments before this evidence is accepted.
- [BLOCKING] Who confirms the first unit's approved fee authority, guardian binding and child data processing before it opens online collection under 0019? Public or unresolved units remain blocked.
- [BLOCKING] Who approves the clearing/suspense/fee and refund funding treatment, bank-credit sharing with 0019, and legacy cutover for the first merchant? No live ledger posting before desk and provider credits can be distinguished.
- [NON-BLOCKING] Release v0.4.0, for 0027. The gateway payment search source is built with spec 0027.

## Changes

- 26 December 2026. Added the direct-credit path under the independent bank statement switch, corrected
  the education MDR and narrowed the first provider scope. See [D90](../plans/decisions.md#d90).

- 2026-12-05: Drafted EP-27 gateway instructions, authenticated capture, settlement evidence, review, refund and optional Savings boundary.

- 6 December 2026: declared contracts requested by later specs (0001, 0003, 0004, 0005, 0008, 0011, 0012, 0015).

- 6 December 2026: declared contracts requested by later specs (0021, 0027).

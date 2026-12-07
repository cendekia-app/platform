# 0019. Student fees (SPP)

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.3.0
Epics: EP-26
Modules: finance, org, roster, people, access, privacy, audit, entitlement, setting, document, notify, engines/ledger, apps/frontend/web
Depends on: 0003 (subject and verified guardian identity), 0004 (unit, letterhead and fee authority), 0005 (permissions and guardian relation), 0006 (entitlement), 0007 (people, roster and fee snapshots), 0008 (exports), 0009 (audit and proposed processing authority), 0010 (numbering), 0011 (ledger and account kinds), 0012 (posting calendar and fee custody), 0015 (staff notices and fee review template)
Updated: 2026-12-05

## Summary for approval

- **Decides:** a school that may charge fees approves a yearly fee plan (principal, not its maker), bills eligible
  pupils, records cash and transfers at the desk with numbered receipts from 0010's `finance.receipt` series, and
  reconciles collections against what is owed every night. A public unit records voluntary contributions without any
  obligation. Relief, corrections and plan publishing each need a second person (`422 same-person-refused`).
- **Leaves out:** online payment (0020); committee campaigns; guardian accounts (0025). The guardian web view of
  bills and receipts is in the contract but switches on in v0.4.0 with 0025's guardian sessions; v0.3.0 is
  staff-only with printed bills and receipts.
- **Assumed defaults a reviewer may strike:** one pupil per receipt; the 0020 handoff stays off until tested.
- **Risks:** a school charging a fee it may not lawfully charge (authority record required, BLOCKING); children's
  data in guardian views (off until v0.4.0).
- **Release split:** v0.3.0, except ST-26.15 (guardian view, v0.4.0).

## Objective

A school that may charge fees can approve a yearly plan, bill eligible pupils and reconcile what the desk collected against what is still owed. A public unit can record actual voluntary contributions without creating an obligation. From v0.4.0, with the guardian sessions of 0025, a guardian can also see the charges, credits, payments and receipts for their linked child; in v0.3.0 collection is staff-only and guardians get printed bills and receipts. The first paid school's month-end acceptance is zero unexplained differences among outstanding invoices, posted receivables and verified payment receipts.

## Evidence and assumptions

- _Sumbangan_ (voluntary contribution) and _pungutan_ (compulsory levy) are distinct. The committee may raise aid or voluntary contributions under the prescribed process, while levies by a committee are prohibited. Public basic education and the financing of qualifying private basic schools are subject to additional rules. This release applies a conservative no-compulsory-fees product rule to all public units, including state madrasah, and requires separately verified authority for private units. [Permendikbud 75/2016 arts. 10, 12](https://www.peraturan.go.id/files/bn2101-2016.pdf) · [School financing scope](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- A _yayasan_ (foundation) can operate both _sekolah_ (schools) and _madrasah_ (Islamic schools) with separate authorities and books. Dapodik and EMIS identity aid operator reconciliation. The billing key is Cendekia's unit-local student ID. Neither external registry, nor a registry number supplied at the desk, decides eligibility or access. [External identifiers](../architecture/external-systems.md#4-identifiers)
- The _tahun ajaran_ (school year) commonly spans July through June across two semesters. Use the unit's recorded term boundaries, Cendekia school days in Asia/Jakarta and ISO calendar months as distinct fields. [Calendar and custody practice](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- A _bendahara_ (treasurer) can verify an incoming transfer from the school's bank records and retain the bank transaction reference. A slip from a payer indicates a claim awaiting verification. The _kuitansi_ (receipt) proves the recorded collection and has a durable number. QRIS and virtual accounts are provider flows with separate fee, settlement and reconciliation rules. [Payment rails](../architecture/external-systems.md#banks-virtual-accounts-qris-and-gateways) · [Receipt rules](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- KIP is a programme credential and PIP has distinct nomination and award stages. Any school fee relief based on KIP/PIP needs a school decision. PIP money is outside this ledger. [PIP and KIP](../architecture/external-systems.md#sipintar-pip-and-kip)
- The draft assumes a fixed amount in rupiah or a rate in whole basis points, a single relief decision per occurrence, and no automatic period generation. It assumes the counter records only one pupil per fee receipt and can allocate it across up to twelve bills. Mixed-pupil transfers remain exceptions with no fee posting until the bank or approved operating procedure supplies a safe allocation path.

## Non-Goals

- Initiating payments, QRIS/VA issuance, online callbacks, fees, settlement, bank statement import and automated bank matching live in 0020 (EP-27). This spec records checked cash and transfers already received by the school.
- Cendekia subscription charges, PIP disbursement, savings deductions, family credits, processing cash refunds, general ledger reporting, statutory revenue recognition, and cross-unit cash movement are separate workflows.
- A missed or unpaid bill does not affect report cards, exam access, diplomas, placement or enrolment. This follows the [PRD exclusions](../../PRD.md).
- Committee campaigns, pledges and committee bank accounting are outside EP-26. Record only an actual contribution the unit is authorised to receive itself. Guardian account provisioning and mobile push live in 0025. EP-26 delivers an authenticated web projection when an approved guardian binding is present, plus staff-issued receipts at launch.

## Requirements

### Authority and plans

- FR-001: When a treasurer creates a plan, the system shall bind it to one scoped unit, school year, fee code and fee kind, with a positive whole-rupiah amount and a schedule. The kinds are monthly SPP, admission fee (_uang pangkal_), re-enrolment (_daftar ulang_) and activity fee. The unit fee authority shall permit the intended fee kind before a draft can be created or edited. [School financing](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- FR-002: When a principal other than the maker publishes a valid draft, the system shall freeze it and record the scope, approval and authority revision. When a principal archives a plan, the system shall stop further issuance from it and preserve issued invoices. A later plan with the same year and fee code may replace it after archival without resetting occurrence uniqueness.
- FR-003: If the unit is public, including a state madrasah, or has unknown ownership, then the system shall refuse all compulsory fee drafts, publication, previews, issuance and collection. If a private unit's authority is missing, expired, mismatched or excludes the fee kind, then the system shall refuse those operations. The system shall recheck authority at commit and shall leave historical reads and authorised corrections available. [School financing](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- FR-004: When a bank-confirmed transfer or counted cash contribution is recorded, the system shall require known ownership and current authority for voluntary receipts and capture only the amount chosen and received, channel and proof. It shall post to the separate contribution account and issue a contribution receipt. No target amount, arrears, due date, obligation, reminder or student allocation exists in the contribution flow. [Committee and school financing](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

### Relief and bill runs

- FR-005: When a treasurer proposes fee relief for a student, plan and occurrence, the system shall save the reason code (sibling, orphan, scholarship, KIP/PIP or other approved relief), reference to the school's restricted evidence register, and exactly one fixed amount, rate or full waiver.
- FR-006: When a principal decides a pending relief request, the system shall require a distinct maker and shall approve or reject the request with a decision reason code. If the occurrence has been invoiced, the rule is stale, or another relief is approved for that pupil and occurrence, the system shall refuse approval. Post-issue relief uses FR-012. [PIP/KIP and data minimisation](../architecture/external-systems.md#sipintar-pip-and-kip)
- FR-007: When staff preview a bill run for one published plan, occurrence and at most 200 distinct student IDs, the system shall show eligible amounts, approved relief and ineligible or already billed rows. It shall seal a 15-minute digest of plan, authority, roster and relief state for the eligible selection. The preview shall create no receivable. Use the pupil's active placement on the eligibility day. [School calendar](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- FR-008: When a treasurer issues the reviewed selection, the system shall rebuild it under the write transaction and reject any changed input, authority, eligibility, amount or occurrence. The system shall create every selected invoice or roll back the run, post each positive net as a receivable with an income offset, and preserve fully waived invoices at zero with no journal. Ineligible or previously billed pupils must be removed before submitting a new preview.
- FR-009: If a scheduled occurrence or term boundary does not fit the plan's calendar, the choice of selected students is empty, or the due date precedes the issue date or the eligibility day is in the future, then the system shall refuse issuance. When a pupil transfers or graduates, the system shall leave existing invoices in the originating unit and exclude the pupil from occurrences for which they lack active placement.

### Counter, corrections and receipts

- FR-010: When a teller records cash or a treasurer verifies cash or a transfer, the system shall validate the same-pupil invoice allocations and record the exact amount received, receipt day and scoped custody destination. It shall allocate each payment under invoice locks, post cash or bank against receivables, and issue one numbered receipt in the transaction. A received day earlier than the posting day is retained separately. For a transfer, the treasurer supplies the bank credit reference, a school evidence reference and a statement that the credit was checked. [Custody and proof](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- FR-011: If an allocation exceeds its unpaid balance, mixes pupils, uses a wrong custody destination, or reuses the same bank credit without a valid replacement, then the system shall refuse the entire payment. If the bank credit cannot be verified, then the system shall record no payment and issue no receipt. An authenticated 0020 confirmation uses the same invoice invariants and canonical bank deduplication key when available.
- FR-012: When a treasurer proposes a reduction of an unpaid balance or reversal of an erroneous payment or contribution, the system shall record the target, amount where applicable, reason code and opaque evidence reference. When a different principal approves the proposal, the system shall revalidate the target under lock. It shall issue a separate credit note for a reduction or reverse the exact original journal and allocations where present, with a corrective receipt linked to the original. Rejection shall record its decision without posting. A reversal is a correction to the records and only proceeds when cash/bank evidence supports the correction. Actual money returned is outside 0019.
- FR-013: When a permitted user lists receipts or reads a receipt, the system shall return the requested records with committed number, dates, issuing unit, amount, method, safe references, breakdown and any correction link, as JSON or PDF. It shall use the frozen printable snapshot and label prior copies of reversed receipts as reversed. For amounts above Rp5,000,000, the system shall flag review of stamp duty applicability, without asserting that duty was paid. [Receipt rules](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- FR-014: If the same money command is retried, then the system shall replay the committed response to its authorised caller and shall not duplicate ledger entries, audit entries or receipt numbers. If the request or target differs for an existing key, then the system shall refuse with `idempotency-key-reused`.

### Statements, reminders and controls

- FR-015: When an authorised staff member lists invoices, payments or aging, the system shall return the scoped records and the server-calculated balance or aging for the requested school day. The export shall reconcile to the same aging calculation and preserve integer rupiah. When the nightly job compares invoices, allocations and financial journals, the system shall report mismatches by opaque IDs and mark the summary unreconciled.
- FR-016: (From v0.4.0, with 0025's verified guardian sessions; v0.3.0 gives guardians printed bills and receipts only.) When an authenticated guardian opens the web view, the system shall show only currently authorised linked pupils in the selected unit, unpaid and paid bills, due dates, generic relief amounts and their own fee receipts. If authority or the link has ended, then the system shall return no affected child data, including through a known receipt URL. No relief reason, household evidence or bank reference is disclosed. [Child data](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- FR-017: When an open invoice first reaches the day after its due date, then the system shall show an overdue reminder to an authorised guardian on view and include it in a deduplicated daily in-app reminder to the scoped treasurer. If dispatch fails, then the system shall retry without reissuing bills or receipts. No reminder is sent for contributions, waived invoices or paid invoices.
- FR-018: When a write commits, the system shall audit actor, role, unit, time, source, action and approved non-personal old and new values in the same transaction. When serving a sensitive read, it shall audit it before responding. If required audit or processing authority cannot be established, then it shall deny the operation without a financial side effect. [PDP](https://peraturan.bpk.go.id/Download/224884/UU_Nomor_27_Tahun_2022.pdf)
- FR-019: If finance entitlement is off, then the system shall hide and refuse the flow with `module-not-active`. If it has lapsed or rollout has disabled writes, then the system shall keep authorised historical reads and refuse writes. It shall pause bill reminders for inactive or lapsed subscriptions.
- FR-020: If the required roster/authority snapshot, ledger, numbering or audit write is unavailable, then the system shall roll back the entire command and return a retryable problem. If PDF rendering fails after a receipt was committed, then the system shall return a retryable problem for the read and continue to offer its JSON receipt.

### User experience

- UX-001: The plan and preview show `SPP bulanan`, `Uang pangkal`, `Daftar ulang`, `Biaya kegiatan`, `Potongan`, and `Bebas biaya` with amount and due date. A public unit sees `Catat sumbangan sukarela` and no bill creation action.
- UX-002: The counter shows `Tunai` or `Transfer terverifikasi`, allocations, change due outside the record and `Simpan pembayaran`. A timeout shows `Belum ada konfirmasi. Coba lagi.` and retains the same key. The screen offers `Unduh kuitansi` only after commit.
- UX-003: The guardian view shows `Tagihan`, `Jatuh tempo`, `Belum lunas`, `Lunas` and `Bebas biaya` as text with amount such as `Rp150.000`. The aging screen shows the report date and divides unpaid amounts into `Belum jatuh tempo`, `1–30 hari`, `31–60 hari`, `61–90 hari` and `Lebih dari 90 hari`.
- UX-004: Every list, dialog and receipt has keyboard focus in workflow order, labels read by a screen reader, and status changes announced without relying on colour. Provide a structured HTML receipt view alongside the PDF.

### Online collection handoff (0020)

- FR-021: When 0020 requests a collectible-fee snapshot, the system shall enforce the caller's verified unit scope, purpose and pupil relation, return current balances and versions without personal display data, and revalidate eligibility under the posting lock before allocation. A pupil lookup returns at most twelve oldest eligible positive balances. An invoice lookup returns only its own candidate.
- FR-022: When 0020 claims the exact canonical bank credit for a verified settlement, the system shall reserve it in the shared `fee_bank_credit` registry under the settlement owner. It shall refuse conflicting desk, contribution or settlement claims and exclude designated provider settlement accounts from all manual receipt recording and replacement paths.
- FR-023: When 0020 proves the provider completed an independently approved full refund of one online fee payment authorised under `finance.gateway_applied_refunds`, the system shall restore the exact remaining allocations, debit receivables and credit the resolved fee refund payable, and issue one separately numbered correction receipt linked to the original. On replay it shall return the original result. Partial, manual, stale, reversed, unapproved or conflicting requests shall post nothing.

## Business Rules

- BR-001: Each invoice belongs to one unit, pupil, school year, fee code and occurrence. Occurrence keys are `YYYY-MM` for SPP, `once` for admission/re-enrolment, and the plan's one-off occurrence for an activity. Admission is once per admission to the unit and requires a rostered first admission in that school year. Re-enrolment is for returning pupils only. The combination remains unique through plan replacements. Different activity codes represent different approved events.
- BR-002: A school fee plan is never a contribution plan. A public unit's contribution never creates a debt, benefits condition or threshold. A private plan requires a valid fee-kind authorisation with dates and issuer evidence. An unknown unit or regulatory classification fails closed. No user may select the public/private classification from this feature.
- BR-003: The ledger uses integer rupiah. A fixed relief is capped by gross, rates are basis points with the result rounded down and a full waiver equals gross. The state machine never represents a negative unpaid balance. Historical settlement and reductions use additive entries and explicit reversals.
- BR-004: No fee operation draws from student savings, grants PIP or changes enrolment. No homeroom, foundation board or operator role receives counter rights. A maker and checker must be distinct accounts and distinct staff persons.
- BR-005: A bank transfer can be recognised once per unit, destination and canonical bank-credit ID across manual payments, voluntary contributions and 0020 confirmation where the same bank ID is available. A provider order and bank settlement are separate identifiers. Retries cannot bypass these uniqueness rules.
- BR-006: Slot and age calculations use Asia/Jakarta school dates. Ledger posting follows 0012 and is serialised with the day lock. Receipt numbers are obtained from `finance.receipt` under 0010. Previously committed documents keep their number.
- BR-007: Fee cash, fee bank and voluntary funds have independently attributable custody and reporting. Money is held by the unit. Collected funds and invoices have no cross-unit allocation, including inside one foundation.
- BR-008: A child record, vulnerability reason and external identity are sensitive. No national IDs, proof attachments, child names, payer names, references or reason codes enter outbox payloads or general logs. Record receipt details only in protected domain snapshots, support lawful retention and preserve historic evidence with restricted access.

## Quality Requirements

- NFR-001: On the v0.3.0 staging baseline with 1,000 billed pupils and 12 monthly periods, preview and issue p95 shall be at most 5 seconds for 200 rows, and counter recording p95 at most 2 seconds for 12 allocations, with 10 concurrent desk sessions (draft budget set by this spec).
- NFR-002: A receipt PDF read shall render in under 2 seconds at p95 for a receipt with 12 allocations on the staging baseline. Web critical paths shall meet WCAG 2.2 AA at 360 CSS pixels and at 200% zoom (roadmap cross-cutting track).
- NFR-003: Every money command either commits journal, domain evidence and audit together or commits none. Across 1,000 synthetic replay and interleaving trials, duplicate money or negative outstanding totals shall be zero (draft budget set by this spec).

## Contract

### Operations (`finance`)

All routes use `X-Unit-ID`. The table lists feature errors in addition to convention errors. The common headers are
`Idempotency-Key` on every POST, and `If-Match` on existing resource edits and transitions marked “version”.
POSTs marked “key forever” keep successful keys permanently. State change responses use the resulting version.
All financial writes carry the maker/checker account from context. Pagination applies to every list.

| Operation                 | Method and path                                  | Permission                                                                 | Idempotency           | Success                 | Errors (codes)                                                                                                                                                             | Covers                 |
| ------------------------- | ------------------------------------------------ | -------------------------------------------------------------------------- | --------------------- | ----------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------- |
| `listFeePlans`            | `GET /fee-plans`                                 | `finance.fee_plan.read`                                                    | —                     | 200 FeePlanPage         | —                                                                                                                                                                          | FR-001                 |
| `createFeePlan`           | `POST /fee-plans`                                | `finance.fee_plan.create`                                                  | key                   | 201 FeePlan             | `fee-not-authorised`, `fee-schedule-invalid`, `dependency-unavailable`                                                                                                     | FR-001, FR-003         |
| `updateFeePlan`           | `PATCH /fee-plans/{feePlanId}`                   | `finance.fee_plan.update`                                                  | version               | 200 FeePlan             | `fee-state-conflict`, `fee-not-authorised`, `fee-schedule-invalid`, `dependency-unavailable`                                                                               | FR-001, FR-003         |
| `publishFeePlan`          | `POST /fee-plans/{feePlanId}/publish`            | `finance.fee_plan.publish` (principal, maker excluded)                     | key + version         | 200 FeePlan             | `same-person-refused`, `fee-state-conflict`, `fee-not-authorised`, `dependency-unavailable`                                                                                | FR-002, FR-003         |
| `archiveFeePlan`          | `POST /fee-plans/{feePlanId}/archive`            | `finance.fee_plan.archive`                                                 | key + version         | 200 FeePlan             | `fee-state-conflict`, `dependency-unavailable`                                                                                                                             | FR-002                 |
| `listFeeReliefs`          | `GET /fee-reliefs`                               | `finance.fee_relief.read`                                                  | —                     | 200 FeeReliefPage       | `audit-unavailable`                                                                                                                                                        | FR-005, FR-018         |
| `proposeFeeRelief`        | `POST /fee-reliefs`                              | `finance.fee_relief.propose`                                               | key                   | 201 FeeRelief           | `fee-state-conflict`, `fee-not-authorised`, `child-processing-refused`, `dependency-unavailable`                                                                           | FR-003, FR-005         |
| `decideFeeRelief`         | `POST /fee-reliefs/{feeReliefId}/decide`         | `finance.fee_relief.decide` (principal, maker excluded)                    | key + version         | 200 FeeRelief           | `same-person-refused`, `fee-state-conflict`, `fee-not-authorised`, `child-processing-refused`, `dependency-unavailable`                                                    | FR-006                 |
| `previewFeeBillRun`       | `POST /fee-bill-runs/preview`                    | `finance.fee_bill_run.preview`                                             | key                   | 200 FeeBillPreview      | `fee-not-authorised`, `fee-state-conflict`, `fee-schedule-invalid`, `audit-unavailable`, `dependency-unavailable`                                                          | FR-007, FR-009         |
| `issueFeeBillRun`         | `POST /fee-bill-runs`                            | `finance.fee_bill_run.issue`                                               | key forever           | 201 FeeBillRun          | `preview-stale`, `fee-schedule-invalid`, `fee-not-authorised`, `child-processing-refused`, `dependency-unavailable`                                                        | FR-008, FR-009         |
| `listFeeInvoices`         | `GET /fee-invoices`                              | `finance.fee_invoice.read`                                                 | —                     | 200 FeeInvoicePage      | `audit-unavailable`                                                                                                                                                        | FR-015                 |
| `getFeeInvoice`           | `GET /fee-invoices/{feeInvoiceId}`               | `finance.fee_invoice.read`                                                 | —                     | 200 FeeInvoice          | `audit-unavailable`                                                                                                                                                        | FR-015                 |
| `listFeePayments`         | `GET /fee-payments`                              | `finance.fee_payment.read` (teller: own receipts)                          | —                     | 200 FeePaymentPage      | `audit-unavailable`                                                                                                                                                        | FR-013, FR-015         |
| `recordFeePayment`        | `POST /fee-payments`                             | `finance.fee_payment.record` (teller: own cash only)                       | key forever           | 201 FeePayment          | `fee-not-authorised`, `bank-credit-duplicate`, `bank-credit-unverified`, `allocation-invalid`, `custody-unavailable`, `child-processing-refused`, `dependency-unavailable` | FR-010, FR-011, FR-014 |
| `recordFeeContribution`   | `POST /fee-contributions`                        | `finance.fee_contribution.record` (teller: own cash only)                  | key forever           | 201 FeeReceipt          | `fee-not-authorised`, `bank-credit-duplicate`, `bank-credit-unverified`, `custody-unavailable`, `dependency-unavailable`                                                   | FR-004, FR-014         |
| `listFeeCorrections`      | `GET /fee-corrections`                           | `finance.fee_correction.read`                                              | —                     | 200 FeeCorrectionPage   | `audit-unavailable`                                                                                                                                                        | FR-012                 |
| `proposeFeeCorrection`    | `POST /fee-corrections`                          | `finance.fee_correction.propose`                                           | key forever           | 201 FeeCorrection       | `fee-state-conflict`, `allocation-invalid`, `dependency-unavailable`                                                                                                       | FR-012                 |
| `decideFeeCorrection`     | `POST /fee-corrections/{feeCorrectionId}/decide` | `finance.fee_correction.decide` (principal, maker excluded)                | key forever + version | 200 FeeCorrection       | `same-person-refused`, `fee-state-conflict`, `allocation-invalid`, `custody-unavailable`, `dependency-unavailable`                                                         | FR-012, FR-014         |
| `listFeeReceipts`         | `GET /fee-receipts`                              | `finance.fee_receipt.read` (teller: own receipts)                          | —                     | 200 FeeReceiptPage      | `audit-unavailable`                                                                                                                                                        | FR-013, FR-015         |
| `getFeeReceipt`           | `GET /fee-receipts/{feeReceiptId}`               | `finance.fee_receipt.read` (teller: own receipts)                          | —                     | 200 FeeReceipt or PDF   | `audit-unavailable`, `receipt-unavailable`                                                                                                                                 | FR-013, FR-020         |
| `getFeeAging`             | `GET /fee-aging`                                 | `finance.fee_aging.read`                                                   | —                     | 200 FeeAging            | `fee-schedule-invalid`, `audit-unavailable`                                                                                                                                | FR-015, FR-017         |
| `listGuardianFeeInvoices` | `GET /guardian-fee-invoices`                     | `finance.guardian_fee_invoice.read` (guardian: currently authorised child) | —                     | 200 GuardianInvoicePage | `audit-unavailable`                                                                                                                                                        | FR-016, FR-017         |
| `listGuardianFeeReceipts` | `GET /guardian-fee-receipts`                     | `finance.guardian_fee_receipt.read` (guardian: currently authorised child) | —                     | 200 FeeReceiptPage      | `audit-unavailable`                                                                                                                                                        | FR-016                 |
| `getGuardianFeeReceipt`   | `GET /guardian-fee-receipts/{feeReceiptId}`      | `finance.guardian_fee_receipt.read` (guardian: currently authorised child) | —                     | 200 FeeReceipt or PDF   | `audit-unavailable`, `receipt-unavailable`                                                                                                                                 | FR-013, FR-016         |

The three guardian operations are part of the contract story but stay switched off until v0.4.0: they need the
verified guardian sessions of 0025 (v0.4.0), and 0003 has no guardian sign-in before then. ST-26.15 builds them, and
0005 seeds their permissions from v0.4.0.

Every operation uses the `finance` tag. API summaries and descriptions follow.

| Operation                 | Summary                   | Description                                                          |
| ------------------------- | ------------------------- | -------------------------------------------------------------------- |
| `listFeePlans`            | Lihat rencana biaya       | List the unit plans with their schedules and approval state.         |
| `createFeePlan`           | Buat rencana biaya        | Save a draft against the scoped fee rule.                            |
| `updateFeePlan`           | Ubah rencana biaya        | Edit the schedule, title or amount of a draft.                       |
| `publishFeePlan`          | Terbitkan rencana biaya   | Approve the current version of a draft.                              |
| `archiveFeePlan`          | Arsipkan rencana biaya    | Stop new billing from the plan while retaining its history.          |
| `listFeeReliefs`          | Lihat usulan keringanan   | List scoped relief proposals and decisions.                          |
| `proposeFeeRelief`        | Ajukan keringanan biaya   | Record one proposed relief for a pupil and occurrence.               |
| `decideFeeRelief`         | Putuskan keringanan biaya | Approve or reject a pending relief.                                  |
| `previewFeeBillRun`       | Periksa calon tagihan     | Preview the amounts and pupil selection for a fee occurrence.        |
| `issueFeeBillRun`         | Terbitkan tagihan         | Issue all eligible rows in the current preview together.             |
| `listFeeInvoices`         | Lihat tagihan murid       | List scoped invoices at current or posted balances.                  |
| `getFeeInvoice`           | Lihat rincian tagihan     | Read the latest committed balance and issue details for one invoice. |
| `listFeePayments`         | Lihat pembayaran tercatat | List scoped payments and their allocation and reversal state.        |
| `recordFeePayment`        | Simpan pembayaran         | Apply a verified desk collection and commit its receipt.             |
| `recordFeeContribution`   | Catat sumbangan sukarela  | Record received voluntary money in its own stream.                   |
| `listFeeCorrections`      | Lihat usulan koreksi      | List restricted correction requests and decisions.                   |
| `proposeFeeCorrection`    | Ajukan koreksi            | Record proposed evidence for a credit or reversal.                   |
| `decideFeeCorrection`     | Putuskan koreksi          | Decide a pending correction and post the approved adjustment.        |
| `listFeeReceipts`         | Lihat kuitansi tercatat   | List receipts in the caller’s allowed unit and relation.             |
| `getFeeReceipt`           | Lihat kuitansi            | Read a numbered staff receipt as JSON or PDF.                        |
| `getFeeAging`             | Lihat umur tunggakan      | Summarise unpaid balances by aging bucket at the report date.        |
| `listGuardianFeeInvoices` | Lihat tagihan anak        | List current bills for authorised linked children.                   |
| `listGuardianFeeReceipts` | Lihat kuitansi anak       | List receipts for authorised linked children.                        |
| `getGuardianFeeReceipt`   | Buka kuitansi anak        | Read a receipt for one authorised child as JSON or PDF.              |

Role seeds for 0005 use the operation permission exactly. Treasurer reads staff routes and creates/edits plans, proposes relief/corrections, previews/issues, records payments and contributions. Principal reads staff routes, publishes/archives and decides. Teller reads invoices, reads own payments and receipts, and records cash only. Guardian uses only guardian routes. No console-support, board or homeroom grants. Fee list operations do not create independent list permissions. Bank context is chosen from existing unit custody in 0012, which must allow treasury lookup and explicit fee-use eligibility.

Publish and archive use FeeEmpty. An omitted body is equivalent to an empty object. The body mappings are `createFeePlan → FeePlanCreate`,
`updateFeePlan → FeePlanPatch`, `proposeFeeRelief → FeeReliefCreate`, both `decide` operations → FeeDecision,
`previewFeeBillRun → FeeBillSelection`, `issueFeeBillRun → FeeBillIssue`, `recordFeePayment → FeePaymentCreate`,
`recordFeeContribution → FeeContributionCreate` and `proposeFeeCorrection → FeeCorrectionCreate`.
All GET requests have no body. Path IDs are FeeID. Both receipt reads accept `application/json` (default) and
`application/pdf` (FeePDF). Responses containing child finance data use `Cache-Control: private, no-store`.

Every list uses the limit and cursor fields in its query component. Date filters and sorting use scoped
school days. Cursor tokens are opaque and bound to unit, caller, normalized filters and a fixed last key. They expire
after 15 minutes. Staff invoice/aging `asOf` defaults to today and cannot be in the future.

| Operation group   | Extra query                                                                           | Sort keys                           |
| ----------------- | ------------------------------------------------------------------------------------- | ----------------------------------- |
| Plans             | `schoolYearId: FeeID`, `status: FeePlanState`                                         | createdAt descending, id descending |
| Reliefs           | `feePlanId: FeeID`, `studentId: FeeID`, `status: FeeReviewState`                      | createdAt descending, id descending |
| Staff invoices    | `studentId: FeeID`, `schoolYearId: FeeID`, `asOf: FeeDate`, `status: FeeInvoiceState` | dueOn ascending, id ascending       |
| Staff payments    | `feeInvoiceId: FeeID`, `studentId: FeeID`                                             | postedOn descending, id descending  |
| Staff receipts    | `kind: FeeReceiptKind`, `studentId: FeeID`                                            | postedOn descending, id descending  |
| Corrections       | `status: FeeReviewState`                                                              | createdAt descending, id descending |
| Aging             | `asOf: FeeDate`, `schoolYearId: FeeID`                                                | one aggregate, no paging            |
| Guardian invoices | `studentId: FeeID`                                                                    | dueOn ascending, id ascending       |
| Guardian receipts | `studentId: FeeID`                                                                    | postedOn descending, id descending  |

A student filter outside the request scope returns `404 not-found`. National and programme identifiers never appear in paths or filters. The API requires the documented security headers and exposes all table
statuses through its common problem response.

### Schemas

`FeePlanQuery`, `FeeReliefQuery`, `FeeInvoiceQuery`, `FeePaymentQuery`, `FeeReceiptQuery`, `FeeCorrectionQuery`,
`FeeAgingQuery` and `GuardianFeeQuery` map to the named list and aging operations above. Each property is an individual
query parameter. Guardian receipt and invoice lists use the same guardian query component. `FeeRequestHeaders`
defines header schemas. Require the scope header on every route and the write headers where the operation table
specifies them. A receipt with an unsupported Accept value returns 406 via content negotiation.

The components below use OpenAPI 3.1 and apply to success and common problem responses. Server validation enforces
cross-field constraints in Behaviour in addition to the schema. IDs in request bodies reference existing objects.

```yaml
components:
  schemas:
    FeeID: { type: string, format: uuid, maxLength: 36 }
    FeeDate: { type: string, format: date, maxLength: 10 }
    FeeInstant: { type: string, format: date-time, maxLength: 35 }
    FeeAmount: { type: integer, format: int64, minimum: 0, maximum: 9007199254740991 }
    FeePositiveAmount: { type: integer, format: int64, minimum: 1, maximum: 100000000 }
    FeeCount: { type: integer, format: int32, minimum: 0 }
    FeeVersion: { type: integer, format: int32, minimum: 1 }
    FeeLabel: { type: string, minLength: 1, maxLength: 200, pattern: '^[^\x00-\x1F\x7F]+$' }
    FeeCode: { type: string, minLength: 2, maxLength: 48, pattern: "^[a-z][a-z0-9_]+$" }
    FeeReference: { type: string, minLength: 1, maxLength: 64, pattern: "^[A-Za-z0-9_-]+$" }
    FeeCursor: { type: string, minLength: 16, maxLength: 512, pattern: "^[A-Za-z0-9_.-]+$" }
    FeeDigest: { type: string, minLength: 43, maxLength: 43, pattern: "^[A-Za-z0-9_-]+$" }
    FeeKey: { type: string, minLength: 1, maxLength: 64, pattern: "^[A-Za-z0-9_-]+$" }
    FeeETag: { type: string, maxLength: 12, pattern: '^"[1-9][0-9]{0,9}"$' }
    FeeKind: { type: string, maxLength: 12, enum: [spp, admission, reenrolment, activity] }
    FeePlanState: { type: string, maxLength: 9, enum: [draft, published, archived] }
    FeeReviewState: { type: string, maxLength: 8, enum: [proposed, approved, rejected] }
    FeeInvoiceState: { type: string, maxLength: 7, enum: [open, partial, paid, waived] }
    FeeReliefReason:
      { type: string, maxLength: 11, enum: [sibling, orphan, scholarship, kip_pip, other] }
    FeeReviewReason:
      {
        type: string,
        maxLength: 21,
        enum: [evidence_confirmed, evidence_insufficient, duplicate, policy_mismatch],
      }
    FeeManualChannel: { type: string, maxLength: 13, enum: [cash, bank_transfer] }
    FeeReceiptKind:
      {
        type: string,
        maxLength: 21,
        enum:
          [
            payment,
            contribution,
            payment_reversal,
            contribution_reversal,
            invoice_credit,
            payment_refund,
          ],
      }
    FeeChannel: { type: string, maxLength: 13, enum: [cash, bank_transfer, online] }
    FeeOccurrence: { type: string, maxLength: 7, pattern: "^(once|[0-9]{4}-(0[1-9]|1[0-2]))$" }
    FeePDF: { type: string, format: binary, contentMediaType: application/pdf }
    FeeEmpty:
      type: object
      additionalProperties: false
    FeePlanQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/FeeCursor" }
        schoolYearId: { $ref: "#/components/schemas/FeeID" }
        status: { $ref: "#/components/schemas/FeePlanState" }
    FeeReliefQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/FeeCursor" }
        feePlanId: { $ref: "#/components/schemas/FeeID" }
        studentId: { $ref: "#/components/schemas/FeeID" }
        status: { $ref: "#/components/schemas/FeeReviewState" }
    FeeInvoiceQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/FeeCursor" }
        studentId: { $ref: "#/components/schemas/FeeID" }
        schoolYearId: { $ref: "#/components/schemas/FeeID" }
        asOf: { $ref: "#/components/schemas/FeeDate" }
        status: { $ref: "#/components/schemas/FeeInvoiceState" }
    FeePaymentQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/FeeCursor" }
        feeInvoiceId: { $ref: "#/components/schemas/FeeID" }
        studentId: { $ref: "#/components/schemas/FeeID" }
    FeeReceiptQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/FeeCursor" }
        kind: { $ref: "#/components/schemas/FeeReceiptKind" }
        studentId: { $ref: "#/components/schemas/FeeID" }
    FeeCorrectionQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/FeeCursor" }
        status: { $ref: "#/components/schemas/FeeReviewState" }
    FeeAgingQuery:
      type: object
      additionalProperties: false
      properties:
        asOf: { $ref: "#/components/schemas/FeeDate" }
        schoolYearId: { $ref: "#/components/schemas/FeeID" }
    GuardianFeeQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/FeeCursor" }
        studentId: { $ref: "#/components/schemas/FeeID" }
    FeeRequestHeaders:
      type: object
      additionalProperties: false
      properties:
        X-Unit-ID: { $ref: "#/components/schemas/FeeID" }
        Idempotency-Key: { $ref: "#/components/schemas/FeeKey" }
        If-Match: { $ref: "#/components/schemas/FeeETag" }
    FeeSchedule:
      type: object
      additionalProperties: false
      required: [opensOn, closesOn]
      properties:
        opensOn: { $ref: "#/components/schemas/FeeDate" }
        closesOn: { $ref: "#/components/schemas/FeeDate" }
        eligibilityOn: { $ref: "#/components/schemas/FeeDate" }
        dueOn: { $ref: "#/components/schemas/FeeDate" }
        eligibilityDay: { type: integer, format: int32, minimum: 1, maximum: 28 }
        dueDay: { type: integer, format: int32, minimum: 1, maximum: 28 }
    FeePlanCreate:
      type: object
      additionalProperties: false
      required: [schoolYearId, feeCode, kind, title, amount, schedule]
      properties:
        schoolYearId: { $ref: "#/components/schemas/FeeID" }
        feeCode: { $ref: "#/components/schemas/FeeCode" }
        kind: { $ref: "#/components/schemas/FeeKind" }
        title: { $ref: "#/components/schemas/FeeLabel" }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        schedule: { $ref: "#/components/schemas/FeeSchedule" }
    FeePlanPatch:
      type: object
      additionalProperties: false
      minProperties: 1
      properties:
        title: { $ref: "#/components/schemas/FeeLabel" }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        schedule: { $ref: "#/components/schemas/FeeSchedule" }
    FeePlan:
      type: object
      additionalProperties: false
      required:
        [id, schoolYearId, feeCode, kind, title, amount, schedule, status, version, createdAt]
      properties:
        id: { $ref: "#/components/schemas/FeeID" }
        schoolYearId: { $ref: "#/components/schemas/FeeID" }
        feeCode: { $ref: "#/components/schemas/FeeCode" }
        kind: { $ref: "#/components/schemas/FeeKind" }
        title: { $ref: "#/components/schemas/FeeLabel" }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        schedule: { $ref: "#/components/schemas/FeeSchedule" }
        status: { $ref: "#/components/schemas/FeePlanState" }
        version: { $ref: "#/components/schemas/FeeVersion" }
        createdAt: { $ref: "#/components/schemas/FeeInstant" }
        publishedOn: { $ref: "#/components/schemas/FeeDate" }
        archivedOn: { $ref: "#/components/schemas/FeeDate" }
    FeeReliefTerms:
      type: object
      additionalProperties: false
      required: [mode]
      properties:
        mode: { type: string, maxLength: 6, enum: [amount, rate, waiver] }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        basisPoints: { type: integer, format: int32, minimum: 1, maximum: 10000 }
    FeeReliefCreate:
      type: object
      additionalProperties: false
      required: [feePlanId, studentId, occurrence, reason, evidenceReference, terms]
      properties:
        feePlanId: { $ref: "#/components/schemas/FeeID" }
        studentId: { $ref: "#/components/schemas/FeeID" }
        occurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        reason: { $ref: "#/components/schemas/FeeReliefReason" }
        evidenceReference: { $ref: "#/components/schemas/FeeReference" }
        terms: { $ref: "#/components/schemas/FeeReliefTerms" }
    FeeRelief:
      type: object
      additionalProperties: false
      required:
        [
          id,
          feePlanId,
          studentId,
          occurrence,
          reason,
          evidenceReference,
          terms,
          status,
          version,
          createdAt,
        ]
      properties:
        id: { $ref: "#/components/schemas/FeeID" }
        feePlanId: { $ref: "#/components/schemas/FeeID" }
        studentId: { $ref: "#/components/schemas/FeeID" }
        occurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        reason: { $ref: "#/components/schemas/FeeReliefReason" }
        evidenceReference: { $ref: "#/components/schemas/FeeReference" }
        terms: { $ref: "#/components/schemas/FeeReliefTerms" }
        status: { $ref: "#/components/schemas/FeeReviewState" }
        version: { $ref: "#/components/schemas/FeeVersion" }
        createdAt: { $ref: "#/components/schemas/FeeInstant" }
        decisionReason: { $ref: "#/components/schemas/FeeReviewReason" }
    FeeDecision:
      type: object
      additionalProperties: false
      required: [decision, decisionReason]
      properties:
        decision: { type: string, maxLength: 7, enum: [approve, reject] }
        decisionReason: { $ref: "#/components/schemas/FeeReviewReason" }
    FeeBillSelection:
      type: object
      additionalProperties: false
      required: [feePlanId, occurrence, studentIds]
      properties:
        feePlanId: { $ref: "#/components/schemas/FeeID" }
        occurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        studentIds:
          {
            type: array,
            minItems: 1,
            maxItems: 200,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/FeeID" },
          }
    FeeBillIssue:
      type: object
      additionalProperties: false
      required: [feePlanId, occurrence, studentIds, previewId, previewDigest]
      properties:
        feePlanId: { $ref: "#/components/schemas/FeeID" }
        occurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        studentIds:
          {
            type: array,
            minItems: 1,
            maxItems: 200,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/FeeID" },
          }
        previewId: { $ref: "#/components/schemas/FeeID" }
        previewDigest: { $ref: "#/components/schemas/FeeDigest" }
    FeeBillPreviewRow:
      type: object
      additionalProperties: false
      required: [studentId, rowStatus]
      properties:
        studentId: { $ref: "#/components/schemas/FeeID" }
        rowStatus:
          {
            type: string,
            maxLength: 18,
            enum: [eligible, not_eligible, already_billed, processing_refused],
          }
        grossAmount: { $ref: "#/components/schemas/FeeAmount" }
        reliefAmount: { $ref: "#/components/schemas/FeeAmount" }
        netAmount: { $ref: "#/components/schemas/FeeAmount" }
    FeeBillPreview:
      type: object
      additionalProperties: false
      required: [previewId, previewDigest, expiresAt, eligibleOn, dueOn, ready, rows]
      properties:
        previewId: { $ref: "#/components/schemas/FeeID" }
        previewDigest: { $ref: "#/components/schemas/FeeDigest" }
        expiresAt: { $ref: "#/components/schemas/FeeInstant" }
        eligibleOn: { $ref: "#/components/schemas/FeeDate" }
        dueOn: { $ref: "#/components/schemas/FeeDate" }
        ready: { type: boolean }
        rows:
          {
            type: array,
            minItems: 1,
            maxItems: 200,
            items: { $ref: "#/components/schemas/FeeBillPreviewRow" },
          }
    FeeBillRun:
      type: object
      additionalProperties: false
      required: [id, feePlanId, occurrence, invoiceIds, billedAmount, postedOn]
      properties:
        id: { $ref: "#/components/schemas/FeeID" }
        feePlanId: { $ref: "#/components/schemas/FeeID" }
        occurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        invoiceIds:
          {
            type: array,
            minItems: 1,
            maxItems: 200,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/FeeID" },
          }
        billedAmount: { $ref: "#/components/schemas/FeeAmount" }
        postedOn: { $ref: "#/components/schemas/FeeDate" }
    FeeInvoice:
      type: object
      additionalProperties: false
      required:
        [
          id,
          studentId,
          studentDisplay,
          schoolYearId,
          feePlanId,
          feeCode,
          title,
          kind,
          occurrence,
          eligibleOn,
          issuedOn,
          postedOn,
          dueOn,
          asOf,
          grossAmount,
          reliefAmount,
          creditAmount,
          paidAmount,
          balance,
          overdueDays,
          status,
          version,
        ]
      properties:
        id: { $ref: "#/components/schemas/FeeID" }
        studentId: { $ref: "#/components/schemas/FeeID" }
        studentDisplay: { $ref: "#/components/schemas/FeeLabel" }
        schoolYearId: { $ref: "#/components/schemas/FeeID" }
        feePlanId: { $ref: "#/components/schemas/FeeID" }
        feeCode: { $ref: "#/components/schemas/FeeCode" }
        title: { $ref: "#/components/schemas/FeeLabel" }
        kind: { $ref: "#/components/schemas/FeeKind" }
        occurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        eligibleOn: { $ref: "#/components/schemas/FeeDate" }
        issuedOn: { $ref: "#/components/schemas/FeeDate" }
        postedOn: { $ref: "#/components/schemas/FeeDate" }
        dueOn: { $ref: "#/components/schemas/FeeDate" }
        asOf: { $ref: "#/components/schemas/FeeDate" }
        grossAmount: { $ref: "#/components/schemas/FeeAmount" }
        reliefAmount: { $ref: "#/components/schemas/FeeAmount" }
        creditAmount: { $ref: "#/components/schemas/FeeAmount" }
        paidAmount: { $ref: "#/components/schemas/FeeAmount" }
        balance: { $ref: "#/components/schemas/FeeAmount" }
        overdueDays: { $ref: "#/components/schemas/FeeCount" }
        status: { $ref: "#/components/schemas/FeeInvoiceState" }
        version: { $ref: "#/components/schemas/FeeVersion" }
    GuardianFeeInvoice:
      type: object
      additionalProperties: false
      required:
        [
          id,
          studentId,
          studentDisplay,
          schoolYearId,
          title,
          kind,
          occurrence,
          issuedOn,
          dueOn,
          asOf,
          grossAmount,
          reliefAmount,
          creditAmount,
          paidAmount,
          balance,
          overdueDays,
          status,
          reminderDue,
        ]
      properties:
        id: { $ref: "#/components/schemas/FeeID" }
        studentId: { $ref: "#/components/schemas/FeeID" }
        studentDisplay: { $ref: "#/components/schemas/FeeLabel" }
        schoolYearId: { $ref: "#/components/schemas/FeeID" }
        title: { $ref: "#/components/schemas/FeeLabel" }
        kind: { $ref: "#/components/schemas/FeeKind" }
        occurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        issuedOn: { $ref: "#/components/schemas/FeeDate" }
        dueOn: { $ref: "#/components/schemas/FeeDate" }
        asOf: { $ref: "#/components/schemas/FeeDate" }
        grossAmount: { $ref: "#/components/schemas/FeeAmount" }
        reliefAmount: { $ref: "#/components/schemas/FeeAmount" }
        creditAmount: { $ref: "#/components/schemas/FeeAmount" }
        paidAmount: { $ref: "#/components/schemas/FeeAmount" }
        balance: { $ref: "#/components/schemas/FeeAmount" }
        overdueDays: { $ref: "#/components/schemas/FeeCount" }
        status: { $ref: "#/components/schemas/FeeInvoiceState" }
        reminderDue: { type: boolean }
    FeeAllocation:
      type: object
      additionalProperties: false
      required: [feeInvoiceId, amount]
      properties:
        feeInvoiceId: { $ref: "#/components/schemas/FeeID" }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
    FeePaymentCreate:
      type: object
      additionalProperties: false
      required: [amount, channel, receivedOn, allocations]
      properties:
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        channel: { $ref: "#/components/schemas/FeeManualChannel" }
        receivedOn: { $ref: "#/components/schemas/FeeDate" }
        bankAccountId: { $ref: "#/components/schemas/FeeID" }
        bankCreditReference: { $ref: "#/components/schemas/FeeReference" }
        evidenceReference: { $ref: "#/components/schemas/FeeReference" }
        bankCreditChecked: { type: boolean }
        replacesPaymentId: { $ref: "#/components/schemas/FeeID" }
        allocations:
          {
            type: array,
            minItems: 1,
            maxItems: 12,
            items: { $ref: "#/components/schemas/FeeAllocation" },
          }
    FeeContributionCreate:
      type: object
      additionalProperties: false
      required: [amount, channel, receivedOn]
      properties:
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        channel: { $ref: "#/components/schemas/FeeManualChannel" }
        receivedOn: { $ref: "#/components/schemas/FeeDate" }
        bankAccountId: { $ref: "#/components/schemas/FeeID" }
        bankCreditReference: { $ref: "#/components/schemas/FeeReference" }
        evidenceReference: { $ref: "#/components/schemas/FeeReference" }
        bankCreditChecked: { type: boolean }
    FeePayment:
      type: object
      additionalProperties: false
      required:
        [id, studentId, amount, allocations, channel, receivedOn, postedOn, receiptId, reversed]
      properties:
        id: { $ref: "#/components/schemas/FeeID" }
        studentId: { $ref: "#/components/schemas/FeeID" }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        allocations:
          {
            type: array,
            minItems: 1,
            maxItems: 12,
            items: { $ref: "#/components/schemas/FeeAllocation" },
          }
        channel: { $ref: "#/components/schemas/FeeChannel" }
        receivedOn: { $ref: "#/components/schemas/FeeDate" }
        postedOn: { $ref: "#/components/schemas/FeeDate" }
        receiptId: { $ref: "#/components/schemas/FeeID" }
        reversed: { type: boolean }
    FeeCorrectionCreate:
      type: object
      additionalProperties: false
      required: [kind, targetId, reason, evidenceReference]
      properties:
        kind:
          {
            type: string,
            maxLength: 21,
            enum: [invoice_credit, payment_reversal, contribution_reversal],
          }
        targetId: { $ref: "#/components/schemas/FeeID" }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        reason:
          {
            type: string,
            maxLength: 17,
            enum:
              [authorised_relief, billing_error, duplicate_record, wrong_allocation, wrong_custody],
          }
        evidenceReference: { $ref: "#/components/schemas/FeeReference" }
    FeeCorrection:
      type: object
      additionalProperties: false
      required: [id, kind, targetId, reason, evidenceReference, status, version, createdAt]
      properties:
        id: { $ref: "#/components/schemas/FeeID" }
        kind:
          {
            type: string,
            maxLength: 21,
            enum: [invoice_credit, payment_reversal, contribution_reversal],
          }
        targetId: { $ref: "#/components/schemas/FeeID" }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        reason:
          {
            type: string,
            maxLength: 17,
            enum:
              [authorised_relief, billing_error, duplicate_record, wrong_allocation, wrong_custody],
          }
        evidenceReference: { $ref: "#/components/schemas/FeeReference" }
        status: { $ref: "#/components/schemas/FeeReviewState" }
        version: { $ref: "#/components/schemas/FeeVersion" }
        createdAt: { $ref: "#/components/schemas/FeeInstant" }
        decisionReason: { $ref: "#/components/schemas/FeeReviewReason" }
        receiptId: { $ref: "#/components/schemas/FeeID" }
    FeeReceiptLine:
      type: object
      additionalProperties: false
      required: [description, amount]
      properties:
        description: { $ref: "#/components/schemas/FeeLabel" }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        invoiceId: { $ref: "#/components/schemas/FeeID" }
    FeeReceipt:
      type: object
      additionalProperties: false
      required:
        [
          id,
          kind,
          number,
          issuedBy,
          unitName,
          issuedOn,
          postedOn,
          amount,
          lines,
          reversed,
          stampReviewRequired,
        ]
      properties:
        id: { $ref: "#/components/schemas/FeeID" }
        kind: { $ref: "#/components/schemas/FeeReceiptKind" }
        number: { $ref: "#/components/schemas/FeeLabel" }
        issuedBy: { $ref: "#/components/schemas/FeeLabel" }
        unitName: { $ref: "#/components/schemas/FeeLabel" }
        studentId: { $ref: "#/components/schemas/FeeID" }
        studentDisplay: { $ref: "#/components/schemas/FeeLabel" }
        issuedOn: { $ref: "#/components/schemas/FeeDate" }
        receivedOn: { $ref: "#/components/schemas/FeeDate" }
        postedOn: { $ref: "#/components/schemas/FeeDate" }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        channel: { $ref: "#/components/schemas/FeeChannel" }
        lines:
          {
            type: array,
            minItems: 1,
            maxItems: 12,
            items: { $ref: "#/components/schemas/FeeReceiptLine" },
          }
        originalReceiptId: { $ref: "#/components/schemas/FeeID" }
        refundedByReceiptId: { $ref: "#/components/schemas/FeeID" }
        reversed: { type: boolean }
        stampReviewRequired: { type: boolean }
    FeeAgingBucket:
      type: object
      additionalProperties: false
      required: [bucket, invoiceCount, amount]
      properties:
        bucket:
          {
            type: string,
            maxLength: 12,
            enum: [current, days_1_30, days_31_60, days_61_90, days_over_90],
          }
        invoiceCount: { $ref: "#/components/schemas/FeeCount" }
        amount: { $ref: "#/components/schemas/FeeAmount" }
    FeeAging:
      type: object
      additionalProperties: false
      required: [asOf, buckets, total, reconciliation]
      properties:
        asOf: { $ref: "#/components/schemas/FeeDate" }
        schoolYearId: { $ref: "#/components/schemas/FeeID" }
        buckets:
          {
            type: array,
            minItems: 5,
            maxItems: 5,
            items: { $ref: "#/components/schemas/FeeAgingBucket" },
          }
        total: { $ref: "#/components/schemas/FeeAmount" }
        reconciliation: { type: string, maxLength: 9, enum: [pending, matched, unmatched] }
        reconciledThrough: { $ref: "#/components/schemas/FeeDate" }
    FeePlanPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/FeePlan" },
          }
        nextCursor: { $ref: "#/components/schemas/FeeCursor" }
    FeeReliefPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/FeeRelief" },
          }
        nextCursor: { $ref: "#/components/schemas/FeeCursor" }
    FeeInvoicePage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/FeeInvoice" },
          }
        nextCursor: { $ref: "#/components/schemas/FeeCursor" }
    FeePaymentPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/FeePayment" },
          }
        nextCursor: { $ref: "#/components/schemas/FeeCursor" }
    FeeCorrectionPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/FeeCorrection" },
          }
        nextCursor: { $ref: "#/components/schemas/FeeCursor" }
    FeeReceiptPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/FeeReceipt" },
          }
        nextCursor: { $ref: "#/components/schemas/FeeCursor" }
    GuardianInvoicePage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/GuardianFeeInvoice" },
          }
        nextCursor: { $ref: "#/components/schemas/FeeCursor" }
    FeeProblemField:
      type: object
      additionalProperties: false
      required: [location, message]
      properties:
        location: { $ref: "#/components/schemas/FeeLabel" }
        message: { $ref: "#/components/schemas/FeeLabel" }
    FeeProblem:
      type: object
      additionalProperties: false
      required: [type, title, status]
      properties:
        type: { type: string, format: uri, maxLength: 200 }
        title: { $ref: "#/components/schemas/FeeLabel" }
        status: { type: integer, format: int32, minimum: 400, maximum: 599 }
        detail: { $ref: "#/components/schemas/FeeLabel" }
        errors:
          {
            type: array,
            minItems: 0,
            maxItems: 30,
            items: { $ref: "#/components/schemas/FeeProblemField" },
          }
        currentVersion: { $ref: "#/components/schemas/FeeVersion" }
```

`FeeSchedule` uses `eligibilityDay` and `dueDay` for SPP and date fields `eligibilityOn` and `dueOn` for the other
kinds. The two sets are mutually exclusive. Month day values are 1–28. A one-off occurrence always uses `once`.
An activity has a unique fee code per approved event. Only a matching relief mode may carry `amount` or
`basisPoints`. In `waiver` mode both are absent. For `FeeDecision`, `approve` requires `evidence_confirmed`.
`reject` requires another reason. For corrections, the target is the invoice, payment or contribution ID according to kind. Only invoice credits carry an amount. A correction reason must match its target: `authorised_relief` and `billing_error` for credits, and `duplicate_record`, `wrong_allocation` or `wrong_custody` for reversals. For cash, all bank fields, `evidenceReference` and `replacesPaymentId` are absent. Transfer requires the bank destination, credit and evidence fields and `bankCreditChecked: true`. Only a treasurer may submit it. A replacement ID is optional and valid only under the replacement rule. A payment, contribution or credit caps each receipt at Rp100,000,000. Totals and
aggregate sums are checked against FeeAmount before commit.

### Errors

| Code                       | Status | Title (shown to users)                                | When                                                                                                                                                               |
| -------------------------- | ------ | ----------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `fee-not-authorised`       | 422    | Unit ini belum diizinkan memungut biaya tersebut      | Public/unknown classification, no current fee authorisation, disallowed fee kind, or no authority to receive voluntary funds.                                      |
| `fee-schedule-invalid`     | 422    | Periksa tahun ajaran, periode, dan tanggal            | Calendar, schedule, issue, eligibility or report date rule fails.                                                                                                  |
| `fee-state-conflict`       | 409    | Data sudah berubah. Muat ulang halaman                | Current plan, correction or relief state rules prevent the change, including an existing bill or approval.                                                         |
| `same-person-refused`      | 422    | Persetujuan harus oleh orang lain                     | Maker and checker share an account or staff person.                                                                                                                |
| `preview-stale`            | 409    | Data tagihan berubah. Periksa ulang sebelum terbitkan | Expired preview, changed digest, remaining exclusions, concurrent issue or metadata change.                                                                        |
| `allocation-invalid`       | 422    | Periksa jumlah pembayaran dan sisa tagihan            | Same-pupil, uniqueness, cap or outstanding validation fails, including an excess credit.                                                                           |
| `bank-credit-duplicate`    | 409    | Transfer ini sudah tercatat                           | The canonical bank-credit identity was reserved.                                                                                                                   |
| `bank-credit-unverified`   | 422    | Pastikan dana sudah masuk ke rekening sekolah         | Required verification evidence or bank identity is missing or invalid.                                                                                             |
| `custody-unavailable`      | 409    | Kas atau rekening tujuan tidak tersedia               | Wrong, locked or disabled pocket, or the reversal would make its balance negative.                                                                                 |
| `child-processing-refused` | 422    | Dasar pencatatan data murid belum terverifikasi       | A scoped staff write has no current processing authority for the intended action. Guardian access denial maps to `not-found` or `no-membership` under conventions. |
| `audit-unavailable`        | 503    | Pencatatan akses belum tersedia. Coba lagi            | Required read audit did not commit.                                                                                                                                |
| `dependency-unavailable`   | 503    | Perubahan belum tersimpan. Coba lagi                  | Scoped external dependency or transactional work fails. Same key may be retried.                                                                                   |
| `receipt-unavailable`      | 503    | Kuitansi PDF belum tersedia. Coba lagi                | Render fails after record commit. JSON remains available.                                                                                                          |
| `flow-read-only`           | 403    | Tagihan hanya dapat dilihat saat ini                  | Rollout writes are paused while entitlement remains active.                                                                                                        |

Add `flow-read-only`, `dependency-unavailable` and `audit-unavailable` to applicable table errors through common
responses. A request which supplies an invoice, plan, bank account, correction or pupil from a different unit gets
`404 not-found`, even if another unit in the same foundation owns it. A caller without the scoped membership
receives `403 no-membership` before any record lookup.

### Events

| Event                               | Published when                                    | Payload                   | Consumers                               |
| ----------------------------------- | ------------------------------------------------- | ------------------------- | --------------------------------------- |
| `finance.fee_invoice_issued`        | An invoice, including one waived in full, commits | FeeInvoiceIssuedV1        | No required subscriber in this release. |
| `finance.fee_payment_recorded`      | Confirmed payment and receipt commit              | FeePaymentRecordedV1      | 0020 can use for payment status.        |
| `finance.fee_contribution_recorded` | Actual voluntary contribution commits             | FeeContributionRecordedV1 | No required subscriber in this release. |
| `finance.fee_correction_applied`    | Approved credit or reversal commits               | FeeCorrectionAppliedV1    | 0020 can use for reconciliation review. |

```yaml
components:
  schemas:
    FeeEventID: { type: string, format: uuid, maxLength: 36 }
    FeeEventDate: { type: string, format: date, maxLength: 10 }
    FeeEventAmount: { type: integer, format: int64, minimum: 0, maximum: 100000000 }
    FeeInvoiceIssuedV1:
      type: object
      required: [unit_id, invoice_id, school_year_id, posted_on, amount]
      properties:
        unit_id: { $ref: "#/components/schemas/FeeEventID" }
        invoice_id: { $ref: "#/components/schemas/FeeEventID" }
        school_year_id: { $ref: "#/components/schemas/FeeEventID" }
        posted_on: { $ref: "#/components/schemas/FeeEventDate" }
        amount: { $ref: "#/components/schemas/FeeEventAmount" }
    FeePaymentRecordedV1:
      type: object
      required: [unit_id, payment_id, receipt_id, posted_on, amount, origin]
      properties:
        unit_id: { $ref: "#/components/schemas/FeeEventID" }
        payment_id: { $ref: "#/components/schemas/FeeEventID" }
        receipt_id: { $ref: "#/components/schemas/FeeEventID" }
        posted_on: { $ref: "#/components/schemas/FeeEventDate" }
        amount: { $ref: "#/components/schemas/FeeEventAmount" }
        origin: { type: string, maxLength: 7, enum: [counter, online] }
        order_id: { $ref: "#/components/schemas/FeeEventID" }
    FeeContributionRecordedV1:
      type: object
      required: [unit_id, contribution_id, receipt_id, posted_on, amount]
      properties:
        unit_id: { $ref: "#/components/schemas/FeeEventID" }
        contribution_id: { $ref: "#/components/schemas/FeeEventID" }
        receipt_id: { $ref: "#/components/schemas/FeeEventID" }
        posted_on: { $ref: "#/components/schemas/FeeEventDate" }
        amount: { $ref: "#/components/schemas/FeeEventAmount" }
    FeeCorrectionAppliedV1:
      type: object
      required: [unit_id, correction_id, target_id, receipt_id, posted_on, kind, amount]
      properties:
        unit_id: { $ref: "#/components/schemas/FeeEventID" }
        correction_id: { $ref: "#/components/schemas/FeeEventID" }
        target_id: { $ref: "#/components/schemas/FeeEventID" }
        receipt_id: { $ref: "#/components/schemas/FeeEventID" }
        posted_on: { $ref: "#/components/schemas/FeeEventDate" }
        kind:
          {
            type: string,
            maxLength: 21,
            enum: [invoice_credit, payment_reversal, contribution_reversal],
          }
        amount: { $ref: "#/components/schemas/FeeEventAmount" }
```

For an online payment, `order_id` is required. It is absent for counter payments. Record every event in the
transactional outbox and publish at least once. A subscriber records its receipt with `event.Once`.

**Consumed events.** None. Read current enrolment during preview and issue and current guardian authority on
every read. A change in a person, roster or entitlement record requires no financial write or local subscriber.

### Module contracts

#### Exposed

`finance/contract.go` lets an authorised caller read an amount without receiving household data. The 0020
integration uses the internal port below after it verifies the provider and order under its own permission or
worker scope. No callback accepts a posted account, amount or invoice roster directly from an unauthenticated caller.

```go
type FeePayable struct {
    InvoiceID  value.ID
    Balance    value.Rupiah
    DueOn      value.Date
    Version    int32
}

type FeeReader interface {
    PayableFeeInvoice(ctx context.Context, invoiceID value.ID) (FeePayable, error)
}

type FeeAllocation struct {
    InvoiceID value.ID
    Amount    value.Rupiah
}

type VerifiedBankCredit struct {
    AccountID          value.ID
    CanonicalReference string
    EvidenceID         value.ID
}

type ConfirmedFeePayment struct {
    CollectionOrderID value.ID
    ReceivedOn        value.Date
    Allocations       []FeeAllocation
    BankCredit        *VerifiedBankCredit
}

type RecordedFeePayment struct {
    PaymentID, ReceiptID, JournalID value.ID
    PostedOn                       value.Date
}

type ConfirmedFeeRecorder interface {
    PostConfirmedFeePayment(ctx context.Context, tx pgx.Tx, input ConfirmedFeePayment) (RecordedFeePayment, error)
}

type CollectionFeeQuery struct {
    InvoiceID *value.ID
    StudentID *people.StudentID
    Purpose   string // guardian_instruction | automated_match | reviewed_match
}

type CollectionFeeTarget struct {
    InvoiceID value.ID
    StudentID people.StudentID
    DueOn     value.Date
    Balance   value.Rupiah
    Version   int32
    Collectible bool
}

type ConfirmedFeeRefund struct {
    RefundID, PaymentID value.ID
    Amount              value.Rupiah
    ReceivedOn          value.Date // date the provider confirmed return, in Asia/Jakarta
    Approval            ledger.Approval
    RefundPayable       ledger.AccountID
}

type RecordedFeeRefund struct {
    CorrectionReceiptID, JournalID value.ID
    PostedOn                       value.Date
}

type FeeCollectionHandoff interface {
    SnapshotCollectibleFees(ctx context.Context, tx pgx.Tx, in CollectionFeeQuery) ([]CollectionFeeTarget, error)
    ClaimSettlementCredit(ctx context.Context, tx pgx.Tx, credit VerifiedBankCredit, settlementID value.ID) error
    PostConfirmedFeeRefund(ctx context.Context, tx pgx.Tx, in ConfirmedFeeRefund) (RecordedFeeRefund, error)
}
```

`FeeReader` acts under `finance.fee_invoice.read`. The 0020 worker uses the internal `ConfirmedFeeRecorder` in the
scoped order transaction and checks the invoice owner and total against the order. The port uses the same posting,
receipt and allocation locks as the desk. It binds to the unique internal order ID plus the canonical bank credit
if the channel supplies one. Same canonical input returns the first result. Different input for the same order
fails with a conflict. 0020 owns provider confirmation, the clearing account and journals for later settlement.
If a valid collection cannot be applied, 0020 retains the unmatched money in its exception workflow. It creates no
false fee payment. Provider charges never reduce the principal credited to the invoice.

`SnapshotCollectibleFees` requires exactly one existing invoice or pupil selector. Guardian instructions use
`finance.collection_instruction.create`, the current guardian relation and child-specific processing check.
Automated and reviewed match reads accept only 0020 scopes for their registered purpose and existing target.
Unknown or out-of-relation targets receive the existing scoped not-found result. A pupil query returns up to
twelve collectible positive balances sorted by due day and ID. An invoice query returns its current
collectibility even if paid or waived. Authoritative plan, fee rule, purpose and balance are resolved in the
caller transaction. For a prospective write, lock requested invoice IDs in ascending ID order under the shared
posting calendar, then order the response by due day and ID. The 0019 payment port revalidates the unchanged
allocation invariants. The staff `FeeReader` permission stays unchanged.

`ClaimSettlementCredit` is internal to the verified 0020 settlement worker. Use the same normalized bank key
and digest as the desk under the scoped bank account, with `EvidenceID` pointing to immutable bank-import
evidence. Resolve the bank as the approved 0020 settlement destination via 0012. Claims retain owner
`gateway_settlement` and settlement/evidence IDs, and carry no individual payment ID. Replaying the exact
claim succeeds. A pre-existing incompatible claim returns `bank-credit-duplicate` before settlement posting.
The caller commits the claim and journal together. A physical treasury transfer to a designated provider
settlement account cannot bypass this claim through a replacement or contribution.

`PostConfirmedFeeRefund` accepts only the authenticated 0020 refund worker with a provider-confirmed
refund record. Its `Approval.CorrectionID` must equal `RefundID`, and 0020 certifies a distinct staff and account
approver. Check that the resolved account is the scoped `fee_refund_payable/unit` and that the original online
payment has no reversal or posted refund. Require the full remaining applied principal. Under the original
payment and invoice locks, record a compensating journal, reduce net paid, restore the same allocations,
allocate a number through 0010, create the correction receipt and audit in one transaction. Keep existing fee
relief and credit notes. Use the confirmed date as evidence and the 0012 open day for posting.
The same refund ID and canonical input return the committed result. Changed input or a separate refund ID for
the same fully refunded payment conflicts. No provider action occurs from this port. Existing `ledger.Reverse`
remains for erroneous entries and is prohibited once an applied refund posts. The original receipt gets a
computed `refundedByReceiptId` and the new receipt uses `payment_refund` with `originalReceiptId`.
0020 publishes its own refund event and settles the payable with provider evidence. The port preserves the
0020 drain semantics for previously authorised refunds. Disabling new refund approvals leaves approved
confirmed refunds eligible to post under the retained feature and authorised machine scope.

#### Release v0.3.0, for 0021

**Fee exit evidence.** Register the approved fee invoice, relief, payment, allocation, reversal, contribution and
numbered receipt histories and source proofs as 0008 `export.Source` implementations. Read inside
`WithExitSnapshot` using the approved dataset grant, unit and cutoff. Supply pending fee obligations and
unresolved receivable reconciliation exceptions to 0012's `ExitFinanceCutoff` within finance. Use the existing
0011 transaction-bound ledger reads and reconcile values in integer rupiah. Register
`ExitDisposition.Apply(ctx context.Context, instruction DispositionInstruction) (DispositionEvidence, error)`
for eligible fee cohorts using the 0008 types. Preserve active holds, original proofs and append-only books.

#### Release v0.4.0, for 0024

**Admission charge handoff.**

```go
ValidateAdmissionCharges(ctx context.Context, tx pgx.Tx, in AdmissionChargePlan) (AdmissionChargePolicy, error)
IssueAdmissionCharges(ctx context.Context, tx pgx.Tx, in AdmissionChargeIssue) ([]AdmissionInvoice, error)
```

The finance-owned plan input identifies the scoped year, independently versioned legal authority and published
plans, with separate fee codes for registration and _uang pangkal_ and the disclosed relief. Validation returns
the checked policy and plan references. Issue takes stable conversion, person, year, policy and plan IDs under
the caller's tenant transaction and revalidates those references, fee eligibility and 0024 BR-006 after conversion.
Require current private-unit authority for each charge code. Public, unknown or unapproved units issue no admission charges.
Use the existing canonical `admission` invoice rules with a `once` occurrence per code and server-calculated
integer rupiah. Return only the issued invoice references. Positive net invoices use the existing receivable
posting path. Issuance creates no payment or collection instruction. An exact conversion replay returns the
same references. Changed identifiers for an already issued conversion conflict.

#### Release v0.4.0, for 0027

**Fee receipt search source.** Register `fee_receipt` using the 0027 `kernel/discovery` types.

```go
SearchRecords(ctx context.Context, q SearchQuery) ([]Hit, error)
```

Use the scoped `getFeeReceipt` predicate and `finance.fee_receipt.read`, including the teller's own-receipt
relation. Match school receipt numbers by literal prefix as in 0027, include reversed receipts with their owner state, and project
only authorised fields and integer rupiah from the receipt owner.

#### Release v0.5.0, for 0028

**Rollover arrears and next-year view.**

```go
RolloverArrears(ctx context.Context, tx pgx.Tx, from, through value.Date, students []people.StudentID) (RolloverArrears, error)
```

Use the caller's tenant transaction. Return outstanding original invoice counts and checked integer rupiah
totals for the supplied cohort. The dates identify the rollover year. Include still-unpaid invoices issued by
`through`, including those issued before `from`. Compute outstanding from the owner invoice and allocation
view. An unavailable or incomplete read fails the check so 0028 can block on unknown fee readiness.

Extend the existing authorised `listFeeInvoices` read with a next-year filter over still-open original invoices
for the same pupil and unit. Keep the existing `finance.fee_invoice.read` scope and calculate current outstanding
as receipts and reversals arrive. Keep payments linked to the original invoice and create no duplicate invoices
or collection orders.

#### Module contracts consumed

| Owner                 | Go contract                                                                                                                                                                                                                                                                                                                    | Use                                                                                                                                    |
| --------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------- |
| 0003 `auth`           | `Subject(ctx context.Context) (auth.AccountID, bool)`                                                                                                                                                                                                                                                                          | Actor and maker account from verified session.                                                                                         |
| 0004 `org`            | `LetterheadOn(ctx context.Context, unit org.UnitID, on value.Date) (org.Letterhead, error)`                                                                                                                                                                                                                                    | Restrict immutable receipt header to unit name, approved address and issuer.                                                           |
| 0004 `document`       | `RenderPDF(ctx context.Context, template string, data any) ([]byte, error)`                                                                                                                                                                                                                                                    | Receipt read from persisted snapshot.                                                                                                  |
| 0005 `access`         | `Can(ctx context.Context, permission string, target access.Target) error`, `Filter(ctx context.Context, permission string, on value.Date) (access.Filter, error)`, `CurrentStaff(ctx context.Context) (value.ID, error)`, `HoldersOf(ctx context.Context, permission string, target access.Target) ([]value.ID, error)`        | Actor, staff list filters, maker exclusion and scoped reminder recipients.                                                             |
| 0006 `entitlement`    | `Check(ctx context.Context, module string, write bool) error`                                                                                                                                                                                                                                                                  | Parent `finance` entitlement. Add feature-specific gating below.                                                                       |
| 0007 `people`         | `Student(ctx context.Context, id people.StudentID) (people.StudentInfo, error)`, `StudentsByIDs(ctx context.Context, ids []people.StudentID) ([]people.StudentInfo, error)`, `Staff(ctx context.Context, id people.StaffID, on value.Date) (people.StaffInfo, error)`                                                          | Display projection after scope checks. Exclude NISN and NIK.                                                                           |
| 0008 `kernel/export`  | Registered `export.Source` for `finance.fee_aging` through the existing export registry                                                                                                                                                                                                                                        | CSV/XLSX aging export with the same filters and permission as the read.                                                                |
| 0009 `audit`          | `Record(ctx context.Context, tx pgx.Tx, e audit.Entry) error`, `RecordRead(ctx context.Context, r audit.Read) error`                                                                                                                                                                                                           | Atomic mutation and fail-closed read audit.                                                                                            |
| 0010 `setting`        | `NextNumber(ctx context.Context, tx pgx.Tx, series string, on value.Date) (string, error)`                                                                                                                                                                                                                                     | Existing `finance.receipt` sequence.                                                                                                   |
| 0011 `engines/ledger` | `Book.EnsureAccount(ctx, tx, ledger.AccountSpec) (ledger.AccountID, error)`, `Book.Post(ctx, tx, ledger.Journal) (ledger.JournalID, error)`, `Book.Reverse(ctx, tx, id ledger.JournalID, reason string, on value.Date, a ledger.Approval) (ledger.JournalID, error)`, `Book.Account`, `Book.JournalBySource`, `Book.Movements` | Atomic postings and reconciliation. Use the existing receiver and transaction signatures. Account kinds and pairs below are additions. |
| 0012 internal finance | `PostingCalendar.PostingDate(ctx context.Context, tx pgx.Tx) (value.Date, error)`                                                                                                                                                                                                                                              | Fee money uses the same serialised posting date as the unit's other collections.                                                       |
| 0015 `notify`         | `Enqueue(ctx context.Context, tx pgx.Tx, m notify.Message) error`                                                                                                                                                                                                                                                              | Staff reminders with the template extension below.                                                                                     |

The owner specs declare the following additions for v0.3.0.

- **0004 `org` (declared in spec 0004).** Add transactional authority read
  `FeeAuthority(ctx context.Context, tx pgx.Tx, on value.Date) (FeeAuthority, error)`. Result has
  `Ownership` (`public`, `private`, `unknown`), `EducationStream` (`sekolah`, `madrasah`, `other`, `unknown`),
  `AllowedFeeKinds []string`, `AcceptVoluntary bool`, `ValidFrom, ValidThrough value.Date`,
  `AuthorityRecordID value.ID`, `Revision int32`. Reads hold the current rule under shared lock through commit.
  Authorised administration stores the rule for a unit, issuer evidence, applicable jurisdiction, dates, receipt
  capacity and classification. The operator cannot approve its own unit rule. Missing or unknown rule fails closed.
- **0005 `access` (declared in spec 0005).** Grant guardian relation for the two scoped fee permission keys via
  `GuardianFeeStudents(ctx context.Context, on value.Date) ([]value.ID, error)`. Bind verified `auth.Subject` to
  a recorded guardian and current student links in this unit. Add the listed role seeds and guardian unit scope
  resolver. No inference from email domain, names, national numbers or possession of a receipt. Align binding with
  0025 without requiring the mobile app for an already approved binding.
- **0006 `entitlement` (declared in spec 0006).** Add
  `CheckFeature(ctx context.Context, module, feature string, write bool) error`, applied to `finance`/`fees`.
  The parent `finance` activation can authorise fees alone. The existing savings activation guard remains required
  when Savings is enabled. Existing agreements keep their granted features through migration. Use the existing
  active, read-only and not-active semantics and recheck the financial write before commit.
- **0007 `roster` (declared in spec 0007).** Add
  `FeeYear(ctx context.Context, tx pgx.Tx, yearID SchoolYearID) (FeeYearInfo, error)` and
  `FeeRosterSnapshot(ctx context.Context, tx pgx.Tx, yearID SchoolYearID, on value.Date, ids []people.StudentID) ([]FeePlacement, error)`.
  `FeeYearInfo` has `ID SchoolYearID`, `StartsOn, EndsOn value.Date`, `Semesters [2]SemesterInfo`,
  `Revision int32`, `Status string` (`planned`, `active`, `closed`). Each `FeePlacement` carries
  `StudentID people.StudentID`, `Active bool`, `AdmissionKind string` (`first_admission`, `returning`, `unknown`),
  `AdmissionYearID SchoolYearID`, `Revision int64`. An absent scoped student is `roster.ErrNotFound`. Check
  placement/status on the eligibility day and rule out an effective exit on or before that day. Protect the snapshot
  from concurrent placement and status changes until the write commits. Up to 200 pupils, order by ID.
- **0009 `privacy` (declared in spec 0009).** Add
  `CheckChildFeeProcessing(ctx context.Context, tx pgx.Tx, studentID people.StudentID, purpose string) error`.
  For `fee_administration`, check and serialise against the unit's recorded child-specific authority, purpose and
  applicable basis/consent. For `fee_guardian_view`, also verify the requesting guardian's current authority over
  the specific child. Preserve legally retained financial evidence and allow its access only under recorded
  retention/legal authority. Refusal and unavailable service must be distinguishable without leaking child data.
- **0011 `ledger` (declared in spec 0011).** Add `student_fee_receivable/student` debit-normal,
  `fee_income/unit` credit-normal, `fee_cash/staff|safe` debit-normal, `fee_bank/bank_account` debit-normal,
  `contribution_income/unit` credit-normal and `contribution_cash/staff|safe`,
  `contribution_bank/bank_account` debit-normal. Extend kind, holder-pair, posting whitelist, SQL constraints and
  invariants. 0011 declares the `fee_clearing/unit` debit-normal account for 0020 settlement. Register sources
  `finance.fee_invoice`, `finance.fee_payment`, `finance.fee_credit`, `finance.fee_contribution`, `finance.fee_refund`; use
  `ledger.reversal` for reversals. All new kinds disallow negative normal balances. Income accounts here are
  operational contra/offset accounts for accruals and later export, subject to the finance treatment sign-off.
- **0012 internal finance (declared in spec 0012).** Add
  `ResolveReceiptCustody(ctx context.Context, tx pgx.Tx, stream, channel string, bankID *value.ID) (ledger.AccountID, error)`
  and `VerifyReceiptBankCredit(ctx context.Context, tx pgx.Tx, bankID value.ID, evidenceID value.ID, reference string, on value.Date, amount value.Rupiah) (VerifiedBankCredit, error)`.
  `stream` is `fees` or `contributions`. Resolve the caller's own pocket for cash (treasurer may use the safe),
  or an approved destination for verified transfers. Evidence is the treasury actor’s authenticated attestation against bank records, stored with the canonical credit and restricted school reference. If that verified credit already exists, reuse its verification evidence for the deduplication check. Extend counted custody, handovers and bank movement to segregate these streams in 0012. Return approved streams and the provider-settlement restriction on the existing bank/custody list. Consume the 0012’s `GatewaySettlementDestination(ctx context.Context, tx pgx.Tx, bankID value.ID, purpose string) (ledger.AccountSpec, error)` for settlement claims, keeping the ordinary desk resolver separate. Savings reconciliation retains its original scope.
- **0015 `notify` (declared in spec 0015).** Register `fee_due_review` for in-app staff delivery only.
  Parameters `school_day` and `invoice_count`. Use an opaque source key and link to fee aging. No pupil detail,
  email, WhatsApp or push. Current 0015 staff-recipient contract remains unchanged.

## Data

All tables belong to `finance`. Every tenant table uses
`unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`, `ENABLE` and `FORCE ROW LEVEL SECURITY`. Use the unit
policy and `cendekia_app` grants from ADR 0006, enforce current-unit writes and apply the 0005 relations to reads.
Do not use foundation read scope for these routes. For every local reference, use a composite foreign key
`(unit_id, referenced_id)` to a local `UNIQUE (unit_id, id)`. External module IDs are validated via scoped contracts
and do not create SQL joins. UUIDs are server-issued UUIDv7. School dates are `date`, audit instants `timestamptz`,
amounts `bigint`, versions `integer NOT NULL DEFAULT 1`. Unique indexes below include `unit_id` first. Actor fields
store account and staff IDs separately. Tables that hold money evidence use append-only triggers as in 0011.

| Table                      | Columns, checks and indexes                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Application grants                                                                             |
| -------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `fee_plan`                 | `id uuid PK, school_year_id uuid, fee_code text, kind text, title text, amount bigint, opens_on date, closes_on date, eligibility_day smallint NULL, due_day smallint NULL, eligibility_on date NULL, due_on date NULL, status text, maker_subject uuid, maker_staff uuid, author_subject uuid, author_staff uuid, checker_subject uuid NULL, checker_staff uuid NULL, authority_revision integer NULL, authority_record_id uuid NULL, published_on date NULL, archived_on date NULL, created_at, updated_at, version`. Enforce FeeSchedule and candidate-state shape. Partial unique `(school_year_id,fee_code)` where draft or published. List index `(school_year_id,status,created_at DESC,id DESC)`. | SELECT, INSERT, UPDATE limited to allowed lifecycle fields.                                    |
| `fee_relief`               | `id uuid PK, fee_plan_id uuid, school_year_id uuid, fee_code text, student_id uuid, occurrence text, reason text, evidence_reference text, mode text, amount bigint NULL, basis_points smallint NULL, status text, maker_subject uuid, maker_staff uuid, checker_subject uuid NULL, checker_staff uuid NULL, decision_reason text NULL, created_at, decided_at NULL, version`. Enforce the terms and decisions. Unique partial `(student_id,school_year_id,fee_code,occurrence)` where approved. List index `(fee_plan_id,student_id,status,created_at DESC,id DESC)`.                                                                                                                                    | SELECT, INSERT, UPDATE decision fields only.                                                   |
| `fee_preview`              | `id uuid PK, fee_plan_id uuid, occurrence text, subject uuid, input_digest bytea, snapshot_digest bytea, eligible_on date, due_on date, ready boolean, expires_at, consumed_at NULL`. Both digests are 32 bytes. Index on expiry and on `(subject,id)`. Preview results use a subject-bound short-lived non-money idempotency snapshot. Remove expired rows and snapshots in a nonce purge job.                                                                                                                                                                                                                                                                                                           | SELECT, INSERT, UPDATE consumed_at only, DELETE via scheduler scope for expired previews only. |
| `fee_bill_run`             | `id uuid PK, fee_plan_id uuid, school_year_id uuid, occurrence text, preview_id uuid, roster_digest bytea, issue_subject uuid, issued_on date, posted_on date, billed_amount bigint, created_at`. Unique `preview_id`, with no FK to expiring preview storage.                                                                                                                                                                                                                                                                                                                                                                                                                                            | SELECT, INSERT.                                                                                |
| `fee_invoice`              | `id uuid PK, run_id uuid, student_id uuid, school_year_id uuid, fee_plan_id uuid, fee_code text, kind text, title text, occurrence text, eligible_on, issued_on, posted_on, due_on date, authority_record_id uuid, authority_revision integer, relief_id uuid NULL, gross_amount bigint, relief_amount bigint, journal_id uuid NULL, created_at`. Unique `(student_id,school_year_id,fee_code,occurrence)`. Check `0 <= relief_amount <= gross_amount` and journal required exactly for positive net. Index `(school_year_id,due_on,id)` and `(student_id,due_on,id)`.                                                                                                                                    | SELECT, INSERT.                                                                                |
| `fee_invoice_balance`      | `invoice_id uuid PK, paid_amount bigint, credit_amount bigint, balance bigint, version, changed_at`. Balance non-negative. Rebuildable from invoice journal facts and correction/payment allocations. Index `(balance,invoice_id)` for outstanding checks. Lock this row before any allocation or credit.                                                                                                                                                                                                                                                                                                                                                                                                 | SELECT, INSERT, UPDATE.                                                                        |
| `fee_payment`              | `id uuid PK, student_id uuid, channel text, origin text, amount bigint, received_on date, posted_on date, recorded_by_subject uuid, recorded_by_staff uuid NULL, custody_account_id uuid, bank_credit_id uuid NULL, order_id uuid NULL, replaces_payment_id uuid NULL, evidence_id uuid NULL, journal_id uuid, created_at`. Unique `order_id` when present and unique `replaces_payment_id` when present. Index `(student_id,posted_on DESC,id DESC)` and `(recorded_by_staff,posted_on DESC,id DESC)`. On bank transfers the evidence and credit are both required.                                                                                                                                      | SELECT, INSERT.                                                                                |
| `fee_payment_allocation`   | `payment_id uuid, invoice_id uuid, amount bigint`, PK `(unit_id,payment_id,invoice_id)`, `amount > 0`. Index `(invoice_id,payment_id)`. Sum equals the payment amount in the posting transaction.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | SELECT, INSERT.                                                                                |
| `fee_contribution`         | `id uuid PK, channel text, amount bigint, received_on date, posted_on date, recorder_subject uuid, recorder_staff uuid, custody_account_id uuid, bank_credit_id uuid NULL, evidence_id uuid NULL, authority_record_id uuid, authority_revision integer, journal_id uuid, created_at`. No student, invoice, expectation or due fields. Index `(posted_on DESC,id DESC)`.                                                                                                                                                                                                                                                                                                                                   | SELECT, INSERT.                                                                                |
| `fee_bank_credit`          | `id uuid PK, bank_account_id uuid, credit_digest bytea, digest_version smallint, verified_amount bigint, verified_on date, evidence_reference text, verifier_subject uuid, verifier_staff uuid NULL, created_at, claim_owner text, settlement_id uuid NULL, settlement_evidence_id uuid NULL`. Check that settlement and evidence IDs are present exactly for `gateway_settlement`; other claims are `desk_payment` or `contribution`. Unique `(bank_account_id,credit_digest)`. Only a matching manual replacement may reference the original desk claim; they never change it. Retain all deduplication keys for old digest versions during key rotation.                                               | SELECT, INSERT.                                                                                |
| `fee_correction`           | `id uuid PK, kind text, invoice_id uuid NULL, payment_id uuid NULL, contribution_id uuid NULL, requested_amount bigint NULL, applied_amount bigint NULL, evidence_reference text, reason text, decision_reason text NULL, status text, maker_subject uuid, maker_staff uuid, checker_subject uuid NULL, checker_staff uuid NULL, target_version integer NULL, journal_id uuid NULL, posted_on date NULL, created_at, decided_at NULL, version`. Exactly one target per kind. Unique partial approved reversal per payment or contribution and unique pending correction per target. Index `(status,created_at DESC,id DESC)`.                                                                             | SELECT, INSERT, UPDATE decision fields only.                                                   |
| `fee_applied_refund`       | `id uuid PK` from 0020 refund ID, `payment_id uuid UNIQUE`, `amount bigint, confirmation_on date, posted_on date, maker_staff_id uuid, checker_staff_id uuid, journal_id uuid, created_at`. Record immutable refund-derived allocation restores from the original payment items. Already reversed or refunded sources are excluded under the shared payment lock.                                                                                                                                                                                                                                                                                                                                         | SELECT, INSERT.                                                                                |
| `fee_receipt`              | `id uuid PK, number text, kind text, student_id uuid NULL, payment_id uuid NULL, contribution_id uuid NULL, correction_id uuid NULL, applied_refund_id uuid NULL, original_receipt_id uuid NULL, posted_on date, issued_on date, amount bigint, snapshot jsonb, created_at`. Unique number and one receipt per non-null target. A snapshot contains structured issue data and immutable display fields. A reversal label is derived from an approved correction receipt, never a mutation of the old snapshot. Index `(student_id,posted_on DESC,id DESC)`.                                                                                                                                               | SELECT, INSERT.                                                                                |
| `fee_reconciliation`       | `id uuid PK, through_on date, started_at, finished_at, result text, invoice_total bigint, ledger_total bigint, mismatch_count integer, issue_ids uuid[]`. Limit issue IDs to first 200, keep full count. Index `(through_on DESC,finished_at DESC,id DESC)`.                                                                                                                                                                                                                                                                                                                                                                                                                                              | SELECT, INSERT for finance worker, scoped SELECT for permitted aging reads.                    |
| `fee_reminder`             | `id uuid PK, school_day date, recipient_staff_id uuid, invoice_count integer, created_at`. Unique `(school_day,recipient_staff_id)`. Insert and enqueue together.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | SELECT, INSERT under scheduler scope.                                                          |
| `idempotency` and `outbox` | Finance's existing scoped stores. Bind HTTP dedupe to effective action, target and subject. Store the digest and immutable response references, never raw transfer evidence. Event IDs and durable money keys never expire.                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Existing finance grants.                                                                       |

Manual evidence references are short non-identifying keys in the school's restricted evidence register, which may be on paper. The school reviews evidence before entering a key. Do not accept claimant uploads of a family card, KIP card, certificate, bank screenshot or government export. Keep receipt display data and event-free, keyed credit digests in protected finance
storage. Purpose-restrict receipts and archival access. Implement a written retention and exit export schedule before
first real data. Preserve financial books and tax proof for the applicable legal period and location, including the
ten-year KUP rule where it applies. Archived proof is distinct from a generated PDF response. [Archival and tax
requirements](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

Migration creates tables, adds the ledger kinds alongside the existing kinds, seeds permissions and preserves the
existing receipt sequence and all savings balances. No retroactive invoices or opening adjustments from a prior
paper book run automatically. Unit readiness verifies the first occurrence to bill and a separately retained old-book
closing list. Empty accounts are provisioned in transactions using the ledger uniqueness contract.

## Behaviour

### Plan, eligibility and issue

```mermaid
stateDiagram-v2
    [*] --> Draft
    Draft --> Published: principal approves current revision
    Draft --> Archived: principal archives
    Published --> Archived: principal archives
    Archived --> [*]
```

```mermaid
stateDiagram-v2
    [*] --> Open: net fee greater than zero
    [*] --> Waived: full relief at issue
    Open --> Partial: payment below balance
    Open --> Paid: full payment
    Open --> Waived: approved full credit before any payment
    Partial --> Paid: remaining balance paid or credited
    Partial --> Open: last payment reversed, unpaid remains
    Paid --> Partial: payment reversal leaves partial payment
    Paid --> Open: payment reversal removes all paid amount
    Paid --> Waived: all payments reversed and authorised credits cover net
```

A plan may be drafted for a planned or active school year. Issuance requires the active year. Monthly periods
belong to one of its dated semesters and have a matching ISO year/month. `spp`, `admission` and `reenrolment`
are the fixed codes for those kinds. Activity codes are distinct approved event codes. Require the opening and
closing dates to lie inside the year. For SPP, weekday and holiday dates are still calendar dates. Require
`eligibilityDay <= dueDay`; the two derived dates must be in the same valid semester and in the plan's date
window. For one-off fees use the two saved dates within the plan window. A due day at or before expiry of the
year is required. Earlier and later records have independent creation and posting dates. Billing uses today
as the issue date. Require eligibility on or before today and due date on or after the later of today and the
posting date. A transfer out effective after the eligibility day does not rewrite the period's record. No automatic
proration, catch-up bill or same-foundation debt transfer occurs.

On preview, lock or read a consistent authority, plan, school year, placement, child-processing result and relief
snapshot. Mark rows excluded or ready. One rejected row makes that exact selection unissuable. Digest the sorted ID
set, plan and org versions, year, occurrence, eligibility/due dates, the current posting date and each version and
derived amount. Bind to subject, operation and unit. On issue, reuse an authenticated idempotent result if it has
already committed. Otherwise open the scoped transaction, lock the preview and plan, rebuild the digest, resolve
the posting date with 0012, lock the processed roster state in its owning contract and insert all rows. Do not
replace a previous invoice when a plan revision or roster membership changes. Authority classification and grant
must cover today and the posting day for a new compulsory charge or collection, with the binding year and kind.

Relief applies to the exact approved pupil, year, fee code and occurrence. A pending proposal from an archived
plan cannot be approved. An approved decision follows the logical occurrence through a replacement. The publishing
principal reviews affected relief counts and the recomputed charges before approving the replacement plan.
Carry the original relief ID on each invoice. One approval per logical occurrence keeps the choice deterministic.
Compute `min(gross, fixed)` or `gross × bps DIV 10000`; waiver covers all. Original cost minus initial relief is
the receivable basis. The credit balance and payment balance are independent additive histories.

### Desk and correction

```mermaid
sequenceDiagram
    actor Staff as Teller or treasurer
    participant API as Finance scope and guards
    participant Fees as Fee posting transaction
    participant Book as Posting calendar and ledger
    participant Numbering as Receipt series
    participant Audit as Audit and outbox
    Staff->>API: Record confirmed counter payment with idempotency key
    API->>API: Check unit, actor, feature and relation
    API->>Fees: Resolve same pupil, authority and destination, lock bills
    Fees->>Fees: Reserve verified bank credit if needed
    Fees->>Book: Post exact allocation total to custody and receivable
    Fees->>Numbering: Reserve next receipt number inside transaction
    Fees->>Audit: Append audit and event inside transaction
    Fees-->>API: Commit payment, allocations and snapshot
    API-->>Staff: Return receipt ID
    Staff->>API: Read receipt as PDF
    API-->>Staff: Serve frozen receipt with current correction label
```

Use a scoped idempotency lock first, then the posting calendar, authority and child-processing checks, relevant
plan or target locks, ascending invoice balance IDs, bank dedupe record, ledger account locks and number allocation.
All flows with overlapping locks use this order, including 0020. Scope and entitlement precede replay. Persist a
successful response keyed by subject, unit, method, operation, target and request digest. On replay, recheck the
read relation before returning protected data. Replay skips stale version and date checks. No response or key is
committed on rollback. For a POST transition a supplied version matches the committed version before the change.
For PATCH, a missing version is `precondition-required`; concurrent edits return `version-conflict`.

A payment must have a positive amount equal to the exact sum of unique allocations. Compare under invoice locks
with current balances, including committed future-posted transactions. A staff cash entry records counted cash at the desk, with change handled physically. It is received today. Transfers may be received earlier, but are posted
on the open school posting day. Canonical bank credit IDs derive from authoritative bank references per account,
not from payer text, slip filenames, transfer amount alone or front-end formatting. Require the treasurer to compare the bank credit amount, date, destination and reference with the receiving account’s transaction record before confirmation. The confirmation is an authenticated attestation. 0019 does not query the bank. Normalise according to that bank's identifier convention and store a keyed digest with scope.
If a bank cannot supply an authoritative identifier or an agency cannot verify it, keep the item outside fee
posting until resolved.

| Transaction                     | Debit                                  | Credit                  | Reference                                                                        |
| ------------------------------- | -------------------------------------- | ----------------------- | -------------------------------------------------------------------------------- |
| Issue invoice with positive net | Pupil fee receivable                   | Unit fee income         | Invoice ID, net amount                                                           |
| Staff cash or transfer          | Fee cash or fee bank                   | Pupil fee receivable    | Payment ID, sum of allocations                                                   |
| Online confirmation             | 0020 fee clearing or approved fee bank | Pupil fee receivable    | Payment ID with collection order ID                                              |
| Approved invoice credit         | Unit fee income                        | Pupil fee receivable    | Correction ID, reduction within unpaid balance                                   |
| Actual voluntary contribution   | Contribution cash or contribution bank | Contribution income     | Contribution ID                                                                  |
| Applied online refund           | Pupil fee receivable                   | Unit fee refund payable | Verified 0020 refund ID; exact original allocations, no second clearing movement |
| Reversal                        | Original credits                       | Original debits         | Original journal and approved correction, opposite postings                      |

Under the same locks, reverse a payment only when the evidence supports correction and the custody side can cover
the inverse. Reversal reopens the unpaid balance, restores each allocation exactly, and issues a corrective
receipt. Online receipt reversals require 0020's reconciliation route and stay outside the counter interface.
If an erroneous bank allocation is reversed, the treasurer may replace it by citing `replacesPaymentId` and the same
verified credit, amount and received date. The old payment must already have been reversed for `wrong_allocation`.
Check a new valid allocation, bind to the original credit, and allow one replacement per predecessor; a distinct
payment without that pointer conflicts. In-place receipt renumbering, manual bank-balance edits and deletion are
forbidden. A credit reduction never exceeds the outstanding amount. Approved relief can clear a whole unpaid
invoice but cannot create a refund or a credit held on behalf of the payer.

### Reads and reconciliation

Explicit staff `asOf` and all aging exports use posted dates up to and including that day. An invoice that has not
posted by `asOf` is omitted. The live staff and guardian invoice views use all committed movements and show
the difference between received, issued and posting dates where relevant. Their `asOf` is today and their overdue
calculation uses today's date. `getFeeAging` defaults to the posted history as of today. Its fixed bucket order is
current, 1–30, 31–60, 61–90, over 90 days. Due day itself is current. Credit, refund and reversal histories are evaluated
as of the report date, not using today's balance. All school days use Asia/Jakarta. Receipt issue day and sequence use the ledger posting day. The receipt retains the independently verified received day and the timestamp of entry. Receipts expose the pupil display only to permitted roles and use immutable
issue fields. A receipt for a general contribution carries no pupil or payer name. Audit targets are scoped IDs and
avoid payee information.

For the registered `finance.fee_aging` export source, schema filters are `asOf` and `schoolYearId` with the same
types as `getFeeAging`. Require `finance.fee_aging.read` and audit the export under 0008. Emit five integer-rupiah
bucket rows even when empty, with report day and bucket label. Fail closed if permissions change before the job
reads. The export contains no pupil names. The existing export request, polling and result expiry belong to 0008.

In the `finance.fee_reconcile` step of 0002's nightly `reconcile` job (00:30 Asia/Jakarta), run a repeatable-read scoped check through the last complete day. Compare posted
invoice net, credits, allocation originals, reversals and confirmed applied refunds with the receivable journals, and verify that every
confirmed collection has a unique receipt whose total matches the journal. Compare custody by stream against the
applicable count and verified bank proof when present. Persist reconciled-through and mismatch state. Use the last result only if its through-day equals the requested as-of day. Reconciliation is unit-wide even when the report has a year filter. The `finance.fee_reminders` step of the same job claims a unique recipient/day summary and
does not repeat `enqueue` if the claim committed. Include invoices that became overdue since the last completed
reminder day and are still unpaid. If a worker was unavailable, the next run coalesces outstanding days into one
summary per recipient. The guardian reminder appears alongside the bill on access with no independent delivery
credential.

## Threat model

Assets include the fee receivable, receipt sequence, cash and bank evidence, child and relief records, scope
bindings, and authorisation evidence. Actors include guardians, desk staff, approvers, foundation staff and an
authenticated 0020 worker.

| Abuse or failure                                                          | Control and proof                                                                                                                                        |
| ------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Public-school levy disguised as a donation or activity fee                | Verified ownership and kind from org, write-time gate, separate actual contribution route with no schedule, pupil, target or arrears. AC-002 and AC-003. |
| Treasurer creates a fictitious debt or cancels their own write            | Recorded review trail and distinct maker/checker accounts and staff IDs. AC-005 and AC-014.                                                              |
| Teller requests a payout or invents bank credit                           | Teller role limited to own physical cash and receipts. Verified bank evidence required for treasury. AC-010 and AC-011.                                  |
| Interest in a sibling's arrears or a family vulnerability                 | Explicit guardian membership and child relation, scoped audit, no cache, no national ID or relief reason in guardian output. AC-018 and AC-019.          |
| Altered client total, rotated idempotency keys or simultaneous settlement | Server balance under locks, canonical credit uniqueness, immutable receipts, same-order reuse and reconciliation. AC-008, AC-012 and AC-013.             |
| Evidence leaks through traces, receipt URLs or delayed audit              | Scope checks before output, protected snapshots, no raw external IDs, fail-closed audit and aid labels private. AC-018 and AC-020.                       |
| External dependency or late response leaves a phantom receipt             | Transactional number, journal and audit, separate retryable PDF read. AC-021 and AC-022.                                                                 |
| Mandated fees attached to report cards or another unit's services         | No eligibility output to other features, unit identity required, offboard records without affecting academic access. AC-016 and AC-019.                  |

## Acceptance Criteria

### AC-001: C1 happy path: approved annual plan and monthly bill

Covers: FR-001, FR-002, FR-007, FR-008, BR-001, BR-003, UX-001

Given an eligible private MI with its July–June year and two dated semesters, When the treasurer drafts Rp150.000 monthly SPP, a different principal publishes it, and the treasurer previews and issues August for two active pupils, Then each pupil has one invoice with the configured dates, the receivable totals Rp300.000 and issue returns the IDs and amounts from the preview.

### AC-002: C2 validation: unit classification and rule enforcement

Covers: FR-001, FR-003, FR-004, FR-008, BR-002, UX-001

Given one state MTs, a public SD, a private TK with an expired rule and a private unit with unknown ownership, When a treasurer attempts a mandatory plan, preview, issuance or new compulsory collection using any fee kind, Then the API returns `fee-not-authorised`, the write creates no bill or receipt, and public UI shows voluntary contribution only when authority permits it.

### AC-003: C6 money and limits: voluntary contribution creates no debt

Covers: FR-004, FR-011, FR-013, BR-002, BR-003, BR-007, UX-001

Given a public SD with documented voluntary receipt authority, When a treasurer records Rp20.000 in counted contribution cash, Then the contribution ledger increases by Rp20.000, one numbered receipt exists with no pupil, and aging and receivables stay at zero. When a request adds a target amount, pupil, due date or invoice ID, Then validation refuses it and books nothing.

### AC-004: C2 validation: school year, due date and eligible roster

Covers: FR-001, FR-007, FR-008, FR-009, BR-001, BR-006

Given a roster with a withdrawn pupil, a returning pupil and a first admission, When a draft uses an invalid schedule, a preview uses a past due date or duplicate selection, or an admission run selects a returning pupil, Then invalid schedules and inputs are refused, ineligible rows cannot be issued, an active first admission can be billed, and an effective transfer only changes eligible future occurrences.

### AC-005: C3 permission: different checker and limited roles

Covers: FR-002, FR-005, FR-006, FR-012, BR-004, UX-001

Given one staff person with principal and treasury roles under two sign-in accounts and a homeroom teacher, When the maker tries to approve their own draft, relief or correction or the teacher calls a staff route, Then the maker receives `same-person-refused`, the teacher receives `forbidden`, restricted actions are absent from their menus, and no plan or money changes.

### AC-006: C6 money and limits: relief calculation and scope

Covers: FR-005, FR-006, FR-007, FR-008, BR-003, BR-008, UX-001

Given approved sibling relief of 2,500 basis points on Rp150.003, approved full orphan relief and a pupil with a KIP credential without a school decision, When the treasurer issues the three amounts, Then the charges are Rp112.503, zero and Rp150.003 respectively, only positive bills have journals, and guardian-facing amounts contain no reason. When a second relief is submitted for an already approved occurrence, an evidence reference is missing, or two modes are combined, Then no new approval is applied.

### AC-007: C5 concurrency and retries: stale versions, roster and relief

Covers: FR-002, FR-006, FR-007, FR-008, FR-009, FR-014, NFR-003

Given a saved plan version and a ready preview, When one editor commits and another submits the old version, the authority expires, or a roster or relief version changes before issue, Then stale PATCH returns 412, missing version returns 428, a changed preview is refused, and the issued count and ledger remain unchanged for that attempt.

### AC-008: C5 concurrency and retries: bill run replay and overlap

Covers: FR-007, FR-008, FR-014, BR-001, BR-003, NFR-003

Given two concurrent ready previews that share one pupil and one occurrence, When both are issued and the winner is retried with the same key, Then one batch commits, the second creates no rows, and replay returns the original IDs. When the key is reused with a different selection, Then the request receives 422 and no journal changes.

### AC-009: C1 happy path: cash split across one pupil's bills

Covers: FR-010, FR-013, FR-015, BR-003, BR-006, BR-007, UX-002

Given two unpaid bills for one pupil and a teller's counted cash receipt, When a single Rp90.000 payment is allocated Rp40.000 and Rp50.000, Then one balanced journal credits that pupil's receivables, one receipt shows both lines, and the ordered payment history and open balances match the allocation.

### AC-010: C3 permission: teller transfer and custody boundaries

Covers: FR-010, FR-011, FR-015, BR-004, BR-007, UX-002

Given a teller and a fee-receiving bank account, When the teller sends a bank transfer or tries to choose a different staff cash pocket, Then the API refuses the operation and writes nothing. When the treasurer supplies a verified scoped bank credit, Then the scoped bank asset increases by exactly the receipt amount.

### AC-011: C2 validation: real receipt proof and invalid allocations

Covers: FR-010, FR-011, FR-013, BR-003, BR-005, UX-002

Given an unverified transfer screenshot or a payment with duplicate invoice IDs, fractional rupiah, another pupil's bill or an allocation above its balance, When the counter submits it, Then the request receives the relevant 4xx problem and creates no ledger entry, receipt or idempotent success.

### AC-012: C5 concurrency and retries: dual desk and bank dedupe

Covers: FR-004, FR-010, FR-011, FR-014, BR-005, BR-006, NFR-003

Given that two desks use different keys and share one unpaid balance or an identical bank credit, When they submit simultaneously, including a concurrent contribution or 0020 path for the credit, Then only one consumes the credit or pays the balance, and receipt numbering and journal uniqueness survive rollback. When the committed command is retried, Then the server returns the same response and replay header.

### AC-013: C6 money and limits: provider handoff uses fee rules

Covers: FR-010, FR-011, FR-014, BR-003, BR-005

Given a verified 0020 order with the correct allocated amount, When two confirmations arrive, Then the same result returns for the same verified input and one receipt and allocation commit. When a second provider confirmation changes the amount, matches an already recorded canonical bank credit, or tries to apply to a bill cleared at the counter, Then 0019 refuses it for private reconciliation and creates no second fee payment.

### AC-014: C6 money and limits: corrected receipt with history

Covers: FR-004, FR-012, FR-013, FR-014, BR-003, BR-005, BR-006, BR-007

Given a verified erroneous fee payment, an already closed posting day and a principal distinct from the maker, When the correction is approved, Then a reversal posts on the shared open day, the exact allocation reopens, and the old receipt keeps its number with a correction link. When the treasurer submits one verified same-credit replacement after an approved wrong allocation, Then one replacement commits and a second cannot. When a voluntary receipt was recorded in error, Then its approved reversal affects only the contribution books.

### AC-015: C2 validation: excess or stale correction

Covers: FR-006, FR-012, FR-013, BR-003, BR-005, BR-006, NFR-003

Given a pending credit note above the current outstanding amount, an already reversed receipt, a missing evidence reference or a custody reversal that would make an account negative, When a checker attempts approval, Then the request is refused and no new journal or number exists. When the principal rejects a pending request, Then the decision changes state without posting.

### AC-016: C11 reports and export: aging boundary and ledger agreement

Covers: FR-015, FR-017, BR-001, BR-003, BR-006, BR-007, UX-003

Given invoices due today, 1, 30, 31, 60, 61, 90 and 91 days earlier with partial payment and a later dated reversal, When a treasurer queries and exports aging for today and the earlier date, Then boundary amounts land in the five prescribed buckets, only posted history contributes, export equals the API totals and a forced journal mismatch marks the report unreconciled. No academic access changes.

### AC-017: C8 notice: initial overdue and retry

Covers: FR-015, FR-017, FR-019, BR-002, BR-008, UX-003

Given an active unit with a newly overdue unpaid invoice, a paid one and a contribution, When the daily reminder retries after enqueue failure, Then the treasurer receives one in-app aggregate after the retry, the guardian sees overdue at next authorised access, and no paid, waived, contribution or unentitled notice is issued.

### AC-018: C3 permission: guardian binding and withdrawal

Covers: FR-013, FR-016, FR-018, BR-004, BR-008, UX-003

Given an authenticated guardian linked to one minor and a previously accessible receipt, When that guardian reads the invoice list and receipt or another parent guesses its ID, Then only the current verified link succeeds with generic relief and no external reference. After the first guardian's link or authority ends, When they retry the list and the receipt, Then no child data is returned.

### AC-019: C4 tenancy: mixed foundation remains isolated

Covers: FR-001, FR-004, FR-005, FR-007, FR-008, FR-010, FR-011, FR-012, FR-015, FR-016, FR-018, BR-001, BR-004, BR-007, BR-008

Given two units of one foundation and known IDs from both, When a signed-in treasurer for one unit uses the other unit's IDs in a scoped request, Then the resource is 404 and the application role cannot alter the row through RLS. When the caller forges `X-Unit-ID`, Then the scope resolver returns `no-membership`. A board role has no unit fee route through its read grant.

### AC-020: C7 audit: durable writes with minimised evidence

Covers: FR-005, FR-012, FR-013, FR-016, FR-018, BR-008

Given a recorded fee with confidential KIP/PIP or orphan evidence and one original receipt above Rp5.000.000, When the principal approves relief and the guardian reads the receipt, Then audit records actor, scope, action and allowed changes, the receipt asks for stamp review, and logs, event payloads and guardian output omit the relief reason, evidence reference and bank identifier. If the read audit cannot commit, Then the document is withheld.

### AC-021: C10 weak network: transactional dependencies

Covers: FR-004, FR-008, FR-010, FR-012, FR-014, FR-018, FR-020, NFR-003, UX-002

Given a submitted invoice run or desk payment, When ledger, numbering, roster or audit fails mid-transaction, Then no journal, receipt, sequence number, event or success key is committed and the retry is safe. When processing authority is explicitly denied, Then the response is a refusal rather than a saved draft or successful payment.

### AC-022: C10 weak network: receipt read failure after commit

Covers: FR-013, FR-014, FR-020, BR-006, UX-002, UX-004

Given the desk response was lost after commit and the PDF service is currently unavailable, When the teller reuses the same key and then requests PDF, Then replay yields the original receipt without a duplicate and the PDF read returns `receipt-unavailable`. The HTML/JSON receipt still works. When PDF rendering recovers, Then it uses the same receipt number and issue fields.

### AC-023: C9 entitlement: inactive, lapsed and paused

Covers: FR-003, FR-015, FR-016, FR-017, FR-019, UX-001

Given one unit with fees off, one with fees lapsed and one with the write rollout paused, When staff or guardians use the flow, Then off hides the fee routes and returns 403, lapsed allows scoped reads only, and paused permits authorised history while refusing money and plan writes. Entitling fees alone does not activate savings.

### AC-024: C12 usability and load: counter and guardian critical paths

Covers: FR-007, FR-010, FR-013, FR-015, FR-016, NFR-001, NFR-002, NFR-003, UX-001, UX-002, UX-003, UX-004

Given 1,000 synthetic pupils, twelve monthly periods and ten desk sessions on staging, When users review a 200-row bill batch, pay up to twelve bills and access a receipt with keyboard and screen reader at 360 CSS pixels, Then the 5-second bill and 2-second desk/PDF budgets hold at p95, all status changes are announced, 200% zoom preserves the workflow, and the interleaving suite generates zero duplicate or negative amounts.

### AC-025: C4 tenancy: narrow collectible snapshot

Covers: FR-021, BR-001, BR-004, BR-008

Given an authorised guardian and a fixture with thirteen collectible bills plus an unrelated pupil, When 0020 requests a scoped snapshot, Then it gets at most twelve due-ordered bills for the intended pupil and no name or national number. When 0020 supplies a cross-unit or unrelated invoice ID or omits purpose, Then it receives no target and cannot apply a payment.

### AC-026: C5 concurrency: shared settlement credit

Covers: FR-010, FR-011, FR-022, BR-005, NFR-003

Given a canonical credit in a designated provider account and two settlement workers, When they and the counter race, Then one settlement claim can commit, exact retries reuse it, and desk payment, desk replacement and contribution are refused. Given an existing incompatible desk claim, When the verified settlement runs, Then it stays in review without a second bank journal.

### AC-027: C6 money and limits: applied refund restores receivable

Covers: FR-012, FR-013, FR-014, FR-023, BR-003, BR-006, NFR-003

Given a confirmed and approved full online refund after settlement, When the gated port receives it twice, Then it restores the original per-invoice allocation once, credits only the refund payable, and returns one numbered correction receipt linked from the original. Given a partial, changed, unapproved, already reversed or never enabled request, When it reaches the port, Then no refund journal or receipt commits.

## Stories

| Story    | Title                                                                                | Delivers                                                       | Depends on                                           | Size | Release |
| -------- | ------------------------------------------------------------------------------------ | -------------------------------------------------------------- | ---------------------------------------------------- | ---- | ------- |
| ST-26.0  | Contract: finance operations with 501 responses                                      | Contract, AC-002, AC-011, AC-019 request and problem coverage  | —                                                    | S    | v0.3.0  |
| ST-26.1  | Backend: authority, feature grants and scoped schema                                 | AC-002, AC-019, AC-023                                         | ST-26.0, 0004–0006 additions                         | M    | v0.3.0  |
| ST-26.2  | Backend: draft lifecycle and relief review                                           | AC-001, AC-004, AC-005, AC-006, AC-007                         | ST-26.1, 0007 and 0009 additions                     | M    | v0.3.0  |
| ST-26.3  | Backend: scoped bill preview, ledger and issue                                       | AC-001, AC-004, AC-006, AC-007, AC-008, AC-021                 | ST-26.2, 0011 and 0012 additions                     | M    | v0.3.0  |
| ST-26.4  | Backend: fee cash and transfer with numbered receipts                                | AC-009, AC-010, AC-011, AC-012, AC-020, AC-021, AC-022         | ST-26.3, 0012 addition                               | M    | v0.3.0  |
| ST-26.5  | Backend: voluntary records and protected custody                                     | AC-002, AC-003, AC-012, AC-019, AC-021                         | ST-26.4                                              | S    | v0.3.0  |
| ST-26.6  | Backend: approval, credit, reversal and replacement                                  | AC-014, AC-015, AC-020, AC-021                                 | ST-26.5                                              | M    | v0.3.0  |
| ST-26.7  | Backend: provider-neutral confirmed collection port                                  | AC-012, AC-013                                                 | ST-26.4, 0020 contract agreement                     | S    | v0.3.0  |
| ST-26.8  | Backend: aging export, reconciliation and reminders                                  | AC-016, AC-017                                                 | ST-26.4, ST-26.6, 0015 addition                      | M    | v0.3.0  |
| ST-26.9  | Backend: authorised child projection and receipt list                                | AC-019, AC-020, AC-023                                         | ST-26.4, 0005 and 0009 additions                     | S    | v0.3.0  |
| ST-26.10 | Web: annual plan, relief and issue                                                   | AC-001, AC-002, AC-005, AC-006, AC-007, AC-024                 | ST-26.0                                              | M    | v0.3.0  |
| ST-26.11 | Web: desk, contribution and correction workflow                                      | AC-003, AC-009, AC-010, AC-011, AC-014, AC-015, AC-022, AC-024 | ST-26.0                                              | M    | v0.3.0  |
| ST-26.12 | Web: aging and receipt accessibility                                                 | AC-016, AC-017, AC-023, AC-024                                 | ST-26.0                                              | M    | v0.3.0  |
| ST-26.14 | Backend: scoped 0020 fee projection, shared credit registry and gated applied refund | AC-025, AC-026, AC-027                                         | ST-26.6, ST-26.7, 0020 claim and refund coordination | M    | v0.3.0  |
| ST-26.13 | Staging: counter reconciliation and rollout exercise                                 | AC-012, AC-019, AC-021, AC-023, AC-024                         | ST-26.8 through ST-26.12                             | S    | v0.3.0  |
| ST-26.15 | Backend and web: guardian fee view and receipts on 0025's guardian sessions          | AC-018                                                         | ST-26.9, ST-26.12, ST-31.2                           | M    | v0.4.0  |

## Rollout

Use `finance.fees` to enable writes per eligible unit. Install additive schemas, permissions and ledger kind
changes without modifying prior records. Ship the contract while writes are off. Prove the voluntary-only case
and one private school and private madrasah with synthetic authority rules and term data. Before enabling any
real unit, record verified authority, go-live period, opening archive reference, data/controller decisions,
guardian access readiness, staff custody streams and the transition for external proof. Prove an actual
reconciliation after the first counter close. Rehearse blocked bank evidence, number rollback and one erroneous
receipt reversal. Turn writes off to halt processing, keep authorised invoice and receipt reads, pause jobs and
route verified incoming credits to the existing school review process. Never roll back accounting by deleting
financial records. Keep narrow guardian read exposure off until binding and authority gates are operational.

Enable `finance.gateway_applied_refunds` only after verified 0020 funding, refund scope and receipt tests. Pause
new approvals without erasing posted or pending verified refund evidence.

## Open Questions

- [BLOCKING] Which authority signs off the first school's fee kinds, dates and waivers after checking unit type, funding, local rules and the 2025 constitutional ruling? No compulsory billing goes live for that unit before evidence is approved. Decides: the foundation (principal and treasurer) of the first fee school, checked by Fariz. By: before `finance.fees` is enabled for that unit. Meanwhile ST-26.0 treats fee kinds, dates and waivers as unit data behind an approved authority record.
- [BLOCKING] Who approves the v0.3.0 fee custody split, operational receivable offset and opening old-book reconciliation under the school's accounting procedures? No money goes live until the chart and counter-close proof are confirmed. Decides: the first school's treasurer and foundation, with Fariz. By: before ST-26.13's staging exercise is signed off. Meanwhile ST-26.0 uses the account kinds declared in 0011 for v0.3.0.
- [BLOCKING] What verified guardian onboarding and child-specific processing authority are available for v0.3.0 web access before the mobile app in 0025? Keep the guardian web route disabled for real data until approved. Staff desk proof remains available. Decides: Fariz and the data controller of the first unit. By: before ST-26.15 (v0.4.0) is enabled. Meanwhile the guardian routes are in the contract but stay off until v0.4.0, and v0.3.0 is staff-only with printed bills and receipts.
- [NON-BLOCKING] 0020 confirmed-payment handoff. Default assumed: reconcile credits that 0019 rejects separately, agree on bank identity, and keep the 0020 path off until tested.
- [NON-BLOCKING] Can one verified transfer cover multiple pupils safely at the first school? Default assumed: one pupil per receipt and no automatic mixed-pupil allocation.
- [NON-BLOCKING] Release v0.4.0, for 0024. Admission charge validation and issuance are built with spec 0024.
- [NON-BLOCKING] Release v0.4.0, for 0027. The fee receipt search source is built with spec 0027.
- [NON-BLOCKING] Release v0.5.0, for 0028. The arrears reader and next-year view are built with spec 0028.

## Changes

- 2026-12-05: Drafted EP-26 plans, relief, invoice issue, counter collection, aging and guardian proof.
- 2026-12-05: Added the 0020 collectible-fee projection, shared settlement credit claim and gated applied-refund receipt link.

- 6 December 2026: declared contracts requested by later specs (0003, 0004, 0005, 0006, 0007, 0009, 0011, 0012, 0015).

- 6 December 2026: declared contracts requested by later specs (0021, 0024, 0027, 0028).
- 2026-12-07: nightly reconciliation and reminders are the `finance.fee_reconcile` and `finance.fee_reminders` steps of 0002's `reconcile` job ([ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Scheduler jobs).
- 2026-12-07: each BLOCKING question names who decides, by when, and what the contract story assumes meanwhile.
- 2026-12-07: Summary for approval added.

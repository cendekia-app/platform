# 0019. Student fees (SPP)

Status: Adopted for build under Fariz's delegation, 2026-12-23; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.3.0
Epics: EP-26
Modules: finance, org, roster, people, access, privacy, audit, entitlement, setting, document, notify, engines/ledger, apps/frontend/web
Depends on: 0003 (subject and verified guardian identity), 0004 (unit, letterhead and fee authority), 0005 (permissions and guardian relation), 0006 (entitlement), 0007 (people, roster and fee snapshots), 0008 (exports), 0009 (audit and proposed processing authority), 0010 (numbering), 0011 (ledger and account kinds), 0012 (posting calendar and fee custody), 0015 (staff notices and fee review template)
Updated: 2026-12-23

## Objective

A school that may charge fees can approve a yearly plan (including fee tiers by grade or intake year and optional
entrance-fee instalments), import reviewed opening arrears when starting mid-year, bill eligible pupils across a
whole plan, collect desk cash or verified bank transfers for one pupil or siblings in the same unit, and reconcile
month-end collections and receivables with zero unexplained differences. A public unit can record actual voluntary
contributions without creating an obligation. A guardian can see the charges, credits, payments and receipts for
their linked child once verified guardian access is enabled. The first paid school's month-end acceptance is zero
unexplained differences among outstanding invoices, posted receivables, monthly roll-forward summaries and verified
payment receipts.

## Evidence and assumptions

- _Sumbangan_ (voluntary contribution) and _pungutan_ (compulsory levy) are distinct. Under Permendikbud 75/2016
  arts. 10 and 12, a school committee (_Komite Sekolah_) may raise aid or voluntary contributions under a proposal
  booked to a joint account, while compulsory levies (_pungutan_) and interference with learning evaluation are
  prohibited. For madrasah, PMA 66/2016 art. 62C bars charging financially unable families or tying community
  financing to admissions, assessment or graduation, and PMA 16/2020 arts. 1, 10–12 and 23 require voluntary
  madrasah committee contributions to use a separate committee account (_rekening tersendiri_). Public basic
  education and the financing of qualifying private basic schools are further framed by UU 20/2003 art. 34, PP
  48/2008 and Constitutional Court ruling MK 3/PUU-XXII/2024 (27 May 2025, pp. 7–8), which extends state funding
  responsibility to community-run basic education gradually and selectively while recognising that self-funded or
  distinctive-curriculum private units may still charge fees provided they maintain financing relief schemes
  (_skema kemudahan pembiayaan_). This release applies a conservative no-compulsory-fees product rule to all public
  units, including state madrasah, and requires separately verified authority for private units.
  [Permendikbud 75/2016 arts. 10, 12](https://www.peraturan.go.id/files/bn2117-2016.pdf) ·
  [PMA 66/2016 art. 62C](https://www.peraturan.go.id/files/bn2101-2016.pdf) ·
  [PMA 16/2020 arts. 1, 10–12, 23](https://www.peraturan.go.id/files/bn520-2020.pdf) ·
  [MK 3/PUU-XXII/2024 synopsis](https://www.mkri.id/public/content/persidangan/sinopsis/ikhtisar_3727_2612_Ikhtisar%203PUU2024%20%28ACC%20PM%20III%29.pdf) ·
  [School financing scope](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- A _yayasan_ (foundation) can operate both _sekolah_ (schools) and _madrasah_ (Islamic schools) with separate authorities and books. Dapodik and EMIS identity aid operator reconciliation. The billing key is Cendekia's unit-local student ID. Neither external registry, nor a registry number supplied at the desk, decides eligibility or access. [External identifiers](../architecture/external-systems.md#4-identifiers)
- The _tahun ajaran_ (school year) commonly spans July through June across two semesters. Use the unit's recorded term boundaries, Cendekia school days in Asia/Jakarta and ISO calendar months as distinct fields. [Calendar and custody practice](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- A _bendahara_ (treasurer) can verify an incoming transfer from the school's bank records and retain the bank transaction reference. A slip from a payer indicates a claim awaiting verification. The _kuitansi_ (receipt) proves the recorded collection, carries a durable number, unit letterhead, school year, class, Indonesian amount in words (_terbilang_) and remaining balance per allocated invoice. Under UU 10/2020 arts. 3(2)(g) and 4, stamp duty applies per document stating receipt of money or debt settlement above Rp5.000.000. QRIS and virtual accounts are provider flows with separate fee, settlement and reconciliation rules.
  [UU 10/2020 Bea Meterai](https://peraturan.bpk.go.id/Download/141992/UU%20Nomor%2010%20Tahun%202020.pdf) ·
  [Payment rails](../architecture/external-systems.md#banks-virtual-accounts-qris-and-gateways) ·
  [Receipt rules](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- KIP is a programme credential and PIP has distinct nomination and award stages. Any school fee relief based on KIP/PIP needs a school decision. PIP money is outside this ledger. [PIP and KIP](../architecture/external-systems.md#sipintar-pip-and-kip)
- Indonesian private school billing practice (verified against live school payment workflows) requires fee tariffs differentiated by grade (_tingkat_) or intake year (_angkatan_), entrance-fee instalments (_cicilan uang pangkal_), annual or semester-long scholarships and sibling discounts (_keringanan_) approved once and revocable for unbilled months, mid-year opening arrears (_tunggakan awal_) when onboarding outside July, multi-child same-unit transfers, advance payment of future months, and monthly collection roll-forwards.
  [APPSO billing features](https://www.appso.id/fitur/pembayaran-sekolah) ·
  [Uang Sekolah billing features](https://www.uangsekolah.com/)
- This spec models fixed rupiah amounts or whole-basis-point relief rates over contiguous occurrence ranges, single-pupil receipts for individual payments, atomic multi-pupil same-unit payment sessions (2–6 pupils, one receipt per pupil, one verified bank credit or counted cash total split exactly), chunked whole-plan bill runs (<= 200 rows per database transaction), single-pupil early issuance for remaining months of the active year, and principal-approved opening arrears offset to `opening_balance/unit`. Cross-unit transfers remain prohibited.

## Non-Goals

- Initiating payments, QRIS/VA issuance, online callbacks, fees, settlement, bank statement import and automated bank matching live in 0020 (EP-27). This spec records checked cash and transfers already received by the school.
- Cendekia subscription charges, PIP disbursement, savings deductions, family credit wallets, processing manual cash or bank refunds to parents (including refunds of paid early-issued future months when a pupil leaves, or overbilled paid invoices where no other unpaid or future bill exists), general ledger reporting, statutory revenue recognition, and cross-unit cash movement are separate workflows. Manual cash/bank refund disbursement cannot be made safe inside 0019 without verified payee/guardian payout identity, signed disbursement proof, 0012 safe outflow hooks and unit refund policy rules, and is explicitly left out until a dedicated refund-disbursement spec exists.
- Automatic calendar-day proration for mid-month joiners and per-student bespoke instalment renegotiation are outside v0.3.0. Schools handle mid-month joiners through plan eligibility plus approved relief (FR-005), and handle staggered entrance fees through plan-level instalment schedules plus partial payments.
- A missed or unpaid bill does not affect report cards, exam access, diplomas, placement or enrolment. This follows the [PRD exclusions](../../PRD.md).
- Committee campaigns, pledges and committee bank accounting (including separate _Komite Madrasah_ accounts under PMA 16/2020 art. 12(3) and joint _Komite Sekolah_ accounts under Permendikbud 75/2016 art. 10(4)) are outside EP-26. Record only an actual contribution the unit is authorised to receive itself. Guardian account provisioning and mobile push live in 0025. EP-26 delivers an authenticated web projection kept behind its own feature flag until approved guardian onboarding and child-specific processing authority are active, plus staff-issued receipts at launch.

## Requirements

### Authority and plans

- FR-001: When a treasurer creates a plan, the system shall bind it to one scoped unit, school year, fee code, fee kind and optional target scope (grade levels and/or intake school years), with a positive whole-rupiah amount and a schedule. The kinds are monthly SPP, admission fee (_uang pangkal_), re-enrolment (_daftar ulang_) and activity fee. Admission and re-enrolment plans may specify either a single `once` schedule or 2–12 instalment terms (`term_01`–`term_12`) whose positive whole-rupiah amounts sum exactly to the plan amount. Multiple draft or published plans for the same school year and canonical fee code (`spp`, `admission`, `reenrolment`) are permitted only when their `(gradeLevelIds, admissionYearIds)` target scopes are mutually disjoint; any overlap shall be refused with `plan-scope-overlap`. The unit fee authority shall permit the intended fee kind before a draft can be created or edited. [School financing](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- FR-002: When a principal other than the maker publishes a valid draft, the system shall freeze it and record the scope, approval and authority revision. When a principal archives a plan, the system shall stop further issuance from it and preserve issued invoices. A later plan with the same year, fee code and scope may replace it after archival without resetting occurrence uniqueness.
- FR-003: If the unit is public, including a state madrasah, or has unknown ownership, then the system shall refuse all compulsory fee drafts, publication, previews, issuance, early issuance, opening-arrear proposals/approvals and collection. If a private unit's authority is missing, expired, mismatched or excludes the fee kind, then the system shall refuse those operations. The system shall recheck authority at commit and shall leave historical reads and authorised corrections available. [School financing](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- FR-004: When a bank-confirmed transfer or counted cash contribution is recorded, the system shall require known ownership and current authority for voluntary receipts and capture only the amount chosen and received, channel and proof. It shall post to the separate contribution account and issue a contribution receipt. No target amount, arrears, due date, obligation, reminder or student allocation exists in the contribution flow. [Committee and school financing](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

### Relief and bill runs

- FR-005: When a treasurer proposes fee relief for a student and published plan across a contiguous occurrence range (`fromOccurrence` through `throughOccurrence`, 1–12 occurrences within the plan's calendar), the system shall save the reason code (sibling, orphan, scholarship, KIP/PIP or other approved relief), reference to the school's restricted evidence register, and exactly one fixed amount, rate or full waiver.
- FR-006: When a principal decides a pending relief request, the system shall require a distinct maker and shall approve or reject the entire occurrence range in one decision with a decision reason code. If any occurrence in the range has already been invoiced, the rule is stale, or another active approved relief covers any occurrence in the range for that pupil, year and fee code, the system shall refuse approval with `fee-state-conflict`. Post-issue relief uses FR-012. To stop an approved relief for unbilled future occurrences, a treasurer shall propose revocation from a stated `effectiveFromOccurrence` with a reason code and evidence reference, and a distinct principal shall decide it; revocation shall leave already-invoiced occurrences unchanged and shall refuse with `fee-state-conflict` if `effectiveFromOccurrence` or any later occurrence in the revoked tail is already invoiced. [PIP/KIP and data minimisation](../architecture/external-systems.md#sipintar-pip-and-kip)
- FR-007: When staff preview a bill run for one published plan, occurrence and selection scope (`plan_eligible` for all eligible pupils matching the plan's target scope, `class_groups`, or explicit `studentIds`), the system shall resolve eligible amounts, approved relief, late-joiner flags, and skipped rows (`not_eligible`, `already_billed`, `processing_refused`) across up to 2,000 pupils, partition eligible pupils into deterministic <= 200-pupil chunks sorted by `studentId`, and seal a 15-minute digest of plan, authority, roster and relief state for the eligible selection. Skipped rows are reported separately for review and do not block issuing the eligible set; if zero pupils are eligible, the preview marks `ready: false`. The preview shall create no receivable. [School calendar](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- FR-008: When a treasurer issues a ready preview, the system shall create one logical bill run for the whole selection and execute each <= 200-pupil chunk in its own atomic write transaction, rebuilding and verifying plan, authority, roster, relief and uniqueness under lock before committing that chunk. Issuing commits the first chunk; while the run is `paused`, each `POST /fee-bill-runs/{billRunId}/resume` commits the next one and answers 202 until the last. The screen sends these calls one after another and shows progress, so no background worker takes part and a closed browser leaves a paused run. Each committed chunk shall post each positive net as a receivable with an income offset and preserve fully waived invoices at zero with no journal. If a call fails, that chunk rolls back, previously committed chunks remain immutable and the run stays `paused`. A chunk whose day, plan, authority, roster or relief differs from the reviewed preview is refused with `preview-stale`. A new preview for the same plan and occurrence then returns the unfinished run in `openRun`, and resuming with that preview replaces every uncommitted chunk without duplicating any issued invoice; if nobody is left to bill, it closes the run.
- FR-009: If a scheduled occurrence or term boundary does not fit the plan's calendar, the eligible selection is empty, or a bulk run targets a future eligibility day (`eligibleOn > today`), then the system shall refuse issuance. A pupil is eligible for a monthly occurrence if they hold active placement in the unit matching the plan's target scope on `eligibleOn` or enrolled during that calendar month on or before `today` (flagged as a late joiner, with no automatic proration); for an admission occurrence, a first-admission pupil active on `eligibleOn` or `today` is eligible. If the scheduled due date precedes `max(issuedOn, postedOn)` (for example, late joiners or delayed billing), the preview and issue shall use `max(issuedOn, postedOn)`, or a later `dueOn` the treasurer chooses, on or before the school year end; the preview shows that date before anything is issued. A chosen date before `max(issuedOn, postedOn)` is refused with `fee-due-too-early`. When a pupil transfers or graduates, the system shall leave existing invoices in the originating unit and exclude the pupil from occurrences for which they lack active placement.

### Counter, corrections and receipts

- FR-010: When a teller records cash or a treasurer verifies cash or a transfer for one pupil, the system shall validate the same-pupil invoice allocations and record the exact amount received, receipt day and scoped custody destination. It shall allocate each payment under invoice locks, post cash or bank against receivables, and issue one numbered receipt in the transaction. A received day earlier than the posting day is retained separately. For a transfer, the treasurer supplies the bank credit reference, a school evidence reference and a statement that the credit was checked. Multi-pupil same-unit collections use FR-024. [Custody and proof](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- FR-011: If an allocation exceeds its unpaid balance, mixes pupils outside a valid FR-024 payment session, uses a wrong custody destination, or reuses the same bank credit without a valid replacement, then the system shall refuse the entire payment or session. If the bank credit cannot be verified, then the system shall record no payment and issue no receipt. An authenticated 0020 confirmation uses the same invoice invariants and canonical bank deduplication key when available.
- FR-012: When a treasurer proposes a reduction of an unpaid balance or reversal of an erroneous payment or contribution, the system shall record the target, amount where applicable, reason code and opaque evidence reference. When a different principal approves the proposal, the system shall revalidate the target under lock. It shall issue a separate credit note for a reduction (debiting `fee_income/unit` for plan invoices or `opening_balance/unit` for `opening_arrear` invoices) or reverse the exact original journal and allocations where present, with a corrective receipt linked to the original. Rejection shall record its decision without posting. For a multi-pupil banked session, `wrong_allocation` or `billing_error` may reverse a single pupil's payment for exact same-amount replacement under the shared bank credit, whereas `wrong_custody` or `duplicate_record` shall require reversing the entire session together (`session-reversal-required`). When an overbilled invoice was already paid and the pupil has another open (or early-issued) invoice, the treasurer may propose reversal under `billing_error` and an `invoice_credit` for the overcharge, obtain independent principal approval of both, and record one replacement payment of the exact original total split across the corrected and next invoice. `invoice_credit` also accepts `pupil_withdrawn` to clear unpaid early-issued future invoices after exit. A reversal is a correction to the records and only proceeds when cash/bank evidence supports the correction. Approving `wrong_allocation` or `billing_error` holds the money on the unit's `fee_unallocated` account, so no cash or bank balance moves, and the correction is listed as `awaiting_replacement` until the exact amount is recorded on the right bills. Anyone who may record payments for every desk may do so; a teller limited to their own cash only for a payment they took. The replacement keeps the day, place and bank credit of the original, and until it exists the bills of the original take no other payment (`fee-payment-held`). Any other reversal of money that already left its pocket is refused with `fee-cash-moved`. Actual money returned is outside 0019.
- FR-013: When a permitted user lists receipts or reads a receipt, the system shall return the requested records with committed number, dates, issuing unit name and letterhead address, school year label, class group name at issue (for pupil receipts), amount in integer rupiah and Indonesian words (_terbilang_), method, safe references, per-line breakdown with remaining balance and status after payment (`paid` or `partial`), and any correction link, as JSON or PDF. It shall use the frozen printable snapshot and label prior copies of reversed receipts as reversed. For amounts above Rp5.000.000 on any individual receipt (and on any multi-pupil session summary whose combined total exceeds Rp5.000.000), the system shall flag review of stamp duty applicability under UU 10/2020 without asserting that duty was paid. [Receipt rules](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- FR-014: If the same money command is retried, then the system shall replay the committed response to its authorised caller and shall not duplicate ledger entries, audit entries or receipt numbers. If the request or target differs for an existing key, then the system shall refuse with `idempotency-key-reused`.

### Statements, reminders and controls

- FR-015: When an authorised staff member lists invoices, payments or aging, the system shall return the scoped records and the server-calculated balance or aging for the requested school day, separating current Cendekia bills (`currentBills`) from approved opening arrears (`openingArrears`) in aging summaries and exports. The export shall reconcile to the same aging calculation and preserve integer rupiah. When the nightly job compares invoices, allocations and financial journals, the system shall report mismatches by opaque IDs and mark the summary unreconciled. Month-end roll-forward summaries use FR-027.
- FR-016: When an authenticated guardian opens the web view (when `finance.guardian_fee_web` is enabled), the system shall show only currently authorised linked pupils in the selected unit, unpaid and paid bills, due dates, generic relief amounts and their own fee receipts (never another sibling's name or amount on a single-pupil receipt). If authority or the link has ended, then the system shall return no affected child data, including through a known receipt URL. No relief reason, household evidence or bank reference is disclosed. [Child data](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- FR-017: When an open invoice first reaches the day after its due date, then the system shall show an overdue reminder to an authorised guardian on view and include it in a deduplicated daily in-app reminder to the scoped treasurer. If dispatch fails, then the system shall retry without reissuing bills or receipts. No reminder is sent for contributions, waived invoices, paid invoices or future-due early-issued invoices.
- FR-018: When a write commits, the system shall audit actor, role, unit, time, source, action and approved non-personal old and new values in the same transaction. When serving a sensitive read, it shall audit it before responding. If required audit or processing authority cannot be established, then it shall deny the operation without a financial side effect. [PDP](https://peraturan.bpk.go.id/Download/224884/UU_Nomor_27_Tahun_2022.pdf)
- FR-019: If finance entitlement is off, then the system shall hide and refuse the flow with `module-not-active`. If it has lapsed or rollout has disabled writes, then the system shall keep authorised historical reads and refuse writes. It shall pause bill reminders for inactive or lapsed subscriptions.
- FR-020: If the required roster/authority snapshot, ledger, numbering or audit write is unavailable, then the system shall roll back the entire command and return a retryable problem. If PDF rendering fails after a receipt was committed, then the system shall return a retryable problem for the read and continue to offer its JSON receipt.

### User experience

- UX-001: The plan and preview show `SPP bulanan`, `Uang pangkal`, `Daftar ulang`, `Biaya kegiatan`, `Tunggakan awal`, `Potongan`, and `Bebas biaya` with amount, grade/intake scope where set, and due date. Relief proposals display the covered month range (`Mulai bulan` sampai `Sampai bulan`) in one approval card. A public unit sees `Catat sumbangan sukarela` and no bill creation or opening-arrear action.
- UX-002: The counter supports one pupil (`Simpan pembayaran`) or several children in the same unit (`Pembayaran beberapa anak`), showing `Tunai` or `Transfer bank`, per-pupil allocations, exact split check against the total received, change due outside the record, and per-pupil `Unduh kuitansi` only after commit. A timeout shows `Belum ada konfirmasi. Coba lagi.` and retains the same key. Every printed/HTML receipt displays unit letterhead, school year, class, `Terbilang`, and per-bill `Lunas` or `Sisa Rp...`.
- UX-003: The guardian view shows `Tagihan`, `Jatuh tempo`, `Belum lunas`, `Lunas` and `Bebas biaya` as text with amount such as `Rp150.000`. The aging screen shows the report date, separates `Tagihan berjalan` from `Tunggakan awal`, and divides unpaid amounts into `Belum jatuh tempo`, `1–30 hari`, `31–60 hari`, `61–90 hari` and `Lebih dari 90 hari`.
- UX-004: Every list, dialog and receipt has keyboard focus in workflow order, labels read by a screen reader, and status changes announced without relying on colour. Provide a structured HTML receipt view alongside the PDF.
- UX-005: Whole-plan bill runs show chunk progress (`Memproses 400 dari 1.000 murid`), skipped counts separately from eligible pupils, and a single `Lanjutkan penerbitan` action if paused. Early issuance shows an explicit notice before commit that paid future months cannot be refunded as cash through Cendekia if the pupil later leaves. The month-end screen (`Ringkasan bulanan`) shows opening receivable, new bills, opening arrears, collections by channel, credits/reversals, closing receivable, unclosed-day warnings and reconciliation status.

### Online collection handoff (0020)

- FR-021: When 0020 requests a collectible-fee snapshot, the system shall enforce the caller's verified unit scope, purpose and pupil relation, return current balances and versions without personal display data, and revalidate eligibility under the posting lock before allocation. A pupil lookup returns at most twelve oldest eligible positive balances (including approved opening arrears). An invoice lookup returns only its own candidate.
- FR-022: When 0020 claims the exact canonical bank credit for a verified settlement, the system shall reserve it in the shared `fee_bank_credit` registry under the settlement owner. It shall refuse conflicting desk, contribution or settlement claims and exclude designated provider settlement accounts from all manual receipt recording and replacement paths.
- FR-023: When 0020 proves the provider completed an independently approved full refund of one online fee payment authorised under `finance.gateway_applied_refunds`, the system shall restore the exact remaining allocations, debit receivables and credit the resolved fee refund payable, and issue one separately numbered correction receipt linked to the original. On replay it shall return the original result. Partial, manual, stale, reversed, unapproved or conflicting requests shall post nothing.

### Multi-pupil sessions, early issuance, opening arrears and month-end summary

- FR-024: When a teller records cash or a treasurer records cash or one verified bank transfer covering 2–6 distinct pupils of the **same unit**, the system shall validate that every invoice belongs to its stated pupil in the scoped unit, that per-pupil allocations sum to each pupil's amount, and that all pupil amounts sum exactly to `totalAmount` (refusing any mismatch with `allocation-invalid`). Under a single atomic transaction, the system shall reserve the verified bank credit once (when channel is `bank_transfer`), post a separate balanced journal and issue a separate numbered receipt for each pupil (never mixing sibling details on another child's receipt), and commit all or none. Cross-unit pupils or invoices shall be refused with `404 not-found`.
- FR-025: When a treasurer requests early issuance for one currently active pupil in the active school year for 1–12 future occurrences of a published `spp` or instalment plan, the system shall validate unit fee authority, plan target scope, child processing authority and occurrence uniqueness, apply any approved relief covering each occurrence, and issue those invoices marked `earlyIssued: true` while preserving each occurrence's scheduled `dueOn` (so no premature overdue status or reminder fires). If the pupil later exits, unpaid early-issued future invoices may be cleared through maker-checker `invoice_credit` (`reason: pupil_withdrawn`); paid early-issued future invoices remain settled on the books and are surfaced on the student statement with `earlyIssued: true` and `scheduledEligibleOn` for off-system school settlement because cash/bank refund disbursement is outside 0019.
- FR-026: When a private unit with valid fee authority onboards mid-year or brings forward unpaid balances from a prior book, a treasurer may preview (`POST /fee-opening-arrears/preview`) and propose (`POST /fee-opening-arrears`, up to 200 rows per batch) opening arrears carrying a `cutoffOn` date (`<= today`), original due date (`<= cutoffOn`), underlying fee kind, positive whole-rupiah balance, unique `(studentId, legacyReference)`, and a signed old-book schedule `evidenceReference`. A distinct principal decides the batch (`POST /fee-opening-arrears/{batchId}/decide`); on approval, under lock, the system revalidates unit authority (refusing public or unauthorised units), student scope and child processing authority, posts Debit `student_fee_receivable/student` and Credit `opening_balance/unit` (source `finance.fee_opening_arrear`), and creates immutable `fee_invoice` records of kind `opening_arrear`. Opening arrears are reported separately from newly billed invoices in aging and month-end summaries.
- FR-027: When an authorised treasurer or principal requests `GET /fee-monthly-summary` (or its 0008 CSV/XLSX export `finance.fee_monthly_summary`) for a scoped calendar month `YYYY-MM`, the system shall return the server-calculated receivable roll-forward (opening receivable, new net bills, approved opening arrears, payment reversals and applied refunds, collections by channel and fee kind, invoice credits, closing receivable), voluntary contributions reported separately, collection ratio, unclosed school days in the month from 0012, and ledger reconciliation status against 0011 `student_fee_receivable`.

## Business Rules

- BR-001: Each plan-generated invoice belongs to one unit, pupil, school year, fee code and occurrence. Occurrence keys are `YYYY-MM` for SPP, `once` for single-lump-sum admission/re-enrolment/activity, and `term_01`–`term_12` for admission/re-enrolment instalment plans. Admission is once per admission to the unit (either one `once` invoice or one instalment set, never mixed) and requires a rostered first admission in that school year. Re-enrolment is for returning pupils only. Multiple active plans for `spp`, `admission` or `reenrolment` in one year must have disjoint `(gradeLevelIds, admissionYearIds)` target scopes so `(unit_id, student_id, school_year_id, fee_code, occurrence)` remains globally unique across plans and replacements. Different activity codes represent different approved events. Opening arrears (`kind = opening_arrear`) have no `feePlanId` and are unique per `(unit_id, student_id, legacy_reference)`.
- BR-002: A school fee plan is never a contribution plan. A public unit's contribution never creates a debt, benefits condition or threshold. A private plan or opening-arrear batch requires a valid fee-kind authorisation with dates and issuer evidence. An unknown unit or regulatory classification fails closed. No user may select the public/private classification from this feature.
- BR-003: The ledger uses integer rupiah. A fixed relief is capped by gross, rates are basis points with the result rounded down and a full waiver equals gross. The state machine never represents a negative unpaid balance. Opening arrears offset `opening_balance/unit` (never `fee_income/unit`), and credit notes against opening arrears debit `opening_balance/unit`. Historical settlement and reductions use additive entries and explicit reversals.
- BR-004: No fee operation draws from student savings, grants PIP or changes enrolment. No homeroom, foundation board or operator role receives counter rights. A maker and checker must be distinct accounts and distinct staff persons across plan publication, relief approval, relief revocation, opening-arrear approval and corrections.
- BR-005: A bank transfer can be recognised once per unit, destination and canonical bank-credit ID across manual single payments, multi-pupil payment sessions, voluntary contributions and 0020 confirmation where the same bank ID is available. For a multi-pupil banked session, the sum of non-reversed payments referencing the bank credit shall never exceed its `verified_amount`, and any single-pupil replacement after a `wrong_allocation` or `billing_error` reversal must match the reversed payment's exact amount and credit. A provider order and bank settlement are separate identifiers. Retries cannot bypass these uniqueness rules.
- BR-006: Slot and age calculations use Asia/Jakarta school dates. Ledger posting follows 0012 and is serialised with the day lock. Receipt numbers are obtained from `finance.receipt` under 0010. Previously committed documents keep their number.
- BR-007: Fee cash, fee bank and voluntary funds have independently attributable custody and reporting. Money is held by the unit. Collected funds, payment sessions and invoices have no cross-unit allocation, including inside one foundation.
- BR-008: A child record, vulnerability reason and external identity are sensitive. No national IDs, proof attachments, child names, payer names, references or reason codes enter outbox payloads or general logs. A pupil receipt never names or totals another sibling. Record receipt details only in protected domain snapshots, support lawful retention and preserve historic evidence with restricted access.

- BR-009: Count fee and contribution pockets independently under 0012. Until the eligible counter has completed their count or recount, suppress every direct or derived disclosure of expected cash, including via filters, invoice deltas, receipts, exports, summaries and replay. Fail closed on affected reads and corrections if isolation cannot be proved. Never replenish from savings or purpose payables (0013).
- BR-010: All authors of an approved version, including editors, are makers. A principal may reject stale proposals without posting. A reversal for reallocation requires documented payer direction and reserves the original funds for exact replacement. Freeze the affected invoices and block day close until replacement, or commit the complete approved correction atomically. Never treat a reversal as returned money or free a bank reference. Preserve session membership through replacement chains.
- BR-011: Lock the annual occurrence family across archival and replacement. For admission and re-enrolment freeze the term schedule at first issue per pupil. Never combine opening items with new charges for the same debt. Check the signed cutoff against already issued occurrences and require an independently reconciled opening total. Compute historical balances from movements posted through the requested date, excluding later reversals. Count gross collections and restored amounts separately once each.

## Quality Requirements

- NFR-001: On the v0.3.0 staging baseline with 1,000 billed pupils and 12 monthly periods, each <= 200-row bill-run chunk transaction and preview shall complete in at most 5 seconds at p95 (with a 1,000-pupil run finishing within 30 seconds at p95), single-pupil counter recording (up to 12 allocations) and multi-pupil session recording (up to 6 pupils / 24 allocations) shall complete in at most 2 seconds at p95, and month-end summary reads in at most 2 seconds at p95, with 10 concurrent desk sessions (draft budget set by this spec).
- NFR-002: A receipt PDF read shall render in under 2 seconds at p95 for a receipt with 12 allocations on the staging baseline. Web critical paths shall meet WCAG 2.2 AA at 360 CSS pixels and at 200% zoom (roadmap cross-cutting track).
- NFR-003: Every money command and every bill-run chunk either commits journal, domain evidence and audit together or commits none. Across 1,000 synthetic replay and interleaving trials (including sibling sessions and chunk resumes), duplicate money or negative outstanding totals shall be zero (draft budget set by this spec).

## Contract

### Operations (`finance`)

All routes use `X-Unit-ID`. The table lists feature errors in addition to convention errors. The common headers are
`Idempotency-Key` on every POST, and `If-Match` on existing resource edits and transitions marked “version”.
POSTs marked “key forever” keep successful keys permanently. State change responses use the resulting version.
All financial writes carry the maker/checker account from context. Pagination applies to every list.

| Operation                    | Method and path                                | Permission                                                                 | Idempotency           | Success                 | Errors (codes)                                                                                                                                                                                 | Covers                 |
| ---------------------------- | ---------------------------------------------- | -------------------------------------------------------------------------- | --------------------- | ----------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------- |
| `listFeePlans`               | GET /fee-plans                                 | `finance.fee_plan.read`                                                    | —                     | 200 FeePlanPage         | —                                                                                                                                                                                              | FR-001                 |
| `createFeePlan`              | POST /fee-plans                                | `finance.fee_plan.create`                                                  | key                   | 201 FeePlan             | `fee-not-authorised`, `fee-schedule-invalid`, `plan-scope-overlap`, `dependency-unavailable`                                                                                                   | FR-001, FR-003         |
| `updateFeePlan`              | PATCH /fee-plans/{feePlanId}                   | `finance.fee_plan.update`                                                  | version               | 200 FeePlan             | `fee-state-conflict`, `fee-not-authorised`, `fee-schedule-invalid`, `plan-scope-overlap`, `dependency-unavailable`                                                                             | FR-001, FR-003         |
| `publishFeePlan`             | POST /fee-plans/{feePlanId}/publish            | `finance.fee_plan.publish` (principal, maker excluded)                     | key + version         | 200 FeePlan             | `same-person-refused`, `fee-state-conflict`, `fee-not-authorised`, `plan-scope-overlap`, `dependency-unavailable`                                                                              | FR-002, FR-003         |
| `archiveFeePlan`             | POST /fee-plans/{feePlanId}/archive            | `finance.fee_plan.archive`                                                 | key + version         | 200 FeePlan             | `fee-state-conflict`, `dependency-unavailable`                                                                                                                                                 | FR-002                 |
| `listFeeReliefs`             | GET /fee-reliefs                               | `finance.fee_relief.read`                                                  | —                     | 200 FeeReliefPage       | `audit-unavailable`                                                                                                                                                                            | FR-005, FR-018         |
| `proposeFeeRelief`           | POST /fee-reliefs                              | `finance.fee_relief.propose`                                               | key                   | 201 FeeRelief           | `fee-state-conflict`, `fee-schedule-invalid`, `fee-not-authorised`, `child-processing-refused`, `dependency-unavailable`                                                                       | FR-003, FR-005         |
| `decideFeeRelief`            | POST /fee-reliefs/{feeReliefId}/decide         | `finance.fee_relief.decide` (principal, maker excluded)                    | key + version         | 200 FeeRelief           | `same-person-refused`, `fee-state-conflict`, `fee-not-authorised`, `child-processing-refused`, `dependency-unavailable`                                                                        | FR-006                 |
| `proposeFeeReliefRevocation` | POST /fee-reliefs/{feeReliefId}/revoke-request | `finance.fee_relief.propose`                                               | key + version         | 200 FeeRelief           | `fee-state-conflict`, `fee-schedule-invalid`, `dependency-unavailable`                                                                                                                         | FR-006                 |
| `decideFeeReliefRevocation`  | POST /fee-reliefs/{feeReliefId}/revoke-decide  | `finance.fee_relief.decide` (principal, revocation maker excluded)         | key + version         | 200 FeeRelief           | `same-person-refused`, `fee-state-conflict`, `dependency-unavailable`                                                                                                                          | FR-006                 |
| `previewFeeBillRun`          | POST /fee-bill-runs/preview                    | `finance.fee_bill_run.preview`                                             | key                   | 200 FeeBillPreview      | `fee-not-authorised`, `fee-state-conflict`, `fee-schedule-invalid`, `fee-due-too-early`, `audit-unavailable`, `dependency-unavailable`                                                         | FR-007, FR-009         |
| `issueFeeBillRun`            | POST /fee-bill-runs                            | `finance.fee_bill_run.issue`                                               | key forever           | 201 or 202 FeeBillRun   | `preview-stale`, `bill-run-active`, `fee-schedule-invalid`, `fee-due-too-early`, `fee-not-authorised`, `child-processing-refused`, `dependency-unavailable`                                    | FR-008, FR-009         |
| `getFeeBillRun`              | GET /fee-bill-runs/{billRunId}                 | `finance.fee_bill_run.read`                                                | —                     | 200 FeeBillRun          | `audit-unavailable`                                                                                                                                                                            | FR-008                 |
| `resumeFeeBillRun`           | POST /fee-bill-runs/{billRunId}/resume         | `finance.fee_bill_run.issue`                                               | key forever + version | 200 or 202 FeeBillRun   | `fee-state-conflict`, `preview-stale`, `bill-run-too-large`, `fee-not-authorised`, `child-processing-refused`, `dependency-unavailable`                                                        | FR-008                 |
| `issueEarlyFeeInvoices`      | POST /fee-invoices/early-issue                 | `finance.fee_bill_run.issue`                                               | key forever           | 201 FeeEarlyIssueResult | `early-issue-not-allowed`, `fee-state-conflict`, `fee-schedule-invalid`, `fee-due-too-early`, `fee-not-authorised`, `child-processing-refused`, `dependency-unavailable`                       | FR-025                 |
| `previewOpeningArrears`      | POST /fee-opening-arrears/preview              | `finance.fee_opening_arrear.propose`                                       | key                   | 200 FeeOpeningPreview   | `fee-not-authorised`, `fee-schedule-invalid`, `audit-unavailable`, `dependency-unavailable`                                                                                                    | FR-026                 |
| `listOpeningArrearBatches`   | GET /fee-opening-arrears                       | `finance.fee_opening_arrear.read`                                          | —                     | 200 FeeOpeningBatchPage | `audit-unavailable`                                                                                                                                                                            | FR-026                 |
| `proposeOpeningArrears`      | POST /fee-opening-arrears                      | `finance.fee_opening_arrear.propose`                                       | key forever           | 201 FeeOpeningBatch     | `preview-stale`, `fee-not-authorised`, `fee-schedule-invalid`, `opening-arrear-duplicate`, `child-processing-refused`, `dependency-unavailable`                                                | FR-026                 |
| `decideOpeningArrears`       | POST /fee-opening-arrears/{batchId}/decide     | `finance.fee_opening_arrear.decide` (principal, maker excluded)            | key forever + version | 200 FeeOpeningBatch     | `same-person-refused`, `fee-state-conflict`, `fee-not-authorised`, `opening-arrear-duplicate`, `child-processing-refused`, `dependency-unavailable`                                            | FR-026                 |
| `listFeeInvoices`            | GET /fee-invoices                              | `finance.fee_invoice.read`                                                 | —                     | 200 FeeInvoicePage      | `audit-unavailable`                                                                                                                                                                            | FR-015                 |
| `getFeeInvoice`              | GET /fee-invoices/{feeInvoiceId}               | `finance.fee_invoice.read`                                                 | —                     | 200 FeeInvoice          | `audit-unavailable`                                                                                                                                                                            | FR-015                 |
| `listFeePayments`            | GET /fee-payments                              | `finance.fee_payment.read` (teller: own receipts)                          | —                     | 200 FeePaymentPage      | `audit-unavailable`                                                                                                                                                                            | FR-013, FR-015         |
| `recordFeePayment`           | POST /fee-payments                             | `finance.fee_payment.record` (teller: own cash only)                       | key forever           | 201 FeePayment          | `fee-not-authorised`, `bank-credit-duplicate`, `bank-credit-unverified`, `fee-payment-held`, `allocation-invalid`, `custody-unavailable`, `child-processing-refused`, `dependency-unavailable` | FR-010, FR-011, FR-014 |
| `recordFeePaymentSession`    | POST /fee-payment-sessions                     | `finance.fee_payment.record` (teller: own cash only)                       | key forever           | 201 FeePaymentSession   | `fee-not-authorised`, `bank-credit-duplicate`, `bank-credit-unverified`, `fee-payment-held`, `allocation-invalid`, `custody-unavailable`, `child-processing-refused`, `dependency-unavailable` | FR-024, FR-011, FR-014 |
| `recordFeeContribution`      | POST /fee-contributions                        | `finance.fee_contribution.record` (teller: own cash only)                  | key forever           | 201 FeeReceipt          | `fee-not-authorised`, `bank-credit-duplicate`, `bank-credit-unverified`, `custody-unavailable`, `dependency-unavailable`                                                                       | FR-004, FR-014         |
| `listFeeCorrections`         | GET /fee-corrections                           | `finance.fee_correction.read`                                              | —                     | 200 FeeCorrectionPage   | `audit-unavailable`                                                                                                                                                                            | FR-012                 |
| `proposeFeeCorrection`       | POST /fee-corrections                          | `finance.fee_correction.propose`                                           | key forever           | 201 FeeCorrection       | `fee-state-conflict`, `allocation-invalid`, `fee-credit-leaves-money`, `session-reversal-required`, `dependency-unavailable`                                                                   | FR-012                 |
| `decideFeeCorrection`        | POST /fee-corrections/{feeCorrectionId}/decide | `finance.fee_correction.decide` (principal, maker excluded)                | key forever + version | 200 FeeCorrection       | `same-person-refused`, `fee-state-conflict`, `fee-cash-moved`, `allocation-invalid`, `session-reversal-required`, `custody-unavailable`, `dependency-unavailable`                              | FR-012, FR-014         |
| `listFeeReceipts`            | GET /fee-receipts                              | `finance.fee_receipt.read` (teller: own receipts)                          | —                     | 200 FeeReceiptPage      | `audit-unavailable`                                                                                                                                                                            | FR-013, FR-015         |
| `getFeeReceipt`              | GET /fee-receipts/{feeReceiptId}               | `finance.fee_receipt.read` (teller: own receipts)                          | —                     | 200 FeeReceipt or PDF   | `audit-unavailable`, `receipt-unavailable`                                                                                                                                                     | FR-013, FR-020         |
| `getFeeAging`                | GET /fee-aging                                 | `finance.fee_aging.read`                                                   | —                     | 200 FeeAging            | `fee-schedule-invalid`, `audit-unavailable`                                                                                                                                                    | FR-015, FR-017         |
| `getFeeMonthlySummary`       | GET /fee-monthly-summary                       | `finance.fee_aging.read`                                                   | —                     | 200 FeeMonthlySummary   | `fee-schedule-invalid`, `audit-unavailable`                                                                                                                                                    | FR-027                 |
| `listGuardianFeeInvoices`    | GET /guardian-fee-invoices                     | `finance.guardian_fee_invoice.read` (guardian: currently authorised child) | —                     | 200 GuardianInvoicePage | `audit-unavailable`                                                                                                                                                                            | FR-016, FR-017         |
| `listGuardianFeeReceipts`    | GET /guardian-fee-receipts                     | `finance.guardian_fee_receipt.read` (guardian: currently authorised child) | —                     | 200 FeeReceiptPage      | `audit-unavailable`                                                                                                                                                                            | FR-016                 |
| `getGuardianFeeReceipt`      | GET /guardian-fee-receipts/{feeReceiptId}      | `finance.guardian_fee_receipt.read` (guardian: currently authorised child) | —                     | 200 FeeReceipt or PDF   | `audit-unavailable`, `receipt-unavailable`                                                                                                                                                     | FR-013, FR-016         |

Every operation uses the `finance` tag. API summaries and descriptions follow.

| Operation                    | Summary                         | Description                                                                       |
| ---------------------------- | ------------------------------- | --------------------------------------------------------------------------------- |
| `listFeePlans`               | Lihat rencana biaya             | List the unit plans with their schedules, target scopes and approval state.       |
| `createFeePlan`              | Buat rencana biaya              | Save a draft against the scoped fee rule.                                         |
| `updateFeePlan`              | Ubah rencana biaya              | Edit the schedule, scope, title or amount of a draft.                             |
| `publishFeePlan`             | Terbitkan rencana biaya         | Approve the current version of a draft.                                           |
| `archiveFeePlan`             | Arsipkan rencana biaya          | Stop new billing from the plan while retaining its history.                       |
| `listFeeReliefs`             | Lihat usulan keringanan         | List scoped relief proposals, ranges, decisions and revocation state.             |
| `proposeFeeRelief`           | Ajukan keringanan biaya         | Record one proposed relief for a pupil across a contiguous occurrence range.      |
| `decideFeeRelief`            | Putuskan keringanan biaya       | Approve or reject a pending relief range in one decision.                         |
| `proposeFeeReliefRevocation` | Ajukan pencabutan keringanan    | Request stopping an approved relief for unbilled occurrences from a stated month. |
| `decideFeeReliefRevocation`  | Putuskan pencabutan keringanan  | Approve or reject a pending relief revocation for unbilled occurrences.           |
| `previewFeeBillRun`          | Periksa calon tagihan           | Preview eligible and skipped pupils across a plan, class groups or selection.     |
| `issueFeeBillRun`            | Terbitkan tagihan               | Issue eligible rows in one logical run executed in <= 200-pupil chunks.           |
| `getFeeBillRun`              | Lihat status penerbitan         | Read chunk progress, counts, totals and status of a bill run.                     |
| `resumeFeeBillRun`           | Lanjutkan penerbitan tagihan    | Safely resume uncommitted chunks of a paused bill run.                            |
| `issueEarlyFeeInvoices`      | Terbitkan tagihan di muka       | Issue 1–12 future occurrences early for one currently active pupil on request.    |
| `previewOpeningArrears`      | Periksa tunggakan awal          | Preview up to 200 opening arrears from a prior school book before proposal.       |
| `listOpeningArrearBatches`   | Lihat daftar tunggakan awal     | List proposed, approved and rejected opening-arrear onboarding batches.           |
| `proposeOpeningArrears`      | Ajukan tunggakan awal           | Submit a reviewed opening-arrear batch with cutoff date and evidence reference.   |
| `decideOpeningArrears`       | Putuskan tunggakan awal         | Approve or reject a pending opening-arrear batch and post approved receivables.   |
| `listFeeInvoices`            | Lihat tagihan murid             | List scoped invoices at current or posted balances, filterable by kind and run.   |
| `getFeeInvoice`              | Lihat rincian tagihan           | Read the latest committed balance and issue details for one invoice.              |
| `listFeePayments`            | Lihat pembayaran tercatat       | List scoped payments and their allocation, session and reversal state.            |
| `recordFeePayment`           | Simpan pembayaran               | Apply a verified single-pupil desk collection and commit its receipt.             |
| `recordFeePaymentSession`    | Simpan pembayaran beberapa anak | Apply one verified same-unit collection split across 2–6 pupils atomically.       |
| `recordFeeContribution`      | Catat sumbangan sukarela        | Record received voluntary money in its own stream.                                |
| `listFeeCorrections`         | Lihat usulan koreksi            | List restricted correction requests and decisions.                                |
| `proposeFeeCorrection`       | Ajukan koreksi                  | Record proposed evidence for a credit or reversal.                                |
| `decideFeeCorrection`        | Putuskan koreksi                | Decide a pending correction and post the approved adjustment.                     |
| `listFeeReceipts`            | Lihat kuitansi tercatat         | List receipts in the caller’s allowed unit and relation.                          |
| `getFeeReceipt`              | Lihat kuitansi                  | Read a numbered staff receipt as JSON or PDF.                                     |
| `getFeeAging`                | Lihat umur tunggakan            | Summarise unpaid balances by aging bucket and origin at the report date.          |
| `getFeeMonthlySummary`       | Lihat ringkasan bulanan         | Summarise monthly receivable roll-forward, collections, credits and lock state.   |
| `listGuardianFeeInvoices`    | Lihat tagihan anak              | List current bills for authorised linked children.                                |
| `listGuardianFeeReceipts`    | Lihat kuitansi anak             | List receipts for authorised linked children.                                     |
| `getGuardianFeeReceipt`      | Buka kuitansi anak              | Read a receipt for one authorised child as JSON or PDF.                           |

Role seeds for 0005 use the operation permission exactly. Treasurer reads staff routes (including `finance.fee_bill_run.read` and `finance.fee_opening_arrear.read`), creates/edits plans, proposes relief/revocations/opening arrears/corrections, previews/issues/resumes bill runs and early invoices, and records payments, sibling sessions and contributions. Principal reads staff routes, publishes/archives plans and decides reliefs, relief revocations, opening-arrear batches and corrections. Teller reads invoices, reads own payments and receipts, and records cash only (single-pupil or same-unit cash session). Guardian uses only guardian routes (gated by `finance.guardian_fee_web`). No console-support, board or homeroom grants. Fee list operations do not create independent list permissions. Bank context is chosen from existing unit custody in 0012, which must allow treasury lookup and explicit fee-use eligibility.

Publish and archive use FeeEmpty. An omitted body is equivalent to an empty object. The body mappings are `createFeePlan → FeePlanCreate`,
`updateFeePlan → FeePlanPatch`, `proposeFeeRelief → FeeReliefCreate`, `proposeFeeReliefRevocation → FeeReliefRevokeCreate`,
`decideFeeRelief` / `decideFeeReliefRevocation` / `decideOpeningArrears` / `decideFeeCorrection` → `FeeDecision`,
`previewFeeBillRun → FeeBillSelection`, `issueFeeBillRun → FeeBillIssue`, `resumeFeeBillRun → FeeBillRunResume`,
`issueEarlyFeeInvoices → FeeEarlyIssueCreate`, `previewOpeningArrears → FeeOpeningPreviewCreate`,
`proposeOpeningArrears → FeeOpeningBatchCreate`, `recordFeePayment → FeePaymentCreate`,
`recordFeePaymentSession → FeePaymentSessionCreate`, `recordFeeContribution → FeeContributionCreate`
and `proposeFeeCorrection → FeeCorrectionCreate`.
All GET requests have no body. Path IDs are FeeID. Both receipt reads accept `application/json` (default) and
`application/pdf` (FeePDF). Responses containing child finance data use `Cache-Control: private, no-store`.

Every list uses the limit and cursor fields in its query component. Date filters and sorting use scoped
school days. Cursor tokens are opaque and bound to unit, caller, normalized filters and a fixed last key. They expire
after 15 minutes. Staff invoice `asOf` defaults to today and cannot be in the future. Aging `asOf` defaults to the last
recorded day (see Reads and reconciliation) and cannot be after it.

| Operation group   | Extra query                                                                                                                                                | Sort keys                           |
| ----------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------- |
| Plans             | `schoolYearId: FeeID`, `status: FeePlanState`                                                                                                              | createdAt descending, id descending |
| Reliefs           | `feePlanId: FeeID`, `studentId: FeeID`, `status: FeeReliefState`                                                                                           | createdAt descending, id descending |
| Opening arrears   | `status: FeeReviewState`                                                                                                                                   | createdAt descending, id descending |
| Staff invoices    | `studentId: FeeID`, `schoolYearId: FeeID`, `billRunId: FeeID`, `kind: FeeInvoiceKind`, `asOf: FeeDate`, `status: FeeInvoiceState`, `owing: any \| overdue` | dueOn descending, id descending     |
| Staff payments    | `feeInvoiceId: FeeID`, `studentId: FeeID`, `sessionId: FeeID`                                                                                              | postedOn descending, id descending  |
| Staff receipts    | `kind: FeeReceiptKind`, `studentId: FeeID`                                                                                                                 | postedOn descending, id descending  |
| Corrections       | `status: FeeReviewState`                                                                                                                                   | createdAt descending, id descending |
| Aging             | `asOf: FeeDate`, `schoolYearId: FeeID`                                                                                                                     | one aggregate, no paging            |
| Monthly summary   | `month: FeeMonth`, `schoolYearId: FeeID`                                                                                                                   | one aggregate, no paging            |
| Guardian invoices | `studentId: FeeID`                                                                                                                                         | dueOn ascending, id ascending       |
| Guardian receipts | `studentId: FeeID`                                                                                                                                         | postedOn descending, id descending  |

Relief lists with `status=proposed` also return an approved relief whose revocation waits for a decision, so one queue holds
all the principal must decide. Lists, corrections and receipts carry `studentDisplay`, and corrections carry `targetLabel`, so
a screen never shows an identifier. A pupil whose data is restricted under 0009 appears without a name.

A student filter outside the request scope returns `404 not-found`. National and programme identifiers never appear in paths or filters. The API requires the documented security headers and exposes all table
statuses through its common problem response.

### Fee cash from the desk to the bank

Fee and contribution cash is counted by someone other than its holder before it enters the safe, and leaves the safe for
the bank against a slip. The two streams never share an account with savings or with each other.

| operationId          | Method and path                             | Permission                                                  | Idempotency   | Success             | Problems                                                                               |
| -------------------- | ------------------------------------------- | ----------------------------------------------------------- | ------------- | ------------------- | -------------------------------------------------------------------------------------- |
| `listFeeCash`        | GET /fee-cash                               | `finance.fee_cash.read` (teller: own cash)                  | —             | 200 FeeCashList     | `custody-unavailable`, `audit-unavailable`                                             |
| `listFeeHandovers`   | GET /fee-handovers                          | `finance.fee_cash.read` (teller: own)                       | —             | 200 FeeHandoverPage | `custody-unavailable`, `audit-unavailable`                                             |
| `submitFeeHandover`  | POST /fee-handovers                         | `finance.fee_handover.submit` (own cash)                    | key           | 201 FeeHandover     | `fee-cash-empty`, `fee-handover-open`, `custody-unavailable`                           |
| `countFeeHandover`   | POST /fee-handovers/{feeHandoverId}/count   | `finance.fee_handover.count` (holder excluded)              | key + version | 200 FeeHandover     | `same-person-refused`, `fee-state-conflict`, `version-conflict`, `custody-unavailable` |
| `resolveFeeHandover` | POST /fee-handovers/{feeHandoverId}/resolve | `finance.fee_handover.resolve` (principal, holder excluded) | key + version | 200 FeeHandover     | `same-person-refused`, `fee-state-conflict`, `version-conflict`, `custody-unavailable` |
| `listFeeDeposits`    | GET /fee-deposits                           | `finance.fee_deposit.read`                                  | —             | 200 FeeDepositPage  | `custody-unavailable`, `audit-unavailable`                                             |
| `recordFeeDeposit`   | POST /fee-deposits                          | `finance.fee_deposit.record` (treasurer)                    | key forever   | 201 FeeDeposit      | `custody-unavailable`, `bank-credit-duplicate`                                         |

- A handover offers all of the holder's cash in one stream. One handover per stream and holder is open or disputed at a time.
- The counter enters what they counted without seeing `expectedAmount`. A match moves the cash to the safe. A difference
  moves nothing. A principal reviewing it sees both amounts. The handover records that disclosure before returning the
  amounts and sets `countExcluded`. The reviewer cannot recount that cash, even after changing roles, a return or a short
  settlement. Another eligible staff member can recount.
- The principal either accepts a short count, which leaves the shortage on the holder, or returns the cash. A surplus can
  only be returned: the desk records the missing payment first and hands over again. Whoever counted a shortage cannot accept
  it.
- `fee_handover`, `fee_handover_count` and `fee_deposit` hold these records under the unit's row security. A slip number is
  accepted once per bank account.

From collection until a match, including a return or shortage, BR-009 covers the holder’s uncounted cash. Each offer
records the last cash posting it includes. A match releases those records, while a later receipt waits for the next count.
For another desk, omit affected invoices, payments, receipts and corrections before filtering and paging. Set
`countPending` on the affected lists so the screen explains any missing records. Unrelated bills, the holder’s own
records and the guardian’s linked records stay readable. Refuse a detail, replay, correction, payment, report or export
that would disclose a protected amount with `fee-count-pending`. A financial report must never present a partial total.
The day close in 0012 counts fee and contribution money in the safe apart from savings.

### Schemas

`FeePlanQuery`, `FeeReliefQuery`, `FeeOpeningBatchQuery`, `FeeInvoiceQuery`, `FeePaymentQuery`, `FeeReceiptQuery`, `FeeCorrectionQuery`,
`FeeAgingQuery`, `FeeMonthlySummaryQuery` and `GuardianFeeQuery` map to the named list, aging and summary operations above. Each property is an individual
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
    FeeMonth: { type: string, maxLength: 7, pattern: "^[0-9]{4}-(0[1-9]|1[0-2])$" }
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
    FeeInvoiceKind:
      { type: string, maxLength: 14, enum: [spp, admission, reenrolment, activity, opening_arrear] }
    FeePlanState: { type: string, maxLength: 9, enum: [draft, published, archived] }
    FeeReviewState: { type: string, maxLength: 8, enum: [proposed, approved, rejected] }
    FeeReliefState:
      {
        type: string,
        maxLength: 17,
        enum: [proposed, approved, rejected, partially_revoked, revoked],
      }
    FeeBillRunState: { type: string, maxLength: 9, enum: [running, completed, paused, failed] }
    FeeInvoiceState: { type: string, maxLength: 7, enum: [open, partial, paid, waived] }
    FeeReliefReason:
      { type: string, maxLength: 11, enum: [sibling, orphan, scholarship, kip_pip, other] }
    FeeReliefRevokeReason:
      {
        type: string,
        maxLength: 20,
        enum: [eligibility_ended, sibling_left, policy_change, administrative_error],
      }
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
    FeeOccurrence:
      {
        type: string,
        maxLength: 7,
        pattern: "^(once|[0-9]{4}-(0[1-9]|1[0-2])|term_(0[1-9]|1[0-2]))$",
      }
    FeeTermCode: { type: string, maxLength: 7, pattern: "^term_(0[1-9]|1[0-2])$" }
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
        status: { $ref: "#/components/schemas/FeeReliefState" }
    FeeOpeningBatchQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/FeeCursor" }
        status: { $ref: "#/components/schemas/FeeReviewState" }
    FeeInvoiceQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/FeeCursor" }
        studentId: { $ref: "#/components/schemas/FeeID" }
        schoolYearId: { $ref: "#/components/schemas/FeeID" }
        billRunId: { $ref: "#/components/schemas/FeeID" }
        kind: { $ref: "#/components/schemas/FeeInvoiceKind" }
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
        sessionId: { $ref: "#/components/schemas/FeeID" }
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
    FeeMonthlySummaryQuery:
      type: object
      additionalProperties: false
      required: [month]
      properties:
        month: { $ref: "#/components/schemas/FeeMonth" }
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
    FeePlanScope:
      type: object
      additionalProperties: false
      properties:
        gradeLevelIds:
          {
            type: array,
            minItems: 1,
            maxItems: 20,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/FeeID" },
          }
        admissionYearIds:
          {
            type: array,
            minItems: 1,
            maxItems: 20,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/FeeID" },
          }
    FeeInstallmentTerm:
      type: object
      additionalProperties: false
      required: [code, amount, eligibilityOn, dueOn]
      properties:
        code: { $ref: "#/components/schemas/FeeTermCode" }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        eligibilityOn: { $ref: "#/components/schemas/FeeDate" }
        dueOn: { $ref: "#/components/schemas/FeeDate" }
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
        installments:
          {
            type: array,
            minItems: 2,
            maxItems: 12,
            items: { $ref: "#/components/schemas/FeeInstallmentTerm" },
          }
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
        targetScope: { $ref: "#/components/schemas/FeePlanScope" }
        schedule: { $ref: "#/components/schemas/FeeSchedule" }
    FeePlanPatch:
      type: object
      additionalProperties: false
      minProperties: 1
      properties:
        title: { $ref: "#/components/schemas/FeeLabel" }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        targetScope: { $ref: "#/components/schemas/FeePlanScope" }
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
        targetScope: { $ref: "#/components/schemas/FeePlanScope" }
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
      required:
        [feePlanId, studentId, fromOccurrence, throughOccurrence, reason, evidenceReference, terms]
      properties:
        feePlanId: { $ref: "#/components/schemas/FeeID" }
        studentId: { $ref: "#/components/schemas/FeeID" }
        fromOccurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        throughOccurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        reason: { $ref: "#/components/schemas/FeeReliefReason" }
        evidenceReference: { $ref: "#/components/schemas/FeeReference" }
        terms: { $ref: "#/components/schemas/FeeReliefTerms" }
    FeeReliefRevokeCreate:
      type: object
      additionalProperties: false
      required: [effectiveFromOccurrence, reason, evidenceReference]
      properties:
        effectiveFromOccurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        reason: { $ref: "#/components/schemas/FeeReliefRevokeReason" }
        evidenceReference: { $ref: "#/components/schemas/FeeReference" }
    FeeRelief:
      type: object
      additionalProperties: false
      required:
        [
          id,
          feePlanId,
          studentId,
          fromOccurrence,
          throughOccurrence,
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
        fromOccurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        throughOccurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        reason: { $ref: "#/components/schemas/FeeReliefReason" }
        evidenceReference: { $ref: "#/components/schemas/FeeReference" }
        terms: { $ref: "#/components/schemas/FeeReliefTerms" }
        status: { $ref: "#/components/schemas/FeeReliefState" }
        version: { $ref: "#/components/schemas/FeeVersion" }
        createdAt: { $ref: "#/components/schemas/FeeInstant" }
        decisionReason: { $ref: "#/components/schemas/FeeReviewReason" }
        revocationStatus: { $ref: "#/components/schemas/FeeReviewState" }
        revokedFromOccurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        revocationReason: { $ref: "#/components/schemas/FeeReliefRevokeReason" }
        revocationEvidenceReference: { $ref: "#/components/schemas/FeeReference" }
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
      required: [feePlanId, occurrence, scopeMode]
      properties:
        feePlanId: { $ref: "#/components/schemas/FeeID" }
        occurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        scopeMode: { type: string, maxLength: 13, enum: [plan_eligible, class_groups, students] }
        classGroupIds:
          {
            type: array,
            minItems: 1,
            maxItems: 100,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/FeeID" },
          }
        studentIds:
          {
            type: array,
            minItems: 1,
            maxItems: 2000,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/FeeID" },
          }
        dueOn: { $ref: "#/components/schemas/FeeDate" }
    FeeBillIssue:
      type: object
      additionalProperties: false
      required: [feePlanId, occurrence, previewId, previewDigest]
      properties:
        feePlanId: { $ref: "#/components/schemas/FeeID" }
        occurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        previewId: { $ref: "#/components/schemas/FeeID" }
        previewDigest: { $ref: "#/components/schemas/FeeDigest" }
    FeeBillRunResume:
      type: object
      additionalProperties: false
      properties:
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
        lateJoiner: { type: boolean }
        grossAmount: { $ref: "#/components/schemas/FeeAmount" }
        reliefAmount: { $ref: "#/components/schemas/FeeAmount" }
        netAmount: { $ref: "#/components/schemas/FeeAmount" }
    FeeBillPreview:
      type: object
      additionalProperties: false
      required:
        [
          previewId,
          previewDigest,
          expiresAt,
          eligibleOn,
          dueOn,
          ready,
          totalEligibleCount,
          alreadyBilledCount,
          notEligibleCount,
          processingRefusedCount,
          totalNetAmount,
          chunkCount,
          rows,
        ]
      properties:
        previewId: { $ref: "#/components/schemas/FeeID" }
        previewDigest: { $ref: "#/components/schemas/FeeDigest" }
        expiresAt: { $ref: "#/components/schemas/FeeInstant" }
        eligibleOn: { $ref: "#/components/schemas/FeeDate" }
        dueOn: { $ref: "#/components/schemas/FeeDate" }
        ready: { type: boolean }
        totalEligibleCount: { $ref: "#/components/schemas/FeeCount" }
        alreadyBilledCount: { $ref: "#/components/schemas/FeeCount" }
        notEligibleCount: { $ref: "#/components/schemas/FeeCount" }
        processingRefusedCount: { $ref: "#/components/schemas/FeeCount" }
        totalNetAmount: { $ref: "#/components/schemas/FeeAmount" }
        chunkCount: { $ref: "#/components/schemas/FeeCount" }
        rows:
          {
            type: array,
            minItems: 0,
            maxItems: 2000,
            items: { $ref: "#/components/schemas/FeeBillPreviewRow" },
          }
        openRun: { $ref: "#/components/schemas/FeeBillRun" }
    FeeBillRun:
      type: object
      additionalProperties: false
      required:
        [
          id,
          feePlanId,
          occurrence,
          status,
          totalChunks,
          completedChunks,
          totalEligibleCount,
          issuedCount,
          skippedCount,
          billedAmount,
          postedOn,
          version,
        ]
      properties:
        id: { $ref: "#/components/schemas/FeeID" }
        feePlanId: { $ref: "#/components/schemas/FeeID" }
        occurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        status: { $ref: "#/components/schemas/FeeBillRunState" }
        totalChunks: { $ref: "#/components/schemas/FeeCount" }
        completedChunks: { $ref: "#/components/schemas/FeeCount" }
        totalEligibleCount: { $ref: "#/components/schemas/FeeCount" }
        issuedCount: { $ref: "#/components/schemas/FeeCount" }
        skippedCount: { $ref: "#/components/schemas/FeeCount" }
        billedAmount: { $ref: "#/components/schemas/FeeAmount" }
        postedOn: { $ref: "#/components/schemas/FeeDate" }
        pauseReason: { type: string, maxLength: 18, enum: [transient_failure, state_changed] }
        invoiceIds:
          {
            type: array,
            minItems: 0,
            maxItems: 2000,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/FeeID" },
          }
        version: { $ref: "#/components/schemas/FeeVersion" }
    FeeEarlyIssueCreate:
      type: object
      additionalProperties: false
      required: [feePlanId, studentId, occurrences, refundPolicyAcknowledged]
      properties:
        feePlanId: { $ref: "#/components/schemas/FeeID" }
        studentId: { $ref: "#/components/schemas/FeeID" }
        occurrences:
          {
            type: array,
            minItems: 1,
            maxItems: 12,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/FeeOccurrence" },
          }
        refundPolicyAcknowledged: { type: boolean }
    FeeEarlyIssueResult:
      type: object
      additionalProperties: false
      required: [feePlanId, studentId, postedOn, billedAmount, invoiceIds]
      properties:
        feePlanId: { $ref: "#/components/schemas/FeeID" }
        studentId: { $ref: "#/components/schemas/FeeID" }
        postedOn: { $ref: "#/components/schemas/FeeDate" }
        billedAmount: { $ref: "#/components/schemas/FeeAmount" }
        invoiceIds:
          {
            type: array,
            minItems: 1,
            maxItems: 12,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/FeeID" },
          }
    FeeOpeningArrearRowInput:
      type: object
      additionalProperties: false
      required:
        [studentId, schoolYearId, underlyingKind, label, legacyReference, originalDueOn, amount]
      properties:
        studentId: { $ref: "#/components/schemas/FeeID" }
        schoolYearId: { $ref: "#/components/schemas/FeeID" }
        underlyingKind: { $ref: "#/components/schemas/FeeKind" }
        label: { $ref: "#/components/schemas/FeeLabel" }
        legacyReference: { $ref: "#/components/schemas/FeeReference" }
        originalDueOn: { $ref: "#/components/schemas/FeeDate" }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
    FeeOpeningPreviewCreate:
      type: object
      additionalProperties: false
      required: [cutoffOn, rows]
      properties:
        cutoffOn: { $ref: "#/components/schemas/FeeDate" }
        rows:
          {
            type: array,
            minItems: 1,
            maxItems: 200,
            items: { $ref: "#/components/schemas/FeeOpeningArrearRowInput" },
          }
    FeeOpeningPreviewRow:
      type: object
      additionalProperties: false
      required: [studentId, legacyReference, rowStatus, amount]
      properties:
        studentId: { $ref: "#/components/schemas/FeeID" }
        legacyReference: { $ref: "#/components/schemas/FeeReference" }
        rowStatus:
          {
            type: string,
            maxLength: 20,
            enum:
              [
                valid,
                not_found,
                duplicate_reference,
                kind_not_authorised,
                processing_refused,
                invalid_date,
              ],
          }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
    FeeOpeningPreview:
      type: object
      additionalProperties: false
      required: [previewId, previewDigest, expiresAt, cutoffOn, ready, totalAmount, rows]
      properties:
        previewId: { $ref: "#/components/schemas/FeeID" }
        previewDigest: { $ref: "#/components/schemas/FeeDigest" }
        expiresAt: { $ref: "#/components/schemas/FeeInstant" }
        cutoffOn: { $ref: "#/components/schemas/FeeDate" }
        ready: { type: boolean }
        totalAmount: { $ref: "#/components/schemas/FeeAmount" }
        rows:
          {
            type: array,
            minItems: 1,
            maxItems: 200,
            items: { $ref: "#/components/schemas/FeeOpeningPreviewRow" },
          }
    FeeOpeningBatchCreate:
      type: object
      additionalProperties: false
      required: [cutoffOn, evidenceReference, previewId, previewDigest, rows]
      properties:
        cutoffOn: { $ref: "#/components/schemas/FeeDate" }
        evidenceReference: { $ref: "#/components/schemas/FeeReference" }
        previewId: { $ref: "#/components/schemas/FeeID" }
        previewDigest: { $ref: "#/components/schemas/FeeDigest" }
        rows:
          {
            type: array,
            minItems: 1,
            maxItems: 200,
            items: { $ref: "#/components/schemas/FeeOpeningArrearRowInput" },
          }
    FeeOpeningBatchRow:
      type: object
      additionalProperties: false
      required: [underlyingKind, label, legacyReference, originalDueOn, amount]
      properties:
        studentDisplay: { type: string, minLength: 1, maxLength: 200 }
        underlyingKind:
          { type: string, maxLength: 12, enum: [spp, admission, reenrolment, activity] }
        label: { type: string, minLength: 1, maxLength: 200 }
        legacyReference: { type: string, minLength: 1, maxLength: 64, pattern: "^[A-Za-z0-9_-]+$" }
        originalDueOn: { $ref: "#/components/schemas/FeeDate" }
        amount: { type: integer, format: int64, minimum: 1, maximum: 100000000 }
    FeeOpeningBatch:
      type: object
      additionalProperties: false
      required:
        [id, cutoffOn, evidenceReference, rows, rowCount, totalAmount, status, version, createdAt]
      properties:
        rows:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/FeeOpeningBatchRow" },
          }
        id: { $ref: "#/components/schemas/FeeID" }
        cutoffOn: { $ref: "#/components/schemas/FeeDate" }
        evidenceReference: { $ref: "#/components/schemas/FeeReference" }
        rowCount: { $ref: "#/components/schemas/FeeCount" }
        totalAmount: { $ref: "#/components/schemas/FeeAmount" }
        status: { $ref: "#/components/schemas/FeeReviewState" }
        decisionReason: { $ref: "#/components/schemas/FeeReviewReason" }
        postedOn: { $ref: "#/components/schemas/FeeDate" }
        version: { $ref: "#/components/schemas/FeeVersion" }
        createdAt: { $ref: "#/components/schemas/FeeInstant" }
    FeeInvoice:
      type: object
      additionalProperties: false
      required:
        [
          id,
          studentId,
          studentDisplay,
          schoolYearId,
          feeCode,
          title,
          kind,
          occurrence,
          eligibleOn,
          issuedOn,
          postedOn,
          dueOn,
          asOf,
          earlyIssued,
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
        openingBatchId: { $ref: "#/components/schemas/FeeID" }
        legacyReference: { $ref: "#/components/schemas/FeeReference" }
        feeCode: { $ref: "#/components/schemas/FeeCode" }
        title: { $ref: "#/components/schemas/FeeLabel" }
        kind: { $ref: "#/components/schemas/FeeInvoiceKind" }
        occurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        eligibleOn: { $ref: "#/components/schemas/FeeDate" }
        scheduledEligibleOn: { $ref: "#/components/schemas/FeeDate" }
        issuedOn: { $ref: "#/components/schemas/FeeDate" }
        postedOn: { $ref: "#/components/schemas/FeeDate" }
        dueOn: { $ref: "#/components/schemas/FeeDate" }
        asOf: { $ref: "#/components/schemas/FeeDate" }
        earlyIssued: { type: boolean }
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
          earlyIssued,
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
        kind: { $ref: "#/components/schemas/FeeInvoiceKind" }
        occurrence: { $ref: "#/components/schemas/FeeOccurrence" }
        issuedOn: { $ref: "#/components/schemas/FeeDate" }
        dueOn: { $ref: "#/components/schemas/FeeDate" }
        asOf: { $ref: "#/components/schemas/FeeDate" }
        earlyIssued: { type: boolean }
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
    FeePaymentSessionPupil:
      type: object
      additionalProperties: false
      required: [studentId, amount, allocations]
      properties:
        studentId: { $ref: "#/components/schemas/FeeID" }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        allocations:
          {
            type: array,
            minItems: 1,
            maxItems: 12,
            items: { $ref: "#/components/schemas/FeeAllocation" },
          }
    FeePaymentSessionCreate:
      type: object
      additionalProperties: false
      required: [totalAmount, channel, receivedOn, pupils]
      properties:
        totalAmount: { $ref: "#/components/schemas/FeePositiveAmount" }
        channel: { $ref: "#/components/schemas/FeeManualChannel" }
        receivedOn: { $ref: "#/components/schemas/FeeDate" }
        bankAccountId: { $ref: "#/components/schemas/FeeID" }
        bankCreditReference: { $ref: "#/components/schemas/FeeReference" }
        evidenceReference: { $ref: "#/components/schemas/FeeReference" }
        bankCreditChecked: { type: boolean }
        pupils:
          {
            type: array,
            minItems: 2,
            maxItems: 6,
            items: { $ref: "#/components/schemas/FeePaymentSessionPupil" },
          }
    FeePaymentSession:
      type: object
      additionalProperties: false
      required: [id, totalAmount, channel, receivedOn, postedOn, stampReviewRequired, payments]
      properties:
        id: { $ref: "#/components/schemas/FeeID" }
        totalAmount: { $ref: "#/components/schemas/FeePositiveAmount" }
        channel: { $ref: "#/components/schemas/FeeManualChannel" }
        receivedOn: { $ref: "#/components/schemas/FeeDate" }
        postedOn: { $ref: "#/components/schemas/FeeDate" }
        stampReviewRequired: { type: boolean }
        payments:
          {
            type: array,
            minItems: 2,
            maxItems: 6,
            items: { $ref: "#/components/schemas/FeePayment" },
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
        sessionId: { $ref: "#/components/schemas/FeeID" }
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
    FeeCorrectionReason:
      {
        type: string,
        maxLength: 17,
        enum:
          [
            authorised_relief,
            billing_error,
            pupil_withdrawn,
            duplicate_record,
            wrong_allocation,
            wrong_custody,
          ],
      }
    FeeCorrectionKind:
      {
        type: string,
        maxLength: 24,
        enum: [invoice_credit, payment_reversal, payment_session_reversal, contribution_reversal],
      }
    FeeCorrectionCreate:
      type: object
      additionalProperties: false
      required: [kind, targetId, reason, evidenceReference]
      properties:
        kind: { $ref: "#/components/schemas/FeeCorrectionKind" }
        targetId: { $ref: "#/components/schemas/FeeID" }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        reason: { $ref: "#/components/schemas/FeeCorrectionReason" }
        evidenceReference: { $ref: "#/components/schemas/FeeReference" }
    FeeCorrection:
      type: object
      additionalProperties: false
      required: [id, kind, targetId, reason, evidenceReference, status, version, createdAt]
      properties:
        id: { $ref: "#/components/schemas/FeeID" }
        kind: { $ref: "#/components/schemas/FeeCorrectionKind" }
        targetId: { $ref: "#/components/schemas/FeeID" }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        reason: { $ref: "#/components/schemas/FeeCorrectionReason" }
        evidenceReference: { $ref: "#/components/schemas/FeeReference" }
        status: { $ref: "#/components/schemas/FeeReviewState" }
        version: { $ref: "#/components/schemas/FeeVersion" }
        createdAt: { $ref: "#/components/schemas/FeeInstant" }
        decisionReason: { $ref: "#/components/schemas/FeeReviewReason" }
        receiptId: { $ref: "#/components/schemas/FeeID" }
        replaceReceiptId: { $ref: "#/components/schemas/FeeID" }
        receiptIds:
          { type: array, minItems: 1, maxItems: 6, items: { $ref: "#/components/schemas/FeeID" } }
    FeeReceiptLine:
      type: object
      additionalProperties: false
      required: [description, amount]
      properties:
        description: { $ref: "#/components/schemas/FeeLabel" }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        invoiceId: { $ref: "#/components/schemas/FeeID" }
        remainingBalanceAfter: { $ref: "#/components/schemas/FeeAmount" }
        statusAfter: { type: string, maxLength: 7, enum: [partial, paid] }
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
          amountInWords,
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
        unitAddress: { $ref: "#/components/schemas/FeeLabel" }
        studentId: { $ref: "#/components/schemas/FeeID" }
        studentDisplay: { $ref: "#/components/schemas/FeeLabel" }
        schoolYearLabel: { $ref: "#/components/schemas/FeeLabel" }
        classGroupName: { $ref: "#/components/schemas/FeeLabel" }
        sessionId: { $ref: "#/components/schemas/FeeID" }
        issuedOn: { $ref: "#/components/schemas/FeeDate" }
        receivedOn: { $ref: "#/components/schemas/FeeDate" }
        postedOn: { $ref: "#/components/schemas/FeeDate" }
        amount: { $ref: "#/components/schemas/FeePositiveAmount" }
        amountInWords: { $ref: "#/components/schemas/FeeLabel" }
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
    FeeAgingOriginSummary:
      type: object
      additionalProperties: false
      required: [invoiceCount, total, buckets]
      properties:
        invoiceCount: { $ref: "#/components/schemas/FeeCount" }
        total: { $ref: "#/components/schemas/FeeAmount" }
        buckets:
          {
            type: array,
            minItems: 5,
            maxItems: 5,
            items: { $ref: "#/components/schemas/FeeAgingBucket" },
          }
    FeeAging:
      type: object
      additionalProperties: false
      required: [asOf, buckets, total, currentBills, openingArrears, reconciliation]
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
        currentBills: { $ref: "#/components/schemas/FeeAgingOriginSummary" }
        openingArrears: { $ref: "#/components/schemas/FeeAgingOriginSummary" }
        reconciliation: { type: string, maxLength: 9, enum: [pending, matched, unmatched] }
        reconciledThrough: { $ref: "#/components/schemas/FeeDate" }
    FeeChannelTotal:
      type: object
      additionalProperties: false
      required: [channel, paymentCount, amount]
      properties:
        channel: { $ref: "#/components/schemas/FeeChannel" }
        paymentCount: { $ref: "#/components/schemas/FeeCount" }
        amount: { $ref: "#/components/schemas/FeeAmount" }
    FeeKindTotal:
      type: object
      additionalProperties: false
      required: [kind, billedAmount, collectedAmount, creditedAmount]
      properties:
        kind: { $ref: "#/components/schemas/FeeInvoiceKind" }
        billedAmount: { $ref: "#/components/schemas/FeeAmount" }
        collectedAmount: { $ref: "#/components/schemas/FeeAmount" }
        creditedAmount: { $ref: "#/components/schemas/FeeAmount" }
    FeeMonthlySummary:
      type: object
      additionalProperties: false
      required:
        [
          month,
          throughOn,
          openingReceivable,
          newBillsNet,
          openingArrearsAdded,
          reversalsAndRefunds,
          collectionsTotal,
          creditsTotal,
          closingReceivable,
          ledgerReceivable,
          reconciliationDifference,
          reconciliation,
          voluntaryContributionsTotal,
          unclosedSchoolDays,
          byChannel,
          byKind,
        ]
      properties:
        month: { $ref: "#/components/schemas/FeeMonth" }
        schoolYearId: { $ref: "#/components/schemas/FeeID" }
        throughOn: { $ref: "#/components/schemas/FeeDate" }
        openingReceivable: { $ref: "#/components/schemas/FeeAmount" }
        newBillsNet: { $ref: "#/components/schemas/FeeAmount" }
        openingArrearsAdded: { $ref: "#/components/schemas/FeeAmount" }
        reversalsAndRefunds: { $ref: "#/components/schemas/FeeAmount" }
        collectionsTotal: { $ref: "#/components/schemas/FeeAmount" }
        creditsTotal: { $ref: "#/components/schemas/FeeAmount" }
        closingReceivable: { $ref: "#/components/schemas/FeeAmount" }
        ledgerReceivable: { $ref: "#/components/schemas/FeeAmount" }
        reconciliationDifference:
          { type: integer, format: int64, minimum: -9007199254740991, maximum: 9007199254740991 }
        reconciliation: { type: string, maxLength: 9, enum: [pending, matched, unmatched] }
        voluntaryContributionsTotal: { $ref: "#/components/schemas/FeeAmount" }
        unclosedSchoolDays:
          {
            type: array,
            minItems: 0,
            maxItems: 31,
            items: { $ref: "#/components/schemas/FeeDate" },
          }
        byChannel:
          {
            type: array,
            minItems: 3,
            maxItems: 3,
            items: { $ref: "#/components/schemas/FeeChannelTotal" },
          }
        byKind:
          {
            type: array,
            minItems: 5,
            maxItems: 5,
            items: { $ref: "#/components/schemas/FeeKindTotal" },
          }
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
    FeeOpeningBatchPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/FeeOpeningBatch" },
          }
        nextCursor: { $ref: "#/components/schemas/FeeCursor" }
    FeeInvoicePage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        countPending: { type: boolean }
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
        countPending: { type: boolean }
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
        countPending: { type: boolean }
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
        countPending: { type: boolean }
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

`FeeSchedule` uses `eligibilityDay` and `dueDay` for SPP, date fields `eligibilityOn` and `dueOn` for single one-off plans (`admission`, `reenrolment`, `activity`), or `installments` (2–12 terms `term_01`–`term_12` with strictly increasing `dueOn` whose `amount` sums exactly to `plan.amount`) for `admission` and `reenrolment` instalment plans. Those three schedule shapes are mutually exclusive. Month day values are 1–28. A non-instalment one-off occurrence always uses `once`. An activity has a unique fee code per approved event. For `FeeReliefCreate`, `fromOccurrence <= throughOccurrence`, both must belong to the plan's valid occurrence sequence (1–12 occurrences), and for `once` plans both equal `once`. Only a matching relief mode may carry `amount` or `basisPoints`. In `waiver` mode both are absent. For `FeeDecision`, `approve` requires `evidence_confirmed`. `reject` requires another reason. For `FeeBillSelection`, `classGroupIds` is required only when `scopeMode == class_groups` and `studentIds` only when `scopeMode == students`; `dueOn` is accepted only when overriding a scheduled due date that precedes `max(issuedOn, postedOn)`. For `FeeEarlyIssueCreate`, `refundPolicyAcknowledged` must be `true`. For `FeePaymentSessionCreate`, all `pupils[*].studentId` must be distinct, total allocations across all pupils may not exceed 24, each pupil's allocations must sum to that pupil's `amount`, and all pupil amounts must sum to `totalAmount`. For corrections, the target is the invoice, payment, payment session or contribution ID according to kind. Only `invoice_credit` carries an `amount`. A correction reason must match its target: `authorised_relief`, `billing_error` or `pupil_withdrawn` for `invoice_credit`; `duplicate_record`, `wrong_allocation`, `wrong_custody` or `billing_error` for `payment_reversal`; `duplicate_record` or `wrong_custody` for `payment_session_reversal` and `contribution_reversal`. For cash, all bank fields, `evidenceReference` and `replacesPaymentId` are absent. Transfer requires the bank destination, credit and evidence fields and `bankCreditChecked: true`. Only a treasurer may submit it. A replacement ID is optional on single-pupil `recordFeePayment` and valid only under the replacement rule. `sessionId` on `FeeReceipt` is omitted from guardian responses (`getGuardianFeeReceipt` / `listGuardianFeeReceipts`). A payment, session, contribution or credit caps each receipt/session at Rp100.000.000. Totals and aggregate sums are checked against `FeeAmount` before commit.

### Errors

| Code                        | Status | Title (shown to users)                                                                           | When                                                                                                                                                               |
| --------------------------- | ------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `fee-not-authorised`        | 422    | Unit ini belum diizinkan memungut biaya tersebut                                                 | Public/unknown classification, no current fee authorisation, disallowed fee kind, or no authority to receive voluntary funds (including opening arrears).          |
| `fee-schedule-invalid`      | 422    | Periksa tahun ajaran, periode, dan tanggal                                                       | Calendar, schedule, instalment sum, relief range, issue, eligibility, cutoff or report date rule fails.                                                            |
| `plan-scope-overlap`        | 409    | Sudah ada biaya sejenis untuk tingkat ini                                                        | Two draft/published plans for the same year and fee code overlap in `(gradeLevelIds, admissionYearIds)`.                                                           |
| `fee-state-conflict`        | 409    | Data sudah berubah. Muat ulang halaman                                                           | Current plan, bill run, opening batch, correction or relief state rules prevent the change, including an existing bill, overlapping relief or billed revocation.   |
| `bill-run-active`           | 409    | Penerbitan tagihan untuk periode ini sedang berjalan                                             | Another bill run for the same plan and occurrence is currently `running` or `paused`.                                                                              |
| `early-issue-not-allowed`   | 422    | Tagihan di muka tidak dapat diterbitkan untuk murid ini                                          | Student is not currently active, does not match plan scope, plan is not eligible for early issuance, occurrence is not future, or policy acknowledgement is false. |
| `opening-arrear-duplicate`  | 409    | Referensi tunggakan awal sudah tercatat                                                          | Duplicate `(studentId, legacyReference)` inside a batch or against an already approved opening arrear.                                                             |
| `same-person-refused`       | 422    | Persetujuan harus dilakukan petugas lain                                                         | Maker and checker share an account or staff person.                                                                                                                |
| `preview-stale`             | 409    | Data tagihan berubah. Periksa ulang sebelum terbitkan                                            | Expired preview, changed digest, concurrent issue or metadata/roster/relief change.                                                                                |
| `allocation-invalid`        | 422    | Periksa jumlah pembayaran dan sisa tagihan                                                       | Same-pupil, session split sum, uniqueness, cap or outstanding validation fails, including an excess credit.                                                        |
| `session-reversal-required` | 409    | Pembayaran beberapa anak harus dibatalkan satu sesi                                              | `wrong_custody` or `duplicate_record` reversal targeted one payment inside a multi-pupil banked session instead of `payment_session_reversal`.                     |
| `bank-credit-duplicate`     | 409    | Transfer ini sudah tercatat                                                                      | The canonical bank-credit identity was reserved.                                                                                                                   |
| `bank-credit-unverified`    | 422    | Pastikan dana sudah masuk ke rekening sekolah                                                    | Required verification evidence or bank identity is missing or invalid.                                                                                             |
| `custody-unavailable`       | 409    | Kas atau rekening tujuan tidak tersedia                                                          | Wrong, locked or disabled pocket, or the reversal would make its balance negative.                                                                                 |
| `fee-credit-leaves-money`   | 409    | Sisa tagihan murid tidak cukup untuk pembayaran yang dikoreksi. Catat ulang pembayaran itu dulu  | The payment or credit would leave too little due to record all the pupil’s pending billing-error replacements in full.                                             |
| `child-processing-refused`  | 422    | Dasar pencatatan data murid belum terverifikasi                                                  | A scoped staff write has no current processing authority for the intended action. Guardian access denial maps to `not-found` or `no-membership` under conventions. |
| `audit-unavailable`         | 503    | Pencatatan akses belum tersedia. Coba lagi                                                       | Required read audit did not commit.                                                                                                                                |
| `dependency-unavailable`    | 503    | Perubahan belum tersimpan. Coba lagi                                                             | Scoped external dependency or transactional work fails. Same key may be retried.                                                                                   |
| `fee-cash-empty`            | 422    | Belum ada uang tunai untuk disetor                                                               | The caller holds no cash in the stream.                                                                                                                            |
| `fee-due-too-early`         | 422    | Jatuh tempo terlalu awal. Buku hari itu sudah ditutup                                            | The due date falls before the day the bill is posted, for example because the day's cash is already closed.                                                        |
| `fee-handover-open`         | 409    | Setoran sebelumnya belum selesai dihitung                                                        | The caller already has an open or disputed handover in the stream.                                                                                                 |
| `receipt-unavailable`       | 503    | Kuitansi PDF belum tersedia. Coba lagi                                                           | Render fails after record commit. JSON remains available.                                                                                                          |
| `flow-read-only`            | 403    | Tagihan hanya dapat dilihat saat ini                                                             | Rollout writes are paused while entitlement remains active.                                                                                                        |
| `bill-run-too-large`        | 409    | Jumlah tagihan dalam satu penerbitan melebihi 2.000. Pilih lebih sedikit kelas lalu periksa lagi | Already issued invoices and newly eligible pupils together exceed the 2,000 invoices allowed in one run. The run stays paused.                                     |
| `fee-payment-held`          | 409    | Pembayaran yang dikoreksi pada tagihan ini belum dicatat ulang. Selesaikan dari menu Koreksi     | The money of a corrected payment on this bill is still held for its replacement.                                                                                   |
| `fee-cash-moved`            | 409    | Uang tunainya sudah disetor. Pembatalan hanya bisa selama uang masih di petugas penerima         | The reversal would take money from a pocket that no longer holds it.                                                                                               |
| `fee-count-pending`         | 409    | Sebagian catatan baru bisa dilihat setelah uang tunai selesai dihitung                           | Another desk’s cash is awaiting a count.                                                                                                                           |

Add `flow-read-only`, `dependency-unavailable` and `audit-unavailable` to applicable table errors through common
responses. A request which supplies an invoice, plan, bank account, correction, batch or pupil from a different unit gets
`404 not-found`, even if another unit in the same foundation owns it. A caller without the scoped membership
receives `403 no-membership` before any record lookup.

### Events

| Event                               | Published when                                                   | Payload                   | Consumers                               |
| ----------------------------------- | ---------------------------------------------------------------- | ------------------------- | --------------------------------------- |
| `finance.fee_invoice_issued`        | An invoice (plan, early issue, opening arrear or waived) commits | FeeInvoiceIssuedV1        | No required subscriber in this release. |
| `finance.fee_payment_recorded`      | Confirmed payment (single or per-pupil inside a session) commits | FeePaymentRecordedV1      | 0020 can use for payment status.        |
| `finance.fee_contribution_recorded` | Actual voluntary contribution commits                            | FeeContributionRecordedV1 | No required subscriber in this release. |
| `finance.fee_correction_applied`    | Approved credit or reversal commits                              | FeeCorrectionAppliedV1    | 0020 can use for reconciliation review. |

```yaml
components:
  schemas:
    FeeEventID: { type: string, format: uuid, maxLength: 36 }
    FeeEventDate: { type: string, format: date, maxLength: 10 }
    FeeEventAmount: { type: integer, format: int64, minimum: 0, maximum: 100000000 }
    FeeInvoiceIssuedV1:
      type: object
      required: [unit_id, invoice_id, school_year_id, posted_on, amount, origin]
      properties:
        unit_id: { $ref: "#/components/schemas/FeeEventID" }
        invoice_id: { $ref: "#/components/schemas/FeeEventID" }
        school_year_id: { $ref: "#/components/schemas/FeeEventID" }
        posted_on: { $ref: "#/components/schemas/FeeEventDate" }
        amount: { $ref: "#/components/schemas/FeeEventAmount" }
        origin: { type: string, maxLength: 14, enum: [plan, early_issue, opening_arrear] }
    FeePaymentRecordedV1:
      type: object
      required: [unit_id, payment_id, receipt_id, posted_on, amount, origin]
      properties:
        unit_id: { $ref: "#/components/schemas/FeeEventID" }
        payment_id: { $ref: "#/components/schemas/FeeEventID" }
        receipt_id: { $ref: "#/components/schemas/FeeEventID" }
        session_id: { $ref: "#/components/schemas/FeeEventID" }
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
            maxLength: 24,
            enum:
              [invoice_credit, payment_reversal, payment_session_reversal, contribution_reversal],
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
Use the existing canonical `admission` invoice rules with a `once` occurrence or the plan's published instalment terms (`term_01`–`term_12`) per code and server-calculated integer rupiah. Return only the issued invoice references. Positive net invoices use the existing receivable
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
| 0008 `kernel/export`  | Registered `export.Source` for `finance.fee_aging` and `finance.fee_monthly_summary` through the existing export registry                                                                                                                                                                                                      | CSV/XLSX aging and month-end roll-forward exports with the same filters and permission as the read.                                    |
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
  `FeeRosterSnapshot(ctx context.Context, tx pgx.Tx, yearID SchoolYearID, on value.Date, ids []people.StudentID) ([]FeePlacement, error)` (plus scoped whole-plan / class-group candidate listing up to 2,000 IDs ordered by `StudentID` so bill-run previews resolve cohorts server-side).
  `FeeYearInfo` has `ID SchoolYearID`, `StartsOn, EndsOn value.Date`, `Semesters [2]SemesterInfo`,
  `Revision int32`, `Status string` (`planned`, `active`, `closed`). Each `FeePlacement` carries
  `StudentID people.StudentID`, `Active bool`, `GradeLevelID roster.GradeLevelID`, `ClassGroupName string`,
  `EnrolledOn value.Date`, `AdmissionKind string` (`first_admission`, `returning`, `unknown`),
  `AdmissionYearID SchoolYearID`, `Revision int64`. An absent scoped student is `roster.ErrNotFound`. Check
  placement/status on the eligibility day and during the billing month (to detect late joiners without automatic
  proration) and rule out an effective exit on or before `eligibleOn`. Protect the snapshot
  from concurrent placement and status changes until the write commits. Up to 200 pupils per transaction chunk, ordered by ID.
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
  invariants. Reuse existing `opening_balance/unit` (already declared in 0011 with `allow_negative = true`) as the
  counterpart for approved opening arrears and credit notes against opening arrears so prior-book arrears never
  inflate current-period `fee_income/unit`. 0011 declares the `fee_clearing/unit` debit-normal account for 0020
  settlement. Register sources `finance.fee_invoice`, `finance.fee_opening_arrear`, `finance.fee_payment`,
  `finance.fee_credit`, `finance.fee_contribution`, `finance.fee_refund`; use `ledger.reversal` for reversals. All
  new kinds disallow negative normal balances. Income accounts here are operational contra/offset accounts for
  accruals and later export, subject to the finance treatment sign-off.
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

| Table                      | Columns, checks and indexes                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Application grants                                                                               |
| -------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| `fee_plan`                 | `id uuid PK, school_year_id uuid, fee_code text, kind text, title text, amount bigint, grade_level_ids uuid[] NULL, admission_year_ids uuid[] NULL, opens_on date, closes_on date, eligibility_day smallint NULL, due_day smallint NULL, eligibility_on date NULL, due_on date NULL, installment_schedule jsonb NULL, status text, maker_subject uuid, maker_staff uuid, author_subject uuid, author_staff uuid, checker_subject uuid NULL, checker_staff uuid NULL, authority_revision integer NULL, authority_record_id uuid NULL, published_on date NULL, archived_on date NULL, created_at, updated_at, version`. Enforce mutually exclusive `FeeSchedule` shapes (monthly, single one-off, or instalment terms summing to `amount`) and disjoint `(grade_level_ids, admission_year_ids)` scopes across active (`draft`/`published`) plans of the same `(unit_id, school_year_id, fee_code)` under a unit-level plan advisory/table lock. List index `(school_year_id,status,created_at DESC,id DESC)`.                                              | SELECT, INSERT, UPDATE limited to allowed lifecycle fields.                                      |
| `fee_relief`               | `id uuid PK, fee_plan_id uuid, school_year_id uuid, fee_code text, student_id uuid, from_occurrence text, through_occurrence text, reason text, evidence_reference text, mode text, amount bigint NULL, basis_points smallint NULL, status text, maker_subject uuid, maker_staff uuid, checker_subject uuid NULL, checker_staff uuid NULL, decision_reason text NULL, revocation_status text NULL, revoked_from_occurrence text NULL, revocation_reason text NULL, revocation_evidence_reference text NULL, revocation_maker_subject uuid NULL, revocation_maker_staff uuid NULL, revocation_checker_subject uuid NULL, revocation_checker_staff uuid NULL, revocation_decision_reason text NULL, created_at, decided_at NULL, revoked_at NULL, version`. Enforce terms, range ordering and distinct maker/checker on both initial decision and revocation. List index `(fee_plan_id,student_id,status,created_at DESC,id DESC)`.                                                                                                                        | SELECT, INSERT, UPDATE decision and revocation fields only.                                      |
| `fee_relief_occurrence`    | `id uuid PK, relief_id uuid, student_id uuid, school_year_id uuid, fee_code text, occurrence text, status text` (`active` or `revoked`). Composite FK `(unit_id, relief_id)` to `fee_relief`. Partial unique `(student_id,school_year_id,fee_code,occurrence)` where `status = 'active'`. Populated on relief approval; unbilled tail rows marked `revoked` on approved revocation.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | SELECT, INSERT, UPDATE `status` to `revoked` only.                                               |
| `fee_preview`              | `id uuid PK, kind text` (`bill_run` or `opening_arrear`), `fee_plan_id uuid NULL, occurrence text NULL, subject uuid, input_digest bytea, snapshot_digest bytea, eligible_on date NULL, due_on date NULL, cutoff_on date NULL, ready boolean, eligible_count integer, chunk_plan jsonb NULL, expires_at, consumed_at NULL`. Both digests are 32 bytes. Index on expiry and on `(subject,id)`. Preview results use a subject-bound short-lived non-money idempotency snapshot. Remove expired rows and snapshots in a nonce purge job.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | SELECT, INSERT, UPDATE `consumed_at` only, DELETE via scheduler scope for expired previews only. |
| `fee_bill_run`             | `id uuid PK, fee_plan_id uuid, school_year_id uuid, occurrence text, preview_id uuid, roster_digest bytea, status text, total_chunks integer, completed_chunks integer, total_eligible_count integer, issued_count integer, skipped_count integer, pause_reason text NULL, issue_subject uuid, issued_on date, posted_on date, billed_amount bigint, created_at, updated_at, version`. Unique `preview_id` (no FK to expiring preview storage). Partial unique `(fee_plan_id, occurrence)` where `status IN ('running', 'paused')`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | SELECT, INSERT, UPDATE progress/status fields only.                                              |
| `fee_bill_run_chunk`       | `id uuid PK, run_id uuid, chunk_index integer, student_ids uuid[], status text` (`pending`, `completed`, `failed`, `stale`), `issued_count integer, billed_amount bigint, error_code text NULL, committed_at timestamptz NULL`. Composite FK `(unit_id, run_id)` to `fee_bill_run`. Check `cardinality(student_ids) BETWEEN 1 AND 200`. Unique `(run_id, chunk_index)`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | SELECT, INSERT, UPDATE status/result fields only.                                                |
| `fee_opening_arrear_batch` | `id uuid PK, cutoff_on date, evidence_reference text, preview_id uuid, row_count integer, total_amount bigint, status text, maker_subject uuid, maker_staff uuid, checker_subject uuid NULL, checker_staff uuid NULL, decision_reason text NULL, authority_record_id uuid NULL, authority_revision integer NULL, posted_on date NULL, created_at, decided_at NULL, version`. Enforce distinct maker/checker. List index `(status, created_at DESC, id DESC)`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | SELECT, INSERT, UPDATE decision fields only.                                                     |
| `fee_opening_arrear_line`  | `id uuid PK, batch_id uuid, student_id uuid, school_year_id uuid, underlying_kind text, label text, legacy_reference text, original_due_on date, amount bigint, invoice_id uuid NULL`. Composite FK `(unit_id, batch_id)`. Check `amount > 0`. Unique `(batch_id, student_id, legacy_reference)`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | SELECT, INSERT, UPDATE `invoice_id` on approval only.                                            |
| `fee_invoice`              | `id uuid PK, run_id uuid NULL, opening_batch_id uuid NULL, student_id uuid, school_year_id uuid, fee_plan_id uuid NULL, fee_code text, kind text, title text, occurrence text, legacy_reference text NULL, early_issued boolean NOT NULL DEFAULT false, eligible_on date, scheduled_eligible_on date NULL, issued_on date, posted_on date, due_on date, authority_record_id uuid, authority_revision integer, relief_id uuid NULL, gross_amount bigint, relief_amount bigint, journal_id uuid NULL, created_at`. Check exact origin: `opening_arrear` has `opening_batch_id` + `legacy_reference` and null `fee_plan_id`; plan invoices have `fee_plan_id` and null `opening_batch_id`. Partial unique `(student_id,school_year_id,fee_code,occurrence)` where `kind <> 'opening_arrear'`, and partial unique `(student_id,legacy_reference)` where `kind = 'opening_arrear'`. Check `0 <= relief_amount <= gross_amount` and journal required exactly for positive net. Index `(school_year_id,due_on,id)`, `(student_id,due_on,id)` and `(run_id,id)`. | SELECT, INSERT.                                                                                  |
| `fee_invoice_balance`      | `invoice_id uuid PK, paid_amount bigint, credit_amount bigint, balance bigint, version, changed_at`. Balance non-negative. Rebuildable from invoice journal facts and correction/payment allocations. Index `(balance,invoice_id)` for outstanding checks. Lock this row before any allocation or credit.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | SELECT, INSERT, UPDATE.                                                                          |
| `fee_payment_session`      | `id uuid PK, channel text, total_amount bigint, received_on date, posted_on date, recorded_by_subject uuid, recorded_by_staff uuid, custody_account_id uuid, bank_credit_id uuid NULL, evidence_id uuid NULL, pupil_count smallint, stamp_review_required boolean, created_at`. Check `pupil_count BETWEEN 2 AND 6` and `total_amount > 0`. Append-only.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | SELECT, INSERT.                                                                                  |
| `fee_payment`              | `id uuid PK, session_id uuid NULL, student_id uuid, channel text, origin text, amount bigint, received_on date, posted_on date, recorded_by_subject uuid, recorded_by_staff uuid NULL, custody_account_id uuid, bank_credit_id uuid NULL, order_id uuid NULL, replaces_payment_id uuid NULL, evidence_id uuid NULL, journal_id uuid, created_at`. Optional composite FK `(unit_id, session_id)` to `fee_payment_session`. Unique `order_id` when present and unique `replaces_payment_id` when present. Index `(student_id,posted_on DESC,id DESC)`, `(session_id,id)` and `(recorded_by_staff,posted_on DESC,id DESC)`. On bank transfers the evidence and credit are both required.                                                                                                                                                                                                                                                                                                                                                                    | SELECT, INSERT.                                                                                  |
| `fee_payment_allocation`   | `payment_id uuid, invoice_id uuid, amount bigint`, PK `(unit_id,payment_id,invoice_id)`, `amount > 0`. Index `(invoice_id,payment_id)`. Sum equals the payment amount in the posting transaction.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | SELECT, INSERT.                                                                                  |
| `fee_contribution`         | `id uuid PK, channel text, amount bigint, received_on date, posted_on date, recorder_subject uuid, recorder_staff uuid, custody_account_id uuid, bank_credit_id uuid NULL, evidence_id uuid NULL, authority_record_id uuid, authority_revision integer, journal_id uuid, created_at`. No student, invoice, expectation or due fields. Index `(posted_on DESC,id DESC)`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | SELECT, INSERT.                                                                                  |
| `fee_bank_credit`          | `id uuid PK, bank_account_id uuid, credit_digest bytea, digest_version smallint, verified_amount bigint, verified_on date, evidence_reference text, verifier_subject uuid, verifier_staff uuid NULL, created_at, claim_owner text, settlement_id uuid NULL, settlement_evidence_id uuid NULL`. Check that settlement and evidence IDs are present exactly for `gateway_settlement`; other claims are `desk_payment` or `contribution`. Unique `(bank_account_id,credit_digest)`. For a multi-pupil banked session, the sum of non-reversed payments referencing this credit never exceeds `verified_amount`. Only a matching manual replacement may reference the original desk claim; they never change it. Retain all deduplication keys for old digest versions during key rotation.                                                                                                                                                                                                                                                                  | SELECT, INSERT.                                                                                  |
| `fee_correction`           | `id uuid PK, kind text, invoice_id uuid NULL, payment_id uuid NULL, payment_session_id uuid NULL, contribution_id uuid NULL, requested_amount bigint NULL, applied_amount bigint NULL, evidence_reference text, reason text, decision_reason text NULL, status text, maker_subject uuid, maker_staff uuid, checker_subject uuid NULL, checker_staff uuid NULL, target_version integer NULL, journal_id uuid NULL, posted_on date NULL, created_at, decided_at NULL, version`. Exactly one target per kind (`invoice_credit`, `payment_reversal`, `payment_session_reversal`, `contribution_reversal`). Unique partial approved reversal per payment, session or contribution and unique pending correction per target. Index `(status,created_at DESC,id DESC)`.                                                                                                                                                                                                                                                                                         | SELECT, INSERT, UPDATE decision fields only.                                                     |
| `fee_applied_refund`       | `id uuid PK` from 0020 refund ID, `payment_id uuid UNIQUE`, `amount bigint, confirmation_on date, posted_on date, maker_staff_id uuid, checker_staff_id uuid, journal_id uuid, created_at`. Record immutable refund-derived allocation restores from the original payment items. Already reversed or refunded sources are excluded under the shared payment lock.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | SELECT, INSERT.                                                                                  |
| `fee_receipt`              | `id uuid PK, number text, kind text, student_id uuid NULL, payment_id uuid NULL, contribution_id uuid NULL, correction_id uuid NULL, applied_refund_id uuid NULL, original_receipt_id uuid NULL, posted_on date, issued_on date, amount bigint, snapshot jsonb, created_at`. Unique number and one receipt per non-null target (a `payment_session_reversal` links one correction receipt per reversed pupil payment). Snapshot stores immutable issue fields: unit name and letterhead address, school year label, class group name at issue, Indonesian `amountInWords` (_terbilang_), per-line `remainingBalanceAfter` and `statusAfter`. A reversal label is derived from an approved correction receipt, never a mutation of the old snapshot. Index `(student_id,posted_on DESC,id DESC)`.                                                                                                                                                                                                                                                         | SELECT, INSERT.                                                                                  |
| `fee_reconciliation`       | `id uuid PK, through_on date, started_at, finished_at, result text, invoice_total bigint, ledger_total bigint, mismatch_count integer, issue_ids uuid[]`. Limit issue IDs to first 200, keep full count. Index `(through_on DESC,finished_at DESC,id DESC)`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | SELECT, INSERT for finance worker, scoped SELECT for permitted aging reads.                      |
| `fee_reminder`             | `id uuid PK, school_day date, recipient_staff_id uuid, invoice_count integer, created_at`. Unique `(school_day,recipient_staff_id)`. Insert and enqueue together.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | SELECT, INSERT under scheduler scope.                                                            |
| `idempotency` and `outbox` | Finance's existing scoped stores. Bind HTTP dedupe to effective action, target and subject. Store the digest and immutable response references, never raw transfer evidence. Event IDs and durable money keys never expire.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Existing finance grants.                                                                         |

Manual evidence references are short non-identifying keys in the school's restricted evidence register, which may be on paper. The school reviews evidence before entering a key. Do not accept claimant uploads of a family card, KIP card, certificate, bank screenshot or government export. Keep receipt display data and event-free, keyed credit digests in protected finance
storage. Purpose-restrict receipts and archival access. Implement a written retention and exit export schedule before
first real data. Preserve financial books and tax proof for the applicable legal period and location, including the
ten-year KUP rule where it applies. Archived proof is distinct from a generated PDF response. [Archival and tax
requirements](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

Migration creates tables, adds the ledger kinds alongside the existing kinds, seeds permissions and preserves the
existing receipt sequence and all savings balances. No retroactive invoices run automatically; schools onboarding
mid-year or carrying prior-book arrears use the explicit reviewed opening-arrear workflow (FR-026), approved by
the principal with an evidence reference to the signed old-book closing schedule and offset to `opening_balance/unit`.
Empty accounts are provisioned in transactions using the ledger uniqueness contract.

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
are the calendar months from the plan's opening to its closing date, whatever the semester dates. `spp`, `admission` and `reenrolment`
are the canonical billing codes for those kinds; multiple active plans for the same year and canonical code are
permitted only when their `(gradeLevelIds, admissionYearIds)` target scopes are mutually disjoint (checked on
create, update and publish). Activity codes are distinct approved event codes. Admission and re-enrolment plans
may use either a single `once` schedule or 2–12 instalment terms (`term_01`–`term_12`) with strictly increasing
`dueOn` dates inside the plan window whose positive whole-rupiah amounts sum exactly to `plan.amount`; a pupil
cannot be billed both `once` and `term_*` for the same admission or re-enrolment code. Require the opening and
closing dates to lie inside the year. For SPP, weekday and holiday dates are still calendar dates. Require
`eligibilityDay <= dueDay`; in the first and the last month the two derived dates move inside the plan's date
window. For one-off fees use the saved dates within the plan window. A due day at or before expiry of the
year is required. Earlier and later records have independent creation and posting dates. Billing uses today
as the issue date.

For bulk runs (`previewFeeBillRun` / `issueFeeBillRun`), require `eligibleOn <= today`. A pupil is eligible for
a monthly occurrence if they match the plan's target scope and hold active placement on `eligibleOn` OR enrolled
during that calendar month on or before `today` (flagged `lateJoiner: true`, with no automatic proration); for an
admission occurrence, a first-admission pupil matching the target scope and active on `eligibleOn` or `today` is
eligible. If the scheduled `dueOn` precedes `max(issuedOn, postedOn)` (late joiner or delayed run), the preview
and issue use an explicit `dueOn` on or after `max(issuedOn, postedOn)` and on or before the school year end. A
transfer out effective after the eligibility day does not rewrite the period's record. No automatic proration or
same-foundation debt transfer occurs.

On preview, resolve the target cohort (`plan_eligible`, `class_groups` or explicit `studentIds`, up to 2,000
pupils), read a consistent authority, plan, school year, placement, child-processing result and active relief
snapshot, partition eligible pupils into deterministic `<= 200`-pupil chunks sorted by `studentId`, and report
`already_billed`, `not_eligible` and `processing_refused` rows separately so skipped rows do not block issuing
eligible pupils (`ready: true` whenever `totalEligibleCount > 0`). Digest the sorted eligible ID set, chunk
partition, plan and org versions, year, occurrence, eligibility/due dates, the current posting date and each
version and derived amount. Bind to subject, operation and unit. On issue, reuse an authenticated idempotent
result if it has already committed. Otherwise create one logical `fee_bill_run` and its `fee_bill_run_chunk`
rows (refusing a concurrent active run for the same plan and occurrence with `bill-run-active`), lock and commit
each `<= 200`-pupil chunk in its own atomic transaction (synchronously when `totalChunks == 1`, or via the worker
returning `202` with `GET /fee-bill-runs/{billRunId}` progress when `totalChunks > 1`). Each chunk revalidates
authority, roster, relief and uniqueness under lock before committing. If a chunk fails transiently
(`dependency-unavailable`) or encounters changed state (`preview-stale`), already-committed chunks remain
immutable and the run transitions to `paused` with `pauseReason`; `POST /fee-bill-runs/{billRunId}/resume`
executes only uncommitted chunks (requiring a fresh remaining-delta preview when `pauseReason == state_changed`).
Count committed invoices toward the limit of 2,000 when replacing pending chunks. Reject a larger selection
before changing the run. Count skipped pupils from the fresh selection, excluding only those already billed by this run.
Authority classification and grant must cover today and the posting day for a new compulsory charge or collection.

For single-pupil early issuance (`POST /fee-invoices/early-issue`), the treasurer specifies one published `spp`
or instalment plan in the active school year, one pupil currently active today matching the plan's target scope,
1–12 future occurrences (`scheduledEligibleOn > today`), and `refundPolicyAcknowledged: true`. The system applies
any approved relief covering each occurrence, posts positive nets under the normal receivable journal, sets
`earlyIssued: true`, `eligibleOn = today`, `scheduledEligibleOn = occurrence scheduled date`, and retains each
occurrence's scheduled `dueOn` so no premature overdue status or reminder fires. If the pupil later exits,
unpaid early-issued future invoices may be cleared through maker-checker `invoice_credit` (`reason: pupil_withdrawn`).
Paid early-issued future invoices are never falsely reversed as erroneous payments; they remain visible on the
pupil statement with `earlyIssued: true` and `scheduledEligibleOn` so the school can settle any off-system refund
according to its own policy until a dedicated refund-disbursement workflow exists.

For mid-year onboarding opening arrears (`FR-026`), the treasurer previews up to 200 rows with `cutoffOn <= today`,
`originalDueOn <= cutoffOn`, `underlyingKind`, `legacyReference`, positive integer rupiah and student scope, then
proposes a batch citing the signed old-book schedule `evidenceReference`. A distinct principal approves or rejects
the batch under lock, revalidating private unit fee authority for every `underlyingKind`, student scope,
`(studentId, legacyReference)` uniqueness and child processing authority. Approval posts Debit
`student_fee_receivable/student` and Credit `opening_balance/unit` (source `finance.fee_opening_arrear`) and
creates immutable `fee_invoice` rows with `kind = opening_arrear`, `dueOn = originalDueOn` (preserving true
overdue age) and `postedOn = open posting day`.

Relief applies to every occurrence in `[fromOccurrence, throughOccurrence]` (1–12 occurrences) for the approved
pupil, year and fee code, materialised in `fee_relief_occurrence` on approval. A pending proposal from an archived
plan cannot be approved. An approved relief range follows its logical occurrences through a plan replacement; the
publishing principal reviews affected relief counts and recomputed charges before approving the replacement plan.
Revoking an approved relief requires a treasurer revocation request (`effectiveFromOccurrence`, reason, evidence)
and a distinct principal's approval; under lock, if `effectiveFromOccurrence` or any later occurrence in the range
is already invoiced, approval is refused (`fee-state-conflict`), otherwise the unbilled tail rows in
`fee_relief_occurrence` transition to `revoked` (freeing those months for full billing or a new relief) while
already-invoiced months keep their original `relief_id` unchanged. Compute `min(gross, fixed)` or
`gross × bps DIV 10000`; waiver covers all. Original cost minus initial relief is the receivable basis. The credit
balance and payment balance are independent additive histories.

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
successful response keyed by unit, subject and key. Bind method, operation, target, version and canonical request digest to that key. Any mismatch conflicts. On replay, recheck the
read relation before returning protected data. Replay skips stale version and date checks. No response or key is
committed on rollback. For a POST transition a supplied version matches the committed version before the change.
For PATCH, a missing version is `precondition-required`; concurrent edits return `version-conflict`.

A payment must have a positive amount equal to the exact sum of unique allocations. Compare under invoice locks
with current balances, including committed future-posted transactions. A staff cash entry records counted cash at the desk, with change handled physically. It is received today. Transfers may be received earlier, but are posted
on the open school posting day. Canonical bank credit IDs derive from authoritative bank references per account,
not from payer text, slip filenames, transfer amount alone or front-end formatting. Require the treasurer to compare the bank credit amount, date, destination and reference with the receiving account’s transaction record before confirmation. The confirmation is an authenticated attestation. 0019 does not query the bank. Normalise according to that bank's identifier convention and store a keyed digest with scope.
If a bank cannot supply an authoritative identifier or an agency cannot verify it, keep the item outside fee
posting until resolved.

| Transaction                      | Debit                                  | Credit                  | Reference                                                                        |
| -------------------------------- | -------------------------------------- | ----------------------- | -------------------------------------------------------------------------------- |
| Issue invoice with positive net  | Pupil fee receivable                   | Unit fee income         | Invoice ID, net amount                                                           |
| Approved opening arrear          | Pupil fee receivable                   | Unit opening balance    | Batch ID and invoice ID, approved opening balance (`finance.fee_opening_arrear`) |
| Staff cash or transfer           | Fee cash or fee bank                   | Pupil fee receivable    | Payment ID (single or per-pupil inside session), sum of allocations              |
| Online confirmation              | 0020 fee clearing or approved fee bank | Pupil fee receivable    | Payment ID with collection order ID                                              |
| Approved invoice credit (plan)   | Unit fee income                        | Pupil fee receivable    | Correction ID, reduction within unpaid balance                                   |
| Approved credit (opening arrear) | Unit opening balance                   | Pupil fee receivable    | Correction ID, reduction within unpaid opening-arrear balance                    |
| Actual voluntary contribution    | Contribution cash or contribution bank | Contribution income     | Contribution ID                                                                  |
| Applied online refund            | Pupil fee receivable                   | Unit fee refund payable | Verified 0020 refund ID; exact original allocations, no second clearing movement |
| Reversal                         | Original credits                       | Original debits         | Original journal and approved correction, opposite postings                      |

For a multi-pupil same-unit payment session (`recordFeePaymentSession`, 2–6 distinct pupils, up to 24 allocations
total), all pupil invoice balance locks are acquired in ascending invoice ID order inside one transaction, one
`fee_bank_credit` record is reserved for `totalAmount` when channel is `bank_transfer`, and one balanced journal,
`fee_payment` and numbered `fee_receipt` are committed per pupil atomically (all or nothing). Each pupil's receipt
contains only that pupil's lines, remaining balances, class/year and Indonesian _terbilang_ — never another sibling's
name or amount. The session response flags `stampReviewRequired: true` if `totalAmount > 5,000,000` or any
individual receipt exceeds `5,000,000`.

Under the same locks, reverse a payment only when the evidence supports correction and the custody side can cover
the inverse. Reversal reopens the unpaid balance, restores each allocation exactly, and issues a corrective
receipt. Online receipt reversals require 0020's reconciliation route and stay outside the counter interface.
For a multi-pupil banked session, reversing for `wrong_custody` or `duplicate_record` requires
`payment_session_reversal` targeting the `sessionId` so all non-reversed payments of that session reverse together
under one approval (a single-payment reversal for those reasons is refused with `session-reversal-required`).
For `wrong_allocation` or `billing_error` on either a single payment or one pupil inside a session, reversing that
payment leaves siblings untouched; the treasurer may replace it via `recordFeePayment` citing `replacesPaymentId`
and the same verified bank credit, exact reversed payment amount and received date (preserving the invariant that
active non-reversed payments on a `bank_credit_id` never exceed `verified_amount`). When an overbilled invoice was
already paid and the pupil has another open or early-issued invoice, the treasurer reverses the payment under
`billing_error`, obtains an approved `invoice_credit` for the overcharge, and records the exact replacement payment
allocated across the corrected invoice and the next open invoice (for cash, only when the original custody pocket covers the inverse
after any independently authorised same-stream movements under 0012). Each payment or credit must leave enough due per pupil
to replace every outstanding billing-error receipt in full. A replacement releases only its own receipt.
Where no other open or future invoice exists, returning overpaid money
to a parent is a cash/bank refund outside 0019. Allow one replacement per predecessor; a distinct
payment without that pointer conflicts. In-place receipt renumbering, manual bank-balance edits and deletion are
forbidden. A credit reduction never exceeds the outstanding amount. Approved relief can clear a whole unpaid
invoice but cannot create a refund or a credit held on behalf of the payer.

### Reads and reconciliation

Explicit staff `asOf` and all aging exports use posted dates up to and including that day. An invoice that has not
posted by `asOf` is omitted. The live staff and guardian invoice views use all committed movements and show
the difference between received, issued and posting dates where relevant. Their `asOf` is today and their overdue
calculation uses today's date. The last recorded day is today, or the latest posting day when that is later: once a day
is closed, new bills and payments carry the next school day. `getFeeAging` defaults to the posted history as of the last
recorded day and names it. Days late never count past today, so a bill is not late before its day. The uncounted-cash
refusal covers every posting day a report reads, including a later one. Its fixed bucket order is
current, 1–30, 31–60, 61–90, over 90 days. Due day itself is current. Credit, refund and reversal histories are evaluated
as of the report date, not using today's balance. `getFeeAging` always returns combined `buckets`/`total` plus
separate `currentBills` and `openingArrears` summaries so prior-book arrears never obscure current-year collection
performance. All school days use Asia/Jakarta. Receipt issue day and sequence use the ledger posting day. The receipt
retains the independently verified received day, unit letterhead address, school year label, class group name at
issue, deterministic Indonesian `amountInWords` (_terbilang_), per-line `remainingBalanceAfter` and `statusAfter`
(`paid`/`partial`), and timestamp of entry. Receipts expose the pupil display only to permitted roles and use
immutable issue fields. A receipt for a general contribution carries no pupil or payer name. Audit targets are
scoped IDs and avoid payee information.

For the registered `finance.fee_aging` export source, schema filters are `asOf` and `schoolYearId` with the same
types as `getFeeAging`. Require `finance.fee_aging.read` and audit the export under 0008. Emit integer-rupiah
bucket rows separated by origin (`current_bills`, `opening_arrears` and `total`) even when empty, with report day
and bucket label. Fail closed if permissions change before the job reads. The export contains no pupil names.

`getFeeMonthlySummary` (`GET /fee-monthly-summary?month=YYYY-MM&schoolYearId=...`) and its registered 0008 export
source `finance.fee_monthly_summary` evaluate posted history from the start of `month` through `throughOn` (the
lesser of month-end and the last recorded day) and compute the exact receivable roll-forward:
`closingReceivable = openingReceivable + newBillsNet + openingArrearsAdded + reversalsAndRefunds - collectionsTotal - creditsTotal`.
It compares `closingReceivable` directly against the 0011 `student_fee_receivable` ledger sum as of `throughOn`
(`reconciliationDifference = closingReceivable - ledgerReceivable`), reports `byChannel` (`cash`, `bank_transfer`,
`online`), `byKind` (`spp`, `admission`, `reenrolment`, `activity`, `opening_arrear`), separate
`voluntaryContributionsTotal`, and lists any `unclosedSchoolDays` in the month from 0012 so the treasurer sees
whether daily cash closes are complete before signing off month-end. The existing export request, polling and
result expiry belong to 0008.

Each night in Asia/Jakarta, run a repeatable-read scoped check through the last complete day. Compare posted
invoice net, credits, allocation originals, reversals and confirmed applied refunds with the receivable journals, and verify that every
confirmed collection has a unique receipt whose total matches the journal. Compare custody by stream against the
applicable count and verified bank proof when present. Persist reconciled-through and mismatch state. A matching result covers only its own through-day, so a report for a later day stays `pending` and names the last matched day in `reconciledThrough`. A mismatch stands for every later day until a later check matches. The job reads amounts, dates and links on the reconcile login, never names, notes or receipt snapshots. Reconciliation is unit-wide even when the report has a year filter. The reminder job claims a unique recipient/day summary and
does not repeat it if the claim committed. The claim and the `finance.fees_overdue` event commit in one transaction; notify (0015) delivers it in-app only, to treasurers holding `finance.fee_aging.read`. The event carries a count, never a pupil or an amount. Include invoices that became overdue since the last completed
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
| Public unit smuggles compulsory levies via opening-arrear import          | Opening arrears recheck private unit fee authority per `underlyingKind`, require signed old-book evidence and distinct principal approval. AC-030.       |
| Sibling transfer leaks another child's receipt or splits across units     | Same-unit enforcement, one isolated receipt per pupil without sibling details, exact split sum and atomic rollback on any failure. AC-028.               |
| Chunked bill run duplicates bills on resume or overlaps a concurrent run  | Active-run partial unique index, per-chunk `<= 200`-row transaction, occurrence uniqueness and remaining-delta resume. AC-031.                           |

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

### AC-028: C6 money and limits: multi-pupil same-unit payment session and isolation

Covers: FR-011, FR-012, FR-013, FR-016, FR-024, BR-005, BR-007, BR-008, UX-002

Given two siblings in the same private unit with open bills of Rp150.000 and Rp200.000 and one verified bank transfer of Rp350.000, When the treasurer submits a payment session splitting Rp150.000 and Rp200.000, Then one `fee_bank_credit` is reserved, two balanced journals and two separate numbered receipts commit atomically (each receipt showing only its own pupil, _terbilang_ and remaining balance), and a guardian linked to only one child sees no sibling data. When `totalAmount` mismatches the sum, one pupil belongs to another unit in the same foundation, or one allocation exceeds its unpaid balance, Then the entire session fails with zero receipts or bank claims committed. When the treasurer reverses the whole banked session for `wrong_custody`, Then `payment_session_reversal` reverses both payments together while a single-payment `wrong_custody` attempt is refused with `session-reversal-required`.

### AC-029: C1 happy path and C5 conflict: range relief approval and unbilled revocation

Covers: FR-005, FR-006, BR-003, BR-004, UX-001

Given a published 12-month SPP plan (`2026-07` through `2027-06`), When a treasurer proposes a 25% scholarship relief across `2026-07` through `2027-06` and a distinct principal approves it once, Then all 12 occurrences are covered in `fee_relief_occurrence` without 12 separate approvals. After `2026-07` through `2026-12` are billed, When the treasurer proposes revocation from `2027-01` and a distinct principal approves it, Then `2027-01` through `2027-06` become `revoked` (billed at full price or eligible for new relief) while `2026-07` through `2026-12` invoices remain unchanged. When revocation targets `2026-12` (already billed) or a second relief overlaps an active month, Then the request is refused with `fee-state-conflict`.

### AC-030: C2 validation and C6 money: opening arrears onboarding and public-unit refusal

Covers: FR-003, FR-012, FR-015, FR-026, BR-001, BR-002, BR-003, BR-004, UX-001, UX-003

Given a private unit onboarding in January 2027 with valid SPP fee authority and a signed old-book arrears schedule (`cutoffOn = 2026-12-31`), When the treasurer previews and proposes 50 opening arrears and a distinct principal approves the batch, Then 50 `opening_arrear` invoices commit with Debit `student_fee_receivable` and Credit `opening_balance/unit` (zero change to `fee_income/unit`), aging reports them under `openingArrears` separately from `currentBills` using `originalDueOn`, and an approved `invoice_credit` against an opening arrear debits `opening_balance/unit`. When a public unit or unauthorised private unit previews or proposes opening arrears, or a batch repeats `(studentId, legacyReference)`, Then it is refused with `fee-not-authorised` or `opening-arrear-duplicate` and posts nothing.

### AC-031: C5 concurrency and C12 load: chunked whole-plan bill run with safe resume

Covers: FR-007, FR-008, FR-009, BR-001, NFR-001, NFR-003, UX-005

Given 1,000 active pupils (including 10 already billed and 5 ineligible), When the treasurer previews `scopeMode: plan_eligible` and issues the run, Then skipped rows do not block issuance, one logical `fee_bill_run` executes `<= 200`-pupil atomic chunks and reports progress through completion with 985 invoices and zero duplicates. When a transient error interrupts chunk 3, Then chunks 1–2 remain committed, the run pauses, a second concurrent run for the same plan and month is refused with `bill-run-active`, and `resumeFeeBillRun` commits chunks 3–5 cleanly with exact final totals.

### AC-032: C6 money and C2 validation: single-pupil early issuance and pupil exit

Covers: FR-012, FR-017, FR-025, BR-003, UX-005

Given an active pupil in July with an approved 12-month SPP relief and `refundPolicyAcknowledged: true`, When the treasurer early-issues `2026-08` through `2026-12`, Then five invoices commit with `earlyIssued: true`, relief applied, scheduled future `dueOn` dates preserved, zero overdue days and zero overdue reminders. After the pupil pays `2026-08` and `2026-09` and withdraws effective September 30, When the treasurer proposes `invoice_credit` (`reason: pupil_withdrawn`) on unpaid `2026-10` through `2026-12` and a distinct principal approves, Then unpaid future bills drop to zero, while paid `2026-08` and `2026-09` remain settled and marked `earlyIssued: true` on the pupil statement without any cash refund journal. When `refundPolicyAcknowledged` is false or the pupil is inactive, Then early issuance is refused with `early-issue-not-allowed`.

### AC-033: C1 happy path and C2 validation: grade/intake-year tiers, admission instalments and late joiners

Covers: FR-001, FR-007, FR-009, BR-001, UX-001

Given a private unit with disjoint SPP plans for Grade 7 (Rp400.000) and Grade 8 (Rp350.000), an overlapping draft for Grade 7 + 2026 intake, a 3-term admission instalment plan (`term_01`–`term_03` summing to Rp6.000.000), and a pupil enrolling mid-month on 15 August after the 10 August scheduled due date, Then the overlapping plan is refused with `plan-scope-overlap`, Grade 7 and Grade 8 pupils are billed their matching tier with no duplicate `spp` occurrence, the 3 admission terms age independently against each term's `dueOn`, and the 15 August late joiner appears as `lateJoiner: true` in August preview and can be issued with an explicit `dueOn >= today`.

### AC-034: C6 money and C11 reports: post-payment billing-error reallocation, enriched receipt and month-end summary

Covers: FR-012, FR-013, FR-027, BR-003, BR-005, UX-002, UX-005

Given an August SPP invoice mistakenly billed at Rp400.000 (should be Rp300.000) and already paid via verified bank transfer, plus an open September SPP invoice of Rp300.000, When the principal approves `payment_reversal` (`billing_error`) and `invoice_credit` (Rp100.000) and the treasurer posts one replacement payment of Rp400.000 split Rp300.000 to August and Rp100.000 to September using the original bank credit, Then August is `paid` (remaining Rp0), September is `partial` (remaining Rp200.000), the receipt snapshot includes unit address, school year, class, Indonesian _terbilang_, and per-line `remainingBalanceAfter` + `statusAfter`. When the treasurer reads `getFeeMonthlySummary` and exports `finance.fee_monthly_summary` for that month, Then `openingReceivable + newBillsNet + openingArrearsAdded + reversalsAndRefunds - collectionsTotal - creditsTotal == closingReceivable == ledgerReceivable` (`reconciliationDifference == 0`), voluntary contributions are shown separately, and any unlocked posting days in 0012 are listed.

## Stories

| Story    | Title                                                                                | Delivers                                                               | Depends on                                           | Size |
| -------- | ------------------------------------------------------------------------------------ | ---------------------------------------------------------------------- | ---------------------------------------------------- | ---- |
| ST-26.0  | Contract: finance operations with 501 responses                                      | Contract, AC-002, AC-011, AC-019 request and problem coverage          | —                                                    | M    |
| ST-26.1  | Backend: authority, feature grants and scoped schema                                 | AC-002, AC-019, AC-023                                                 | ST-26.0, 0004–0006 additions                         | M    |
| ST-26.2  | Backend: plan tiers, instalment schedules, range relief and revocation               | AC-001, AC-004, AC-005, AC-006, AC-007, AC-029, AC-033                 | ST-26.1, 0007 and 0009 additions                     | M    |
| ST-26.3  | Backend: chunked whole-plan bill runs, resume, late joiners and early issuance       | AC-001, AC-004, AC-006, AC-007, AC-008, AC-021, AC-031, AC-032, AC-033 | ST-26.2, 0011 and 0012 additions                     | L    |
| ST-26.4  | Backend: single and multi-pupil desk collections with enriched numbered receipts     | AC-009, AC-010, AC-011, AC-012, AC-020, AC-021, AC-022, AC-028, AC-034 | ST-26.3, 0012 addition                               | M    |
| ST-26.5  | Backend: voluntary records, opening arrears onboarding and protected custody         | AC-002, AC-003, AC-012, AC-019, AC-021, AC-030                         | ST-26.4, 0011 opening_balance reuse                  | M    |
| ST-26.6  | Backend: approval, credit, reversal, session reversal and replacement                | AC-014, AC-015, AC-020, AC-021, AC-028, AC-030, AC-032, AC-034         | ST-26.5                                              | M    |
| ST-26.7  | Backend: provider-neutral confirmed collection port                                  | AC-012, AC-013                                                         | ST-26.4, 0020 contract agreement                     | S    |
| ST-26.8  | Backend: aging with origin split, month-end summary, reconciliation and reminders    | AC-016, AC-017, AC-030, AC-034                                         | ST-26.4, ST-26.6, 0008 and 0015 additions            | M    |
| ST-26.9  | Backend: authorised child projection and receipt list (flag-gated)                   | AC-018, AC-019, AC-020, AC-023, AC-028                                 | ST-26.4, 0005 and 0009 additions                     | S    |
| ST-26.10 | Web: plan tiers, instalments, range relief, chunked runs, early issue and arrears    | AC-001, AC-002, AC-005, AC-006, AC-007, AC-024, AC-029–AC-033          | ST-26.0                                              | L    |
| ST-26.11 | Web: single/sibling desk counter, contribution, enriched receipts and corrections    | AC-003, AC-009–AC-011, AC-014, AC-015, AC-022, AC-024, AC-028, AC-034  | ST-26.0                                              | M    |
| ST-26.12 | Web: aging split, month-end roll-forward, guardian view and receipt accessibility    | AC-016, AC-017, AC-018, AC-023, AC-024, AC-030, AC-034                 | ST-26.0                                              | M    |
| ST-26.14 | Backend: scoped 0020 fee projection, shared credit registry and gated applied refund | AC-025, AC-026, AC-027                                                 | ST-26.6, ST-26.7, 0020 claim and refund coordination | M    |
| ST-26.13 | Staging: counter reconciliation, month-end roll-forward and rollout exercise         | AC-012, AC-019, AC-021, AC-023, AC-024, AC-028–AC-034                  | ST-26.8 through ST-26.12                             | S    |

## Rollout

No real-unit write is authorised by the flag alone. Until Fariz decides questions 1 and 2, refuse fee-kind and relief authority with `422 fee-not-authorised` and unapproved custody or opening books with `409 custody-unavailable`. Until question 3 is decided, refuse guardian access with 403 before looking up a child. Test only with synthetic approvals. Missing processing evidence never grants access. An inactive entitlement takes precedence.

Use `finance.fees` to enable writes per eligible unit, and keep guardian web access behind a separate sub-flag
`finance.guardian_fee_web` (default off for real units until Fariz approves BLOCKING question 3 and 0025 guardian
onboarding is live). Install additive schemas, permissions and ledger kind changes without modifying prior records.
Ship the contract while writes are off. Prove the voluntary-only case and one private school and private madrasah
with synthetic authority rules and term data. Before enabling any real unit, record verified authority, go-live
cutoff date, opening-arrears closing schedule reference (if onboarding mid-year), data/controller decisions,
guardian access readiness, staff custody streams and the transition for external proof. Prove an actual month-end
roll-forward reconciliation after the first counter close. Rehearse blocked bank evidence, number rollback, sibling
session reversal and one erroneous receipt reversal. Turn writes off to halt processing, keep authorised invoice
and receipt reads, pause jobs and route verified incoming credits to the existing school review process. Never roll
back accounting by deleting financial records.

Enable `finance.gateway_applied_refunds` only after verified 0020 funding, refund scope and receipt tests. Pause
new approvals without erasing posted or pending verified refund evidence.

## Open Questions

- [BLOCKING] Which authority signs off the first school's fee kinds, dates and waivers after checking unit type, funding, local rules and the 2025 constitutional ruling? No compulsory billing goes live for that unit before evidence is approved.
  - _Recommendation (for Fariz's decision; `finance.fees` stays off for real units until answered):_ Designate the foundation board (_pengurus yayasan_) and principal acting on a signed _SK Penetapan Biaya Pendidikan_ (verified against local Dinas Pendidikan / Kemenag Kanwil rules and BOSP/BOS Madrasah terms) as the unit's fee-authority issuer recorded in 0004 `org` by Cendekia onboarding only after checking the signed decree and `private` ownership. Under MK 3/PUU-XXII/2024 (27 May 2025, pp. 7–8), self-funded or distinctive-curriculum private units may charge fees only alongside financing relief schemes (_skema kemudahan pembiayaan_), so require every activating private basic-education unit (SD/MI/SMP/MTs) to attest its relief policy. Keep all public units permanently barred from compulsory fees.
- [BLOCKING] Who approves the v0.3.0 fee custody split, operational receivable offset and opening old-book reconciliation under the school's accounting procedures? No money goes live until the chart and counter-close proof are confirmed.
  - _Recommendation (for Fariz's decision; `finance.fees` stays off for real units until answered):_ Approve the 0011 account split (`fee_*`, `contribution_*`, and existing `opening_balance/unit` for opening arrears and opening-arrear credit notes so prior-book arrears never distort current-year `fee_income/unit`), with the foundation treasurer/accounting lead signing off each unit's opening-arrears closing schedule and 0012 stream-segregated daily close lines (allowing one physical safe with segregated stream envelopes for small units) before activation.
- [BLOCKING] What verified guardian onboarding and child-specific processing authority are available for v0.3.0 web access before the mobile app in 0025? Keep the guardian web route disabled for real data until approved. Staff desk proof remains available.
  - _Recommendation (for Fariz's decision; `finance.guardian_fee_web` stays off for real units until answered):_ Build and test the guardian web endpoints on synthetic verified bindings, but keep `finance.guardian_fee_web` disabled for all real units throughout v0.3.0 until 0025 delivers verified guardian onboarding and 0009's child-specific consent binding under UU 27/2022 PDP art. 25 in v0.4.0. Serve parents in v0.3.0 via staff-issued printed/PDF _kuitansi_ at the desk.
- [NON-BLOCKING] 0020 confirmed-payment handoff. Default assumed: reconcile credits that 0019 rejects separately, agree on bank identity, and keep the 0020 path off until tested.
- [NON-BLOCKING] Manual cash/bank refund disbursement for paid early-issued future months on pupil exit or overbilled paid invoices with no remaining open/future bills. Default assumed: explicitly outside 0019 because safe payout requires verified payee identity, disbursement proof, 0012 safe outflow hooks and unit refund rules; revisit in a dedicated refund-disbursement spec if needed.
- [NON-BLOCKING] Release v0.4.0, for 0024. Admission charge validation and issuance are built with spec 0024.
- [NON-BLOCKING] Release v0.4.0, for 0027. The fee receipt search source is built with spec 0027.
- [NON-BLOCKING] Release v0.5.0, for 0028. The arrears reader and next-year view are built with spec 0028.

## Changes

- 2026-12-24: The opening-arrears form reads its rows from an Excel or CSV file as well (FR-026). The browser matches pupils by exact NIS, checks the name when the file has one, names every wrong row and adds nothing until all rows are right; preview, proposal and the principal's decision are unchanged (reason: a school that moves mid-year has its unpaid bills in a spreadsheet).
- 2026-12-23: Clarified per-pupil journals and independent decisions, protected count secrecy across derived reads, bound retries to the original command, prevented reallocation gaps and double billing, and specified the three activation refusals.

- 2026-12-05: Drafted EP-26 plans, relief, invoice issue, counter collection, aging and guardian proof.
- 2026-12-05: Added the 0020 collectible-fee projection, shared settlement credit claim and gated applied-refund receipt link.
- 2026-12-06: Declared contracts requested by later specs (0003, 0004, 0005, 0006, 0007, 0009, 0011, 0012, 0015).
- 2026-12-06: Declared contracts requested by later specs (0021, 0024, 0027, 0028).
- 2026-12-23: Fixed broken Permendikbud 75/2016 URL (`bn2101-2016.pdf` → `bn2117-2016.pdf`) and added verified primary citations for PMA 66/2016, PMA 16/2020, MK 3/PUU-XXII/2024 and UU 10/2020 (reason: primary-source verification during adversarial challenge).
- 2026-12-23: Added atomic multi-pupil same-unit payment sessions (`POST /fee-payment-sessions`, 2–6 pupils, one receipt per pupil, one bank credit split exactly, session-level `wrong_custody`/`duplicate_record` reversal and stamp-duty review) while keeping cross-unit transfers prohibited (reason: parents with siblings in one unit commonly pay in a single transfer; per-pupil receipts preserve guardian privacy).
- 2026-12-23: Extended fee relief to contiguous occurrence ranges (`fromOccurrence`–`throughOccurrence`, 1–12 occurrences) approved once by a distinct principal and revocable for unbilled future occurrences via maker-checker (`fee_relief_occurrence`) (reason: annual scholarships and sibling discounts should not require 12 separate approvals per child).
- 2026-12-23: Added mid-year opening arrears onboarding (`opening_arrear` invoice kind, preview/propose/principal-decide with cutoff and evidence reference, posted against existing 0011 `opening_balance/unit`, barred on public units, reported separately in aging and month-end summary) (reason: schools onboarding mid-year need prior-book arrears without polluting current-year fee income).
- 2026-12-23: Redesigned bill runs to support whole-plan/class-group previews (separating skipped rows from eligible rows) executed as one logical run in `<= 200`-pupil atomic chunks with progress (`GET /fee-bill-runs/{billRunId}`) and safe resume (`POST /fee-bill-runs/{billRunId}/resume`) (reason: 1,000-pupil schools should not run five manual batches while preserving short 200-row transaction locks).
- 2026-12-23: Added single-pupil on-request early issuance for future months (`POST /fee-invoices/early-issue`) and `pupil_withdrawn` credit notes for unpaid future bills on exit, while explicitly leaving manual cash/bank refund disbursement of paid future months out of 0019 (reason: parents pay semesters ahead, whereas safe cash payout requires payee verification, disbursement proof and 0012 outflow controls not present in 0019).
- 2026-12-23: Added plan-level disjoint grade/intake-year target scopes (`targetScope`), optional admission/re-enrolment instalment schedules (`term_01`–`term_12`), late-joiner month eligibility and overdue-safe `dueOn` handling, `billing_error` payment-reversal reallocation for overbilled paid invoices with another open bill, enriched parent _kuitansi_ fields (letterhead address, year/class, Indonesian _terbilang_, per-line remaining balance/status), and treasurer month-end summary (`GET /fee-monthly-summary` + 0008 export) (reason: core Indonesian private school billing and month-end reconciliation gaps found during adversarial review).
- 2026-12-23: Preserved all three BLOCKING questions for Fariz behind `finance.fees` / `finance.guardian_fee_web` and added evidence-backed recommendations for each (reason: spec governance and legal/accounting/PDP readiness).
- 2026-12-24: Monthly SPP periods now cover every calendar month of the plan window instead of only months whose dates fall inside a semester (reason: with a year from 13 July to 19 June, July, December and January could not be billed, while schools charge twelve months).
- 2026-12-24: Added the fee cash path (handover, blind count, decision, bank deposit), `owing` and newest-first invoice lists, `studentDisplay` and `targetLabel`, and revocations in the proposed relief queue (reason: money taken at the desk had no way to the safe or the bank, and the screens needed names and one decision queue).
- 2026-12-24: Billing a pupil needs a current `fee_administration` consent from a guardian with verified authority (0009). This is the strictest reading. Whether another legal basis applies waits for Fariz.
- 2026-12-24: A bill's title names its period (`SPP Desember 2026`, `Uang pangkal, cicilan 3`) (reason: every month shared the plan's title, so a family could not tell bills or receipt lines apart).
- 2026-12-24: A bill whose scheduled due date has passed takes the earliest day it can be posted when the treasurer chooses none, and a chosen date before that day has its own error (reason: after the day's cash is closed, bills post on the next open day and the form's date of today was refused without saying why).
- 2026-12-24: The arrears report names the last matched day, and an unresolved mismatch carries over to later days (reason: a report for today could never be matched, so it always warned, and yesterday's mismatch disappeared behind that warning).
- 2026-12-24: The treasurer's reminder goes through an event instead of a direct call to notify (reason: finance does not depend on notify, and the outbox already retries).
- 2026-12-24: The billing screen drives a bill run chunk by chunk through `resumeFeeBillRun`, and a preview names the unfinished run in `openRun` (reason: no background worker is needed, a stopped run is found again from the same screen, and a retry with the same key never bills twice).
- 2026-12-24: Opening arrears can be previewed, proposed, listed and decided once a unit's authority record approves opening books; without it they stay refused with `custody-unavailable`. `schoolYearId` names a school year the pupil is placed in at Cendekia, usually the current one, because older years are not in the system. A batch lists its debts, so the principal sees each pupil and amount before deciding.
- 2026-12-24: A chunk now holds 50 pupils, within the `<= 200` limit, so it holds the fee income account only briefly. The
  chunk count is no longer fixed in NFR-001 and AC-031. Awaiting Fariz's review.
- 2026-12-25: A corrected payment can be finished after its cash was handed over or banked. Its money waits on
  `fee_unallocated`, `listFeeCorrections` accepts `awaiting_replacement`, and the desk opens it from the receipt or the
  correction with a fixed amount. Approved opening arrears can now be paid at the desk. Added `fee-payment-held` and
  `fee-cash-moved` (reason: a review showed a wrong bill could not be put right once the cash had left the teller).
  Awaiting Fariz's review.
- 2026-12-25: Cash handed over before a day close is counted after it and booked on the open day. A payment whose cash
  waits in an open handover is not taken back before the count. A credit is refused with `fee-credit-leaves-money` when
  the pupil would then owe less than the money held after a billing error. A slip number is kept in capitals (reason: a
  review found handovers nobody could finish and held money no bill could take). Awaiting Fariz's review.
- 2026-12-26: Apply BR-009 across the fee desk. Tellers' receipts could be summed before a count. Protect affected
  records and keep a reviewer who learned the amount out of a recount. Awaiting Fariz's review.
- 2026-12-29: The arrears report, the monthly summary and their exports read through the last recorded day instead of
  stopping at today (reason: after the day's cash is closed, new bills and payments carry the next school day, so the
  treasurer saw Rp 0 owed until that day came). Uncounted cash is still refused for that later day. No request or
  response field changes. Awaiting Fariz's review.

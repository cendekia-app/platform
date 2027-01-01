# 0001. Student savings: accounts and collection

Status: Approved by Fariz, 2026-12-19
Owner: Fariz
Lane: 3
Release: v0.2.0
Epics: EP-12, EP-13, EP-18
Modules: finance, document, engines/ledger
Depends on: 0004 (units, letterhead), 0005 (roles, relations), 0006 (entitlement), 0007 (students, classes), 0009 (audit), 0010 (policy, numbering), 0011 (ledger), 0012 (posting calendar, custody and corrections)
Updated: 2026-12-15

## Objective

Each registered student of a unit has one savings account whose balance and history the treasurer, the principal and
the student's homeroom teacher can see, and whose passbook a guardian can hold on paper. Money comes in through the
channels the unit uses: the homeroom teacher collecting in class, or a teller at a desk who opens the account by
scanning the student's card. Every deposit produces a numbered receipt slip that reaches the guardian, so a recorded
amount that differs from the cash handed over is visible to the person who handed it over. Success: in the Pilot's
first two months, every deposit has a receipt, every unit's nightly reconciliation (0011) is clean, and entering a
class of 30 students takes no longer than reading the list aloud (median at most 3 minutes, measured in the web app).

## Evidence and assumptions

- Evidence: the foundation's main pain is fraud and errors by the people who handle cash: under-recorded collections,
  deductions guardians never agreed to, cash lost between holders, records changed later (field research at the
  Pilot, 2026; PRD).
- Evidence: the MTs collects in class through homeroom teachers; the TK collects at a teller desk (previous version of
  this spec, R1; prototype `frzxw/sakola-legacy`).
- Evidence: `createCollectiveDeposit` (`POST /savings/deposits/collective`) and `getSavingsAccount` exist and are
  generated into `modules/finance/openapi.yaml`; this spec keeps both compatible (additive response fields only).
- Evidence: guardians have no login during the Pilot; the mobile app arrives in v0.4.0 (0025). Pilot receipts are
  therefore printed slips with a number.
- Evidence: school savings face a regulatory challenge (Banking Law Art. 46, PRD risks); the Pilot contract requires
  a regional check before go-live (was 0002/R16).
- Decision (Fariz, 2026-12-15, F5): a deposit raises the student's balance only after the treasurer has counted the
  cash. Until then the line is `pending`, and staff, the student and the guardian see it as pending beside the balance.
- Assumption: a homeroom teacher is homeroom of exactly one class group per semester. If wrong: the deposit request
  must name the class group (it accepts an optional `classGroupId` for this case).
- Assumption: each unit can print A4 pages on site. If wrong: slips need a 58 mm thermal layout (Open Questions).

## Product principle

The system fits the school's existing workflow; the school does not change its workflow to fit the system. That keeps
the learning curve and training cost low. Each school's rule becomes a named, typed policy setting per unit, never a
generic rules engine and never a fork of the code.

## Configuration layers

| Layer        | What                                                                                      | Changed by                                    | Example                          |
| ------------ | ----------------------------------------------------------------------------------------- | --------------------------------------------- | -------------------------------- |
| Entitlement  | Modules and packs a unit pays for, with start and end dates; hides unpaid features (0006) | Cendekia                                      | Savings for the MTs from 2027-01 |
| Policy       | Typed settings per unit, added one at a time from real school cases (0010)                | School (maker-checker where it touches money) | `finance.collection_channels`    |
| Feature flag | Rollout of unfinished code only (ADR 0013)                                                | Developers                                    | `finance.teller_deposit`         |

All three are audited (0009).

## Fraud cases and controls

| Fraud                                       | Control                                                                                        | Where           |
| ------------------------------------------- | ---------------------------------------------------------------------------------------------- | --------------- |
| Teacher collects Rp50.000, records Rp20.000 | Numbered receipt slip for every deposit line, taken home by the student (FR-016)               | this spec       |
| Rubber-stamping suggested amounts           | Receipts; the audit marks whether each saved amount equals the suggestion (FR-015)             | this spec       |
| Rewriting a deposit after the fact          | Append-only ledger; correction only by an approved reversal with a new receipt (FR-018–FR-020) | this spec, 0011 |
| Invented or inflated deduction              | Guardian approval, locked purpose list, requester is not approver                              | 0013            |
| Skimming at a handover                      | Blind count, disputed state, shortage stays on the teacher                                     | 0012            |
| Payout not given to the guardian            | Batch payout with guardian confirmation                                                        | 0029            |

## Where the earlier requirements went

The previous version of this spec (2026-12-04) numbered requirements R1–R17. Each now lives here:

| Was | Topic                                                            | Now                                             |
| --- | ---------------------------------------------------------------- | ----------------------------------------------- |
| R1  | Collection channels per unit policy                              | this spec, FR-009                               |
| R2  | Deposit suggestions                                              | this spec, FR-014, FR-015                       |
| R3  | Receipt for every deposit                                        | this spec, FR-016, FR-017                       |
| R4  | Custody accounts                                                 | 0012 (account kinds in 0011)                    |
| R5  | Blind count, handover, disputes                                  | 0012                                            |
| R6  | Daily cash close and lock                                        | 0012 (lock mechanism in 0011)                   |
| R7  | Deduction requests with guardian approval                        | 0013                                            |
| R8  | Purpose list by maker-checker                                    | 0013                                            |
| R9  | Guardian approval in app or by PIN                               | 0013                                            |
| R10 | No negative balances                                             | 0013 (enforced for every caller by 0011/FR-003) |
| R11 | Payout                                                           | 0029                                            |
| R12 | Integer rupiah, balanced append-only entries, approved reversals | 0011; deposit corrections here, FR-018–FR-020   |
| R13 | Audit log, hash chain, daily digest                              | 0009                                            |
| R14 | Nightly reconciliation                                           | 0011                                            |
| R15 | Weekly principal report                                          | 0014                                            |
| R16 | Unit as tenant, board read role, guardian link                   | 0004, 0005                                      |
| R17 | Student card QR                                                  | this spec, FR-006–FR-008                        |

## Non-Goals

- Custody, handover and daily close (0012); deductions, withdrawals and purposes (0013); reports (0014); payout
  (0029); notifications by email or WhatsApp (0015, later releases).
- Guardian sign-in or an online receipt link during the Pilot (0025, v0.4.0).
- Holding or moving money between banks: Cendekia records; the school holds the cash.
- Interest, profit share, fees or loans on savings (BR-002).
- Goal-based savings (targets, lock dates) and canteen point of sale.
- Digital cards with photos (0026); the Pilot card carries only a QR code and printed name and class.
- AI suggestions: suggestions are statistics over the unit's own data.

## Requirements

Accounts (EP-12)

- FR-001: When roster publishes that a student is enrolled in a unit with no savings account there, the system shall
  open one `active` account for the student and its `student_savings` ledger account, once per event.
- FR-002: When a treasurer creates an account, the system shall open it only for a student registered and enrolled in
  the unit on the open day, refusing others with `422 student-not-registered` and a duplicate with `409 account-exists`.
- FR-003: The system shall let a treasurer or principal freeze, a principal unfreeze and a treasurer close an
  account by the state machine under Behaviour, refusing other transitions with `409 invalid-status`, a close with a
  non-zero balance with `409 account-not-empty`, and a close while the account has `pending` deposit lines with
  `409 deposit-pending` (their credit would reach a closed account). A close locks the account row (`FOR UPDATE`)
  before it checks the balance and the pending lines; a deposit (FR-010, FR-012) locks each of its accounts' rows
  (`FOR SHARE`, in ascending `id` order) and checks that each is `active` or `frozen` (BR-005) before it records its
  lines, so a close and a deposit for the same account never both commit.
- FR-004: When a permitted user opens an account, the system shall show its balance from the ledger, its pending
  amount (BR-011) with its `pending` lines, and its movements newest first, each with day,
  kind, channel, staff member, signed amount, balance after and receipt number.
- FR-005: When a permitted user requests a passbook for up to 366 days and 1,000 movements, the system shall
  return a PDF with the unit letterhead, the student, the opening balance, every movement in the range and the closing
  balance. If the dates are reversed or either limit is exceeded, the system shall return `422 range-too-long` without a PDF.
- FR-006: When a treasurer issues a card for an active account, the system shall create a card with a new random code,
  block the account's previous active card, and return the card.
- FR-007: When a teller scans a card code, the system shall return the account with the card's status; it shall refuse
  a deposit naming a blocked card with `409 card-blocked` and leave the balance unchanged.
- FR-008: When a treasurer prints cards for a class group, the system shall return a PDF of one card per active card of
  the class's students, each with name, class, unit name and a QR code holding only the card code.

Collection (EP-13)

- FR-009: The system shall refuse with `422 channel-not-enabled` a deposit whose channel the unit's
  `finance.collection_channels` policy does not enable on the open day (was 0001/R1).
- FR-010: When a homeroom teacher submits a collective deposit, the system shall record all lines or none, one ledger
  journal per line dated on the open day, debiting the teacher's `custody_cash` and crediting the unit's
  `deposit_clearing`, each line `pending`; the student's balance changes only when the line is credited (FR-025).
- FR-011: When a collective deposit names a class group that is not the teacher's, the system shall refuse it with
  `403 forbidden`, and a line for a student outside that class group on the open day with `422 student-not-in-class`.
- FR-012: When a teller or treasurer records a teller deposit, the system shall record one `pending` line for one
  account, dated on the open day, debiting the recorder's `custody_cash` and crediting the unit's `deposit_clearing`.
  The teller path verifies through people that the account's pupil is active in the unit today (Asia/Jakarta). When the
  pupil has a class-group placement on the posting day, the deposit records it; when the pupil has no placement that day, the
  deposit records no class group (`class_group_id` NULL) without creating a new class group. A pupil who is absent,
  inactive or outside the unit is refused with `422 student-not-registered` and the teller message
  "Setoran belum dicatat. Minta operator memeriksa rombel pada tanggal buku." If the people lookup fails, return
  `503 student-status-unavailable` with the same message. Class deposits and deductions still require a posting-day class group.
- FR-013: When a deposit is retried with the same `Idempotency-Key` and body, the system shall return the first
  response with `Idempotent-Replayed: true` and record nothing new; with a different body, `422 idempotency-key-reused`.
- FR-014: When a deposit form loads, the system shall suggest per student the median of their last 4 non-reversed
  deposits on the same weekday, else the class median, else no amount (was 0001/R2; rule under Behaviour).
- FR-015: When a deposit is saved, the system shall save only amounts the user submitted and record in the audit entry
  of each line the server-computed suggestion and whether the saved amount equals it (was 0001/R2).
- FR-016: When a deposit line is recorded, the system shall issue a receipt in the same transaction with a unit-unique
  number, amount, day, channel, staff member, student, class, the line's status ("Menunggu dihitung bendahara" while
  `pending`), the balance and the pending amount (BR-011) at that moment, both stored with the receipt so a reprint
  shows them unchanged, printable as a PDF slip (was 0001/R3). A deposit recorded without a class group has no class
  on the receipt (`className` absent) and its printed slip says "Rombel: Belum ada rombel" where the class would be.
- FR-017: When a permitted user reprints a receipt, the system shall return the same number and content marked
  "SALINAN" and log the reprint as a read in the audit log.
- FR-018: When a treasurer, teller or the line's homeroom teacher requests a deposit line correction, the system shall
  record a `pending` correction with a reason of 10–500 characters and an optional corrected amount, refusing a
  corrected amount equal to the line's effective amount (BR-011) with `422 correction-no-change`.
- FR-019: When a principal other than the requester approves a pending correction, the system shall apply FR-026 to a
  `pending` line or FR-027 to a `credited` line on the open day and issue a correction receipt for the net change.
- FR-020: The system shall refuse an approval with `403 self-approval` if the approver is the requester,
  `409 already-reversed` if the line is `voided` or `corrected`, `409 line-in-handover` while the line is attached to an
  `open` or `disputed` handover (0012 FR-011 corrects it there; the request stays pending until the handover closes or
  is cancelled), and, for a `credited` line, `422 insufficient-balance` if the student or `422 insufficient-cash` if the
  safe would go negative (0012 BR-005).
- FR-021: When a principal rejects, or the requester cancels, a pending correction, the system shall close it with no
  ledger change, a principal's rejection carrying a reason of 10–500 characters.

Compliance guardrails (EP-18)

- FR-022: When Cendekia support records a regional check, the system shall append the check date, unit jurisdiction, applicable education authority, cited authority and references, the school-held voluntary savings scope and restrictions checked, outcome, next review date, staff member and any restricted evidence reference. Where the authority or scope is unresolved, record `unresolved`.

- FR-023: If the latest regional check is missing, unresolved, prohibited, overdue for review, or no longer covers the jurisdiction, activity or effective rules, then the system shall refuse new savings writes with `409 savings-not-cleared` and refuse activating `finance` (0006). A rule, authority, jurisdiction or activity change triggers a new check. Read access and evidence retention follow entitlement. No Pilot approval authorises a fee, committee levy, donation collection, interest, loan or payment service.

- FR-024: If the unit's `finance` entitlement is off, then every savings operation shall return
  `403 module-not-active`; if it lapsed, then reads shall work and writes shall return `403 module-read-only`.

Crediting after the count (EP-13, F5)

- FR-025: When a handover that holds `pending` lines closes (0012 FR-008, FR-010, FR-013), the system shall in the same
  transaction post credit journals, each debiting the unit's `deposit_clearing` and crediting at most 1,000 students
  by the sum of their lines (the corrected amount where 0012 FR-011 corrected a line; accounts in ascending `id` order,
  one journal per 1,000, within 0011's posting limit; source `finance.deposit_credit`, `source_ref` the lowest
  `deposit_line` ID among the journal's lines, which no other journal shares and a retried close finds again), set
  those lines `credited` with the journal that credited them,
  and publish `finance.deposit_credited` per account with the new balance, one event per 200 of the account's lines so
  every credited line is named.
- FR-026: When a correction of a `pending` line is approved (FR-019), the system shall reverse the line's journal
  (debiting `deposit_clearing`, crediting the recorder's `custody_cash`), set the line `voided`, and record a
  replacement `pending` line of the corrected amount from the same recorder if one was given; the student's balance
  does not change. FR-020 keeps such a line out of any handover, and only a disputed handover adjusts a line (0012
  FR-011, which never releases its lines), so `deposit_clearing` still holds the line's recorded amount.
- FR-027: When a correction of a `credited` line is approved (FR-019), the system shall refuse it with
  `422 correction-no-change` if the corrected amount equals the line's credited amount (a handover correction can
  change the credited amount after the request), and otherwise post one journal for the non-zero
  difference between the line's credited amount and the corrected amount (zero if none was given) between the
  student's `student_savings` and the unit's safe `custody_cash`, where the line's cash went at the count (0012 FR-008,
  FR-013), and set the line `corrected`. A lower amount debits the student and credits the safe (the difference is
  handed back to the payer); a higher amount does the reverse. It never touches `deposit_clearing`.

## Business Rules

- BR-001: A student has at most one savings account per unit; the account's ledger holder is the student's ID.
- BR-002: No operation, policy, purpose or ledger account kind exists for interest, profit share, fees or loans on
  savings; a savings balance changes only by deposits, approved corrections, and the deductions, withdrawals and payouts
  of 0013 and 0029.
- BR-003: Accounts exist only for students registered in people and enrolled in the unit; staff, guardians and
  outsiders never hold one.
- BR-004: Deposit amounts are integer rupiah from Rp1 to Rp100.000.000 per line, at most 60 lines per collective
  deposit.
- BR-005: An `active` account takes everything; a `frozen` account takes deposits but no outgoing movement (0013 checks
  the status); a `closed` account takes nothing.
- BR-006: A homeroom teacher reads and deposits only for the students of their own class group; a teller and a
  treasurer act on every student of the unit; a foundation board member reads and never writes.
- BR-007: Receipt numbers are unique within a unit and never reused; receipts, deposits, deposit lines, regional checks
  and decided corrections are never updated or deleted.
- BR-008: A card code is 26 random base32 characters (130 bits), never derived from NISN, NIS or a name; the QR code
  holds `CDK1:` followed by the code and nothing else.
- BR-009: Every write records an audit entry in the same transaction (0009); events carry IDs, amounts and the unit,
  never names.
- BR-010: A deposit line changes state from `pending` to `credited` or `voided`, and a `credited` line at most once
  more to `corrected` (FR-027). Only credited lines, at their corrected amounts where FR-027 applied, are in the
  balance; withdrawals, deductions and payouts (0013, 0029) use the balance alone, and a shortage found at the count is
  never taken from a student (0012 BR-003, BR-004).
- BR-011: A line's effective amount is the new amount of its latest handover correction (0012 FR-011), else its
  recorded amount. An account's pending amount, wherever it is shown or stored (FR-004, FR-016, `pendingAmount`), is
  the sum of its `pending` lines at their effective amounts, so it always equals what FR-025 will credit.

## Quality Requirements

- NFR-001: `createCollectiveDeposit` with 60 lines completes in at most 1 second at the 95th percentile on production
  (set by: Fariz in this draft, from the goal "as long as reading the list aloud").
- NFR-002: Receipt and passbook PDFs (a year of movements) render in at most 2 seconds at the 95th percentile (set by:
  spec conventions, synchronous PDF rule).
- NFR-003: The deposit form and teller screen are usable at 360 px width; first load on a slow mobile connection:
  threshold: unset (Open Questions; 0002 sets page-load targets).

## User Experience

- UX-001: The collective deposit screen lists the class in roster order with each suggested amount pre-filled and
  marked "saran"; the total updates as the teacher types; "Simpan setoran" shows the count and total before submitting.
- UX-002: A draft is kept on the device with its idempotency key from the first keystroke; with no connection the
  screen shows "Belum terkirim, tersimpan di perangkat" and retries with the same key when the connection returns.
  Scope each draft to the signed-in user, unit and class. Keep only account IDs, amounts, the submission key and
  retry state, with a 12-hour expiry ([D10](../plans/decisions.md#d10)). Erase it on confirmation or sign-out.
  After an uncertain response, replay the unchanged body and key before allowing edits.
- UX-003: The teller screen opens the phone camera to scan; a blocked card shows "Kartu diblokir. Saldo tetap aman."
  and offers a search by name instead.
- UX-004: After saving, the screen offers "Cetak struk" (one slip per line, 8 slips per A4 page for a class).
- UX-005: Every screen works by keyboard and screen reader, in plain Indonesian, without colour as the only signal.

## Contract

Written to [the conventions](conventions.md#how-a-spec-writes-its-contract). All paths are relative to
`/api/v1/finance`, tag `savings`; tenant operations act on `X-Unit-ID`.

### Operations (`finance`)

| Operation                          | Method and path                                        | Permission                                              | Idempotency    | Success  | Errors (codes)                                                                                                                                                        | Covers                                 |
| ---------------------------------- | ------------------------------------------------------ | ------------------------------------------------------- | -------------- | -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------- |
| `listSavingsAccounts`              | `GET /savings/accounts`                                | `finance.account.read` (homeroom: own class)            | —              | 200      | `invalid-cursor`                                                                                                                                                      | FR-004, FR-007                         |
| `lookupSavingsCard`                | `POST /savings/cards/lookup`                           | `finance.account.read` (homeroom: own class)            | —              | 200      | `not-found`                                                                                                                                                           | FR-004, FR-007                         |
| `getSavingsAccount` (exists)       | `GET /savings/accounts/{accountId}`                    | `finance.account.read` (homeroom: own class)            | —              | 200      | —                                                                                                                                                                     | FR-004                                 |
| `createSavingsAccount`             | `POST /savings/accounts`                               | `finance.account.create`                                | key            | 201      | `student-not-registered`, `account-exists`, `savings-not-cleared`                                                                                                     | FR-002, BR-003                         |
| `freezeSavingsAccount`             | `POST /savings/accounts/{accountId}/freeze`            | `finance.account.update_status`                         | If-Match       | 200      | `invalid-status`                                                                                                                                                      | FR-003                                 |
| `unfreezeSavingsAccount`           | `POST /savings/accounts/{accountId}/unfreeze`          | `finance.account.update_status`                         | If-Match       | 200      | `invalid-status`                                                                                                                                                      | FR-003                                 |
| `closeSavingsAccount`              | `POST /savings/accounts/{accountId}/close`             | `finance.account.update_status`                         | If-Match       | 200      | `invalid-status`, `account-not-empty`, `deposit-pending`                                                                                                              | FR-003                                 |
| `listSavingsMovements`             | `GET /savings/accounts/{accountId}/movements`          | `finance.account.read` (homeroom: own class)            | —              | 200      | `invalid-cursor`                                                                                                                                                      | FR-004                                 |
| `getSavingsPassbook`               | `GET /savings/accounts/{accountId}/passbook`           | `finance.passbook.read` (homeroom: own class)           | —              | 200 PDF  | `range-too-long`                                                                                                                                                      | FR-005                                 |
| `issueSavingsCard`                 | `POST /savings/accounts/{accountId}/cards`             | `finance.savings_card.create`                           | key            | 201      | `invalid-status`                                                                                                                                                      | FR-006, BR-008                         |
| `blockSavingsCard`                 | `POST /savings/cards/{cardId}/block`                   | `finance.savings_card.block`                            | If-Match       | 200      | `invalid-status`                                                                                                                                                      | FR-007                                 |
| `getSavingsCardSheet`              | `GET /savings/cards/sheet`                             | `finance.card.read`                                     | —              | 200 PDF  | —                                                                                                                                                                     | FR-008                                 |
| `listDepositSuggestions`           | `GET /savings/deposit-suggestions`                     | `finance.deposit_suggestion.read` (homeroom: own class) | —              | 200      | `class-group-required`, `student-not-registered`, `student-status-unavailable`                                                                                        | FR-014                                 |
| `createCollectiveDeposit` (exists) | `POST /savings/deposits/collective`                    | `finance.deposit.create` (homeroom: own class)          | key            | 201      | `channel-not-enabled`, `student-not-in-class`, `class-group-required`, `account-closed`, `savings-not-cleared`, `ledger-busy`                                         | FR-009–FR-011, FR-013, FR-015, FR-016  |
| `createTellerDeposit`              | `POST /savings/deposits/teller`                        | `finance.deposit.create`                                | key            | 201      | `channel-not-enabled`, `student-not-registered`, `student-status-unavailable`, `card-blocked`, `account-closed`, `savings-not-cleared`, `ledger-busy`                 | FR-007, FR-009, FR-012, FR-013, FR-016 |
| `listDeposits`                     | `GET /savings/deposits`                                | `finance.deposit.read` (homeroom: own class)            | —              | 200      | `invalid-cursor`                                                                                                                                                      | FR-004                                 |
| `getDeposit`                       | `GET /savings/deposits/{depositId}`                    | `finance.deposit.read` (homeroom: own class)            | —              | 200      | —                                                                                                                                                                     | FR-004                                 |
| `listReceipts`                     | `GET /savings/receipts`                                | `finance.receipt.read` (homeroom: own class)            | —              | 200      | `invalid-cursor`                                                                                                                                                      | FR-016                                 |
| `getReceipt`                       | `GET /savings/receipts/{receiptId}`                    | `finance.receipt.read` (homeroom: own class)            | —              | 200 JSON | —                                                                                                                                                                     | FR-016, FR-017                         |
| `getDepositReceipts`               | `GET /savings/deposits/{depositId}/receipts`           | `finance.receipt.read` (homeroom: own class)            | —              | 200 PDF  | —                                                                                                                                                                     | FR-016, FR-017                         |
| `createDepositCorrection`          | `POST /savings/corrections`                            | `finance.correction.create` (homeroom: own class)       | key            | 201      | `already-reversed`, `correction-pending`, `correction-no-change`, `savings-not-cleared`                                                                               | FR-018                                 |
| `listDepositCorrections`           | `GET /savings/corrections`                             | `finance.correction.read` (homeroom: own requests)      | —              | 200      | `invalid-cursor`                                                                                                                                                      | FR-018                                 |
| `getDepositCorrection`             | `GET /savings/corrections/{correctionId}`              | `finance.correction.read` (homeroom: own requests)      | —              | 200      | —                                                                                                                                                                     | FR-018                                 |
| `approveDepositCorrection`         | `POST /savings/corrections/{correctionId}/approve`     | `finance.correction.approve`                            | key + If-Match | 200      | `self-approval`, `correction-not-pending`, `already-reversed`, `correction-no-change`, `line-in-handover`, `insufficient-balance`, `insufficient-cash`, `ledger-busy` | FR-019, FR-020                         |
| `rejectDepositCorrection`          | `POST /savings/corrections/{correctionId}/reject`      | `finance.correction.approve`                            | If-Match       | 200      | `correction-not-pending`                                                                                                                                              | FR-021                                 |
| `cancelDepositCorrection`          | `POST /savings/corrections/{correctionId}/cancel`      | `finance.correction.create` (own request)               | If-Match       | 200      | `correction-not-pending`                                                                                                                                              | FR-021                                 |
| `recordRegionalCheck`              | `POST /console/units/{unitId}/savings-regional-checks` | `finance.regional_check.create`                         | key            | 201      | —                                                                                                                                                                     | FR-022                                 |
| `listRegionalChecks`               | `GET /console/units/{unitId}/savings-regional-checks`  | `finance.regional_check.read`                           | —              | 200      | `invalid-cursor`                                                                                                                                                      | FR-022                                 |

Role grants (seeded by 0005): `treasurer` all tenant permissions except `correction.approve` and
`savings_account.unfreeze`; `principal` all `read`, `savings_account.freeze`, `savings_account.unfreeze`,
`correction.approve`; `homeroom_teacher` `savings_account.read`, `deposit_suggestion.read`, `deposit.create`,
`deposit.read`, `receipt.read`, `correction.create`, `correction.read`, each limited to the own class group; `teller`
`savings_account.read`, `deposit_suggestion.read`, `teller_deposit.create`, `deposit.read`, `receipt.read`,
`savings_card.block`, `correction.create`, `correction.read`; `foundation_board` every `read`; `console_staff`
`regional_check.create`, `regional_check.read`. `operator` has none.

Send the scanned `cardCode` (`^[A-Z2-7]{26}$`) only in the JSON body of `lookupSavingsCard`. Unknown cards and cards outside the caller’s unit or class return 404. Each API instance allows 60 scans per subject per minute, then returns 429 (`rate-limited`). The audit log records misses without the code.

Query parameters:

- `listSavingsAccounts`: `classGroupId`, `studentId`, `status` (`active`, `frozen`, `closed`), `limit` (1–200, default 50), `cursor`. Order: student name as people returns it, then `id`. A
  homeroom teacher without `classGroupId` gets their own class.
- `listSavingsMovements`: `from`, `to` (dates), `limit`, `cursor`; order of 0011/FR-011.
- `getSavingsPassbook`: `from`, `to` (dates, required, `to - from` at most 366 days), `Accept: application/pdf`.
- `getSavingsCardSheet`: `classGroupId` (required), `Accept: application/pdf`.
- `listDepositSuggestions`: exactly one of `classGroupId` or `accountId`; `limit` (default 60, maximum 200), `cursor`;
  order: roster order of the class, then `accountId`.
- `listDeposits`: `classGroupId`, `channel`, `from`, `to`, `recordedBy`, `limit`, `cursor`; order `postedOn` desc, `id`
  desc.
- `listReceipts`: `mine` (true restricts results to deposits taken by the current staff member), `accountId`, `depositId`, `from`, `to`, `limit`, `cursor`; order `issuedOn` desc, `id` desc.
- `listDepositCorrections`: `status`, `limit`, `cursor`; order `requestedAt` desc, `id` desc. The principal's inbox is
  `status=pending`.
- `listRegionalChecks`: `limit`, `cursor`; order `checkedOn` desc, `id` desc.

`createCollectiveDeposit` keeps its path, request body and status codes; it gains an optional `classGroupId` in the
request and additive response fields. Its earlier `422` for an account outside the unit becomes `422
student-not-in-class` with `errors[].location` set to the line.

Account-status operations share `finance.account.update_status`. Freeze requires treasurer or principal, unfreeze principal, and close treasurer (FR-003).

### Schemas

```yaml
components:
  schemas:
    Text500:
      type: string
      minLength: 10
      maxLength: 500
      pattern: "^[^\\x00-\\x1f]*$"
    SavingsAccountStatus: { type: string, enum: [active, frozen, closed] }
    DepositChannel: { type: string, enum: [collective, teller] }
    DepositLineStatus: { type: string, enum: [pending, credited, voided, corrected] }
    SavingsCardStatus: { type: string, enum: [active, blocked] }
    SavingsCardSummary:
      type: object
      additionalProperties: false
      required: [id, status, version]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        status: { $ref: "#/components/schemas/SavingsCardStatus" }
        version: { type: integer, format: int32, minimum: 1 }
    LookupSavingsCardRequest:
      type: object
      additionalProperties: false
      required: [cardCode]
      properties:
        cardCode: { type: string, pattern: "^[A-Z2-7]{26}$" }
    SavingsAccount:
      type: object
      additionalProperties: false
      required: [id, studentId, balance, pendingAmount, studentName, status, openedOn, version]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        studentId: { type: string, format: uuid, maxLength: 36 }
        balance: { type: integer, format: int64, minimum: 0, maximum: 1000000000000 }
        pendingAmount:
          type: integer
          format: int64
          minimum: 0
          maximum: 1000000000000
          description: Sum of the account's pending lines at their effective amounts, not yet in the balance (BR-011).
        studentName: { type: string, maxLength: 200 }
        classGroupId:
          { type: string, format: uuid, maxLength: 36, description: Class group on the open day. }
        status: { $ref: "#/components/schemas/SavingsAccountStatus" }
        frozenReason: { $ref: "#/components/schemas/Text500" }
        openedOn: { type: string, format: date }
        closedOn: { type: string, format: date }
        card:
          {
            $ref: "#/components/schemas/SavingsCardSummary",
            description: "Present when cardCode matched or an active card exists.",
          }
        version: { type: integer, format: int32, minimum: 1 }
    SavingsAccountList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          { type: array, maxItems: 200, items: { $ref: "#/components/schemas/SavingsAccount" } }
        nextCursor: { type: string, maxLength: 200, pattern: "^[A-Za-z0-9_-]+$" }
    CreateSavingsAccountRequest:
      type: object
      additionalProperties: false
      required: [studentId]
      properties:
        studentId: { type: string, format: uuid, maxLength: 36 }
    FreezeSavingsAccountRequest:
      type: object
      additionalProperties: false
      required: [reason]
      properties:
        reason: { $ref: "#/components/schemas/Text500" }
    SavingsMovementKind:
      type: string
      enum:
        [
          deposit,
          deduction,
          withdrawal,
          payout,
          correction_reversal,
          correction_replacement,
          migration,
        ]
    SavingsMovement:
      type: object
      additionalProperties: false
      required: [id, journalId, postedOn, recordedAt, kind, amount, balanceAfter]
      properties:
        id: { type: string, format: uuid, maxLength: 36, description: Ledger posting ID. }
        journalId: { type: string, format: uuid, maxLength: 36 }
        postedOn: { type: string, format: date }
        recordedAt: { type: string, format: date-time }
        kind: { $ref: "#/components/schemas/SavingsMovementKind" }
        channel: { $ref: "#/components/schemas/DepositChannel" }
        amount:
          type: integer
          format: int64
          minimum: -100000000
          maximum: 100000000
          description: Signed change to the student's balance; positive raises it.
        balanceAfter: { type: integer, format: int64, minimum: 0, maximum: 1000000000000 }
        recordedByName: { type: string, maxLength: 200 }
        receiptNumber: { type: string, maxLength: 40 }
    SavingsMovementList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          { type: array, maxItems: 200, items: { $ref: "#/components/schemas/SavingsMovement" } }
        nextCursor: { type: string, maxLength: 200, pattern: "^[A-Za-z0-9_-]+$" }
    SavingsCard:
      type: object
      additionalProperties: false
      required: [id, accountId, code, status, issuedAt, version]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        accountId: { type: string, format: uuid, maxLength: 36 }
        code: { type: string, pattern: "^[A-Z2-7]{26}$", minLength: 26, maxLength: 26 }
        status: { $ref: "#/components/schemas/SavingsCardStatus" }
        issuedAt: { type: string, format: date-time }
        blockedAt: { type: string, format: date-time }
        version: { type: integer, format: int32, minimum: 1 }
    BlockSavingsCardRequest:
      type: object
      additionalProperties: false
      required: [reason]
      properties:
        reason: { type: string, enum: [lost, damaged, misuse, replaced] }
    SuggestionBasis: { type: string, enum: [student_weekday_median, class_median, none] }
    DepositSuggestion:
      type: object
      additionalProperties: false
      required: [accountId, studentId, studentName, accountStatus, basis, depositedTodayAmount]
      properties:
        accountId: { type: string, format: uuid, maxLength: 36 }
        studentId: { type: string, format: uuid, maxLength: 36 }
        studentName: { type: string, maxLength: 200 }
        accountStatus: { $ref: "#/components/schemas/SavingsAccountStatus" }
        suggestedAmount: { type: integer, format: int64, minimum: 1, maximum: 100000000 }
        basis: { $ref: "#/components/schemas/SuggestionBasis" }
        depositedTodayAmount:
          {
            type: integer,
            format: int64,
            minimum: 0,
            maximum: 6000000000,
            description: Already deposited on the open day.,
          }
    DepositSuggestionList:
      type: object
      additionalProperties: false
      required: [postedOn, items]
      properties:
        postedOn:
          { type: string, format: date, description: The open day a deposit made now will carry. }
        items:
          { type: array, maxItems: 200, items: { $ref: "#/components/schemas/DepositSuggestion" } }
        nextCursor: { type: string, maxLength: 200, pattern: "^[A-Za-z0-9_-]+$" }
    DepositLine:
      type: object
      additionalProperties: false
      required: [accountId, amount]
      properties:
        accountId: { type: string, format: uuid, maxLength: 36 }
        amount: { type: integer, format: int64, minimum: 1, maximum: 100000000 }
    CollectiveDepositRequest:
      type: object
      additionalProperties: false
      required: [lines]
      properties:
        classGroupId:
          {
            type: string,
            format: uuid,
            maxLength: 36,
            description: Required only when the teacher is homeroom of more than one class group.,
          }
        note: { type: string, maxLength: 200, pattern: "^[^\\x00-\\x1f]*$" }
        lines:
          {
            type: array,
            minItems: 1,
            maxItems: 60,
            items: { $ref: "#/components/schemas/DepositLine" },
          }
    TellerDepositRequest:
      type: object
      additionalProperties: false
      required: [accountId, amount]
      properties:
        accountId: { type: string, format: uuid, maxLength: 36 }
        amount: { type: integer, format: int64, minimum: 1, maximum: 100000000 }
        cardId:
          {
            type: string,
            format: uuid,
            maxLength: 36,
            description: The scanned card,
            when the account was opened by scanning.,
          }
        note: { type: string, maxLength: 200, pattern: "^[^\\x00-\\x1f]*$" }
    DepositLineRecord:
      type: object
      additionalProperties: false
      required: [depositLineId, accountId, amount, journalId, receiptId, receiptNumber, status]
      properties:
        depositLineId: { type: string, format: uuid, maxLength: 36 }
        accountId: { type: string, format: uuid, maxLength: 36 }
        amount: { type: integer, format: int64, minimum: 1, maximum: 100000000 }
        journalId: { type: string, format: uuid, maxLength: 36 }
        receiptId: { type: string, format: uuid, maxLength: 36 }
        receiptNumber: { type: string, maxLength: 40 }
        status: { $ref: "#/components/schemas/DepositLineStatus" }
        correctedAmount:
          description: What a corrected line is worth now, 0 when it was cancelled. Only a corrected line has it.
          type: integer
          format: int64
          minimum: 0
          maximum: 100000000
        reversed: { type: boolean }
    CollectiveDeposit:
      description: Name kept for compatibility; also returned by createTellerDeposit, getDeposit and listDeposits.
      type: object
      additionalProperties: false
      required: [id, total, count, channel, postedOn, recordedBy, lines]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        total: { type: integer, format: int64, minimum: 1, maximum: 6000000000 }
        count: { type: integer, format: int32, minimum: 1, maximum: 60 }
        channel: { $ref: "#/components/schemas/DepositChannel" }
        classGroupId: { type: string, format: uuid, maxLength: 36 }
        postedOn: { type: string, format: date }
        recordedBy: { type: string, format: uuid, maxLength: 36, description: StaffID. }
        note: { type: string, maxLength: 200 }
        lines:
          {
            type: array,
            minItems: 1,
            maxItems: 60,
            items: { $ref: "#/components/schemas/DepositLineRecord" },
          }
    DepositList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          { type: array, maxItems: 200, items: { $ref: "#/components/schemas/CollectiveDeposit" } }
        nextCursor: { type: string, maxLength: 200, pattern: "^[A-Za-z0-9_-]+$" }
    ReceiptKind: { type: string, enum: [deposit, correction] }
    Receipt:
      type: object
      additionalProperties: false
      required:
        [
          id,
          depositId,
          number,
          kind,
          accountId,
          studentName,
          amount,
          balanceAfter,
          issuedOn,
          channel,
          recordedByName,
        ]
      if: { required: [kind], properties: { kind: { const: deposit } } }
      then: { required: [lineStatus, pendingAmount] }
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        depositId: { type: string, format: uuid, maxLength: 36 }
        number: { type: string, maxLength: 40 }
        kind: { $ref: "#/components/schemas/ReceiptKind" }
        accountId: { type: string, format: uuid, maxLength: 36 }
        studentName: { type: string, maxLength: 200 }
        className: { type: string, maxLength: 100 }
        amount:
          type: integer
          format: int64
          minimum: -100000000
          maximum: 100000000
          description: Deposit amount, or for a correction the net change (corrected minus original).
        balanceAfter:
          type: integer
          format: int64
          minimum: 0
          maximum: 1000000000000
          description: The student's balance when the receipt is issued; a pending line does not change it.
        lineStatus:
          $ref: "#/components/schemas/DepositLineStatus"
          description: Deposit receipts only; the line's status at issuance (FR-016).
        currentStatus:
          $ref: "#/components/schemas/DepositLineStatus"
          description: >-
            Deposit receipts only; the line's status now, so a history shows whether the treasurer counted the cash.
        pendingAmount:
          type: integer
          format: int64
          minimum: 0
          maximum: 1000000000000
          description: Deposit receipts only; the account's pending amount at issuance (FR-016, BR-011).
        issuedOn: { type: string, format: date }
        channel: { $ref: "#/components/schemas/DepositChannel" }
        recordedByName: { type: string, maxLength: 200 }
        correctsReceiptNumber: { type: string, maxLength: 40 }
    ReceiptList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/Receipt" } }
        nextCursor: { type: string, maxLength: 200, pattern: "^[A-Za-z0-9_-]+$" }
    CorrectionStatus: { type: string, enum: [pending, approved, rejected, cancelled] }
    CreateDepositCorrectionRequest:
      type: object
      additionalProperties: false
      required: [depositLineId, reason]
      properties:
        depositLineId: { type: string, format: uuid, maxLength: 36 }
        reason: { $ref: "#/components/schemas/Text500" }
        correctedAmount:
          {
            type: integer,
            format: int64,
            minimum: 1,
            maximum: 100000000,
            description: Absent means the line is removed.,
          }
    DecisionRequest:
      type: object
      additionalProperties: false
      required: [reason]
      properties:
        reason: { $ref: "#/components/schemas/Text500" }
    DepositCorrection:
      type: object
      additionalProperties: false
      required:
        [
          id,
          depositLineId,
          accountId,
          originalAmount,
          reason,
          status,
          requestedBy,
          requestedAt,
          version,
        ]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        depositLineId: { type: string, format: uuid, maxLength: 36 }
        accountId: { type: string, format: uuid, maxLength: 36 }
        originalAmount: { type: integer, format: int64, minimum: 1, maximum: 100000000 }
        correctedAmount: { type: integer, format: int64, minimum: 1, maximum: 100000000 }
        reason: { $ref: "#/components/schemas/Text500" }
        status: { $ref: "#/components/schemas/CorrectionStatus" }
        requestedBy: { type: string, format: uuid, maxLength: 36 }
        requestedAt: { type: string, format: date-time }
        decidedBy: { type: string, format: uuid, maxLength: 36 }
        decidedAt: { type: string, format: date-time }
        decisionReason: { $ref: "#/components/schemas/Text500" }
        reversalJournalId: { type: string, format: uuid, maxLength: 36 }
        replacementLineId: { type: string, format: uuid, maxLength: 36 }
        receiptId: { type: string, format: uuid, maxLength: 36 }
        studentName:
          { type: string, maxLength: 100, description: As printed on the original receipt. }
        className:
          { type: string, maxLength: 100, description: As printed on the original receipt. }
        originalReceiptNumber: { type: string, maxLength: 40 }
        requestedByName: { type: string, maxLength: 200 }
        requestedByYou:
          {
            type: boolean,
            description: "The caller asked for it, so they cannot decide it. Absent when unchecked.",
          }
        version: { type: integer, format: int32, minimum: 1 }
    DepositCorrectionList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          { type: array, maxItems: 200, items: { $ref: "#/components/schemas/DepositCorrection" } }
        nextCursor: { type: string, maxLength: 200, pattern: "^[A-Za-z0-9_-]+$" }
    RegionalCheckOutcome: { type: string, enum: [no_ban_found, ban_found, unresolved] }
    RecordRegionalCheckRequest:
      type: object
      additionalProperties: false
      required: [checkedOn, reviewBy, region, authority, scope, outcome, sources]
      properties:
        checkedOn: { type: string, format: date }
        reviewBy: { type: string, format: date, description: Exclusive end of eligibility. }
        authority: { type: string, minLength: 1, maxLength: 200 }
        scope: { type: string, enum: [school_held_voluntary_savings] }
        region:
          {
            type: string,
            minLength: 2,
            maxLength: 100,
            pattern: "^[^\\x00-\\x1f]*$",
            description: "Kabupaten or kota, for example Kabupaten Cirebon.",
          }
        outcome: { $ref: "#/components/schemas/RegionalCheckOutcome" }
        sources:
          {
            type: string,
            minLength: 20,
            maxLength: 2000,
            pattern: "^[^\\x00-\\x08\\x0e-\\x1f]*$",
            description: Regulations read and offices contacted.,
          }
        evidenceUploadId:
          {
            type: string,
            format: uuid,
            maxLength: 36,
            description: "PDF, PNG or JPEG from POST /console/uploads in document, at most 10 MiB.",
          }
    RegionalCheck:
      type: object
      additionalProperties: false
      required:
        [
          id,
          unitId,
          checkedOn,
          reviewBy,
          region,
          authority,
          scope,
          outcome,
          sources,
          recordedBy,
          recordedAt,
        ]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        unitId: { type: string, format: uuid, maxLength: 36 }
        checkedOn: { type: string, format: date }
        reviewBy: { type: string, format: date, description: Exclusive end of eligibility. }
        authority: { type: string, minLength: 1, maxLength: 200 }
        scope: { type: string, enum: [school_held_voluntary_savings] }
        region: { type: string, maxLength: 100 }
        outcome: { $ref: "#/components/schemas/RegionalCheckOutcome" }
        sources: { type: string, maxLength: 2000 }
        evidenceUploadId: { type: string, format: uuid, maxLength: 36 }
        recordedBy: { type: string, format: uuid, maxLength: 36 }
        recordedAt: { type: string, format: date-time }
    RegionalCheckList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/RegionalCheck" } }
        nextCursor: { type: string, maxLength: 200, pattern: "^[A-Za-z0-9_-]+$" }
```

Request and response pairs: `createSavingsAccount` takes `CreateSavingsAccountRequest`; `freezeSavingsAccount` takes
`FreezeSavingsAccountRequest`; `unfreezeSavingsAccount` and `closeSavingsAccount` take no body; all four return
`SavingsAccount`. `issueSavingsCard` (no body) and `blockSavingsCard` return `SavingsCard`. Both deposit operations and
`getDeposit` return `CollectiveDeposit`. `getReceipt` returns `Receipt` for `Accept: application/json`.
Use `getDepositReceipts` with `Accept: application/pdf` to print the slips for a deposit. Correction operations return `DepositCorrection`; `rejectDepositCorrection` takes
`DecisionRequest`, `approveDepositCorrection` and `cancelDepositCorrection` take no body.

### Errors

The ledger codes `insufficient-balance`, `account-closed`, `day-locked`, `already-reversed`, `ledger-busy` and
`invalid-cursor` are defined in 0011, and `insufficient-cash` in 0012.

| Code                         | Status | Title (shown to users)                                                    | When                                                                                 |
| ---------------------------- | ------ | ------------------------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| `student-not-registered`     | 422    | Murid belum terdaftar di sekolah ini                                      | Account opening (FR-002)                                                             |
| `student-not-registered`     | 422    | Setoran belum dicatat. Minta operator memeriksa rombel pada tanggal buku. | Teller: pupil not active in the school (FR-012)                                      |
| `student-status-unavailable` | 503    | Setoran belum dicatat. Minta operator memeriksa rombel pada tanggal buku. | Teller: people lookup unavailable (FR-012)                                           |
| `account-exists`             | 409    | Murid ini sudah punya rekening tabungan                                   | `createSavingsAccount` for a student with an account in the unit                     |
| `invalid-status`             | 409    | Status rekening atau kartu tidak memungkinkan tindakan ini                | Transition not allowed by the state machine                                          |
| `account-not-empty`          | 409    | Saldo harus nol sebelum rekening ditutup                                  | Close with a balance above 0                                                         |
| `deposit-pending`            | 409    | Masih ada setoran yang menunggu dihitung bendahara                        | Close while the account has `pending` deposit lines (FR-003)                         |
| `range-too-long`             | 422    | Rentang tanggal paling lama satu tahun                                    | Passbook range over 366 days or `to` before `from`                                   |
| `range-too-long`             | 422    | Lebih dari 1.000 transaksi. Pilih rentang tanggal yang lebih pendek.      | Passbook range includes more than 1,000 movements                                    |
| `card-blocked`               | 409    | Kartu diblokir. Saldo tetap aman.                                         | Teller deposit naming a blocked card                                                 |
| `channel-not-enabled`        | 422    | Cara setoran ini tidak dipakai di sekolah ini                             | Channel off in `finance.collection_channels`                                         |
| `class-group-required`       | 422    | Pilih kelas terlebih dahulu                                               | Teacher is homeroom of several class groups and none was given                       |
| `student-not-in-class`       | 422    | Ada murid yang bukan anggota kelas ini                                    | A line's account is not of a student of the class group (or not visible)             |
| `correction-pending`         | 409    | Koreksi untuk setoran ini sedang menunggu persetujuan                     | A pending correction exists for the line                                             |
| `correction-no-change`       | 422    | Jumlah koreksi sama dengan jumlah setoran                                 | The corrected amount equals the line's effective or credited amount (FR-018, FR-027) |
| `correction-not-pending`     | 409    | Koreksi ini sudah diputuskan                                              | Approve, reject or cancel of a non-pending correction                                |
| `self-approval`              | 403    | Koreksi tidak dapat disetujui oleh pengaju                                | Approver is the requester                                                            |
| `line-in-handover`           | 409    | Setoran ini sedang dalam serah terima kas                                 | Approval of a correction for a line in an `open` or `disputed` handover (FR-020)     |
| `savings-not-cleared`        | 409    | Tabungan belum dapat digunakan di sekolah ini                             | Regional clearance absent, stale, unresolved, prohibited or out of scope (FR-023)    |

### Events

Payload field names stay snake_case, matching the existing `DepositCreatedV1`.

| Event                                    | Published when                                   | Payload                           | Consumers                                                                                                                |
| ---------------------------------------- | ------------------------------------------------ | --------------------------------- | ------------------------------------------------------------------------------------------------------------------------ |
| `finance.savings_account_opened`         | An account is opened                             | `SavingsAccountOpenedV1`          | 0014 reports                                                                                                             |
| `finance.savings_account_status_changed` | Freeze, unfreeze or close                        | `SavingsAccountStatusChangedV1`   | 0013 (refuses outgoing on frozen), 0014                                                                                  |
| `finance.deposit_created` (exists)       | A collective or teller deposit commits           | `DepositCreatedV1` (fields added) | none in the Pilot (receipt email deferred)                                                                               |
| `finance.deposit_credited`               | A handover's pending lines are credited (FR-025) | `DepositCreditedV1`               | none in the Pilot: the guardian credit notice is deferred until 0015 covers guardian messages, and 0014 reads the tables |
| `finance.deposit_correction_requested`   | A correction is requested                        | `DepositCorrectionRequestedV1`    | 0015 (principal inbox notice)                                                                                            |
| `finance.deposit_correction_decided`     | Approved, rejected or cancelled                  | `DepositCorrectionDecidedV1`      | 0015: the requester                                                                                                      |
| `finance.regional_check_recorded`        | A regional check is recorded                     | `RegionalCheckRecordedV1`         | none in the Pilot. 0006 uses the activation guard synchronously.                                                         |

Consumed with `event.Once`: `roster.enrolment_changed` (0007) opens the account (FR-001). On `finance.deposit_corrected` (0012), finance issues one replacement guardian receipt for the original `deposit_line_id` with `new_amount` and `balance_after`. It uses the event business date and handover correction ID, allocates a new receipt number through 0010, and keeps the original receipt.

```yaml
components:
  schemas:
    SavingsAccountOpenedV1:
      type: object
      required: [schema_version, account_id, student_id, unit_id, opened_on]
      properties:
        schema_version: { type: integer, const: 1 }
        account_id: { type: string, format: uuid }
        student_id: { type: string, format: uuid }
        unit_id: { type: string, format: uuid }
        opened_on: { type: string, format: date }
    SavingsAccountStatusChangedV1:
      type: object
      required: [schema_version, account_id, unit_id, from, to, changed_by]
      properties:
        schema_version: { type: integer, const: 1 }
        account_id: { type: string, format: uuid }
        unit_id: { type: string, format: uuid }
        from: { type: string, enum: [active, frozen, closed] }
        to: { type: string, enum: [active, frozen, closed] }
        changed_by: { type: string, format: uuid }
    DepositCreatedV1:
      type: object
      required: [schema_version, batch_id, total, count]
      properties:
        schema_version: { type: integer, const: 1 }
        batch_id: { type: string, format: uuid }
        total: { type: integer, format: int64, minimum: 1 }
        count: { type: integer, minimum: 1, maximum: 60 }
        unit_id: { type: string, format: uuid }
        channel: { type: string, enum: [collective, teller] }
        posted_on: { type: string, format: date }
        recorded_by: { type: string, format: uuid }
        class_group_id: { type: string, format: uuid }
        lines:
          type: array
          maxItems: 60
          items:
            type: object
            required: [line_id, account_id, student_id, amount, receipt_id]
            properties:
              line_id: { type: string, format: uuid }
              account_id: { type: string, format: uuid }
              student_id: { type: string, format: uuid }
              amount: { type: integer, format: int64, minimum: 1 }
              receipt_id: { type: string, format: uuid }
    DepositCreditedV1:
      type: object
      required:
        [
          schema_version,
          unit_id,
          account_id,
          journal_id,
          handover_id,
          amount,
          balance_after,
          line_ids,
        ]
      properties:
        schema_version: { type: integer, const: 1 }
        unit_id: { type: string, format: uuid }
        account_id: { type: string, format: uuid }
        journal_id: { type: string, format: uuid }
        handover_id: { type: string, format: uuid }
        amount:
          type: integer
          format: int64
          minimum: 0
          description: Sum of the lines' effective amounts (BR-011).
        balance_after: { type: integer, format: int64, minimum: 0 }
        line_ids:
          type: array
          minItems: 1
          maxItems: 200
          items: { type: string, format: uuid }
    DepositCorrectionRequestedV1:
      type: object
      required: [schema_version, correction_id, unit_id, deposit_line_id, account_id, requested_by]
      properties:
        schema_version: { type: integer, const: 1 }
        correction_id: { type: string, format: uuid }
        unit_id: { type: string, format: uuid }
        deposit_line_id: { type: string, format: uuid }
        account_id: { type: string, format: uuid }
        original_amount: { type: integer, format: int64 }
        corrected_amount: { type: integer, format: int64 }
        requested_by: { type: string, format: uuid }
    DepositCorrectionDecidedV1:
      type: object
      required: [requested_by, schema_version, correction_id, unit_id, status, decided_by]
      properties:
        requested_by: { type: string, format: uuid }
        schema_version: { type: integer, const: 1 }
        correction_id: { type: string, format: uuid }
        unit_id: { type: string, format: uuid }
        status: { type: string, enum: [approved, rejected, cancelled] }
        decided_by: { type: string, format: uuid }
        reversal_journal_id:
          { type: string, format: uuid, description: Set for a pending line (FR-026). }
        adjustment_journal_id:
          { type: string, format: uuid, description: Set for a credited line (FR-027). }
        receipt_id: { type: string, format: uuid }
    RegionalCheckRecordedV1:
      type: object
      required: [schema_version, check_id, unit_id, outcome, checked_on]
      properties:
        schema_version: { type: integer, const: 1 }
        check_id: { type: string, format: uuid }
        unit_id: { type: string, format: uuid }
        outcome: { type: string, enum: [no_ban_found, ban_found, unresolved] }
        checked_on: { type: string, format: date }
```

### Module contracts

Finance adds to `contract.go` (the existing `SavingsBalance` stays):

```go
// Posting dates for savings come from the PostingCalendar declared in 0012.
type SavingsAccountInfo struct {
	AccountID       value.ID
	StudentID       value.ID
	LedgerAccountID value.ID
	Status          string // active, frozen, closed
	Balance         value.Rupiah
}

// SavingsAccountOf is used by 0013 and 0029 to find and check an account before moving money.
SavingsAccountOf(ctx context.Context, student value.ID) (SavingsAccountInfo, error) // ErrNoSavingsAccount
// RegionalClearance returns the latest eligible check ID for the authorised unit on the given date.
RegionalClearance(ctx context.Context, unit value.ID, on value.Date) (value.ID, error) // ErrSavingsNotCleared
// SavingsCleared delegates to RegionalClearance for today. A blocked check returns false.
SavingsCleared(ctx context.Context, unit value.ID) (bool, error)
```

Finance provides to 0006 an activation gate for module `finance` that returns an error unless `SavingsCleared` is
true; 0006 defines the gate type (`entitlement.ActivationGuard`) and calls every gate before activating a module.

Consumed:

- `access.Can` and `access.ClassGroupsOf` (0005); the actor's StaffID from 0005's request actor
  (`access.CurrentStaff(ctx) (StaffID, error)`).
- `people.Student`, and a batch `people.StudentsByIDs(ctx, []StudentID) ([]StudentInfo, error)` (for
  lists of up to 200); `people.Staff` for the recorder's name on receipts (0007).
- `roster.ClassNames.ClassName` (the recorded class label for a receipt), `roster.ClassGroupOf`, `roster.StudentsIn` (returning students in name order, then ID), `roster.CurrentSemester`
  (0007).
- `setting.Policy(ctx, key, on, &out)` (0010): `finance.collection_channels` and `finance.receipt_channels` use
  `[]string`. `finance.deposit_line_max_amount` uses `setting.AmountLimit` and caps each deposit line.
  `setting.NextNumber(ctx, tx, "finance.receipt", on)` numbers each guardian receipt.
- `org.Letterhead` (0004); `document.RenderPDF` with templates `finance.receipt_slip`, `finance.receipt_sheet`,
  `finance.passbook`, `finance.card_sheet`; `document.ClaimUpload(ctx, tx, &unit, uploadID, "finance.regional_check")` for regional check evidence.
- `entitlement.Check(ctx, "finance", write)` (0006); `audit.Record`, `audit.RecordRead` (0009).
- The ledger `Book` (0011): `EnsureAccount`, `Post`, `Reverse(ctx, tx, id, reason, on, ledger.Approval)`, `Account`, `Movements`, `Balance`.
- `finance.PostingCalendar.PostingDate(ctx, tx)` (0012) supplies the posting date for deposits and corrections in their write transaction.

### Later-release module contracts

Each declaration applies starting with the indicated release and remains subject to that release’s activation and scope checks.

#### Release v0.3.0, for 0020

**Optional settled Savings funding.** `SavingsTopUpTarget(ctx context.Context, tx pgx.Tx, accountID value.ID) (SavingsTopUpTarget, error)` and
`PostSettledSavingsTopUp(ctx context.Context, tx pgx.Tx, in SettledSavingsTopUp) (SettledSavingsReceipt, error)`.
Target returns its pupil ID and verifies unit, registered enrolment, regional clearance, savings entitlement,
current account state and no open payout/closure. Input carries source capture ID, account ID, settled day,
full settled principal, and scoped savings suspense account. Credit the existing savings liability exactly
once and return receipt, journal and posting day through Savings' ordinary receipt process.

#### Release v0.4.0, for 0027

**Savings record search.**

```go
SearchRecords(ctx context.Context, q SearchQuery) ([]Hit, error)
```

Register `savings_receipt` for numbered Savings receipts and `savings_deposit` for committed deposits. Apply the owner read and relation checks before limiting. Preserve numbered receipt and reversal semantics. Use `value.Rupiah` for amounts. Implement the exact 0027 provider interface and register at composition using the `kernel/discovery` types defined in 0027.

## Data

All tables in schema `finance`, with `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`, `ENABLE` and `FORCE ROW
LEVEL SECURITY`, the tenancy policy of finance's existing tables, and grants to `cendekia_app` as listed. Foreign keys
to another finance table include `unit_id`. Ledger tables are 0011's.

| Table                     | Columns (beyond `id uuid PK`, `unit_id`)                                                                                                                                                                                                                                                                                                                                                                            | Constraints and indexes                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Grants                                                                                                                                                           |
| ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `savings_account` (alter) | add `ledger_account_id uuid NOT NULL`, `status text NOT NULL DEFAULT 'active'`, `frozen_reason text`, `opened_on date NOT NULL`, `closed_on date`, `version integer NOT NULL DEFAULT 1`; `balance` dropped in v0.2.x (0011 plan)                                                                                                                                                                                    | `status IN ('active','frozen','closed')`; `(status='frozen') = (frozen_reason IS NOT NULL)`; `(status='closed') = (closed_on IS NOT NULL)`; existing `UNIQUE (unit_id, student_id)`; FK `(unit_id, ledger_account_id)` → `ledger_account`                                                                                                                                                                                                                                            | `SELECT, INSERT, UPDATE (status, frozen_reason, closed_on, version)`                                                                                             |
| `savings_card`            | `account_id uuid NOT NULL`, `code text NOT NULL`, `status text NOT NULL DEFAULT 'active'`, `issued_at timestamptz NOT NULL`, `blocked_at timestamptz`, `blocked_reason text`, `version integer NOT NULL DEFAULT 1`                                                                                                                                                                                                  | `code ~ '^[A-Z2-7]{26}$'`, `UNIQUE (code)`; unique partial index `(account_id) WHERE status = 'active'`; `blocked_reason IN ('lost','damaged','misuse','replaced')`                                                                                                                                                                                                                                                                                                                  | `SELECT, INSERT, UPDATE (status, blocked_at, blocked_reason, version)`                                                                                           |
| `deposit`                 | `channel text NOT NULL`, `class_group_id uuid`, `recorded_by uuid NOT NULL`, `posted_on date NOT NULL`, `total bigint NOT NULL`, `line_count smallint NOT NULL`, `note text`, `created_at timestamptz NOT NULL DEFAULT now()`                                                                                                                                                                                       | `channel IN ('collective','teller')`; `channel <> 'collective' OR class_group_id IS NOT NULL` (a collective deposit requires a class group; a teller deposit may omit it); `total > 0`; `line_count BETWEEN 1 AND 60`; index `(unit_id, posted_on DESC, id DESC)`                                                                                                                                                                                                                    | `SELECT, INSERT`                                                                                                                                                 |
| `deposit_line`            | `deposit_id uuid NOT NULL`, `account_id uuid NOT NULL`, `amount bigint NOT NULL`, `journal_id uuid NOT NULL`, `suggested_amount bigint`, `suggestion_basis text NOT NULL`, `correction_id uuid`, `status text NOT NULL DEFAULT 'pending'`, `handover_id uuid`, `credit_journal_id uuid` (F5)                                                                                                                        | `amount BETWEEN 1 AND 100000000`; `UNIQUE (deposit_id, account_id)`; `UNIQUE (unit_id, journal_id)`; index `(account_id)`; `status IN ('pending','credited','voided','corrected')`; `(status IN ('credited','corrected')) = (credit_journal_id IS NOT NULL)`; partial index `(account_id) WHERE status = 'pending'`; a trigger allows status only `pending` to `credited` or `voided` and `credited` to `corrected`, and `handover_id` to change only while the line stays `pending` | `SELECT, INSERT, UPDATE (status, handover_id, credit_journal_id)`                                                                                                |
| `receipt`                 | `number text NOT NULL`, `kind text NOT NULL`, `deposit_line_id uuid NOT NULL`, `correction_id uuid`, `handover_correction_id uuid`, `account_id uuid NOT NULL`, `amount bigint NOT NULL`, `balance_after bigint NOT NULL`, `line_status text`, `pending_amount bigint`, `issued_on date NOT NULL`, `created_at timestamptz NOT NULL DEFAULT now()`                                                                  | `UNIQUE (unit_id, number)`; `kind IN ('deposit','correction')`; `(kind = 'deposit') = (line_status IS NOT NULL)` and `(line_status IS NULL) = (pending_amount IS NULL)`, `pending_amount >= 0`; A correction receipt references exactly one correction (deposit or handover). Other receipts reference neither. Unique partial index on `(unit_id, handover_correction_id)` for handover corrections; index `(account_id, issued_on DESC, id DESC)`                                  | `SELECT, INSERT`                                                                                                                                                 |
| `deposit_correction`      | `deposit_line_id uuid NOT NULL`, `reason text NOT NULL`, `corrected_amount bigint`, `status text NOT NULL DEFAULT 'pending'`, `requested_by uuid NOT NULL`, `requested_at timestamptz NOT NULL`, `decided_by uuid`, `decided_at timestamptz`, `decision_reason text`, `reversal_journal_id uuid`, `adjustment_journal_id uuid`, `replacement_line_id uuid`, `receipt_id uuid`, `version integer NOT NULL DEFAULT 1` | `status IN ('pending','approved','rejected','cancelled')`; unique partial index `(deposit_line_id) WHERE status = 'pending'`; `decided_by IS DISTINCT FROM requested_by OR status = 'cancelled'`; an `approved` row has exactly one of `reversal_journal_id` (FR-026) and `adjustment_journal_id` (FR-027); a trigger refuses any update of a row whose status is not `pending`                                                                                                      | `SELECT, INSERT, UPDATE (status, decided_by, decided_at, decision_reason, reversal_journal_id, adjustment_journal_id, replacement_line_id, receipt_id, version)` |
| `regional_check`          | `checked_on date NOT NULL`, `review_by date NOT NULL`, `region text NOT NULL`, `authority text NOT NULL`, `scope text NOT NULL`, `outcome text NOT NULL`, `sources text NOT NULL`, `evidence_upload_id uuid`, `recorded_by uuid NOT NULL`, `recorded_at timestamptz NOT NULL DEFAULT now()`                                                                                                                         | `outcome IN ('no_ban_found','ban_found','unresolved')` and `review_by > checked_on`; index `(unit_id, checked_on DESC, id DESC)`                                                                                                                                                                                                                                                                                                                                                     | `SELECT, INSERT`                                                                                                                                                 |

`deposit`, `receipt` and `regional_check` get the append-only triggers of 0011. `deposit_line` gets a trigger that
refuses DELETE and any UPDATE except `pending` to `credited` (which sets `credit_journal_id`), `pending` to `voided`
(which leaves it unset), `credited` to `corrected`, and setting or clearing `handover_id` while the line stays `pending` (attached by 0012 FR-005, released by
FR-014); the finance role has UPDATE on those three columns only. The existing
`idempotency` table keeps money keys for good (conventions). Migrations: `savings_on_ledger` (with 0011's
backfill: each existing account becomes `active` with `opened_on` = its `created_at` day) and `collection` for the
other tables, numbered at merge after `0006_savings_entry_batch_idx` and `0007_ledger`. The dedicated console role has role-bound SELECT and INSERT policies on `regional_check` only. The finance console operation validates the target unit and supplies it explicitly.

Check currency. Use the latest recorded applicable decision for the unit with no fallback to an older eligible
one after a refusal. Re-evaluate on each new savings write and for the requested activation date using the same
`RegionalClearance` function. Compare the reviewed jurisdiction and scope with current unit facts. When support
learns of a change to authority or local rules, append an `unresolved` decision immediately pending recheck.
Apply this guard to new savings writes in 0001, 0012 and 0013. Evidence retention and authorised read-only reports
continue. Save the review date, evidence and reviewer on each decision; never change earlier decisions.

### Existing savings tables

This is the complete storage layout during the v0.2.0 ledger migration. Backfill the ledger account before
requiring it. Remove the legacy balance and entry table in v0.2.x under 0011’s contract step.

```sql
CREATE TABLE finance.savings_account (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id uuid NOT NULL,
    balance bigint NOT NULL DEFAULT 0 CHECK (balance >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    ledger_account_id uuid NOT NULL,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','frozen','closed')),
    frozen_reason text,
    opened_on date NOT NULL,
    closed_on date,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, student_id),
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, ledger_account_id) REFERENCES finance.ledger_account (unit_id, id),
    CHECK ((status = 'frozen') = (frozen_reason IS NOT NULL)),
    CHECK ((status = 'closed') = (closed_on IS NOT NULL))
);
CREATE TABLE finance.savings_entry (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    account_id uuid NOT NULL,
    batch_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('deposit','debit','correction')),
    amount bigint NOT NULL CHECK (amount <> 0),
    note text CHECK (length(note) <= 200),
    created_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (unit_id, account_id) REFERENCES finance.savings_account (unit_id, id)
);
CREATE INDEX savings_entry_account_idx ON finance.savings_entry (account_id, created_at);
```

Enable and force RLS with the tenant policy on both tables (current or readable-unit reads, current-unit
writes). Grant `SELECT, INSERT` and UPDATE of status, frozen reason, close date and version on `savings_account`
to `cendekia_app`. The backfill uses the migration role. Legacy entries use the append-only trigger and tolerate
no update, delete or truncate. The application’s INSERT grant on them is revoked at engine cutover.

### Module-local delivery and replay

The layouts below apply to the module-local tables declared in 0006, 0007, 0008, 0009, 0010 and 0015.
Each table stays in the declaring schema. A module creates only the tables its own Data section names.
Delivery identifies an event by its ID and envelope and keeps the consumer’s once key independent of the
publisher schema. Use the outbox name in the event envelope without translating it.

```sql
CREATE TABLE outbox (
    id uuid PRIMARY KEY,
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 120),
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    occurred_at timestamptz NOT NULL,
    payload jsonb NOT NULL,
    published_at timestamptz
);
CREATE INDEX outbox_unpublished_idx ON outbox (occurred_at, id) WHERE published_at IS NULL;

CREATE TABLE inbox (
    event_id uuid NOT NULL,
    handler text NOT NULL CHECK (length(handler) BETWEEN 1 AND 120),
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    processed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id, handler)
);
CREATE INDEX inbox_unit_processed_idx ON inbox (unit_id, processed_at);

CREATE TABLE idempotency (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    key text NOT NULL CHECK (key ~ '^[A-Za-z0-9_-]{1,64}$'),
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    response jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (unit_id, key)
);
```

Enable and force RLS on all three tables. Use the current-unit-only policy for all app reads and writes.
Grant `SELECT, INSERT` to `cendekia_app`. Give the relay role `SELECT, UPDATE (published_at)` on the outbox
and a role-specific all-unit policy. Relay updates only publication state. The inbox is append-only. Where
the owner specifies seven-day replay retention, index `created_at` and grant cleanup through the migration
owner’s restricted retention routine. The ordinary application role cannot delete keys.

During the migration window the finance replay table has the following final expanded shape.

```sql
CREATE TABLE finance.idempotency (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    key text NOT NULL CHECK (key ~ '^[A-Za-z0-9_-]{1,64}$'),
    batch_id uuid,
    request_hash bytea CHECK (octet_length(request_hash) = 32),
    response jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (unit_id, key),
    CHECK ((request_hash IS NULL) = (response IS NULL)),
    CHECK (request_hash IS NOT NULL OR batch_id IS NOT NULL)
);
```

Old rows may retain the legacy batch while both replay fields are null. They remain valid only for legacy batch
replay and cannot authorise replay of a different operation. New rows include both replay fields.
Request fingerprints incorporate the authenticated caller and operation with the canonical request. Before
returning a replayed response, enforce the current scope and operation permission. Use the canonical replay
policy and grants. Keep money keys indefinitely.
`billing.console_idempotency` in 0002 and console-scoped `entitlement.idempotency` in 0006 have their own
dedicated actor or subject key and no tenant default.

## Behaviour

### Account states

```mermaid
stateDiagram-v2
    [*] --> active: opened (FR-001, FR-002)
    active --> frozen: freeze with reason (treasurer, principal)
    frozen --> active: unfreeze (principal)
    active --> closed: close at balance 0 (treasurer)
    frozen --> closed: close at balance 0 (treasurer)
    closed --> [*]
```

Closing also closes the ledger account and blocks the active card.

### Correction states

```mermaid
stateDiagram-v2
    [*] --> pending: requested (FR-018)
    pending --> approved: principal, not the requester (FR-019)
    pending --> rejected: principal with reason (FR-021)
    pending --> cancelled: requester (FR-021)
```

On approval, in one transaction, first take the ledger locks in the order of Ledger lock order (the recorder's custody
account first, the lock a handover takes first, 0012 FR-005), then lock the line (`FOR UPDATE`), refuse it under FR-020, and resolve `on` with
`PostingCalendar.PostingDate(ctx, tx)`. For a `pending` line (FR-026), call `Reverse(ctx, tx, originalJournalID,
reason, on, ledger.Approval{CorrectionID, RequestedBy, ApprovedBy})`; if `correctedAmount` is set, record a replacement
`pending` line and `Post` its journal (source `finance.deposit_correction`, `source_ref` = the new line ID) debiting
the original recorder's `custody_cash` and crediting `deposit_clearing`. For a `credited` line (FR-027), `Post` one
journal (source `finance.deposit_correction`, `source_ref` = the correction ID) for the difference between the
student's `student_savings` and the safe's `custody_cash`, and set the line `corrected`. Then issue one `correction`
receipt whose amount is the net change; audit; publish the decided event. The slip is printed for the guardian like a deposit slip.

### Deposit suggestion rule (FR-014)

For the open day `d` and weekday `w = d.Weekday()`, per account: take the student's last 4 non-reversed deposit lines
dated on weekday `w` before `d`, any channel. If there are 1–4, suggest their median. Otherwise take the class group's
non-reversed lines on the last 4 days with weekday `w` that had deposits for the class and suggest their median; with
none, no suggestion (`basis: none`). The median of an even count is the lower of the two middle values, so a suggestion
is always an amount someone deposited. Teller suggestions use the student rule and then `none`.

### Deposit flow

Within one transaction scoped to the unit: check entitlement, `SavingsCleared`, channel policy, permission and
relation; claim the idempotency key; for each line check the account is `active` or `frozen` and its student enrolled
(class group of the open day for collective); `EnsureAccount(custody_cash, staff, recorder)`; take the ledger locks in
the order below; `Post` one journal per line;
insert deposit, lines and receipts (numbers from `setting.NextNumber`); audit each line with the suggestion; publish
`finance.deposit_created`. Feature flag `finance.teller_deposit` hides and refuses the teller channel until it is on.
A teller deposit without a placement stores NULL for the class ID and name. The unit report counts each credited
movement once under the posting-day placement, or under "Tanpa kelas" when there is none. A classless receipt is
outside every homeroom teacher's own-class scope.

### Ledger lock order

Every transaction that posts between a recorder's `custody_cash` and `deposit_clearing` (a deposit, a handover count
or resolve that credits lines, a correction of a `pending` line) takes its ledger account row locks
(`FOR NO KEY UPDATE`) before its first `Post` or `Reverse`, in one order: the recorder's `custody_cash` first, then
every other ledger account the transaction will post to (`deposit_clearing`, the safe, the students) in ascending
`id` order. The engine's own locks then find the rows held (0011 FR-012). A deposit and a correction from the same
recorder wait on the custody row and never hold `deposit_clearing` against each other, and a handover that posts
several journals never takes a student row after `deposit_clearing` that a deposit holds before it.

## Threat model

| Asset                         | Actor                                                       | Abuse case                                      | Control                                                                                                                |
| ----------------------------- | ----------------------------------------------------------- | ----------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| Cash handed over by guardians | Homeroom teacher, teller                                    | Records less than collected                     | Receipt slip per line with number and amount (FR-016); reprints marked (FR-017)                                        |
| Deposit records               | Staff member                                                | Edits or deletes a deposit afterwards           | Append-only tables and ledger (BR-007); correction only with principal approval (FR-019)                               |
| Deposit records               | Requester                                                   | Approves their own correction                   | `self-approval` (FR-020); DB check `decided_by` differs from `requested_by`                                            |
| Students' balances and names  | Homeroom teacher                                            | Reads or deposits for another class             | Relation in permission check (FR-011, BR-006)                                                                          |
| Unit isolation                | Staff of unit A                                             | Uses an account ID of unit B                    | RLS; such IDs read as absent: `404` or `student-not-in-class`                                                          |
| Card                          | Anyone holding a lost card                                  | Opens a student's account at the teller         | Card shows only the account, never moves money out; block (FR-007); random code (BR-008)                               |
| Children's personal data      | Anyone reading QR codes                                     | Learns NISN or other identifiers                | QR holds only the random code (BR-008)                                                                                 |
| Lawfulness of the program     | Cendekia, the foundation                                    | Savings operate where a regional rule bans them | Regional check gate (FR-023)                                                                                           |
| Program character             | Product changes                                             | Interest, fees or loans creep in                | BR-002 with a test over the operation list and ledger kinds                                                            |
| Duplicate money               | Client retry, double tap                                    | A deposit recorded twice                        | Idempotency key kept for good (FR-013); ledger source uniqueness (0011/FR-004)                                         |
| Evidence and scope            | Earlier approval reused after a rule or jurisdiction change | Staff                                           | The latest current approval for the exact scope is required. An unresolved recheck blocks writes immediately (FR-023). |

## Acceptance Criteria

### AC-001: C1 happy path: an enrolled student gets one account

Covers: FR-001, BR-001
Given a student enrolled into class 7A of the MTs with no account, when `roster.enrolment_changed` is delivered twice,
then exactly one `active` account and one `student_savings` ledger account exist and one `finance.savings_account_opened`
is published.

### AC-002: C2 validation: accounts only for registered students

Covers: FR-002, BR-003
Given a staff member's ID, a student of another unit and a student with an account, when a treasurer calls
`createSavingsAccount` for each, then the first two return `422 student-not-registered` and the third `409
account-exists`, and no account is created.

### AC-003: C1 happy path: freeze, unfreeze and close

Covers: FR-003, BR-005
Given an active account with balance Rp0, when a treasurer freezes it with a reason, a principal unfreezes it, and a
treasurer closes it, each with the current `If-Match`, then each returns the new status and version, closing blocks
its card, and a status-changed event is published for each.

### AC-004: C3 permission: unfreeze is the principal's and close needs zero

Covers: FR-003
Given a frozen account with balance Rp5.000, when a treasurer unfreezes it, then `403 forbidden`; when a treasurer
closes it, then `409 account-not-empty`; when a principal closes a closed account, then `409 invalid-status`; with a
stale `If-Match`, then `412 version-conflict`.

### AC-005: C11 reports: balance and history match the ledger

Covers: FR-004
Given an account with three deposits and one approved correction, when a treasurer opens it and lists its movements,
then the balance equals the ledger balance, four movements return newest first with kind, channel, staff name, signed
amount, balance after and receipt number.

### AC-006: C3 permission: a homeroom teacher sees only their class

Covers: FR-004, BR-006
Given teacher T of 7A, when T lists accounts without filter, then only 7A's accounts return; when T gets an account of
7B, then `404 not-found`; when a board member gets it, then 200, and any write by the board returns `403 forbidden`.

### AC-007: C4 tenancy: another unit's account is invisible

Covers: BR-006, FR-004
Given an account in the MI, when a treasurer of the MTs gets it with the MTs unit header, then `404 not-found`; with a
forged MI header, then `403 no-membership`.

### AC-008: C11 reports: passbook PDF

Covers: FR-005, NFR-002
Given an account with 200 movements in 2027, when a treasurer requests the passbook for 2027-01-01 to 2027-12-31, then
a PDF returns within 2 seconds with letterhead, opening balance, every movement and closing balance equal to the
ledger. A range of 367 days returns `422 range-too-long`. More than 1,000 movements returns the same problem with
"Lebih dari 1.000 transaksi. Pilih rentang tanggal yang lebih pendek."

### AC-009: C1 happy path: issuing a card replaces the old one

Covers: FR-006, BR-008
Given an account with an active card, when a treasurer issues a new card, then a card with a 26-character code returns,
the old card is `blocked` with reason `replaced`, and the code matches no NISN, NIS or name of the student.

### AC-010: C2 validation: a blocked card shows its state and blocks only itself

Covers: FR-007
Given a blocked card of an account with balance Rp20.000, when a teller lists accounts by its code, then the account
returns with `card.status` `blocked` and the screen shows "Kartu diblokir. Saldo tetap aman."; when the teller deposits
naming that card, then `409 card-blocked`; the balance stays Rp20.000; a deposit chosen by name without the card
succeeds.

### AC-011: C1 happy path: card sheet for a class

Covers: FR-008
Given 7A with 30 students holding active cards, when a treasurer requests the card sheet, then a PDF with 30 cards
returns, each QR decoding to `CDK1:` and that card's code only.

### AC-012: C6 money: channel policy refuses a disabled channel

Covers: FR-009
Given the TK's policy `{collective: false, teller: true}`, when a homeroom teacher of the TK submits a collective
deposit, then `422 channel-not-enabled` and nothing is recorded; a teller deposit succeeds.

### AC-013: C1 happy path: collective deposit with suggestions and receipts

Covers: FR-010, FR-014, FR-016
Also shows: UX-001.
Given 7A where student S deposited Rp5.000, Rp7.000, Rp5.000 and Rp10.000 on the last four Mondays, when teacher T opens
the form on a Monday, then S's suggestion is Rp5.000 (`student_weekday_median`); when T submits 30 lines, then 30
journals dated on the open day debit T's custody cash and credit each student, 30 receipts with consecutive unit
numbers exist, and the response lists each line's receipt number.

### AC-014: C2 validation: malformed or foreign lines are refused

Covers: FR-011, BR-004
Given teacher T of 7A, when T submits a line with amount 0, a line with amount Rp100.000.001, 61 lines, a line for a
7B student, and a deposit naming 7B's class group, then the first three return `422 validation-failed`, the fourth
`422 student-not-in-class` with the line's location, the fifth `403 forbidden`, and nothing is recorded.

### AC-015: C1 happy path: teller deposit

Covers: FR-012, FR-016
Given a teller and a TK student's active account, when the teller deposits Rp10.000 after scanning the card, then one
journal debits the teller's custody cash and credits the student, and one receipt with balance after returns.

### AC-016: C5 concurrency: a retried deposit records once

Covers: FR-013
Given a collective deposit submitted with key K, when the client resends the same body with K, then the first response
returns with `Idempotent-Replayed: true` and the balances change once; with K and a different amount, then `422
idempotency-key-reused`.

### AC-017: C7 audit: the audit marks saved-equals-suggestion

Covers: FR-015, BR-009
Given suggestions Rp5.000 for S1 and Rp3.000 for S2, when T saves Rp5.000 for S1 and Rp4.000 for S2, then each line's
audit entry holds actor, role, unit, source, the suggestion and `equals_suggestion` true for S1 and false for S2; the
event payload holds no names.

### AC-018: C10 weak network: a deposit survives a dropped connection

Covers: FR-013
Also shows: UX-002.
Given T entering 30 amounts with the connection dropping before submit, when T submits, then the screen shows "Belum
terkirim, tersimpan di perangkat"; after reloading the page the amounts are still there; when the connection returns,
then the deposit is sent once with the same key.

### AC-019: C8 notice: the guardian's slip and reprints

Covers: FR-016, FR-017
Also shows: UX-004.
Given a recorded collective deposit of 30 lines, when T prints its receipts, then an A4 PDF with 8 slips per page shows
number, student, class, amount, day, channel, staff member and balance after; a second print shows "SALINAN" on each
slip and is logged as a read.

### AC-020: C1 happy path: a deposit correction is requested and approved

Covers: FR-018, FR-019
Given a line of Rp50.000 recorded for S by T, when T requests a correction to Rp5.000 with reason "Salah ketik nominal"
and the principal approves it, then the line's journal is reversed on the open day, a replacement journal of Rp5.000
is posted, a correction receipt with net change −Rp45.000 is issued, and the correction is `approved`.

### AC-021: C3 permission: corrections need a different principal

Covers: FR-020, FR-018
Given a pending correction requested by the principal acting as treasurer, when the same principal approves it, then
`403 self-approval`; when a treasurer approves any correction, then `403 forbidden`; a reason of 5 characters is
refused with `422 validation-failed`; a second pending request for the line returns `409 correction-pending`.

### AC-022: C6 money: a correction cannot overdraw or repeat

Covers: FR-020
Given a credited line of Rp50.000 for S whose balance is now Rp10.000, when a correction removing the line is approved, then
`422 insufficient-balance` and nothing changes; given an approved correction, a new request for the same line returns
`409 already-reversed`.

### AC-023: C1 happy path: reject and cancel leave money untouched

Covers: FR-021
Given two pending corrections, when the principal rejects one with a reason and the requester cancels the other, then
both close with no ledger change, and approving either afterwards returns `409 correction-not-pending`.

### AC-024: C3 permission: regional check by Cendekia staff only

Covers: FR-022
Given a console staff member, when they record a `no_ban_found` check for the MTs with authority, review date, sources, scope and region "Kabupaten
Cirebon", then it is stored with them as recorder and audited; a school principal calling the same path gets `403
forbidden`; sources of 10 characters return `422 validation-failed`.

### AC-025: C9 entitlement: savings stay closed until the region is cleared

Covers: FR-023
Given a unit with no regional check, when a teller deposits, then `409 savings-not-cleared`, and activating `finance`
for the unit is refused by the gate; after a `no_ban_found` check both succeed; after a later `ban_found` check new
deposits are refused again while reads still work.

### AC-026: C9 entitlement: off hides, lapsed reads

Covers: FR-024
Given the MTs with `finance` off, when any savings operation is called, then `403 module-not-active` and the menu has no
savings item; with `finance` lapsed, account reads return 200 and a deposit returns `403 module-read-only`.

### AC-027: C6 money: no interest, fees or loans anywhere

Covers: BR-002
Given the generated finance operation list, the policy keys and the ledger kinds, when the backend tests run, then no
operation ID, path, policy key or kind matches interest, profit share, fee, loan, bunga, bagi hasil, biaya admin or
pinjaman, and savings ledger postings come only from the sources listed in 0011 and 0013/0029.

### AC-028: C1 happy path: deposit latency

Covers: NFR-001
Given staging seeded to the Pilot's volume, when 200 collective deposits of 60 lines are submitted, then the 95th
percentile response time is at most 1 second.

### AC-029: C12 usability: works on a small phone

Covers: NFR-003
Also shows: UX-003, UX-005.
Given a 360 px wide screen, keyboard only and a screen reader, when a teacher enters a class deposit and a teller scans
a card, then every field and action is reachable, labelled in Indonesian, and states are not shown by colour alone.

### AC-030: C4 tenancy: new tables isolate units

Covers: BR-007, BR-006
Given rows in every new table for two units, when the isolation test reads and writes each table with the other unit's
scope, then it reads none and every write is refused; `UPDATE` and `DELETE` on deposits, lines, receipts and regional
checks fail for every role.

### AC-032: C6 money: a deposit stays pending until the treasurer's count

Covers: FR-010, FR-012, FR-016, FR-025, BR-010
Given an account with balance Rp10.000, when a homeroom teacher records Rp5.000 for it, then the receipt shows
"Menunggu dihitung bendahara", balance Rp10.000 and pending Rp5.000, the account shows balance Rp10.000 and pending
Rp5.000, and the unit's `deposit_clearing` holds Rp5.000. When the teacher hands over and a treasurer counts Rp5.000,
then one journal credits the student, the balance is Rp15.000, pending Rp0, the line is `credited`,
`deposit_clearing` is back to Rp0 and `finance.deposit_credited` is published once. A withdrawal of Rp12.000 before
the count is refused with `insufficient-balance`.

### AC-033: C6 money: a short count never reduces a student

Covers: FR-025, FR-026, BR-010
Given lines of Rp5.000 and Rp3.000 in one handover, when the count is Rp7.000 and the treasurer resolves it short,
then both students are credited in full (Rp5.000 and Rp3.000), Rp1.000 is booked to the holder's staff receivable,
and every journal balances. Given an approved correction of a `pending` line, the line is `voided`, the student's
balance is unchanged, and a corrected amount becomes a new `pending` line.

### AC-034: C6 money: correcting a credited line moves only the difference

Covers: FR-019, FR-027, BR-010
Given a credited line of Rp5.000 for S, balance Rp15.000, and the safe holding Rp5.000, when a correction to Rp3.000 is
approved, then one journal debits S by Rp2.000 and credits the safe by Rp2.000, `deposit_clearing` is unchanged, the
line is `corrected`, S's balance is Rp13.000, and the correction receipt shows −Rp2.000. A second correction of the line
returns `409 already-reversed`; with the safe holding Rp1.000 the first returns `422 insufficient-cash` and nothing
changes.

### AC-035: C6 money: pending lines block close and handover corrections

Covers: FR-003, FR-004, FR-016, FR-020, BR-011
Given an account with balance Rp0 and a `pending` line of Rp5.000, when a treasurer closes it, then `409
deposit-pending`. Given the line is in a `disputed` handover, when a correction is approved, then `409
line-in-handover` and the request stays pending; when the holder corrects the line to Rp3.000 in the handover (0012
FR-011), then the account shows pending Rp3.000, a reprint of the line's first receipt still shows Rp5.000, and the
handover credits Rp3.000 when it closes.

### AC-031: C9 entitlement: a stale or unresolved check blocks new savings

Covers: FR-022, FR-023
Given a recorded no-ban decision, when its review date passes or the unit changes jurisdiction, then a new deposit or activation is refused. Given a newer unresolved or ban decision, an older eligible record never clears the unit. A current no-ban decision for the unit’s voluntary school-held savings scope returns the exact approval ID.

## Stories

| Story   | Title                                                                       | Delivers                               | Depends on       | Size |
| ------- | --------------------------------------------------------------------------- | -------------------------------------- | ---------------- | ---- |
| ST-12.0 | Contract: account and card operation stubs                                  | Contract                               | ST-11.0          | S    |
| ST-12.1 | Backend: one account per student, statuses                                  | AC-001, AC-002, AC-003, AC-004, AC-030 | ST-12.0, ST-11.5 | M    |
| ST-12.2 | Backend: balance, history and lists                                         | AC-005, AC-006, AC-007                 | ST-12.1          | M    |
| ST-12.3 | Backend: passbook PDF                                                       | AC-008                                 | ST-12.2          | S    |
| ST-12.4 | Backend: student card QR, block, card sheet                                 | AC-009, AC-010, AC-011                 | ST-12.1          | M    |
| ST-12.5 | Web: account list, detail, history, passbook, status actions                | AC-003, AC-005, AC-006, AC-008         | ST-12.0          | M    |
| ST-12.6 | Web: card issue, block and print                                            | AC-009, AC-011                         | ST-12.0          | S    |
| ST-13.0 | Contract: deposit, suggestion, receipt and correction stubs                 | Contract                               | ST-12.0          | S    |
| ST-13.1 | Backend: collection channels policy and enforcement                         | AC-012                                 | ST-13.0          | S    |
| ST-13.2 | Backend: collective deposit on the ledger with suggestions                  | AC-013, AC-014, AC-016, AC-017, AC-028 | ST-13.0, ST-12.1 | L    |
| ST-13.3 | Backend: teller deposit                                                     | AC-015, AC-010                         | ST-13.2, ST-12.4 | M    |
| ST-13.4 | Backend: receipts and slips                                                 | AC-019                                 | ST-13.2          | M    |
| ST-13.5 | Web: collective deposit form with offline draft                             | AC-013, AC-018, AC-029                 | ST-13.0          | L    |
| ST-13.6 | Web: teller screen with camera scan, receipt printing                       | AC-010, AC-015, AC-019, AC-029         | ST-13.0          | M    |
| ST-13.7 | Backend: deposit corrections with principal approval                        | AC-020, AC-021, AC-022, AC-023         | ST-13.4, ST-11.2 | M    |
| ST-13.8 | Web: correction request and principal inbox                                 | AC-020, AC-021, AC-023                 | ST-13.0          | M    |
| ST-13.9 | Backend: pending lines and credit at the treasurer's count (F5)             | AC-032, AC-033, AC-034, AC-035         | ST-13.2, ST-14.1 | M    |
| ST-18.0 | Contract: regional check console stubs                                      | Contract                               | —                | S    |
| ST-18.1 | Backend: savings rules enforced (no interest, fees, loans; registered only) | AC-027, AC-026                         | ST-12.1          | S    |
| ST-18.2 | Backend: regional check, savings gate and activation gate                   | AC-024, AC-025, AC-031                 | ST-18.0          | S    |
| ST-18.3 | Web: console regional check form and list                                   | AC-024                                 | ST-18.0          | S    |

## Rollout

- Entitlement `finance` per unit (0006) and the regional check gate; flag `finance.teller_deposit` for the teller
  channel until ST-13.3 and ST-13.6 are done.
- Development, then staging with synthetic data, then production for one unit (the MTs) before the other two.
- Migrations only add until 0011's contract step; rolling back redeploys the previous image.
- Pilot go-live checklist: regional check recorded for each unit, accounts opened from the import (0008), cards printed
  for the TK, channel policy set per unit, staff trained on receipts.

## Open Questions

- [NON-BLOCKING] Canteen and other purposes: does the money go to school revenue or to an outside vendor? Default
  assumed: every purpose is booked as `payable_recipient` and settled out of the safe (0013).
- [NON-BLOCKING] Payout at the Pilot: end of year, before Lebaran or each semester; full balance; cash or transfer?
  Default assumed: dates as policy, built in 0029 (ROADMAP D3).
- [NON-BLOCKING] Do Pilot guardians mostly have smartphones and WhatsApp? Default assumed: printed slips in the Pilot;
  price the WhatsApp Business API before 0015 adds a channel.
- [NON-BLOCKING] Guardian sign-in from v0.4.0: Google and email OTP first; check SMS and WhatsApp OTP pricing before
  phone sign-in (0003, 0025).
- [NON-BLOCKING] Prototype pages not yet reviewed against this spec: approvals, handovers, class-today, operator
  transfers, mock data. Default assumed: reviewed with the school before ST-13.5.
- [NON-BLOCKING] Receipt paper: A4 slips or a 58 mm thermal printer at the TK teller? Default assumed: A4, 8 slips per
  page.
- [NON-BLOCKING] May a substitute or the treasurer record a collective deposit when the homeroom teacher is absent?
  Default assumed: no; the substitute is assigned as homeroom in roster for the day.
- [NON-BLOCKING] Page-load target for the deposit form on low-end Android (NFR-003). Default assumed: set by 0002
  before the commercial launch.

- [NON-BLOCKING] Confirm the unit’s applicable regional authority, rules, scope and evidence before opening savings. Confirm review cadence with that authority. Fee and committee collections belong to EP-26 (v0.3.0) and EP-71 (v1.0.0).

- [NON-BLOCKING] Receipt stamp assessment must be confirmed for each receipt class before introducing stamp status. Lapsed-entitlement payout recovery and unclaimed liability handoff belong to 0029 (v0.5.0).

- [NON-BLOCKING] Release v0.3.0, for 0020. The optional settled savings funding contracts are built with spec 0020.
- [NON-BLOCKING] Release v0.4.0, for 0027. The savings record search contracts are built with spec 0027.

## Changes

- 2026-12-05: rewritten in the spec template for EP-12, EP-13 and EP-18; requirements R4–R11 and R13–R16 moved to the
  specs listed in "Where the earlier requirements went".

- 5 December 2026: aligned with specs 0004, 0005, 0007, 0010, 0011 and 0012 (permissions, setting types, line IDs, posting calendar, reversal and corrected receipts).

- 5 December 2026: closed real-world gaps from external-systems (current jurisdictional clearance, recheck triggers and shared activation gate).

- 5 December 2026: declared full data layouts (existing savings and canonical module-local outbox, inbox and replay storage).

- 6 December 2026: declared contracts requested by later specs (0020, 0027).

- 15 December 2026: a deposit is credited only after the treasurer's count (F5, decided by Fariz): lines start
  `pending` against `deposit_clearing`, FR-025 to FR-027, BR-010, BR-011, AC-032 to AC-035, ST-13.9; pending amount on
  the account and receipt; a credited line is corrected against the safe and becomes `corrected`.
- 15 December 2026: deposits stay allowed on a `frozen` account under the close lock (FR-003, BR-005); credit
  journals carry source `finance.deposit_credit` and the lowest line ID of each batch (FR-025); one ledger lock order
  for deposits, handover credits and corrections (Ledger lock order).

- 23 December 2026 (revised under Fariz's delegation, awaiting his review): a deposit correction names the student, the
  class, the original receipt and who asked, so the principal can decide without opening other screens. Reads that name
  a student are recorded (0009 FR-010). No rule about who may do what changed.

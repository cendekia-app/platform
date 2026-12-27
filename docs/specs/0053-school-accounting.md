# 0053. School accounting

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.8.0
Epics: EP-57
Modules: accounting, finance, access, audit
Depends on: 0005 (permissions), 0006 (flags), 0009 (audit), 0011 (ledger), 0012 (day close), 0019 (fees), 0050 (school copy)
Updated: 2026-12-25

## Objective

A treasurer without an accounting degree keeps the books of the school: fees and savings are there already, and they add
what the school spends and receives elsewhere. At the end of a month they close it. At the end of the year the foundation gets
statements in the form Indonesian nonprofits use, and can compare what was planned with what was spent.

## Evidence and assumptions

- A nonprofit presents a statement of financial position, of comprehensive income, of changes in net assets, of cash flows, and
  notes. Net assets are split into those with and those without restrictions from the giver. The captions used here follow the
  examples for entities on the private entity standard (formats A and C) in the
  [2026 exposure draft of ISAK 335](https://web.iaiglobal.or.id/assets/files/file_berita/Draf%20Eksposur%20Amendemen%20ISAK%20335.pdf),
  read on 25 December 2026. ISAK 335 was numbered 35. The draft changes headings for the full standard and not for private entities.
- The interpretation lets an entity adapt the captions (paragraph 10). We add one line, savings owed to pupils.
- Assumption: a school's year for its books starts in January or in July. If wrong: another first month is one more choice.
- Assumption: what a school pays from restricted money fulfils the restriction at once. Buying equipment from it does not, until an
  accountant records the release by hand. If wrong: the release becomes a choice on the entry.
- Not found: an official chart of accounts for private schools. The list below is ours and a school may rename and extend it.

## Non-Goals

- Moving money. An entry records what already happened.
- Notes to the statements, tax returns, depreciation schedules, payroll postings (0045) and purchase orders.
- The government's budget form and BOS bookkeeping (ARKAS). Restricted funds here make them possible later.
- Consolidating the units of a foundation (EP-60).

## Requirements

### Setting up

- FR-001: When a treasurer opens the books, accounting shall ask for the first month of the year and the first day, and create the
  default accounts and the funds `Umum` (free) and `BOS` (restricted).
- FR-002: A treasurer may add, rename and archive accounts and funds. An account keeps its kind once it has an entry, and never moves to or
  from cash, opening balance, release or money between units, because closed months are worked out from those lines. An account that
  finance fills cannot be archived.
- FR-003: The opening balance is one entry on the day before the books begin. Accounting adds what is left over in each fund to
  the opening net assets, and refuses accounts that finance fills, because their balance is known.

### Entries

- FR-010: When a treasurer records an expense, a receipt, a transfer between cash accounts or a general entry, accounting shall
  store its day, description, proof number and lines, each with a fund, and give it the next number of the year.
- FR-011: If the lines do not balance, name an archived account, name an account that finance fills alone, or fall outside the open
  period, then accounting shall refuse the entry and store nothing.
- FR-012: An entry never changes. When a treasurer cancels one with a reason, accounting shall add its mirror on an open day. An entry
  is cancelled once.
- FR-013: Accounting shall show what finance posted as one line per day and kind of transaction, read from finance's ledger and
  never copied.
- FR-014: When a reader opens an account for a month, accounting shall show the balance before, every entry and finance day, and
  the balance after each.

### Closing

- FR-020: When a treasurer closes a month, accounting shall refuse every entry dated in it. Months close in order, after they
  ended, and only when finance has locked every day of the month on which it posted.
- FR-021: When a principal reopens the last closed month with a reason, accounting shall accept entries in it again.

### Statements and budget

- FR-030: When a reader chooses a period inside one book year, accounting shall return the four statements with the same period of the
  year before.
- FR-031: When a treasurer plans the amount of each income and expense account for a year, accounting shall keep it as a draft. The
  principal approves it. A principal may open an approved budget again.
- FR-032: Accounting shall show for each account the plan, what was recorded so far and the difference.
- FR-033: While `accounting.books` is off for a unit, accounting shall refuse every operation.
- FR-034: Every write shall be audited in the same transaction, without amounts and descriptions.

## Business Rules

- BR-001: The lines of an entry add up to zero. Amounts are whole rupiah; debit is positive.
- BR-002: No entry touches pupils' savings, the cash and bank that hold them, or what single pupils and staff owe. Only finance
  posts there.
- BR-003: Expenses paid from a restricted fund are shown without restriction, and the same amount moves from restricted to free net
  assets as `Aset neto yang dibebaskan dari pembatasan`.
- BR-004: Fees and savings belong to the free fund. Money that finance recorded counts from the first day of the books; what
  finance held before is its opening balance and needs no entry.
- BR-005: Cash flows follow the other lines of each entry that moves cash. A transfer between cash accounts is no flow, an opening
  balance is no flow.
- BR-006: Whoever records may close a month. Only a principal reopens it or approves a budget.
- BR-007: Income and expense accounts start every year of the books at zero. The other accounts carry their balance on.

## Quality Requirements

- NFR-001: The statements of a year with 200,000 finance postings answer within 1 second at the 95th percentile.
- NFR-002: For any set of balanced entries, assets equal liabilities plus net assets, and the change in cash equals the cash flows.
- NFR-003: Two people who record, close or reopen at the same moment never leave an entry in a closed month.

### User Experience

- UX-001: Recording an expense asks what it was for, what it was paid from, the fund, the amount and the day. The words debit and
  credit appear only in the general entry and in the ledger.
- UX-002: The journal separates what the school typed from what came from finance, and links to neither twice.
- UX-003: The statements print on A4 with the letterhead and export to Excel.
- UX-004: When a month cannot be closed, the screen says which day finance has to lock first.

## Contract

| Operation                | Method and path                             | Permission                  | Added errors                                          | Covers         |
| ------------------------ | ------------------------------------------- | --------------------------- | ----------------------------------------------------- | -------------- |
| `getBooks`               | GET /accounting/books                       | `accounting.book.read`      | —                                                     | FR-001         |
| `openBooks`              | POST /accounting/books                      | `accounting.book.update`    | `books-open`                                          | FR-001         |
| `createBookAccount`      | POST /accounting/accounts                   | `accounting.book.update`    | `account-code-taken`                                  | FR-002         |
| `updateBookAccount`      | PUT /accounting/accounts/{accountId}        | `accounting.book.update`    | `account-code-taken`, `account-in-use`                | FR-002         |
| `createBookFund`         | POST /accounting/funds                      | `accounting.book.update`    | `fund-name-taken`                                     | FR-002         |
| `updateBookFund`         | PUT /accounting/funds/{fundId}              | `accounting.book.update`    | `fund-name-taken`                                     | FR-002         |
| `listJournalEntries`     | GET /accounting/entries                     | `accounting.book.read`      | —                                                     | FR-010         |
| `createJournalEntry`     | POST /accounting/entries                    | `accounting.entry.create`   | `entry-unbalanced`, `month-closed`, `opening-exists`  | FR-003, FR-010 |
| `reverseJournalEntry`    | POST /accounting/entries/{entryId}/reverse  | `accounting.entry.create`   | `entry-reversed`, `month-closed`                      | FR-012         |
| `listFinanceJournal`     | GET /accounting/finance-entries             | `accounting.book.read`      | —                                                     | FR-013         |
| `getBookLedger`          | GET /accounting/accounts/{accountId}/ledger | `accounting.book.read`      | —                                                     | FR-014         |
| `closeBookMonth`         | POST /accounting/closes                     | `accounting.month.close`    | `month-not-ended`, `month-closed`, `finance-day-open` | FR-020         |
| `reopenBookMonth`        | POST /accounting/closes/reopen              | `accounting.month.reopen`   | `month-open`                                          | FR-021         |
| `getFinancialStatements` | GET /accounting/statements                  | `accounting.book.read`      | `period-invalid`                                      | FR-030         |
| `getBookBudget`          | GET /accounting/budgets/{year}              | `accounting.book.read`      | —                                                     | FR-032         |
| `updateBookBudget`       | PUT /accounting/budgets/{year}              | `accounting.budget.update`  | `budget-approved`                                     | FR-031         |
| `approveBookBudget`      | POST /accounting/budgets/{year}/approve     | `accounting.budget.approve` | `budget-approved`                                     | FR-031         |
| `reopenBookBudget`       | POST /accounting/budgets/{year}/reopen      | `accounting.budget.approve` | `budget-draft`                                        | FR-031         |

Every operation may answer `accounting-off` and `books-missing`.

## Data

`accounting.book` (one row per unit: first month, first day, closed through), `account`, `fund`, `entry` and `entry_line`
(append-only, balanced by a deferred trigger, each line with its fund), `budget` and `budget_line`. Finance offers `Books` in its contract: the sum of its
postings per day, source and account kind, and the last locked day. A reversal counts under the source it reverses.

The ledger engine (0011) keeps a closed list of account kinds and a balance per holder. A chart of accounts that a school extends does
not fit it, so accounting keeps entries only and computes every balance from them (D54).

## Threat model

| Risk                                           | Control                                                                   |
| ---------------------------------------------- | ------------------------------------------------------------------------- |
| Pupils' savings are used to pay for the school | BR-002, checked in the domain and again by the database                   |
| An entry is altered to hide a payment          | Append-only tables for every role; reversal with reason; audit            |
| A closed month changes                         | Close takes the book's row lock, every entry checks it under a share lock |
| The books disagree with finance                | Finance is read, never copied (FR-013)                                    |
| Another unit's books are read                  | Forced row-level security; an integration test                            |

## Acceptance Criteria

- AC-001 (FR-001 to FR-003): opening the books twice is refused; the default accounts are there; an opening entry balances.
- AC-002 (FR-010, FR-011, BR-001, BR-002): an entry that does not balance or touches savings is refused by the service and by the
  database.
- AC-003 (FR-012): a cancelled entry nets to zero, keeps both rows and is not cancelled again.
- AC-004 (FR-013, FR-014, BR-004): a fee bill and its payment appear without being typed, and the ledger ends at finance's balance.
- AC-005 (FR-020, FR-021, NFR-003): a month closes only after finance locked it, refuses entries, and only the principal reopens it.
- AC-006 (FR-030, BR-003, BR-005, NFR-002): property test over random entries for the two equalities.
- AC-007 (FR-031, FR-032): a budget is planned, approved, compared and opened again.
- AC-008 (FR-033, FR-034): off means refused; the trail has no amount.
- AC-009 (UX-001 to UX-004): a treasurer opens the books, records an expense, closes a month and prints statements on the real API at
  360 px and 1280 px.

## Rollout

`accounting.books` is off for every real unit. An accountant should read a printed set of statements before it is switched on.

## Open Questions

- [NON-BLOCKING] For Fariz: may the treasurer close a month alone? Built as yes, because only the principal can undo it.
- [NON-BLOCKING] For an accountant: is showing expenses from restricted money as released at once right for BOS?

## Changes

- 2026-12-25: First version.
- 2026-12-25: Added BR-007 while building the ledger screen.
- 2026-12-25: FR-002 names the lines that a used account cannot leave.

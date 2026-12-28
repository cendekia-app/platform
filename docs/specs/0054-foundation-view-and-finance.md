# 0054. Foundation view and finance

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.8.0
Epics: EP-51, EP-60
Modules: consolidation, accounting, attendance, finance, org, people, access, audit
Depends on: 0004 (foundation scope), 0005 (permissions), 0006 (flags), 0009 (audit), 0022 (attendance), 0053 (school accounting)
Updated: 2026-12-25

## Objective

A board member opens Cendekia and sees every school of the foundation on one page: pupils, staff, attendance, what families owe
and what each school holds. They read one set of statements for the whole foundation, with money that moved between its own schools
counted once. The foundation's office keeps its own books, asks schools for their contribution and helps the school that is short.

## Evidence and assumptions

- A foundation is the legal entity; its schools are activities of it. Law 16 of 2001 on foundations, changed by law 28 of 2004,
  asks the management for a yearly report with a statement of financial position, activities, cash flows and notes (article 49 and 52).
  Check the article numbers against the text before a school relies on them.
- Consolidation removes what members of a group owe or pay each other. That is standard in accounting and needs no local rule.
- Assumption: a foundation takes a fixed amount or a share of collected fees from each school every month, and sometimes sends money
  back. Terms differ (`iuran`, `infak`, `setoran`). If wrong: a transfer without a rule still works.
- Assumption: the office has a treasurer and staff who do not belong to a school. If wrong: a school treasurer gets a second role there.

## Non-Goals

- Moving money. A transfer records what the two treasurers did at their bank.
- Loans between schools with interest or a schedule.
- Writing into a school's records from the foundation. Central policies and internal audit are a later spec.
- Forecasts and scores of schools against each other.

## Requirements

### Overview

- FR-001: When a board member opens the foundation, consolidation shall list every school they may read with active pupils, staff,
  the attendance of the last day with a register, savings held, fees billed and received this month and fees unpaid.
- FR-002: If a school does not use the part a figure comes from, then consolidation shall leave that figure out. It never shows zero for
  what is unknown.
- FR-003: The overview shall name no pupil, family or staff member.

### Consolidated statements

- FR-010: When a reader chooses a period, accounting shall add up the statements of every school whose books were open in it, and
  return them beside the total.
- FR-011: Accounting shall take income from other schools of the foundation and the matching expense out of the total. If the two
  differ, then it shall leave the difference in the total and return it.
- FR-012: Accounting shall name the schools that keep no books in the period. The total covers the others.

### The foundation's office and transfers

- FR-020: Console staff may create a unit of level `office` for a foundation. It has staff, books and no classes or pupils.
- FR-021: When a treasurer records a transfer to another unit of the same foundation, accounting shall store the day, amount, purpose
  and proof, and enter it in the books of the sender in the same transaction.
- FR-022: When a treasurer of the receiving unit confirms the money, accounting shall enter it in the books of the receiver on the day it
  came. If they refuse it with a reason, then accounting shall show it to the sender, who cancels it.
- FR-025: Each unit may undo what it did itself, with the mirror of its entry: the sender while the receiver does not hold the money, the
  receiver after an answer. The journal refuses to cancel an entry of a transfer.
- FR-023: When the office sets a contribution for a school (a fixed amount, or a share of fees received), the school's treasurer sees what
  is due each month and records the transfer from it. The office sees what each school sent. A share is worked out by the school, because
  the office does not read its fees.
- FR-026: The office may stop a contribution after a month that no school paid beyond, or take back one that nobody paid.
  Money that the office refused still counts until the school cancels it. A school cannot pay a month that has not begun.
- FR-024: Every write shall be audited in the same transaction, without amounts.

## Business Rules

- BR-001: The foundation scope only reads (0004 BR-006). Every write belongs to one unit and to a person with a role in it.
- BR-002: A school's figures are read under the scope of that school alone, one after the other.
- BR-003: A transfer never uses savings of pupils. The books refuse it (0053 BR-002).
- BR-004: For any set of statements, the total keeps assets equal to liabilities plus net assets, and the change in cash equal to
  the cash flows.
- BR-005: A contribution is a request. A school that did not pay is shown as unpaid and nothing in it is blocked.

## Quality Requirements

- NFR-001: The overview and the statements of 20 schools answer within 2 seconds at the 95th percentile.

### User Experience

- UX-001: The board's home answers three questions in this order: is anything wrong today, how much does each school hold and owe, and
  how do the schools compare.
- UX-002: The consolidated statements show the total first and each school as a column; on a phone, one school at a time.
- UX-004: A treasurer sees first what waits for them: money to confirm, then a transfer that was refused, then contributions due.
- UX-003: A difference between sent and received money is explained in words, with the schools it concerns.

## Contract

| Operation                 | Method and path                                     | Permission                          | Added errors                           | Covers                 |
| ------------------------- | --------------------------------------------------- | ----------------------------------- | -------------------------------------- | ---------------------- |
| `getFoundationOverview`   | GET /consolidation/foundation/overview              | `consolidation.overview.read`       | —                                      | FR-001, FR-002, FR-003 |
| `getFoundationStatements` | GET /accounting/foundation/statements               | `accounting.foundation_report.read` | `period-invalid`                       | FR-010 to FR-012       |
| `listUnitTransfers`       | GET /accounting/transfers                           | `accounting.book.read`              | —                                      | FR-021, FR-022         |
| `sendUnitTransfer`        | POST /accounting/transfers                          | `accounting.entry.create`           | `month-closed`, `unit-account-missing` | FR-021                 |
| `receiveUnitTransfer`     | POST /accounting/transfers/{transferId}/receive     | `accounting.entry.create`           | `transfer-moved`, `month-closed`       | FR-022                 |
| `refuseUnitTransfer`      | POST /accounting/transfers/{transferId}/refuse      | `accounting.entry.create`           | `transfer-moved`                       | FR-022                 |
| `takeBackUnitTransfer`    | POST /accounting/transfers/{transferId}/take-back   | `accounting.entry.create`           | `transfer-moved`, `month-closed`       | FR-025                 |
| `listContributions`       | GET /accounting/contributions                       | `accounting.book.read`              | —                                      | FR-023                 |
| `createContribution`      | POST /accounting/contributions                      | `accounting.book.update`            | `office-only`                          | FR-023                 |
| `endContribution`         | POST /accounting/contributions/{contributionId}/end | `accounting.book.update`            | `office-only`                          | FR-026                 |

## Data

`accounting.contribution` belongs to the office and is read by the school it names. `accounting.unit_transfer` belongs to the sender and is
read by the receiver. Row-level security shows a row to its two units only and limits which state each of them may set. Neither names a
person.

The overview and the statements store nothing. The chart of accounts gains two lines, `from_units` (income) and `to_units` (expense), and
one account on each.

## Threat model

| Risk                                                | Control                                                                          |
| --------------------------------------------------- | -------------------------------------------------------------------------------- |
| A board member reads a school of another foundation | The kernel resolves the scope from memberships; each read runs in one unit's RLS |
| A figure of a small school points at one child      | Totals only; attendance is one number per school and day                         |
| The board changes a school's records                | Foundation operations are GET, and the scope has no write unit                   |

## Acceptance Criteria

- AC-001 (FR-001, FR-002, BR-002): a board member of two schools sees both with their own figures, and a school without attendance has none.
- AC-002 (BR-001, threats): a treasurer, a principal and a board member of another foundation are refused.
- AC-003 (FR-010, FR-011, BR-004): property test over random statements for the two equalities after elimination.
- AC-004 (FR-011, FR-012): two schools with a matching transfer add up without it; a transfer recorded on one side only is returned as a
  difference; a school without books is named.
- AC-005 (UX-001, UX-002): the board reads the overview and the statements on the real API at 360 px and 1280 px.
- AC-006 (FR-020 to FR-022, FR-025, BR-003): integration test: a transfer is sent once for one key, confirmed, taken back, refused and
  cancelled, with one entry per step in the books of the unit that acted; a third unit of the foundation finds nothing.
- AC-007 (FR-025): property test over random steps: the receiver holds an entry exactly while the transfer is received, and the sender's
  stands until it is cancelled.
- AC-008 (FR-023, FR-026, BR-005): a school sees 10% of the fees it received in January as due; the office sees what was sent and no fees.
- AC-009 (UX-004): the treasurer of the office asks, the treasurer of a school pays and the office confirms, on the real API.

## Rollout

`consolidation.foundation` is off for every real unit. A school enters the overview when it is on for that school.

## Open Questions

- [NON-BLOCKING] For Fariz: should a school's principal see how the other schools do? Built as no.

## Changes

- 2026-12-25: First version.
- 2026-12-25: Transfers and contributions moved from consolidation to accounting, so that a transfer and its entry are written together.
  A refusal no longer cancels the sender's entry by itself, because the receiver may not write in the sender's books. Added FR-025 and
  FR-026.
- 2026-12-25: FR-026 says what refused money and later months mean. Offices are not counted as schools (FR-002).

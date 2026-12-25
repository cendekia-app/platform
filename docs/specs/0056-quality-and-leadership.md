# 0056. Quality and leadership

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.7.0
Epics: EP-50
Modules: quality, access, audit
Depends on: 0005 (permissions), 0006 (flags), 0009 (audit), 0050 (school copy), 0053 (school accounting)
Updated: 2026-12-25

## Objective

A principal opens Cendekia and sees the school today: who came, what families paid, which report cards wait. Once a year the school
judges itself on the accreditation items and writes down what it will improve. The treasurer turns those needs into the plan for
the government's operational grant (BOSP), sees at once when the plan breaks a limit, and records what came in and was spent. The
entry in the ministry's own application then takes minutes, and nobody discovers in January that the money for books was not spent.

## Evidence and assumptions

- [Permendikdasmen 8 of 2026](https://peraturan.go.id/files/Permendikdasmen-no-8-tahun-2026.pdf), read in full on 25 December 2026, sets the
  rules for BOSP. Used here: components (articles 38 to 50), limits (articles 38, 42, 48), planning per calendar year with the
  school committee (annex II A), leftover money only after it is planned (article 54), report dates and cuts (articles 56 to 60) and half of the first payment spent before the second (article 58).
- The same regulation makes the ministry's application (ARKAS) the place where plan, spending and report are kept (article 62
  paragraph 2). Cendekia prepares and compares. It does not replace ARKAS and never claims to.
- **Article 66 paragraph 1 forbids** paying from BOSP for software that reports BOSP or similar software (d) and for renting a data collection or
  online admission application (e). Annex I allows learning platforms and learning software. So a school cannot simply pay all of Cendekia
  from BOSP, and sales text may not say so. This answers PRD question 5 in part; a lawyer decides the rest.
- [Kepmendikbudristek 246/O/2024](https://www.komunitasbelajar.id/2024/06/kepmendikbudristek-nomor-246o2024.html) lists the accreditation items per
  level, read from the annexes. The [guide of BAN-PDM](https://ban-pdm.id/documents/download/1756890580_7aed8e14ada8b94fca13.pdf) for the 2025 version scores each item as
  kurang, cukup baik, baik or sangat baik.
- Not found: a public interface or import file of ARKAS or SIPLah. If one appears, it becomes an adapter.
- Not checked: the rules for BOS of madrasah under the religion ministry. Its plan has no limits here and says so.
- Assumption: the limits apply to the money received in the year, without the leftover, because the articles say "alokasi yang diterima".

## Non-Goals

- Sending anything to ARKAS or SIPLah, and calculating tax on purchases.
- Predicting an accreditation result. The school's own opinion is not the score of an assessor.
- Posting grant spending in the school's accounting (0053). It is written there separately until an accountant agrees on the accounts.
- Classroom supervision, staff meetings and work plans over several years.

## Requirements

### The school today

- FR-001: When a person opens the home page of a unit, the web app shall show a figure from each module that the unit uses and the person may
  read: attendance today, fees received this month, savings held, report cards published and applicants of open waves.
- FR-002: If a module has nothing to say (a holiday, no open wave), its card is left out. If it cannot be read, its card says so and the others
  stay.
- FR-003: The page shall list the classes of today, those without a register first, and what the school calendar holds for two weeks.

### Self-evaluation

- FR-010: When a principal starts the evaluation of a year, quality shall offer the items of the unit's level from the decree.
- FR-011: For each item an editor chooses one of the four levels and writes what shows it.
- FR-012: An editor adds improvements to an item: what will be done, by whom, until when. Later they mark it done with a note.
- FR-013: When every item has a level, the principal may finish the evaluation. After that levels and evidence stay as they are, and improvements
  go on. The principal may open it again.

### Grant plan

- FR-020: When a treasurer adds a grant of a calendar year, quality shall store its programme, the amount granted for the year and the leftover
  of the year before. A unit has one plan per year and programme.
- FR-021: The plan has items: component, description, quantity, unit, price, first and last month. An item counts quantity times
  price for each of its months. It may name the improvement it serves.
- FR-022: Quality shall offer the components of the programme and compare the plan with the limits of the regulation: at least 10% for books (5% in early
  childhood), at most 20% for upkeep, at most 20% for fees of staff in a state school and 40% in a private school, early childhood and
  equivalency programme.
- FR-023: When the principal approves a plan, quality shall ask for the day of the meeting with the committee, refuse a plan above the money there is,
  and freeze the items. A plan that breaks a limit is approved only with a reason. The principal may open it again to revise it.

### Cash book of the grant

- FR-030: When money of the grant arrives, the treasurer records day, amount, stage and proof.
- FR-031: When money is spent, the treasurer records day, item, amount, receiver, proof and whether it left the bank or the cash box.
- FR-032: If the spending is above what is left of the item or of the money received, or the plan is not approved, then quality shall refuse it.
- FR-033: A record never changes. When the treasurer cancels one with a reason, quality shall add its mirror.
- FR-034: Quality shall show per component what was planned and spent, the limits against what was spent, and the balance after each record.
- FR-035: Quality shall show the report dates of the year and what a late report costs, until the school says when it sent the report.
  Until the second payment comes, it also shows how much of the first one still has to be spent (article 58: at least half).
- FR-036: The plan and the cash book export to Excel in the order in which ARKAS asks for them.
- FR-037: While `quality.leadership` is off for a unit, quality shall refuse every operation. Every write is audited in the same transaction, without
  amounts and texts.

## Business Rules

- BR-001: For every item, spending never exceeds its planned total, also after a revision. For every grant, spending never exceeds
  the leftover plus what was received.
- BR-002: Amounts are whole rupiah. Limits are compared without rounding.
- BR-003: The person who plans does not approve. Only a principal approves a plan or finishes an evaluation.
- BR-004: Limits and dates belong to the regulation of a year. A later year uses the last rules known and says which regulation they come from.
- BR-005: A limit warns while planning. It never blocks recording money that was already spent on a planned item.

## Quality Requirements

- NFR-001: A plan with 300 items and 3,000 records answers within 1 second at the 95th percentile.
- NFR-002: Two people who spend at the same moment never pass BR-001.

### User Experience

- UX-001: The evaluation shows one item at a time on a phone, with progress, and can be left and resumed.
- UX-002: The plan shows each limit as a sentence with the amount that is missing or too much, not only as a percentage.
- UX-003: Recording spending starts from the item, and shows what is left of it while typing.
- UX-004: Nobody needs to know the word "komponen" to add an item: each component has an example of what belongs in it.

## Contract

| Operation            | Method and path                                           | Permission                  | Added errors                                               | Covers         |
| -------------------- | --------------------------------------------------------- | --------------------------- | ---------------------------------------------------------- | -------------- |
| `listEvaluations`    | GET /quality/evaluations                                  | `quality.evaluation.read`   | —                                                          | FR-010         |
| `getEvaluation`      | GET /quality/evaluations/{year}                           | `quality.evaluation.read`   | —                                                          | FR-010, FR-013 |
| `saveEvaluationItem` | PUT /quality/evaluations/{year}/items/{number}            | `quality.evaluation.update` | `evaluation-finished`                                      | FR-011         |
| `createImprovement`  | POST /quality/evaluations/{year}/improvements             | `quality.evaluation.update` | —                                                          | FR-012         |
| `updateImprovement`  | PUT /quality/improvements/{improvementId}                 | `quality.evaluation.update` | —                                                          | FR-012         |
| `finishEvaluation`   | POST /quality/evaluations/{year}/finish                   | `quality.evaluation.finish` | `evaluation-finished`, `evaluation-incomplete`             | FR-013         |
| `reopenEvaluation`   | POST /quality/evaluations/{year}/reopen                   | `quality.evaluation.finish` | `evaluation-open`                                          | FR-013         |
| `listGrants`         | GET /quality/grants                                       | `quality.grant.read`        | —                                                          | FR-020, FR-035 |
| `getGrant`           | GET /quality/grants/{grantId}                             | `quality.grant.read`        | —                                                          | FR-021, FR-034 |
| `createGrant`        | POST /quality/grants                                      | `quality.grant.update`      | `grant-exists`                                             | FR-020         |
| `updateGrant`        | PUT /quality/grants/{grantId}                             | `quality.grant.update`      | `grant-approved`, `grant-short`                            | FR-020         |
| `saveGrantItems`     | PUT /quality/grants/{grantId}/items                       | `quality.grant.update`      | `grant-approved`, `item-spent`                             | FR-021         |
| `approveGrant`       | POST /quality/grants/{grantId}/approve                    | `quality.grant.approve`     | `grant-approved`, `grant-over-money`, `grant-breaks-limit` | FR-023         |
| `reopenGrant`        | POST /quality/grants/{grantId}/reopen                     | `quality.grant.approve`     | `grant-draft`                                              | FR-023         |
| `recordGrantReport`  | POST /quality/grants/{grantId}/reports                    | `quality.grant.record`      | —                                                          | FR-035         |
| `createGrantRecord`  | POST /quality/grants/{grantId}/records                    | `quality.grant.record`      | `grant-draft`, `grant-short`, `item-over-plan`             | FR-030–FR-032  |
| `reverseGrantRecord` | POST /quality/grants/{grantId}/records/{recordId}/reverse | `quality.grant.record`      | `record-reversed`, `grant-short`                           | FR-033         |

Every operation may answer `quality-off` and `quality-unavailable`.

## Data

`quality.evaluation` (unit and year), `evaluation_item` (number, level, evidence), `improvement`; `quality.grant_plan` (unit, year, programme, granted,
carried, state), `grant_item`, and `grant_record`, which is append-only for every role. The texts of the items and the limits are code with their source, because they change with a regulation
and not with a school (D56).

## Threat model

| Risk                                              | Control                                                                    |
| ------------------------------------------------- | -------------------------------------------------------------------------- |
| A record is altered to hide spending              | Append-only table for every role, reversal with a reason, audit            |
| Two people spend the same rest at the same moment | The plan's row is locked for every record; the database checks both sums   |
| The treasurer approves their own plan             | Separate permission (BR-003)                                               |
| Another unit's grant is read or written           | Forced row-level security; an integration test                             |
| A school trusts the limits after a rule changed   | Each screen names the regulation and year; other programmes show no limits |

## Acceptance Criteria

- AC-001 (FR-001 to FR-003): on the real API a principal sees attendance, fees, savings and report cards; a teacher sees no money.
- AC-002 (FR-010 to FR-013): each level gets the items of its annex; an evaluation without every level is not finished; a finished one refuses a level.
- AC-003 (FR-020 to FR-023, BR-003): a treasurer plans, cannot approve; a plan above the money or without a meeting is refused; a plan that breaks a limit needs a reason.
- AC-004 (FR-030 to FR-033): spending above the item, above the money or before approval is refused; a record is cancelled once.
- AC-005 (BR-001, BR-002): property test over random plans, records, reversals and revisions.
- AC-006 (NFR-002): two transactions that spend the last rest: one is refused.
- AC-007 (FR-037): off means refused; another unit reads and writes nothing; the trail has no amount.
- AC-008 (UX-001 to UX-004): principal and treasurer finish an evaluation, plan a grant from it, approve it and record spending on the real API at 360 px
  and 1280 px.

## Rollout

`quality.leadership` is off for every real unit. The school today (FR-001) has no flag: it only shows what the modules already show.

## Open Questions

- [NON-BLOCKING] For Fariz: article 66 limits what a school may pay from BOSP. Which modules may sales offer for BOSP money? Until a lawyer answers, none.
- [NON-BLOCKING] For a treasurer of a state school: are the limits compared with the grant of the year, or with the leftover as well?
- [NON-BLOCKING] For an accountant: on which accounts should grant spending appear in the school's books (0053)?
- [NON-BLOCKING] For a madrasah: limits and dates of BOS of the religion ministry.

## Changes

- 2026-12-25: First version.

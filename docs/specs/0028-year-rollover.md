# 0028 Year rollover

Status: Adopted for build under Fariz's delegation, 2026-12-24; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.5.0
Epics: EP-35
Modules: roster, people, finance
Depends on: 0003, 0004, 0005, 0006, 0007, 0009, 0011, 0019
Updated: 24 December 2026

## Objective

An operator prepares the next school year in one sitting: next year's classes are copied, every pupil has a
proposed class, and only the exceptions need work. The principal checks one page and opens the year. Halfway
through the year, the operator carries every pupil into the second semester with one action.

## Evidence and assumptions

- EP-35 covers the new year, promotion, graduation, classes and homeroom teachers. [Roadmap](../ROADMAP.md#v050-new-school-year--next)
- A _tahun ajaran_ runs July to June with an odd and an even semester whose boundary each school sets.
  [Field practices](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- Schools decide promotion per class in a teachers' meeting and record it per class, with a few exceptions. That is
  why decisions here apply to a whole class first.
- Three-year SMK/MAK ends in XII and four-year programmes in XIII, so a class XII pupil may graduate or move up.
  [National curriculum structure](https://siken.kemendikdasmen.go.id/struktur-kurikulum)
- A savings balance stays the pupil's money after graduation, and unpaid bills stay with the original unit.
  [Cash and liability practices](../architecture/external-systems.md#6-field-practices-the-specs-must-model)

## Non-Goals

- Deciding promotion from marks, attendance or debt. The school decides; Cendekia records the decision.
- Paying out graduates' savings (0029), writing off fees, or moving any money.
- Moving a pupil to another unit. SD to SMP is a graduation and an admission.
- Recording Dapodik, EMIS or RDM reconciliation, and the promotion worksheet export. Both follow in a later slice.
- Undoing an opened year. A wrong class is moved and a wrong graduation is reinstated through 0007.

## Requirements

- FR-001: When an authorised operator starts a plan for the active school year, roster shall use the following
  school year, or create it as planned with two semesters when it does not exist. When that year has no classes,
  roster shall copy the active year's unarchived classes with their grade, capacity and homeroom teacher.
- FR-002: When a plan starts, roster shall propose the next grade for every active pupil who has a class, and the
  matching class of the next year when one can be told from its name or is the only one. It shall never propose
  repeating or graduating.
- FR-003: When the operator records a decision, roster shall apply it to one source class or to chosen pupils, and
  shall apply all of it or none of it.
- FR-004: While a plan is not locked, roster shall show for each source class how many pupils move up, repeat, graduate
  or are undecided, and shall list what blocks the plan and what needs the principal's attention.
- FR-005: When the operator submits a plan without blockers, roster shall store a digest of the decisions, classes,
  homeroom teachers and dates. When anything in it changes afterwards, roster shall refuse to open the year until the
  plan is submitted again.
- FR-006: When the operator changes a submitted plan, roster shall return it to draft. When the principal returns it, the
  decisions shall stay.
- FR-007: When an authorised principal opens the year, roster shall in one transaction record the graduations, end the
  graduates' placements, close the old year, activate the next and place every remaining pupil in semester 1. If any
  part fails, nothing changes.
- FR-008: While a school year is closed, roster shall refuse changes to its classes, homeroom teachers and
  placements with `school-year-closed`, and a homeroom teacher of that year shall lose access that came from it.
- FR-009: When a plan has graduates or continuing pupils with money outstanding, finance shall report the number of
  pupils and the total as a warning. If finance cannot answer, then roster shall refuse to submit or open the year.
- FR-010: When the operator continues a semester, roster shall place every pupil whose semester 1 placement reaches its
  last day in the same class for semester 2, and shall skip pupils who already have one.
- FR-011: When any of these actions succeeds, roster shall record it in the audit log without names or amounts.

## Business Rules

- BR-001: A unit has one plan per source year and one active school year. The next year starts the day after the active
  one ends.
- BR-002: `promote` needs a class of the next grade by position. `repeat` needs a class of the same grade, a
  reason and the school's decision reference. `graduate` needs the decision reference and a date in the
  source year not after today and not before the day the pupil joined, and is allowed from the last grade, or from XII
  when XIII exists.
- BR-003: The principal who opens the year is not the person who last changed or submitted the plan.
- BR-004: The year can be opened from its first day, and not before 48 hours after the plan was first submitted. A
  later correction does not restart the 48 hours, because in July every extra day is a day without classes.
- BR-005: A pupil who left before the year opens drops out of the plan. A pupil who already has a class in the next
  year, such as new intake, is not part of it.
- BR-006: Rollover posts nothing to a ledger and changes no invoice, account or balance.

## Quality Requirements

- NFR-001: Opening a year for 1,000 pupils shall take less than 60 seconds, in one tenant transaction.
- NFR-002: Pupil lists return at most 200 rows a page.

### User Experience

- UX-001: The page `Kenaikan Kelas` shows the plan as three steps: `Atur kelas`, `Periksa`, `Buka tahun ajaran`. Each source
  class is one row with its counts and what is left to decide.
- UX-002: The words are `Naik kelas`, `Tinggal kelas`, `Lulus` and `Belum diputuskan`.
- UX-003: The principal sees the counts, the warnings and the earliest opening date before confirming.

## Contract

### Operations (`roster`)

| Operation                  | Method and path                             | Permission                 | Precondition | Success               | Errors (codes)                                                                                                                        | Covers                 |
| -------------------------- | ------------------------------------------- | -------------------------- | ------------ | --------------------- | ------------------------------------------------------------------------------------------------------------------------------------- | ---------------------- |
| `listYearRollovers`        | GET /year-rollovers                         | `roster.rollover.read`     | —            | 200 YearRolloverPage  | —                                                                                                                                     | FR-004                 |
| `createYearRollover`       | POST /year-rollovers                        | `roster.rollover.create`   | key          | 201 YearRollover      | `rollover-exists`, `rollover-year-conflict`                                                                                           | FR-001, FR-002         |
| `getYearRollover`          | GET /year-rollovers/{rolloverId}            | `roster.rollover.read`     | —            | 200 YearRollover      | —                                                                                                                                     | FR-004, FR-009         |
| `listYearRolloverStudents` | GET /year-rollovers/{rolloverId}/students   | `roster.rollover.read`     | —            | 200 RolloverStudents  | —                                                                                                                                     | FR-004                 |
| `decideYearRollover`       | POST /year-rollovers/{rolloverId}/decisions | `roster.rollover.update`   | version      | 200 YearRollover      | `rollover-locked`, `rollover-decision-invalid`                                                                                        | FR-003, FR-006         |
| `submitYearRollover`       | POST /year-rollovers/{rolloverId}/submit    | `roster.rollover.preview`  | version      | 200 YearRollover      | `rollover-locked`, `rollover-blocked`, `dependency-unavailable`                                                                       | FR-005, FR-009         |
| `returnYearRollover`       | POST /year-rollovers/{rolloverId}/return    | `roster.rollover.rollback` | version      | 200 YearRollover      | `rollover-not-submitted`                                                                                                              | FR-006                 |
| `lockYearRollover`         | POST /year-rollovers/{rolloverId}/lock      | `roster.rollover.lock`     | version      | 200 YearRollover      | `rollover-not-submitted`, `rollover-stale`, `rollover-blocked`, `rollover-too-early`, `same-person-refused`, `dependency-unavailable` | FR-007, FR-009, FR-011 |
| `continueSemester`         | POST /semesters/{semesterId}/continue       | `roster.enrolment.create`  | key          | 200 ContinuedSemester | `semester-not-continuable`, `school-year-closed`                                                                                      | FR-010                 |

The first eight need the flag `roster.rollover`, which is off for every real unit until this spec is approved. A
repeated create returns `rollover-exists`; every other write is guarded by the plan's version, so a retry after a lost answer
gets 412 and the reader sees the saved state.

Checks on a plan have `code`, `severity` (`blocker` or `warning`), `count` and, for money, `totalAmount`:

| Code                  | Severity | Meaning                                                                            | Owner   |
| --------------------- | -------- | ---------------------------------------------------------------------------------- | ------- |
| `undecided`           | blocker  | Pupils without a decision, or whose class changed after it                         | roster  |
| `class_invalid`       | blocker  | The chosen class was archived or moved to another grade                            | roster  |
| `teacher_invalid`     | blocker  | A class with pupils has no teacher who works here on the first day                 | roster  |
| `over_capacity`       | warning  | Classes with more pupils than their capacity                                       | roster  |
| `graduates_savings`   | warning  | Graduates with a savings balance, and its total                                    | finance |
| `unpaid_fees`         | warning  | Pupils with open bills, and the total                                              | finance |
| `reports_unpublished` | warning  | Pupils without a report card in the last four months, where scores are kept (0033) | grading |

### Errors

| Code                        | Status | Title (shown to users)                   | When                                                           |
| --------------------------- | ------ | ---------------------------------------- | -------------------------------------------------------------- |
| `rollover-exists`           | 409    | Kenaikan kelas tahun ini sudah disiapkan | The source year already has a plan.                            |
| `rollover-year-conflict`    | 409    | Tahun ajaran berikutnya belum cocok      | The source is not active, or the next year does not follow it. |
| `rollover-locked`           | 409    | Tahun ajaran sudah dibuka                | The plan is locked.                                            |
| `rollover-decision-invalid` | 422    | Periksa keputusan dan rombel tujuan      | BR-002 is not met for every chosen pupil.                      |
| `rollover-blocked`          | 409    | Masih ada yang perlu diselesaikan        | A blocker is open, or the warnings were not acknowledged.      |
| `rollover-not-submitted`    | 409    | Rencana belum diajukan                   | The plan is a draft or already locked.                         |
| `rollover-stale`            | 409    | Data berubah. Ajukan ulang rencana ini   | The digest no longer matches.                                  |
| `rollover-too-early`        | 409    | Tahun ajaran baru belum bisa dibuka      | BR-004.                                                        |
| `same-person-refused`       | 422    | Persetujuan harus dilakukan petugas lain | BR-003.                                                        |
| `semester-not-continuable`  | 409    | Semester ini belum bisa dilanjutkan      | It is not semester 2 of the active year.                       |

### Events

Rollover adds no event. `people.student_status_changed` is published once per graduate and
`roster.enrolment_changed` once per ended or new placement, in the opening transaction.

### Module contracts

- `roster.RolloverCheck` is implemented by finance and registered in the group `roster.rollover_checks`. It receives the
  graduates and the continuing pupils and returns checks; it reads only.
- `people.Rollover` lists the unit's active pupils and records graduations inside roster's transaction.

## Data

- `rollover_plan`: source and target year, status (`draft`, `submitted`, `locked`), editor and submitter subjects, digest,
  first submission time, approval reference, lock time, version. Unique per source year.
- `rollover_decision`: one row per plan and pupil with the source class it was made for, decision, target class, reason,
  reference and graduation date. Rows of a locked plan cannot change; a trigger enforces it.

Both are tenant tables with forced row-level security. Neither stores names.

## Behaviour

```mermaid
stateDiagram-v2
    [*] --> draft: create
    draft --> submitted: submit without blockers
    submitted --> draft: a change, or returned by the principal
    submitted --> locked: principal opens the year
    locked --> [*]
```

Opening the year takes the unit's roster lock, reads the pupils again, compares the digest and then writes. A pupil who
transferred in after submission changes the digest, so the plan goes back to the operator.

## Threat model

| Abuse or failure                                        | Control                                                                             |
| ------------------------------------------------------- | ----------------------------------------------------------------------------------- |
| Reading or changing another unit's plan                 | Forced row-level security, unit-bound foreign keys, permission checks per operation |
| One person graduates or moves a class alone             | BR-003, 48 hours to look, digest check                                              |
| Old homeroom teacher keeps reading last year's class    | FR-008                                                                              |
| A closed year is rewritten by an import or a late event | The closed-year check runs in the writer's own transaction                          |
| A debt changes an academic decision                     | Money appears only as a warning with counts and totals                              |

## Acceptance Criteria

- AC-001 (FR-001, FR-002): starting a plan creates 2027/2028 with copied classes, proposes 5A for the pupils of 4A, and
  leaves class VI undecided.
- AC-002 (FR-003, BR-002): one decision graduates a whole class; a repeat without reference, a target of the wrong grade
  and a graduation from grade IV are refused and change nothing.
- AC-003 (FR-005, FR-006): a change after submission returns the plan to draft; a pupil who joins after it makes the lock
  answer `rollover-stale`.
- AC-004 (FR-007, BR-003, BR-004): the submitter, an early date and an open blocker are refused; a principal then opens the
  year, after which one year is active, graduates have ended placements and everyone else has a class in semester 1.
- AC-005 (FR-007): a failure while placing the last pupil leaves the old year, statuses and events as they were.
- AC-006 (FR-008): the old year's classes and placements refuse changes and its homeroom teacher no longer leads them.
- AC-007 (FR-009, BR-006): a graduate's balance is a warning with the right total, and no ledger entry is written.
- AC-008 (FR-010): continuing to semester 2 places everyone once, however often it is repeated, and skips pupils who left.
- AC-009: another unit's plan, classes and pupils answer 404 or 422.
- AC-010 (NFR-001): 1,000 pupils open in under 60 seconds on the test database.

## Open Questions

- For Fariz: may a school open the year without the principal's 48 hours when it starts late? Built as written in BR-004.

## Changes

- 2026-12-24: Rewritten before the build. (1) Next year's classes are ordinary classes of a planned year, so the existing
  class screens edit them (was: a second set of draft classes). (2) Decisions apply to a class at once (was: one request
  per pupil). (3) Preview and lock run in the request; 1,000 pupils fit easily and no worker is deployed (was: queued jobs
  with leases). (4) The 48 hours count from the first submission (was: restarted after each correction). (5) Grade tracks
  are gone; the order of grades and BR-002 decide. (6) Added carrying pupils into semester 2, which no spec covered.
  (7) Reconciliation records and the worksheet export moved to a later slice.

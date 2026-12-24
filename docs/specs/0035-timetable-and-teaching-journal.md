# 0035. Timetable and teaching journal

Status: Adopted for build under Fariz's delegation, 2026-12-24; awaiting his review
Owner: Fariz
Lane: 2
Release: v0.6.0
Epics: EP-38, EP-39
Modules: academic, attendance, access, roster, people, audit
Depends on: 0005 (permissions), 0006 (flags), 0007 (classes and staff), 0009 (audit), 0022 (school days), 0033 (subjects and teachers)
Updated: 2026-12-24

## Objective

The school sets its bells once and fills each class's week on one screen that will not place a teacher in two classes at
once. Every teacher then has their own week, and writes what they taught against it in a minute. The principal sees which
lessons still have no journal without collecting books.

## Evidence and assumptions

- EP-39 asks for a timetable and a teaching journal, EP-38 for slots and clash detection. [Roadmap](../ROADMAP.md)
- The usual printed journal has the day, class, lesson hours, material and notes. No national format was found, and
  published examples differ ([example](https://www.quipper.com/id/blog/info-guru/jurnal-kelas/)), so the form asks only for
  what they share.
- A lesson lasts 35, 40 or 45 minutes by level according to a secondary source; the official text was not checked. The
  school therefore types its own lengths and Cendekia enforces none.
- Friday is usually shorter. Days with the same hours are edited together, and any day can differ.
- Assumption: a teacher is never in two classes at once. Schools that join two classes for one lesson cannot record that
  yet.

## Non-Goals

- Making a timetable automatically, rooms, substitutes, swapped lessons and teaching load reports.
- Lessons per pupil group, attendance per lesson, lesson plans, and exporting the timetable to a file.
- Showing the timetable to pupils and guardians, which follows with the family portal (0025).
- Clashes with another school of the same foundation: a unit cannot read another unit's timetable.

## Requirements

- FR-001: When an operator or principal saves the lesson hours of a school year, academic shall number the lessons of each
  day in order, keep breaks by name, and refuse times that overlap. An hour that a class uses cannot be removed.
- FR-002: When an operator or principal saves the timetable of a class, academic shall refuse a subject the class does not
  have, an hour the day does not have, and a teacher who would be in two classes in the same hour of the same weekday.
- FR-003: When a subject or its teacher changes in a class, academic shall apply the same clash rule. A subject that leaves
  the class takes its lessons with it.
- FR-004: Every teacher, homeroom teacher, operator and principal of the unit shall read the timetable of every class.
- FR-005: When a teacher opens a week, academic shall list their planned lessons, joining consecutive hours of one
  subject, with the journal of each. A principal shall read everybody's.
- FR-006: When a teacher writes about a lesson of a subject they teach, academic shall save whether it took place, the
  material and an optional note, from the day itself until 14 days later. A repeated request changes nothing.
- FR-007: A lesson counts as missing a journal when it is planned, its day has come and the school was open. Days before
  the class's timetable last changed are not judged. Without a confirmed calendar every weekday in the timetable counts.
- FR-008: When somebody who reads the timetable prints it, the web shall print the class or teacher shown, or every class,
  one landscape A4 sheet each.
- BR-001: A journal keeps its author. A later change of teacher or timetable never moves or removes it.

## UX

- UX-001: Lengths are typed and times follow, so changing one break moves the rest of the day.
- UX-002: To fill a week, pick a subject, then press its hours. An hour where the teacher is busy says in which class.
- UX-003: A teacher lands on their own week, a principal on who still has journals to write.
- UX-004: The form asks not to name a pupil in a note.

## Contract

| Operation            | Method and path                                      | Permission                  | Precondition | Success            | Errors (codes)                                             | Covers         |
| -------------------- | ---------------------------------------------------- | --------------------------- | ------------ | ------------------ | ---------------------------------------------------------- | -------------- |
| `getTimetable`       | GET /academic/timetables/{schoolYearId}              | `academic.timetable.read`   | —            | 200 Timetable      | `not-found`                                                | FR-004         |
| `saveLessonHours`    | PUT /academic/timetables/{schoolYearId}/hours        | `academic.timetable.update` | version      | 200 LessonHours    | `lesson-hours-in-use`, `validation-failed`                 | FR-001         |
| `saveClassTimetable` | PUT /academic/classes/{classGroupId}/timetable       | `academic.timetable.update` | version      | 200 ClassTimetable | `teacher-clash`, `lesson-hour-missing`, `teaching-invalid` | FR-002         |
| `listJournal`        | GET /academic/journal                                | `academic.journal.read`     | —            | 200 JournalWeek    | `not-found`, `validation-failed`                           | FR-005, FR-007 |
| `saveJournal`        | PUT /academic/journal/{teachingId}/{day}/{firstHour} | `academic.journal.update`   | version      | 200 JournalEntry   | `journal-closed`, `not-found`, `validation-failed`         | FR-006         |

`saveClassTeaching` (0033) also answers `teacher-clash`. Every operation needs the flags `grading.report_cards` and
`academic.timetable`, both off for every real unit until their specs are approved, and answers `timetable-off` without the
second. `attendance.SchoolDays` tells academic which days are open.

## Data

`academic.school_week` and `lesson_hour` (per school year), `timetable` and `lesson` (per class), `journal_entry`. Row-level
security is forced on all five. The application role can delete lessons and hours, never a journal. Writes that place
teachers in one school year wait for each other, so two people saving at once cannot create a clash.

## Threat model

| Abuse or failure                                | Control                                                             |
| ----------------------------------------------- | ------------------------------------------------------------------- |
| A teacher reads or writes a colleague's journal | Reads are limited to the caller's staff ID; writes need the subject |
| A journal is written afterwards for show        | FR-006 closes it after 14 days; every change is audited             |
| A pupil is described in a note                  | The form asks not to; notes never reach logs or the audit trail     |
| Two people save clashing timetables together    | One lock per school year, clash check in the same transaction       |
| Another unit reads the timetable                | Forced row-level security                                           |

## Acceptance Criteria

- AC-001 (FR-001): lessons are numbered around a break, a teacher cannot save hours, and an hour in use stays.
- AC-002 (FR-002, FR-003): the same teacher is refused in a second class, both through the timetable and through the list
  of teachers.
- AC-003 (FR-005): a teacher reads two own lessons where the principal reads three, and the office is refused.
- AC-004 (FR-006): repeating a journal changes nothing, an old version is refused, and tomorrow and day 15 are refused.
- AC-005 (FR-007, BR-001): Thursday is not missing when the timetable began on Friday, and the journal of a removed subject
  is still read by its author.
- AC-006 (UX-001 to UX-003): from bells to a journal read by the principal, at 360 px and 1280 px on the real API.

## Open Questions

- For Fariz: may a teacher write a journal up to 14 days later? Chosen as a start; schools may want it shorter.
- For Fariz: should the curriculum deputy, who has no role of their own yet, read all journals?

## Changes

- 24 December 2026: first version.

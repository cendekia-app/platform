# 0035. Timetable and teaching journal

Status: Adopted for build under Fariz's delegation, 2026-12-30; awaiting his review.
Owner: Fariz
Lane: 3
Release: v0.6.0
Epics: EP-38, EP-39
Modules: academic, attendance, access, roster, people, audit
Depends on: 0005 (permissions), 0006 (flags), 0007 (classes and staff), 0009 (audit), 0022 (school days), 0033 (subjects and teachers)
Updated: 2026-12-30

## Objective

The school sets its bells once and fills each class's week on one screen that will not place a teacher in two classes at
once. Every teacher then has their own week, and writes what they taught against it in a minute. The principal sees which
lessons still have no journal without collecting books, and how many hours each teacher teaches. A class that splits
for one lesson has each group and its teacher in the same timetable, and each family sees its own child's week.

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
- A class splits for one lesson by religion, an elective or a language level. [Issue #982](https://github.com/cendekia-app/platform/issues/982)
- Pupils have a right to religious education in their own religion (UU 20/2003 art. 12(1)(a); not checked). The school
  decides its groups; Cendekia records no religion and infers none.
- Teaching load is often compared with a weekly minimum for certified teachers (the figure and its rule were not
  checked), so the report adds up lessons and minutes and judges nothing.

- [Issue #989](https://github.com/cendekia-app/platform/issues/989) describes the duty desk and room conflicts.
  [0081](0081-school-goods.md) stores a room label, with no shared room register. Permendikdasmen 11/2025 (not checked)
  supplies no calculation here. The load report continues to count the weekly timetable.

## Non-Goals

- Making a timetable automatically, substitute pay and duty-hour credits.
- Groups across classes, attendance per lesson, lesson plans per group, and exporting the timetable to a file.
- Scores and report cards per group: the subject's teacher of the class keeps them (0033).
- Showing families the journal, the teachers or another group's lessons.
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
- FR-009: When an operator or principal saves the pupil groups of a class, academic shall keep divisions of two to ten
  named groups, each with a subject of the class and its own teacher, and pupils of the class today. A pupil is in at most
  one group of a division.
- FR-010: While a class has a division, academic shall list the pupils of the class who are in none of its groups, and
  the web shall show that list with the divisions and with the timetable.
- FR-011: When a timetable is saved, one hour shall hold either one lesson of the whole class or lessons of different
  groups of one division. FR-002 and FR-003 count a group's own teacher, also across groups and classes.
- FR-012: A journal of a group's lesson is written by the group's teacher and belongs to that group. A lesson of the whole
  class works as before.
- FR-013: When a group or a division is removed, its lessons leave the timetable; its journals stay (BR-001).
- FR-014: When a principal or operator chooses a day, academic shall add up, per teacher, the lessons and minutes of the
  timetable of the school year in force on that day, by class, subject and group. A day before the first kept timetable
  shall be said to be unknown, never shown as no lessons.
- FR-015: When a principal or operator exports the teaching load, the web shall write the rows shown to a spreadsheet file.
- FR-016: When a guardian or pupil opens the child's page, academic shall show the week of the child's class today: hour,
  subject and group, with only the child's own groups. The read is audited.
- FR-017: When an operator or principal marks a dated block vacant or assigns it, academic shall offer and accept
  only another teacher available throughout the block. The school can leave a task. No absence reason is collected.
- FR-018: When assigned, only the replacement shall see the task in their own journal and write for that exact date,
  subject, group and span, even after a later change of recurring teacher. A vacancy has no writer. A written block cannot be reassigned.
- FR-019: When two scheduled teachers exchange duties, academic shall change both dated blocks together or neither,
  preserving groups, subjects, recurring lessons and teaching load. Until either day has passed or either journal
  exists, an operator or principal may undo the exchange from either lesson. Restore both teachers in one transaction,
  audit both changes and allow a substitute to be assigned to either lesson. While undo is available it is the only
  change allowed. Afterwards, an unwritten half from today onwards may be marked vacant or assigned a free substitute
  without changing the finished half.
- FR-020: When a class timetable names rooms, academic shall refuse repeated use of a trimmed, case-insensitive room
  in any hour of the year's week across all classes and groups, including later hours of a block.
- FR-021: When pupils or guardians read this week's lessons, academic shall include the room and dated change status
  only for their lessons. Neither staff details nor tasks are returned.
- BR-002: Pupil names in groups are read only with `academic.pupil_group.read`. Audit entries of groups carry counts, no
  names and no pupil IDs.
- BR-001: A journal keeps its author. A later change of teacher or timetable never moves or removes it. Within the
  FR-006 window its author may still correct the text and outcome for the original span.

## UX

- UX-001: Lengths are typed and times follow, so changing one break moves the rest of the day.
- UX-002: To fill a week, pick a subject, then press its hours. An hour where the teacher is busy says in which class.
- UX-003: A teacher lands on their own week, a principal on who still has journals to write.
- UX-004: The form asks not to name a pupil in a note.
- UX-005: Groups are set per class on one screen; pupils without a group are named there first.
- UX-006: In the timetable a divided hour shows every group with its teacher.
- UX-007: The load screen opens on today, one row per teacher with lessons and minutes, and opens to the classes behind it.

- UX-008: Choose a date, find vacancies by class and group, and select a free teacher or a second dated lesson.

## Contract

- GET /academic/timetables/{schoolYearId}/cover/{day} (getLessonCover, academic.timetable.update) returns a
  CoverDay with dated blocks, status, task, version and available teachers.
- PUT on the same path (saveLessonCover, same permission, If-Match) takes CoverForm with block, task and either
  replacement, vacancy, reset or swap partner. While canUndo is true, a reset on either half restores both. Returns CoverDay. Missing lessons return 404, stale versions 412
  and invalid or conflicting assignments 422. Both operations use the timetable switch. No new event.
- LessonPost adds optional room, JournalLesson adds task and ChildLesson adds room and change status.
  Store dated exceptions in academic.lesson_cover under forced tenant isolation. Audit writes without task text.

| Operation            | Method and path                                      | Permission                  | Precondition | Success            | Errors (codes)                                             | Covers         |
| -------------------- | ---------------------------------------------------- | --------------------------- | ------------ | ------------------ | ---------------------------------------------------------- | -------------- |
| `getTimetable`       | GET /academic/timetables/{schoolYearId}              | `academic.timetable.read`   | —            | 200 Timetable      | `not-found`                                                | FR-004         |
| `saveLessonHours`    | PUT /academic/timetables/{schoolYearId}/hours        | `academic.timetable.update` | version      | 200 LessonHours    | `lesson-hours-in-use`, `validation-failed`                 | FR-001         |
| `saveClassTimetable` | PUT /academic/classes/{classGroupId}/timetable       | `academic.timetable.update` | version      | 200 ClassTimetable | `teacher-clash`, `lesson-hour-missing`, `teaching-invalid` | FR-002         |
| `listJournal`        | GET /academic/journal                                | `academic.journal.read`     | —            | 200 JournalWeek    | `not-found`, `validation-failed`                           | FR-005, FR-007 |
| `saveJournal`        | PUT /academic/journal/{teachingId}/{day}/{firstHour} | `academic.journal.update`   | version      | 200 JournalEntry   | `journal-closed`, `not-found`, `validation-failed`         | FR-006         |

| `getTeachingLoad` | GET /academic/timetables/{schoolYearId}/load | `academic.load.read` | — | 200 TeachingLoad | `not-found` | FR-014 |
| `getPupilGroups` | GET /academic/classes/{classGroupId}/groups | `academic.pupil_group.read` | — | 200 PupilGroups | `not-found` | FR-009, FR-010 |
| `savePupilGroups` | PUT /academic/classes/{classGroupId}/groups | `academic.pupil_group.update` | version | 200 PupilGroups | `pupil-group-invalid`, `teaching-invalid`, `teacher-clash` | FR-009, FR-013 |
| `getChildTimetable` | GET /academic/family/timetable | `academic.child_week.read` | child | 200 ChildTimetable | `child-not-found`, `timetable-off` | FR-016 |

`saveClassTimetable` also answers `lesson-group-mixed`. A lesson may carry `groupId`, the timetable lists the groups
without their pupils, and `listJournal` and `saveJournal` carry the group (`?groupId=` when writing). Every added field is
optional, so a lesson of the whole class is written as before.

`saveClassTeaching` (0033) also answers `teacher-clash`. Every operation needs the flags `grading.report_cards` and
`academic.timetable`, both off for every real unit until their specs are approved, and answers `timetable-off` without the
second. `attendance.SchoolDays` tells academic which days are open.

## Data

`academic.school_week` and `lesson_hour` (per school year), `timetable` and `lesson` (per class), `journal_entry`.
`class_grouping` (a version per class), `pupil_group` and `group_member`, and `load_snapshot` (the teaching load of a year
from each day it changed). `lesson` and `journal_entry` gain an empty-able `group_id`; rows written before stay lessons of
the whole class. The family role reads the lessons of the child's class and own groups, nothing else. Row-level
security is forced on all of them. The application role can delete lessons and hours, never a journal. Writes that place
teachers in one school year wait for each other, so two people saving at once cannot create a clash.

## Threat model

| Abuse or failure                                | Control                                                             |
| ----------------------------------------------- | ------------------------------------------------------------------- |
| A teacher reads or writes a colleague's journal | Reads are limited to the caller's staff ID; writes need the subject |
| A journal is written afterwards for show        | FR-006 closes it after 14 days; every change is audited             |
| A pupil is described in a note                  | The form asks not to; notes never reach logs or the audit trail     |
| Two people save clashing timetables together    | One lock per school year, clash check in the same transaction       |
| Another unit reads the timetable                | Forced row-level security                                           |
| A group list tells who follows which religion   | Names need `academic.pupil_group.read`; audit keeps counts only     |
| A family reads another group or child           | The family role's policies limit lessons to the child's own groups  |

## Acceptance Criteria

- AC-001 (FR-001): lessons are numbered around a break, a teacher cannot save hours, and an hour in use stays.
- AC-002 (FR-002, FR-003): the same teacher is refused in a second class, both through the timetable and through the list
  of teachers.
- AC-003 (FR-005): a teacher reads two own lessons where the principal reads three, and the office is refused.
- AC-004 (FR-006): repeating a journal changes nothing, an old version is refused, and tomorrow and day 15 are refused.
- AC-005 (FR-007, BR-001): Thursday is not missing when the timetable began on Friday, and the journal of a removed subject
  can still be read and corrected by its author, including a substitute, within FR-006 for the same span.
- AC-006 (UX-001 to UX-003): from bells to a journal read by the principal, at 360 px and 1280 px on the real API.

- AC-007 (FR-009, FR-010, BR-002): a pupil is refused in two groups of a division, a pupil in none is listed, a teacher
  is refused the group list, and the audit trail holds no pupil.
- AC-008 (FR-011): two groups share an hour; a whole-class lesson beside them, and the same teacher for both or in another
  class at that hour, are refused.
- AC-009 (FR-012, FR-013, BR-001): each group's teacher writes their own journal of the same hour, a colleague's group is
  refused, and journals of a removed group stay.
- AC-010 (FR-014): the lessons and minutes per teacher equal the timetable of the chosen day, an earlier day keeps its
  numbers after a change, and a teacher is refused.
- AC-011 (FR-016): two children of one class in different groups each see only their own group's lesson, and another
  family's child is not found.
- AC-012 (FR-015, UX-005 to UX-007): groups, load and the child's week work on the real API at 360 and 1280 px, with one
  refusal each.
- AC-013 (every new table): another unit sees no row of `class_grouping`, `pupil_group`, `group_member` or
  `load_snapshot`.

- AC-014 (FR-017, FR-018): a teacher busy in the second hour is absent from choices and refused on save. A free
  substitute sees the task and writes only that group's block. The original teacher loses that block.
  Change the regular teacher afterwards. Only the dated substitute sees the task and can write that past lesson.
- AC-015 (FR-019): swap two dates and verify both journals, the following week and unchanged teaching load.
  Undo from one date, verify both original teachers and both audit entries, then assign a substitute. Refuse undo
  from either side once one journal exists or one day has passed. Neither lesson changes on refusal.
  In either case, allow vacancy or a free substitute on the remaining unwritten date and leave the finished half intact.
- AC-016 (FR-020): another class or simultaneous group cannot reserve the second hour of a double booking.
- AC-017 (FR-021): a child and guardian see a change in their group without private text or another group's change.
- AC-018 (UX-008): another unit sees no exception. Exercise the real screen and a refusal at 360 and 1280 px.

## Open Questions

- For Fariz: who manages cover? Built for operators and principals using the existing timetable permission.
- For Fariz: what moves in a swap? Built as exchanging teachers on two unchanged lesson blocks.
- For Fariz: how are vacancies known? Built as manual marks per block, without an absence register.
- For Fariz: how are rooms identified? Built as weekly labels up to 100 characters following 0081.
- For Fariz: how long is a task? Built with the journal topic limit of 300 characters.

- For Fariz: may a teacher write a journal up to 14 days later? Chosen as a start; schools may want it shorter.
- For Fariz: should the curriculum deputy, who has no role of their own yet, read all journals?
- For Fariz: who sees the teaching load? Built: principal and operator. A teacher does not see it, also not their own.
- For Fariz: who sees which pupil is in which group? Built: principal and operator only; a group's teacher sees no list.
- For Fariz: may a group's teacher score or plan the subject? Built: no, the subject's teacher of the class does.
- For Fariz: should a timetable changed later the same day replace that day's load? Built: yes, the last save of a day counts.
- For Fariz: should families see the teacher's name in the child's week? Built: no.
- For Fariz: may a division leave pupils out, as for an optional elective? Built: yes; they are listed, not refused.

## Changes

- 24 December 2026: first version.
- 30 December 2026: teaching load and pupil groups moved out of Non-Goals, with the child's week (#982).
- 30 December 2026: dated cover, swaps and room bookings (#989).

# 0041. Lesson plans, materials and assignments

Status: Adopted for build under Fariz's delegation, 2026-12-24; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.7.0
Epics: EP-46
Modules: learning, grading, academic, access, roster, people, audit
Depends on: 0005 (permissions), 0006 (flags), 0007 (classes), 0009 (audit), 0033 (grade book), 0035 (timetable), 0040 (marks from outside the grade book)
Updated: 2026-12-24

## Objective

A teacher opens the week, sees which lessons have no plan yet, and writes one plan for all the meetings it covers. They
give an assignment to every class at once, tick who handed it in, type the scores and send them to the grade book. The
principal sees which lessons are planned without collecting documents.

## Evidence and assumptions

- A lesson plan holds at least its goals, its steps and its assessment: Regulation of the Minister of Primary and Secondary
  Education 1/2026 on process standards, article 5, signed 2 January 2026, read in the
  [official text](https://peraturan.go.id/files/permendikdasmen-no-1-tahun-2026.pdf). It prescribes no layout, so the form
  asks for these three and nothing else is required.
- Schools under the Ministry of Religious Affairs may follow their own rules. Not checked.
- EP-46 asks for materials that cost little data, states for an assignment, and care around discussions between children.
  [Roadmap](../ROADMAP.md)
- Assumption: until pupils have an account, assignments are handed in on paper or in a chat group, and the teacher records it.

## Non-Goals

- Pupils who read materials or hand in work on screen, feedback to a pupil, and discussions. They need the pupil's account.
- Files and pictures as material. They need the file storage of 0004. A link or a text covers what is needed now.
- Approval of lesson plans by the principal: the regulation asks for reflection, not for a signature.
- Plans written by AI, and a national list of learning goals.

## Requirements

- FR-001: When a teacher saves a plan for a subject they teach, learning shall keep its topic, class level, number of
  meetings, goals, steps, assessment and materials. A plan can be saved unfinished and says so until all three parts of
  BR-001 are written.
- FR-002: A material has a name and a text, an `https` link or both. Texts print as a handout.
- FR-003: When the author shares a plan, teachers of the same subject shall read, use and copy it. A principal reads all.
  Only the author changes or archives a plan.
- FR-004: When a teacher puts a plan on meetings, learning shall accept only their own classes in the plan's subject. A meeting
  has one plan. Archiving a plan leaves its meetings as they were.
- FR-005: When a teacher opens a week, the web shall show each lesson of their timetable with its plan, or that it has none.
  A principal first sees how many lessons of each teacher have a plan.
- FR-006: When a teacher gives an assignment to one or more classes they teach, learning shall keep one per class, with the
  day it was given, the day it is due and whether it is scored.
- FR-007: When a teacher records work, learning shall keep per pupil `handed_in`, `late`, `missing` or `excused` and, for a
  scored assignment, a score from 0 to 100. Only what changed is sent, and an old version is refused.
- FR-008: When a teacher sends the scores, learning shall refuse while a pupil is open (BR-002), and grading shall add one
  assessment to the grade book or update the name, topic and scores of the one it added before. Its kind and weight as
  they stand in the grade book stay, and so does a remedial score.
- FR-009: An assignment can be taken back until the first record, and clearing that record does not bring it back. With scores it stays scored.
- FR-010: When any of these writes succeeds, learning shall audit it in the same transaction without texts, names or scores.
  Opening the work of a class shall be recorded as a sensitive read.

## Business Rules

- BR-001: A plan is complete with goals, steps and assessment.
- BR-002: A pupil is open while nothing is recorded, or when their work came in without a score. Work that never came in
  gets no score by itself: whether it counts as zero is the teacher's decision.
- BR-003: Assignments are never ranked between pupils or classes.

## User experience

- UX-001: The week is the first page. From a lesson without a plan the teacher writes one or picks an existing one, and it
  goes to that lesson.
- UX-002: "Everybody handed it in" fills the class at once, so only the exceptions are typed.
- UX-003: On a phone each pupil is one row with the state and the score in reach.
- UX-004: Words: Rencana mengajar, Bahan ajar, Tugas, Mengumpulkan, Terlambat, Belum mengumpulkan, Dibebaskan, Kirim ke buku
  nilai.

## Contract

Base `/api/v1/learning`. Changes take `If-Match`; creations take `Idempotency-Key`.

| Operation              | Method and path                          | Permission                   | Success | Errors (codes)                            | Covers         |
| ---------------------- | ---------------------------------------- | ---------------------------- | ------- | ----------------------------------------- | -------------- |
| `listLessonPlans`      | GET /plans                               | `learning.plan.read`         | 200     | —                                         | FR-003         |
| `createLessonPlan`     | POST /plans                              | `learning.plan.update`       | 201     | `learning-subject-invalid`                | FR-001, FR-002 |
| `getLessonPlan`        | GET /plans/{planId}                      | `learning.plan.read`         | 200     | `not-found`                               | FR-003         |
| `updateLessonPlan`     | PUT /plans/{planId}                      | `learning.plan.update`       | 200     | `not-found`                               | FR-001, FR-003 |
| `listLessonSchedule`   | GET /schedule                            | `learning.plan.read`         | 200     | `validation-failed`                       | FR-005         |
| `planLessons`          | POST /schedule                           | `learning.plan.update`       | 204     | `learning-class-invalid`, `not-found`     | FR-004         |
| `listAssignments`      | GET /assignments                         | `learning.assignment.read`   | 200     | —                                         | FR-006         |
| `createAssignments`    | POST /assignments                        | `learning.assignment.update` | 201     | `learning-class-invalid`                  | FR-006         |
| `getAssignment`        | GET /assignments/{assignmentId}          | `learning.assignment.read`   | 200     | `not-found`                               | FR-007         |
| `updateAssignment`     | PUT /assignments/{assignmentId}          | `learning.assignment.update` | 200     | `learning-has-work`                       | FR-006, FR-009 |
| `discardAssignment`    | POST /assignments/{assignmentId}/discard | `learning.assignment.update` | 204     | `learning-has-work`                       | FR-009         |
| `saveAssignmentWork`   | PATCH /assignments/{assignmentId}/work   | `learning.assignment.update` | 200     | `learning-unscored`, `validation-failed`  | FR-007         |
| `sendAssignmentScores` | POST /assignments/{assignmentId}/send    | `learning.assignment.update` | 200     | `learning-incomplete`, `gradebook-locked` | FR-008         |

Every operation needs the flags `grading.report_cards` and `learning.class_work`, both off by default, and answers
`learning-off` without them, `learning-no-staff-record` for a writer without a staff record, and `learning-unavailable` when
another module failed. The week itself comes from `listJournal` (0035); the web lays the plans over it, so `academic` needs no
change. A unit without a timetable still writes plans and gives assignments.

## Data

| Table                 | Holds                                                                                 |
| --------------------- | ------------------------------------------------------------------------------------- |
| `learning.plan`       | Author, subject, level, topic, meetings, the three texts, materials, shared, archived |
| `learning.meeting`    | Which plan a teaching row follows on a day                                            |
| `learning.assignment` | The class, days, text, whether it is scored, and which version went to the grade book |
| `learning.submission` | One pupil's state and score                                                           |

All carry `unit_id`, `FORCE ROW LEVEL SECURITY` and the tenancy policy. A pupil's account later adds what they hand in to
`submission`; states and scores stay as they are.

## Threat model

| Risk                                            | Control                                                              |
| ----------------------------------------------- | -------------------------------------------------------------------- |
| A teacher reads or changes another class's work | The teaching row is checked on every request; others get `not-found` |
| A link in a shared plan runs a script           | Only `https` addresses without a login are kept                      |
| Scores are sent twice or to a closed grade book | One assessment per source; grading refuses a handed-in book          |
| Texts, names or scores leak through logs        | FR-010                                                               |
| Another unit reads anything                     | Forced row-level security                                            |

## Acceptance Criteria

- AC-001 (FR-001, FR-002, BR-001): an unfinished plan is kept and marked; a link that is not `https` is refused.
- AC-002 (FR-003): a colleague reads a plan only once it is shared and never changes it; the office is refused.
- AC-003 (FR-004): a class of another teacher or another subject is refused as a whole; archiving leaves the meetings.
- AC-004 (FR-006, FR-009): repeating a creation gives the same assignments; a recorded one cannot be taken back.
- AC-005 (FR-007, BR-002): the rules for states and scores hold for every combination.
- AC-006 (FR-008): an open class is refused; sending twice leaves one assessment; missing work gets no score.
- AC-007 (FR-010): audit entries and logs hold no text, name or score; another unit sees nothing.
- AC-008 (FR-005, UX-001 to UX-003): from an unplanned lesson to a score in the grade book, at 360 px and 1280 px on the real
  API.

## Open Questions

- For Fariz: should a principal be able to leave a note on a plan? Built as: no, they read.
- For Fariz: do madrasahs need other parts than the three of the process standards?

## Changes

- 24 December 2026: first version.

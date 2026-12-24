# 0033 Scores and report cards

Status: Adopted for build under Fariz's delegation, 2026-12-24; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.6.0
Epics: EP-39, EP-40, EP-41
Modules: academic, grading, roster, people, attendance, access, audit
Depends on: 0004, 0005, 0006, 0007, 0008, 0009, 0022, 0028
Updated: 24 December 2026

## Objective

A teacher enters each score once, and at the end of the semester the report card is already there: the final score and
its description come from the scores, the absences from the daily register, and the homeroom teacher adds what only
they know. Success: a class of 32 has its report cards approved and printed without anyone copying a number.

## Evidence and assumptions

- The ministry's 2025 guide on learning and assessment
  ([guide](https://repositori.kemendikdasmen.go.id/33290/1/Panduan%20Pembelajaran%20Asesmen.pdf), pages 56 to 70 and
  appendix 10) lists the least a report card holds from SD to SMK: identity, school, class, semester, subjects, score,
  description, the homeroom teacher's note, absences and extracurricular activities, with _kokurikuler_ beside them.
- The same guide lets a school average its summative scores or weight them, and says that formative results do not
  count towards the report. A description names the strongest result and the one that needs work, in positive words.
- For early childhood it asks for growth, a narrative per learning area, _kokurikuler_ and a space for the parents'
  reflection, without scores.
- Reporting happens at least once each semester. The school chooses the format and how it decides on promotion.
- No public API of e-Rapor or RDM was verified ([external systems](../architecture/external-systems.md)), so the school
  gets a worksheet to copy from.
- The official e-Rapor manuals of version 2025.1 for [SD](https://ditsd.kemendikdasmen.go.id/s/erapor2025) (20 November
  2025, pages 122 to 126) and [SMA](https://sma.kemendikdasmen.go.id/erapor/aplikasi-e-rapor-versi-tahun-2026) (pages 142
  to 145) say that scores are imported only from the file the school's own e-Rapor makes for one class and subject. It
  names pupils by NISN and marks learning goals with codes of that installation; some of its columns are hidden. A file
  made by Cendekia is therefore not offered as an import. The directorate still lists 2025.1 on 24 December 2026.
- RDM: the [official portal](https://rdm.kemenag.go.id) shows no manual or template without an account. Nothing about its
  import is confirmed.
- The card that e-Rapor SD 2025.1 prints (manual, page 104) puts religion in the general group, elective subjects in their
  own, and numbers each group from one.
- PRD: Cendekia never withholds a report card over an unpaid bill.
- Assumption: a subject has one teacher per class, and parallel classes may have different teachers.

## Non-Goals

- Timetable, teaching journal, lesson plans and the question bank (EP-38, the rest of EP-39 and EP-40).
- Portfolios, class rankings, leaderboards, and comparing teachers.
- Descriptions drafted by AI (EP-53). They are composed from the teacher's own words by a fixed rule.
- Reading report cards as a guardian. It follows with the family portal (0025); until then the school prints them.
- The promotion decision, which 0028 owns, and diplomas.

## Requirements

### Subjects and teachers

- FR-001: When an operator or principal adds the subjects of the unit's level, academic shall add the subjects of that
  level's national structure that the unit does not have yet. It shall add, rename, reorder and archive single
  subjects. A subject is reported with a score or as a narrative.
- FR-002: When an operator or principal saves who teaches a class, academic shall hold one active teacher per subject
  in that class. A subject left out of the class disappears from its report; its scores stay and come back with it.

### Scores

- FR-003: When a teacher opens a class they teach, grading shall show the pupils of that class in that semester with
  every assessment, the final score and the description. A teacher shall see only their own subjects; a homeroom
  teacher also reads the other subjects of their class.
- FR-004: When a teacher sets up the assessments of a subject, grading shall save for each a title, what it assessed
  in words that fit a description, whether it covers one topic or the whole semester, and its weight. The teacher
  chooses average or weighted, and the score that counts as reached (75 unless changed).
- FR-005: When a teacher saves scores, grading shall save each as a whole number from 0 to 100, with an optional score
  after remedial work, or mark that the pupil was excused from it. The higher of the two scores counts; both stay
  visible.
- FR-006: While a subject has scores, grading shall compute the final score as the average, or the weighted average,
  of what counts for the pupil, rounded half up, and compose the description: the strongest topic, and the weakest when
  it is below the score to reach. A teacher may replace the description and return to the composed one.
- FR-007: When a teacher hands in a subject, grading shall refuse it while a pupil lacks a score that is not excused,
  or while a narrative is empty, and name how many. After that the scores do not change until the subject is returned.
- FR-008: When the homeroom teacher of the class or a principal returns a subject with a reason, grading shall open it
  to its teacher again, unless the class is already with the principal or published.

### Report cards

- FR-009: When a homeroom teacher opens the reports of their class, grading shall show which subjects are handed in,
  and for each pupil the absences, the note, _kokurikuler_ and extracurricular activities. It shall offer the absences
  of the daily register where that is complete.
- FR-010: When a homeroom teacher sends the class to the principal, grading shall refuse it while a subject is not
  handed in or a pupil's absences are missing.
- FR-011: When a principal publishes the class, grading shall in one transaction issue a numbered report card for each
  pupil, holding everything it shows. An issued card never changes.
- FR-012: When a principal sends the class back, or reopens a published one, with a reason, the homeroom teacher can
  change it. Publishing again issues a next revision for each pupil whose card differs; the earlier ones stay
  readable.
- FR-013: When anyone with access opens the reports of a class or a pupil, grading shall show them as they will be
  printed, and mark those that are not issued as drafts. Subjects stand under their group: general with
  religion, elective, local content.
- FR-014: When an operator, a principal or the homeroom teacher exports a class, the export shall hold one row per
  pupil and subject with the score and description, to copy into e-Rapor or RDM.
- FR-015: When a school year is being closed (0028), grading shall warn how many pupils got no report card in the
  last four months, when the unit keeps scores here.
- FR-016: When any of these writes succeeds, grading and academic shall audit it in the same transaction without
  names, scores or texts. Opening the reports of a class shall be recorded as a sensitive read.

## Business Rules

- BR-001: A score belongs to a pupil, an assessment and a semester. Pupils are those placed in the class on the last
  day of the semester, or today while it runs. Scores of a pupil who left stay stored and are not shown.
- BR-002: A pupil with no score that counts has no final score, and the report says so.
- BR-003: Nothing in this spec reads or shows a pupil's bills or savings.
- BR-004: The words of a composed description follow the score to reach: below it _cukup_, and above it _baik_ and
  _sangat baik_ in the lower and upper half of what remains.
- BR-005: The role `teacher` (Guru mapel) sees only what it teaches. A homeroom teacher may teach as well.
- BR-006: A subject is never deleted once a class used it; it is archived.

## Quality Requirements

- NFR-001: The score table of 40 pupils and 12 assessments opens within 1 second on the reference database.
- NFR-002: Two devices saving the same subject never overwrite each other silently.

### User Experience

- UX-001: On a desk the scores are a table that moves with Enter, Tab and the arrow keys. On a phone the teacher picks
  one assessment and fills in one column.
- UX-002: What is not saved yet is counted beside the save button, and leaving the page asks first.
- UX-003: The report page answers "whose turn is it" for every class.
- UX-005: The card is laid out like the one e-Rapor 2025.1 prints (SD manual p. 121, SMA manual p. 130) and has no letterhead.
  The pupil's details stand on top of every page; the class, name, NIS and page number stand at its foot, counted per pupil.
  Boxes for project work, the homeroom teacher's note and the parents' response print also when they are empty. The three
  signatures share one line, with place, date and staff number where the school recorded them.
- UX-004: Words: Mata pelajaran, Pengajar, Penilaian, Nilai akhir, Remedial, Rapor, Kokurikuler, Terbitkan.

## Contract

### Operations (`academic`, base `/api/v1/academic`)

| Operation           | Method and path                        | Permission                 |
| ------------------- | -------------------------------------- | -------------------------- |
| `listSubjects`      | `GET /subjects`                        | `academic.subject.read`    |
| `createSubject`     | `POST /subjects`                       | `academic.subject.create`  |
| `updateSubject`     | `PATCH /subjects/{subjectId}`          | `academic.subject.update`  |
| `addSubjectPreset`  | `POST /subjects/preset`                | `academic.subject.create`  |
| `listTeaching`      | `GET /teaching`                        | `academic.teaching.read`   |
| `saveClassTeaching` | `PUT /classes/{classGroupId}/teaching` | `academic.teaching.update` |

### Operations (`grading`, base `/api/v1/grading`)

`{book}` is `/gradebooks/{teachingId}/{semesterId}` and `{class}` is `/class-reports/{classGroupId}/{semesterId}`.

| Operation            | Method and path        | Permission                    |
| -------------------- | ---------------------- | ----------------------------- |
| `listGradebooks`     | `GET /gradebooks`      | `grading.gradebook.read`      |
| `getGradebook`       | `GET {book}`           | `grading.gradebook.read`      |
| `saveGradebookPlan`  | `PUT {book}/plan`      | `grading.gradebook.update`    |
| `saveScores`         | `PATCH {book}/scores`  | `grading.gradebook.update`    |
| `submitGradebook`    | `POST {book}/submit`   | `grading.gradebook.submit`    |
| `returnGradebook`    | `POST {book}/return`   | `grading.gradebook.return`    |
| `listClassReports`   | `GET /class-reports`   | `grading.report_card.read`    |
| `getClassReport`     | `GET {class}`          | `grading.report_card.read`    |
| `saveClassReport`    | `PATCH {class}`        | `grading.report_card.update`  |
| `submitClassReport`  | `POST {class}/submit`  | `grading.report_card.submit`  |
| `publishClassReport` | `POST {class}/publish` | `grading.report_card.publish` |
| `returnClassReport`  | `POST {class}/return`  | `grading.report_card.return`  |
| `listClassCards`     | `GET {class}/cards`    | `grading.report_card.read`    |
| `listPupilCards`     | `GET /report-cards`    | `grading.report_card.read`    |

Writes take `If-Match`. A subject or class nobody has written yet has version 0, and its first write sends `"0"`.
Every operation of both modules sits behind the flag `grading.report_cards`, off by default.

### Errors

| Code                      | Status | Title                                          | When                  |
| ------------------------- | ------ | ---------------------------------------------- | --------------------- |
| `subject-taken`           | 409    | Mata pelajaran ini sudah ada                   | FR-001                |
| `teaching-invalid`        | 422    | Pilih mata pelajaran dan pengajar dari daftar  | FR-002                |
| `subject-preset-missing`  | 422    | Jenjang ini belum punya daftar mapel nasional  | FR-001                |
| `academic-unavailable`    | 503    | Data mata pelajaran belum bisa diperiksa       | another module failed |
| `gradebook-locked`        | 409    | Nilai sudah dikirim dan tidak bisa diubah      | FR-007, FR-008        |
| `gradebook-incomplete`    | 422    | Nilai belum lengkap                            | FR-007                |
| `gradebook-not-handed-in` | 409    | Nilai ini belum dikirim                        | FR-008                |
| `report-locked`           | 409    | Rapor sedang diperiksa atau sudah terbit       | FR-008, FR-009        |
| `report-incomplete`       | 422    | Rapor belum lengkap                            | FR-010                |
| `report-state`            | 409    | Status rapor sudah berubah                     | FR-011, FR-012        |
| `grading-off`             | 403    | Nilai dan rapor belum dibuka untuk sekolah ini | flag off              |
| `grading-no-staff-record` | 409    | Akun Anda belum terhubung ke data pegawai      | FR-003, FR-009        |
| `grading-unavailable`     | 503    | Data nilai belum bisa diperiksa                | another module failed |

### Module contracts

Academic offers `Teaching`: the active teaching rows of a school year, a class or a staff member, with the subject and
its place. Roster gains `Terms`: a semester with its year, and the classes of that year with the homeroom teacher on
a day. Attendance gains `Absences`: per pupil of a class the sick, excused and unexcused days of a semester,
and whether every school day so far has a register.

## Data

| Table                  | Holds                                                                                          |
| ---------------------- | ---------------------------------------------------------------------------------------------- |
| `academic.subject`     | Code, name, group, score or narrative, place, archived                                         |
| `academic.teaching`    | Class, school year, subject, teacher, active                                                   |
| `academic.class_plan`  | Version of a class's list                                                                      |
| `grading.gradebook`    | Teaching row, semester, method, score to reach, status `open` or `submitted`, reason of return |
| `grading.assessment`   | Title, topic, kind, weight, place                                                              |
| `grading.score`        | Score, remedial score, excused                                                                 |
| `grading.result`       | The teacher's own description for a pupil                                                      |
| `grading.class_report` | Class, semester, status `draft`, `submitted` or `published`, reason of return                  |
| `grading.pupil_report` | Absences, note, _kokurikuler_, activities, height and weight                                   |
| `grading.report_card`  | Pupil, semester, revision, everything the card shows, who published it. Append-only            |

All carry `unit_id`, `FORCE ROW LEVEL SECURITY` and the tenancy policy.

## Behaviour

```mermaid
stateDiagram-v2
    state "subject of a class" as S {
        [*] --> open
        open --> submitted: teacher, complete
        submitted --> open: returned with a reason
    }
    state "reports of a class" as R {
        [*] --> draft
        draft --> handed: homeroom teacher, every subject submitted
        handed --> published: principal
        handed --> draft: sent back with a reason
        published --> draft: reopened with a reason
    }
```

A write on a subject locks the class report row first, then the subject, so that a class cannot be sent while one of its
subjects changes.

## Threat model

| Risk                                        | Control                                                                       |
| ------------------------------------------- | ----------------------------------------------------------------------------- |
| A score is changed after publishing         | Subjects and classes lock; issued cards are append-only; reopening is audited |
| A teacher reads or changes another's scores | BR-005, checked against the teaching row on every request                     |
| A pupil's results leak to another unit      | Row-level security, audited reads                                             |
| Results or notes leak through logs          | FR-016, no names, scores or texts in logs, events or audit entries            |
| A debt holds back a report                  | BR-003                                                                        |

## Acceptance Criteria

- AC-001 (FR-001, FR-002): the list of a level is added once; saving a class twice keeps one teacher per subject; a
  removed subject returns with its scores.
- AC-002 (FR-003, BR-005): a teacher of another subject gets `not-found`; a homeroom teacher reads but cannot change it.
- AC-003 (FR-004, FR-005, FR-006): average and weighted scores follow the guide's examples; remedial never lowers a
  score; an excused assessment does not count; the final score lies between the lowest and highest that count.
- AC-004 (FR-007, FR-008): an incomplete subject is refused; a submitted one refuses scores; a return opens it.
- AC-005 (FR-009, FR-010): a class with a subject missing is refused; complete absences come from the register.
- AC-006 (FR-011, FR-012): publishing issues one card per pupil; reopening and publishing again adds a revision only
  where something changed; an issued card cannot be updated or deleted.
- AC-007 (NFR-002): a save from an old version is refused with the current one.
- AC-008 (FR-015, FR-016): the year closing warns; audit entries hold no names, scores or texts; another unit sees nothing.
- AC-009 (UX-001 to UX-003): the path from the subject list to the printed card works on the real API at 360 and 1280 px.

## Open Questions

- For Fariz: may a principal who is also the homeroom teacher publish their own class? Built as: yes, because a small
  TK often has one person in both roles, and the audit log shows it.
- For Fariz: how long are scores and cards kept after a pupil leaves? Built as: no erasing job. The privacy notice
  (0009) needs the period.
- Formats: a school that uses e-Rapor or RDM can give one import file from its own installation, without pupils. With it
  Cendekia can fill in the scores of that file. Until then the worksheet is copied by hand.

## Changes

- 24 December 2026: subject groups on the printed card; what the official e-Rapor manuals say about imports.
- 24 December 2026: first draft from the brief of v0.6.0 and the 2025 guide. The brief planned a separate assessment
  engine before grading. The engine waits until exams (EP-45) need the same scores, so that it is drawn from two real
  uses instead of one guess.
- 24 December 2026: the card follows the layout of the printed e-Rapor (UX-005). Staff numbers and the place are new, optional
  fields of a card; cards issued earlier print without them. Not there yet: the line about moving up a class in semester 2.

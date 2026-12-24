# 0061. Tahfizh: deposits, revision and juz exams

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.6.0
Epics: EP-43
Modules: tahfizh, access, people, roster, audit, apps/frontend/web
Depends on: 0005 (permissions), 0007 (people, classes), 0009 (audit), 0036 (guardian accounts), 0038 (student accounts), 0050 (school copy)
Updated: 2026-12-25

## Objective

A teacher of a memorisation circle (halaqah) records what each pupil recites in a few presses, in place of the paper
book the pupil carries. The teacher sees who stopped and which juz nobody has revised for a while. The guardian reads in
the portal how far the child is, and the school prints a report with the names of the surahs in Arabic.

## Evidence and assumptions

- Published guides of Indonesian tahfizh schools keep a book with two parts, new memorisation (ziyadah) and revision
  (murajaah). Each line has the date, the surah or pages, the juz, a mark and the teacher's initials, and the book is
  summed up every month ([example](https://new.ibnu-abbas.com/2018/03/05/pedoman-tahfiz-pptq-ibnu-abbas-klaten/)). A juz
  is heard in one sitting before the pupil goes on.
- No national rule for these marks was found. The spec uses three words teachers use, and leaves numbers to the juz exam.
- The Indonesian standard mushaf (MSI) starts juz 4, 7, 11, 20, 21 and 23 at another verse than the Madinah mushaf. The
  starts come from table 2 of the ministry's guide for checking a mushaf
  ([LPMQ](https://tashih.kemenag.go.id/uploads/1/2019-12/buku_pedoman_pentashihan_mushaf_al_quran.pdf)). That sentence
  also names juz 14, but its table starts juz 14 at 15:1, as Madinah does.
- Both count 6,236 verses in 114 surahs.
- Assumption: a pupil has one circle at a time, across classes. If wrong: a school with separate circles for new
  memorisation and revision needs two memberships.

## Non-Goals

- The text of the Quran, audio, recording and checking of recitation.
- Pages and lines. They differ per mushaf; surah and verse do not.
- A ranking of pupils, and messages to the guardian's phone.
- Certificates (syahadah) with a number.
- A mark in the grade book. Schools that grade tahfizh as a subject type it there (0033).

## Requirements

- FR-001: When the office or the principal makes a circle, tahfizh shall keep its name, its teacher and its pupils. A
  pupil who joins another circle leaves the first on that day.
- FR-002: When the teacher of a circle records a deposit, tahfizh shall keep the day, the kind (new, revision, or known
  before the school began), the first and the last verse, how it went (fluent, hesitant, repeat) and a note.
- FR-003: When a deposit is new or known before and is not marked repeat, tahfizh shall count its verses as memorised,
  each verse once.
- FR-004: When a teacher opens a circle, tahfizh shall show for each pupil the memorised juz, the last deposit and how
  many days ago it was, with the pupils who waited longest first.
- FR-005: When somebody opens a pupil, tahfizh shall show the share memorised of each juz, the day each juz was last
  revised, the deposits and the exams.
- FR-006: When a teacher records a juz exam, tahfizh shall keep the day, the juz, the mark from 0 to 100, whether the pupil
  passed and a note.
- FR-007: When a goal is set for a pupil, as a number of juz and a last day, tahfizh shall show the juz memorised against
  it.
- FR-008: When a record is wrong, the teacher of the circle or the principal shall void it with a reason. It stops
  counting and stays readable to staff.
- FR-009: When a guardian or a pupil opens the portal, tahfizh shall show the same progress for that child, without voided
  records, reasons or the names of other pupils.
- FR-010: When staff print a pupil's report, the sheet shall show the progress per juz with the names of the
  surahs in Arabic, the exams and two signatures.
- FR-011: When staff read or write a pupil's progress, tahfizh shall record it in the audit log without names or notes.

## Business Rules

- BR-001: A verse exists in the surah named, and the last verse does not come before the first.
- BR-002: A deposit or an exam lies between 30 days back and today. What a pupil knew before has no such limit.
- BR-003: The teacher of the circle and the principal write. The office and the principal manage circles. The principal
  reads every circle, a homeroom teacher also the pupils of their class, and the office no deposits.
- BR-004: A pupil without a circle keeps the history, and nobody adds to it.
- BR-005: A passed exam does not add memorised verses, and a failed one does not take them away.
- BR-006: Juz follow the MSI for every school. A total in juz counts complete juz only.

## Quality Requirements

- NFR-001: Two devices that send the same deposit record one.
- NFR-002: A pupil with 2,000 deposits opens within the normal limit of a page.

## User Experience

- UX-001: The page `Tahfizh` opens on the teacher's own circle. One press on a pupil opens the deposit form with the
  surah and verse where the last new deposit ended.
- UX-002: The thirty juz are small bars with their number, ten in a row, and a line below says the same in words.
- UX-004: A whole juz is one choice in the deposit form, for revision and for what a pupil knew before.
- UX-003: The marks are `Lancar`, `Kurang lancar` and `Ulang`. The word `Ulang` says that the verses do not count.

## Contract

| Operation             | Method and path                     | Permission                | Scope |
| --------------------- | ----------------------------------- | ------------------------- | ----- |
| `listHalaqahs`        | GET /tahfizh/halaqahs               | `tahfizh.halaqah.read`    | unit  |
| `createHalaqah`       | POST /tahfizh/halaqahs              | `tahfizh.halaqah.update`  | unit  |
| `updateHalaqah`       | PUT /tahfizh/halaqahs/{id}          | `tahfizh.halaqah.update`  | unit  |
| `listTahfizhProgress` | GET /tahfizh/progress               | `tahfizh.progress.read`   | unit  |
| `getStudentTahfizh`   | GET /tahfizh/students/{id}/progress | `tahfizh.progress.read`   | unit  |
| `recordDeposit`       | POST /tahfizh/deposits              | `tahfizh.progress.update` | unit  |
| `voidDeposit`         | POST /tahfizh/deposits/{id}/void    | `tahfizh.progress.update` | unit  |
| `recordJuzExam`       | POST /tahfizh/exams                 | `tahfizh.progress.update` | unit  |
| `voidJuzExam`         | POST /tahfizh/exams/{id}/void       | `tahfizh.progress.update` | unit  |
| `setTahfizhGoal`      | PUT /tahfizh/students/{id}/goal     | `tahfizh.progress.update` | unit  |
| `getChildTahfizh`     | GET /tahfizh/family/progress        | `tahfizh.progress.read`   | child |

Everything is behind the flag `tahfizh.progress`, which is off, and the module `tahfizh`. The family's side also needs
`access.family_portal`.

| Code                 | Status | Title (shown to users)                                | When            |
| -------------------- | ------ | ----------------------------------------------------- | --------------- |
| `tahfizh-off`        | 403    | Layanan tahfizh belum dibuka untuk sekolah ini        | The flag is off |
| `tahfizh-no-circle`  | 409    | Murid ini belum punya halaqah                         | BR-004          |
| `tahfizh-closed-day` | 409    | Setoran hanya bisa dicatat sampai 30 hari ke belakang | BR-002          |
| `tahfizh-voided`     | 409    | Catatan ini sudah dibatalkan                          | FR-008          |
| `halaqah-name-taken` | 409    | Nama halaqah ini sudah dipakai                        | FR-001          |

## Data

`tahfizh.halaqah`, `membership`, `deposit`, `juz_exam` and `goal`, all with forced row security on the unit of the
request. A deposit is never changed, only voided. `cendekia_family` reads progress through one function that answers for
the child of the request only.

## Acceptance criteria

- AC-001 (FR-003, BR-006): for any set of deposits, a verse counts once, a repeat, a revision and a voided deposit add
  nothing, and the order does not matter (property test). Juz 30 complete counts one juz.
- AC-002 (BR-001): verse 8 of Al-Fatihah and a range that runs backwards are refused; a range over several surahs is kept.
- AC-003 (FR-001, BR-004): a pupil who changes circles is in one circle; the old teacher can no longer write or read.
- AC-004 (BR-002, NFR-001): a deposit of 31 days ago or tomorrow is refused; the same request twice records one.
- AC-005 (BR-003): another circle's teacher, the treasurer, the board, another family and another unit get nothing; a
  homeroom teacher reads the own class only.
- AC-006 (FR-008): a voided deposit stops counting and stays visible to staff, not to the family.
- AC-007 (FR-009): a guardian and a pupil read their own child's progress, and as `cendekia_family` the database returns
  no other child.
- AC-008: teacher and guardian finish the journey, from circle to deposit, exam, print and portal, on the live stack at
  360 and 1280 px.

## Open Questions

1. Should a passed exam put a mark in the grade book for schools where tahfizh is a subject? It would need the teacher of
   the circle to teach that subject in the class.
2. A school that uses the Madinah mushaf sees six juz start at another verse than in its own book. Is a setting per
   school worth it?

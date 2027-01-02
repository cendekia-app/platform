# 0061. Tahfizh: deposits, revision, learning to read and exams

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.6.0
Epics: EP-43
Modules: tahfizh, access, people, roster, org, setting, audit, apps/frontend/web
Depends on: 0005 (permissions), 0007 (people, classes), 0009 (audit), 0036 (guardian accounts), 0038 (student accounts), 0050 (school copy)
Updated: 2026-12-26

## Objective

A teacher of a memorisation circle (halaqah) records what each pupil recites in a few presses, in place of the paper
book the pupil carries. The teacher hears two things, often in one sitting: surahs from memory, and pages of the book the
pupil learns to read from (Ummi, Wafa, Tilawati, Iqro'). The teacher sees who stopped and which juz nobody has revised for
a while. The guardian reads in the portal how far the child is, and the school prints a report with the names of the
surahs in Arabic.

## Evidence and assumptions

- Published guides of Indonesian tahfizh schools keep a book with two parts, new memorisation (ziyadah) and revision
  (murajaah). Each line has the date, the surah or pages, the juz, a mark and the teacher's initials, and the book is
  summed up every month ([example](https://new.ibnu-abbas.com/2018/03/05/pedoman-tahfiz-pptq-ibnu-abbas-klaten/)). A juz
  is heard in one sitting before the pupil goes on.
- Primary schools with a Quran programme teach two tracks side by side. The targets of SDIT Ukhuwah Banjarmasin for
  2025/2026 (Ummi) give each class and semester a line for both: class 1 reads Jilid 1 pages 1 to 40 and Jilid 2 pages 1
  to 20, and learns Al-Fatihah to Al-Adiyat. SDIT Al-Firdaus learns An-Nas back to Al-A'la, then At-Tariq back to An-Naba,
  and its pupils pass a test by the coordinator at the end of each book
  ([appendix of a thesis, UIN Antasari, pages 169 to 172](https://idr.uin-antasari.ac.id/30692/9/LAMPIRAN.pdf)).
- The record book of SD Islam Madinatu Taqwa has one row per day with both: Tilawati (book, page, mark) and tahfizh (surah,
  verses, mark), and the initials of the teacher and a parent
  ([photo, page 125](https://idr.uin-antasari.ac.id/31166/10/LAMPIRAN.pdf)).
- At SDIT Dhia El Widad (Wafa) the Quran coordinator tests a pupil at the end of a book and decides whether they go on or
  repeat it ([thesis, pages 58 to 62](https://idr.uin-antasari.ac.id/23775/7/BAB%20IV.pdf)).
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
- Pages and lines of the Quran. They differ per mushaf; surah and verse do not. Only a book for learning to read has pages.
- The text of those books, and a list of publishers. A school types the names it uses.
- A ranking of pupils, and messages to the guardian's phone.
- A mark in the grade book. Schools that grade tahfizh as a subject type it there (0033).

## Requirements

- FR-015 (ST-43.1): When the current principal in an enabled unit confirms a passing, non-void exam,
  tahfizh shall issue one valid syahadah with the reviewed school, pupil, juz range or book, mark,
  exam and issue dates, principal and staff number. If the signer is incomplete or the review has
  changed, then tahfizh shall refuse issuance. When issuing, tahfizh shall allocate the unit's
  `tahfizh.syahadah` number (`SYH-{SEQ:6}`, continuous by default, period tokens required for resets)
  and record the original facts and audit markers in the same transaction.
- FR-016: When the principal searches by exact number across periods, tahfizh shall return the original
  paper including any cancellation. When the principal cancels with a reason, tahfizh shall retain
  the paper and require a fresh review and new number for replacement. If a valid paper exists,
  then tahfizh shall refuse exam voiding. When anyone views or prints, tahfizh shall recheck access
  and show a guardian or pupil only their own valid paper.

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
- FR-006: When a teacher records an exam, tahfizh shall keep the day, the juz or the book, the mark from 0 to 100, whether the pupil
  passed and a note.
- FR-007: When a teacher sets a goal, for one pupil or for several at once, tahfizh shall keep the surahs to know, the page
  of a book to reach, or both, with a last day, and show how much of it each pupil knows.
- FR-008: When a record is wrong, the teacher of the circle or the principal shall void it with a reason. It stops
  counting and stays readable to staff.
- FR-009: When a guardian or a pupil opens the portal, tahfizh shall show the same progress for that child, without voided
  records, reasons or the names of other pupils.
- FR-010: When staff print a pupil's report, the sheet shall show the progress per juz with the names of the
  surahs in Arabic, the exams and two signatures.
- FR-012: When the office or the principal lists the school's books for learning to read, tahfizh shall keep their names,
  number of pages and order.
- FR-013: When a teacher records what a pupil read, tahfizh shall keep the pages of a book or the verses of the Quran, with
  the same marks, day and note as a deposit, and show where the pupil goes on.
- FR-014: When a pupil has read a book to its last page, tahfizh shall say that the test of that book is due, and offer the
  next book after a passed test.
- FR-011: When staff read or write a pupil's progress, tahfizh shall record it in the audit log without names or notes.

## Business Rules

- BR-001: A verse exists in the surah named, and the last verse does not come before the first.
- BR-002: A deposit or an exam lies between 30 days back and today. What a pupil knew before has no such limit.
- BR-003: The teacher of the circle and the principal write. The office and the principal manage circles. The principal
  reads every circle, a homeroom teacher also the pupils of their class, and the office no deposits.
- BR-004: A pupil without a circle keeps the history, and nobody adds to it.
- BR-005: A passed exam does not add memorised verses, and a failed one does not take them away.
- BR-007: Reading never counts as memorised. Pages belong to reading only, and exist in the book.
- BR-008: A pupil leaves a book by passing its test. A test without any reading before it places a new pupil. After the last
  book the pupil reads the Quran from Al-Fatihah. A book taken off the list keeps its history, and its readers go on in the
  next one.
- BR-009: A goal may name surahs from the back, An-Nas to Al-A'la, and then means those surahs as a whole. A pupil who
  learns in that order is offered the surah before the one they finished.
- BR-006: Juz follow the MSI for every school. A total in juz counts complete juz only.

## Quality Requirements

- NFR-001: Two devices that send the same deposit record one.
- NFR-002: A pupil with 2,000 deposits opens within the normal limit of a page.

## User Experience

- UX-001: The page `Tahfizh` opens on the teacher's own circle. One press on a pupil opens the deposit form with the
  surah and verse where the last new deposit ended.
- UX-002: The thirty juz are small bars with their number, ten in a row, and a line below says the same in words.
- UX-004: A whole juz is one choice in the deposit form, for revision and for what a pupil knew before.
- UX-005: `Hafalan` and `Membaca` are the first choice in the deposit form, and the form keeps it for the next pupil, but never `Sudah hafal`. A
  school without books, whose pupils nobody heard reading, sees no reading column.
- UX-006: The teacher marks pupils in the list and sets one goal for them.
- UX-003: The marks are `Lancar`, `Kurang lancar` and `Ulang`. The word `Ulang` says that the verses do not count.

## Contract

| Operation             | Method and path                               | Permission                            | Scope |
| --------------------- | --------------------------------------------- | ------------------------------------- | ----- |
| `listHalaqahs`        | GET /tahfizh/halaqahs                         | `tahfizh.halaqah.read`                | unit  |
| `createHalaqah`       | POST /tahfizh/halaqahs                        | `tahfizh.halaqah.update`              | unit  |
| `updateHalaqah`       | PUT /tahfizh/halaqahs/{id}                    | `tahfizh.halaqah.update`              | unit  |
| `listTahfizhProgress` | GET /tahfizh/progress                         | `tahfizh.progress.read`               | unit  |
| `getStudentTahfizh`   | GET /tahfizh/students/{id}/progress           | `tahfizh.progress.read`               | unit  |
| `recordDeposit`       | POST /tahfizh/deposits                        | `tahfizh.progress.update`             | unit  |
| `voidDeposit`         | POST /tahfizh/deposits/{id}/void              | `tahfizh.progress.update`             | unit  |
| `recordTahfizhExam`   | POST /tahfizh/exams                           | `tahfizh.progress.update`             | unit  |
| `voidTahfizhExam`     | POST /tahfizh/exams/{id}/void                 | `tahfizh.progress.update`             | unit  |
| `setTahfizhGoals`     | PUT /tahfizh/goals                            | `tahfizh.progress.update`             | unit  |
| `setReadingBooks`     | PUT /tahfizh/books                            | `tahfizh.halaqah.update`              | unit  |
| `getChildTahfizh`     | GET /tahfizh/family/progress                  | `tahfizh.progress.read`               | child |
| `reviewSyahadah`      | GET /tahfizh/exams/{examId}/syahadah          | `tahfizh.progress.read` + principal   | unit  |
| `issueSyahadah`       | POST /tahfizh/exams/{examId}/syahadah         | `tahfizh.progress.update` + principal | unit  |
| `findSyahadah`        | GET /tahfizh/syahadah?number=                 | `tahfizh.progress.read` + principal   | unit  |
| `cancelSyahadah`      | POST /tahfizh/syahadah/{certificateId}/cancel | `tahfizh.progress.update` + principal | unit  |
| `getChildSyahadah`    | GET /tahfizh/family/exams/{examId}/syahadah   | `tahfizh.progress.read`               | child |

Everything is behind the flag `tahfizh.progress`, which is off, and the module `tahfizh`. The family's side also needs
`access.family_portal`.

### Syahadah requests and results

Path IDs are UUIDs. Reads and issue responses use `Cache-Control: private, no-store`. The unit
operations require both the current principal role and an active principal assignment; otherwise
access is refused. Missing or out-of-scope records return 404. Common validation, access and
availability errors apply. The constrained schemas below reference the [module contract](../../apps/backend/modules/tahfizh/openapi.yaml).

| Operation          | Input                                     | Idempotency                                          | Success                                        | Additional errors                                                                                         | Covers |
| ------------------ | ----------------------------------------- | ---------------------------------------------------- | ---------------------------------------------- | --------------------------------------------------------------------------------------------------------- | ------ |
| `reviewSyahadah`   | `examId`                                  | Read                                                 | 200 `Syahadah` draft or valid paper            | `syahadah-ineligible`, `syahadah-signer`                                                                  | FR-015 |
| `issueSyahadah`    | `examId`, `SyahadahForm`                  | Required `Idempotency-Key`                           | 201 `Syahadah`, same number on identical retry | `syahadah-ineligible`, `syahadah-signer`, `syahadah-changed`, `syahadah-number`, `idempotency-key-reused` | FR-015 |
| `findSyahadah`     | Required full `number` (1–200 characters) | Read                                                 | 200 `Syahadah`, including cancelled            | `not-found`                                                                                               | FR-016 |
| `cancelSyahadah`   | `certificateId`, `TahfizhVoidForm`        | No new record; check result after uncertain response | 204, no body                                   | `tahfizh-voided` on repeat                                                                                | FR-016 |
| `getChildSyahadah` | `examId`, `X-Child-ID`                    | Read                                                 | 200 valid `Syahadah` only                      | `child-not-found`, `not-found`                                                                            | FR-016 |

```yaml
components:
  schemas:
    Syahadah:
      $ref: ../../apps/backend/modules/tahfizh/openapi.yaml#/components/schemas/Syahadah
    SyahadahForm:
      $ref: ../../apps/backend/modules/tahfizh/openapi.yaml#/components/schemas/SyahadahForm
    TahfizhVoidForm:
      $ref: ../../apps/backend/modules/tahfizh/openapi.yaml#/components/schemas/TahfizhVoidForm
```

Only drafts include `review` (64 lowercase hexadecimal characters); issue sends that value
and one key of 1–64 letters, digits, underscores or hyphens. Reusing a key for another review
or exam is 422. A replay returns `Idempotent-Replayed: true`. Cancellation requires a nonblank
`reason` (1–300 characters). The child response omits the certificate ID, review and reason.
No events are published. Numbering uses `setting.Service.NextNumber` and the signer comes
from `org.Service.LetterheadOn` for the issue day.

| Code                  | Status | Title (shown to users)                                           | When                               |
| --------------------- | ------ | ---------------------------------------------------------------- | ---------------------------------- |
| `tahfizh-off`         | 403    | Layanan tahfizh belum dibuka untuk sekolah ini                   | The flag is off                    |
| `tahfizh-no-circle`   | 409    | Murid ini belum punya halaqah                                    | BR-004                             |
| `tahfizh-closed-day`  | 409    | Setoran hanya bisa dicatat sampai 30 hari ke belakang            | BR-002                             |
| `tahfizh-voided`      | 409    | Catatan ini sudah dibatalkan                                     | FR-008                             |
| `halaqah-name-taken`  | 409    | Nama halaqah ini sudah dipakai                                   | FR-001                             |
| `syahadah-principal`  | 403    | Hanya kepala sekolah yang dapat mengelola syahadah               | Not the current principal          |
| `syahadah-signer`     | 409    | Lengkapi nama dan nomor pegawai kepala sekolah di profil sekolah | Incomplete signer                  |
| `syahadah-ineligible` | 409    | Ujian harus lulus dan belum dibatalkan                           | Failed or void exam                |
| `syahadah-changed`    | 409    | Data syahadah berubah. Periksa hasil sebelum menerbitkan lagi    | Stale review or active paper       |
| `syahadah-active`     | 409    | Batalkan syahadah sebelum membatalkan ujian                      | Voiding an exam with a valid paper |
| `syahadah-number`     | 409    | Nomor sudah dipakai. Periksa pengaturan nomor syahadah           | Duplicate certificate number       |

## Data

`tahfizh.halaqah`, `membership`, `book`, `deposit`, `exam`, `syahadah` and `goal`, all with forced row security on the unit of the
request. A deposit is never changed, only voided. `cendekia_family` reads progress through functions that answer
for the child of the request only.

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
- AC-009 (FR-013, FR-014, BR-008): a pupil goes on at the next page, at the same page after a repeat, waits for a test at the
  end, and opens the next book after a passed one; reading adds no memorised verse.
- AC-010 (FR-007, BR-009): one goal reaches every pupil of the request or none, is refused for a pupil of another circle,
  and "An-Nas to Al-A'la" means 288 verses.
- AC-011 (FR-012): the office lists books, a teacher does not; two books of one name and a page beyond the last are refused.
- AC-012: teacher and guardian also finish reading, the test of a book and a goal for two pupils, on the live stack at 360
  and 1280 px.
- AC-008: teacher and guardian finish the journey, from circle to deposit, exam, print and portal, on the live stack at
  360 and 1280 px.

### AC-013: C1 issuance, C2 validation, C5 concurrency and C7 audit

Given a reviewed passing exam, when requests race or retry, then only one valid number is issued;
a rollback consumes none. Given a failed or void exam, missing signer or changed facts, when the
principal requests issuance, then the request is refused. Given a later profile edit, when the
paper is reprinted, then its original facts remain visible on one landscape A4 page. Issue and
cancellation record field markers without personal values. Covers: FR-011, FR-015, FR-016.

### AC-014: C3 permission, C4 tenancy, C5 replacement and C12 usability

Given a valid paper, when staff void the exam, then the request is refused. Given cancellation
with a reason, when the principal searches the exact number across periods, then the cancelled
paper remains readable; an old review is refused and a fresh review yields a new number. When
the last valid paper is cancelled, then the exam can be voided. Given another unit, a former
principal or revoked child access, when the caller requests the paper, then access is denied.
At 360 and 1280 px, when the principal issues and the linked guardian and pupil print, then
each sees the same facts; after cancellation a stale child print is refused. Covers: FR-015, FR-016.

## Open Questions

1. Should a passed exam put a mark in the grade book for schools where tahfizh is a subject? It would need the teacher of
   the circle to teach that subject in the class.
2. A school that uses the Madinah mushaf sees six juz start at another verse than in its own book. Is a setting per
   school worth it?
3. In several schools the Quran coordinator, not the teacher of the circle, gives the test at the end of a book. Today the
   teacher or the principal records it. Is a coordinator who may record in every circle worth a task of its own?

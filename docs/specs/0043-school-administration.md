# 0043. School administration: letters, graduation documents and the master register

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.7.0
Epics: EP-48
Modules: administration, people, grading, roster, org, setting, access, audit
Depends on: 0004 (school profile), 0005 (permissions), 0006 (flags), 0007 (staff and pupils), 0009 (audit), 0033 (report cards)
Updated: 2026-12-25

## Objective

The office writes a letter, the principal signs it, and it leaves with a number nobody has to look up. At the end of the last year
the school decides who graduated and prints the graduation letters and transcripts from the marks it already has. The master
register of a pupil prints from the records the school keeps anyway.

## Evidence and assumptions

- The principal's decision sets graduation: on the first Monday of June for primary and lower secondary, on the first Monday of May
  for upper secondary, or on the next working day after a holiday. A graduation letter (SKL) carries that date, identifies the pupil
  and gives the average that the transcript will show. It is valid until the diploma exists. Decision of the Minister of Primary and
  Secondary Education 177/2026, in force since 8 June 2026, read in a
  [copy on a provincial government site](https://dindikbud.nttprov.go.id/wp-content/uploads/2026/06/SALINAN_KEPMEN_177_2026.pdf).
- The ministry's system makes the diploma and its national number from its own data. The same decision, section on drafting.
- A transcript holds its number, the school and its NPSN, the pupil's name, place and date of birth, NISN, national diploma number,
  day of graduation, subjects with marks, place and day of issue, and the principal: article 4 of
  [Permendikbudristek 58/2024](https://peraturan.go.id/filespengundangan/permendikbudristek-no-58-tahun-2024.pdf). Marks run from 0
  to 100 with two decimals, a corrected transcript says so, and it takes a wet or certified electronic signature: decision 177/2026.
- Ministry letters count in one sequence per calendar year and get their number on the day they are signed; incoming letters are
  registered with a sequence, the day received, their own day and number, sender, summary, addressee and a note: articles 41 and 77 of
  [Permendikdasmen 2/2026](https://www.peraturan.go.id/filespengundangan/Permendikdasmen-no-2-tahun-2026.pdf). It binds the
  ministry, not a private school. We follow it because it is the closest model.
- No official list of fields for the master register was found on 25 December 2026.
- Madrasahs get their diplomas under rules of the Ministry of Religious Affairs. Not checked.
- Assumption: a school averages the marks of its report cards, or types marks it computed itself. If wrong: the office replaces the
  marks by pasting a table, and nothing else changes.

## Non-Goals

- Making a diploma or its number.
- Certified electronic signatures. The principal signs on paper.
- Scans and attachments, until file storage is available.
- Changing a pupil's status. The year rollover does that (0028).
- Sending letters by email or chat, archives with retention rules, assets, guests and the health room.

## Requirements

### Letters

- FR-001: When an operator or principal saves a letter, administration shall keep its kind (letter or certificate), subject,
  addressee, text and, where it is about one, the pupil. A draft has no number.
- FR-002: When an operator submits a draft, administration shall show it to the principal as waiting. The principal issues it or returns
  it with a reason.
- FR-003: When a principal issues a letter, administration shall give it the next number of the school's series and keep the
  letterhead, principal and day as they were. An issued letter shall never change.
- FR-004: When a principal voids an issued letter with a reason, administration shall keep the letter and its number. No number is
  used twice.
- FR-005: When an operator or principal registers an incoming letter, administration shall give it a number of the incoming series
  and keep the day received, its own day and number, the sender, a summary, the addressee in the school and a note.

### Graduation

- FR-006: The day of the decision sets the school year. When an operator or principal opens its graduation, administration shall list the pupils of the chosen
  classes on the day of the decision, with the subjects and marks entered so far.
- FR-007: When asked to fill marks from report cards, administration shall set the average of every issued card per subject and pupil,
  and shall leave a subject without marks empty.
- FR-008: When a principal issues the graduation, administration shall number the decision, one SKL and one transcript per pupil who
  graduated, and keep the identity of each pupil and the letterhead as they were.
- FR-009: administration shall refuse to submit or issue a graduation while a pupil has no decision, or a graduating pupil lacks a mark, a
  NISN, or the place or date of birth.
- FR-010: When a principal reopens an issued graduation with a reason, administration shall keep its numbers. Documents issued again
  shall say "Perbaikan".
- FR-011: When a national diploma number is saved for a graduate, administration shall print it on the transcript. Until then the
  transcript is a draft on screen and on paper.

### Master register

- FR-012: When an operator or principal opens a pupil's register page, the web shall print identity, guardians, status history, class
  and marks of each issued report card, and graduation, from the modules that own them.

### All

- FR-013: When any write succeeds, administration shall audit it in the same transaction without names, texts or marks.

## Business Rules

- BR-001: Marks are kept as whole hundredths. An average rounds half up: 72.495 becomes 72.50.
- BR-002: The average on the SKL is the mean of the transcript's marks, computed once from them.
- BR-003: Lists of graduates are ordered by class and name, never by marks.
- BR-004: A pupil who did not graduate gets no document, and the decision letter does not name them.

## User experience

- UX-001: "Persuratan" has two views, outgoing and incoming. The principal's view opens with what waits for a signature.
- UX-002: A certificate about a pupil starts with a text filled from the pupil's record, which the office may change.
- UX-003: Marks are typed in a table with the keyboard, filled from report cards, or pasted from a spreadsheet.
- UX-004: A draft prints with "DRAF" over it.
- UX-005: Words: Persuratan, Surat keluar, Surat masuk, Surat keterangan, Menunggu tanda tangan, Terbit, Dibatalkan, Kelulusan, Surat
  keputusan, Surat keterangan lulus, Transkrip nilai, Nomor ijazah, Buku induk.

## Contract

Base `/api/v1/administration`. Changes take `If-Match`; creations take `Idempotency-Key`.

| Operation              | Method and path                                 | Permission                          | Success | Errors (codes)                                        | Covers         |
| ---------------------- | ----------------------------------------------- | ----------------------------------- | ------- | ----------------------------------------------------- | -------------- |
| `listLetters`          | GET /letters                                    | `administration.letter.read`        | 200     | —                                                     | FR-001         |
| `createLetter`         | POST /letters                                   | `administration.letter.update`      | 201     | `not-found`                                           | FR-001         |
| `getLetter`            | GET /letters/{letterId}                         | `administration.letter.read`        | 200     | `not-found`                                           | FR-001         |
| `updateLetter`         | PUT /letters/{letterId}                         | `administration.letter.update`      | 200     | `administration-state`, `not-found`                   | FR-001         |
| `submitLetter`         | POST /letters/{letterId}/submission             | `administration.letter.update`      | 200     | `administration-state`                                | FR-002         |
| `returnLetter`         | POST /letters/{letterId}/return                 | `administration.letter.approve`     | 200     | `administration-state`                                | FR-002         |
| `issueLetter`          | POST /letters/{letterId}/issue                  | `administration.letter.approve`     | 200     | `administration-state`, `administration-no-principal` | FR-003         |
| `voidLetter`           | POST /letters/{letterId}/void                   | `administration.letter.approve`     | 200     | `administration-state`                                | FR-004         |
| `discardLetter`        | POST /letters/{letterId}/discard                | `administration.letter.update`      | 204     | `administration-state`                                | FR-001         |
| `listIncomingLetters`  | GET /incoming-letters                           | `administration.letter.read`        | 200     | —                                                     | FR-005         |
| `createIncomingLetter` | POST /incoming-letters                          | `administration.letter.update`      | 201     | —                                                     | FR-005         |
| `updateIncomingLetter` | PUT /incoming-letters/{letterId}                | `administration.letter.update`      | 200     | `not-found`                                           | FR-005         |
| `listGraduations`      | GET /graduations                                | `administration.graduation.read`    | 200     | —                                                     | FR-006         |
| `createGraduation`     | POST /graduations                               | `administration.graduation.update`  | 201     | `administration-year-taken`, `not-found`              | FR-006         |
| `getGraduation`        | GET /graduations/{graduationId}                 | `administration.graduation.read`    | 200     | `not-found`                                           | FR-006         |
| `getPupilGraduation`   | GET /pupils/{studentId}/graduation              | `administration.graduation.read`    | 200     | —                                                     | FR-012         |
| `updateGraduation`     | PUT /graduations/{graduationId}                 | `administration.graduation.update`  | 200     | `administration-state`                                | FR-006         |
| `averageReportCards`   | GET /graduations/{graduationId}/report-averages | `administration.graduation.update`  | 200     | `not-found`                                           | FR-007         |
| `submitGraduation`     | POST /graduations/{graduationId}/submission     | `administration.graduation.update`  | 200     | `administration-state`, `administration-incomplete`   | FR-009         |
| `returnGraduation`     | POST /graduations/{graduationId}/return         | `administration.graduation.approve` | 200     | `administration-state`                                | FR-008, FR-010 |
| `issueGraduation`      | POST /graduations/{graduationId}/issue          | `administration.graduation.approve` | 200     | `administration-state`, `administration-incomplete`   | FR-008, FR-009 |
| `saveDiplomaNumbers`   | PUT /graduations/{graduationId}/diploma-numbers | `administration.graduation.update`  | 200     | `administration-state`                                | FR-011         |

Everything needs the flag `administration.office`, off by default. Without it an operation answers `administration-off`;
`administration-unavailable` says that another module failed. `returnGraduation` covers a submitted and an issued graduation, because both
go back to the office with a reason.

## Data

| Table                            | Holds                                                                                   |
| -------------------------------- | --------------------------------------------------------------------------------------- |
| `administration.letter`          | Kind, subject, addressee, text, pupil, state, number, and the letterhead it left with   |
| `administration.incoming_letter` | The incoming register                                                                   |
| `administration.graduation`      | One per school year: day, subjects, state, decision number, revision and the letterhead |
| `administration.graduate`        | A pupil's class, decision, marks, numbers and identity as issued                        |

All carry `unit_id`, `FORCE ROW LEVEL SECURITY` and the tenancy policy. The database refuses a change to an issued letter except its
voiding.

## Threat model

| Risk                                                  | Control                                                                           |
| ----------------------------------------------------- | --------------------------------------------------------------------------------- |
| Someone in the office issues a letter unsigned        | Only `administration.letter.approve` gives a number                               |
| A letter or transcript is changed after it was issued | Copy kept at issue; the table refuses changes; a correction is a visible revision |
| Two letters share a number                            | `setting` gives numbers in the caller's transaction; unique per unit              |
| Marks or names leak through logs or audit             | FR-013                                                                            |
| Another unit reads anything                           | Forced row-level security                                                         |

## Acceptance Criteria

- AC-001 (FR-001 to FR-003): the office cannot issue; the principal can; the number follows the series and an issued letter refuses changes.
- AC-002 (FR-002, FR-004): a returned letter shows its reason; a voided one keeps its number and the next letter gets another.
- AC-003 (FR-005): incoming letters count in their own sequence.
- AC-004 (FR-007, BR-001, BR-002): averages of issued report cards match the calculation by hand, for any set of marks.
- AC-005 (FR-008, FR-009): an incomplete graduation is refused with what is missing; an issued one numbers each document once.
- AC-006 (FR-010, FR-011): a reopened graduation keeps its numbers and prints "Perbaikan"; a transcript without a diploma number prints as a draft.
- AC-007 (FR-013): audit entries and logs hold no name, text or mark; another unit sees nothing.
- AC-008 (UX-001 to UX-004, FR-012): each journey ends at 360 px and 1280 px on the real API.

## Open Questions

- For Fariz: may the office change the marks a report card gave? Built as: yes, and the principal signs the result.
- For Fariz: does a school want one number series for all letters? Built as: yes, with a format each school can change. Transcripts and
  incoming letters have their own.

## Changes

- 25 December 2026: first version.

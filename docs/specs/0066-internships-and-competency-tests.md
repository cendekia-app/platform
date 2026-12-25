# 0066. Vocational schools: internships, competency tests and vacancies

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 2
Release: v1.0.0
Epic: EP-68
Modules: vocational, access, roster, people, audit, apps/frontend/web
Depends on: 0005 (permissions), 0009 (audit), 0036 (guardian accounts), 0038 (student accounts), 0050 (school copy)
Updated: 2026-12-26

## Objective

A vocational school (SMK) places pupils with partner companies for their internship (PKL). The pupil writes a journal on
their own phone, a teacher follows them, and the partner's mentor assesses them. Later the school records the competency
test (UKK) of each pupil and shows vacancies of its partners. The office sees at any time who is where, whom nobody has
visited and which marks are missing.

## Evidence and assumptions

- [Permendikbud 50/2020](https://peraturan.go.id/files/bn1793-2020.pdf) on internships, read in full:
  - articles 4 and 6: partners are businesses, industry, state companies, government or others, and the school cooperates
    with them;
  - article 8: an internship is on site, online or both; online needs the partner's written consent;
  - article 11: the school plans the place, the period and the supervisor;
  - article 13: the partner's mentor assesses attitude, knowledge and skill;
  - article 14: the school monitors at least once in the period;
  - article 15: the partner's leader signs a certificate for the pupil.
- The guide for the competency test of 2027 was read only in a
  [secondary article](https://www.komunitasbelajar.id/2026/11/pedoman-juknis-ukk-smk-tahun-2027.html): a certification body
  (LSP) or the world of work tests; the examiner is not the pupil's own teacher; 80 to 100 is competent and 0 to 79 is not
  yet; a pupil may be tested again. If the primary text differs: the limit is one constant.
- The [internship guide of 2024](https://kurikulum.kemendikdasmen.go.id/file/1725502167_manage_file.pdf) of the ministry,
  read in full:
  - appendix 5, the mark sheet: four learning goals, each with a score and a description, then a note, the days sick,
    excused and without a word, and the signatures of the teacher and the mentor;
  - appendix 2, the journal: the day, the work, and room for the mentor's remark;
  - pages 22 to 24: where no company fits, the pupil works in their own enterprise or a unit of the school, such as a
    teaching factory, and the school then issues the certificate;
  - page 26: the final mark is not the mean of the scores.
- [Permendikdasmen 13/2025](https://peraturan.go.id/files/permendikdasmen-no-13-tahun-2025.pdf), annex: class XII needs 736
  lesson hours, or at least one semester or 16 effective weeks; class XIII needs 1,216, or 10 months or 26 effective weeks.
- Assumption: pupils in class XI to XIII have a phone and a student account (0038). If wrong: the supervisor still records
  visits and the assessment, and the journal stays empty.

## Non-Goals

- Teaching factory (orders, stock and sales). It is money, and belongs with finance and the shop.
- Tracer study and applications to a vacancy. The pupil applies to the partner themself.
- An account for the partner's mentor. The supervisor or the office copies the signed assessment.
- Location or photo proof of attendance at the partner. It would collect the whereabouts of children.
- The internship mark on the report card, and the school's daily register. Both stay in grading and attendance.
- Issuing competency certificates. The certification body or the partner does; the school keeps the number.

## Requirements

### Partners and vacancies

- FR-001: When the office saves a partner, vocational shall keep its name, kind, address, contact, and the number and last
  day of the agreement. A partner can be archived, and then takes no new pupils. A partner that is a unit of the school
  itself needs no agreement.
- FR-002: When the office publishes a vacancy of a partner, vocational shall show its title, description, way to apply and
  last day to pupils and guardians until that day or until the office closes it.

### Internships

- FR-003: When the office places pupils, vocational shall take 1 to 40 pupils at one partner with a supervisor, a mentor's
  name, the first and last day and the way of working. It places all of them or none.
- FR-004: If the agreement does not cover the first day, or online work lacks the partner's written consent, vocational shall
  refuse the placement.
- FR-005: When the office changes a placement, vocational shall take another supervisor, mentor, last day or way of working
  until the assessment is recorded. The last day stays on or after the last journal entry. A cancelled placement stays with its reason.
- FR-006: When a pupil writes their journal, vocational shall keep one entry per day of the placement: present, sick or
  excused, and what they did. It takes today and the 7 days before, never a day to come.
- FR-007: When the supervisor marks entries as read, vocational shall lock them. An entry that changed since the supervisor
  opened it is not marked.
- FR-008: When the supervisor records a visit, vocational shall keep the day, the way (visit, call or online) and a note that
  the pupil and guardian can read. One visit per day; recording it again corrects it.
- FR-009: When the supervisor or the office records the assessment, vocational shall keep 1 to 8 learning goals, each with a
  score from 0 to 100 and a description, the days without a word, a note, the mentor's name, the day, and the number of the
  partner's certificate if there is one. The goals start from those last used at this partner, or else from the four of the
  guide, and the school can change them. It is taken from the last day of the placement on.
- FR-010: Vocational shall show which placements nobody has visited, which have unread entries and which lack an assessment.
- FR-015: Vocational shall print the mark sheet and the journal in the layout of the guide. Before the assessment the mark
  sheet is empty, for the mentor to fill in and sign.
- FR-016: While the office chooses the days of a placement, vocational shall show how long it lasts, and what class XII needs
  when that is less than 16 weeks. It refuses nothing: a pupil may work at several places, and holidays do not count.

### Competency tests

- FR-011: When the office plans a test, vocational shall keep the scheme, the pattern (certification body or world of work),
  the testing body, the examiner, the day, the place and 1 to 100 pupils.
- FR-012: When the office records results, vocational shall keep for each pupil competent, not yet competent or absent, an
  optional score that agrees with it, and the certificate number of a competent pupil. A day to come takes no results.
- FR-013: A pupil who was absent or is not yet competent can be put in a new test. The earlier result stays.

### Pupil and guardian

- FR-014: When a pupil or guardian opens their page, vocational shall show the placement, the journal, visits, the assessment,
  test results and open vacancies.

## Business Rules

- BR-001: A pupil is at one partner at a time. Cancelled placements do not count. The refusal names the pupil in the list.
- BR-002: Only the pupil writes their journal, from their own account. Neither guardian nor staff can write it for them.
- BR-003: A supervisor reads and writes only the placements they supervise. The principal reads all and writes none.
- BR-004: A score of 80 or more is competent, a lower one is not yet competent.
- BR-005: A placement that was assessed cannot be cancelled.

## Quality Requirements

- NFR-001: Two requests that place the same pupil at once leave one placement.

## User Experience

- UX-001: The menu group `Kejuruan` holds `PKL`, `Mitra` (with the vacancies) and `Uji Kompetensi`. A supervisor sees only `PKL`, with
  their own pupils and those who need something first.
- UX-002: A pupil writes today's entry on a phone in one short form that opens from their page.
- UX-003: The supervisor reads a pupil's new entries on one page and marks them with one button.

## Contract

| Operation              | Method and path                              | Permission                      | Scope |
| ---------------------- | -------------------------------------------- | ------------------------------- | ----- |
| `listPartners`         | GET /vocational/partners                     | `vocational.partner.read`       | unit  |
| `createPartner`        | POST /vocational/partners                    | `vocational.partner.update`     | unit  |
| `updatePartner`        | PUT /vocational/partners/{id}                | `vocational.partner.update`     | unit  |
| `createVacancy`        | POST /vocational/vacancies                   | `vocational.partner.update`     | unit  |
| `updateVacancy`        | PUT /vocational/vacancies/{id}               | `vocational.partner.update`     | unit  |
| `listPlacements`       | GET /vocational/placements                   | `vocational.placement.read`     | unit  |
| `createPlacements`     | POST /vocational/placements                  | `vocational.placement.update`   | unit  |
| `getPlacement`         | GET /vocational/placements/{id}              | `vocational.placement.read`     | unit  |
| `updatePlacement`      | PUT /vocational/placements/{id}              | `vocational.placement.update`   | unit  |
| `cancelPlacement`      | POST /vocational/placements/{id}/cancel      | `vocational.placement.update`   | unit  |
| `readJournalEntries`   | POST /vocational/placements/{id}/readings    | `vocational.supervision.update` | unit  |
| `recordVisit`          | PUT /vocational/placements/{id}/visits/{day} | `vocational.supervision.update` | unit  |
| `setAssessment`        | PUT /vocational/placements/{id}/assessment   | `vocational.supervision.update` | unit  |
| `listCompetencyTests`  | GET /vocational/tests                        | `vocational.competency.read`    | unit  |
| `createCompetencyTest` | POST /vocational/tests                       | `vocational.competency.update`  | unit  |
| `getCompetencyTest`    | GET /vocational/tests/{id}                   | `vocational.competency.read`    | unit  |
| `updateCompetencyTest` | PUT /vocational/tests/{id}                   | `vocational.competency.update`  | unit  |
| `cancelCompetencyTest` | POST /vocational/tests/{id}/cancel           | `vocational.competency.update`  | unit  |
| `setCompetencyResults` | PUT /vocational/tests/{id}/results           | `vocational.competency.update`  | unit  |
| `getChildVocational`   | GET /vocational/family/overview              | `vocational.progress.read`      | child |
| `writeJournalEntry`    | PUT /vocational/family/journal/{day}         | `vocational.journal.update`     | child |

All are behind the flag `vocational.internships`, which is off. The pupil's side also needs `access.family_portal`.

| Code                 | Status | Title (shown to users)                               | When                   |
| -------------------- | ------ | ---------------------------------------------------- | ---------------------- |
| `vocational-off`     | 403    | Layanan kejuruan belum dibuka untuk sekolah ini      | The flag is off        |
| `partner-name-taken` | 409    | Nama mitra ini sudah dipakai                         | A partner of that name |
| `agreement-missing`  | 409    | Kerja sama dengan mitra tidak berlaku pada hari itu  | FR-004                 |
| `placement-closed`   | 409    | PKL ini sudah dibatalkan atau dinilai                | FR-005, BR-005         |
| `placement-running`  | 409    | PKL ini belum selesai                                | FR-009                 |
| `journal-closed`     | 409    | Jurnal hari itu tidak bisa diisi lagi                | FR-006, FR-007         |
| `journal-changed`    | 409    | Jurnal baru saja diubah murid. Muat ulang            | FR-007                 |
| `test-exists`        | 409    | Uji dengan skema, hari, dan penguji ini sudah ada    | FR-011                 |
| `test-not-begun`     | 409    | Uji kompetensi ini belum berlangsung                 | FR-012                 |
| `test-closed`        | 409    | Uji kompetensi ini sudah dibatalkan atau punya hasil | FR-011                 |

## Data

`vocational.partner`, `vacancy`, `placement`, `journal`, `visit`, `assessment`, `test` and `participant`. All have forced row
security. Pupils and guardians read through functions that act on the child of the request only, and a pupil writes their
journal through one more. The school copy holds all of them.

## Acceptance criteria

- AC-001 (FR-001, FR-003, FR-004): an ended agreement, an archived partner, online work without consent and a list with one
  unknown pupil place nobody.
- AC-002 (BR-001, NFR-001): overlapping days are refused and touching ones are not; two requests at once leave one placement.
- AC-003 (FR-006, BR-002): the pupil writes today and 7 days back; tomorrow, the 8th day, a day outside the placement, a
  guardian and another pupil are refused, also by the database.
- AC-004 (FR-007): a read entry is locked; an entry changed meanwhile is not marked. Two at once leave one outcome.
- AC-005 (FR-008 to FR-010, BR-005): a placement without a visit, with unread entries or without an assessment is named;
  the assessment waits for the last day and closes the placement.
- AC-006 (FR-012, FR-013, BR-004): 79 with competent and 80 with not yet are refused; a retest keeps the first result.
- AC-007 (BR-003): a supervisor reads and writes their own placements only; the treasurer, the board and another unit get
  nothing.
- AC-008 (FR-002, FR-014): pupil and guardian read their own record only; a vacancy disappears after its last day.
- AC-009: office, supervisor, principal, pupil and guardian finish the journey on the live stack at 360 and 1280 px.
- AC-010 (FR-001, FR-009, FR-015): the next pupil at a partner is offered the goals the school changed there, and a pupil
  elsewhere those of the guide; more days without a word than the placement has are refused; a unit of the school takes
  pupils without an agreement; the empty and the filled mark sheet and the journal each print.

## Open Questions

1. Should the internship mark flow into the report card as a subject? Today a teacher enters it in grading. A mean is wrong
   by the guide, so a person has to choose the final mark either way.
2. How should the daily register count a pupil who is at a partner? Today the homeroom teacher marks them present.
3. Is teaching factory (orders, stock and sales) wanted at all? No school asked for it yet.

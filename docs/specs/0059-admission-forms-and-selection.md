# 0059. Admission forms, tracks and selection per kind of school

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.4.0
Epics: EP-30
Modules: admission, people, org, access, audit, apps/frontend/web
Depends on: 0005 (roles), 0007 (people), 0009 (consent and retention), 0024 and 0039 (admissions), 0043 (master register), 0057 (foundation)
Updated: 2026-12-25

## Objective

A school runs its intake with the form its families already know: long, in parts, and different for a kindergarten, a
primary school, a vocational school, a pesantren or an international school. A family fills in little to register and the
rest after the school offers a seat, saves each step and comes back with the code. The office plans observations, tests and
interviews, prints a card for each participant, records results once and gives every family a letter. What the family
wrote becomes the pupil's biodata without typing it again.

## Evidence and assumptions

Pages were opened on 25 December 2026 unless noted.

- Private schools run waves (inden or early bird, wave 1, wave 2 while seats remain), and inside one wave **tracks** with
  their own days, papers and steps. [Ibadurrahman](https://si.ibadurrahman.sch.id/spmb), eight schools: "non tes" for its own
  pupils and for achievement has an interview only, "tes" has an observation and an interview, and the papers differ.
- [SDIT Istiqomah Lembang](https://sditistiqomahlembang.sch.id/page/informasi-spmb-tahun-ajaran-20272028) works in three stages: a
  short form and an observation, then papers and an interview form, then signed statements and re-registration.
- [SMK Kesehatan Wonosari](https://smkkeswari.sch.id/spmb) waives the written test when the report average is 80, checks health and
  colour vision, interviews child and parents, and gives seven days to re-register.
- [Santa Maria Cirebon](https://form.jotform.com/252538169879072), TK to SMA, asks about 65 questions at once in six parts, with
  baptism details for Catholic children and the siblings at the school.
- [Nord Anglia Jakarta](https://nordangliaeducation.com/nas-jakarta/admissions/entry-requirements) admits all year and asks for passports, a
  stay permit that may follow later, immunisation, reports of two years and papers on learning support.
- Permendikdasmen 3/2025 ([text](https://id.wikisource.org/wiki/Peraturan_Menteri_Pendidikan_Dasar_dan_Menengah_Republik_Indonesia_Nomor_3_Tahun_2025)):
  no test of reading, writing or arithmetic for the first grade of SD; ages 7 first and 6 on 1 July for SD, at most 15 for SMP and 21
  for SMA. Article 35 has the region run the application for public schools, so those schools need to take over a result,
  not to rank.
- Madrasah: the guide for 2026/2027 (Kepdirjen Pendis 10041/2025) has the same ages, RA groups at 4-5 and 5-6, and no age limit in an
  inclusive madrasah. Read in a [summary](https://www.hanapibani.com/2026/01/juknis-pmbm.html), not in the decree.
- UU 27/2022 article 4 counts a child's data, health data and personal financial data as specific personal data. Collecting
  all of it from families who will not get a seat goes against data minimisation.
- Assumption: families fill in the long part once they know the child is in. A school that wants everything at once can
  have it (BR-002).

## Non-Goals

- Registration fees, deposits and payment proofs. 0019 forbids fee authority on a real unit until Fariz decides.
- Ranking under the public tracks (domisili, afirmasi, prestasi, mutasi) of the region, and distance or DTSEN checks.
- Tests on screen for applicants. 0047 needs a pupil account.
- Messages to families outside Cendekia, electronic signatures and stamp duty.
- A form designer with free layout, conditions or formulas.

## Requirements

### Biodata of a pupil

- FR-001: People shall own one catalogue of personal fields in parts: child, address, father, mother, guardian, previous
  school, document numbers (family card, birth certificate, NIK of the parents), health, support (income and aid cards) and arrival abroad
  (passport, permit). Each field has a key, a type, a label in Indonesian and English and, where it applies, choices. Name, birth, NISN and
  the child's own NIK stay in the student record (0007).
- FR-002: When an operator opens or changes the biodata of a pupil, people shall show or save the answers of one part at a time,
  each checked by its type. Document numbers, health, support and arrival open only with the permission for
  sensitive biodata. Every read is audited.
- FR-003: When a school prints the master register (0043), the biodata shall fill the parts it has. An empty field stays empty.

### A wave and its form

- FR-004: When an operator prepares a wave, admission shall take an optional track name and show waves with the same name, year and grade
  together as one wave with tracks. Each track keeps its own days, seats, order, papers, steps and decision (0024).
- FR-005: When an operator prepares a wave, admission shall propose the form of the unit's kind of school. The operator sets each field to
  asked at registration, asked at re-registration or not asked, and to required or optional, and may add at most 20 questions of
  their own: a line, a text, a number, a date, or one choice of a list.
- FR-006: Admission shall let a wave ask for each paper of an open list, and for up to five the school names itself, at registration or at
  re-registration.
- FR-007: When the principal opens the wave, its form, papers, steps and statements shall not change after that. The office may copy an
  earlier wave with everything but its days.
- FR-008: When the office of a foundation shares the form of a wave that has opened, the other schools of the foundation may choose it as
  their start. A shared form carries no answers and not the text for families, which names the costs and contacts of that school.
- FR-009: A wave shall have a text for families, for example costs and contact, and a language, Indonesian or English, in which the
  questions stand. When the language is English, the pages of the family and the printed sheets of that wave shall be in English.

### Filling in

- FR-010: When a family registers, admission shall take the ten fields of 0024/FR-003 and the fields asked at registration in steps, one
  per part. The first step is the child and the guardian, checked as in 0039. The code comes when it is saved, and the
  submission is a draft that the office cannot open until the family sends it. A place in the queue counts from sending.
- FR-011: When an operator registers a child at the counter, the same steps apply. The operator may save an application whose answers are
  incomplete, and the application names what is missing.
- FR-012: When a family has an offer and takes the seat, admission shall open the fields and papers asked at re-registration, and ask for the
  agreement to each statement of the wave. Agreement keeps the text's version and the time. For a child registered at the
  counter without a code, the office enters the later part and records who agreed. An agreement once given stays. The office sees how many
  answers, papers and statements a child still owes, and may make the child a pupil before all of it is there.
- FR-013: Admission shall print the empty form of a wave, and a filled one for one child. The filled one leaves out health, income and
  document numbers, because paper lies about in an office.

### Selection

- FR-014: When an operator prepares a wave, admission shall take any of seven steps, each once: observation, written test, interview with the child, interview with
  the parents, reading the Qur'an, health check or placement. A step may count towards the score with a weight.
- FR-015: If the wave is for a TK or RA, or for the first grade of an SD or MI, then admission shall refuse a written test, any step that counts
  towards a score and an order by score. The first grade of any other school may use them (this replaces the first-grade rule of 0024/FR-001).
- FR-016: When an operator plans a session of a step with a day, a time, a place and a number of children, admission shall place applicants in it,
  by the office or by the family's own choice where the school allows it, and never more than fit.
- FR-017: Admission shall show and print a participant card with the number, the child's name, the wave and the sessions.
- FR-018: When the person who held a step records its result, admission shall keep a mark from 0 to 100 where the step counts, a result
  (fits, needs talk, does not fit) and a note, or that the child did not come. An operator may waive a step for a child with a reason.
- FR-019: An application is ready (0024/FR-004) once each required paper was seen and each step has a result or was waived. Where the wave
  ranks by score, the weighted mean of the counted steps is the score.

### Result and enrolment

- FR-020: When a decision is approved, each family shall read and print its own letter: seat until a day, reserve, or no seat. There is no list
  of names.
- FR-021: When an operator makes students (0024/FR-010), people shall save the answers of its catalogue as the biodata of the pupil in the
  same transaction. Answers to the school's own questions stay with the application.
- FR-022: When a principal moves free seats from one track to another of the same wave, admission shall change both in one transaction
  with a reason.
- FR-023: When 0024/FR-013 or 0039/FR-011 erases, every answer, result note, session place and agreement of that child shall go too.
- FR-024: When a part with health or support is asked, admission shall ask for a separate agreement to that use, name why the school asks, and
  keep it with the answers. Without it the part stays empty, and the application names it as missing.
- FR-025: When a draft was not sent and its wave closed 30 days ago, admission shall erase it like FR-023.

## Business Rules

- BR-001: A field, choice or paper outside the catalogue is refused. The catalogue is code and its keys never change meaning.
- BR-002: By default registration asks what decides the track and the age, and re-registration asks the rest. Health and support are never
  asked at registration by a preset, except where the kind of school must assess first (an inclusive or special class).
- BR-003: Answers are stored sealed, one part at a time. No answer stands in a log, an event, an address or an audit entry.
- BR-004: An answer never ranks anyone. Order comes from 0024/BR-003 only.
- BR-005: A result and its note are for staff. The family sees that a step took place and the decision.
- BR-006: An age outside the usual limits warns the office and refuses nobody. The rules allow exceptions by hand.
- BR-007: A child is in at most one session per step. A step that has a result cannot be planned again without voiding the result.
- BR-008: After sending, a family changes the first part only while the office has not taken the form in (0039), and the later part only
  between taking the seat and the day the office makes the child a pupil.

## Quality Requirements

- NFR-001: A saved step answers within 1 second for a form with every field on.
- NFR-002: Two families who choose the last place of a session at once cannot both get it.
- NFR-003: The role of an applicant (0039/NFR-001) reads and writes the answers of its own submission only, and cannot read results or notes.

### User Experience

- UX-001: A family sees one part per step, how many steps are left and what is saved. Leaving and returning with the code opens the
  first step that is not complete.
- UX-002: Registration by a preset has at most five steps and every step fits its purpose in one short title.
- UX-003: The office sets up a wave in four steps: the wave, the form, the selection, the check. The preset is chosen already.
- UX-004: Choices such as religion, job, education, income and transport are picked, not typed. A field that has a usual answer is
  not filled in for the family.
- UX-005: Everything works at 360 and 1280 px, by keyboard and with a screen reader, and prints on A4.

## Presets

Beside the ten fields of 0024, which every form has. "Later" is re-registration.

| Preset            | For                           | At registration                                                           | Later                                                                                      | Steps                                               |
| ----------------- | ----------------------------- | ------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ | --------------------------------------------------- |
| `preschool`       | tk, ra                        | nickname                                                                  | child, address, parents, habits and language at home, health with allergy and immunisation | observation, interview with the parents             |
| `primary`         | sd, mi                        | nickname, kindergarten                                                    | child, address, parents, previous school, health, support                                  | observation, interview with the parents             |
| `lower_secondary` | smp, mts                      | NISN, previous school with NPSN, achievements                             | child, address, parents, health, support                                                   | written test, interview with the child              |
| `upper_secondary` | sma, ma                       | as above, subjects of interest                                            | as above                                                                                   | written test, interview with the child              |
| `vocational`      | smk                           | as above, first and second programme                                      | as above, height, weight, colour vision                                                    | written test, health check, interview               |
| `boarding`        | pesantren                     | previous school, reading of the Qur'an, juz memorised, willing to live in | child, address, parents, illnesses, clothing size, who may visit                           | Qur'an, written test, interviews, health check      |
| `diniyah`         | mdt_ula, mdt_wustha, mdt_ulya | day school, reading of the Qur'an                                         | address, parents                                                                           | placement                                           |
| `non_formal`      | pkbm, lkp                     | last diploma, job, reason to learn                                        | child, address                                                                             | placement                                           |
| `inclusive`       | a school with 0064            | kind of need, letter of a doctor or psychologist, therapy                 | as the level                                                                               | observation, interview with the parents             |
| `international`   | a school with 0067            | citizenship, languages, English, last school and grade, learning support  | passport, permit, parents, health, emergency contact                                       | placement, interview with the child and the parents |

The programmes of `vocational` are two questions of the school with a list, because every school teaches other programmes. The office
writes the list before it can save the wave.

A learner of 17 or older at `non_formal` may stand as their own guardian (relationship `self`). People keeps that link as `other`, because a
guardian's rights over a child do not follow from it.

## Contract

Base `/api/v1`. Writes follow 0024 and 0039.

| Operation                  | Method and path                                                     | Permission                          |
| -------------------------- | ------------------------------------------------------------------- | ----------------------------------- |
| `getStudentBiodata`        | `GET /people/students/{studentId}/biodata`                          | `people.biodata.read`               |
| `saveStudentBiodataPart`   | `PUT /people/students/{studentId}/biodata/{part}`                   | `people.biodata.update`             |
| `getSensitiveBiodataPart`  | `GET /people/students/{studentId}/sensitive-biodata/{part}`         | `people.sensitive_biodata.read`     |
| `saveSensitiveBiodataPart` | `PUT /people/students/{studentId}/sensitive-biodata/{part}`         | `people.sensitive_biodata.update`   |
| `getFormCatalogue`         | `GET /admission/form-catalogue`                                     | `admission.intake.read`             |
| `listSharedForms`          | `GET /admission/shared-forms`                                       | `admission.intake.read`             |
| `shareForm`                | `PUT /admission/shared-forms/{intakeId}`                            | `admission.central_page.update`     |
| `getApplicationAnswers`    | `GET /admission/applications/{applicationId}/answers`               | `admission.application.read`        |
| `saveApplicationAnswers`   | `PUT /admission/applications/{applicationId}/answers/{part}`        | `admission.application.review`      |
| `getSubmissionAnswers`     | `GET /admission/submissions/{submissionId}/answers`                 | `admission.application.read`        |
| `saveOwnAnswers`           | `PUT /admission/own-application/answers/{part}`                     | `admission.own_application.update`  |
| `sendOwnApplication`       | `POST /admission/own-application/send`                              | `admission.own_application.update`  |
| `agreeOwnStatements`       | `PUT /admission/own-application/statements`                         | `admission.own_application.respond` |
| `recordReRegistration`     | `PUT /admission/applications/{applicationId}/re-registration`       | `admission.application.review`      |
| `listSessions`             | `GET /admission/intakes/{intakeId}/sessions`                        | `admission.application.read`        |
| `createSession`            | `POST /admission/intakes/{intakeId}/sessions`                       | `admission.application.review`      |
| `updateSession`            | `PUT /admission/sessions/{sessionId}`                               | `admission.application.review`      |
| `deleteSession`            | `DELETE /admission/sessions/{sessionId}`                            | `admission.application.review`      |
| `placeApplicants`          | `PUT /admission/sessions/{sessionId}/applicants`                    | `admission.application.review`      |
| `chooseOwnSession`         | `PUT /admission/own-application/sessions/{step}`                    | `admission.own_application.update`  |
| `recordStepResult`         | `PUT /admission/applications/{applicationId}/results/{step}`        | `admission.step_result.update`      |
| `voidStepResult`           | `DELETE /admission/applications/{applicationId}/results/{step}`     | `admission.application.review`      |
| `listMySessions`           | `GET /admission/my-sessions`                                        | `admission.step_result.update`      |
| `waiveStep`                | `POST /admission/applications/{applicationId}/results/{step}/waive` | `admission.application.review`      |
| `moveSeats`                | `POST /admission/intakes/{intakeId}/seats`                          | `admission.intake.publish`          |

`createIntake` and `updateIntake` gain `track`, `form` with its `statements`, `laterDocuments`, `steps`, `language` and `information`. New permissions:
`people.biodata.*` for operator and principal, and a homeroom teacher reads the biodata of their own class;
`people.sensitive_biodata.*` for operator and principal; `admission.step_result.update` for operator, principal and teachers.
Biodata sits behind `people.biodata`, off by default, and the rest behind `admission.office` and `admission.online`.

A form that breaks FR-005 or BR-001 is a `validation-failed` that names the place, like every other wrong field.

Reading answers leaves the sensitive parts out and marks them `hidden`. `sensitive=true` includes them; it needs
`people.sensitive_biodata.read` and is audited under a name of its own.

### Errors

| Code                | Status | Title                                                                            | When           |
| ------------------- | ------ | -------------------------------------------------------------------------------- | -------------- |
| `biodata-off`       | 403    | Biodata lengkap belum dibuka untuk sekolah ini                                   | flag off       |
| `sensitive-answers` | 403    | Akun Anda tidak bisa membuka data kesehatan, penghasilan, dan nomor dokumen      | FR-002, FR-011 |
| `answers-missing`   | 422    | Masih ada isian wajib yang kosong                                                | FR-010, FR-012 |
| `step-forbidden`    | 422    | TK, RA, dan kelas pertama SD atau MI tidak boleh dites atau dinilai dengan angka | FR-015         |
| `session-full`      | 409    | Jadwal ini sudah penuh                                                           | FR-016         |
| `session-used`      | 409    | Pindahkan dulu semua anak dari jadwal ini                                        | FR-016         |
| `step-has-result`   | 409    | Tahap ini sudah ada hasilnya                                                     | BR-007         |
| `no-seat-to-move`   | 409    | Tidak ada kursi kosong yang bisa dipindahkan                                     | FR-022         |

## Data

| Table                    | Holds                                                                                                                                                                  |
| ------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `people.student_biodata` | One sealed part per pupil, with version                                                                                                                                |
| `admission.intake`       | Gains track, form with its statements, steps, language and information. The form is checked by the domain and by size here                                             |
| `admission.shared_form`  | Which opened wave of which school the office of a foundation shares, and who shared it                                                                                 |
| `admission.seat_move`    | Seats that went from one track to another, the reason, who moved them and when                                                                                         |
| `admission.answer`       | One sealed part of what a family wrote. It belongs to the online form, or to an application made at the counter; an application made of an online form reads that form |
| `admission.application`  | Gains the day it was decided, which stands on the letter                                                                                                               |
| `admission.agreement`    | Which statement, a digest of its text, who agreed and when                                                                                                             |
| `admission.session`      | Step, day, time, place, room for how many                                                                                                                              |
| `admission.session_seat` | Which application sits in which session                                                                                                                                |
| `admission.step_result`  | Mark, result, sealed note, who and when, or the reason of a waiver. Voided, never deleted, until erased                                                                |

All carry `unit_id`, `FORCE ROW LEVEL SECURITY` and the tenancy policy, and join the exit export (0021) and the school copy (0050). A sealed
part is bound to its owner, so at enrolment people seals the answers again for the pupil.

## Threat model

| Risk                                                       | Control                                                                                                             |
| ---------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| A dump or a log shows health, income or identity numbers   | BR-003, sealed under the key of people, bound to the record and the part                                            |
| Staff read health or income out of curiosity               | A permission of their own and an audited read (FR-002)                                                              |
| A family reads what the school wrote about their child     | NFR-003: no grant on results and notes for the applicant's role                                                     |
| A family changes answers after the decision                | Only fields asked later are open, from taking the seat until the child is a pupil. The database holds the same rule |
| A school collects too much from children it will not admit | BR-002 and the preset; FR-023 erases                                                                                |
| A forged form with unknown keys or huge texts              | BR-001, a limit per type, at most 200 answers and 32 KB a part                                                      |
| A child of six is tested in secret                         | FR-015 in the domain and in the database                                                                            |

## Acceptance Criteria

- AC-001 (FR-001, FR-002, BR-001): biodata saves and returns by part; an unknown field, a wrong type and a forged unit are refused; without the
  sensitive permission health stays closed; the audit names no value.
- AC-002 (FR-004, FR-022): two tracks of one wave have their own seats and papers, families choose between them, and seats move only when free.
- AC-003 (FR-005 to FR-007): each preset opens a valid wave for its kind of school; a changed form after opening is refused.
- AC-004 (FR-008): a school of the foundation starts from the shared form; another foundation does not see it.
- AC-005 (FR-010, FR-011, NFR-003): a family saves a step, returns with the code and sends; a missing required answer is named; another code reads
  nothing; the counter does the same steps.
- AC-006 (FR-012): with the seat the family completes the later part and agrees; before that it cannot.
- AC-007 (FR-014 to FR-016, NFR-002, BR-007): sessions fill to their number; two at once get one place; a first grade of SD refuses a test.
- AC-008 (FR-018, FR-019): results make the application ready and give the weighted score; a waiver needs a reason; the family sees no result.
- AC-009 (FR-020): each family prints its own letter for each outcome; nobody else can.
- AC-010 (FR-021, FR-003): the pupil has the biodata after enrolment, and the master register shows it.
- AC-011 (FR-023, FR-025): erasing leaves no answer, note, place or agreement; a draft goes 30 days after its wave closed and a sent form does not.
- AC-012 (FR-009, FR-013, FR-017, UX-001 to UX-005): on the real API at 360 and 1280 px, a family and the office of a TK, SD, SMP, SMK, pesantren,
  PKBM and an international school each go from the wave to the pupil.
- AC-013 (FR-024): health is refused without its own agreement; with it, the office reads the part and the read is audited.

## Stories

- ST-59.1 biodata in people, with its screen and the master register (FR-001 to FR-003).
- ST-59.2 tracks and forms with presets, for the office and the family (FR-004 to FR-007, FR-009 to FR-011).
- ST-59.3 steps, sessions, card and results (FR-014 to FR-019).
- ST-59.4 re-registration, statements, letter, enrolment and erasing (FR-012, FR-020, FR-021, FR-023 to FR-025).
- ST-59.5 shared forms, moving seats, printing, English, and the walk per kind of school (FR-008, FR-013, FR-022, AC-012).

## Open Questions

- For Fariz: may a private school record that a registration fee was paid (0019)? Built as: no field, only the text for families.
- For Fariz: is 180 days short enough for health and income data of children who were not admitted? The preset avoids most of it (BR-002).
- For Fariz: how long does admission keep the form of a child who became a pupil? Built as: what a family sent online goes 180 days after the
  wave closed, like every form; what the counter wrote and the agreements stay with the application. The biodata of the pupil is a copy of
  its own.
- For Fariz: who approves the statement texts a school asks families to agree to? Built as: the school writes them.
- Not verified: the quotas of the SMK circular 01/2026 and the decree behind PMBM 2026/2027. No rule here depends on them.

## Changes to other specs

- 0024: the non-goal "tests" ends; a wave gains a track, steps and later papers; UX-001 (ten fields) holds for the first step only.
- 0009: the agreement of FR-024 is kept with the application, because an applicant has no verified guardian record yet. After
  enrolment consent follows 0009.
- 0039: the form is no longer one page (UX-001); a submission starts as `draft` and reaches the office when sent.
- 0057: a pupil sent onward has the ten fields; the family fills in the rest with the code.

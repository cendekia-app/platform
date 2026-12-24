# 0040. Question bank and exams on paper

Status: Adopted for build under Fariz's delegation, 2026-12-24; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.7.0
Epics: EP-45, EP-40
Modules: exam, grading, academic, access, roster, people, org, audit
Depends on: 0005 (permissions), 0006 (flags), 0007 (classes), 0009 (audit), 0033 (subjects, teachers and the grade book)
Updated: 2026-12-24

## Objective

A teacher writes a question once and uses it for years. An exam becomes a paper on the school's letterhead with its answer
sheet, key and blueprint in one sitting. After the exam the teacher types or pastes the answers, sees which questions
failed the class, and sends the marks to the grade book without copying a number.

## Evidence and assumptions

- EP-45 asks for a question bank, packages and item analysis, and EP-40 for a question bank model that exams share.
  [Roadmap](../ROADMAP.md)
- The national academic ability test uses single choice, choice with more than one right answer, and statements judged one
  by one, according to a press report that cites BSKAP rule 045/H/AN/2025
  ([report](https://www.detik.com/edu/detikpedia/d-8083189/3-jenis-soal-tka-jenjang-sma-dan-sederajat-2025-panduan-belajar-nih));
  the rule itself was not read. Matching, short answers and essays are assumed to be common in school papers.
- Teaching material on item analysis splits a large group into the highest and lowest 27% and says that needs about 100
  pupils. No official ministry guide was found. The limits in BR-005 are common classroom practice, not a rule, so the
  screen gives advice and never changes a mark.
- Assumption: teachers keep their questions in Word, so pasting text matters more than a form.

## Non-Goals

- Sitting an exam on screen, timers, proctoring and devices. The data is ready for it; see Data.
- Reading answer sheets with a camera, several shuffled versions of one paper, and questions written by AI.
- Formulas as typeset mathematics. Text keeps every Unicode sign, and Arabic runs from right to left.
- Seating plans, exam cards and proctor rosters.

## Requirements

- FR-001: When a teacher saves questions for a subject they teach, exam shall keep each with its class level, topic,
  indicator and kind: `choice`, `multiple`, `statement`, `match`, `short` or `essay`. One request holds up to 100, so a
  pasted document is saved as a whole or not at all.
- FR-002: When a teacher opens the bank, exam shall list their own questions and those that colleagues shared for a subject
  they teach. A principal reads all. Only the author changes, shares or archives a question.
- FR-003: When a teacher builds an exam, exam shall keep its order, its points and its instructions as a draft that only its
  author changes. An exam holds questions of its own subject that its author can read.
- FR-004: When the author finalises an exam, exam shall copy every question into it, so that a later change in the bank
  never changes a printed paper. The author may open it again while no answers are recorded.
- FR-005: When a teacher opens a final exam, the web shall print the paper, an answer sheet, the key with the marking guide,
  and the blueprint.
- FR-006: When a teacher plans a final exam for a class, exam shall accept only a class in which they teach that subject. A
  shared exam can be planned by every teacher of the subject.
- FR-007: When a teacher records answers, exam shall mark what has a key by itself and take the points of short answers and
  essays from the teacher. Only what changed is sent, and an old version is refused.
- FR-008: When a teacher pastes or opens a table of answers, the web shall match pupils by NIS, show what it read and which
  rows it could not use, and save nothing until the teacher does.
- FR-009: When answers exist, exam shall show per question how many were right, how well it separates strong from weak
  pupils, and how often each option was chosen, for one class or all classes the caller may read.
- FR-010: When a teacher sends the results of a class, exam shall refuse while a pupil is incomplete, and grading shall add
  one assessment to the grade book or update the one it added before. A remedial score stays.
- FR-011: When any of these writes succeeds, exam shall audit it in the same transaction without questions, names, answers
  or marks. Opening the answers of a class shall be recorded as a sensitive read.

## Business Rules

- BR-001: Points are whole numbers. For `statement` and `match` they count per line; for other kinds per question.
- BR-002: `multiple` earns its points only when exactly the right options are chosen. A blank earns 0.
- BR-003: The mark is points earned out of points possible, times 100, rounded half up.
- BR-004: A pupil is complete when every question has an answer, a dash for one left blank, or points; or when absent. An
  absent pupil gets no mark in the grade book, so the teacher can still give a later exam.
- BR-005: Difficulty is the share of points earned: under 30% hard, over 70% easy. Separation is that share in the upper
  group minus the lower: under 20 needs revision. Groups are 27% from 100 pupils, half below that, and are left out under 10.
  An option other than the key that fewer than 5% chose does not mislead anyone; this is shown from 20 pupils.
- BR-006: Results are never ranked between pupils, classes or teachers.

## User experience

- UX-001: On a desk answers are typed in a table where a letter moves to the next question. On a phone the teacher opens one
  pupil and taps.
- UX-002: Pasting text shows each question as it was understood, and names what is missing, before saving.
- UX-003: The exam page shows one next step at a time: questions, finalise, print and plan, answers, analysis, send.
- UX-004: Words: Bank soal, Ujian, Kunci, Lembar jawaban, Kisi-kisi, Analisis soal, Kirim ke buku nilai.

## Contract

Base `/api/v1/exam`. Writes take `If-Match`; creations take `Idempotency-Key`.

| Operation             | Method and path                     | Permission             | Success | Errors (codes)                        | Covers         |
| --------------------- | ----------------------------------- | ---------------------- | ------- | ------------------------------------- | -------------- |
| `listExamQuestions`   | GET /questions                      | `exam.question.read`   | 200     | —                                     | FR-002         |
| `createExamQuestions` | POST /questions                     | `exam.question.update` | 201     | `exam-subject-invalid`                | FR-001         |
| `updateExamQuestion`  | PUT /questions/{questionId}         | `exam.question.update` | 200     | `not-found`                           | FR-001, FR-002 |
| `listExamPapers`      | GET /papers                         | `exam.paper.read`      | 200     | —                                     | FR-003         |
| `createExamPaper`     | POST /papers                        | `exam.paper.update`    | 201     | `exam-subject-invalid`                | FR-003         |
| `getExamPaper`        | GET /papers/{paperId}               | `exam.paper.read`      | 200     | `not-found`                           | FR-003, FR-005 |
| `saveExamPaper`       | PUT /papers/{paperId}               | `exam.paper.update`    | 200     | `exam-state`, `exam-question-invalid` | FR-003         |
| `discardExamPaper`    | POST /papers/{paperId}/discard      | `exam.paper.update`    | 204     | `exam-state`                          | FR-003         |
| `finalizeExamPaper`   | POST /papers/{paperId}/finalize     | `exam.paper.update`    | 200     | `exam-state`, `exam-empty`            | FR-004         |
| `reopenExamPaper`     | POST /papers/{paperId}/reopen       | `exam.paper.update`    | 200     | `exam-state`, `exam-has-answers`      | FR-004         |
| `createExamSitting`   | POST /papers/{paperId}/sittings     | `exam.result.update`   | 201     | `exam-state`, `exam-class-invalid`    | FR-006         |
| `getExamSitting`      | GET /sittings/{sittingId}           | `exam.result.read`     | 200     | `not-found`                           | FR-007         |
| `discardExamSitting`  | POST /sittings/{sittingId}/discard  | `exam.result.update`   | 204     | `exam-has-answers`                    | FR-006         |
| `saveExamAnswers`     | PATCH /sittings/{sittingId}/answers | `exam.result.update`   | 200     | `validation-failed`                   | FR-007         |
| `sendExamResults`     | POST /sittings/{sittingId}/send     | `exam.result.update`   | 200     | `exam-incomplete`, `gradebook-locked` | FR-010         |
| `getExamAnalysis`     | GET /papers/{paperId}/analysis      | `exam.result.read`     | 200     | `not-found`                           | FR-009         |

Every operation needs the flags `grading.report_cards` and `exam.paper_exams`, both off by default, and answers `exam-off`
without them, `exam-no-staff-record` for a writer without a staff record, and `exam-unavailable` when another module failed.

Grading offers `Intake.Receive`: one set of marks for a teaching row and semester, named by its source, which the caller must
teach. It answers with the grade book's own refusals.

## Data

| Table             | Holds                                                                                                  |
| ----------------- | ------------------------------------------------------------------------------------------------------ |
| `exam.question`   | Author, subject, level, topic, indicator, kind, content, shared, archived                              |
| `exam.paper`      | Author, subject, level, title, minutes, instructions, shared, status `draft` or `final`                |
| `exam.paper_item` | Place, points, the question it came from, and the frozen content once final                            |
| `exam.sitting`    | An exam given to a class on a day, how it is taken (`paper`), and which version went to the grade book |
| `exam.attempt`    | One pupil in a sitting, and whether they were absent                                                   |
| `exam.response`   | One pupil's answer to one item, in the letters of the final paper, with the points earned              |

All carry `unit_id`, `FORCE ROW LEVEL SECURITY` and the tenancy policy. `grading.assessment` gains `source_id`.

An exam on screen adds a way of taking to `sitting`, and a start, a deadline and a state to `attempt`. A shuffled screen
translates to the letters of the final paper before it saves, so answers, marks and analysis stay as they are.

## Threat model

| Risk                                             | Control                                                                                    |
| ------------------------------------------------ | ------------------------------------------------------------------------------------------ |
| A question leaks before the exam                 | Private until shared; the office cannot read the bank; every read checks author or subject |
| A teacher reads or changes another class's marks | The sitting's teaching row is checked on every request                                     |
| A printed paper and its key drift apart          | FR-004 freezes both together                                                               |
| Marks are sent twice or to a closed book         | One assessment per source; grading refuses a handed-in book                                |
| Answers or names leak through logs               | FR-011                                                                                     |
| Another unit reads anything                      | Forced row-level security                                                                  |

## Acceptance Criteria

- AC-001 (FR-001, FR-002): a batch with one bad question saves nothing; a colleague sees a question only once it is shared
  and only for a subject they teach; the office is refused.
- AC-002 (FR-003, FR-004): changing a question after finalising leaves the paper as it was; an exam with answers stays final.
- AC-003 (FR-006): a class the teacher does not teach is refused, and another teacher's sitting is `not-found`.
- AC-004 (FR-007, BR-001 to BR-004): every kind is marked by its rule; the mark lies between 0 and 100 and never falls when
  an answer becomes right.
- AC-005 (FR-009, BR-005): the analysis of a known table gives the shares worked out by hand; groups are left out under 10.
- AC-006 (FR-010): an incomplete class is refused; sending twice leaves one assessment; a remedial score stays; a handed-in
  book refuses.
- AC-007 (FR-011): audit entries hold no question, answer, name or mark; another unit sees nothing.
- AC-008 (UX-001 to UX-003, FR-005, FR-008): from a pasted question to a mark in the grade book, at 360 px and 1280 px on the
  real API.

## Open Questions

- For Fariz: should a deputy for curriculum, who has no role yet, read the whole bank like a principal?
- For Fariz: may an operator type answers for teachers? Built as: no, because the bank and its keys stay with teachers.
- Pictures in questions need the file storage of 0004 and follow as a second step of this spec.

## Changes

# 0047. Assignments and exams on screen

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.7.0
Epics: EP-45, EP-46
Modules: exam, learning, access, audit, apps/frontend/web
Depends on: 0036 (family scope), 0038 (student accounts), 0040 (exams on paper), 0041 (assignments)
Updated: 2026-12-25

## Objective

A student signs in, sees what is due, writes the answer to an assignment and takes an exam on a phone or computer. The
teacher sees who is working, marks only what needs a person, and sends the marks to the grade book with the button they
already know. A lost connection or an empty battery costs a student no answers.

## Evidence and assumptions

- 0040 left room for this: a way of taking on the sitting, and a start and a deadline on the attempt.
- 0038 gives one answer to who the signed-in student is, in Go and in the database. A guardian is nobody there.
- Schools know the pattern of the national computer tests: the person who runs the room announces a token, and a student
  types it to begin. This comes from press articles and copies of house rules
  ([Tirto on proctors](https://tirto.id/tugas-fungsi-petugas-pendataan-proktor-tes-kemampuan-akademik-hhAK)); the BSKAP
  rule on the national assessment (015/H/KP/2023) could not be opened on 2026-12-25.
- Disturbances are common: students were thrown out or saw empty pages in the national test of November 2025
  ([NU Online](https://nu.or.id/nasional/mendikdasmen-akui-banyak-kendala-teknis-dalam-pelaksanaan-tka-2025-U6qz7)).
  So resuming and extra time are part of the first version.
- Assumption: many students, above all in primary school, have no account. Their guardian reads the homework, and their
  teacher records work and answers as on paper, in the same list.

## Non-Goals

- A locked exam app and cameras. [0048](0048-exam-room-and-exam-integrity.md) guards an exam, and a person decides what an
  event means.
- An exam server in the school without internet. A short loss of connection is covered; a day without is a paper exam.
- Files and photos as an answer. They need file storage.
- Showing the key or the right answers to students afterwards. The questions stay usable, and the teacher discusses them.
- Exams for guardians to read, rankings, and messages about homework.

## Requirements

### Assignments

- FR-001: When a teacher gives an assignment, they may let students hand it in on screen. Turning that off again shall be
  refused once a student handed something in.
- FR-002: When a student or a guardian opens the portal, learning shall list the assignments of the child's class today,
  from the day they are given until 90 days after they were due, with the teacher's record for that child: state, score
  and note.
- FR-003: When a student hands in a text, learning shall keep the last version and the server's time. This stays possible
  until the teacher recorded something for that student. A guardian shall be refused.
- FR-004: When a teacher opens the assignment, learning shall show who handed in, the text and the time. Work that came in
  counts as handed in, or as late after the due day, until the teacher records something else.
- FR-005: When a teacher records work, they may add a note to the student.

### Exams

- FR-006: When a teacher gives a final exam to a class, they may choose the screen, with the time it opens and closes and
  whether questions and options are shuffled. Exam shall make a code of six signs. The time and the shuffling can change
  until the first student starts.
- FR-007: When a student opens the portal, exam shall list the exams on screen of the class they are in today that have
  not been over for more than 30 days, without a single question.
- FR-008: When a student types the code between opening and closing, exam shall start their time and only then hand out the
  questions, without key, guide or indicator. A wrong code starts nothing.
- FR-009: When a student answers a question, the web shall send it at once and keep it on the device until the server has
  it. Exam shall refuse an answer of another form than the question asks, and any answer after the end.
- FR-010: When a student opens the exam again, on any device, they shall continue with their own answers and the time left.
- FR-011: When the time is over or the student hands in, the exam shall be finished, also with the browser closed.
- FR-012: While an exam runs, exam shall show the teacher per student: not started, working with how many answers and until
  when, or finished, and how often they left the page.
- FR-013: When a teacher gives a student extra minutes, exam shall move that student's end, and open a finished exam again.
- FR-014: When a student finished, exam shall mark what has a key. The teacher reads short answers and essays question by
  question and gives points. A teacher cannot change an answer that a student gave on screen.
- FR-015: When the marks went to the grade book, a student shall see their own mark.
- FR-016: When any of these writes succeeds, exam and learning shall audit it without a text, answer, code or mark, except
  that single answers during an exam are not audited; starting and handing in are.

## Business Rules

- BR-001: The end is the start plus the minutes of the exam, and never after closing. Extra minutes may pass closing.
- BR-002: An answer is accepted up to 15 seconds after the end, for a slow connection. The screen stops at the end.
- BR-003: A question without an answer when the exam is finished counts as left blank: 0 points. An empty essay needs no
  marking.
- BR-004: A shuffled option keeps the letter it has on the final paper when it is sent. Statements and pairs keep their
  order.
- BR-005: A student without a start is not finished. The teacher records them as absent, gives extra minutes later, or
  types answers they gave on paper.
- BR-006: Leaving the page changes no mark by itself.

## User Experience

- UX-001: The portal shows `Tugas` and `Ujian` right under the name while something is due, the nearest first.
- UX-002: An exam shows one question at a time with large targets, the time left, and a grid of numbers with what is
  answered and what the student marked as unsure. Before handing in, it names how many are still empty.
- UX-003: The screen always says whether answers are saved. Without a connection it says so calmly, keeps the answers, and
  sends them when it is back.
- UX-004: The teacher's page shows the code in large letters, then the students by state.
- UX-005: Words: `Dikerjakan di layar`, `Kode ujian`, `Belum mulai`, `Mengerjakan`, `Selesai`, `Tambah waktu`, `Ragu-ragu`.

## Contract

`child` is the scope of 0036. Permissions are held by the student for themself; reading assignments also by the guardian.

| Operation               | Method and path                                        | Permission                   | Scope | Errors (codes)                          | Covers         |
| ----------------------- | ------------------------------------------------------ | ---------------------------- | ----- | --------------------------------------- | -------------- |
| `listChildAssignments`  | GET /learning/family/assignments                       | `learning.child_work.read`   | child | —                                       | FR-002         |
| `handInAssignment`      | PUT /learning/family/assignments/{assignmentId}/answer | `learning.child_work.submit` | child | `not-found`, `learning-closed`          | FR-003         |
| `listStudentExams`      | GET /exam/family/exams                                 | `exam.student_exam.read`     | child | —                                       | FR-007, FR-015 |
| `startStudentExam`      | POST /exam/family/exams/{sittingId}/start              | `exam.student_exam.take`     | child | `not-found`, `exam-code`, `exam-closed` | FR-008, FR-010 |
| `saveStudentAnswer`     | PUT /exam/family/exams/{sittingId}/answers/{itemId}    | `exam.student_exam.take`     | child | `not-found`, `exam-closed`              | FR-009         |
| `reportStudentPresence` | POST /exam/family/exams/{sittingId}/presence           | `exam.student_exam.take`     | child | `not-found`                             | FR-012         |
| `finishStudentExam`     | POST /exam/family/exams/{sittingId}/finish             | `exam.student_exam.take`     | child | `not-found`                             | FR-011         |
| `updateExamSitting`     | PUT /exam/sittings/{sittingId}                         | `exam.result.update`         | unit  | `exam-has-answers`                      | FR-006         |
| `getExamProgress`       | GET /exam/sittings/{sittingId}/progress                | `exam.result.read`           | unit  | `not-found`                             | FR-012         |
| `extendExamTime`        | POST /exam/sittings/{sittingId}/extra-time             | `exam.result.update`         | unit  | `not-found`, `exam-state`               | FR-013         |

`createExamSitting`, `getExamSitting`, `createAssignments`, `getAssignment` and `saveAssignmentWork` gain fields. The flags
`exam.screen_exams` and `learning.online_work` are off by default and need the flags of 0040 and 0041. What a student does
also needs `access.student_accounts`; a guardian reads assignments without it.

## Data

| Table                 | Change or content                                                                    |
| --------------------- | ------------------------------------------------------------------------------------ |
| `exam.sitting`        | Gains `on_screen`, `opens_at`, `closes_at`, `shuffled`, `code`                       |
| `exam.seat`           | One student on screen: start, end, hand-in, seed, times away, and the mark once sent |
| `exam.screen_answer`  | The last answer of a student to one question, with the server's time                 |
| `learning.assignment` | Gains `on_screen`                                                                    |
| `learning.answer`     | The text a student handed in, with the server's time                                 |
| `learning.submission` | Gains `note`                                                                         |

The family role reads no table of `exam` except its own seat and answers. Lists and questions come from functions that check
unit, class and seat, and never return a key. Writes need `tenancy.family_pupil()` and an open seat, checked in the policy.

## Threat model

| Risk                                                   | Control                                                                                  |
| ------------------------------------------------------ | ---------------------------------------------------------------------------------------- |
| A student reads questions or the key before the exam   | Questions only after a start; the key never leaves the database for a family request     |
| A student starts at home                               | The code is announced in the room; it is never returned to a student                     |
| A student guesses the code                             | Six signs out of 31: nearly 900 million codes, and a new one per exam                    |
| A student answers after the end by changing the clock  | The server's time in the policy                                                          |
| A student answers for a classmate                      | The seat and the answers are tied to `family_pupil()` by forced row-level security       |
| A guardian does the child's exam from their account    | The permission and the policy both refuse a guardian                                     |
| Counting page changes becomes surveillance of children | Only a number, only during the exam, seen by the teacher of the class, never on a report |
| Children's texts leak                                  | Not in logs or audit; opening them is a sensitive read; the school data copy holds them  |

## Acceptance Criteria

- AC-001 (FR-002, FR-003): a student hands in and changes a text; a guardian of the same child reads the assignment and is
  refused; another class sees nothing; after the teacher recorded a score the text stays as it is.
- AC-002 (FR-004): work after the due day in Jakarta counts as late until the teacher says otherwise.
- AC-003 (FR-008): no answer of the API and no function of the family role holds a key before or during an exam; a wrong
  code, a closed exam and another class start nothing.
- AC-004 (FR-009, FR-011, BR-001, BR-002): an answer after the end is refused by the database, also when Go allows it.
- AC-005 (FR-010): a second start returns the same questions in the same order, with the answers and the same end.
- AC-006 (FR-013): extra minutes open a finished exam for one student only.
- AC-007 (FR-014, BR-003, BR-004): a shuffled exam gives the same mark as the same answers on paper; blanks give 0.
- AC-008 (FR-016): the trail names the student as `student` and holds no text, code, answer or mark; another unit sees
  nothing.
- AC-009 (UX-001 to UX-004): on the live stack a student takes an exam, loses the connection, continues, hands in and sees
  the mark after the teacher sent it, at 360 and 1280 px.

## Open Questions

- For Fariz with a lawyer: does counting how often a child left the page need to be in the parent's consent text of 0038?
- For Fariz: how long should texts and answers of students be kept? Built as: like the marks, until a rule exists.
- For Fariz: should students see their mark right after an exam without essays? Built as: only after the teacher sent it.

## Changes

- 2026-12-25: written and adopted for build.
- 2026-12-25: 0048 replaces `reportStudentAway` by `reportStudentPresence` and lets one device work at a time.

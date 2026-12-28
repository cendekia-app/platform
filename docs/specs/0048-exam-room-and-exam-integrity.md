# 0048. The exam room and exam integrity

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.7.0
Epics: EP-45
Modules: exam, audit, apps/frontend/web
Depends on: 0040 (exams on paper), 0047 (exams on screen)
Updated: 2026-12-25

## Objective

A student works in a calm room with the tools they know from paper: the reading beside the question, a marker, options
they can cross out, a clock they can hide, and one last look before handing in. A teacher can guard an exam so that
cheating is harder and is seen while it happens. A person always decides what an event means.

## Evidence and assumptions

- [Bluebook](https://bluebook.collegeboard.org/students/tools), the app of the digital SAT, lets a student hide the clock
  until five minutes remain, mark a question for review, cross out options, highlight, zoom, and see skipped and marked
  questions in a menu. The room takes over those behaviours.
- Rules of the national test of 2025 name devices, photos of questions and having somebody else take the test as heavy
  violations ([detik](https://www.detik.com/edu/sekolah/d-8183644/)).
- A web page cannot lock a computer. It learns that it is hidden or lost the focus, may ask for the full screen, and in
  Chrome and Edge may keep some keys and see a second screen
  ([Keyboard.lock](https://developer.mozilla.org/en-US/docs/Web/API/Keyboard/lock),
  [Screen.isExtended](https://developer.mozilla.org/en-US/docs/Web/API/Screen/isExtended)). It cannot see an overlay of
  another program, and nothing sees a second phone.
- [Safe Exam Browser](https://safeexambrowser.org/developer/seb-config-key.html) locks Windows, macOS and iOS. Its config
  key shows a site that the right settings are in use. It has no Android version.
- Cameras with automatic judgement wrongly suspect students and record children at home
  ([EFF](https://www.eff.org/node/105261), [ASEE](https://peer.asee.org/37915.pdf)).
- Scores of answer similarity find pairs worth a talk, but cannot say who cheated
  ([arXiv 2607.27978](https://arxiv.org/abs/2607.27978)).
- Assumption: most students use an Android phone in the classroom with the teacher present. The guard helps that teacher
  and does not replace them.

## Non-Goals

- Cameras, microphones, recordings of the screen, faces and any automatic verdict. See Open Questions.
- Reading what a student copied or typed elsewhere. Only that it happened is kept.
- A Cendekia app that locks Android. It would be a new app under ADR 0018.
- Changing a mark because of an event or a similarity.

## Requirements

### The room

- FR-001: When a question has a reading, the web shall show it beside the question where there is room, each with its own
  scroll, and above the question on a narrow screen.
- FR-002: When a student marks a sentence, crosses out an option, or flags a question, the web shall keep that on the
  device until the exam is handed in. None of it is sent or changes an answer.
- FR-003: When a student hides the clock, it shall come back for the last five minutes.
- FR-004: When a student passes the last question, the web shall show every number with what is answered, open and
  flagged. Handing in is only possible from there.

### The guard

- FR-005: Where an exam is guarded, exam shall change its code every five minutes, and accept the code before it for five
  more.
- FR-006: When a student goes on at another device or tab, exam shall close the first one. Where the exam is guarded, it
  shall also lock until a teacher releases it.
- FR-007: While an exam is guarded, the web shall ask for the full screen where the browser has one, cover the questions
  whenever the page is not in front, put the hidden mark of FR-018 over the page, and stop copying, printing and
  pasting text from elsewhere.
- FR-008: When a student leaves the page, opens another window, tries to copy or paste, gets at least 40 signs into an
  answer at once, or uses a second screen, exam shall keep the kind and the time, and for departures how long they took.
- FR-009: When a student leaves a guarded exam for the third time since the last release, exam shall lock it: no question
  is read and no answer is taken. The clock keeps running, and a teacher can add time.
- FR-010: While an exam runs, exam shall show the teacher who is locked, who is not connected and how much was noted per
  student, the locked first, and the events of one student on request.
- FR-011: When a teacher releases a student, the exam shall go on with all answers, and the count shall start again. The
  release is audited.
- FR-012: Before a student starts, the web shall say what is guarded, what the teacher sees, and that no camera,
  microphone or other screen is recorded.

### The locked browser

- FR-014: Where a school uses Safe Exam Browser, exam shall give it one settings file, and a teacher may ask for that
  browser per exam. Everything of the guard also holds there, except asking for the full screen.
- FR-015: When a student starts such an exam, exam shall refuse it unless the browser proves with its config key that it
  shows this page under those settings.

### Encryption and the hidden mark

- FR-016: When a browser tab starts an exam, it shall make a key that the browser never gives away, and sign every start,
  answer, report and hand-in with it. Exam shall refuse what is not signed, and knows the device by that key, so a copied
  session or a program outside the page cannot answer for the student.
- FR-017: exam shall seal the questions, pictures and sounds for the page that asks, with a key that lives as long as the
  page. What travels, what a proxy or a log keeps, and what the browser stores holds no readable question. What a student
  has not sent yet is kept encrypted on the device, and its key is gone after signing out.
- FR-018: While an exam is guarded, the web shall cover the page with a pattern that no eye sees and that is different
  for every student. When a teacher picks a screenshot, the web shall name the student of the class whose screen it shows,
  say that it is of another class, or say that it finds nothing. The picture is not sent anywhere. The door tells students
  that their screen carries the mark.

### Questions with more than plain letters

- FR-020: exam shall keep a picture with a reading, a question and an option, and a sound with a question. Each has words
  that say what it holds. An option may be only a picture.
- FR-021: exam shall take PNG, JPEG and WebP up to 1 MB and MP3, M4A, OGG and WAV up to 4 MB, judged by their bytes.
- FR-022: When a student asks for a picture or a sound, exam shall give it only while they work on an exam that shows it,
  on the device that counts, and sealed as in FR-017.
- FR-023: The web shall show each paragraph from the side its script starts, with a type and line height that fit Arabic
  with vowel signs, Javanese, Sundanese, Balinese, Chinese, Japanese and Korean, in the bank, on paper and in the room.
- FR-024: The web shall show formulas with fractions, powers, roots and signs, tables, and bold, italic and underlined
  words, written as light marks in the text, with buttons for who does not know them.

### Afterwards

- FR-013: When a teacher opens the similarity of a class, the web shall name pairs who gave the same wrong answers far
  more often than chance, with the number of questions. Right answers do not count. Below 10 students with answers or 5
  questions with one right answer it shall say that it cannot compare.

## Business Rules

- BR-001: Losing the focus for less than a second, such as to a notification, is not counted. The same kind of event
  within three seconds counts once.
- BR-002: Extra time, releasing and marks stay with the teacher. Nothing in this spec changes a mark by itself.
- BR-003: For FR-013, chance per question is how often two wrong answers in the class are equal, with one more for every
  option. A pair is named when the chance of at least so many equal mistakes, over all pairs, is below one in a hundred
  (Bonferroni), and at least five mistakes are equal. The limits 10, 5 and one in a hundred are choices of this spec.
- BR-005: The hidden mark is a reason to talk, like an event: somebody else may have held the device.
- BR-004: An exam keeps at most 500 events per student.

## User Experience

- UX-001: From 1024 px the numbers stand beside the question. On a phone they open from the bar at the bottom.
- UX-002: On a keyboard A to J picks an option, the arrows move and R flags, while the focus is in the question.
- UX-003: A covered or locked room says calmly what happened, that the answers are safe, and what to do next.
- UX-004: Giving an exam takes the steps class, time and guard. A guarded exam is preselected on screen.
- UX-005: Words: `Mode fokus`, `Pengamanan`, `Terkunci`, `Buka kunci`, `Kejadian`, `Kemiripan`. Never `curang` about a
  student; both lists say that they are a reason to talk and no proof.
- UX-006: A question lies on one sheet on a quiet desk, with its reading on the same sheet. A strip under the bar shows how
  far the exam is.
- UX-007: The teacher sees the code beside how many have finished, work, wait or are locked, and can show the code large
  for a projector.

## Contract

| Operation               | Method and path                                         | Permission               | Scope | Errors (codes)            | Covers        |
| ----------------------- | ------------------------------------------------------- | ------------------------ | ----- | ------------------------- | ------------- |
| `reportStudentPresence` | POST /exam/family/exams/{sittingId}/presence            | `exam.student_exam.take` | child | `not-found`               | FR-006 to 009 |
| `releaseExamSeat`       | POST /exam/sittings/{sittingId}/release                 | `exam.result.update`     | unit  | `not-found`, `exam-state` | FR-011        |
| `listExamSeatEvents`    | GET /exam/sittings/{sittingId}/seats/{studentId}/events | `exam.result.read`       | unit  | `not-found`               | FR-010        |

`reportStudentPresence` replaces `reportStudentAway` of 0047. Starting, answering, reporting and handing in carry the
public `key` of the device and a `signature`, and gain the errors `exam-device`, `exam-held` and `exam-moved`. The screen of a sitting gains `guard`.

`startStudentExam` returns `sealed` instead of the questions. `openStudentExamFile` (POST
/exam/family/exams/{sittingId}/files/{fileId}/open, `exam.student_exam.take`, child) returns one file, sealed.
`createExamFile` (POST /exam/files, `exam.question.update`) and `getExamFile` (GET /exam/files/{fileId},
`exam.question.read`) are for teachers. The signed words and the sealing are described in the contract: ECDSA and ECDH on
P-256, HKDF with SHA-256 and AES-256-GCM, all in the standard library of Go and in every browser.

`getExamBrowserFile` (GET /exam/locked-browser, `exam.result.read`, unit) returns the settings file, covers FR-014.
`startStudentExam` gains `proof` and the error `exam-browser`. The flag `exam.locked_browser` is off by default. It stays
off until somebody opened the file in the real browser on Windows and macOS: here only its form and its key are tested.

## Data

| Table             | Change or content                                                                                       |
| ----------------- | ------------------------------------------------------------------------------------------------------- |
| `exam.sitting`    | Gains `guard`                                                                                           |
| `exam.seat`       | Gains `device`, `seen_at`, `held_at`                                                                    |
| `exam.seat_event` | Kind, time and length of an event. No text. The family role reads nothing                               |
| `exam.file`       | A picture or sound: its kind and bytes. Never changed. The family role reads it only through a function |

Files are small and few, so they live in the database: one backup, one rule for who reads them, no second provider. When
the table passes 5 GB, moving the bytes to object storage changes only the adapter. The size is a choice of this spec.

## Threat model

| Risk                                                   | Control                                                                                        |
| ------------------------------------------------------ | ---------------------------------------------------------------------------------------------- |
| The code is sent to somebody outside the room          | It changes every five minutes                                                                  |
| Somebody else works in the same account                | One device; a second one locks the exam                                                        |
| A student searches for answers in another tab or app   | Cover, events, and a lock by the database at the third departure                               |
| A student changes the page so that it reports nothing  | The teacher sees who is not connected; a page that lies stays possible, so rooms need a person |
| A program fills in an answer                           | Noted as text that came in at once; typing it over stays possible                              |
| Questions leave the room as a screenshot               | The hidden mark names the screen; shuffled questions; not prevented                            |
| Questions are photographed with a second phone         | Not prevented, and the mark is rarely readable in a photo                                      |
| Questions are read from the network or the storage     | Sealed for one page; drafts encrypted                                                          |
| A copied session or script answers for a student       | A signature with a key that cannot leave the browser                                           |
| A program on the student's own computer reads the page | Not prevented: what a person can read, their computer can read. Safe Exam Browser helps        |
| A student releases themself                            | A policy lets only a teacher clear the lock, tested as the family role                         |
| The proof of the locked browser is worked out by hand  | Possible for whoever has the file; it raises the bar, and the teacher stays in the room        |
| An event is taken as proof                             | Words, no verdict, no effect on the mark                                                       |
| Watching children goes too far                         | Only during the exam, only kinds and times, told before the start, seen by who may mark        |

## Acceptance Criteria

- AC-001 (FR-005): a code works for five to ten minutes in a guarded exam, and all day in another one.
- AC-002 (FR-006, FR-009, FR-011): the third departure locks; answers and starts are refused until a release; a second
  device locks and the first is out; the family role cannot clear the lock or read events.
- AC-003 (FR-008): a report sent twice counts once and only adds the length.
- AC-004 (FR-002): marks, crossed out options and flags survive a reload and are gone after handing in or signing out.
- AC-005 (FR-013): two equal sheets are found in a class of 24; 60 made-up classes without copying give at most two
  false pairs; a mistake of the whole class names nobody.
- AC-006 (UX-001 to UX-004): on the live stack a guarded exam is given, started, left three times, released and handed
  in, at 360 and 1280 px.

- AC-007 (FR-016, FR-017): a changed answer, a signature for another question and another device are refused; the answer
  to a start holds no readable question; a draft in the storage holds none and does not open for another student.
- AC-008 (FR-018): from made-up screens in light and dark, at 1366, 1536 and 360 px wide, as PNG, as JPEG of quality 70 and
  75, made smaller and cut, the search names the right student of 40 for every light screen and for a dark one that no
  chat compressed, and never a wrong one.
- AC-009 (FR-020 to FR-022): a picture goes from the bank into a sealed exam; before the start, after handing in, on another
  device and for a classmate it does not exist.
- AC-010 (FR-023, FR-024): on the live stack an Arabic question reads from the right, a formula is drawn as one, and a
  picture opens larger, at 360 and 1280 px. Pasted questions keep their marks, and an exam numbered ١ and lettered أ is
  read like one numbered 1 and lettered A.

## Open Questions

- For Fariz with a lawyer: may a school note these events about children under the consent text of 0038, and for how long
  are they kept? Built as: like the marks, until a rule exists.
- For Fariz: camera proctoring needs children's biometric data, a provider and a person who checks each case. Built as:
  not at all, and advised against for schools.
- For Fariz: open the settings file in Safe Exam Browser on a real computer before the flag goes on. Built as: off.
- For Fariz: is an Android app that locks the phone worth building? It is the only real lock for most students here.

## Changes

- 2026-12-25: written and adopted for build after Fariz asked for a better exam room and current protection.
- 2026-12-25, later: Fariz asked for an invisible mark instead of the name, for encryption, and for questions in other
  scripts with pictures. FR-016 to FR-024 were added. Measured for AC-008: 24 of 24 marked screens named right, none of 6
  without a mark, with a pattern of 2 steps out of 255.
- 2026-12-25, evening: the mark went from 2 steps to 1, because squares could be made out on an empty page. Measured
  again: 22 of 24 marked screens named right and 2 not recognised (dark, JPEG of quality 70), none named wrong, none of
  6 without a mark named. The room, its door and the teacher's page were drawn again (UX-006, UX-007).

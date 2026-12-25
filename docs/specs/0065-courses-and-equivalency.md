# 0065. Courses and equivalency programmes: rolling intake, sessions and certificates

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 2
Release: v1.0.0
Epics: EP-66, EP-67
Modules: course, access, org, roster, people, audit, apps/frontend/web
Depends on: 0005 (permissions), 0009 (audit), 0036 (guardian accounts), 0038 (student accounts), 0050 (school copy)
Updated: 2026-12-26

## Objective

A course provider (LKP, bimbel) or a learning centre (PKBM) takes learners all year. The office opens a group for a
programme, adds a learner on any day and plans sessions with a tutor. The tutor records who came and what they scored. The
learner sees how far they are, and the office gives a certificate to those who finished.

## Evidence and assumptions

- [Permendikdasmen 24/2025](https://www.peraturan.go.id/files/Permendikdasmen-no-24-tahun-2025.pdf) on course providers:
  - article 21: programmes are skills, tutoring or life skills; article 20: face to face, remote, or both;
  - article 15: the provider sets its own rules for intake;
  - articles 33 and 34: learners are assessed on mastery, and may sit a competency test;
  - article 43: an accredited provider may issue a "sertifikat kompetensi kursus" for a skills programme to a learner who
    passed the provider's competency test;
  - article 44: it names the learner, states that they passed, and lists every material tested with its final score.
- [Permendikdasmen 13/2025](https://peraturan.go.id/files/permendikdasmen-no-13-tahun-2025.pdf), annex II, tables 27 to 29:
  the load of Paket A, B and C counts in credits (SKK). An hour face to face weighs as much as 2 hours of tutorial or 3
  hours of independent study, and lasts 35, 40 and 45 minutes for Paket A, B and C. With local content a learner takes 64
  credits in classes 1 and 2, 78 in 3 and 4, 78 in 5 and 6, 115 in 7 to 9, 46 in class 10 and 86 in 11 and 12.
  [Permendiknas 14/2007](https://peraturan.bpk.go.id/Download/210403/Permendiknas%20Nomor%2014%20Tahun%202007.pdf) already
  had the same weights.
- The text says "1 SKK = 1 hour", but 132 hours cannot be the three years of Paket C. The same annex counts a school year of
  36 weeks, and 115 credits over three years are about the weekly hours of an SMP. The curriculum of a learning centre says
  it outright: 2 credits are 72 lesson hours a year
  ([PKBM Anggrek Pasuruan 2023/2024, tables 3.1 to 3.4](https://docs.google.com/document/d/1g0Z4_K5YGdOcx2p-clBbcMACnnLGj8U7)).
  So one credit is an hour a week for a year, 36 hours.
- [Permendikbudristek 31/2023](https://peraturan.go.id/files/permendikbudristek-no-31-tahun-2023.pdf), articles 11 and 14:
  a learner of Paket A, B or C can sit the equivalency test, and the ministry issues its result.
- Assumption: every learning centre counts 36 hours to a credit. It rests on one curriculum and the arithmetic above. If
  wrong: it is one constant in `course`, and the screen shows the hours beside the credits.
- Assumption: a learner is a student record in `people`, whatever their age. If wrong: `people` gets another kind of person.

## Non-Goals

- Fees per programme. Finance owns charges; this spec adds no price.
- A test by a certification body (LSK), and sending learners to the ministry's course system.
- The equivalency test, the diploma and report cards of Paket A, B and C. Report cards stay in grading.
- Online lessons, course material and a public sign-up page.

## Requirements

### Programmes

- FR-001: When the office saves a programme, course shall keep its name, its kind (skill, tutoring, life skill, Paket A, B or
  C), 1 to 30 materials, the lowest passing score and the lowest share of sessions a learner attends. Paket A, B and C may
  also have a load in credits, as the school's curriculum has it. A programme can be archived, and then opens no new group.
- FR-002: When the principal records the accreditation of the provider, course shall keep its number and last day.

- FR-015: When the foundation adds a school, org shall offer two more levels: `pkbm` with grades 1 to 12, and `lkp` without
  grades. An `lkp` still keeps classes, so attendance and guardians work as elsewhere. Neither level can be chosen at
  self-service sign-up until it has a price.

### Groups and learners

- FR-003: When the office opens a group, course shall keep its programme, name, first day, an optional last day and an
  optional number of places.
- FR-004: When the office adds a learner, course shall take the day they join, on any day while the group is open and has
  a place.
- FR-005: When a learner leaves, course shall keep the first day they are no longer in the group and the reason. Their
  record stays.

### Sessions

- FR-006: When the office plans a session, course shall keep its day, time, length, way of learning (face to face, tutorial
  or independent), tutor, topic and place, and may repeat it every week for up to 26 weeks.
- FR-007: If a tutor already has a session at that time, course shall refuse the plan and name the day.
- FR-008: When a tutor opens their sessions, course shall show today's and the coming ones, and those that lack attendance.
- FR-009: When the tutor of a session or the office records attendance, course shall keep present, excused or absent for every
  learner who was in the group on that day. A session that has not begun takes no attendance.

### Progress and certificates

- FR-010: When a tutor of the group or the office records scores, course shall keep one final score from 0 to 100 per
  material and learner.
- FR-011: Course shall show for each learner the sessions attended out of those held since they joined, the scores, and for
  Paket A, B and C the lesson hours attended, the credits they make and the load of the programme.
- FR-012: When a learner has attended enough and passed every material, course shall let the office issue a certificate with
  a number. It keeps the text as it was on that day.
- FR-013: When the principal cancels a certificate, course shall keep it with the reason, and the office can issue another.

### Learner and guardian

- FR-014: When a guardian opens a child, or a learner their own account, course shall show the groups, the coming sessions,
  attendance, scores and certificates.

## Business Rules

- BR-001: Only sessions held on or after the day a learner joined, and before they left, count for that learner.
- BR-002: A certificate is called "Sertifikat kompetensi kursus" only for a skills programme and while the accreditation is
  valid. Any other is called "Surat keterangan selesai kursus".
- BR-003: Paket A, B and C get no certificate here, because the ministry issues the result of the equivalency test.
- BR-004: A learner is in one group of a programme at a time.
- BR-005: A change to a programme does not change a certificate that was issued.
- BR-006: A tutor reads and writes only the groups in which they have a session. The principal reads all and writes none but
  the accreditation and the cancellation.

## Quality Requirements

- NFR-001: Two learners who take the last place at once leave one learner in it.

## User Experience

- UX-001: The menu group `Kursus` holds `Kelompok Belajar`, `Program` and `Sesi`. A tutor sees their own sessions there, the office all.
- UX-002: A tutor records attendance on a phone: everybody present is one tap, and exceptions are one tap each.
- UX-003: The certificate prints on one A4 page in landscape.
- UX-004: For Paket A, B and C the page says that the learner registers for the equivalency test at the school.

## Contract

| Operation                | Method and path                        | Permission                    | Scope |
| ------------------------ | -------------------------------------- | ----------------------------- | ----- |
| `listProgrammes`         | GET /course/programmes                 | `course.cohort.read`          | unit  |
| `createProgramme`        | POST /course/programmes                | `course.programme.update`     | unit  |
| `updateProgramme`        | PUT /course/programmes/{id}            | `course.programme.update`     | unit  |
| `setAccreditation`       | PUT /course/accreditation              | `course.accreditation.update` | unit  |
| `listCohorts`            | GET /course/cohorts                    | `course.cohort.read`          | unit  |
| `createCohort`           | POST /course/cohorts                   | `course.cohort.update`        | unit  |
| `updateCohort`           | PUT /course/cohorts/{id}               | `course.cohort.update`        | unit  |
| `getCohort`              | GET /course/cohorts/{id}               | `course.cohort.read`          | unit  |
| `addLearner`             | POST /course/cohorts/{id}/learners     | `course.cohort.update`        | unit  |
| `endLearner`             | POST /course/learners/{id}/end         | `course.cohort.update`        | unit  |
| `planSessions`           | POST /course/cohorts/{id}/sessions     | `course.cohort.update`        | unit  |
| `cancelCourseSession`    | POST /course/sessions/{id}/cancel      | `course.cohort.update`        | unit  |
| `listCourseSessions`     | GET /course/sessions                   | `course.cohort.read`          | unit  |
| `getCourseSession`       | GET /course/sessions/{id}              | `course.cohort.read`          | unit  |
| `recordCourseAttendance` | PUT /course/sessions/{id}/attendance   | `course.attendance.update`    | unit  |
| `setLearnerScores`       | PUT /course/learners/{id}/scores       | `course.score.update`         | unit  |
| `issueCertificate`       | POST /course/learners/{id}/certificate | `course.certificate.create`   | unit  |
| `cancelCertificate`      | POST /course/certificates/{id}/cancel  | `course.certificate.cancel`   | unit  |
| `listChildCourses`       | GET /course/family/courses             | `course.progress.read`        | child |

All are behind the flag `course.programmes`, which is off. The learner's side also needs `access.family_portal`.

| Code                    | Status | Title (shown to users)                                 | When                              |
| ----------------------- | ------ | ------------------------------------------------------ | --------------------------------- |
| `course-off`            | 403    | Layanan kursus belum dibuka untuk sekolah ini          | The flag is off                   |
| `course-name-taken`     | 409    | Nama ini sudah dipakai                                 | A programme or group of that name |
| `cohort-full`           | 409    | Kelompok ini sudah penuh                               | FR-004                            |
| `cohort-closed`         | 409    | Kelompok ini tidak menerima peserta pada tanggal itu   | FR-004                            |
| `already-learning`      | 409    | Peserta ini sudah ada di kelompok program ini          | BR-004                            |
| `learner-left`          | 409    | Peserta ini sudah keluar                               | FR-005                            |
| `tutor-busy`            | 409    | Tutor sudah punya sesi lain pada {date}                | FR-007                            |
| `session-not-begun`     | 409    | Sesi ini belum mulai                                   | FR-009                            |
| `learners-changed`      | 409    | Daftar peserta hari itu sudah berubah. Muat ulang      | FR-009                            |
| `session-cancelled`     | 409    | Sesi ini sudah dibatalkan                              | FR-009                            |
| `learner-not-ready`     | 409    | Kehadiran atau nilai peserta belum memenuhi syarat     | FR-012                            |
| `no-certificate`        | 409    | Program Paket memakai uji kesetaraan, bukan sertifikat | BR-003                            |
| `certificate-issued`    | 409    | Sertifikat peserta ini sudah terbit                    | FR-012                            |
| `certificate-cancelled` | 409    | Sertifikat ini sudah dibatalkan                        | FR-013                            |

## Data

`course.accreditation`, `programme` (with its materials), `cohort`, `learner`, `session`, `attendance`, `score` and
`certificate`. All have forced row security. Guardians and learners read through functions that act on the child of the
request only. The school copy holds programmes, groups, learners, sessions, attendance, scores and certificates.

## Acceptance criteria

- AC-001 (FR-004, BR-004, NFR-001): learners join on different days; two who take the last place at once leave one; a second
  group of the programme and a day outside the group are refused.
- AC-002 (FR-006, FR-007): a session repeated for 4 weeks makes 4; one overlap refuses all, and touching times do not clash.
- AC-003 (FR-009): attendance names exactly the learners of that day; a session that has not begun or was cancelled refuses.
- AC-004 (FR-011, BR-001): somebody who joined late is measured on the sessions since. Property test over days and sessions.
- AC-005 (FR-012, BR-002, BR-003, BR-005): one point under the pass or one session short gives no certificate; the title
  follows kind and accreditation; Paket gets none; a changed programme leaves the certificate as it was.
- AC-006 (FR-013): two requests at once issue one certificate; after a cancellation a new number is given.
- AC-007 (BR-006): a tutor reads and writes their own groups only; the treasurer, the board and another unit get nothing.
- AC-008 (FR-014): guardian and learner read their own courses only; as `cendekia_family` the database returns no other
  learner.
- AC-009: office, tutor, principal, guardian and learner finish the journey on the live stack at 360 and 1280 px, for a
  course and for Paket B.

## Open Questions

1. Which fee rule applies to a learner who joins halfway: the full price, a share, or per session?
2. Do other learning centres also count 36 hours to a credit, and do they want credits per subject? A session has a topic
   and no material today.
3. Does the ministry give a fixed layout for the competency certificate? Article 43 leaves the procedure to the Minister.
4. Is `pkbm` still sold as a product of its own? Everything it needs is in `course` now.

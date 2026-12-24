# 0024 Admissions (SPMB)

Status: Adopted for build under Fariz's delegation, 2026-12-24; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.4.0
Epics: EP-30
Modules: admission, people, roster, access, audit
Depends on: 0003, 0004, 0005, 0006, 0007, 0009, 0010
Updated: 24 December 2026

## Objective

A school runs its intake at the front office without a spreadsheet: it opens a wave with a number of seats, registers
each family that comes in, checks the original documents, lets the principal decide once for the whole wave, and turns
the families who re-register into students without typing anything twice. Success: an operator takes one child from
the first visit to the class list, and at any moment the principal sees how many seats are left.

## Evidence and assumptions

- EP-30 covers portal, waves, tracks, documents, selection, announcement and conversion. The intake runs from about
  January to July, ahead of the school year ([Roadmap](../ROADMAP.md)).
- The first customers are private schools and madrasahs under a foundation. They set their own waves, seats and order
  of admission; many admit in order of registration until the seats are gone.
- Permendikdasmen 3/2025 governs SPMB in public schools and in private schools that take part in a local
  arrangement. It fixes routes, forbids reading, writing and arithmetic tests for the first grade of SD, and keeps
  public registration free ([regulation](https://bpmpbabel.kemendikdasmen.go.id/PPID/wp-content/uploads/2025/07/Permendikdasmen-Nomor-3-Tahun-2025-JDIH-2.pdf)).
  Kemenag issues its own PMB guidance for madrasahs each year.
- UU 27/2022 treats a child's data as specific personal data that needs a guardian's consent.
- Assumption: at the office the operator sees the original papers and hands them back. Cendekia needs no copies.

## Non-Goals

- In this part: the public portal, uploads, contact codes and notices to families. They follow as part two, below.
- Routes under Permendikdasmen 3/2025 (domisili, afirmasi, prestasi, mutasi). A unit bound to them does not use this
  module until its cycle's rules are entered as versioned data.
- Registration and entry fees. 0019 owns them once Fariz has decided the authority behind a fee. No step here asks
  about payment.
- Online tests, automatic Dapodik or EMIS lookups, admission across units, and a public list of names.

## Requirements

- FR-001: When an operator prepares a wave, admission shall save it as a draft with a name, school year, grade level,
  first and last day, seats, order of admission (`registered`, `age` or `score`) and the documents to show. If the
  year has ended, the days are reversed, or the order is `score` for the unit's first grade level, then it shall
  refuse the wave.
- FR-002: When a principal who did not prepare it opens the wave, admission shall accept applications from its first
  to its last day. The seats, the order and the documents shall not change after that.
- FR-003: When an operator registers a child in an open wave, admission shall give the next registration number and
  save the child's name, sex, birth date and optional birth place, NISN and previous school, and the guardian's name,
  relationship and phone. It shall refuse the application without the guardian's consent, outside the wave's days, or
  when the same name and birth date already has a live application in the unit for that year.
- FR-004: When an operator checks an application, admission shall record which originals they saw and, where the wave
  ranks by score, a score from 0 to 100. The application is ready once every required document was seen and the score
  is present. Until the decision an operator may correct or withdraw it.
- FR-005: When an operator proposes the decision of a wave, admission shall order the ready applications by the wave's
  order and mark the first ones for the seats and the rest as reserve. If an equal rank falls across the last seat,
  then it shall refuse the proposal and name the numbers that are equal, so that the operator places them by hand
  with a reason. A wave may be decided more than once: a later decision covers who came since, and a reserve who
  already waits goes first for every free seat. A wave ordered by age or score is decided only after its last day or
  once it is closed.
- FR-006: When a principal who did not propose it approves the decision, admission shall offer the seats with a last
  day to re-register and fix the reserve order. If an application changed since the proposal, then it shall refuse.
- FR-007: When the principal turns down an application with a reason, admission shall leave it out of the decision.
- FR-008: When an operator records that the family re-registered on or before the last day, admission shall hold the
  seat as accepted. When the family withdraws, or the last day passes, admission shall free the seat.
- FR-009: When a seat is free and a reserve waits, the operator may offer it, and admission shall give it to the next
  reserve in the approved order.
- FR-010: When an operator makes accepted applications into students, admission shall in one transaction create the
  student and the guardian link through people, with its rules on quota, duplicates and NIS, and keep the student ID
  on the application. An application people refuses stays accepted, with the reason; one that resembles a student the
  school already has is refused until the operator confirms it is another child. A child from another school enters as
  new in the unit's first grade level and as a transfer in any other. The guardian's authority starts
  unverified (0007/FR-072), and the class follows in the class list.
- FR-011: When anyone with access opens a wave, admission shall show seats, applications, ready, offered, accepted,
  reserve and enrolled counts.
- FR-012: When any of these writes succeeds, admission shall audit it in the same transaction without names.
- FR-013: When an application ended without enrolment and the wave closed more than the retention period ago,
  admission shall erase the child's and guardian's details and keep the number, dates and outcome.

## Business Rules

- BR-001: Offered, accepted and enrolled applications together never exceed the seats of the wave.
- BR-002: One person never both proposes and approves the same decision, or prepares and opens the same wave.
- BR-003: `registered` ranks by registration number, `age` by the oldest birth date, `score` by the highest score.
  Payment, kinship and internal IDs never rank anyone.
- BR-004: The consent covers admission only.
- BR-005: The guardian's phone is stored encrypted.

## Quality Requirements

- NFR-001: A wave of 1,000 applications is proposed within 5 seconds.
- NFR-002: Two operators offering the last seat at once offer it once.

### User Experience

- UX-001: The office registers a child in one form of at most ten fields, and the next family starts with one tap.
- UX-002: The wave page answers "how many seats are left, who is next, and what waits for whom" without scrolling at
  1280 px, and works at 360 px, by keyboard and screen reader.
- UX-003: Words: Gelombang, Pendaftar, Cadangan, Daftar ulang, Jadikan murid.

## Contract

Base `/api/v1/admission`. Creating takes `Idempotency-Key`; the other writes take `If-Match`.

### Operations (`admission`)

| Operation             | Method and path                               | Permission                      |
| --------------------- | --------------------------------------------- | ------------------------------- |
| `listIntakes`         | `GET /intakes`                                | `admission.intake.read`         |
| `createIntake`        | `POST /intakes`                               | `admission.intake.create`       |
| `getIntake`           | `GET /intakes/{intakeId}`                     | `admission.intake.read`         |
| `updateIntake`        | `PATCH /intakes/{intakeId}`                   | `admission.intake.update`       |
| `openIntake`          | `POST /intakes/{intakeId}/open`               | `admission.intake.publish`      |
| `closeIntake`         | `POST /intakes/{intakeId}/close`              | `admission.intake.publish`      |
| `listApplications`    | `GET /intakes/{intakeId}/applications`        | `admission.application.read`    |
| `createApplication`   | `POST /intakes/{intakeId}/applications`       | `admission.application.review`  |
| `getApplication`      | `GET /applications/{applicationId}`           | `admission.application.read`    |
| `updateApplication`   | `PATCH /applications/{applicationId}`         | `admission.application.review`  |
| `acceptApplication`   | `POST /applications/{applicationId}/accept`   | `admission.application.review`  |
| `withdrawApplication` | `POST /applications/{applicationId}/withdraw` | `admission.application.review`  |
| `declineApplication`  | `POST /applications/{applicationId}/decline`  | `admission.ranking.publish`     |
| `proposeSelection`    | `POST /intakes/{intakeId}/selection`          | `admission.ranking.preview`     |
| `getSelection`        | `GET /intakes/{intakeId}/selection`           | `admission.ranking.read`        |
| `approveSelection`    | `POST /intakes/{intakeId}/selection/approve`  | `admission.ranking.publish`     |
| `rejectSelection`     | `POST /intakes/{intakeId}/selection/reject`   | `admission.ranking.publish`     |
| `offerNextReserve`    | `POST /intakes/{intakeId}/offers`             | `admission.application.review`  |
| `enrolApplications`   | `POST /intakes/{intakeId}/enrolments`         | `admission.application.convert` |

Every operation sits behind the flag `admission.office`, off by default. The other permissions of 0005 for this spec
belong to part two and are granted to nobody.

### Errors

| Code                        | Status | Title                                            | When                  |
| --------------------------- | ------ | ------------------------------------------------ | --------------------- |
| `intake-state`              | 409    | Status gelombang sudah berubah                   | FR-002, FR-003        |
| `intake-closed-day`         | 409    | Gelombang ini tidak menerima pendaftar hari ini  | FR-003                |
| `intake-year-ended`         | 422    | Tahun ajaran ini sudah berakhir                  | FR-001                |
| `intake-score-forbidden`    | 422    | Kelas pertama tidak boleh diseleksi dengan nilai | FR-001                |
| `application-duplicate`     | 409    | Anak ini sudah terdaftar untuk tahun ajaran ini  | FR-003                |
| `application-state`         | 409    | Status pendaftar sudah berubah                   | FR-004, FR-008        |
| `offer-expired`             | 409    | Batas daftar ulang sudah lewat                   | FR-008                |
| `selection-empty`           | 422    | Belum ada pendaftar yang siap diputuskan         | FR-005                |
| `selection-early`           | 409    | Tunggu sampai pendaftaran ditutup                | FR-005                |
| `selection-waiting`         | 409    | Masih ada usulan yang menunggu keputusan         | FR-005                |
| `selection-tie`             | 409    | Ada urutan yang sama di batas kursi              | FR-005                |
| `selection-stale`           | 409    | Data pendaftar berubah. Susun ulang urutannya.   | FR-006                |
| `no-free-seat`              | 409    | Belum ada kursi kosong                           | FR-009, BR-001        |
| `no-reserve`                | 409    | Tidak ada cadangan yang menunggu                 | FR-009                |
| `admission-off`             | 403    | Penerimaan murid belum dibuka untuk sekolah ini  | flag off              |
| `admission-no-staff-record` | 409    | Akun Anda belum terhubung ke data pegawai        | FR-002, FR-006        |
| `admission-unavailable`     | 503    | Data penerimaan belum bisa diperiksa             | another module failed |

`same-person-refused` is that of 0005.

### Module contracts

People gains `Admissions`. `SealText` and `OpenText` encrypt one short text under its key, bound to a purpose, so that
no second module holds encryption keys. `Admit` creates one student with the guardian in the caller's transaction,
through the same path as `createStudent`, so the quota, the NIS series, the audit entry and the event apply. It answers
a refusal per child (`invalid`, `possible-duplicate`, `student-quota-exceeded`, `nis-taken`, `guardian`), so one child
never holds back the rest. Roster gains `IntakeYears`: a school year with its status and days, and a grade level with
its name and whether it is the first.

## Data

| Table               | Holds                                                                                                     |
| ------------------- | --------------------------------------------------------------------------------------------------------- |
| `intake`            | Name, year, grade level, days, seats, order, documents, status `draft`, `open` or `closed`, maker, opener |
| `application`       | Number, status, child, guardian, consent, documents seen, score, reserve place, offer day, student ID     |
| `selection`         | One proposal: status `waiting`, `approved` or `rejected`, maker, checker, last day to re-register, reason |
| `selection_row`     | The place and result of one application in a proposal, with its version then. Append-only                 |
| `application_event` | Status changes with time, staff member and reason. Append-only                                            |

All carry `unit_id`, `FORCE ROW LEVEL SECURITY` and the tenancy policy.

## Behaviour

```mermaid
stateDiagram-v2
    [*] --> registered
    registered --> offered: decision approved, seat
    registered --> reserve: decision approved, no seat
    registered --> declined: principal, with a reason
    reserve --> offered: seat freed
    offered --> accepted: family re-registers
    offered --> expired: last day passed
    accepted --> enrolled: made a student
    registered --> withdrawn
    reserve --> withdrawn
    offered --> withdrawn
    accepted --> withdrawn
```

`expired` is read from the last day, so no worker has to run for a seat to be free. Writes on a wave lock its row
first, then its applications by number.

## Threat model

| Risk                                        | Control                                                           |
| ------------------------------------------- | ----------------------------------------------------------------- |
| Staff move a child up the list              | BR-002, BR-003, append-only proposal rows, a reason for every tie |
| A seat is promised twice                    | Lock on the wave, BR-001                                          |
| Children's data of refused families lingers | FR-013                                                            |
| Reading another unit's applicants           | Row-level security, audited reads of one application              |
| Phone numbers leak through logs or a dump   | BR-005, no names or numbers in logs, events or audit entries      |

## Acceptance Criteria

- AC-001 (FR-001, FR-002, BR-002): a wave for a past year, with reversed days, or ranking the first grade by score is
  refused; its maker cannot open it; a principal can; the seats then stay fixed.
- AC-002 (FR-003): a child gets the next number; no consent, a closed day and a second application are refused.
- AC-003 (FR-004): an application is ready only with every required document and, when ranked by score, a score.
- AC-004 (FR-005, BR-003): each order ranks as described; an equal rank across the last seat is refused until placed; a second decision never passes a waiting reserve.
- AC-005 (FR-006): the proposer cannot approve; a changed application makes the proposal stale; approval offers
  exactly the seats and keeps the reserve order.
- AC-006 (FR-008, FR-009, NFR-002): a withdrawal and a passed day free a seat; the next reserve gets it; two
  operators at once offer it once.
- AC-007 (FR-010): enrolling creates the student, the primary guardian link and the audit entries in one transaction;
  a refused row stays accepted with the reason; repeating the request creates nothing.
- AC-008 (FR-011, FR-012): counts match the applications; the audit entries hold no names; another unit sees nothing.
- AC-009 (FR-013): after the retention period the details of a child who was not enrolled are gone and the counts stay.
- AC-010 (UX-001, UX-002): the whole path works on the real API at 360 and 1280 px.

## Part two: families register themselves

A public page per unit with the open waves, contact confirmation by code, a form a family can come back to, uploads
to private storage, and the outcome in private. It needs a decision on the message provider, Turnstile, and a privacy
assessment (EP-18), so it is specified when those exist. The earlier draft of this spec (5 December 2026, in the git
history) holds the detailed threat analysis to start from.

## Open Questions

- For Fariz: how long may a school keep the details of a child it did not admit? Built as 180 days after the wave
  closed, as a constant, with the erasing job written and not scheduled.
- For Fariz: may a public school, or a private school in a local SPMB arrangement, use this part? Built as: no, and
  the console does not check it.
- For Fariz: who signs the notice a guardian agrees to at the office (0009)?

## Changes

- 24 December 2026: rewritten around the front office. The first draft put the public portal, uploads and the
  statutory routes first; none of them can go live without decisions and providers outside this repository, while a
  private school can already run its intake at the desk. (1) The office part stands alone. (2) Originals are seen, not
  copied. (3) One wave holds its own seats and order; there are no routes. (4) A decision covers the whole wave and
  two people. (5) Enrolling reuses the import path of people instead of a second one. (6) Fees left the spec until 0019 is
  decided.
- 5 December 2026: first draft from EP-30.

# 0060. Preschool: pickup, daily notes and development observation

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.6.0
Epics: EP-42
Modules: preschool, access, people, roster, audit, apps/frontend/web
Depends on: 0005 (permissions), 0007 (people, guardians), 0009 (audit), 0033 (report cards), 0036 (guardian accounts), 0050 (school copy)
Updated: 2026-12-26

## Objective

A kindergarten (TK, RA or KB) knows at any moment which children are at school, and hands a child only to somebody their
guardian or the school named beforehand. The guardian reads in the portal who picked the child up and how the day went.
The teacher collects short observations during the semester and writes the narrative report from them.

## Evidence and assumptions

- [Permendikdasmen 10/2025](https://peraturan.go.id/files/permendikdasmen-no-10-tahun-2025.pdf), article 5 describes what
  a child reaches at the end of preschool in six aspects: religion and good character, Pancasila values, physical and
  motor, cognitive, language, and social and emotional. Article 3 keeps this standard out of any decision about passing.
  An observation therefore names aspects and holds words, and Cendekia offers no score, level or ranking.
- The ministry's guide on preschool reports calls the report a teacher's review of how the child learns, based on
  observation and daily documents, at least once every six months, in a form the school chooses
  ([summary with the guide](https://www.paud.id/panduan-rapor-paud-kurikulum-merdeka/)). The guide itself could not be
  opened on the day of writing.
- The report card of 0033 already prints subjects with a narrative instead of a score, days away, height and weight, and
  the phase `Fondasi`. A preschool needs no second report engine.
- No national rule for pickup was found. Published school procedures agree on four points: a list of collectors made in
  advance, nobody else without word from the parent, no handing over while in doubt, and a record of every handover to
  somebody other than a parent ([example](https://www.paud.id/sop-penjemputan-selain-orang-tua/)).
- The ministry's guide on day care (TPA, 2016) asks for a contact book, and its example has the day, what the child did, a
  suggestion to the parents and their response. A full day there also has a health check on arrival, meals, a nap and
  toilet training ([annexes 1, 3 and 12](https://paudpedia.kemendikdasmen.go.id/uploads/anggun/images/Juknis_PAUD_2016/3._Juknis_TPA.pdf)).
  The daily note covers the first three columns, and a parent responds in the portal's messages. Naps, toilet and health
  checks belong to day care, which is not served (open question 3).
- Assumption: the homeroom teacher or the office stands at the gate. If wrong: a school with a duty teacher for all
  classes needs a wider permission (open question 1).

## Non-Goals

- Photos of collectors or children, pickup codes and cards, and a live location.
- Messages to the guardian's phone. The portal shows a pickup as soon as it is recorded.
- Day care with hours, feeding schedules, medicine and fees by the hour.
- Checklists with levels such as BB, MB, BSH and BSB.
- Writing the narrative for the teacher. That waits for EP-53.
- Replacing the daily register. Arrival at the gate does not mark a child present.

## Requirements

### Pickup

- FR-001: When staff open a class for a day, preschool shall show for each child whether they have not arrived, are at
  school or have left, with the times and who took them.
- FR-002: When staff open a child to hand over, preschool shall list who may collect that child today and nobody else:
  the guardians with verified authority in force, and the people with a permit that covers today. A guardian whose
  authority is not verified is shown apart, with the reason, and cannot be chosen.
- FR-003: When staff hand a child to somebody on that list, preschool shall check it again at that moment and record the
  time, the collector, their relationship to the child and the staff member. Anybody else is refused.
- FR-004: When the collector is not a guardian, preschool shall ask staff to confirm that they compared the person with
  an identity card, and refuse the handover without it.
- FR-005: When a guardian with portal access names a collector, preschool shall keep the name, the relationship, the
  first and the last day as a permit from that guardian.
- FR-006: When staff name a collector on a guardian's word, preschool shall require which verified guardian said so and
  whether they said it in person or by phone, and keep both with the permit.
- FR-007: When any verified guardian of the child or staff withdraws a permit, preschool shall refuse that collector from
  then on. A permit also stops when the guardian behind it loses their authority over the child.
- FR-008: When a record at the gate is wrong, staff shall void it on the same day with a reason. The record stays, and the
  child can be recorded again.
- FR-009: When a guardian opens a child, preschool shall show the arrivals and pickups of the last 14 days, and the
  permits in force or to come with who gave each: the caller, another guardian or the school. It does not name the other
  guardian.

### Daily notes

- FR-010: When a homeroom teacher writes the day of a class, preschool shall keep what the class did, and per child an
  optional note, how they ate and their mood. It stays a draft until the teacher sends it.
- FR-011: When the teacher sends the day, preschool shall show it to the guardians of the children in the class. Later
  changes show at once, with the time.
- FR-012: When a guardian opens a child, preschool shall show the days sent in the last 30 days, with the notes about
  that child only.

### Observation

- FR-013: When a homeroom teacher records an observation, preschool shall keep the day, one to six aspects and what the
  child did or said, in words.
- FR-014: When a teacher opens the observations of a class for a semester, preschool shall show how many each child has
  for each aspect, so that a child who was overlooked stands out.
- FR-015: When a teacher writes a narrative for the report card in a class of this unit, the grade book shall show the
  child's observations of that semester beside the text.
- FR-016: The writer of an observation shall be able to change or discard it. A discarded one is no longer shown.

### Audit

- FR-017: When staff read who may collect a child, a class day or observations, when a guardian reads the child's page,
  and on every write, preschool shall record it in the audit log without names or text.

## Business Rules

- BR-001: Deny by default. When authority, permit or source cannot be checked, the child is not handed over.
- BR-002: A child has at most one arrival and one pickup in force per day.
- BR-003: A permit starts between today and 90 days ahead, and covers at most 366 days. A child has at most 10 permits
  that have not ended.
- BR-004: Naming a collector takes one guardian; stopping one takes any of them. In a dispute the stricter word wins.
- BR-005: A homeroom teacher acts for their own class. The office and the principal act at the gate for every class. Only
  the homeroom teacher writes notes and observations; the principal reads them; the office reads neither.
- BR-006: A student account, the board and Cendekia support see nothing of this module.
- BR-007: A day can be written from 7 days back until today. A pickup and an arrival are recorded on the day itself.
- BR-008: An observation has no score, level or comparison with other children.

## Quality Requirements

- NFR-001: Two people who hand over the same child at once, or withdraw a permit during a handover, get one consistent
  outcome.

## User Experience

- UX-001: The page `Penjemputan` opens on today, with the children still at school first and their number in view. On a
  phone a row is at least 44 px high, and one press opens who may take the child.
- UX-002: When somebody unknown stands at the gate, the sheet says `Jangan serahkan` with two ways on: call the guardian
  and name the collector, or cancel.
- UX-003: The portal shows the last pickup first, then who may pick up. Naming somebody asks for a name, the
  relationship, and `Hari ini` or a period.
- UX-004: The page `Catatan harian` starts with the class text, then the children. Food and mood are one press each.
- UX-005: The page `Perkembangan` shows the children against the six aspects.

## Contract

| Operation                 | Method and path                                        | Permission                     | Scope |
| ------------------------- | ------------------------------------------------------ | ------------------------------ | ----- |
| `listPreschoolClasses`    | GET /preschool/classes                                 | `preschool.gate_record.read`   | unit  |
| `getClassGate`            | GET /preschool/class-groups/{id}/gate                  | `preschool.gate_record.read`   | unit  |
| `recordArrivals`          | POST /preschool/arrivals                               | `preschool.gate_record.create` | unit  |
| `recordPickup`            | POST /preschool/pickups                                | `preschool.gate_record.create` | unit  |
| `voidGateRecord`          | POST /preschool/gate-records/{id}/void                 | `preschool.gate_record.void`   | unit  |
| `listCollectors`          | GET /preschool/students/{id}/collectors                | `preschool.collector.read`     | unit  |
| `createCollectorPermit`   | POST /preschool/students/{id}/collector-permits        | `preschool.collector.create`   | unit  |
| `withdrawCollectorPermit` | POST /preschool/collector-permits/{id}/withdraw        | `preschool.collector.withdraw` | unit  |
| `getClassDiary`           | GET /preschool/class-groups/{id}/diary                 | `preschool.diary.read`         | unit  |
| `saveClassDiary`          | PUT /preschool/class-groups/{id}/diary                 | `preschool.diary.update`       | unit  |
| `getClassObservations`    | GET /preschool/class-groups/{id}/observations          | `preschool.observation.read`   | unit  |
| `listStudentObservations` | GET /preschool/students/{id}/observations              | `preschool.observation.read`   | unit  |
| `createObservation`       | POST /preschool/observations                           | `preschool.observation.update` | unit  |
| `updateObservation`       | PUT /preschool/observations/{id}                       | `preschool.observation.update` | unit  |
| `discardObservation`      | POST /preschool/observations/{id}/discard              | `preschool.observation.update` | unit  |
| `getChildPickup`          | GET /preschool/family/pickup                           | `preschool.collector.read`     | child |
| `createChildCollector`    | POST /preschool/family/collector-permits               | `preschool.collector.create`   | child |
| `withdrawChildCollector`  | POST /preschool/family/collector-permits/{id}/withdraw | `preschool.collector.withdraw` | child |
| `listChildDiary`          | GET /preschool/family/diary                            | `preschool.diary.read`         | child |

Everything is behind the flag `preschool.daily_care`, which is off, and the module `preschool`. The guardian's side also
needs `access.family_portal`.

| Code                    | Status | Title (shown to users)                             | When                                    |
| ----------------------- | ------ | -------------------------------------------------- | --------------------------------------- |
| `preschool-off`         | 403    | Layanan PAUD belum dibuka untuk sekolah ini        | The flag is off                         |
| `collector-not-allowed` | 409    | Orang ini tidak boleh menjemput                    | Not on the list at this moment (FR-003) |
| `identity-not-checked`  | 422    | Cocokkan dulu dengan kartu identitas               | FR-004                                  |
| `gate-already-recorded` | 409    | Sudah dicatat hari ini                             | BR-002                                  |
| `gate-record-closed`    | 409    | Catatan ini tidak bisa dibatalkan lagi             | FR-008                                  |
| `collector-limit`       | 409    | Sudah ada 10 penjemput. Hapus yang tidak dipakai   | BR-003                                  |
| `preschool-day-closed`  | 409    | Catatan hanya bisa diisi sampai 7 hari ke belakang | BR-007                                  |

## Data

`preschool.collector_permit`, `gate_record`, `class_day`, `child_note`, `observation`. All have forced row security on
the unit of the request; a scope that only reads, such as the board's, gets no row. `cendekia_family` reads and writes
`collector_permit` for the child of the request, and gets gate records and sent days through two functions that answer
for that child only. A permit keeps a name and a relationship, no phone number, address or photo. A pickup keeps its own
copy of both, so that a later change does not rewrite what happened.

## Acceptance criteria

- AC-001 (FR-002, FR-003, BR-001): a verified guardian collects; an unverified guardian, a guardian of another child, a
  permit of yesterday or tomorrow, a withdrawn permit and an unknown ID are refused, and nothing is recorded.
- AC-002 (FR-004, FR-006): a permit without the identity check is refused; staff cannot name a collector on the word of an
  unverified guardian.
- AC-003 (FR-007, BR-004): the other guardian withdraws a permit and the next handover is refused; a permit stops when
  the authority of the guardian behind it ends.
- AC-004 (NFR-001, BR-002): two handovers at once record one; a withdrawal during a handover ends in one of the two.
- AC-005 (FR-008): a voided pickup stays readable to staff, frees the child, and cannot be voided on a later day.
- AC-006 (BR-005, BR-006): another class's teacher, a subject teacher, the treasurer, the board, a student account, another
  family and another unit get nothing; as `cendekia_family` the database returns only the child of the request.
- AC-007 (FR-010, FR-011, FR-012): a draft is invisible to the guardian; a sent day shows the class text and the notes of
  their own child only.
- AC-008 (FR-013, FR-014, FR-016, BR-008): counts per aspect are right, a discarded observation leaves them, and only its
  writer may change one.
- AC-009 (FR-005, FR-009): a guardian names a collector, the teacher hands the child to them, and the guardian reads it.
- AC-010: teacher and guardian finish the day, from arrival to pickup and the note, and the teacher writes a narrative
  from an observation, on the live stack at 360 and 1280 px.

## Open Questions

1. Does the school have a duty teacher who hands over children of every class? Today that takes the office or the
   principal. A wider permission would show a teacher the families of children they do not teach.
2. How long are names of collectors kept after a permit ends? They are kept with the pickup records until a retention
   rule is set (0009).
3. Does a school with a full-day kindergarten or day care want naps, toilet and a health check in the daily note? They fit
   as one press per child. Medicine is another matter: it needs the parent's written word and is health data.

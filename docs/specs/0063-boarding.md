# 0063. Pesantren: dormitories, leave and the health post

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v1.0.0
Epics: EP-64
Modules: boarding, access, people, audit, apps/frontend/web
Depends on: 0005 (permissions), 0007 (people, guardians), 0009 (audit), 0036 (guardian accounts), 0050 (school copy)
Updated: 2026-12-25

## Objective

A pesantren knows at any moment who sleeps where, who is outside and who should have been back. A child leaves with
somebody their guardian named, and never on a doubt. The health post writes down what it did for a sick child, readable
by the health post and that child's guardian, and by nobody else in the school.

## Evidence and assumptions

- The ministry of health's guide to the health post of a pesantren
  ([Permenkes 1/2013](https://www.peraturan.go.id/files/bn163-2013lamp.pdf)) limits its cure work to first aid for light
  illness and referral to the nearest health facility. Treatment is done by health staff, who visit at least once a month.
  The post keeps a record book of its services. It names no data that a record must hold.
- The ministry of religious affairs has a technical guide on child-friendly care in pesantren (Kepdirjen Pendis 1262/2024)
  and a road map (KMA 91/2025). [Reports](https://nu.or.id/nasional/kemenag-luncurkan-pesantren-ramah-anak-ini-petunjuk-teknisnya-dvX3H)
  describe them; the documents themselves could not be opened on the day of writing.
- No national rule for leave was found. Published house rules and studies of pesantren agree on a permit approved by the
  caretaker, no pickup by somebody outside the family, a permit shown on leaving and on return, and one recurring problem:
  nobody notices that a pupil is late ([house rules](https://id.scribd.com/document/687040267/mpdf),
  [study](https://repository.unuja.ac.id/239/4/skripsi-17010087-bab4.pdf)).
- Health data is specific personal data (UU 27/2022, article 4). A data protection impact assessment comes before real use
  ([brief](briefs/v1.0.0.md)).
- Assumption: residents are pupils of the unit that owns the dormitory. If wrong: a pesantren whose MTs and MA pupils share
  a dormitory needs residents from several units (open question 1).
- Assumption: a caretaker (musyrif) and a keeper of the health post sign in with a teacher's role. If wrong: `access` gets
  roles of their own, and the permissions here stay the same.

## Non-Goals

- Prayer attendance, duty rosters, meals, laundry, visiting hours and pocket money.
- Diagnoses, prescriptions, a stock of medicine and an exchange with SATUSEHAT.
- A health post for pupils who do not live in a dormitory.
- Marking a child absent in the register. The homeroom teacher does that.
- Messages to the guardian's phone. The portal shows a change as soon as it is recorded.
- Reasons, notes and complaints in search, reports or the school copy's summary.

## Requirements

### Dormitories

- FR-001: When the office or the principal saves a dormitory, boarding shall keep its name, whether it is for boys or for
  girls, its caretaker, and its rooms with the number of beds.
- FR-002: When the office, the principal or the caretaker gives a pupil a bed, boarding shall end the bed they had and keep
  both with their days. It shall refuse a full room and a dormitory for the other gender.
- FR-003: If a room has residents, then boarding shall refuse to remove it, to give it fewer beds than residents, or to
  archive its dormitory.
- FR-004: When staff open the dormitories, boarding shall show for each room who sleeps there, who is outside and until
  when, who is late, and who rests or was referred. It shows no complaint or treatment.

### Leave

- FR-005: When a guardian or staff ask for leave for a resident, boarding shall keep the kind, the reason, the first day, the
  moment the pupil is due back and who goes along: a guardian, a person named with their relationship, or nobody.
- FR-006: When staff ask for leave, boarding shall require which verified guardian agreed and whether they said so in person
  or by phone.
- FR-007: When the caretaker or the principal approves or refuses a request, boarding shall keep who decided and a note. A
  refusal needs a note. The guardian reads it.
- FR-008: When staff record that a pupil goes, boarding shall check again that the leave is approved, has begun and is not
  over, and that the guardian who agreed still has verified authority. Otherwise it refuses.
- FR-009: When the pupil goes with a named person, boarding shall ask staff to confirm that they compared the person with an
  identity card, and refuse without it.
- FR-010: When a child must go to a health facility with staff, boarding shall let staff record it at once, without waiting
  for a guardian or an approval.
- FR-011: When staff record the return, boarding shall keep the time and whether it was after the moment agreed.
- FR-012: While a request or an approved leave has not begun, a guardian or staff shall be able to cancel it.

### Health post

- FR-013: When the principal names the keepers of the health post, boarding shall let only them read and write health records.
  The database shall refuse the tables to every transaction that did not pass this check.
- FR-014: When a keeper records a visit, boarding shall keep the time, the complaint, what was done, the medicine given and
  the outcome: back to activities, rest until a day, or referred to a named facility.
- FR-015: When a keeper opens a pupil, boarding shall show the visits and one note on allergies and conditions, before
  anything can be recorded.
- FR-016: When a record is wrong, its writer shall void it with a reason. It stays readable to keepers and leaves the portal.

### Family

- FR-017: When a guardian opens a child, boarding shall show the dormitory and room, the leaves of the last 90 days and the
  health visits of the last 90 days. A student account sees only the dormitory and room.

### Audit

- FR-018: When somebody reads residents, leaves or health records, and on every write, boarding shall record it in the audit
  log without names, reasons or health data.

## Business Rules

- BR-001: Deny by default. When authority or source cannot be checked, the child stays.
- BR-002: A pupil has at most one bed, at most one leave that is asked or approved, and at most one in use. A leave that
  waits never holds up a trip to a health facility. A leave nobody used before its end is over.
- BR-003: A leave begins between today and 60 days ahead and lasts at most 30 days.
- BR-004: A caretaker acts for their own dormitories. The office and the principal act for all. The office does not approve.
- BR-005: The principal names keepers and reads no health record. A keeper can lose the task at any moment.
- BR-006: The treasurer, the board, Cendekia support, a teacher without a dormitory, another family and another unit get
  nothing.
- BR-007: A health visit is recorded on the day itself or up to 7 days back.

## Quality Requirements

- NFR-001: Two people who give the last bed at once, or approve and cancel at once, get one consistent outcome.

## User Experience

- UX-001: `Izin Keluar` opens on who is late, then who is outside, then what waits for a decision.
- UX-002: The sheet of a leave says in one line who may take the child along. One press records leaving or returning.
- UX-003: The page `Pos Kesehatan` shows a pupil's allergies above the form, in words and not by colour alone.
- UX-004: `Reason` asks not to write an illness: the health post keeps that.
- UX-005: The menu group `Asrama` holds `Kamar`, `Izin Keluar`, `Pos Kesehatan` and, for the principal, `Petugas Kesehatan`.
  The office and the principal add residents from a class. A caretaker, who cannot list every class, moves a resident or
  frees the bed.

## Contract

| Operation               | Method and path                           | Permission                      | Scope |
| ----------------------- | ----------------------------------------- | ------------------------------- | ----- |
| `listDormitories`       | GET /boarding/dormitories                 | `boarding.dormitory.read`       | unit  |
| `createDormitory`       | POST /boarding/dormitories                | `boarding.dormitory.update`     | unit  |
| `updateDormitory`       | PUT /boarding/dormitories/{id}            | `boarding.dormitory.update`     | unit  |
| `setResidentRoom`       | PUT /boarding/students/{id}/room          | `boarding.resident.update`      | unit  |
| `listLeaves`            | GET /boarding/leaves                      | `boarding.leave.read`           | unit  |
| `getLeaveOptions`       | GET /boarding/students/{id}/leave-options | `boarding.leave.create`         | unit  |
| `createLeave`           | POST /boarding/leaves                     | `boarding.leave.create`         | unit  |
| `decideLeave`           | POST /boarding/leaves/{id}/decision       | `boarding.leave.approve`        | unit  |
| `recordLeaveDeparture`  | POST /boarding/leaves/{id}/departure      | `boarding.leave.update`         | unit  |
| `recordLeaveReturn`     | POST /boarding/leaves/{id}/return         | `boarding.leave.update`         | unit  |
| `cancelLeave`           | POST /boarding/leaves/{id}/cancel         | `boarding.leave.cancel`         | unit  |
| `listHealthKeepers`     | GET /boarding/health/keepers              | `boarding.health_keeper.read`   | unit  |
| `setHealthKeepers`      | PUT /boarding/health/keepers              | `boarding.health_keeper.update` | unit  |
| `listHealthVisits`      | GET /boarding/health/visits               | `boarding.health_record.read`   | unit  |
| `getStudentHealth`      | GET /boarding/health/students/{id}        | `boarding.health_record.read`   | unit  |
| `setStudentHealthNote`  | PUT /boarding/health/students/{id}/note   | `boarding.health_record.update` | unit  |
| `recordHealthVisit`     | POST /boarding/health/visits              | `boarding.health_record.update` | unit  |
| `voidHealthVisit`       | POST /boarding/health/visits/{id}/void    | `boarding.health_record.update` | unit  |
| `getChildBoarding`      | GET /boarding/family/stay                 | `boarding.dormitory.read`       | child |
| `listChildLeaves`       | GET /boarding/family/leaves               | `boarding.leave.read`           | child |
| `askChildLeave`         | POST /boarding/family/leaves              | `boarding.leave.create`         | child |
| `cancelChildLeave`      | POST /boarding/family/leaves/{id}/cancel  | `boarding.leave.cancel`         | child |
| `listChildHealthVisits` | GET /boarding/family/health-visits        | `boarding.health_record.read`   | child |

Dormitories and leave are behind the flag `boarding.residence`, the health post behind `boarding.health_post` as well. Both
are off. The guardian's side also needs `access.family_portal`.

| Code                    | Status | Title (shown to users)                                 | When                     |
| ----------------------- | ------ | ------------------------------------------------------ | ------------------------ |
| `boarding-off`          | 403    | Layanan asrama belum dibuka untuk sekolah ini          | A flag is off            |
| `room-full`             | 409    | Kamar ini sudah penuh                                  | FR-002                   |
| `room-other-gender`     | 409    | Asrama ini bukan untuk murid ini                       | FR-002                   |
| `room-occupied`         | 409    | Masih ada penghuni di kamar ini                        | FR-003                   |
| `dormitory-name-taken`  | 409    | Nama asrama ini sudah dipakai                          | FR-001                   |
| `not-resident`          | 409    | Murid ini belum punya kamar                            | FR-005, FR-014           |
| `leave-open`            | 409    | Murid ini masih punya izin yang berjalan               | BR-002                   |
| `leave-not-allowed`     | 409    | Murid belum boleh pergi dengan izin ini                | FR-008                   |
| `leave-moved-on`        | 409    | Izin ini sudah berubah. Muat ulang                     | Another state than asked |
| `guardian-not-verified` | 409    | Wali ini belum diverifikasi sekolah                    | FR-006, FR-008           |
| `identity-not-checked`  | 422    | Cocokkan dulu dengan kartu identitas                   | FR-009                   |
| `health-keepers-only`   | 403    | Hanya petugas pos kesehatan yang bisa membuka data ini | FR-013                   |
| `health-voided`         | 409    | Catatan ini sudah dibatalkan                           | FR-016                   |

`people` gains one read for this spec: `Genders`, the gender of students by ID.

## Data

`boarding.dormitory`, `room`, `resident` (one row per stay in a bed), `leave`, `health_keeper`, `health_note` and
`health_visit`. All have forced row security on the unit of the request; a scope that only reads, such as the board's, gets
no row. The two health tables have a second, restrictive policy that opens only in a transaction in which boarding found the
caller among the keepers. `cendekia_family` reads and writes `leave` for the child of the request, and gets the room and the
health visits through functions that answer for that child only.

## Acceptance criteria

- AC-001 (FR-002, BR-002, NFR-001): two pupils who get the last bed at once end with one resident; a full room and the other
  gender are refused; a move keeps the earlier stay.
- AC-002 (FR-003): a room with residents cannot be removed, shrunk below them or archived.
- AC-003 (FR-005, FR-006, BR-003): staff cannot ask on the word of an unverified guardian; a second open leave, a start in
  the past and a stay over 30 days are refused.
- AC-004 (FR-008, BR-001): a leave that is only asked, refused, cancelled, not begun or over does not let the child go, nor
  one whose guardian lost authority. Property test over every state and moment.
- AC-005 (FR-009, FR-010): a named person without the identity check is refused; a trip to a clinic with staff is recorded
  at once.
- AC-006 (FR-011, FR-004): a return after the moment agreed is late, and a pupil still outside after it is shown as late.
- AC-007 (FR-013, FR-014, BR-005): a principal, a caretaker, the office and a former keeper read no health record, and the
  database returns none without the check; the caretaker sees rest and referral only.
- AC-008 (FR-012, FR-017): a guardian asks, reads the decision and cancels, for their own child only; as `cendekia_family`
  the database returns no other child, and lets nobody approve.
- AC-009 (BR-004, BR-006): another caretaker, a teacher without a dormitory, the treasurer, the board, another family and
  another unit get nothing.
- AC-010: office, guardian, caretaker, keeper and principal finish the journey, from bed to leave, return and a health visit,
  on the live stack at 360 and 1280 px.

## Open Questions

1. Do pupils of several units (MTs, MA) of one foundation share a dormitory? Today each unit has its own.
2. Must the caretaker of a girls' dormitory be a woman? The product shows no warning.
3. How long are health records and leaves kept? They stay until a retention rule is set (0009). The impact assessment
   decides before `boarding.health_post` is switched on.
4. Should an approved leave excuse the pupil in the daily register?

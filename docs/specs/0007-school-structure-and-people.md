# 0007. School structure and people

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.1.0
Epics: EP-06
Modules: roster, people, apps/frontend/web
Depends on: 0003 (staff accounts), 0004 (units, foundation tree), 0005 (permissions, relations), 0006 (`core` entitlement guard)
Integrates with: 0008 (import functions), 0009 (audit, sensitive reads, consent), 0010 (`people.nis` series and `people.nis_auto_number` setting), 0013 (consumes the leaving events), 0015 (PIN lock notice)
Updated: 2026-12-07

## Summary for approval

- **Decides:** each unit keeps its school years and semesters, grade levels, class groups with dated homeroom
  teachers, and which student is in which class group on any day. Students carry a status history (active,
  transferred out, graduated, withdrawn, reinstated by the principal only); guardians are one identity across the
  foundation's units, with at most one primary guardian per student; staff carry positions with dates. Guardians, who
  have no login in the Pilot, approve money at the teller desk with a six-digit PIN that locks for 30 minutes after five
  wrong tries and is reset only in person. NIK is masked unless a principal reveals it, and every sensitive read is
  recorded. Leaving a school publishes events that finance consumes (0013).
- **Leaves to later releases:** transfer offers between units of the foundation (FR-029 offer part, FR-031, FR-032,
  the incoming-transfer operations, ST-06.21: v0.3.0, not part of Pilot approval; in the Pilot the destination unit
  records the student as a new admission `transfer_within_foundation`); the foundation student cap (FR-027, ST-06.22,
  v0.3.0 with 0006's quota); year rollover (0028, v0.5.0); guardian sign-in (0025, v0.4.0); the roster and people
  contracts listed under Later-release module contracts.
- **Assumed defaults a reviewer may strike:** OQ-1 20 matches per hour, 60-second event latency, 30-day offer expiry;
  OQ-2 NISN optional at every level; OQ-3 the PIN hashing implementation becomes a direct dependency with ST-06.8;
  OQ-4 reinstatement not time-limited; OQ-5 the position list with `other`; OQ-6 manual identifier checks with issuer
  samples.
- **Risks:** a guardian PIN watched at the desk (masked entry, lockout, notice to operators); duplicate guardians when
  parents share phones (only NIK identifies a guardian); children's data in an operator's hands (masked NIK, sensitive
  reads recorded, isolation tests per table).
- **Release split:** every story is v0.1.0 except ST-06.21 (transfer offers) and ST-06.22 (student cap), both v0.3.0.

## Objective

Each Pilot unit (a TK, an MI and an MTs under one foundation) keeps its school structure and people in Cendekia
instead of spreadsheets: school years and semesters, grade levels, class groups with their homeroom teacher, which
student is in which class group on any day, students with status history and transfers, guardians who are one
identity across the foundation's units, and staff with their positions. Other modules (savings first) ask `roster`
and `people` for these facts through their contracts. Guardians, who have no login in the Pilot, approve savings
deductions at the teller desk with a PIN only they know. Success: at activation the three units' students, guardians,
class groups and staff are recorded with their semester 2 2026/2027 placement (with
[0008](0008-import-and-export.md)), every isolation test passes, and every read of a child's sensitive data is in the
audit log.

## Evidence and assumptions

- Evidence: one class per student per unit per semester; transferred students keep history and become read-only in
  the old unit; at most one primary guardian; staff linkable to roles and classes; search limited to what the user may
  see (0002/R5, R7, R8, R9, R12).
- Evidence: guardians are linked at foundation level, one identity across units, never seeing other children
  (0001/R16; ROADMAP ST-06.4).
- Evidence: in the Pilot the guardian approves deductions at the teller with their own PIN; staff never approve for
  them; five wrong PINs lock approval for 30 minutes; reset is in person only (0001/R9; ROADMAP ST-15.3 C1, C3, C5).
- Evidence: NISN 10 digits, NIK 16, NUPTK 16, NIP 18, NPSN 8 digits or capitals; school year July–June, written
  "2026/2027"; default grades TK/RA "A", "B", MI/SD "1"–"6", MTs/SMP "7"–"9" (`packages/core` identity,
  organization and academic validators).
- Evidence: a homeroom change mid-year moves access on the change date and keeps history (ROADMAP ST-04.2 C4).
- Evidence: up to 1,000 students across the foundation; go-live for semester 2, early January 2027 (0002/R14).
- Assumption: many Indonesians have a single name, so a person has one `fullName`. If wrong: forms gain an optional
  nickname; nothing is split.
- Assumption: parents often share a phone number, so only NIK identifies one guardian. If wrong: the guardian
  duplicate rule tightens to phone without a contract change.
- Assumption: kindergarten pupils may lack NISN, so NISN is optional at every level. If wrong: a unit policy in 0010
  makes it required (Open Questions).

## Non-Goals

- Year rollover, promotion, closing a year, bulk graduation: 0028 (v0.5.0). This spec activates the first year only.
- Spreadsheet import and list export: 0008, which reuses this spec's per-row rules.
- The role → permission matrix and the relation check itself: 0005. This spec names permissions and supplies roster
  facts.
- Linking accounts to staff, invitations: 0003. Guardian sign-in and app approval: 0025 (v0.4.0).
- Custom fields and numbering formats: 0010. Foundation-wide lists and fuzzy search: 0027 (v0.4.0).
- Student cards: 0026. Employment data: `hr`, `payroll`. Dapodik and EMIS sync: later adapters.
- What happens to a savings balance when a student leaves: 0013 and 0029, from this spec's events.

## Requirements

### School years and semesters (roster)

- FR-001: When an operator creates a school year, the system shall record it as `planned` with its name, start and end date and both semesters (was 0002/R5).
- FR-002: If a school year is invalid, then the system shall refuse it: `validation-failed` when the name is not "YYYY/YYYY" with consecutive years, `school-year-overlap` when its dates overlap another year of the unit, `semester-dates-invalid` when a semester lies outside its year or overlaps the other.
- FR-003: When an operator activates a planned year and the unit has no active year, the system shall make it
  `active`; otherwise it shall refuse with `active-year-exists`.
- FR-004: When asked for the current semester on a date, the system shall return the active year's semester containing
  that date in Asia/Jakarta, or `no-current-semester`.
- FR-005: When an operator changes a year's or semester's dates, the system shall apply FR-002 and refuse a change
  that leaves a placement outside its semester with `enrolments-outside-dates`.

### Grade levels and class groups (roster)

- FR-006: When an operator seeds grade levels for a unit that has none, the system shall create one per default grade
  of the unit's level in order; if grade levels exist, then it shall refuse with `grade-levels-exist`.
- FR-007: When an operator creates, renames, reorders or archives a grade level, the system shall record it; if an
  archive is asked while a non-archived class group of a planned or active year uses it, then it shall refuse with
  `grade-level-in-use`.
- FR-008: When an operator creates a class group with year, grade level, name and homeroom teacher, the system shall
  record it and a first homeroom assignment effective from the later of the year's start and today.
- FR-009: If a class group breaks a structure rule, then the system shall refuse it: `class-group-name-taken` when the trimmed, case-folded name is used in the same year, `school-year-closed` when the year is closed, `grade-level-archived` when its grade level is archived, `staff-not-assignable` when the homeroom teacher has no active assignment in the unit.
- FR-010: When an operator assigns a homeroom teacher with an effective date, the system shall append an assignment
  effective that date, keep earlier ones as history and publish `roster.homeroom_assigned`.
- FR-011: If a homeroom date is invalid, then the system shall refuse it with `homeroom-date-invalid`: outside the class group's year or before its latest assignment.
- FR-012: When an operator archives a class group, the system shall archive it; if a student is placed in it on or
  after today, then it shall refuse with `class-group-not-empty`.
- FR-013: When a staff member's last assignment in the unit ends, the system shall append a cleared homeroom assignment, effective the next day, to each class group they lead and publish `roster.homeroom_assigned` without staff (trigger: `people.staff_assignment_ended`).

### Enrolment and class history (roster)

- FR-014: When an operator enrols a student in a semester and class group from a date, the system shall create the
  enrolment with its first placement and publish `roster.enrolment_changed` (was 0002/R5).
- FR-015: If an enrolment breaks a rule, then the system shall refuse it: `student-not-active` (student not active), `student-already-enrolled` (already enrolled in that semester in the unit), `class-group-wrong-year` (class group of another year), `class-group-archived`, `effective-date-outside-semester`.
- FR-016: When an operator moves a student to another class group, the system shall append a placement from the given date, within the same school year, and publish `roster.enrolment_changed`; if the date is outside the semester or not after the latest placement, then it shall refuse with `effective-date-outside-semester` or `placement-date-invalid`.
- FR-017: When an operator cancels an enrolment entered in error, the system shall end it with reason
  `entered_in_error`, keep its placements and publish `roster.enrolment_changed`.
- FR-018: When a student leaves the unit, the system shall end their active enrolment on the leaving date, once per event (`people.student_transferred` `out`, or `people.student_status_changed` to `graduated` or `withdrawn`).
- FR-019: When `people.student_status_changed` with `reinstated` arrives, the system shall reopen the enrolment the
  reversed change ended, if its semester contains the reinstatement date, with a placement in the same class group
  from that date.
- FR-020: When a user asks for a student's class history, the system shall return every placement in the unit across
  semesters and years, newest first (was 0002/R7).
- FR-021: When a user lists a semester's enrolments, the system shall return each with its current class group and the
  student's name, NIS, NISN and status, filtered by class group, status and `q`, and for a homeroom teacher only the
  class groups they lead on the request date (was 0002/R12).

### Students (people)

- FR-022: When an operator creates a student, the system shall record them `active` with a `registered` or `transferred_in` status entry and publish `people.student_created`; required: full name, gender, birth date; optional: NIS, NISN, NIK, birth place, address, admission details (was 0002/R7).
- FR-023: If a student field is malformed, then the system shall refuse with `validation-failed` naming each field: NISN not 10 digits, NIK not 16 digits, NIS not 1–20 digits, letters, dots, slashes or dashes, origin NPSN not 8 digits or capitals, birth date in the future or over 30 years ago.
- FR-024: If another student of the unit has the same NISN or NIS, then the system shall refuse a conflicting verified NISN assignment with `duplicate-nisn`, and a duplicate school number with `duplicate-nis`. An unconfirmed NISN remains a separate pending candidate under FR-071.
- FR-025: If a possible duplicate exists, then the system shall refuse with `possible-duplicate` listing up to five candidate IDs: another student of the unit with the same normalized name and birth date, unless `acknowledgePossibleDuplicate` is set.
- FR-026: When a student is created without NIS and the unit setting `people.nis_auto_number` is on, the system shall
  assign the next number of series `people.nis` in the same transaction.
- FR-027: (Release v0.3.0, with 0006's student quota; not part of Pilot approval) If the student cap would be exceeded, then the system shall refuse with `student-quota-exceeded`: creating, accepting a transfer for or reinstating a student beyond the foundation's active-student cap from `entitlement`.
- FR-028: When an operator edits an active student with a current version, the system shall save the changed fields,
  increment `version` and audit old → new.
- FR-029: When an operator transfers an active student out with a date and destination, the system shall set
  `transferred_out`, append a status entry, publish `people.student_transferred` and, from Release v0.3.0, for another
  unit of the same foundation, create a pending transfer offer for it (was 0002/R7).
- FR-030: If the destination unit is the student's own unit or outside the foundation, then the system shall refuse
  with `destination-unit-invalid`.
- FR-031: (Release v0.3.0, not part of Pilot approval) When the destination unit accepts a pending offer, the system shall create an active student there from the
  snapshot with a `transferred_in` entry, link the same guardians with the same relationship and primary flag, mark the
  offer `accepted`, delete its snapshot and publish `people.student_created` and `people.student_transferred` (`in`).
- FR-032: (Release v0.3.0, not part of Pilot approval) When the destination declines a pending offer, or 30 days pass after creation, the system shall mark it
  `declined` or `expired` and delete its snapshot.
- FR-033: When a student comes from a school outside the foundation, the system shall record the origin school name and
  optional NPSN with the `transferred_in` entry.
- FR-034: When an operator graduates or withdraws a student, the system shall change the status, append an entry and publish `people.student_status_changed`; both need an effective date, a withdrawal also a reason `moved_away`, `dropped_out`, `deceased` or `other`.
- FR-035: When a principal reinstates a student, the system shall set `active`, append a `reinstated` entry referencing the reversed `transferred_out`, `graduated` or `withdrawn` entry, cancel a pending offer and publish `people.student_status_changed`; a reason is required; if the offer was accepted, then it shall refuse with `transfer-already-accepted`.
- FR-036: When a user lists students with `q`, the system shall match the normalized name by substring, or NIS and
  NISN by prefix when `q` is digits, within the request's unit only (was 0002/R12).
- FR-037: When a user opens a student's detail, the system shall return the NIK masked to its last four digits; when a
  user with `people.student.reveal` asks, it shall return the full NIK; each is a separate sensitive read.

- FR-071: When an operator records or imports a student with missing, unconfirmed or conflicting NISN or NIK, the system shall keep that identifier pending for operator review. When the operator independently checks NISN against the official reference or Verval PD, or checks NIK against the Dukcapil civil record, the system shall record the verified value with check source, date and verifier. A possible conflict shall leave the previous verified value intact and shall never merge records or grant access. When the operator verifies origin NPSN, the system shall record the official registry check of the unit and type separately from format.

### Guardians (people)

- FR-038: When an operator creates a guardian with a first link to a student, the system shall record the guardian
  for the student's foundation and the link (was 0002/R8).
- FR-039: If the NIK matches a guardian of the foundation, then the system shall refuse with `guardian-exists` without
  naming the match; if only the phone matches and `acknowledgePossibleDuplicate` is not set, then it shall refuse with
  `possible-duplicate-guardian`.
- FR-040: When an operator matches a guardian by exact NIK or phone, the system shall return up to five guardians of
  the foundation, each with a masked name and a match token valid 15 minutes for that subject, unit and guardian, or
  `no-guardian-match`.
- FR-041: When an operator links a guardian to a student, the system shall create the link by a guardian ID visible in the unit or a match token, with relationship `father`, `mother`, `guardian` or `other`; if already actively linked, or the token is invalid, expired or issued to another subject or unit, then it shall refuse with `guardian-already-linked` or `match-token-invalid`.
- FR-042: When a link is created or changed with `isPrimary: true`, the system shall clear the student's other primary
  link in the same transaction.
- FR-043: When an operator ends a link with a reason, the system shall keep it as history with its end time, leaving
  the student without a primary until one is set.
- FR-044: When an operator of a unit where the guardian has an active link edits the guardian, the system shall save it
  once for every unit and record the editing unit in the audit entry.
- FR-045: When a user reads a guardian, the system shall return links only to students of the request's unit.

- FR-072: When an operator verifies a guardian’s legal authority for a child through the existing link edit, the system shall append an authority version for that child’s unit link with authority basis, restricted evidence reference, verifier, check time and validity dates. The system shall refuse an evidence reference outside the current unit, a future check time, or an end date on or before the start. When the operator revokes or replaces authority or ends the link, the system shall stop relying on the previous version at once. Authority is unverified by default, including on imported and transferred links. A primary contact, a relationship label and a valid PIN provide no proof of authority.

### Guardian PIN (people)

- FR-046: When a guardian sets a PIN, the system shall store it once the guardian, actively linked in the unit, enters the same 6 digits twice on the guardian-entry screen started by an operator; if the entries differ, it is not 6 digits, or it is one repeated digit or an ascending or descending run (`012345`, `987654`), then it shall refuse with `pin-mismatch`, `validation-failed` or `pin-too-simple`; if a PIN exists, then with `pin-already-set`.
- FR-047: When a PIN is stored, the system shall keep only an Argon2id hash (PHC string) of the HMAC-SHA-256 of the PIN
  under a server-side pepper held outside the database, with a random 16-byte salt per hash and the pepper version.
- FR-048: When another module calls `VerifyGuardianPIN` or `VerifyGuardianPINFor`, the system shall compare in constant time, reset the failure
  count on a match, increment it on a mismatch and record the attempt with outcome, unit, actor and purpose, in its own
  transaction.
- FR-049: If a guardian's fifth consecutive failure is recorded, then the system shall lock verification for that
  guardian in every unit for 30 minutes, refuse every verification while locked (a correct PIN included) with
  `ErrPINLocked` and publish `people.guardian_pin_locked`.
- FR-050: When an operator resets a PIN in person, the system shall replace the hash with the new PIN the guardian enters twice, clear count and lock, record the identity check (`ktp`, `kk` or `known_in_person`) and publish `people.guardian_pin_reset`.
- FR-051: When a PIN verifies under an older pepper version, the system shall rehash it under the current version.

### Staff (people)

- FR-052: When an operator creates a staff member, the system shall record the person for the foundation and the first assignment (position, start date) for the unit; required: full name, gender; optional: NIK, NIP, NUPTK, email, phone (was 0002/R9).
- FR-053: If a staff field is malformed or taken, then the system shall refuse: `validation-failed` for NIK not 16 digits, NIP not 18, NUPTK not 16, a malformed email or Indonesian phone; `staff-exists` when NIK, NIP, NUPTK or email matches staff of the foundation.
- FR-054: When an operator matches a staff member by exact NIK, NIP, NUPTK or email, the system shall return a masked
  name and a 15-minute match token, and accept that token to add an assignment in the operator's unit.
- FR-055: When an operator adds, changes or ends an assignment, the system shall record it; if the staff member has an
  active assignment with that position in the unit, then it shall refuse with `assignment-exists`; an end shall publish
  `people.staff_assignment_ended`.
- FR-056: When a user lists staff with `q`, the system shall match the normalized name by substring or NIP and NUPTK by
  prefix, among staff with an assignment in the unit.

### Cross-cutting

- FR-057: When a response holds sensitive personal data, the system shall record a sensitive read before returning it: a student's birth date, NIK or address, a guardian's or staff member's NIK, phone or email, or a match result; if the record fails, then it shall return 503 `audit-unavailable` and no data.
- FR-058: When a write succeeds, the system shall record an audit entry in the same transaction (actor, role, unit,
  permission, target, source, old → new), with NIK masked and never a PIN, PIN hash or match token.
- FR-059: If the foundation's Core entitlement is lapsed, then the system shall refuse every write with
  `module-read-only` and keep reads working.

### User experience

- UX-001: The guardian-entry PIN screen is a full-screen numeric keypad that masks digits, opens with "Serahkan
  perangkat kepada wali murid", disables autocomplete, never stores the PIN in the browser and clears after 60 seconds
  idle.
- UX-002: On `possible-duplicate` the student form lists the candidates (name, NIS, class group) and saves only after
  "Saya sudah memeriksa, ini siswa yang berbeda" is ticked.
- UX-003: A non-active student shows "Data siswa ini hanya bisa dilihat" with status and date ("Pindah ke MTs Contoh
  pada 12 Januari 2027") and no edit actions.
- UX-004: On `version-conflict` a form says "Data ini baru saja diubah orang lain. Muat ulang untuk melihat
  perubahan." and keeps the unsaved input until reload.
- UX-005: NIK shows as "************3456" with a "Tampilkan" button stating "Melihat NIK dicatat di log aktivitas".
- UX-006: A class group without a homeroom teacher shows "Wali kelas belum ditetapkan".
- UX-007: A locked PIN shows the teller "PIN terkunci sampai 10.45 WIB. Wali murid dapat meminta reset PIN ke
  operator." in the unit's time zone.
- UX-008: Every list and form here works at 360 px width, by keyboard and with a screen reader, in Indonesian.

## Business Rules

- BR-001: A student has at most one enrolment per unit per semester, and at most one placement on any date.
- BR-002: Placements, homeroom assignments, status entries and PIN attempts are never updated or deleted.
- BR-003: A student who is not `active` is read-only in its unit; only reinstatement changes that.
- BR-004: A student has at most one active primary guardian link.
- BR-005: Guardian links, staff assignments and transfer offers connect records of one foundation only.
- BR-006: No response about a guardian or staff member includes a student or assignment of another unit.
- BR-007: Staff never set, see or enter a guardian's PIN; no API returns a PIN or its hash.
- BR-008: A unit has at most one active school year; its two semesters lie inside it without overlap.
- BR-009: National identifiers follow the `packages/core` rules, enforced again by database checks.
- BR-010: A homeroom teacher reads only students placed in a class group they lead on the request date.
- BR-011: Names, NISN, NIK, phone numbers, emails and PINs never appear in logs, traces, problem details or events.

## Quality Requirements

- NFR-001: PIN hash cost: Argon2id with at least 64 MiB memory, 3 iterations, 4 lanes (set by: RFC 9106 §4, second
  recommended option).
- NFR-002: PIN lockout: 5 consecutive failures lock for 30 minutes (set by: ROADMAP ST-15.3 C5).
- NFR-003: Match operations: at most 20 per subject per rolling hour (set by: this spec's proposal, see Open
  Questions).
- NFR-004: Roster ends an enrolment within 60 seconds of the status change commit at p95 (set by: this spec's
  proposal, see Open Questions).
- NFR-005: 100% of this spec's tables have an isolation test (set by: 0002/R20).
- NFR-006: Search latency at 1,000 students per unit: threshold: unset (waits on the 0002 latency question).

## Contract

Every operation is a tenant operation (`X-Unit-ID`) and checks Core entitlement. "(homeroom)" means the 0005 relation
check passes only for students placed in, or class groups led by, the subject's staff record on the request date.
`key` = `Idempotency-Key`; `If-Match` = version precondition.

### Operations (`roster`)

Base path `/api/v1/roster`.

| Operation                 | Method and path                                     | Permission                           | Idem.    | Success | Errors (codes)                                                                                                                        | Covers         |
| ------------------------- | --------------------------------------------------- | ------------------------------------ | -------- | ------- | ------------------------------------------------------------------------------------------------------------------------------------- | -------------- |
| `listSchoolYears`         | `GET /school-years`                                 | `roster.school_year.read`            | —        | 200     | —                                                                                                                                     | FR-001         |
| `createSchoolYear`        | `POST /school-years`                                | `roster.school_year.create`          | key      | 201     | `school-year-overlap`, `semester-dates-invalid`                                                                                       | FR-001, FR-002 |
| `getSchoolYear`           | `GET /school-years/{schoolYearId}`                  | `roster.school_year.read`            | —        | 200     | —                                                                                                                                     | FR-001         |
| `updateSchoolYear`        | `PATCH /school-years/{schoolYearId}`                | `roster.school_year.update`          | If-Match | 200     | `school-year-overlap`, `semester-dates-invalid`, `enrolments-outside-dates`                                                           | FR-005         |
| `activateSchoolYear`      | `POST /school-years/{schoolYearId}/activate`        | `roster.school_year.activate`        | If-Match | 200     | `active-year-exists`, `school-year-closed`                                                                                            | FR-003         |
| `listSemesters`           | `GET /semesters`                                    | `roster.school_year.read`            | —        | 200     | —                                                                                                                                     | FR-001         |
| `getCurrentSemester`      | `GET /semesters/current`                            | `roster.school_year.read`            | —        | 200     | `no-current-semester`                                                                                                                 | FR-004         |
| `updateSemester`          | `PATCH /semesters/{semesterId}`                     | `roster.school_year.update`          | If-Match | 200     | `semester-dates-invalid`, `enrolments-outside-dates`                                                                                  | FR-005         |
| `listGradeLevels`         | `GET /grade-levels`                                 | `roster.grade_level.read`            | —        | 200     | —                                                                                                                                     | FR-007         |
| `seedGradeLevels`         | `POST /grade-levels/seed`                           | `roster.grade_level.create`          | key      | 201     | `grade-levels-exist`                                                                                                                  | FR-006         |
| `createGradeLevel`        | `POST /grade-levels`                                | `roster.grade_level.create`          | key      | 201     | `grade-level-name-taken`                                                                                                              | FR-007         |
| `updateGradeLevel`        | `PATCH /grade-levels/{gradeLevelId}`                | `roster.grade_level.update`          | If-Match | 200     | `grade-level-name-taken`, `grade-level-archived`                                                                                      | FR-007         |
| `archiveGradeLevel`       | `POST /grade-levels/{gradeLevelId}/archive`         | `roster.grade_level.archive`         | If-Match | 200     | `grade-level-in-use`                                                                                                                  | FR-007         |
| `listClassGroups`         | `GET /class-groups`                                 | `roster.class_group.read` (homeroom) | —        | 200     | —                                                                                                                                     | FR-008, UX-006 |
| `createClassGroup`        | `POST /class-groups`                                | `roster.class_group.create`          | key      | 201     | `class-group-name-taken`, `school-year-closed`, `grade-level-archived`, `staff-not-assignable`                                        | FR-008, FR-009 |
| `getClassGroup`           | `GET /class-groups/{classGroupId}`                  | `roster.class_group.read` (homeroom) | —        | 200     | —                                                                                                                                     | FR-008         |
| `updateClassGroup`        | `PATCH /class-groups/{classGroupId}`                | `roster.class_group.update`          | If-Match | 200     | `class-group-name-taken`, `class-group-archived`, `grade-level-archived`                                                              | FR-009         |
| `assignHomeroomTeacher`   | `POST /class-groups/{classGroupId}/homeroom`        | `roster.class_group.assign_homeroom` | key      | 200     | `homeroom-date-invalid`, `staff-not-assignable`, `class-group-archived`                                                               | FR-010, FR-011 |
| `listHomeroomAssignments` | `GET /class-groups/{classGroupId}/homeroom-history` | `roster.class_group.read` (homeroom) | —        | 200     | —                                                                                                                                     | FR-010         |
| `archiveClassGroup`       | `POST /class-groups/{classGroupId}/archive`         | `roster.class_group.archive`         | If-Match | 200     | `class-group-not-empty`                                                                                                               | FR-012         |
| `listEnrolments`          | `GET /enrolments`                                   | `roster.enrolment.read` (homeroom)   | —        | 200     | `no-current-semester`                                                                                                                 | FR-021, BR-010 |
| `enrolStudent`            | `POST /enrolments`                                  | `roster.enrolment.create`            | key      | 201     | `student-not-active`, `student-already-enrolled`, `class-group-wrong-year`, `class-group-archived`, `effective-date-outside-semester` | FR-014, FR-015 |
| `moveEnrolment`           | `POST /enrolments/{enrolmentId}/move`               | `roster.enrolment.move`              | If-Match | 200     | `effective-date-outside-semester`, `placement-date-invalid`, `class-group-wrong-year`, `enrolment-ended`                              | FR-016         |
| `cancelEnrolment`         | `POST /enrolments/{enrolmentId}/cancel`             | `roster.enrolment.cancel`            | If-Match | 200     | `enrolment-ended`                                                                                                                     | FR-017         |
| `listStudentClassHistory` | `GET /students/{studentId}/class-history`           | `roster.enrolment.read` (homeroom)   | —        | 200     | —                                                                                                                                     | FR-020         |

Orders (all end with `id`): school years `startsOn` desc; semesters `startsOn`; grade levels `position`; class groups
grade `position`, `nameKey`; homeroom history `effectiveFrom` desc, `createdAt` desc; enrolments student `nameKey`;
class history `effectiveFrom` desc. Filters: `listSemesters?schoolYearId`; `listGradeLevels?includeArchived`;
`listClassGroups?schoolYearId&gradeLevelId&q&includeArchived` (default the active year);
`listEnrolments?semesterId&classGroupId&status&q` (default the current semester); `getCurrentSemester?on` (default
today, Asia/Jakarta).

### Operations (`people`)

Base path `/api/v1/people`.

| Operation                  | Method and path                                 | Permission                        | Idem.    | Success | Errors (codes)                                                                      | Covers                 |
| -------------------------- | ----------------------------------------------- | --------------------------------- | -------- | ------- | ----------------------------------------------------------------------------------- | ---------------------- |
| `listStudents`             | `GET /students`                                 | `people.student.list`             | —        | 200     | —                                                                                   | FR-036                 |
| `createStudent`            | `POST /students`                                | `people.student.create`           | key      | 201     | `duplicate-nisn`, `duplicate-nis`, `possible-duplicate`, `student-quota-exceeded`   | FR-022–FR-027, FR-033  |
| `getStudent`               | `GET /students/{studentId}`                     | `people.student.read` (homeroom)  | —        | 200     | `audit-unavailable`                                                                 | FR-037, FR-057         |
| `revealStudentNik`         | `GET /students/{studentId}/nik`                 | `people.student.reveal`           | —        | 200     | `audit-unavailable`                                                                 | FR-037                 |
| `updateStudent`            | `PATCH /students/{studentId}`                   | `people.student.update`           | If-Match | 200     | `student-read-only`, `duplicate-nisn`, `duplicate-nis`                              | FR-028, BR-003         |
| `listStudentStatusHistory` | `GET /students/{studentId}/status-history`      | `people.student.read` (homeroom)  | —        | 200     | —                                                                                   | FR-029, BR-002         |
| `transferStudentOut`       | `POST /students/{studentId}/transfer-out`       | `people.student.transfer`         | If-Match | 200     | `student-read-only`, `destination-unit-invalid`                                     | FR-029, FR-030         |
| `graduateStudent`          | `POST /students/{studentId}/graduate`           | `people.student.graduate`         | If-Match | 200     | `student-read-only`                                                                 | FR-034                 |
| `withdrawStudent`          | `POST /students/{studentId}/withdraw`           | `people.student.withdraw`         | If-Match | 200     | `student-read-only`                                                                 | FR-034                 |
| `reinstateStudent`         | `POST /students/{studentId}/reinstate`          | `people.student.reinstate`        | If-Match | 200     | `student-not-reinstatable`, `transfer-already-accepted`, `student-quota-exceeded`   | FR-035                 |
| `listIncomingTransfers`    | `GET /incoming-transfers`                       | `people.transfer.read`            | —        | 200     | —                                                                                   | FR-031                 |
| `getIncomingTransfer`      | `GET /incoming-transfers/{transferId}`          | `people.transfer.read`            | —        | 200     | `audit-unavailable`                                                                 | FR-031, FR-057         |
| `acceptIncomingTransfer`   | `POST /incoming-transfers/{transferId}/accept`  | `people.transfer.accept`          | key      | 201     | `transfer-not-pending`, `duplicate-nisn`, `duplicate-nis`, `student-quota-exceeded` | FR-031, BR-005         |
| `declineIncomingTransfer`  | `POST /incoming-transfers/{transferId}/decline` | `people.transfer.decline`         | If-Match | 200     | `transfer-not-pending`                                                              | FR-032                 |
| `listGuardians`            | `GET /guardians`                                | `people.guardian.list`            | —        | 200     | —                                                                                   | FR-045                 |
| `createGuardian`           | `POST /guardians`                               | `people.guardian.create`          | key      | 201     | `guardian-exists`, `possible-duplicate-guardian`, `student-read-only`               | FR-038, FR-039, FR-042 |
| `getGuardian`              | `GET /guardians/{guardianId}`                   | `people.guardian.read` (homeroom) | —        | 200     | `audit-unavailable`                                                                 | FR-045, FR-057, BR-006 |
| `updateGuardian`           | `PATCH /guardians/{guardianId}`                 | `people.guardian.update`          | If-Match | 200     | `guardian-exists`                                                                   | FR-044                 |
| `matchGuardians`           | `POST /guardians/match`                         | `people.guardian.match`           | —        | 200     | `no-guardian-match`                                                                 | FR-040, NFR-003        |
| `listStudentGuardians`     | `GET /students/{studentId}/guardians`           | `people.guardian.read` (homeroom) | —        | 200     | —                                                                                   | FR-043, FR-045         |
| `linkGuardian`             | `POST /students/{studentId}/guardians`          | `people.guardian_link.create`     | key      | 201     | `guardian-already-linked`, `match-token-invalid`, `student-read-only`               | FR-041, FR-042         |
| `updateGuardianLink`       | `PATCH /guardian-links/{linkId}`                | `people.guardian_link.update`     | If-Match | 200     | `link-ended`, `student-read-only`                                                   | FR-042, BR-004         |
| `endGuardianLink`          | `POST /guardian-links/{linkId}/end`             | `people.guardian_link.end`        | If-Match | 200     | `link-ended`                                                                        | FR-043                 |
| `setGuardianPin`           | `POST /guardians/{guardianId}/pin`              | `people.guardian.set_pin`         | key      | 200     | `pin-already-set`, `pin-mismatch`, `pin-too-simple`                                 | FR-046, FR-047         |
| `resetGuardianPin`         | `POST /guardians/{guardianId}/pin/reset`        | `people.guardian.reset_pin`       | key      | 200     | `pin-not-set`, `pin-mismatch`, `pin-too-simple`                                     | FR-050                 |
| `listStaff`                | `GET /staff`                                    | `people.staff.list`               | —        | 200     | —                                                                                   | FR-056                 |
| `createStaff`              | `POST /staff`                                   | `people.staff.create`             | key      | 201     | `staff-exists`                                                                      | FR-052, FR-053         |
| `getStaff`                 | `GET /staff/{staffId}`                          | `people.staff.read`               | —        | 200     | `audit-unavailable`                                                                 | FR-057, BR-006         |
| `updateStaff`              | `PATCH /staff/{staffId}`                        | `people.staff.update`             | If-Match | 200     | `staff-exists`                                                                      | FR-053                 |
| `matchStaff`               | `POST /staff/match`                             | `people.staff.match`              | —        | 200     | `no-staff-match`                                                                    | FR-054, NFR-003        |
| `createStaffAssignment`    | `POST /staff-assignments`                       | `people.staff_assignment.create`  | key      | 201     | `assignment-exists`, `match-token-invalid`                                          | FR-054, FR-055         |
| `updateStaffAssignment`    | `PATCH /staff-assignments/{assignmentId}`       | `people.staff_assignment.update`  | If-Match | 200     | `assignment-exists`, `assignment-ended`                                             | FR-055                 |
| `endStaffAssignment`       | `POST /staff-assignments/{assignmentId}/end`    | `people.staff_assignment.end`     | If-Match | 200     | `assignment-ended`                                                                  | FR-055                 |

The four incoming-transfer operations are Release v0.3.0 (transfer offers) and not part of Pilot approval.

Orders (all end with `id`): students, guardians, staff `nameKey`; status history `effectiveOn` desc, `createdAt`
desc; incoming transfers `createdAt` desc; student guardians `isPrimary` desc, `startedAt`. Filters:
`listStudents?q&status` (default `active`); `listIncomingTransfers?status` (default `pending`); `listGuardians?q`;
`listStudentGuardians?includeEnded`; `listStaff?q&position&includeEnded`. `matchGuardians` and `matchStaff` are
POST so identifiers stay out of URLs; both are rate-limited (`rate-limited`, NFR-003). Reads of a non-active
student keep working.

Permission seed for 0005 (reads include the board's read-only membership):

| Role               | Permissions                                                                                                                                                        |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `operator`         | every `roster.*` and `people.*` permission here except `people.student.reinstate`                                                                                  |
| `principal`        | every `read` and `list`, `people.student.reveal`, `people.student.reinstate`, `people.guardian.reset_pin`                                                          |
| `treasurer`        | roster reads, `people.student.list`, `people.student.read`, `people.guardian.list`, `people.guardian.read`                                                         |
| `teller`           | roster reads, `people.student.list`, `people.student.read`, `people.guardian.read`                                                                                 |
| `homeroom_teacher` | `roster.class_group.read`, `roster.enrolment.read`, `people.student.read`, `people.guardian.read` (homeroom); `roster.school_year.read`, `roster.grade_level.read` |
| `foundation_board` | every `read` and `list`, never `reveal`                                                                                                                            |

### Schemas

Shared rules, so the YAML below lists each shape once:

- Every list returns `{ items: [T] (maxItems 200), nextCursor?: string (maxLength 200) }`, named `TPage`.
- Every `UpdateXRequest` holds the fields listed as editable for `X`, all optional, `minProperties: 1`,
  `additionalProperties: false`, with the same constraints as in `CreateXRequest`.
- Every request object has `additionalProperties: false`. Text fields without their own pattern use `ShortText`.
- Responses: school year operations return `SchoolYear`; semester `Semester`; `seedGradeLevels` `GradeLevelPage`;
  class group operations and `assignHomeroomTeacher` `ClassGroup`; enrolment writes `Enrolment`; student writes,
  status changes and `acceptIncomingTransfer` `Student`; offer writes `IncomingTransfer`; guardian writes `Guardian`;
  link writes `GuardianLink`; PIN writes `PinState`; matches `GuardianMatchList` and `StaffMatch`; staff writes
  `Staff`; assignment writes `StaffAssignment`.

```yaml
components:
  schemas:
    Id: { type: string, format: uuid, maxLength: 36 }
    Version: { type: integer, format: int32, minimum: 1 }
    PersonName: { type: string, minLength: 1, maxLength: 150, pattern: '^[^\x00-\x1f\x7f]+$' }
    ShortText: { type: string, maxLength: 200, pattern: '^[^\x00-\x1f\x7f]*$' }
    Reason: { type: string, minLength: 3, maxLength: 200, pattern: '^[^\x00-\x1f\x7f]+$' }
    Nisn: { type: string, maxLength: 10, pattern: '^\d{10}$' }
    Nik: { type: string, maxLength: 16, pattern: '^\d{16}$' }
    MaskedNik: { type: string, pattern: '^\*{12}\d{4}$' }
    Nis: { type: string, minLength: 1, maxLength: 20, pattern: "^[0-9A-Za-z./-]+$" }
    Nip: { type: string, maxLength: 18, pattern: '^\d{18}$' }
    Nuptk: { type: string, maxLength: 16, pattern: '^\d{16}$' }
    Npsn: { type: string, pattern: "^[0-9A-Z]{8}$" }
    Phone: { type: string, pattern: '^\+62[1-9]\d{7,11}$' }
    Email: { type: string, format: email, maxLength: 254 }
    Gender: { type: string, enum: [male, female] }
    Pin: { type: string, pattern: '^\d{6}$', writeOnly: true }
    MatchToken: { type: string, minLength: 20, maxLength: 512, pattern: "^[A-Za-z0-9_.-]+$" }
    Date: { type: string, format: date }
    Instant: { type: string, format: date-time }

    # roster
    SemesterInput:
      type: object
      required: [number, startsOn, endsOn]
      properties:
        number: { type: integer, format: int32, enum: [1, 2] }
        startsOn: { $ref: "#/components/schemas/Date" }
        endsOn: { $ref: "#/components/schemas/Date" }
    CreateSchoolYearRequest: # editable later: startsOn, endsOn
      type: object
      required: [name, startsOn, endsOn, semesters]
      properties:
        name: { type: string, pattern: '^\d{4}/\d{4}$', example: "2026/2027" }
        startsOn: { $ref: "#/components/schemas/Date" }
        endsOn: { $ref: "#/components/schemas/Date" }
        semesters:
          {
            type: array,
            minItems: 2,
            maxItems: 2,
            items: { $ref: "#/components/schemas/SemesterInput" },
          }
    Semester: # editable: startsOn, endsOn
      allOf:
        - $ref: "#/components/schemas/SemesterInput"
        - type: object
          required: [id, schoolYearId, version]
          properties:
            id: { $ref: "#/components/schemas/Id" }
            schoolYearId: { $ref: "#/components/schemas/Id" }
            version: { $ref: "#/components/schemas/Version" }
    SchoolYear:
      type: object
      required: [id, name, startsOn, endsOn, status, semesters, version]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        name: { type: string, pattern: '^\d{4}/\d{4}$' }
        startsOn: { $ref: "#/components/schemas/Date" }
        endsOn: { $ref: "#/components/schemas/Date" }
        status: { type: string, enum: [planned, active, closed] }
        semesters: { type: array, maxItems: 2, items: { $ref: "#/components/schemas/Semester" } }
        version: { $ref: "#/components/schemas/Version" }
    CreateGradeLevelRequest: # editable: name, position
      type: object
      required: [code, name, position]
      properties:
        code: { type: string, pattern: "^[a-z0-9_]{1,20}$" }
        name: { type: string, minLength: 1, maxLength: 50, pattern: '^[^\x00-\x1f\x7f]+$' }
        position: { type: integer, format: int32, minimum: 1, maximum: 99 }
    GradeLevel:
      allOf:
        - $ref: "#/components/schemas/CreateGradeLevelRequest"
        - type: object
          required: [id, archived, version]
          properties:
            id: { $ref: "#/components/schemas/Id" }
            archived: { type: boolean }
            version: { $ref: "#/components/schemas/Version" }
    CreateClassGroupRequest: # editable: name, gradeLevelId, capacity
      type: object
      required: [schoolYearId, gradeLevelId, name, homeroomStaffId]
      properties:
        schoolYearId: { $ref: "#/components/schemas/Id" }
        gradeLevelId: { $ref: "#/components/schemas/Id" }
        name:
          {
            type: string,
            minLength: 1,
            maxLength: 50,
            pattern: '^[^\x00-\x1f\x7f]+$',
            example: "7A",
          }
        homeroomStaffId: { $ref: "#/components/schemas/Id" }
        capacity: { type: integer, format: int32, minimum: 1, maximum: 100 }
    ClassGroup:
      type: object
      required: [id, schoolYearId, gradeLevelId, name, archived, enrolledCount, version]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        schoolYearId: { $ref: "#/components/schemas/Id" }
        gradeLevelId: { $ref: "#/components/schemas/Id" }
        name: { type: string, maxLength: 50 }
        capacity: { type: integer, format: int32, minimum: 1, maximum: 100 }
        homeroomStaffId: { $ref: "#/components/schemas/Id" } # absent when none today
        homeroomStaffName: { $ref: "#/components/schemas/PersonName" }
        enrolledCount: { type: integer, format: int32, minimum: 0 } # placed today
        archived: { type: boolean }
        version: { $ref: "#/components/schemas/Version" }
    AssignHomeroomRequest:
      type: object
      required: [staffId, effectiveFrom]
      properties:
        staffId: { $ref: "#/components/schemas/Id" }
        effectiveFrom: { $ref: "#/components/schemas/Date" }
    HomeroomAssignment:
      type: object
      required: [id, classGroupId, effectiveFrom, reason, createdAt]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        classGroupId: { $ref: "#/components/schemas/Id" }
        staffId: { $ref: "#/components/schemas/Id" } # absent when cleared
        staffName: { $ref: "#/components/schemas/PersonName" }
        effectiveFrom: { $ref: "#/components/schemas/Date" }
        reason: { type: string, enum: [assigned, staff_left] }
        createdAt: { $ref: "#/components/schemas/Instant" }
    EnrolStudentRequest:
      type: object
      required: [studentId, semesterId, classGroupId, effectiveFrom]
      properties:
        studentId: { $ref: "#/components/schemas/Id" }
        semesterId: { $ref: "#/components/schemas/Id" }
        classGroupId: { $ref: "#/components/schemas/Id" }
        effectiveFrom: { $ref: "#/components/schemas/Date" }
    MoveEnrolmentRequest:
      type: object
      required: [classGroupId, effectiveFrom]
      properties:
        classGroupId: { $ref: "#/components/schemas/Id" }
        effectiveFrom: { $ref: "#/components/schemas/Date" }
    CancelEnrolmentRequest:
      type: object
      required: [note]
      properties: { note: { $ref: "#/components/schemas/Reason" } }
    EnrolmentEndReason:
      { type: string, enum: [transferred_out, graduated, withdrawn, entered_in_error] }
    Enrolment:
      type: object
      required:
        [
          id,
          studentId,
          semesterId,
          classGroupId,
          effectiveFrom,
          status,
          studentName,
          studentStatus,
          version,
        ]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        studentId: { $ref: "#/components/schemas/Id" }
        semesterId: { $ref: "#/components/schemas/Id" }
        classGroupId: { $ref: "#/components/schemas/Id" } # current, or last when ended
        effectiveFrom: { $ref: "#/components/schemas/Date" }
        status: { type: string, enum: [active, ended] }
        endedOn: { $ref: "#/components/schemas/Date" }
        endReason: { $ref: "#/components/schemas/EnrolmentEndReason" }
        studentName: { $ref: "#/components/schemas/PersonName" }
        studentNis: { $ref: "#/components/schemas/Nis" }
        studentNisn: { $ref: "#/components/schemas/Nisn" }
        studentStatus: { $ref: "#/components/schemas/StudentStatus" }
        version: { $ref: "#/components/schemas/Version" }
    ClassPlacement:
      type: object
      required:
        [enrolmentId, schoolYearName, semesterNumber, classGroupId, classGroupName, effectiveFrom]
      properties:
        enrolmentId: { $ref: "#/components/schemas/Id" }
        schoolYearName: { type: string, pattern: '^\d{4}/\d{4}$' }
        semesterNumber: { type: integer, format: int32, enum: [1, 2] }
        classGroupId: { $ref: "#/components/schemas/Id" }
        classGroupName: { type: string, maxLength: 50 }
        effectiveFrom: { $ref: "#/components/schemas/Date" }
        effectiveTo: { $ref: "#/components/schemas/Date" } # absent while current
        endReason: { $ref: "#/components/schemas/EnrolmentEndReason" }

    # people: students
    StudentStatus: { type: string, enum: [active, transferred_out, graduated, withdrawn] }
    WithdrawalReason: { type: string, enum: [moved_away, dropped_out, deceased, other] }
    StudentIdentityCheck:
      type: object
      additionalProperties: false
      required: [kind, source, checkedOn, result]
      properties:
        kind: { type: string, enum: [nisn, nik, origin_npsn] }
        source:
          {
            type: string,
            enum: [nisn_reference, verval_pd, dukcapil_civil_record, education_registry],
          }
        checkedOn: { $ref: "#/components/schemas/Date" }
        result: { type: string, enum: [confirmed, conflict] }
    StudentIdentityStatus:
      type: object
      required: [nisn, nik]
      properties:
        nisn: { type: string, enum: [pending, verified] }
        nik: { type: string, enum: [pending, verified] }
    CreateStudentRequest: # editable: fullName, gender, birthDate, birthPlace, nis, nisn, nik, address
      type: object
      required: [fullName, gender, birthDate, admission]
      properties:
        fullName: { $ref: "#/components/schemas/PersonName" }
        gender: { $ref: "#/components/schemas/Gender" }
        birthDate: { $ref: "#/components/schemas/Date" }
        birthPlace: { type: string, maxLength: 100, pattern: '^[^\x00-\x1f\x7f]*$' }
        nis: { $ref: "#/components/schemas/Nis" }
        nisn: { $ref: "#/components/schemas/Nisn" }
        nik: { $ref: "#/components/schemas/Nik" }
        identityChecks:
          { type: array, maxItems: 3, items: { $ref: "#/components/schemas/StudentIdentityCheck" } }
        address: { type: string, maxLength: 500, pattern: '^[^\x00-\x08\x0b-\x1f\x7f]*$' }
        admission:
          type: object
          required: [kind]
          properties:
            kind: { type: string, enum: [new, transfer_in] }
            originSchoolName: { $ref: "#/components/schemas/ShortText" } # required for transfer_in
            originNpsn: { $ref: "#/components/schemas/Npsn" }
        acknowledgePossibleDuplicate: { type: boolean, default: false }
    StudentSummary:
      type: object
      required: [id, fullName, gender, status, version]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        fullName: { $ref: "#/components/schemas/PersonName" }
        gender: { $ref: "#/components/schemas/Gender" }
        nis: { $ref: "#/components/schemas/Nis" }
        nisn: { $ref: "#/components/schemas/Nisn" }
        status: { $ref: "#/components/schemas/StudentStatus" }
        version: { $ref: "#/components/schemas/Version" }
    Student:
      allOf:
        - $ref: "#/components/schemas/StudentSummary"
        - type: object
          required: [birthDate, statusSince, createdAt]
          properties:
            birthDate: { $ref: "#/components/schemas/Date" }
            birthPlace: { type: string, maxLength: 100 }
            nikMasked: { $ref: "#/components/schemas/MaskedNik" }
            identityStatus: { $ref: "#/components/schemas/StudentIdentityStatus" }
            address: { type: string, maxLength: 500 }
            statusSince: { $ref: "#/components/schemas/Date" }
            originSchoolName: { $ref: "#/components/schemas/ShortText" }
            originNpsn: { $ref: "#/components/schemas/Npsn" }
            transferredFromUnitId: { $ref: "#/components/schemas/Id" }
            createdAt: { $ref: "#/components/schemas/Instant" }
    StudentNik:
      { type: object, required: [nik], properties: { nik: { $ref: "#/components/schemas/Nik" } } }
    PossibleDuplicateProblem: # RFC 9457 problem plus candidateIds
      type: object
      required: [type, title, status, candidateIds]
      properties:
        type: { type: string, const: "https://cendekia.app/problems/possible-duplicate" }
        title: { type: string, maxLength: 200 }
        status: { type: integer, const: 422 }
        candidateIds:
          { type: array, minItems: 1, maxItems: 5, items: { $ref: "#/components/schemas/Id" } }
    StatusEntry:
      type: object
      required: [id, event, toStatus, effectiveOn, createdAt]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        event:
          type: string
          enum: [registered, transferred_in, transferred_out, graduated, withdrawn, reinstated]
        fromStatus: { $ref: "#/components/schemas/StudentStatus" }
        toStatus: { $ref: "#/components/schemas/StudentStatus" }
        effectiveOn: { $ref: "#/components/schemas/Date" }
        withdrawalReason: { $ref: "#/components/schemas/WithdrawalReason" }
        destinationUnitId: { $ref: "#/components/schemas/Id" }
        destinationSchoolName: { $ref: "#/components/schemas/ShortText" }
        note: { $ref: "#/components/schemas/ShortText" }
        reversesEntryId: { $ref: "#/components/schemas/Id" }
        createdAt: { $ref: "#/components/schemas/Instant" }
    TransferOutRequest:
      type: object
      required: [effectiveOn, destination]
      properties:
        effectiveOn: { $ref: "#/components/schemas/Date" }
        destination:
          oneOf:
            - type: object
              required: [kind, unitId]
              properties:
                kind: { const: within_foundation }
                unitId: { $ref: "#/components/schemas/Id" }
            - type: object
              required: [kind, schoolName]
              properties:
                kind: { const: other_school }
                schoolName: { $ref: "#/components/schemas/PersonName" }
                npsn: { $ref: "#/components/schemas/Npsn" }
        note: { $ref: "#/components/schemas/ShortText" }
    GraduateRequest:
      {
        type: object,
        required: [effectiveOn],
        properties: { effectiveOn: { $ref: "#/components/schemas/Date" } },
      }
    WithdrawRequest:
      type: object
      required: [effectiveOn, reason]
      properties:
        effectiveOn: { $ref: "#/components/schemas/Date" }
        reason: { $ref: "#/components/schemas/WithdrawalReason" }
        note: { $ref: "#/components/schemas/ShortText" }
    ReinstateRequest:
      type: object
      required: [reason]
      properties:
        { reason: { type: string, minLength: 10, maxLength: 200, pattern: '^[^\x00-\x1f\x7f]+$' } }
    IncomingTransfer:
      type: object
      required: [id, sourceUnitId, status, effectiveOn, expiresAt, createdAt, version]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        sourceUnitId: { $ref: "#/components/schemas/Id" }
        status: { type: string, enum: [pending, accepted, declined, expired, cancelled] }
        effectiveOn: { $ref: "#/components/schemas/Date" }
        studentName: { $ref: "#/components/schemas/PersonName" } # while pending
        studentNisn: { $ref: "#/components/schemas/Nisn" }
        studentBirthDate: { $ref: "#/components/schemas/Date" } # getIncomingTransfer only
        guardianCount: { type: integer, format: int32, minimum: 0, maximum: 20 }
        acceptedStudentId: { $ref: "#/components/schemas/Id" }
        expiresAt: { $ref: "#/components/schemas/Instant" }
        createdAt: { $ref: "#/components/schemas/Instant" }
        version: { $ref: "#/components/schemas/Version" }
    AcceptTransferRequest:
      type: object
      required: [effectiveOn]
      properties:
        effectiveOn: { $ref: "#/components/schemas/Date" }
        nis: { $ref: "#/components/schemas/Nis" }
    DeclineTransferRequest:
      {
        type: object,
        required: [reason],
        properties: { reason: { $ref: "#/components/schemas/Reason" } },
      }

    # people: guardians
    Relationship: { type: string, enum: [father, mother, guardian, other] }
    PinStatus: { type: string, enum: [not_set, active, locked] }
    CreateGuardianRequest: # editable: fullName, nik, phone, email
      type: object
      required: [fullName, link]
      properties:
        fullName: { $ref: "#/components/schemas/PersonName" }
        nik: { $ref: "#/components/schemas/Nik" }
        phone: { $ref: "#/components/schemas/Phone" }
        email: { $ref: "#/components/schemas/Email" }
        link:
          type: object
          required: [studentId, relationship, isPrimary]
          properties:
            studentId: { $ref: "#/components/schemas/Id" }
            relationship: { $ref: "#/components/schemas/Relationship" }
            isPrimary: { type: boolean }
        acknowledgePossibleDuplicate: { type: boolean, default: false }
    GuardianSummary:
      type: object
      required: [id, fullName, linkedStudentCount, pinStatus, version]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        fullName: { $ref: "#/components/schemas/PersonName" }
        linkedStudentCount: { type: integer, format: int32, minimum: 0 } # active links in this unit
        pinStatus: { $ref: "#/components/schemas/PinStatus" }
        version: { $ref: "#/components/schemas/Version" }
    Guardian:
      allOf:
        - $ref: "#/components/schemas/GuardianSummary"
        - type: object
          required: [links]
          properties:
            nikMasked: { $ref: "#/components/schemas/MaskedNik" }
            identityStatus: { $ref: "#/components/schemas/StudentIdentityStatus" }
            phone: { $ref: "#/components/schemas/Phone" }
            email: { $ref: "#/components/schemas/Email" }
            pinLockedUntil: { $ref: "#/components/schemas/Instant" }
            links:
              { type: array, maxItems: 20, items: { $ref: "#/components/schemas/GuardianLink" } } # this unit
    GuardianMatchRequest: # exactly one key
      type: object
      minProperties: 1
      maxProperties: 1
      properties:
        nik: { $ref: "#/components/schemas/Nik" }
        phone: { $ref: "#/components/schemas/Phone" }
    GuardianMatchList:
      type: object
      required: [items]
      properties:
        items:
          type: array
          minItems: 1
          maxItems: 5
          items:
            type: object
            required: [matchToken, maskedName, linkedInThisUnit]
            properties:
              matchToken: { $ref: "#/components/schemas/MatchToken" }
              maskedName: { type: string, maxLength: 150, example: "S***i W*****o" }
              linkedInThisUnit: { type: boolean }
              guardianId: { $ref: "#/components/schemas/Id" } # only when linkedInThisUnit
    LinkGuardianRequest:
      type: object
      required: [relationship, isPrimary]
      oneOf: [{ required: [guardianId] }, { required: [matchToken] }]
      properties:
        guardianId: { $ref: "#/components/schemas/Id" }
        matchToken: { $ref: "#/components/schemas/MatchToken" }
        relationship: { $ref: "#/components/schemas/Relationship" }
        isPrimary: { type: boolean }
    GuardianAuthority:
      type: object
      additionalProperties: false
      required: [basis, evidenceRef, validFrom]
      properties:
        basis: { type: string, enum: [parental_authority, legal_guardianship] }
        evidenceRef:
          { type: string, format: uuid, description: Restricted reference to unit-held evidence. }
        validFrom: { $ref: "#/components/schemas/Date" }
        validUntil: { $ref: "#/components/schemas/Date", description: Exclusive end date. }
    UpdateGuardianLinkRequest:
      type: object
      additionalProperties: false
      minProperties: 1
      properties:
        relationship: { $ref: "#/components/schemas/Relationship" }
        isPrimary: { type: boolean }
        authority: { $ref: "#/components/schemas/GuardianAuthority" }
        revokeAuthority: { type: boolean, enum: [true] }
    GuardianLink: # editable: relationship, isPrimary
      type: object
      required: [id, guardianId, studentId, relationship, isPrimary, startedAt, version]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        guardianId: { $ref: "#/components/schemas/Id" }
        guardianName: { $ref: "#/components/schemas/PersonName" }
        studentId: { $ref: "#/components/schemas/Id" }
        studentName: { $ref: "#/components/schemas/PersonName" }
        relationship: { $ref: "#/components/schemas/Relationship" }
        isPrimary: { type: boolean }
        startedAt: { $ref: "#/components/schemas/Instant" }
        endedAt: { $ref: "#/components/schemas/Instant" }
        authorityStatus: { type: string, enum: [unverified, verified, expired, revoked] }
        authorityId: { $ref: "#/components/schemas/Id" }
        version: { $ref: "#/components/schemas/Version" }
    EndGuardianLinkRequest:
      {
        type: object,
        required: [reason],
        properties: { reason: { $ref: "#/components/schemas/Reason" } },
      }
    SetPinRequest:
      type: object
      required: [pin, pinConfirmation]
      properties:
        pin: { $ref: "#/components/schemas/Pin" }
        pinConfirmation: { $ref: "#/components/schemas/Pin" }
    ResetPinRequest:
      allOf:
        - $ref: "#/components/schemas/SetPinRequest"
        - type: object
          required: [identityCheck]
          properties: { identityCheck: { type: string, enum: [ktp, kk, known_in_person] } }
    PinState:
      type: object
      required: [guardianId, pinStatus]
      properties:
        guardianId: { $ref: "#/components/schemas/Id" }
        pinStatus: { $ref: "#/components/schemas/PinStatus" }
        setAt: { $ref: "#/components/schemas/Instant" }

    # people: staff
    Position:
      type: string
      enum:
        [
          principal,
          vice_principal,
          teacher,
          treasurer,
          administration,
          operator,
          counselor,
          librarian,
          support,
          other,
        ]
    StaffIdentifierCheck:
      type: object
      additionalProperties: false
      required: [kind, source, checkedOn, result]
      properties:
        kind: { type: string, enum: [nip, nuptk] }
        source: { type: string, enum: [bkn, education_authority] }
        checkedOn: { $ref: "#/components/schemas/Date" }
        result: { type: string, enum: [confirmed, conflict] }
    CreateStaffRequest: # editable: every field except assignment
      type: object
      required: [fullName, gender, assignment]
      properties:
        identifierChecks:
          { type: array, maxItems: 2, items: { $ref: "#/components/schemas/StaffIdentifierCheck" } }
        fullName: { $ref: "#/components/schemas/PersonName" }
        gender: { $ref: "#/components/schemas/Gender" }
        nik: { $ref: "#/components/schemas/Nik" }
        nip: { $ref: "#/components/schemas/Nip" }
        nuptk: { $ref: "#/components/schemas/Nuptk" }
        email: { $ref: "#/components/schemas/Email" }
        phone: { $ref: "#/components/schemas/Phone" }
        assignment:
          type: object
          required: [position, startsOn]
          properties:
            position: { $ref: "#/components/schemas/Position" }
            startsOn: { $ref: "#/components/schemas/Date" }
    StaffAssignment: # editable: position
      type: object
      required: [id, staffId, position, startsOn, version]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        staffId: { $ref: "#/components/schemas/Id" }
        position: { $ref: "#/components/schemas/Position" }
        startsOn: { $ref: "#/components/schemas/Date" }
        endsOn: { $ref: "#/components/schemas/Date" }
        version: { $ref: "#/components/schemas/Version" }
    StaffSummary:
      type: object
      required: [id, fullName, gender, positions, version]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        fullName: { $ref: "#/components/schemas/PersonName" }
        gender: { $ref: "#/components/schemas/Gender" }
        nip: { $ref: "#/components/schemas/Nip" }
        nuptk: { $ref: "#/components/schemas/Nuptk" }
        positions: { type: array, maxItems: 10, items: { $ref: "#/components/schemas/Position" } } # this unit
        version: { $ref: "#/components/schemas/Version" }
    Staff:
      allOf:
        - $ref: "#/components/schemas/StaffSummary"
        - type: object
          required: [assignments]
          properties:
            nikMasked: { $ref: "#/components/schemas/MaskedNik" }
            identityStatus: { $ref: "#/components/schemas/StudentIdentityStatus" }
            email: { $ref: "#/components/schemas/Email" }
            phone: { $ref: "#/components/schemas/Phone" }
            assignments:
              { type: array, maxItems: 50, items: { $ref: "#/components/schemas/StaffAssignment" } }
    StaffMatchRequest: # exactly one key
      type: object
      minProperties: 1
      maxProperties: 1
      properties:
        nik: { $ref: "#/components/schemas/Nik" }
        nip: { $ref: "#/components/schemas/Nip" }
        nuptk: { $ref: "#/components/schemas/Nuptk" }
        email: { $ref: "#/components/schemas/Email" }
    StaffMatch:
      type: object
      required: [matchToken, maskedName, assignedInThisUnit]
      properties:
        matchToken: { $ref: "#/components/schemas/MatchToken" }
        maskedName: { type: string, maxLength: 150 }
        assignedInThisUnit: { type: boolean }
    CreateStaffAssignmentRequest:
      type: object
      required: [position, startsOn]
      oneOf: [{ required: [staffId] }, { required: [matchToken] }]
      properties:
        staffId: { $ref: "#/components/schemas/Id" }
        matchToken: { $ref: "#/components/schemas/MatchToken" }
        position: { $ref: "#/components/schemas/Position" }
        startsOn: { $ref: "#/components/schemas/Date" }
    EndStaffAssignmentRequest:
      {
        type: object,
        required: [endsOn],
        properties: { endsOn: { $ref: "#/components/schemas/Date" } },
      }
```

The existing `updateGuardianLink` operation accepts `UpdateGuardianLinkRequest`, with either `authority` or
`revokeAuthority`. Only authorised unit operators see authority status and references or attest and revoke legal authority. A console support grant cannot attest or revoke authority. On student create and
update, `identityChecks` accepts up to three `StudentIdentityCheck` entries, one per kind. A check can confirm the
value in the same request or a pending candidate on that student. Its source must match the kind and its check date
may be no later than today. Student detail includes `identityStatus` for authorised operators. The student PATCH schema accepts the same `identityChecks` field.

### Errors

| Code                              | Status | Title (shown to users)                                  | When                        |
| --------------------------------- | ------ | ------------------------------------------------------- | --------------------------- |
| `school-year-overlap`             | 422    | Tanggal tahun ajaran bertumpuk dengan tahun ajaran lain | FR-002, FR-005              |
| `semester-dates-invalid`          | 422    | Tanggal semester tidak valid                            | FR-002, FR-005              |
| `active-year-exists`              | 409    | Sudah ada tahun ajaran aktif                            | FR-003                      |
| `school-year-closed`              | 409    | Tahun ajaran sudah ditutup                              | FR-009, activate            |
| `enrolments-outside-dates`        | 409    | Ada penempatan siswa di luar tanggal baru               | FR-005                      |
| `no-current-semester`             | 404    | Belum ada semester berjalan                             | FR-004                      |
| `grade-levels-exist`              | 409    | Tingkat kelas sudah dibuat                              | FR-006                      |
| `grade-level-name-taken`          | 409    | Nama tingkat kelas sudah dipakai                        | FR-007                      |
| `grade-level-in-use`              | 409    | Tingkat kelas masih dipakai rombel                      | FR-007                      |
| `grade-level-archived`            | 409    | Tingkat kelas sudah diarsipkan                          | FR-009                      |
| `class-group-name-taken`          | 409    | Nama rombel sudah dipakai di tahun ajaran ini           | FR-009                      |
| `class-group-archived`            | 409    | Rombel sudah diarsipkan                                 | FR-015, FR-016              |
| `class-group-not-empty`           | 409    | Rombel masih berisi siswa                               | FR-012                      |
| `class-group-wrong-year`          | 422    | Rombel bukan dari tahun ajaran semester ini             | FR-015, FR-016              |
| `staff-not-assignable`            | 422    | Pegawai tidak bertugas di unit ini                      | FR-009                      |
| `homeroom-date-invalid`           | 422    | Tanggal mulai wali kelas tidak valid                    | FR-011                      |
| `student-not-active`              | 409    | Siswa tidak aktif                                       | FR-015                      |
| `student-already-enrolled`        | 409    | Siswa sudah punya rombel di semester ini                | FR-015                      |
| `effective-date-outside-semester` | 422    | Tanggal di luar semester                                | FR-015, FR-016              |
| `placement-date-invalid`          | 422    | Tanggal pindah rombel harus setelah penempatan terakhir | FR-016                      |
| `enrolment-ended`                 | 409    | Penempatan siswa sudah berakhir                         | move or cancel an ended one |
| `duplicate-nisn`                  | 409    | NISN sudah dipakai siswa lain di unit ini               | FR-024                      |
| `duplicate-nis`                   | 409    | NIS sudah dipakai siswa lain di unit ini                | FR-024                      |
| `possible-duplicate`              | 422    | Mungkin siswa ini sudah terdaftar                       | FR-025                      |
| `student-quota-exceeded`          | 422    | Kuota siswa yayasan sudah penuh, hubungi dukungan       | FR-027                      |
| `student-read-only`               | 409    | Data siswa ini hanya bisa dilihat                       | BR-003                      |
| `destination-unit-invalid`        | 422    | Unit tujuan tidak valid                                 | FR-030                      |
| `student-not-reinstatable`        | 409    | Siswa ini masih aktif                                   | FR-035                      |
| `transfer-already-accepted`       | 409    | Siswa sudah diterima di unit tujuan                     | FR-035                      |
| `transfer-not-pending`            | 409    | Mutasi ini sudah diproses                               | FR-031, FR-032              |
| `guardian-exists`                 | 409    | Wali dengan NIK ini sudah terdaftar di yayasan          | FR-039                      |
| `possible-duplicate-guardian`     | 422    | Nomor HP ini sudah dipakai wali lain                    | FR-039                      |
| `no-guardian-match`               | 404    | Wali tidak ditemukan                                    | FR-040                      |
| `guardian-already-linked`         | 409    | Wali sudah terhubung dengan siswa ini                   | FR-041                      |
| `match-token-invalid`             | 422    | Hasil pencarian sudah kedaluwarsa, cari ulang           | FR-041, FR-054              |
| `link-ended`                      | 409    | Hubungan wali sudah diakhiri                            | change an ended link        |
| `pin-already-set`                 | 409    | Wali sudah punya PIN, gunakan reset PIN                 | FR-046                      |
| `pin-not-set`                     | 409    | Wali belum punya PIN                                    | reset without a PIN         |
| `pin-mismatch`                    | 422    | Kedua PIN tidak sama                                    | FR-046, FR-050              |
| `pin-too-simple`                  | 422    | PIN terlalu mudah ditebak                               | FR-046, FR-050              |
| `staff-exists`                    | 409    | Pegawai ini sudah terdaftar di yayasan                  | FR-053                      |
| `no-staff-match`                  | 404    | Pegawai tidak ditemukan                                 | FR-054                      |
| `assignment-exists`               | 409    | Pegawai sudah punya jabatan ini di unit ini             | FR-055                      |
| `assignment-ended`                | 409    | Tugas pegawai sudah berakhir                            | change an ended assignment  |
| `audit-unavailable`               | 503    | Data belum bisa ditampilkan, coba lagi                  | FR-057                      |

### Events

Payloads carry IDs only. Consumers record each handled event once (inbox).

| Event                           | Published when                            | Payload                  | Consumers                                                      |
| ------------------------------- | ----------------------------------------- | ------------------------ | -------------------------------------------------------------- |
| `people.student_created`        | Created, imported or accepted by transfer | `StudentCreatedV1`       | search (0027)                                                  |
| `people.student_transferred`    | Transfer out; transfer in accepted        | `StudentTransferredV1`   | roster (FR-018), finance (0013, 0029)                          |
| `people.student_status_changed` | Graduated, withdrawn, reinstated          | `StudentStatusChangedV1` | roster (FR-018, FR-019), finance (0013, 0029)                  |
| `people.guardian_linked`        | Link created or primary moved             | `GuardianLinkChangedV1`  | none in the Pilot                                              |
| `people.guardian_unlinked`      | Link ended                                | `GuardianLinkChangedV1`  | finance (0013: pending approvals)                              |
| `people.guardian_pin_locked`    | FR-049                                    | `GuardianPinLockedV1`    | notify (0015: unit operators)                                  |
| `people.guardian_pin_reset`     | FR-050                                    | `GuardianPinResetV1`     | guardian notice deferred until a guardian channel is available |
| `people.staff_assignment_ended` | FR-055                                    | `StaffAssignmentEndedV1` | roster (FR-013), access (0005)                                 |
| `roster.enrolment_changed`      | FR-014, FR-016–FR-019                     | `EnrolmentChangedV1`     | access (0005 cache), finance (0001, 0013)                      |
| `roster.homeroom_assigned`      | FR-010, FR-013                            | `HomeroomAssignedV1`     | access (0005 relation cache), notify (0015)                    |

```yaml
components:
  schemas:
    StudentCreatedV1:
      required: [student_id, unit_id, foundation_id, admission, occurred_on]
      properties:
        student_id: { format: uuid }
        unit_id: { format: uuid }
        foundation_id: { format: uuid }
        admission: { enum: [new, transfer_in, transfer_within_foundation, import] }
        source_student_id: { format: uuid } # transfer within the foundation
        occurred_on: { format: date }
    StudentTransferredV1:
      required: [student_id, unit_id, foundation_id, direction, effective_on, status_entry_id]
      properties:
        student_id: { format: uuid }
        unit_id: { format: uuid }
        foundation_id: { format: uuid }
        direction: { enum: [out, in] }
        effective_on: { format: date }
        status_entry_id: { format: uuid }
        counterpart_unit_id: { format: uuid } # within the foundation
        counterpart_student_id: { format: uuid }
    StudentStatusChangedV1:
      required: [student_id, unit_id, event, from_status, to_status, effective_on, status_entry_id]
      properties:
        student_id: { format: uuid }
        unit_id: { format: uuid }
        event: { enum: [graduated, withdrawn, reinstated] }
        from_status: { enum: [active, transferred_out, graduated, withdrawn] }
        to_status: { enum: [active, transferred_out, graduated, withdrawn] }
        effective_on: { format: date }
        status_entry_id: { format: uuid }
        reverses_entry_id: { format: uuid }
    GuardianLinkChangedV1:
      required: [link_id, guardian_id, student_id, unit_id, is_primary, active]
      properties:
        link_id: { format: uuid }
        guardian_id: { format: uuid }
        student_id: { format: uuid }
        unit_id: { format: uuid }
        is_primary: { type: boolean }
        active: { type: boolean }
    GuardianPinLockedV1:
      required: [guardian_id, unit_id, locked_until]
      properties:
        {
          guardian_id: { format: uuid },
          unit_id: { format: uuid },
          locked_until: { format: date-time },
        }
    GuardianPinResetV1:
      required: [guardian_id, unit_id, identity_check]
      properties:
        guardian_id: { format: uuid }
        unit_id: { format: uuid }
        identity_check: { enum: [ktp, kk, known_in_person] }
    StaffAssignmentEndedV1:
      required: [assignment_id, staff_id, unit_id, position, ends_on, active_assignments_left]
      properties:
        assignment_id: { format: uuid }
        staff_id: { format: uuid }
        unit_id: { format: uuid }
        position: { type: string, maxLength: 30 }
        ends_on: { format: date }
        active_assignments_left: { type: integer, format: int32, minimum: 0 }
    EnrolmentChangedV1:
      required: [enrolment_id, student_id, unit_id, semester_id, change, effective_on]
      properties:
        enrolment_id: { format: uuid }
        student_id: { format: uuid }
        unit_id: { format: uuid }
        semester_id: { format: uuid }
        change: { enum: [enrolled, moved, ended, reopened] }
        reason: { enum: [transferred_out, graduated, withdrawn, entered_in_error] } # present when change is ended
        from_class_group_id: { format: uuid }
        to_class_group_id: { format: uuid }
        effective_on: { format: date }
    HomeroomAssignedV1:
      required: [class_group_id, unit_id, effective_from]
      properties:
        class_group_id: { format: uuid }
        unit_id: { format: uuid }
        staff_id: { format: uuid } # absent when cleared
        previous_staff_id: { format: uuid }
        effective_from: { format: date }
```

All payload fields with `format` are strings.

Consumed with `event.Once`: `notify.email_bounced` (0015) updates the scoped staff record’s delivery flag.

### Module contracts

`people` (shared names kept; the rest are additions):

```go
type StudentID value.ID
type GuardianID value.ID
type StaffID value.ID

var (
	ErrNotFound  = errors.New("people: not found") // absent or in another unit
	ErrPINNotSet = errors.New("people: PIN not set")
)

type StudentInfo struct {
	ID                 StudentID
	UnitID, FoundationID value.ID
	FullName, NIS, NISN string // NIS and NISN empty when absent
	Status             string // active | transferred_out | graduated | withdrawn
	StatusSince        value.Date
}
type GuardianInfo struct {
	PersonID     value.ID // stable across staff and guardian records
	ID           GuardianID
	FullName     string
	Relationship string // father | mother | guardian | other
	IsPrimary    bool
	PINStatus    string // not_set | active | locked
}
type StaffInfo struct {
	PersonID  value.ID
	Email     string // staff notification address
	ID        StaffID
	FullName  string
	Positions []string // active in the caller's unit on the date
}
type Purpose string // why a PIN is checked: "finance.deduction", "finance.withdrawal"; "finance.payout" from v0.5.0 (0029)

type ErrPINIncorrect struct{ AttemptsLeft int32 } // implements error; a wrong PIN
type ErrPINLocked struct{ Until time.Time }       // implements error; locked until Until

type Service interface {
	Student(ctx context.Context, id StudentID) (StudentInfo, error)
	StudentsByIDs(ctx context.Context, ids []StudentID) ([]StudentInfo, error) // at most 500
	Guardian(ctx context.Context, id GuardianID) (GuardianInfo, error) // active link in the scoped unit required
	// GuardianAuthority returns the currently verified authority version for the scoped child.
	GuardianAuthority(ctx context.Context, student StudentID, guardian GuardianID, on value.Date) (authorityID value.ID, validFrom value.Date, validUntil *value.Date, err error)
	GuardiansOf(ctx context.Context, id StudentID) ([]GuardianInfo, error)     // active links
	VerifyGuardianPIN(ctx context.Context, id GuardianID, pin string) error
	VerifyGuardianPINFor(ctx context.Context, id GuardianID, pin string, p Purpose) error
	Staff(ctx context.Context, id StaffID, on value.Date) (StaffInfo, error)
	StaffAssignable(ctx context.Context, id StaffID, on value.Date) error
	ActiveStudentsInFoundation(ctx context.Context, foundation value.ID) (int32, error)
	// Import (0008): inside the importer's transaction, same rules as the operations, one outcome per row.
	ImportStaff(ctx context.Context, tx pgx.Tx, rows []StaffRow) ([]RowOutcome, error)
	ImportStudents(ctx context.Context, tx pgx.Tx, rows []StudentRow) ([]RowOutcome, error)
	ImportGuardians(ctx context.Context, tx pgx.Tx, rows []GuardianRow) ([]RowOutcome, error)
	CompletenessCounts(ctx context.Context) (Completeness, error)
}
```

`VerifyGuardianPIN` uses purpose `unspecified`. Both verify functions use the same six-digit guardian credential, including when used at the teller desk. Five consecutive failures lock verification for 30 minutes across units (FR-049). Both return `ErrNotFound` when the guardian has no
active link in the scope's unit and commit the attempt even if the caller's transaction rolls back. `RowOutcome` is
row number, action (`created | updated | unchanged | rejected`), record ID and issues (column, code, severity,
Indonesian message); the row structs follow 0008's template columns; `Completeness` holds the counts 0008 reports.

`roster`:

```go
type SchoolYearID value.ID
type SemesterID value.ID
type GradeLevelID value.ID
type ClassGroupID value.ID

var ErrNotFound = errors.New("roster: not found")
var ErrNoCurrentSemester = errors.New("roster: no current semester")

type SemesterInfo struct {
	ID               SemesterID
	SchoolYearID     SchoolYearID
	SchoolYearName   string // "2026/2027"
	Number           int32  // 1 or 2
	StartsOn, EndsOn value.Date
}

type Service interface {
	ClassGroupOf(ctx context.Context, s people.StudentID, on value.Date) (ClassGroupID, error)
	StudentsIn(ctx context.Context, c ClassGroupID, on value.Date) ([]people.StudentID, error)
	EnrolledStudents(ctx context.Context, on value.Date) ([]people.StudentID, error) // active enrolments in the scoped unit (0001/FR-001)
	HomeroomOf(ctx context.Context, c ClassGroupID, on value.Date) (people.StaffID, error)
	CurrentSemester(ctx context.Context, on value.Date) (SemesterInfo, error)
	ClassGroupsLedBy(ctx context.Context, s people.StaffID, on value.Date) ([]ClassGroupID, error)
	// Import (0008).
	ImportClassGroups(ctx context.Context, tx pgx.Tx, rows []ClassGroupRow) ([]people.RowOutcome, error)
	ImportPlacements(ctx context.Context, tx pgx.Tx, rows []PlacementRow) ([]people.RowOutcome, error)
	PlacementCompleteness(ctx context.Context, s SemesterID) (placed, active int32, err error)
}
```

`roster` requires `people`; `people` never requires `roster`. `access.ClassGroupsOf` (0005) answers from
`roster.ClassGroupsLedBy`. Consumed: `org.Unit`, `org.UnitsOfFoundation` (level, foundation, FR-006, FR-030);
`access.Can`; `audit.Record`, `audit.RecordRead`; `entitlement.Check(ctx, "core", write)`; from v0.3.0, `entitlement.StudentCap(ctx, FoundationID, on)` for quota display
and `entitlement.CheckStudentQuota(ctx, active, adding, on)` for admissions under the foundation lock.

### Later-release module contracts

These contracts are later releases and are not part of Pilot approval.

Each declaration applies starting with the indicated release and remains subject to that release’s activation and scope checks.

#### Release v0.3.0, for 0017

**Operator staff and planned years.** `CreateSignupOperatorStaff(ctx context.Context, tx pgx.Tx, in SignupOperatorStaff) (people.StaffID, error)`
and `CreateSignupSchoolYears(ctx context.Context, tx pgx.Tx, in []SignupPlannedYear) error`.
Create one genuine authorised staff record with assignments to the new units and planned school-year date
ranges with two semesters per unit. Preserve the school level mapping, validation and starter permissions.
No synthetic student enters the live tenant.

#### Release v0.3.0, for 0018

**Historical student-day counts.** `ActiveStudentCountOn(ctx context.Context, unit org.UnitID, on value.Date) (ActiveStudentDayCount, error)`.
This returns count, rule revision, source watermark/known-as-at cutoff and completeness for a scoped end-of-day
active roster. Define historical status, inclusion, overlap and backdated-correction evidence in people. Return
aggregate and exception counts only. The existing current foundation count and cap enforcement stay unchanged.

#### Release v0.3.0, for 0019

**Transaction-bound fee roster.** `FeeYear(ctx context.Context, tx pgx.Tx, yearID SchoolYearID) (FeeYearInfo, error)` and
`FeeRosterSnapshot(ctx context.Context, tx pgx.Tx, yearID SchoolYearID, on value.Date, ids []people.StudentID) ([]FeePlacement, error)`.
`FeeYearInfo` has `ID SchoolYearID`, `StartsOn, EndsOn value.Date`, `Semesters [2]SemesterInfo`,
`Revision int32`, `Status string` (`planned`, `active`, `closed`). Each `FeePlacement` carries
`StudentID people.StudentID`, `Active bool`, `AdmissionKind string` (`first_admission`, `returning`, `unknown`),
`AdmissionYearID SchoolYearID`, `Revision int64`. An absent scoped student is `roster.ErrNotFound`. Check
placement/status on the eligibility day and rule out an effective exit on or before that day. Protect the snapshot
from concurrent placement and status changes until the write commits. Up to 200 pupils, order by ID.

#### Release v0.3.0, for 0021

**People and roster exit sources.** Register dedicated `export.Source` datasets for
full permitted history, identifiers, placements and relations under the new snapshot scope, with disposition
implementations for the governed cohorts. The existing list exports retain their permissions and masking.

#### Release v0.4.0, for 0022

**Attendance roster facts.**

```go
AttendanceClassGroups(ctx context.Context, from, through value.Date) ([]ClassGroupID, error)
LockAttendanceFacts(ctx context.Context, tx pgx.Tx, class ClassGroupID, on value.Date) (revision int64, err error)
```

Enumerate scoped live classes over at most one school year and use the existing dated `StudentsIn` reader. Class/day facts cover effective placement and staff authority. Writers hold the same lock through commit and acquire multiple keys in sorted order. Read-only snapshots retry if the roster watermark changes.

#### Release v0.4.0, for 0023

**School audience and homeroom assignment.**

```go
StudentsForSchoolAudience(ctx context.Context, on value.Date, after people.StudentID, limit int32) ([]people.StudentID, error)
HomeroomAssignment(ctx context.Context, c roster.ClassGroupID, on value.Date) (assignmentID value.ID, staffID people.StaffID, err error)
```

Enumerate active enrolled students only, ascending by StudentID. The limit is 1–500, with zero after on page one. The assignment ID identifies one dated homeroom assignment entry. Publication reads one consistent tenant snapshot.

#### Release v0.4.0, for 0024

**Admission identity and provenance.** `AdmissionIdentity(ctx context.Context, tx pgx.Tx, in AdmissionIdentityInput) (AdmissionIdentity, error)`
acquires the normal unit/foundation quota and candidate match fences. Inputs are verified civil/education
identity evidence references and minimum person fields. Output is `new`, `resolve_existing` or
`needs_review`, with scoped existing IDs only. No automatic merge or overwrite. Owners use the stored
conversion key and pass approved transient import rows in the same transaction.
`RecordAdmissionProvenance(ctx context.Context, tx pgx.Tx, in AdmissionProvenance) error`
preserves stable application attribution, verified NISN source, check date, reviewer, qualifying guardian
link/authority and admission kind on canonical records; no raw document copies.
`AdmissionExportIdentity(ctx context.Context, ids []StudentID) ([]AdmissionExportIdentity, error)` returns
owner-approved birth dates and NISN review state for at most 500 authorised converted IDs, so exports
remain valid after applicant-only files expire. `AdmissionIdentityInput` and
`AdmissionProvenance` are owner types, with the field meanings and recheck rules below.

**Admission placement.** `ValidateAdmissionPlacement(ctx context.Context, tx pgx.Tx, in AdmissionPlacement) error`
checks scoped year, semester, grade, effective date, class capacity and an approved placement before the
unchanged import writes run. It serialises class capacity and conflicting placement decisions. A planned
semester is only eligible if owner policy already permits scoped initial placement; otherwise leave the seat
accepted and await opening of that semester.

#### Release v0.4.0, for 0025

**Guardian child enumeration and authority guard.**

```go
ChildIDsOfGuardian(ctx context.Context, guardian people.GuardianID, after *people.StudentID, limit int32) ([]people.StudentID, error)
LockGuardianAuthority(ctx context.Context, tx pgx.Tx, student people.StudentID, guardian people.GuardianID, on value.Date) (value.ID, *value.Date, error)
```

Enumerate current scoped links using a child-ID keyset. The returned cursor position is the last examined ID, including a subsequently filtered candidate. Recheck and lock the current authority version for pairing and debit writes. Return only scoped identifiers and authority facts.

#### Release v0.4.0, for 0027

**People and roster record search.**

```go
SearchRecords(ctx context.Context, q SearchQuery) ([]Hit, error)
```

Register a source for each of `student`, `guardian` and `staff`. Apply current scope, active guardian links and owner masking before limiting. Resolve placements in the selected academic period through roster. Implement the exact 0027 provider interface and register at composition using the `kernel/discovery` types defined in 0027.

#### Release v0.5.0, for 0028

**Rollover cohort, staff and graduations.** `RolloverCohort(ctx context.Context, tx pgx.Tx, from, through value.Date, ids []StudentID) ([]RolloverStatus, error)`
returns the active population at `through` union requested IDs with source placements, including scoped
status history revisions and effective dates. IDs from any other unit fail closed. Pagination of the full
population, if needed, stays inside the people owner rather than mixing read snapshots. The result includes
stable student ID, current and cutoff status and qualifying status-entry IDs, but no personal strings.
`RolloverStaffAssignable(ctx context.Context, tx pgx.Tx, id StaffID, on value.Date) error` validates the target
effective authority under the same unit's mutation fence.
`ApplyRolloverGraduations(ctx context.Context, tx pgx.Tx, items []RolloverGraduation) ([]RolloverGraduated, error)`
appends normal graduation status entries and publishes the 0007 event in the caller's transaction.
Each input carries `StudentID`, plan and decision IDs, effective date, expected status revision and the
principal's verified decision reference. Each result gives the student and durable status-entry ID.
People consumes primitive IDs and its own types and does not import roster. Compare-and-set current status,
and refuse invalid historical transitions. Owner writes affecting the captured source population and staff
eligibility participate in the same unit fence so an admitted, transferred or reassigned record cannot evade the
recheck.

**Roster mutation fence.** Existing year/semester/class operations, imports and enrolment or
homeroom projection writers use the 0028 `SchoolYearWriteGuard`. Establish the unit mutation fence for
competing structural changes. Ordinary activation shall reject a year reserved by an open rollover.

## Data

Unless a table says otherwise it has `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`, `ENABLE` and `FORCE ROW
LEVEL SECURITY`, the ADR 0006 tenant policy, a grant to `cendekia_app`, and (if mutable) `version`, `created_at`,
`updated_at`. Each module has `idempotency` and `outbox`. Roster has `inbox`. All three use the complete module-local layouts in 0001 Data. No table references another
module's schema. Append-only tables are granted `SELECT, INSERT` only; the rest `SELECT, INSERT, UPDATE`.

### roster

```sql
CREATE TABLE school_year (id uuid PRIMARY KEY, unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
  name text NOT NULL CHECK (name ~ '^\d{4}/\d{4}$'), starts_on date NOT NULL,
  ends_on date NOT NULL CHECK (ends_on > starts_on),
  status text NOT NULL DEFAULT 'planned' CHECK (status IN ('planned','active','closed')),
  version int NOT NULL DEFAULT 1, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (unit_id, name));
CREATE UNIQUE INDEX school_year_one_active ON school_year (unit_id) WHERE status = 'active';   -- BR-008

CREATE TABLE semester (id uuid PRIMARY KEY, unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
  school_year_id uuid NOT NULL REFERENCES school_year (id), number smallint NOT NULL CHECK (number IN (1, 2)),
  starts_on date NOT NULL, ends_on date NOT NULL CHECK (ends_on >= starts_on), version int NOT NULL DEFAULT 1, ...,
  UNIQUE (school_year_id, number));

CREATE TABLE grade_level (id uuid PRIMARY KEY, unit_id ...,
  code text NOT NULL CHECK (code ~ '^[a-z0-9_]{1,20}$'), name text NOT NULL CHECK (length(name) BETWEEN 1 AND 50),
  position smallint NOT NULL CHECK (position BETWEEN 1 AND 99), archived_at timestamptz, version ...,
  UNIQUE (unit_id, code));
CREATE UNIQUE INDEX grade_level_name ON grade_level (unit_id, lower(name)) WHERE archived_at IS NULL;

CREATE TABLE class_group (id uuid PRIMARY KEY, unit_id ...,
  school_year_id uuid NOT NULL REFERENCES school_year (id), grade_level_id uuid NOT NULL REFERENCES grade_level (id),
  name text NOT NULL CHECK (length(name) BETWEEN 1 AND 50), name_key text NOT NULL,   -- trimmed, case-folded
  capacity smallint CHECK (capacity BETWEEN 1 AND 100), archived_at timestamptz, version ...,
  UNIQUE (unit_id, school_year_id, name_key));

CREATE TABLE homeroom_assignment (id uuid PRIMARY KEY, unit_id ...,            -- append-only
  class_group_id uuid NOT NULL REFERENCES class_group (id), staff_id uuid,   -- NULL = cleared
  effective_from date NOT NULL, reason text NOT NULL CHECK (reason IN ('assigned','staff_left')),
  recorded_by text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
  CHECK ((staff_id IS NULL) = (reason = 'staff_left')));
CREATE INDEX homeroom_class_idx ON homeroom_assignment (class_group_id, effective_from DESC, created_at DESC);
CREATE INDEX homeroom_staff_idx ON homeroom_assignment (staff_id, effective_from DESC);

CREATE TABLE enrolment (id uuid PRIMARY KEY, unit_id ...,
  student_id uuid NOT NULL, semester_id uuid NOT NULL REFERENCES semester (id),
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','ended')), ended_on date,
  end_reason text CHECK (end_reason IN ('transferred_out','graduated','withdrawn','entered_in_error')),
  ended_by_entry_id uuid, version ...,
  UNIQUE (unit_id, student_id, semester_id),                                  -- BR-001
  CHECK ((status = 'ended') = (ended_on IS NOT NULL AND end_reason IS NOT NULL)));

CREATE TABLE placement (id uuid PRIMARY KEY, unit_id ...,                       -- append-only
  enrolment_id uuid NOT NULL REFERENCES enrolment (id), class_group_id uuid NOT NULL REFERENCES class_group (id),
  effective_from date NOT NULL, recorded_by text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (enrolment_id, effective_from));                                     -- BR-001
CREATE INDEX placement_class_idx ON placement (class_group_id, effective_from);
```

Overlapping years (FR-002) are checked by the use case under a per-unit transaction lock, proven by a concurrent test.

### people

```sql
CREATE TABLE student (id uuid PRIMARY KEY, unit_id ...,
  foundation_id uuid NOT NULL,                       -- from org.Unit, never from the request
  full_name text NOT NULL CHECK (length(full_name) BETWEEN 1 AND 150), name_key text NOT NULL,
  gender text NOT NULL CHECK (gender IN ('male','female')), birth_date date NOT NULL,
  birth_place text CHECK (length(birth_place) <= 100),
  nis text CHECK (nis ~ '^[0-9A-Za-z./-]{1,20}$'), nisn text CHECK (nisn ~ '^[0-9]{10}$'), nik_ciphertext bytea, nik_key_version smallint, nik_digest bytea, nik_last_four text CHECK (nik_last_four ~ '^[0-9]{4}$'),
  address text CHECK (length(address) <= 500),
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','transferred_out','graduated','withdrawn')),
  status_since date NOT NULL, origin_school_name text CHECK (length(origin_school_name) <= 200),
  origin_npsn text CHECK (origin_npsn ~ '^[0-9A-Z]{8}$'), source_student_id uuid, source_unit_id uuid, version ...,
  UNIQUE (unit_id, nisn), UNIQUE (unit_id, nis), UNIQUE (id, unit_id), UNIQUE (id, foundation_id));
CREATE INDEX student_nik_lookup ON student (unit_id, nik_digest) WHERE nik_digest IS NOT NULL;
CREATE INDEX student_name_idx ON student (unit_id, name_key, id);
CREATE INDEX student_dup_idx ON student (unit_id, name_key, birth_date);
CREATE INDEX student_active_idx ON student (foundation_id) WHERE status = 'active';

CREATE TABLE student_status_entry (id uuid PRIMARY KEY, unit_id ...,           -- append-only
  student_id uuid NOT NULL, FOREIGN KEY (student_id, unit_id) REFERENCES student (id, unit_id),
  event text NOT NULL CHECK (event IN ('registered','transferred_in','transferred_out','graduated','withdrawn','reinstated')),
  from_status text, to_status text NOT NULL, effective_on date NOT NULL,
  withdrawal_reason text CHECK (withdrawal_reason IN ('moved_away','dropped_out','deceased','other')),
  destination_unit_id uuid, destination_school_name text, destination_npsn text, note text CHECK (length(note) <= 200),
  reverses_entry_id uuid REFERENCES student_status_entry (id), recorded_by text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now());

-- unit_id is the source. Extra policy transfer_offer_destination: SELECT where destination_unit_id is the current or
-- a readable unit; UPDATE (USING and WITH CHECK) where destination_unit_id is the current unit.
CREATE TABLE transfer_offer (id uuid PRIMARY KEY, unit_id ...,
  destination_unit_id uuid NOT NULL CHECK (destination_unit_id <> unit_id), foundation_id uuid NOT NULL,
  source_student_id uuid NOT NULL,
  FOREIGN KEY (source_student_id, foundation_id) REFERENCES student (id, foundation_id),
  status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','accepted','declined','expired','cancelled')),
  effective_on date NOT NULL, snapshot jsonb, accepted_student_id uuid, decline_reason text,
  expires_at timestamptz NOT NULL, decided_at timestamptz, version ...,
  CHECK ((status = 'pending') = (snapshot IS NOT NULL)));

-- Foundation-level identity; unit_id is the registering unit. Extra policy guardian_linked: SELECT where an active
-- guardian_link exists in the current or a readable unit; UPDATE where one exists in the current unit.
CREATE TABLE guardian (id uuid PRIMARY KEY, unit_id ..., foundation_id uuid NOT NULL,
  full_name text NOT NULL CHECK (length(full_name) BETWEEN 1 AND 150), name_key text NOT NULL,
  nik_ciphertext bytea, nik_key_version smallint, nik_digest bytea, phone text CHECK (phone ~ '^\+62[1-9]\d{7,11}$'),
  phone_digest bytea, email text CHECK (length(email) <= 254), version ...,
  UNIQUE (id, foundation_id), CHECK ((nik_ciphertext IS NULL) = (nik_digest IS NULL)));
CREATE UNIQUE INDEX guardian_nik ON guardian (foundation_id, nik_digest) WHERE nik_digest IS NOT NULL;
CREATE INDEX guardian_phone ON guardian (foundation_id, phone_digest) WHERE phone_digest IS NOT NULL;

CREATE TABLE guardian_link (id uuid PRIMARY KEY, unit_id ..., foundation_id uuid NOT NULL,
  student_id uuid NOT NULL, guardian_id uuid NOT NULL,
  FOREIGN KEY (student_id, unit_id) REFERENCES student (id, unit_id),
  FOREIGN KEY (student_id, foundation_id) REFERENCES student (id, foundation_id),     -- BR-005
  FOREIGN KEY (guardian_id, foundation_id) REFERENCES guardian (id, foundation_id),   -- BR-005
  relationship text NOT NULL CHECK (relationship IN ('father','mother','guardian','other')),
  is_primary boolean NOT NULL DEFAULT false, started_at timestamptz NOT NULL DEFAULT now(),
  ended_at timestamptz, end_reason text, version ...);
CREATE UNIQUE INDEX guardian_link_active ON guardian_link (student_id, guardian_id) WHERE ended_at IS NULL;
CREATE UNIQUE INDEX guardian_link_primary ON guardian_link (student_id) WHERE is_primary AND ended_at IS NULL; -- BR-004

-- PIN creation uses set_at in place of the common created_at field. set_at is refreshed on reset.
-- Policies as guardian_linked, on an active link in the current unit (SELECT, INSERT, UPDATE).
CREATE TABLE guardian_pin (guardian_id uuid PRIMARY KEY REFERENCES guardian (id),
  unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),       -- where last set or reset
  pin_hash text NOT NULL CHECK (pin_hash LIKE '$argon2id$%'), pepper_version smallint NOT NULL CHECK (pepper_version >= 1),
  failed_attempts smallint NOT NULL DEFAULT 0 CHECK (failed_attempts BETWEEN 0 AND 5), locked_until timestamptz,
  set_at timestamptz NOT NULL, set_by text NOT NULL, version int NOT NULL DEFAULT 1, updated_at timestamptz NOT NULL DEFAULT now());

CREATE TABLE guardian_pin_attempt (id uuid PRIMARY KEY, unit_id ...,          -- append-only
  guardian_id uuid NOT NULL REFERENCES guardian (id),
  outcome text NOT NULL CHECK (outcome IN ('success','wrong','locked','not_set')),
  purpose text NOT NULL CHECK (length(purpose) BETWEEN 1 AND 64), actor text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now());

-- Same pattern as guardian; extra policy staff_assigned on assignments in the current or a readable unit.
CREATE TABLE staff (id uuid PRIMARY KEY, unit_id ..., foundation_id uuid NOT NULL,
  full_name text NOT NULL CHECK (length(full_name) BETWEEN 1 AND 150), name_key text NOT NULL,
  gender text NOT NULL CHECK (gender IN ('male','female')), nik_ciphertext bytea, nik_key_version smallint, nik_digest bytea,
  nip text CHECK (nip ~ '^\d{18}$'), nuptk text CHECK (nuptk ~ '^\d{16}$'), email text CHECK (length(email) <= 254),
  phone text CHECK (phone ~ '^\+62[1-9]\d{7,11}$'), version ...,
  UNIQUE (id, foundation_id), UNIQUE (foundation_id, nik_digest), UNIQUE (foundation_id, nip), UNIQUE (foundation_id, nuptk));
CREATE UNIQUE INDEX staff_email ON staff (foundation_id, lower(email)) WHERE email IS NOT NULL;

CREATE TABLE staff_assignment (id uuid PRIMARY KEY, unit_id ..., foundation_id uuid NOT NULL, staff_id uuid NOT NULL,
  FOREIGN KEY (staff_id, foundation_id) REFERENCES staff (id, foundation_id),
  position text NOT NULL CHECK (position IN ('principal','vice_principal','teacher','treasurer','administration',
    'operator','counselor','librarian','support','other')),
  starts_on date NOT NULL, ends_on date CHECK (ends_on >= starts_on), version ...);
CREATE UNIQUE INDEX staff_assignment_active ON staff_assignment (staff_id, unit_id, position) WHERE ends_on IS NULL;

-- Match lookups (FR-040, FR-054): digests and masked names only. Row-level security is not enabled and cendekia_app
-- has no privilege on them. Kept current by SECURITY DEFINER triggers on guardian and staff; read only by SECURITY
-- DEFINER functions match_guardians(foundation, nik_digest, phone_digest) and match_staff(foundation, kind, digest)
-- returning at most five (id, masked_name) of that foundation; EXECUTE granted to cendekia_app, revoked from PUBLIC.
CREATE TABLE guardian_lookup (guardian_id uuid PRIMARY KEY, foundation_id uuid NOT NULL,
  nik_digest bytea, phone_digest bytea, masked_name text NOT NULL);
CREATE TABLE staff_lookup (staff_id uuid PRIMARY KEY, foundation_id uuid NOT NULL,
  nik_digest bytea, nip_digest bytea, nuptk_digest bytea, email_digest bytea, masked_name text NOT NULL);
```

Digests are HMAC-SHA-256 under the server key `PEOPLE_DIGEST_KEY`, separate from the PIN pepper
`PEOPLE_PIN_PEPPER_V{n}`; both live in the platform's secret store. The match functions get the foundation from
`org.Unit` of the scope's unit, never from the request. The offer snapshot holds name, gender, birth date and place,
NISN, NIK, address and the guardian links (ID, relationship, primary).

Migrations: roster `0001_structure`, `0002_enrolment`; people `0001_students`, `0002_guardians`, `0003_staff`,
`0004_pin`. Each table gets its isolation test, plus tests for the extra policies, the missing grants on lookup tables
and the append-only grants. New tables only; no backfill.

Identifier rules. Store optional identifiers as text with leading zeros. NISN has ten ASCII digits, NIK and
NUPTK sixteen, and NIP eighteen. NIK encodes registration area, birth date and sequence. Resolve mismatches against
the Dukcapil civil record without deriving demographics from the number. Verify NUPTK against the education authority
and NIP against BKN. Record each person, kind, candidate version, source, status, check date and verifier. Keep
pending candidates separate from verified values and out of matching, prefix search and verified completeness counts.
Keep verified NISN unique per unit and verified NUPTK and NIP unique per foundation. Encrypt NIK and pending candidate
values with authenticated encryption and versioned keys outside the database. NIK matching uses a keyed digest and
only authorised exact lookup within the unit for pupils or the foundation for staff and guardians. Log the lookup
without the identifier. Authorised detail or an approved export may disclose only fields needed for its purpose.
Default lists and receipts omit national personal identifiers. Transfer snapshots encrypt identifiers, preserve unit
enrolment and liability, and require the receiving unit to confirm candidates before matching. NKK is outside the
Pilot roster. Keep NKK out of typed fields, imports and notes.

Identifier verification writes are separate from candidate intake. Only the owner can check that the
polymorphic candidate subject exists and is writable through the unit’s active pupil record, guardian link or staff
assignment. Allocate the next revision under a lock on that subject and namespace. Do not cache or match pending
values. After disposal, keep their typed provenance and immutable verification history without the encrypted value.

```sql
CREATE TABLE people.identifier_candidate (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    entity_kind text NOT NULL CHECK (entity_kind IN ('student','guardian','staff')),
    entity_id uuid NOT NULL,
    namespace text NOT NULL CHECK (namespace IN ('nisn','nik','origin_npsn','nip','nuptk')),
    version integer NOT NULL CHECK (version > 0),
    ciphertext bytea,
    key_version smallint CHECK (key_version > 0),
    recorded_by uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    purged_at timestamptz,
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, entity_kind, entity_id, namespace, version),
    CHECK ((entity_kind = 'student' AND namespace IN ('nisn','nik','origin_npsn'))
        OR (entity_kind = 'guardian' AND namespace = 'nik')
        OR (entity_kind = 'staff' AND namespace IN ('nik','nip','nuptk'))),
    CHECK ((ciphertext IS NULL) = (key_version IS NULL)),
    CHECK (purged_at IS NULL OR ciphertext IS NULL)
);
CREATE TABLE people.identifier_check (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    candidate_id uuid NOT NULL,
    issuer_source text NOT NULL CHECK (issuer_source IN
        ('nisn_reference','verval_pd','dukcapil_civil_record','education_registry','bkn','education_authority')),
    outcome text NOT NULL CHECK (outcome IN ('confirmed','conflict')),
    checked_on date NOT NULL,
    verified_by uuid NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (unit_id, candidate_id) REFERENCES people.identifier_candidate (unit_id, id)
);
CREATE INDEX identifier_check_latest_idx
    ON people.identifier_check (unit_id, candidate_id, recorded_at DESC, id DESC);
ALTER TABLE people.guardian_link ADD CONSTRAINT guardian_link_unit_id_key UNIQUE (unit_id, id);
CREATE TABLE people.guardian_authority (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    link_id uuid NOT NULL,
    revision integer NOT NULL CHECK (revision > 0),
    basis text CHECK (basis IN ('parental_authority','legal_guardianship')),
    evidence_ref uuid,
    valid_from date NOT NULL,
    valid_until date CHECK (valid_until > valid_from),
    checked_by uuid NOT NULL,
    checked_at timestamptz NOT NULL DEFAULT now(),
    revokes_id uuid,
    UNIQUE (unit_id, link_id, id),
    UNIQUE (unit_id, link_id, revision),
    FOREIGN KEY (unit_id, link_id) REFERENCES people.guardian_link (unit_id, id),
    FOREIGN KEY (unit_id, link_id, revokes_id) REFERENCES people.guardian_authority (unit_id, link_id, id),
    CHECK (revokes_id IS DISTINCT FROM id),
    CHECK ((revokes_id IS NULL AND basis IS NOT NULL AND evidence_ref IS NOT NULL)
        OR (revokes_id IS NOT NULL AND basis IS NULL AND evidence_ref IS NULL AND valid_until IS NULL))
);
CREATE UNIQUE INDEX guardian_authority_one_revocation
    ON people.guardian_authority (unit_id, link_id, revokes_id) WHERE revokes_id IS NOT NULL;
```

Enable and force RLS on all three tables. Use current-unit-only access for candidate rows, checks and
authority evidence references. Grant `SELECT, INSERT` to `cendekia_app`, with updates on candidate ciphertext,
key version and purge time only through the restricted retention routine. Checks and authority history reject
update, delete and truncate. Validate an issuer source against the candidate namespace before inserting a check.
Under a lock on the unit’s guardian link, the authority write assigns the next revision. A revocation can name
only the current authority version for that link. Its effective start is the revocation date. The last revision
controls eligibility. A replacement or revocation invalidates the previous version immediately. Ended links,
exclusive validity end dates and unverified links cannot authorise consent.

## Behaviour

### Student status

```mermaid
stateDiagram-v2
  [*] --> active: registered / transferred_in
  active --> transferred_out: transferStudentOut
  active --> graduated: graduateStudent
  active --> withdrawn: withdrawStudent
  transferred_out --> active: reinstateStudent (offer not accepted)
  graduated --> active: reinstateStudent
  withdrawn --> active: reinstateStudent
```

Each arrow appends a status entry and publishes an event; `status` and `status_since` mirror the latest entry.

### Transfer offer (Release v0.3.0)

```mermaid
stateDiagram-v2
  [*] --> pending: transferStudentOut (within_foundation)
  pending --> accepted: acceptIncomingTransfer
  pending --> declined: declineIncomingTransfer
  pending --> expired: 30 days after creation
  pending --> cancelled: reinstateStudent in the source unit
```

### Guardian PIN

```mermaid
stateDiagram-v2
  [*] --> not_set
  not_set --> active: setGuardianPin
  active --> active: verify ok (count 0) / wrong (count below 5) / reset
  active --> locked: fifth consecutive wrong verify
  locked --> active: 30 minutes pass, or resetGuardianPin
```

Verification: read the PIN row; if `locked_until > now()` record `locked` and return `ErrPINLocked`; compute the
HMAC with the pepper of `pepper_version` and verify Argon2id in constant time outside any row lock; then update
under the row's `version` (one retry on conflict): on a match reset the count and rehash if the pepper is old; on a
mismatch increment, and at 5 set `locked_until = now() + 30 min`, reset the count and publish
`people.guardian_pin_locked`. Attempt and counter commit in this own transaction.

### Date rule

`ClassGroupOf(student, d)` returns the class group of the latest placement with `effective_from <= d` in the
enrolment whose semester contains `d` and which is active on `d` (`active`, or `ended_on > d`). `StudentsIn` and
`HomeroomOf` use the same rule; `HomeroomOf` breaks ties on `created_at`.

### Periodic work

| Step                      | When                                                | Does                                                           |
| ------------------------- | --------------------------------------------------- | -------------------------------------------------------------- |
| `people.expire_transfers` | Step of 0002's `reconcile` job (00:30), from v0.3.0 | Marks pending offers past `expires_at` expired, nulls snapshot |

Accepting or declining an offer checks `expires_at` on read, so an offer past its expiry is refused with
`transfer-not-pending` whether or not the step has run. PIN lockout needs no periodic work: `locked_until` is checked
on every verification.

Pepper rotation adds version n+1, makes it current and keeps old versions until every hash is rehashed or reset.

## Threat model

Assets: children's identity data (name, birth date, NIK, NISN, address, class); guardian contact data; guardian PINs,
which authorize money leaving a child's savings; the student–guardian link; the homeroom relation.

Actors: operator, teller, treasurer, homeroom teacher, principal, read-only board member, an operator of another unit
of the foundation, a user of another foundation, an attacker with a stolen staff session, Cendekia console staff.

| Abuse case                                                        | Control                                                                                                                        |
| ----------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| Teller guesses a PIN to approve a deduction                       | Lock after 5 failures across units (FR-049); attempts logged with actor (FR-048); no trivial PINs (FR-046); operators notified |
| Staff watches the guardian set the PIN                            | Guardian-entry screen, masked, cleared after 60 s (UX-001); staff never enter it (BR-007)                                      |
| Database dump used to brute-force 6-digit PINs                    | Pepper outside the database (FR-047) plus Argon2id cost (NFR-001)                                                              |
| Unit B reads unit A's students through a guardian or staff record | Only current-unit links and assignments returned (BR-006); RLS; isolation tests                                                |
| Linking a guardian of another foundation by a forged ID           | Cross-unit links need a bound match token (FR-041); composite foundation keys (BR-005)                                         |
| Enumerating guardians by NIK or phone                             | Exact match, masked names, 20 per hour (NFR-003), each match logged (FR-057)                                                   |
| Homeroom teacher reads another class                              | Relation check (BR-010); no `people.student.list`; enrolment list filtered by class led                                        |
| Former homeroom teacher keeps access                              | Dated assignments; events refresh the 0005 cache; leaving staff clears homeroom (FR-013)                                       |
| History rewritten to hide a transfer or class change              | Append-only entries and placements (BR-002); reinstatement references the old entry                                            |
| Forged `X-Unit-ID`                                                | Scope resolver and RLS (ADR 0006); another unit's record is 404                                                                |
| Board member writes                                               | Read-only membership; RLS refuses writes without a current unit                                                                |
| Personal data in logs or events                                   | BR-011; ID-only payloads; problems never echo values                                                                           |
| Mass detail reads from a stolen session                           | Every detail read logged (FR-057); lists exclude sensitive fields; weekly review (0009)                                        |
| Transfer snapshot outlives its purpose                            | Deleted on accept, decline, cancel or 30-day expiry (FR-031, FR-032)                                                           |

## Acceptance Criteria

### AC-001: C1 happy path: create a school year with its semesters

Covers: FR-001
Given the MTs has no school year, when the operator creates "2026/2027" (2026-07-01 to 2027-06-30) with semesters
July–December and January–June, then the response is 201, status `planned`, two semesters, `version` 1.

### AC-002: C2 validation: bad name and overlapping dates

Covers: FR-002, BR-008
Given "2026/2027" exists, when the operator creates "2026/2028", then 422 `validation-failed` on `body.name`; when
"2027/2028" starts 2027-06-01, then 422 `school-year-overlap`; when semester 2 starts 2026-12-15, then 422
`semester-dates-invalid`.

### AC-003: C5 concurrency: one active year

Covers: FR-003, BR-008
Given "2026/2027" is active, when the operator activates planned "2027/2028", then 409 `active-year-exists`; when two
operators create overlapping years at once, then exactly one succeeds.

### AC-004: C1 happy path: current semester by date

Covers: FR-004
Given "2026/2027" is active, when `getCurrentSemester?on=2027-01-11`, then semester 2; with `on=2027-07-15`, then 404
`no-current-semester`.

### AC-005: C2 validation: date changes keep placements inside

Covers: FR-005
Given a placement from 2027-01-04 in semester 2, when the operator moves semester 2's start to 2027-01-06, then 409
`enrolments-outside-dates` and nothing changes.

### AC-006: C1 happy path: seed grade levels

Covers: FR-006
Given the MTs has no grade levels, when the operator seeds them, then "7", "8", "9" exist at positions 1–3; seeding
again gives 409 `grade-levels-exist`.

### AC-007: C2 validation: a used grade level cannot be archived

Covers: FR-007
Given "7A" of the active year uses grade "7", when the operator archives "7", then 409 `grade-level-in-use`.

### AC-008: C1 happy path: class group with homeroom teacher

Covers: FR-008, UX-006
Given Bu Rina has an active `teacher` assignment, when the operator creates "7A" (2026/2027, grade 7, homeroom Bu
Rina), then 201 with `homeroomStaffId` and one history entry; a class group whose homeroom was cleared shows "Wali
kelas belum ditetapkan".

### AC-009: C2 validation: duplicate names and unassignable staff

Covers: FR-009, BR-009
Given "7A" exists in 2026/2027, when the operator creates " 7a " there, then 409 `class-group-name-taken`; with a
homeroom without an active assignment in the unit, then 422 `staff-not-assignable`.

### AC-010: C4 tenancy: homeroom change moves access on its date

Covers: FR-010, BR-010
Given Bu Rina leads "7A" and Pak Dedi is assigned from 2027-02-01, when Bu Rina lists enrolments on 2027-01-31, then
she sees "7A"; on 2027-02-01 she does not and Pak Dedi does; history shows both; one `roster.homeroom_assigned`.

### AC-011: C2 validation: homeroom date before the latest assignment

Covers: FR-011
Given "7A"'s latest assignment is from 2027-02-01, when another is assigned from 2027-01-15, then 422
`homeroom-date-invalid`.

### AC-012: C2 validation: a class group with students cannot be archived

Covers: FR-012
Given 28 students are placed in "7A" today, when the operator archives it, then 409 `class-group-not-empty`.

### AC-013: C5 retries: leaving staff clears homeroom once

Covers: FR-013
Given Pak Dedi leads "7B" and his only assignment ends 2027-03-31, when the event is delivered twice, then one cleared
assignment from 2027-04-01 exists and `HomeroomOf("7B", 2027-04-01)` returns `ErrNotFound`.

### AC-014: C1 happy path: enrol a student

Covers: FR-014
Given an active student, when the operator enrols them in "7A" for semester 2 from 2027-01-04, then 201,
`ClassGroupOf` on 2027-01-04 is "7A" and `roster.enrolment_changed` (`enrolled`) is published.

### AC-015: C2 validation: one class group per semester

Covers: FR-015, BR-001
Given the student is in "7A" for semester 2, when enrolled in "7B" for semester 2, then 409
`student-already-enrolled`; a withdrawn student gives 409 `student-not-active`; a 2027/2028 class group gives 422
`class-group-wrong-year`; date 2026-12-30 gives 422 `effective-date-outside-semester`.

### AC-016: C11 reports: class move keeps history

Covers: FR-016, FR-020, BR-002
Given the student is in "7A" from 2027-01-04, when moved to "7B" from 2027-02-10, then `ClassGroupOf` is "7A" on
2027-02-09 and "7B" on 2027-02-10 and the history lists "7B" then "7A" (to 2027-02-09); another move dated 2027-02-10
gives 422 `placement-date-invalid`.

### AC-017: C1 happy path: cancel an enrolment entered in error

Covers: FR-017
Given an enrolment created by mistake, when the operator cancels it with a note, then it is `ended` with reason
`entered_in_error`, its placement stays in the history and `roster.enrolment_changed` (`ended`) is published.

### AC-018: C5 retries: transfer ends the enrolment once

Covers: FR-018, NFR-004
Given a student in "7A", when transferred out on 2027-03-01 and the event is delivered twice, then the enrolment ends
2027-03-01 with `transferred_out`, one `ended` event exists, within 60 seconds of the commit.

### AC-019: C1 happy path: reinstatement reopens the enrolment

Covers: FR-019
Given a student withdrawn on 2027-03-01, when the principal reinstates them on 2027-03-05, then the enrolment is
active again with a placement in the same class group from 2027-03-05.

### AC-020: C3 permission: homeroom teacher sees only their class

Covers: FR-021, BR-010
Given Bu Rina leads only "7A", when she lists enrolments of "7B", then no items; `listStudents` gives 403
`forbidden`; `q=ahm` on her list returns only "7A" students matching.

### AC-021: C1 happy path: create a student

Covers: FR-022
Given an MI operator, when they create "Ahmad Fauzi", male, born 2016-05-12, NISN 0161234567, admission `new`, then 201, status `active`, a `registered` entry and one `people.student_created`.

### AC-022: C2 validation: identifiers and birth date

Covers: FR-023, BR-009
Given an operator, when NISN has 9 digits, NIK is "12345", NIS is "A B", origin NPSN has 7 characters, or the birth date is tomorrow, then 422 `validation-failed` with one `errors[]` entry per field and no value echoed.

### AC-023: C2 validation: duplicate NISN and NIS

Covers: FR-024
Given a student with NISN 0161234567 and NIS 2024001, when another student uses either, then 409 `duplicate-nisn` or
`duplicate-nis`.

### AC-024: C2 validation: possible duplicate needs acknowledgement

Covers: FR-025, UX-002
Given "Siti Aminah" born 2017-02-03, when "siti aminah" with that birth date is created without acknowledgement,
then 422 `possible-duplicate` with her ID and the form lists her; resent with the box ticked, then 201.

### AC-025: C5 concurrency: NIS from the unit's numbering

Covers: FR-026
Given `people.nis_auto_number` is on and the last number was 2027-0041, when a student is created without NIS, then
it gets 2027-0042, and two concurrent creates get different numbers.

### AC-026: C6 limits: foundation student cap (Release v0.3.0)

Covers: FR-027
Given cap 1,000 and 1,000 active students, when an operator creates, accepts a transfer for or reinstates a student,
then 422 `student-quota-exceeded` and nothing is written.

### AC-027: C5 concurrency: second edit refused

Covers: FR-028, UX-004
Given two operators at version 3, when the first saves, then version is 4; when the second saves with `If-Match: "3"`, then 412 `version-conflict` and the reload prompt keeps the input; without `If-Match`, 428.

### AC-028: C7 audit: edits record old and new

Covers: FR-028, FR-058
Given an active student, when an operator changes the address and NIK, then one audit entry has actor, role, unit, `people.student.update`, target, source, the address old → new and the NIK masked.

### AC-029: C1 happy path: transfer within the foundation creates an offer (Release v0.3.0)

Covers: FR-029
Given an active MI student, when the MI operator transfers them to the MTs from 2027-01-15, then the student is `transferred_out` with an entry, `people.student_transferred` (`out`) is published and the MTs sees a pending incoming transfer.

### AC-030: C4 tenancy: destination must be in the foundation

Covers: FR-030, BR-005
Given an active MI student, when the destination is a unit of another foundation, or the MI itself, then 422 `destination-unit-invalid` and no offer exists.

### AC-031: C1 happy path: accepting keeps guardians (Release v0.3.0)

Covers: FR-031, BR-005
Given a pending offer for a student with two guardians (mother primary), when the MTs accepts it, then a new active
MTs student with a `transferred_in` entry exists, both guardians are linked with the mother primary, the offer is
`accepted` without snapshot, and the MI record stays read-only.

### AC-032: C1 happy path: decline and expiry delete the snapshot (Release v0.3.0)

Covers: FR-032
Given two pending offers, when the MTs declines one with a reason and the `people.expire_transfers` step runs 30 days
after the other's creation, then they are `declined` and `expired` with no snapshot, and accepting the expired offer
before the step runs returns 409 `transfer-not-pending`.

### AC-033: C1 happy path: transfer in from outside

Covers: FR-033
Given an MI operator, when a student is created with admission `transfer_in`, origin "SDN 1 Contoh", NPSN 20212345, then they are active with a `transferred_in` entry showing the origin.

### AC-034: C2 validation: graduation and withdrawal

Covers: FR-034
Given an active student, when the operator withdraws them with `moved_away` from 2027-02-01, then the status is `withdrawn` and `people.student_status_changed` is published; when the reason is missing or "pindah_kota", then 422 `validation-failed`.

### AC-035: C3 permission: only the principal reinstates

Covers: FR-035
Given a withdrawn student, when an operator calls `reinstateStudent`, then 403; when the principal calls it with a reason, then the student is active with a `reinstated` entry referencing the withdrawal; given an accepted transfer, when the principal reinstates, then 409 `transfer-already-accepted`.

### AC-036: C4 tenancy: search stays in the unit

Covers: FR-036
Given "Ahmad" students in the MI and MTs, when an MI teller searches `q=ahmad`, then only MI students; `q=01612`
returns NIS or NISN prefixes; a forged `X-Unit-ID` without membership gives 403 `no-membership`.

### AC-037: C7 audit: detail and NIK reveal are logged

Covers: FR-037, FR-057, UX-005
Given a student with NIK, when a teller opens the detail, then `nikMasked` is "************3456" and one sensitive read is recorded; when the principal reveals the NIK, then it is returned and another read recorded; when the teller reveals, then 403; when the audit write fails, then 503 `audit-unavailable` with no data.

### AC-038: C1 happy path: guardian with first link

Covers: FR-038
Given an active student "Ahmad Fauzi", when the operator creates guardian "Wati", phone +6281234567890, linked as primary `mother`, then the guardian, the link and one `people.guardian_linked` exist.

### AC-039: C2 validation: guardian duplicates in the foundation

Covers: FR-039
Given a guardian with NIK 3201234567890001 in the MI, when the MTs creates one with that NIK, then 409
`guardian-exists` naming no one; with only the phone matching, 422 `possible-duplicate-guardian` unless acknowledged.

### AC-040: C4 tenancy: sibling in another unit linked by token

Covers: FR-040, FR-041, BR-005
Given Wati is linked in the MI, when the MTs matches her NIK, then one masked match with a token; linking with it to
an MTs student succeeds and Wati's MTs detail lists only the MTs child.

### AC-041: C3 permission: forged or expired tokens refused

Covers: FR-041, FR-054
Given guardian Wati linked in the MI, when an MTs operator links with a token issued to another operator, to the MI, or 16 minutes ago, then 422 `match-token-invalid`; when they send a raw guardian ID not visible in the MTs, then 404.

### AC-042: C5 concurrency: one primary guardian

Covers: FR-042, BR-004
Given the mother is primary, when the father is linked with `isPrimary: true`, then he is primary and she is not; two
racing requests leave exactly one primary.

### AC-043: C11 reports: ended links stay as history

Covers: FR-043
Given the father's link is primary, when the operator ends it with a reason, then the default list hides it, `includeEnded=true` shows it with its end time, and the student has no primary.

### AC-044: C7 audit: guardian edit from another unit

Covers: FR-044
Given Wati is linked in the MI and MTs, when the MTs updates her phone, then the MI sees it and the audit records unit
MTs; an operator of a unit without a link gets 404.

### AC-045: C4 tenancy: guardian detail hides other units' children

Covers: FR-045, BR-006
Given Wati has children in the MI and MTs, when an MI user reads her or lists guardians, then `links` and
`linkedStudentCount` cover only the MI child.

### AC-046: C2 validation: PIN rules

Covers: FR-046, UX-001
Given a guardian without a PIN, when they enter "123456", "000000", "12345" or two different PINs, then 422 `pin-too-simple`, `validation-failed` or `pin-mismatch`; when they enter "530219" twice, then `pinStatus` is `active`; when set again, then 409 `pin-already-set`; the screen masks digits and clears after 60 seconds idle.

### AC-047: C7 audit: the PIN never appears in clear

Covers: FR-047, BR-007, BR-011, NFR-001
Given a PIN was set, when the database, logs, traces, audit and outbox are searched for it, then none contains it;
`pin_hash` starts `$argon2id$v=19$m=65536,t=3,p=4` or stronger; equal PINs have different hashes.

### AC-048: C1 happy path: verification resets the counter

Covers: FR-048
Given two failed attempts, when `VerifyGuardianPINFor` gets the right PIN with purpose `finance.deduction`, then nil,
count 0, and an attempt row with `success`, unit and teller.

### AC-049: C6 limits: lockout after five failures

Covers: FR-049, NFR-002, UX-007
Given a guardian linked in the TK and MI, when a TK teller fails five times, then the fifth returns `ErrPINLocked` for
30 minutes, a correct PIN in the MI is also locked, one `people.guardian_pin_locked` is published and the teller sees
the lock time in WIB.

### AC-050: C5 retries: rolled-back caller keeps the count

Covers: FR-048
Given finance verifies a wrong PIN inside its own transaction, when that transaction rolls back, then the failure count and attempt row remain.

### AC-051: C3 permission: PIN reset in person

Covers: FR-050
Given a locked guardian, when a teller resets the PIN, then 403; when the operator resets with `ktp` and the guardian enters a new PIN twice, then lock and count clear, `people.guardian_pin_reset` is published and the audit records the identity check without the PIN.

### AC-052: C1 happy path: rehash under a new pepper

Covers: FR-051
Given a hash under pepper 1 and current pepper 2, when the PIN verifies, then `pepper_version` is 2 and the next
verification succeeds.

### AC-053: C1 happy path: staff with an assignment

Covers: FR-052
Given an MTs operator, when they create "Rina Susanti", female, NUPTK 1234567890123456, `teacher` from 2026-07-01, then she and the assignment exist and `listStaff` shows `teacher`.

### AC-054: C2 validation: staff identifiers and duplicates

Covers: FR-053
Given an operator, when NIP has 17 digits, NUPTK 15, email "rina@" or phone "12345", then 422 `validation-failed`; given that NUPTK exists in another unit of the foundation, when it is submitted, then 409 `staff-exists`.

### AC-055: C1 happy path: one staff member in two units

Covers: FR-054, FR-055
Given Rina works in the MI, when the MTs matches her NUPTK and adds a `teacher` assignment with the token, then she is
in both staff lists and each unit sees only its own assignments.

### AC-056: C2 validation: duplicate position and ending

Covers: FR-055
Given Rina is `teacher` in the MTs, when the operator adds `teacher` again, then 409 `assignment-exists`; when the operator ends it on 2027-03-31, then `people.staff_assignment_ended` is published with `active_assignments_left` 0.

### AC-057: C4 tenancy: staff search stays in the unit

Covers: FR-056
Given "Dedi" works only in the MI, when an MTs operator searches `q=dedi`, then nothing is returned.

### AC-058: C9 entitlement: lapsed Core is read-only

Covers: FR-059
Given Core lapsed, when the operator creates a student, then 403 `module-read-only`; `listStudents` and `getStudent`
return 200.

### AC-059: C3 permission: role matrix per operation

Covers: FR-021, FR-036, FR-037, FR-050
Given the permission seed, when every role calls every operation in a generated test, then allowed calls never get
403, the rest get 403 `forbidden`, and the menu shows only allowed actions.

### AC-060: C4 tenancy: isolation of every table

Covers: NFR-005, BR-006
Given units A and B, when the isolation tests run, then A reads and writes nothing of B, lookup tables refuse
`cendekia_app`, and append-only tables refuse `UPDATE` and `DELETE`.

### AC-061: C3 permission: board reads and cannot write

Covers: BR-003, FR-059
Given a read-only board member, when they read a student, then 200; when they call any write, then 403 and the database refuses the insert even if the handler were bypassed.

### AC-062: C2 validation: non-active students are read-only

Covers: BR-003, UX-003
Given a `transferred_out` student, when the operator edits or links a guardian, then 409 `student-read-only`; when they enrol the student, then 409 `student-not-active`; the page shows "Data siswa ini hanya bisa dilihat" with the date and no edit actions.

### AC-063: C6 limits: match rate limit

Covers: NFR-003
Given 20 match requests in the last hour, when the operator sends a 21st, then 429 `rate-limited` with `Retry-After`.

### AC-064: C12 usability: phone, keyboard and screen reader

Covers: UX-008
Given a 360 px screen, when an operator creates a student, links a guardian and a guardian sets a PIN by keyboard and
screen reader, then every field is labelled, errors are announced in Indonesian and nothing scrolls sideways.

### AC-065: C4 tenancy: identity verification stays in its unit

Covers: FR-023, FR-037, FR-071
Given a pupil with pending NISN and NIK, when the operator records an issuer conflict, then pending review leaves any verified value intact. When the issuer confirms the candidate, the scoped record stores provenance and the NIK stays encrypted and masked in detail. Another unit receives 404.

### AC-066: C3 permission: primary contact does not establish authority

Covers: FR-072
Given a primary guardian with a valid PIN, when privacy queries legal authority for that child, then no verified version exists until the operator records evidence. After the authority expires or is revoked, the same lookup returns no verified version.

## Stories

| Story    | Title                                                                                             | Delivers                                                      | Depends on                    | Release | Size |
| -------- | ------------------------------------------------------------------------------------------------- | ------------------------------------------------------------- | ----------------------------- | ------- | ---- |
| ST-06.0  | Contract: roster and people stubs, schemas, events                                                | Contract                                                      | —                             | v0.1.0  | L    |
| ST-06.1  | Backend: school years and semesters                                                               | AC-001–AC-005                                                 | ST-06.0                       | v0.1.0  | M    |
| ST-06.2  | Backend: grade levels, class groups, homeroom history                                             | AC-006–AC-013                                                 | ST-06.0, ST-06.5              | v0.1.0  | L    |
| ST-06.3  | Backend: students: create, edit, search, graduate, withdraw                                       | AC-021–AC-025, AC-027, AC-028, AC-034, AC-036, AC-062, AC-065 | ST-06.0, 0010 ST-09.2         | v0.1.0  | L    |
| ST-06.4  | Backend: guardians linked across units                                                            | AC-038–AC-045, AC-063, AC-066                                 | ST-06.3                       | v0.1.0  | L    |
| ST-06.5  | Backend: staff and assignments                                                                    | AC-053–AC-057                                                 | ST-06.0                       | v0.1.0  | M    |
| ST-06.6  | Backend: enrolment, class moves, class history                                                    | AC-014–AC-020                                                 | ST-06.2, ST-06.3              | v0.1.0  | L    |
| ST-06.7  | Backend: transfer out, transfer in from outside, reinstatement                                    | AC-030, AC-033, AC-035                                        | ST-06.4                       | v0.1.0  | M    |
| ST-06.8  | Backend: guardian PIN set, reset, verify, lockout                                                 | AC-046–AC-052                                                 | ST-06.4                       | v0.1.0  | L    |
| ST-06.9  | Backend: sensitive reads, entitlement guard, isolation suite                                      | AC-037, AC-058, AC-060, AC-061, NFR-006 measurement           | ST-06.3–ST-06.5, 0009 ST-08.1 | v0.1.0  | M    |
| ST-06.10 | Backend: module contracts and event consumers                                                     | AC-013, AC-018, AC-019                                        | ST-06.6, ST-06.7              | v0.1.0  | M    |
| ST-06.11 | Backend: generated role × operation tests                                                         | AC-059                                                        | ST-06.0, 0005                 | v0.1.0  | S    |
| ST-06.12 | Web: school year, semester and grade level setup                                                  | AC-001, AC-002, AC-006, AC-007                                | ST-06.0                       | v0.1.0  | M    |
| ST-06.13 | Web: class groups and homeroom history                                                            | AC-008–AC-010, UX-006                                         | ST-06.0                       | v0.1.0  | M    |
| ST-06.14 | Web: student list, search, form, duplicate warning                                                | AC-021–AC-024, AC-027, UX-002, UX-004                         | ST-06.0                       | v0.1.0  | L    |
| ST-06.15 | Web: student detail, status changes, transfer out, class history                                  | AC-016, AC-034, AC-037                                        | ST-06.0                       | v0.1.0  | L    |
| ST-06.16 | Web: guardians, matching and linking                                                              | AC-038–AC-043                                                 | ST-06.0                       | v0.1.0  | M    |
| ST-06.17 | Web: guardian-entry PIN screens                                                                   | AC-046, AC-049, AC-051, UX-001, UX-007                        | ST-06.0                       | v0.1.0  | M    |
| ST-06.18 | Web: staff and assignments                                                                        | AC-053–AC-056                                                 | ST-06.0                       | v0.1.0  | M    |
| ST-06.19 | Web: homeroom class list and enrolment screens                                                    | AC-014, AC-015, AC-020, AC-064                                | ST-06.0                       | v0.1.0  | M    |
| ST-06.20 | Docs: operator guide for setup, students, guardians, PINs                                         | UX-001, UX-003                                                | ST-06.14–ST-06.17             | v0.1.0  | S    |
| ST-06.21 | Backend and web: transfer offers between units of the foundation, incoming transfers, expiry step | AC-029, AC-031, AC-032                                        | ST-06.7                       | v0.3.0  | M    |
| ST-06.22 | Backend: foundation student cap on admissions (with 0006 ST-05.5)                                 | AC-026                                                        | ST-06.3, 0006 ST-05.5         | v0.3.0  | S    |

## Rollout

- Flags `people.guardian_pin` and `people.transfer_within_foundation` (the second from v0.3.0); the rest ships behind Core entitlement.
- Secrets `PEOPLE_DIGEST_KEY` and `PEOPLE_PIN_PEPPER_V1`, distinct per environment, exist before ST-06.4 and ST-06.8
  deploy.
- Development → staging (synthetic data) → production; Pilot data arrives through 0008 after staging sign-off.
- Rollback: new tables only; reverting code leaves them unused; migrations are reverted only before production data.

## Open Questions

- [NON-BLOCKING] OQ-1: Confirm the proposed numbers: 20 matches per hour (NFR-003), 60 s event latency (NFR-004), 30-day
  offer expiry (FR-032). Default assumed: as written.
- [NON-BLOCKING] OQ-2: Is NISN required for MI and MTs? Default assumed: optional; 0008's completeness report shows gaps.
- [NON-BLOCKING] OQ-3: The Argon2id implementation is an indirect dependency today; making it direct is a dependency change
  that needs approval. Default assumed: approved with ST-06.8.
- [NON-BLOCKING] OQ-4: Should reinstatement be time-limited? Default assumed: no; each is audited and in the principal's
  weekly report (0009).
- [NON-BLOCKING] OQ-5: Is the `Position` list enough for the Pilot? Default assumed: `other` covers the rest.

- [NON-BLOCKING] OQ-6: Confirm accepted manual verification evidence with issuer samples. Future intake (v0.4.0) will decide whether its defined purpose needs sixteen-digit NKK verified against the Dukcapil family card and retained as expiring evidence.

- [NON-BLOCKING] Release v0.3.0, for 0017. The operator staff and planned years contracts are built with spec 0017.
- [NON-BLOCKING] Release v0.3.0, for 0018. The historical student-day counts contracts are built with spec 0018.
- [NON-BLOCKING] Release v0.3.0, for 0019. The transaction-bound fee roster contracts are built with spec 0019.
- [NON-BLOCKING] Release v0.3.0, for 0021. The people and roster exit sources contracts are built with spec 0021.
- [NON-BLOCKING] Release v0.4.0, for 0022. The attendance roster facts contracts are built with spec 0022.
- [NON-BLOCKING] Release v0.4.0, for 0023. The school audience and homeroom assignment contracts are built with spec 0023.
- [NON-BLOCKING] Release v0.4.0, for 0024. The admission identity and provenance, admission placement contracts are built with spec 0024.
- [NON-BLOCKING] Release v0.4.0, for 0025. The guardian child enumeration and authority guard contracts are built with spec 0025.
- [NON-BLOCKING] Release v0.4.0, for 0027. The people and roster record search contracts are built with spec 0027.
- [NON-BLOCKING] Release v0.5.0, for 0028. The rollover cohort, staff and graduations, roster mutation fence contracts are built with spec 0028.

## Changes

- 2026-12-05: first draft from 0002/R5, R7, R8, R9, R12, 0001/R9, R16 and ROADMAP EP-06.

- 5 December 2026: aligned with specs 0003, 0005, 0006, 0009, 0013 and 0015 (core quota, staff and guardian contracts, and teller desk PIN rules).

- 5 December 2026: closed real-world gaps from external-systems (verified guardian authority, issuer checks and protected national identifiers).

- 5 December 2026: declared full data layouts (candidate and verification storage, unit-qualified guardian authority and explicit PIN timestamp).

- 6 December 2026: declared contracts requested by later specs (0017, 0018, 0019, 0021, 0022, 0023, 0024, 0025, 0027, 0028).

- 2026-12-07: Pilot cut: transfer offers between units (FR-029 offer part, FR-031, FR-032, incoming-transfer operations, AC-029, AC-031, AC-032) move to Release v0.3.0 in ST-06.21; the student cap (FR-027, AC-026) moves to v0.3.0 with 0006's quota in ST-06.22.
- 2026-12-07: the duplicate `ErrPINLocked` and `ErrPINNotSet` declarations removed; the contract keeps `ErrPINIncorrect{AttemptsLeft}`, `ErrPINLocked{Until}` and `ErrPINNotSet`, which 0013 consumes.
- 2026-12-07: [ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Scheduler jobs: the 01:00 transfer expiry job became a step of 0002's `reconcile` job plus a check on read.
- 2026-12-07: ADR 0020 Testable criteria: search latency left AC-064 and became an NFR-006 measurement in ST-06.9.
- 2026-12-07: ADR 0020 Depends on: Depends on lists 0003–0006; 0009, 0010 and 0015 moved to Integrates with (ST-06.3 names 0010 ST-09.2 for NIS numbering). ADR 0020 Event payloads: event payloads in snake_case.
- 2026-12-07: Summary for approval and the stories' Release column added.
- 2026-12-07: PIN `Purpose` value `finance.payout` declared for 0029 (v0.5.0).
- 2026-12-07: `EnrolmentChangedV1` carries `reason` (the enrolment's end reason, including `entered_in_error`) when `change` is `ended`, so 0013 does not freeze an account for a wrong enrolment; `roster.EnrolledStudents` added for 0001's accounts at activation; Events consumers corrected (`student_created` has no finance consumer; `enrolment_changed` lists 0001 and 0013).

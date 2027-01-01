# 0022. Attendance

Status: Adopted for build under Fariz's delegation, 2026-12-30; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.4.0
Epics: EP-28
Modules: attendance, roster, people, access, entitlement, setting, audit, privacy, notify, org, document
Depends on: 0003, 0004, 0005, 0006, 0007, 0008, 0009, 0010, 0015
Updated: 2026-12-30

## Daily build boundary

This section governs the first release candidate, in two parts: daily entry, then the semester part below. The extended requirements and schemas below describe subsequent
work wherever they go beyond this boundary. Keep the attendance entitlement and `attendance.daily_register` off
until the school confirms its calendar and the access and offline checks pass.

- Deliver daily class selection, preview (including the accepted revision), submission, in-window correction with
  a reason code, and a principal's class recap. The class picker reads `GET /classes` with `attendance.register.read`.
  Preview and submission follow the named operations below. The recap reads `GET /monthly-reports` for a class
  and a bounded month. Show expected, recorded, missing and stale coverage. Late counts only with presence.
- Homeroom teachers need the same class assignment today and on the recorded day. Principals may inspect and
  correct within their own school. No other role sees pupil marks or this recap. Recheck before replay.
- On a 360 px phone a class not sent yet starts present, except for pupils a guardian wrote about. One tap on a
  pupil goes to the next letter (H, S, I, A, T), and who is not present is named above the button that sends. A
  correction assumes nothing about a pupil without a mark. Measure 40
  pupils in under one minute including a network interruption after preview. Keep the draft in the open tab only.
  Warn before leaving. Do not persist a roster or a mark on disk. Retain one immutable command while disconnected,
  retry it on reconnection and show success only after acknowledgement. Conflicts require a refreshed comparison.
  Persistent encrypted recovery after closing a tab is deferred.
- The class list says whether the day is a school day and shows the totals of each submitted class, so a principal
  sees at a glance which classes are still open. A closed or unconfirmed day is said plainly before a class opens.
- The calendar (confirmation, school week, holidays, correction window) lives with the school's other policies in 0010.
  Each change needs a second person: the operator proposes and the principal approves.
- A homeroom teacher may make the first entry until the Nth school day after the recorded day. After that only the
  principal may, and the audit entry carries `late_entry`. A correction closes on the deadline stored at first entry.
- A register whose class or calendar later changes is held. It counts as held in the recap, never as absence, and
  cannot be edited until review exists.
- Never alter an accepted revision in place. A parent receives no notice or inference about a child's attendance.
  Collect no face, location, medical notes or free-text explanation. Lesson registers, guardian notices, the encrypted
  offline queue and the ministry's own workbook layout stay deferred.

### Semester recap, late corrections, held registers and board coverage (#988)

This part builds FR-003, FR-004, FR-006, FR-007, FR-011 (manual workbook only), FR-012 and FR-013. Where it differs
from the Contract, Data and Behaviour sections below, this part is what is built.

- **One calculation.** The semester recap, the report card and the board count the same way, from the latest revision
  of each class day, the dated class placements and the calendar of each day. A school day without a register is
  missing. A register whose class or calendar changed since is held. Neither, nor a closed day, is ever an absence. A
  pupil who changed class keeps the days from both. A day before the school confirmed its calendar is not expected. A
  recap is complete when the pupil has at least one expected day and none missing or held. If the calendar closes
  a previously recorded day, each pupil marked that day remains expected and held once, without an absence, until
  an approved void removes the closed day from both counts. A closed day without a register adds nothing.
- **Recap.** `GET /semester-recaps?semesterId&classGroupId` returns one document with the pupils whose last placement
  in the semester, up to today, is that class. It is not paged: a class is one document, as the monthly recap is. The
  principal, an operator of the unit and the class's homeroom teacher read it (0005), with NIS and NISN for the transfer
  to e-Rapor. An operator cannot open registers, the held-day queue or requests. Once the school year is closed its homeroom teacher
  loses the recap (0028 FR-008); the principal and the operator keep it. The read is audited before disclosure. The
  report card reads the same numbers through `attendance.Absences`.
- **Calendar withdrawn (FR-004, FR-006).** For a recorded date before today whose calendar is no longer confirmed,
  the audited recap view includes `unconfirmedDays` for the selected class: date and latest non-voided marks
  (student ID, name, status, late) labelled **Kalender belum terkonfirmasi**. The principal and operator see their
  school only. A homeroom teacher must also lead that class today and on the recorded date, in a non-closed year.
  This is history only, separate from the ending cohort. It adds no verified days or absences to totals, report
  cards or downloads. Show unavailable counts as dashes, not zeros. Omit the history from `purpose=export`.
  No preview, entry, edit, approval or void is possible while unconfirmed. Same-day reconfirmation follows 0010;
  no backdating or rewriting history (FR-007, BR-001).
- **Picking a class.** `GET /semester-recaps/classes?semesterId` returns the name and ID of each class whose recap the
  caller may read, under `attendance.semester_recap.read` and the same rules. That permission alone also shows the
  attendance page in the menu, which then holds only the semester recap.
- **Workbook.** The browser builds it from a fresh read with `purpose=export`, audited as an export, with the app's own
  spreadsheet helper. There is no export job, stored file or link. The first sheet has **No**, **Nama Siswa**,
  **NISN**, **NIS**, **Sakit**, **Izin**, **Tanpa Keterangan**, with identity as text and blank totals for an
  incomplete pupil. A second sheet lists the incomplete pupils and why. The columns follow the guides named under
  Calculations, exports and reporting: not checked, the guides were not opened for this change.
- **Late corrections.** After the stored deadline, `POST /registers/{registerId}/correction-requests` (kind `amend`,
  full class, reason code) records a proposal. A principal other than its maker decides it at
  `POST /correction-requests/{correctionRequestId}/decide`; the database also refuses the same account. Two accounts of
  one person count as one (`422 same-person-refused`, 0005 FR-024). Approval appends a revision; the earlier ones stay. A proposal whose register or class facts
  changed meanwhile becomes `stale` (200, nothing applied). One request per register may be pending.
- **Held registers.** `GET /held-registers?semesterId` lists class days that are held or voided. A request of kind
  `rebase` replaces the register with marks for today's roster of that day; `void` sets it aside, and an open day then
  counts as missing until a replacement is approved. The homeroom teacher or the principal proposes, and a principal
  other than the maker decides, so a school with one principal can still release a register.
- The register preview returns the set-aside register and its marks for review, and the pending request. It replaces
  `GET /registers/{registerId}`. For a pending replacement, the principal also sees which pupils left the class and
  what their old marks were. These pupils are not added to the current roster.
- **Closed years.** Requests and held-day lists report `yearClosed`. A principal other than the maker may only reject
  a pending request, with the usual reason and audit entry. This never changes a revision, recap or report card.
  A principal can still read the held-day list, not open the register. No one can approve, replace or void it.
- **Board.** `GET /foundation/monthly-reports?month` returns, per readable entitled unit, only register coverage:
  expected, recorded, missing and held pupil-days. No pupil, class or absence category leaves the school. A month is
  `pending` until the seventh day of the next month. A unit is `suppressed` when fewer than five pupils are expected,
  or when recorded, missing or held is above zero and covers fewer than five pupil-days or five pupils. `off` means the
  daily register is not switched on, `unconfirmed` that no day of the month had a confirmed calendar. Nothing is
  stored: no absence category is released, so there is no earlier disclosure to protect.
- Every figure is computed on read. There are no projection, watermark, dirty-range or job tables. The new table is
  `attendance.correction_request`; `register_revision` gains `voided` and two reason codes (`roster_change`,
  `calendar_change`).

## Objective

A _wali kelas_ (homeroom teacher) records daily attendance for a whole class on a low-end phone. The principal can explain each pupil's semester absence totals and the _yayasan_ (foundation) can compare reporting coverage across its units. In rehearsal, a 40-pupil class survives a forced disconnect with no duplicate marks or notices, and each exported count matches the accepted daily records.

## Evidence and assumptions

- [EP-28](../ROADMAP.md#v040-daily-operations--next) and the [PRD](../../PRD.md) place Attendance in v0.4.0. [Field practice](../architecture/external-systems.md#6-field-practices-the-specs-must-model) describes multi-unit foundations and the July–June _tahun ajaran_ (school year), with _semester ganjil_ (odd semester) and _semester genap_ (even semester). The unit's effective calendar determines actual dates.
- Kemendikdasmen's [SMK e-Rapor guide](https://smk.kemendikdasmen.go.id/storage/Panduan%20Lengkap%20eRapor%20SMK.pdf#page=201) documents manual semester totals for Sakit, Ijin and Tanpa Keterangan. The [SLB 2025.1 guide](https://pkplk.kemendikdasmen.go.id/wp-content/uploads/2026/04/Panduan-Lengkap-eRapor-SLB-V20251.pdf#page=196) shows identity columns and the same three totals. [Dapodik](../architecture/external-systems.md#dapodik) and [EMIS](../architecture/external-systems.md#emis) ground school and pupil identity. [RDM](../architecture/external-systems.md#rapor-digital-madrasah) is a distinct madrasah reporting destination.
- [UU PDP](https://peraturan.bpk.go.id/Details/229798/uu-no-27-tahun-2022), arts. 4, 25 and 46, and the [ecosystem compliance notes](../architecture/external-systems.md#5-regulations-and-required-spec-coverage) drive restrictions on child and health-category data, guardian consent and incident handling. The foundation controls attendance data and Cendekia processes it.
- Draft defaults pending school confirmation are three school-working days to correct a register and alerts on explicit unexcused daily absence.

## Non-Goals

- Staff check-in and leave appear in the roadmap row. The PRD does not assign staff behaviour to this feature. Staff, QR/kiosk attendance and device integration need separate EP-28 decisions. Initial entry is staff-attested in the app.
- Biometric capture, payroll, fee effects, discipline decisions and timetable authoring. This spec contains no money operations.
- Direct national-system submission, Dapodik or EMIS credentials and native RDM import. A native e-Rapor attendance importer requires evidence for its particular release.

## Requirements

- FR-001: When authorised staff opens a class and day, the system shall return the as-of roster, semester, school-working-day eligibility, preview basis, correction deadline and accepted register if one exists. [Calendar and roster practice](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- FR-002: When authorised staff submits a complete school-day register, the system shall record exactly one mark per expected pupil: _Hadir_ (present), _Sakit_ (sick), _Izin_ (excused) or _Alpa_ (unexcused, labelled _Tanpa Keterangan_ in e-Rapor). It shall record _Terlambat_ (late) separately on a present mark. [e-Rapor guide](https://smk.kemendikdasmen.go.id/storage/Panduan%20Lengkap%20eRapor%20SMK.pdf#page=201)
- FR-003: When a reason-coded correction is submitted within the correction window against the accepted version, the system shall append a revision. Outside the window it shall accept a proposal only, and shall apply it only after approval by a principal other than its maker.
- FR-004: If contemporaneous roster, calendar, period or revision differs from the entry basis at commit, then the system shall reject the stale write and require refresh. When subsequent roster or calendar changes invalidate an accepted register, the system shall flag it and hold affected exports until an independent principal review appends an approved rebase or void.
- FR-005: When a submitted daily mark enters unexcused absence, the system shall queue a guardian notice via 0015 after checking verified authority, contact and child-specific consent. If a mark changes back, then suppress obsolete notices and send a neutral correction to any still-eligible recipient who may already have received an obsolete notice. [UU PDP](https://peraturan.bpk.go.id/Details/229798/uu-no-27-tahun-2022)
- FR-006: When authorised staff requests semester data, the system shall report daily totals per pupil, including late and missing separately, and map sick, excused and unexcused days into the three e-Rapor absence fields. For pupils moving classes, principal totals shall follow day-effective placements within the unit. [SMK guide](https://smk.kemendikdasmen.go.id/storage/Panduan%20Lengkap%20eRapor%20SMK.pdf#page=201)
- FR-007: When a principal or board user opens a monthly report, the system shall return class-level totals for the principal and disclosure-safe unit aggregates for the board. Both include expected, recorded and unresolved pupil-days where disclosure permits. [Multi-unit practice](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- FR-008: Where lesson recording is enabled and a unit opts in, the system shall allow the assigned teacher to record one register per authoritative lesson slot. Lesson registers shall have separate totals and no effect on guardian notices or daily report-card counts.
- FR-009: If the connection drops after class preview, the system shall retain a draft for the original device session and scope, freeze submitted commands with their idempotency key and version, and replay on reconnection after authentication. If the calendar, roster, scope, entitlement or deadline changes, it shall stop and explain the required action.
- FR-010: If a day is future, outside the semester, a holiday or outside the approved school week, then the system shall reject the write. It shall evaluate dates and correction windows in Asia/Jakarta using 0010 policies.
- FR-011: When authorised staff requests an export, the system shall bind scope, purpose, profile and report watermark to a private job, recheck authority at job execution and retrieval, and audit before issuing a short-lived download. [UU PDP](https://peraturan.bpk.go.id/Details/229798/uu-no-27-tahun-2022)
- FR-012: When a principal reviews a held register, the system shall apply the approved whole-register replacement or void under the same revision controls, preserve history, and recalculate reports. Replacements require an exact current roster match. A void creates missing coverage on a working day.
- FR-013: When grading requests one authorised pupil's semester attendance, the system shall return daily absence totals, completeness and watermark through the same calculation and scope rules as the semester recap. [Report-card practice](../architecture/external-systems.md#e-rapor-and-kurikulum-merdeka)

### User experience

- UX-001: When marking a class not sent yet, the system shall start every pupil at `Hadir` except those a guardian wrote about, change a mark with one tap on the pupil, name every letter beside its total, keep late apart from absences, and name who is not present before the class is sent. A correction shall show a pupil without a mark as open and refuse to save until one is chosen.
- UX-002: While queuing or syncing, the system shall distinguish `Draf di perangkat`, `Menunggu koneksi`, `Terkirim` and `Periksa perubahan`. Conflicts shall show saved and pending selections side by side. The commit time appears after server acknowledgement.
- UX-003: When previewing a report or export, the system shall show unit, covered dates, scope, as-of day, withheld/missing counts and source version. The workbook for manually entering e-Rapor counts shall be downloaded by a button labelled `Unduh rekap`.
- UX-004: When an absence notice is delivered, the system shall use neutral Indonesian and an authenticated destination. It shall omit the pupil's name, class, illness and absence category from email, push and lock-screen copy.

## Business Rules

- BR-001: While reading or writing individual data, the system shall require current unit access, the operation permission and the required date-effective relation. Homeroom teachers need both a current assignment to that class and historical responsibility on the marked day. Principals have unit scope. A designated report-card operator can read or export recaps within their authorised scope.
- BR-002: While a register is effective, the system shall enforce one daily register per unit, class and date, and one lesson register per eligible slot. It shall enforce one effective daily pupil mark per unit and date. Missing, held and non-working data shall never become Alpa. A late mark is included in Hadir.
- BR-003: When validating a command, the system shall accept at most 200 roster rows with unique student IDs and a bounded reason enum. It shall reject clinical notes, duplicate IDs and rows outside scope.
- BR-004: When a change commits, the system shall record the actor, unit, role, source, action and allowlisted changes with its reason in 0009 audit in the same transaction. It shall audit sensitive reads before disclosure and apply controller schedules and 0009 legal holds. [Records and UU PDP](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- BR-005: While serving a _sekolah_ (school) or _madrasah_ (Islamic school), the system shall use internal IDs for matching and authorisation. Only an authorised handoff may read NIS/NISN. Missing or ambiguous required identifiers shall block a native export. [Verval PD](../architecture/external-systems.md#verval-pd-and-nisn) and [EMIS](../architecture/external-systems.md#emis)
- BR-006: While entitlement is inactive or lapsed, the system shall apply 0006 guards. Lapsed access stays read-only with reports and export available. Export creation materialises a permitted read.
- BR-007: When releasing foundation aggregates, the system shall apply fixed, immutable full-month slices and suppress a unit's counts if a category/complement has fewer than five recorded pupil-days or fewer than five distinct underlying pupils. Foundation responses shall omit pupil identifiers and partial or filtered slices.
- BR-008: When a command retries, the system shall reauthorise and use the existing key only for the same actor, unit, route, body and prior version. It shall use the accepted response for exact replay.
- BR-009: While calculating reports or files, the system shall use one source watermark across coverage and accepted marks. Native export shall require complete verified data, a verified template and no held rows. Manual handoff shall flag incomplete rows and leave their official total cells blank.

## Quality Requirements

- NFR-001: When rehearsing 40 pupils at 400 kbps and 400 ms RTT with 50 concurrent submits in one unit, the system shall load a warmed entry form within 500 ms p95 and acknowledge persistence within 3 seconds p95 after reconnect.
- NFR-002: While an offline draft is persisted, the system shall encrypt only scoped pseudonymous IDs, codes and version data with a key available in the same active browser session for at most 24 hours. Server idempotency retention is seven days. Before closing a session that cannot recover its key, the UI warns about the unsynced draft.
- NFR-003: If audit, roster or calendar is unavailable, then the system shall fail closed and preserve any local draft. If notification or file generation fails after mark commit, then the job shall retry independently with stable identity, bounded backoff and a terminal failure after at most 24 hours.
- NFR-004: When reporting across 50 authorised units of 2,000 pupils each, the system shall return the first monthly page within 2 seconds p95. It shall materialise a 200-pupil semester workbook within two minutes p95 from job start.
- NFR-005: When the UI is used at a 360px viewport with keyboard or screen reader, the system shall expose labels, focus and live sync/error states independent of colour. [Accessibility context](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

## Contract

### Operations (`attendance`)

| Operation                                | Method and path                                          | Permission                                                                                                                                                                                  | Idempotency    | Success                         | Errors (codes)                                                                                                                                                                                                                                                           | Covers                                               |
| ---------------------------------------- | -------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------- | ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------- |
| `getAttendanceRegisterPreview`           | `GET /class-groups/{classGroupId}/register-preview`      | `attendance.register.read` (principal, own class or assigned slot)                                                                                                                          | —              | 200 RegisterPreview             | `attendance-source-unavailable`, `attendance-semester-missing`, `attendance-lesson-disabled`                                                                                                                                                                             | FR-001, FR-008, FR-010, BR-001                       |
| `getAttendanceRegister`                  | `GET /registers/{registerId}`                            | `attendance.register.read` (same relation)                                                                                                                                                  | —              | 200 Register                    | shared                                                                                                                                                                                                                                                                   | FR-001, FR-003, BR-001                               |
| `createAttendanceRegister`               | `POST /registers`                                        | `attendance.register.create` (principal, own class or assigned slot)                                                                                                                        | key            | 201 Register                    | `attendance-day-closed`, `attendance-basis-conflict`, `attendance-register-exists`, `attendance-roster-mismatch`, `attendance-class-limit`, `attendance-source-unavailable`, `attendance-semester-missing`, `attendance-lesson-disabled`, `attendance-correction-window` | FR-002, FR-004, FR-008–FR-010, BR-002–BR-004, BR-008 |
| `createAttendanceCorrection`             | `POST /registers/{registerId}/corrections`               | `attendance.correction.create` (principal, own class or assigned slot)                                                                                                                      | key + If-Match | 201 Register                    | `attendance-correction-window`, `attendance-basis-conflict`, `attendance-roster-mismatch`, `attendance-exception-open`, `attendance-source-unavailable`                                                                                                                  | FR-003–FR-005, BR-004, BR-008                        |
| `listAttendanceCorrectionRequests`       | `GET /correction-requests`                               | `attendance.correction_request.read` (principal or own requests while scoped)                                                                                                               | —              | 200 CorrectionRequestPage       | shared                                                                                                                                                                                                                                                                   | FR-003, FR-012, BR-001                               |
| `createAttendanceCorrectionRequest`      | `POST /registers/{registerId}/correction-requests`       | `attendance.correction_request.create` (principal, own class or assigned slot for correction; own-class homeroom teacher or principal proposes rebase or void; non-maker principal decides) | key + If-Match | 201 CorrectionRequest           | `attendance-request-pending`, `attendance-basis-conflict`, `attendance-roster-mismatch`, `attendance-source-unavailable`                                                                                                                                                 | FR-003, FR-012, BR-004                               |
| `decideAttendanceCorrectionRequest`      | `POST /correction-requests/{correctionRequestId}/decide` | `attendance.correction_request.decide` (principal other than maker)                                                                                                                         | key + If-Match | 200 CorrectionRequest           | `same-person-refused`, `attendance-request-decided`, `attendance-basis-conflict`, `attendance-source-unavailable`                                                                                                                                                        | FR-003–FR-005, FR-012, BR-004                        |
| `listAttendanceSemesterRecaps`           | `GET /semester-recaps`                                   | `attendance.semester_recap.read` (principal, report-card operator or own class)                                                                                                             | —              | 200 SemesterRecapPage           | `attendance-semester-missing`, `attendance-source-unavailable`, `attendance-report-pending`                                                                                                                                                                              | FR-006, FR-013, BR-001, BR-009                       |
| `listAttendanceRecapClasses`             | `GET /semester-recaps/classes`                           | `attendance.semester_recap.read` (principal, report-card operator or own class)                                                                                                             | —              | 200 RecapClasses                | `attendance-semester-missing`, `attendance-source-unavailable`                                                                                                                                                                                                           | FR-006                                               |
| `listAttendanceMonthlyReports`           | `GET /monthly-reports`                                   | `attendance.monthly_report.read` (unit principal)                                                                                                                                           | —              | 200 MonthlyReportPage           | `attendance-source-unavailable`, `attendance-report-pending`                                                                                                                                                                                                             | FR-007, BR-001, BR-009                               |
| `listFoundationAttendanceMonthlyReports` | `GET /foundation/monthly-reports`                        | `attendance.foundation_report.read` (board, scoped units)                                                                                                                                   | —              | 200 FoundationMonthlyReportPage | `attendance-source-unavailable`, `attendance-report-pending`                                                                                                                                                                                                             | FR-007, BR-006, BR-007, BR-009                       |
| `createAttendanceExport`                 | `POST /exports`                                          | `attendance.export.create` (principal or authorised operator with full cohort scope)                                                                                                        | key            | 202 AttendanceExportJob         | `attendance-profile-unavailable`, `attendance-export-incomplete`, `attendance-report-pending`                                                                                                                                                                            | FR-006, FR-011, BR-005, BR-006, BR-009               |
| `getAttendanceExportJob`                 | `GET /jobs/{jobId}`                                      | `attendance.export.read` (requester with current scope and export rights)                                                                                                                   | —              | 200 AttendanceExportJob         | `attendance-source-unavailable`                                                                                                                                                                                                                                          | FR-011, BR-004, BR-006                               |

Tag all operations `attendance`. Summaries in table order: `Siapkan absensi kelas`, `Lihat absensi`, `Kirim absensi`, `Koreksi absensi`, `Lihat pengajuan koreksi`, `Ajukan koreksi`, `Putuskan pengajuan koreksi`, `Lihat rekap semester`, `Lihat rombel rekap semester`, `Lihat rekap bulanan sekolah`, `Lihat rekap bulanan yayasan`, `Siapkan unduhan absensi`, `Lihat status unduhan`. Describe respectively preview basis, accepted register, complete submission, appended correction, request queue, proposal, independent decision, pupil totals, classes to pick a recap from, class totals, disclosed unit totals, workbook job and protected retrieval.

Seed register read/create and correction create to homeroom and principal with the stated relation checks.
Seed request read/create to those roles and review to principal and authorised acting principal, subject to
the independent-person check. The lesson role can receive the same register permissions only with an
assigned-slot relation and receives no daily scope from that grant. Seed unit monthly reporting to principal,
semester/export reads to the specified unit roles and foundation report read to board. When an allowed
class is outside the dated relation, return 404.

Use `X-Unit-ID` except foundation GET, which uses `X-Foundation-ID`. All path IDs are UUIDv7. Correction and review actions take the quoted parent register or request version respectively. Approval also compares the stored proposed register version. Missing header: 428. Version mismatch: 412 with current version. Exact authorised replay precedes version comparison and returns `Idempotent-Replayed: true`. Failure of a guard or 503 does not claim the key. Lists default to 50 and cap at 200. Cursors bind scope, filters, order tuple and watermark. A cursor for another scope/filters is invalid. A retired watermark returns `attendance-report-pending` and requests a restart. Shared identity, membership, permission, entitlement, validation, rate-limit, idempotency and version errors use the conventions.

| Operation                              | Request components                        |
| -------------------------------------- | ----------------------------------------- |
| getAttendanceRegisterPreview           | ClassGroupPath, PreviewQuery              |
| getAttendanceRegister                  | RegisterPath                              |
| createAttendanceRegister               | RegisterCreate                            |
| createAttendanceCorrection             | RegisterPath, CorrectionCreate            |
| listAttendanceCorrectionRequests       | CorrectionRequestQuery                    |
| createAttendanceCorrectionRequest      | RegisterPath, CorrectionProposal          |
| decideAttendanceCorrectionRequest      | CorrectionRequestPath, CorrectionDecision |
| listAttendanceSemesterRecaps           | SemesterRecapQuery                        |
| listAttendanceRecapClasses             | RecapClassesQuery                         |
| listAttendanceMonthlyReports           | MonthQuery                                |
| listFoundationAttendanceMonthlyReports | MonthQuery                                |
| createAttendanceExport                 | AttendanceExportCreate                    |
| getAttendanceExportJob                 | JobPath                                   |

Orders are `createdAt DESC,id DESC` for requests, `studentId,id` for semester rows, `classGroupId,id` for unit reports and `unitId,id` for board reports. For semester exports and recaps, last eligible placement at or before the report cutoff selects the cohort. Include pupils who left the unit if their last placement within the unit qualifies. Principals report all within-unit semester facts for that pupil. A homeroom response omits all marks outside the teacher's dated authority and declares its partial scope. Use the report as-of school day for a current month or semester.

### Schemas

```yaml
components:
  schemas:
    AttendanceID:
      {
        "type": "string",
        "maxLength": 36,
        "format": "uuid",
        "pattern": "^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$",
      }
    SchoolDay: { "type": "string", "maxLength": 10, "format": "date" }
    AttendanceInstant: { "type": "string", "maxLength": 30, "format": "date-time", "pattern": "Z$" }
    AttendanceMonth: { "type": "string", "maxLength": 7, "pattern": "^[0-9]{4}-(0[1-9]|1[0-2])$" }
    AttendanceDigest: { "type": "string", "maxLength": 64, "pattern": "^[0-9a-f]{64}$" }
    AttendanceLabel:
      { "type": "string", "maxLength": 160, "minLength": 1, "pattern": "^[^\\x00-\\x1F\\x7F]+$" }
    AttendanceYear: { "type": "string", "maxLength": 9, "pattern": "^[0-9]{4}/[0-9]{4}$" }
    AttendanceStatus:
      { "type": "string", "maxLength": 5, "enum": ["hadir", "sakit", "izin", "alpa"] }
    AttendanceVariant: { "type": "string", "maxLength": 6, "enum": ["daily", "lesson"] }
    AttendanceReason:
      {
        "type": "string",
        "maxLength": 21,
        "enum":
          [
            "entry_error",
            "guardian_confirmation",
            "roster_change",
            "calendar_change",
            "reviewed_evidence",
          ],
      }
    AttendanceRequestKind: { "type": "string", "maxLength": 6, "enum": ["amend", "rebase", "void"] }
    AttendanceRequestStatus:
      { "type": "string", "maxLength": 8, "enum": ["pending", "approved", "rejected", "stale"] }
    AttendanceExportProfile:
      {
        "type": "string",
        "maxLength": 21,
        "enum": ["erapor_reference_v1", "madrasah_reference_v1", "erapor_native"],
      }
    AttendanceExportPurpose:
      {
        "type": "string",
        "maxLength": 23,
        "enum": ["report_card_preparation", "attendance_archiving"],
      }
    AttendanceCoverage:
      { "type": "string", "maxLength": 10, "enum": ["complete", "incomplete", "held", "pending"] }
    AttendanceCount: { "type": "integer", "format": "int32", "minimum": 0 }
    AttendanceVersion: { "type": "integer", "format": "int32", "minimum": 1 }
    AttendanceCursor:
      { "type": "string", "maxLength": 512, "minLength": 1, "pattern": "^[A-Za-z0-9_-]+$" }
    AttendanceKey:
      { "type": "string", "maxLength": 64, "minLength": 1, "pattern": "^[A-Za-z0-9_-]+$" }
    AttendanceIfMatch: { "type": "string", "maxLength": 12, "pattern": '^"[1-9][0-9]{0,9}"$' }
    ClassGroupPath:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["classGroupId"],
        "properties": { "classGroupId": { "$ref": "#/components/schemas/AttendanceID" } },
      }
    RegisterPath:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["registerId"],
        "properties": { "registerId": { "$ref": "#/components/schemas/AttendanceID" } },
      }
    CorrectionRequestPath:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["correctionRequestId"],
        "properties": { "correctionRequestId": { "$ref": "#/components/schemas/AttendanceID" } },
      }
    JobPath:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["jobId"],
        "properties": { "jobId": { "$ref": "#/components/schemas/AttendanceID" } },
      }
    PreviewQuery:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["schoolDay"],
        "properties":
          {
            "schoolDay": { "$ref": "#/components/schemas/SchoolDay" },
            "lessonSlotId": { "$ref": "#/components/schemas/AttendanceID" },
          },
      }
    RegisterMark:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["studentId", "status", "late"],
        "properties":
          {
            "studentId": { "$ref": "#/components/schemas/AttendanceID" },
            "status": { "$ref": "#/components/schemas/AttendanceStatus" },
            "late": { "type": "boolean" },
          },
        "allOf":
          [
            {
              "if": { "properties": { "status": { "const": "hadir" } } },
              "else": { "properties": { "late": { "const": false } } },
            },
          ],
      }
    PreviewStudent:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["studentId", "displayName"],
        "properties":
          {
            "studentId": { "$ref": "#/components/schemas/AttendanceID" },
            "displayName": { "$ref": "#/components/schemas/AttendanceLabel" },
          },
      }
    RegisterPreview:
      {
        "type": "object",
        "additionalProperties": false,
        "required":
          [
            "classGroupId",
            "schoolDay",
            "semesterId",
            "schoolYear",
            "semesterNumber",
            "previewBasis",
            "workingDay",
            "eligible",
            "students",
          ],
        "properties":
          {
            "classGroupId": { "$ref": "#/components/schemas/AttendanceID" },
            "schoolDay": { "$ref": "#/components/schemas/SchoolDay" },
            "semesterId": { "$ref": "#/components/schemas/AttendanceID" },
            "schoolYear": { "$ref": "#/components/schemas/AttendanceYear" },
            "semesterNumber": { "type": "integer", "format": "int32", "minimum": 1, "maximum": 2 },
            "previewBasis": { "$ref": "#/components/schemas/AttendanceDigest" },
            "workingDay": { "type": "boolean" },
            "eligible": { "type": "boolean" },
            "students":
              {
                "type": "array",
                "minItems": 0,
                "maxItems": 200,
                "items": { "$ref": "#/components/schemas/PreviewStudent" },
              },
            "lessonSlotId": { "$ref": "#/components/schemas/AttendanceID" },
            "correctionClosesAt": { "$ref": "#/components/schemas/AttendanceInstant" },
            "register": { "$ref": "#/components/schemas/Register" },
            "reason":
              {
                "type": "string",
                "maxLength": 19,
                "enum":
                  [
                    "future",
                    "holiday",
                    "outside_school_week",
                    "empty_roster",
                    "class_limit",
                    "window_closed",
                  ],
              },
          },
      }
    RegisterCreate:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["classGroupId", "schoolDay", "previewBasis", "marks"],
        "properties":
          {
            "classGroupId": { "$ref": "#/components/schemas/AttendanceID" },
            "schoolDay": { "$ref": "#/components/schemas/SchoolDay" },
            "lateEntryReason": { "$ref": "#/components/schemas/AttendanceReason" },
            "previewBasis": { "$ref": "#/components/schemas/AttendanceDigest" },
            "marks":
              {
                "type": "array",
                "minItems": 1,
                "maxItems": 200,
                "items": { "$ref": "#/components/schemas/RegisterMark" },
              },
            "lessonSlotId": { "$ref": "#/components/schemas/AttendanceID" },
          },
      }
    Register:
      {
        "type": "object",
        "additionalProperties": false,
        "required":
          [
            "id",
            "classGroupId",
            "schoolDay",
            "semesterId",
            "variant",
            "state",
            "version",
            "updatedAt",
            "marks",
          ],
        "properties":
          {
            "id": { "$ref": "#/components/schemas/AttendanceID" },
            "classGroupId": { "$ref": "#/components/schemas/AttendanceID" },
            "schoolDay": { "$ref": "#/components/schemas/SchoolDay" },
            "semesterId": { "$ref": "#/components/schemas/AttendanceID" },
            "variant": { "$ref": "#/components/schemas/AttendanceVariant" },
            "state": { "type": "string", "maxLength": 8, "enum": ["accepted", "held", "voided"] },
            "version": { "$ref": "#/components/schemas/AttendanceVersion" },
            "updatedAt": { "$ref": "#/components/schemas/AttendanceInstant" },
            "marks":
              {
                "type": "array",
                "minItems": 1,
                "maxItems": 200,
                "items": { "$ref": "#/components/schemas/RegisterMark" },
              },
            "lessonSlotId": { "$ref": "#/components/schemas/AttendanceID" },
            "correctionClosesAt": { "$ref": "#/components/schemas/AttendanceInstant" },
            "lastReason": { "$ref": "#/components/schemas/AttendanceReason" },
          },
      }
    CorrectionCreate:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["previewBasis", "reason", "marks"],
        "properties":
          {
            "previewBasis": { "$ref": "#/components/schemas/AttendanceDigest" },
            "reason": { "$ref": "#/components/schemas/AttendanceReason" },
            "marks":
              {
                "type": "array",
                "minItems": 1,
                "maxItems": 200,
                "items": { "$ref": "#/components/schemas/RegisterMark" },
              },
          },
      }
    CorrectionProposal:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["previewBasis", "reason", "kind"],
        "properties":
          {
            "previewBasis": { "$ref": "#/components/schemas/AttendanceDigest" },
            "reason": { "$ref": "#/components/schemas/AttendanceReason" },
            "kind": { "$ref": "#/components/schemas/AttendanceRequestKind" },
            "marks":
              {
                "type": "array",
                "minItems": 1,
                "maxItems": 200,
                "items": { "$ref": "#/components/schemas/RegisterMark" },
              },
          },
        "allOf":
          [
            {
              "if": { "properties": { "kind": { "const": "void" } } },
              "then": { "not": { "required": ["marks"] } },
              "else": { "required": ["marks"] },
            },
          ],
      }
    CorrectionDecision:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["decision", "reason"],
        "properties":
          {
            "decision": { "type": "string", "maxLength": 7, "enum": ["approve", "reject"] },
            "reason": { "$ref": "#/components/schemas/AttendanceReason" },
          },
      }
    CorrectionRequest:
      {
        "type": "object",
        "additionalProperties": false,
        "required":
          [
            "id",
            "registerId",
            "baseVersion",
            "previewBasis",
            "kind",
            "reason",
            "makerStaffId",
            "status",
            "version",
            "createdAt",
          ],
        "properties":
          {
            "id": { "$ref": "#/components/schemas/AttendanceID" },
            "registerId": { "$ref": "#/components/schemas/AttendanceID" },
            "baseVersion": { "$ref": "#/components/schemas/AttendanceVersion" },
            "previewBasis": { "$ref": "#/components/schemas/AttendanceDigest" },
            "kind": { "$ref": "#/components/schemas/AttendanceRequestKind" },
            "reason": { "$ref": "#/components/schemas/AttendanceReason" },
            "makerStaffId": { "$ref": "#/components/schemas/AttendanceID" },
            "status": { "$ref": "#/components/schemas/AttendanceRequestStatus" },
            "version": { "$ref": "#/components/schemas/AttendanceVersion" },
            "createdAt": { "$ref": "#/components/schemas/AttendanceInstant" },
            "marks":
              {
                "type": "array",
                "minItems": 1,
                "maxItems": 200,
                "items": { "$ref": "#/components/schemas/RegisterMark" },
              },
            "reviewerStaffId": { "$ref": "#/components/schemas/AttendanceID" },
            "decidedAt": { "$ref": "#/components/schemas/AttendanceInstant" },
            "decisionReason": { "$ref": "#/components/schemas/AttendanceReason" },
            "appliedVersion": { "$ref": "#/components/schemas/AttendanceVersion" },
          },
      }
    CorrectionRequestQuery:
      {
        "type": "object",
        "additionalProperties": false,
        "required": [],
        "properties":
          {
            "limit":
              { "type": "integer", "format": "int32", "minimum": 1, "maximum": 200, "default": 50 },
            "cursor": { "$ref": "#/components/schemas/AttendanceCursor" },
            "status": { "$ref": "#/components/schemas/AttendanceRequestStatus" },
            "classGroupId": { "$ref": "#/components/schemas/AttendanceID" },
          },
      }
    SemesterRecapQuery:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["semesterId", "classGroupId"],
        "properties":
          {
            "semesterId": { "$ref": "#/components/schemas/AttendanceID" },
            "classGroupId": { "$ref": "#/components/schemas/AttendanceID" },
            "limit":
              { "type": "integer", "format": "int32", "minimum": 1, "maximum": 200, "default": 50 },
            "cursor": { "$ref": "#/components/schemas/AttendanceCursor" },
          },
      }
    RecapClassesQuery:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["semesterId"],
        "properties": { "semesterId": { "$ref": "#/components/schemas/AttendanceID" } },
      }
    MonthQuery:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["month"],
        "properties":
          {
            "month": { "$ref": "#/components/schemas/AttendanceMonth" },
            "limit":
              { "type": "integer", "format": "int32", "minimum": 1, "maximum": 200, "default": 50 },
            "cursor": { "$ref": "#/components/schemas/AttendanceCursor" },
          },
      }
    DailyTotals:
      {
        "type": "object",
        "additionalProperties": false,
        "required":
          ["expected", "recorded", "hadir", "sakit", "izin", "alpa", "late", "missing", "held"],
        "properties":
          {
            "expected": { "$ref": "#/components/schemas/AttendanceCount" },
            "recorded": { "$ref": "#/components/schemas/AttendanceCount" },
            "hadir": { "$ref": "#/components/schemas/AttendanceCount" },
            "sakit": { "$ref": "#/components/schemas/AttendanceCount" },
            "izin": { "$ref": "#/components/schemas/AttendanceCount" },
            "alpa": { "$ref": "#/components/schemas/AttendanceCount" },
            "late": { "$ref": "#/components/schemas/AttendanceCount" },
            "missing": { "$ref": "#/components/schemas/AttendanceCount" },
            "held": { "$ref": "#/components/schemas/AttendanceCount" },
          },
      }
    SemesterRecap:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["id", "studentId", "displayName", "coverage", "totals"],
        "properties":
          {
            "id": { "$ref": "#/components/schemas/AttendanceID" },
            "studentId": { "$ref": "#/components/schemas/AttendanceID" },
            "displayName": { "$ref": "#/components/schemas/AttendanceLabel" },
            "coverage": { "$ref": "#/components/schemas/AttendanceCoverage" },
            "totals": { "$ref": "#/components/schemas/DailyTotals" },
          },
      }
    MonthlyReport:
      {
        "type": "object",
        "additionalProperties": false,
        "required":
          [
            "id",
            "classGroupId",
            "classLabel",
            "coverage",
            "totals",
            "heldRegisters",
            "noticeFailures",
            "missingRegisters",
          ],
        "properties":
          {
            "id": { "$ref": "#/components/schemas/AttendanceID" },
            "classGroupId": { "$ref": "#/components/schemas/AttendanceID" },
            "classLabel": { "$ref": "#/components/schemas/AttendanceLabel" },
            "coverage": { "$ref": "#/components/schemas/AttendanceCoverage" },
            "totals": { "$ref": "#/components/schemas/DailyTotals" },
            "noticeFailures": { "$ref": "#/components/schemas/AttendanceCount" },
            "heldRegisters": { "$ref": "#/components/schemas/AttendanceCount" },
            "missingRegisters": { "$ref": "#/components/schemas/AttendanceCount" },
          },
      }
    FoundationMonthlyReport:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["id", "unitId", "unitName", "coverage"],
        "properties":
          {
            "id": { "$ref": "#/components/schemas/AttendanceID" },
            "unitId": { "$ref": "#/components/schemas/AttendanceID" },
            "unitName": { "$ref": "#/components/schemas/AttendanceLabel" },
            "coverage":
              { "type": "string", "maxLength": 10, "enum": ["released", "suppressed", "pending"] },
            "totals": { "$ref": "#/components/schemas/DailyTotals" },
          },
      }
    CorrectionRequestPage:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["items"],
        "properties":
          {
            "items":
              {
                "type": "array",
                "minItems": 0,
                "maxItems": 200,
                "items": { "$ref": "#/components/schemas/CorrectionRequest" },
              },
            "nextCursor": { "$ref": "#/components/schemas/AttendanceCursor" },
          },
      }
    RecapClass:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["id", "name"],
        "properties":
          {
            "id": { "$ref": "#/components/schemas/AttendanceID" },
            "name": { "type": "string", "maxLength": 50, "pattern": "^[^\\x00-\\x1f]*$" },
          },
      }
    RecapClasses:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["items"],
        "properties":
          {
            "items":
              {
                "type": "array",
                "maxItems": 500,
                "items": { "$ref": "#/components/schemas/RecapClass" },
              },
          },
      }
    SemesterRecapPage:
      {
        "type": "object",
        "additionalProperties": false,
        "required":
          [
            "fromDay",
            "throughDay",
            "asOfDay",
            "watermark",
            "semesterId",
            "classGroupId",
            "schoolYear",
            "semesterNumber",
            "scope",
            "items",
          ],
        "properties":
          {
            "fromDay": { "$ref": "#/components/schemas/SchoolDay" },
            "throughDay": { "$ref": "#/components/schemas/SchoolDay" },
            "asOfDay": { "$ref": "#/components/schemas/SchoolDay" },
            "watermark": { "$ref": "#/components/schemas/AttendanceDigest" },
            "semesterId": { "$ref": "#/components/schemas/AttendanceID" },
            "classGroupId": { "$ref": "#/components/schemas/AttendanceID" },
            "schoolYear": { "$ref": "#/components/schemas/AttendanceYear" },
            "semesterNumber": { "type": "integer", "format": "int32", "minimum": 1, "maximum": 2 },
            "scope":
              { "type": "string", "maxLength": 15, "enum": ["full_unit", "authorised_days"] },
            "items":
              {
                "type": "array",
                "minItems": 0,
                "maxItems": 200,
                "items": { "$ref": "#/components/schemas/SemesterRecap" },
              },
            "nextCursor": { "$ref": "#/components/schemas/AttendanceCursor" },
          },
      }
    MonthlyReportPage:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["fromDay", "throughDay", "asOfDay", "watermark", "month", "items"],
        "properties":
          {
            "fromDay": { "$ref": "#/components/schemas/SchoolDay" },
            "throughDay": { "$ref": "#/components/schemas/SchoolDay" },
            "asOfDay": { "$ref": "#/components/schemas/SchoolDay" },
            "watermark": { "$ref": "#/components/schemas/AttendanceDigest" },
            "month": { "$ref": "#/components/schemas/AttendanceMonth" },
            "items":
              {
                "type": "array",
                "minItems": 0,
                "maxItems": 200,
                "items": { "$ref": "#/components/schemas/MonthlyReport" },
              },
            "nextCursor": { "$ref": "#/components/schemas/AttendanceCursor" },
          },
      }
    FoundationMonthlyReportPage:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["fromDay", "throughDay", "asOfDay", "watermark", "month", "items"],
        "properties":
          {
            "fromDay": { "$ref": "#/components/schemas/SchoolDay" },
            "throughDay": { "$ref": "#/components/schemas/SchoolDay" },
            "asOfDay": { "$ref": "#/components/schemas/SchoolDay" },
            "watermark": { "$ref": "#/components/schemas/AttendanceDigest" },
            "month": { "$ref": "#/components/schemas/AttendanceMonth" },
            "items":
              {
                "type": "array",
                "minItems": 0,
                "maxItems": 200,
                "items": { "$ref": "#/components/schemas/FoundationMonthlyReport" },
              },
            "nextCursor": { "$ref": "#/components/schemas/AttendanceCursor" },
          },
      }
    AttendanceExportCreate:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["semesterId", "classGroupId", "watermark", "purpose", "profile"],
        "properties":
          {
            "semesterId": { "$ref": "#/components/schemas/AttendanceID" },
            "classGroupId": { "$ref": "#/components/schemas/AttendanceID" },
            "watermark": { "$ref": "#/components/schemas/AttendanceDigest" },
            "purpose": { "$ref": "#/components/schemas/AttendanceExportPurpose" },
            "profile": { "$ref": "#/components/schemas/AttendanceExportProfile" },
            "templateRevision":
              { "type": "string", "maxLength": 64, "minLength": 1, "pattern": "^[A-Za-z0-9_-]+$" },
          },
        "allOf":
          [
            {
              "if": { "properties": { "profile": { "const": "erapor_native" } } },
              "then": { "required": ["templateRevision"] },
              "else": { "not": { "required": ["templateRevision"] } },
            },
          ],
      }
    AttendanceExportJob:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["id", "status", "progress", "profile", "watermark", "expiresAt", "version"],
        "properties":
          {
            "id": { "$ref": "#/components/schemas/AttendanceID" },
            "status":
              {
                "type": "string",
                "maxLength": 9,
                "enum": ["queued", "running", "succeeded", "failed"],
              },
            "progress": { "type": "integer", "format": "int32", "minimum": 0, "maximum": 100 },
            "profile": { "$ref": "#/components/schemas/AttendanceExportProfile" },
            "watermark": { "$ref": "#/components/schemas/AttendanceDigest" },
            "expiresAt": { "$ref": "#/components/schemas/AttendanceInstant" },
            "version": { "$ref": "#/components/schemas/AttendanceVersion" },
            "resultUrl":
              { "type": "string", "maxLength": 2048, "format": "uri", "pattern": "^https://" },
            "fileName": { "type": "string", "maxLength": 160, "pattern": "^[A-Za-z0-9_.-]+$" },
            "errorCode":
              {
                "type": "string",
                "maxLength": 30,
                "enum":
                  [
                    "attendance-profile-unavailable",
                    "attendance-export-incomplete",
                    "attendance-source-unavailable",
                    "not-found",
                    "scope-changed",
                  ],
              },
          },
      }
    AttendanceProblemItem:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["location", "message"],
        "properties":
          {
            "location": { "type": "string", "maxLength": 120 },
            "message": { "type": "string", "maxLength": 240 },
          },
      }
    AttendanceProblem:
      {
        "type": "object",
        "additionalProperties": false,
        "required": ["type", "title", "status"],
        "properties":
          {
            "type": { "type": "string", "maxLength": 200, "format": "uri" },
            "title": { "type": "string", "maxLength": 120 },
            "status": { "type": "integer", "format": "int32", "minimum": 400, "maximum": 599 },
            "detail": { "type": "string", "maxLength": 500 },
            "errors":
              {
                "type": "array",
                "minItems": 0,
                "maxItems": 200,
                "items": { "$ref": "#/components/schemas/AttendanceProblemItem" },
              },
            "currentVersion": { "$ref": "#/components/schemas/AttendanceVersion" },
          },
      }
```

Write headers use AttendanceKey and AttendanceIfMatch. Scoped GETs have no request body. Error responses use AttendanceProblem in the common RFC 9457 envelope. A held or voided Register returns the prior accepted marks for authorised review, never as effective counts. Dates are inclusive. Display the given unit's instant timezone and label school dates as WIB. Corrections and proposals carry the current preview basis. Mark subsets are permitted for amendments only. Decision reasons are enumerated; no caller supplies actor, scope or commit timestamps. The export result URL appears only on a successful authorised GET. Expired artifacts return `404 not-found`. For a pending board month `asOfDay` is the query day and each row is `pending` without totals. Unit monthly report notices expose only aggregate terminal failures.

### Errors

| Code                             | Status | Title (shown to users)                  | When                                                                                                              |
| -------------------------------- | ------ | --------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| `attendance-source-unavailable`  | 503    | Data presensi belum bisa diperiksa      | Roster, policy, audit or report evidence is temporarily inaccessible.                                             |
| `attendance-semester-missing`    | 422    | Semester belum tersedia                 | No effective semester or a requested semester/class pair is invalid in scope.                                     |
| `attendance-lesson-disabled`     | 403    | Presensi pelajaran belum tersedia       | Lesson flag, opt-in or timetable dependency is unavailable.                                                       |
| `attendance-day-closed`          | 422    | Tanggal ini bukan hari masuk            | Future or non-working school day.                                                                                 |
| `attendance-basis-conflict`      | 409    | Data rombel atau kalender berubah       | Preview digest no longer matches, or a daily pupil claim conflicts with another accepted class.                   |
| `attendance-register-exists`     | 409    | Presensi rombel sudah tercatat          | Natural key matches a register previously accepted by a different command.                                        |
| `attendance-roster-mismatch`     | 422    | Daftar murid perlu diperiksa            | Missing, duplicate or ineligible mark, or empty roster.                                                           |
| `attendance-class-limit`         | 422    | Jumlah murid melebihi batas             | In-scope class has more than 200 eligible students.                                                               |
| `attendance-correction-window`   | 409    | Masa pengisian atau koreksi sudah lewat | The routine entry or amendment deadline passed. A principal may record a late first entry with an audited reason. |
| `attendance-exception-open`      | 409    | Presensi perlu ditinjau                 | Held register requires principal review.                                                                          |
| `attendance-request-pending`     | 409    | Masih ada pengajuan koreksi             | One request for the register is already pending.                                                                  |
| `attendance-request-decided`     | 409    | Pengajuan sudah diproses                | Request terminal or superseded.                                                                                   |
| `same-person-refused`            | 422    | Persetujuan harus oleh orang lain       | Maker and reviewer identify the same person.                                                                      |
| `attendance-report-pending`      | 409    | Rekap belum siap                        | Report generation, recomputation or a requested historical watermark is unavailable.                              |
| `attendance-profile-unavailable` | 422    | Format unduhan belum tersedia           | Profile and template unsupported for the current institution/version.                                             |
| `attendance-export-incomplete`   | 422    | Rekap belum lengkap untuk format ini    | Held/unrecorded pupil-days, missing required identity, or no verified profile matches.                            |

### Events

| Event                           | Published when                          | Payload             | Consumers                                                         |
| ------------------------------- | --------------------------------------- | ------------------- | ----------------------------------------------------------------- |
| `attendance.register_submitted` | First effective revision commits        | RegisterSubmittedV1 | attendance coverage projection and guardian notice reconciliation |
| `attendance.register_revised`   | Amendment, hold, rebase or void commits | RegisterRevisedV1   | attendance coverage projection and guardian notice reconciliation |

```yaml
components:
  schemas:
    RegisterSubmittedV1:
      type: object
      additionalProperties: false
      required: [register_id, unit_id, class_group_id, semester_id, school_day, variant, revision]
      properties:
        register_id: { type: string, format: uuid, maxLength: 36 }
        unit_id: { type: string, format: uuid, maxLength: 36 }
        class_group_id: { type: string, format: uuid, maxLength: 36 }
        semester_id: { type: string, format: uuid, maxLength: 36 }
        school_day: { type: string, format: date, maxLength: 10 }
        variant: { type: string, enum: [daily, lesson], maxLength: 6 }
        revision: { type: integer, format: int32, const: 1 }
    RegisterRevisedV1:
      type: object
      additionalProperties: false
      required:
        [register_id, unit_id, class_group_id, semester_id, school_day, variant, revision, change]
      properties:
        register_id: { type: string, format: uuid, maxLength: 36 }
        unit_id: { type: string, format: uuid, maxLength: 36 }
        class_group_id: { type: string, format: uuid, maxLength: 36 }
        semester_id: { type: string, format: uuid, maxLength: 36 }
        school_day: { type: string, format: date, maxLength: 10 }
        variant: { type: string, enum: [daily, lesson], maxLength: 6 }
        revision: { type: integer, format: int32, minimum: 2 }
        change: { type: string, enum: [amended, held, rebased, voided], maxLength: 7 }
```

Use outbox, at-least-once delivery and `event.Once`. Payloads identify registers and contain no pupil names, marks, student IDs, reasons or addresses. A consumer reads the latest committed effective state; an out-of-order event cannot restore an older decision. The following upstream payloads are used unchanged. Events are invalidation hints; authoritative comparisons query the owning ports. Jobs advance distinct coverage and notice checkpoints.

| Consumed event             | Owner and declared payload                                                    | Effect                                                                                                       |
| -------------------------- | ----------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| `roster.enrolment_changed` | [0007 Events](0007-school-structure-and-people.md#events), EnrolmentChangedV1 | Recheck coverage and accepted snapshots from its effective date in scope.                                    |
| `roster.homeroom_assigned` | [0007 Events](0007-school-structure-and-people.md#events), HomeroomAssignedV1 | Recheck read/write scope; prior marks remain valid unless their underlying eligibility changed.              |
| `setting.policy_changed`   | [0010 Events](0010-settings-and-numbering.md#events), PolicyChangedV1         | Refresh affected calendar slices and check accepted snapshots if the key belongs to the attendance calendar. |

### Module contracts

#### Module contracts exposed

```go
// modules/attendance/contract.go
type AbsenceRecap struct {
    Sick, Excused, Unexcused int32
    Complete bool
    Watermark string
}

type Service interface {
    SemesterAbsences(ctx context.Context, student people.StudentID, semester roster.SemesterID) (AbsenceRecap, error)
}
```

`SemesterAbsences` requires the caller's authenticated tenant context, the same attendance entitlement and secured per-pupil scope as semester recap, with a sensitive-read audit entry before return. For callers without full eligible days it returns incomplete. A consumer must treat incomplete totals as unverified and request completion before issuing an official report. The grading consumer can adopt this contract when its roadmap slice is built.

#### Release v0.4.0, for 0025

**Guardian-day projection.**

```go
type GuardianDayKey struct {
    Day value.Date
    ID value.ID
}

type GuardianDay struct {
    Key GuardianDayKey
    State string
    Late *bool
}

type GuardianDayPage struct {
    Items []GuardianDay
    Next *GuardianDayKey
    Watermark string
}

GuardianDays(ctx context.Context, student people.StudentID, semester roster.SemesterID, from, to value.Date, after *GuardianDayKey, limit int32) (GuardianDayPage, error)
```

Read the authorised pupil and dated semester within the selected tenant. Apply the attendance read gate
and `attendance.guardian_day.read` with 0025's current guardian role, child authority and consent checks.
Project at most 31 eligible school days per page from one daily coverage watermark and its effective marks,
ordered by day and stable ID descending. Present marks carry `late`; other states omit it. Return `sick`,
`excused` or `unexcused` for those effective marks, `under_review` for held coverage and `unrecorded` for voided
or missing marks. Holidays emit no row. Unavailable coverage returns an error so 0025 can distinguish it from
an empty page. Use the 0025 protected read audit before delivery. Staff registers and exports use the same
effective dataset.

#### Module contracts consumed

Reuse the following as declared. Signatures show their original types; packages in other modules are qualified where the name is used from a consumer.

```go
// 0007 roster
ClassGroupOf(ctx context.Context, s people.StudentID, on value.Date) (ClassGroupID, error)
StudentsIn(ctx context.Context, c ClassGroupID, on value.Date) ([]people.StudentID, error)
HomeroomOf(ctx context.Context, c ClassGroupID, on value.Date) (people.StaffID, error)
CurrentSemester(ctx context.Context, on value.Date) (SemesterInfo, error)
ClassGroupsLedBy(ctx context.Context, s people.StaffID, on value.Date) ([]ClassGroupID, error)
// 0007 people
StudentsByIDs(ctx context.Context, ids []StudentID) ([]StudentInfo, error)
GuardiansOf(ctx context.Context, id StudentID) ([]GuardianInfo, error)
GuardianAuthority(ctx context.Context, student StudentID, guardian GuardianID, on value.Date) (authorityID value.ID, validFrom value.Date, validUntil *value.Date, err error)
Staff(ctx context.Context, id StaffID, on value.Date) (StaffInfo, error)
// 0005 access
CurrentStaff(ctx context.Context) (value.ID, error)
Can(ctx context.Context, permission string, target Target) error
Filter(ctx context.Context, permission string, on value.Date) (Filter, error)
// 0006 entitlement
Check(ctx context.Context, module string, write bool) error
State(ctx context.Context, unit org.UnitID, module string, on value.Date) (State, error)
// 0010 setting
Policy(ctx context.Context, key string, on value.Date, out any) error
// 0009 audit and privacy
Record(ctx context.Context, tx pgx.Tx, e Entry) error
RecordRead(ctx context.Context, r Read) error
HasConsent(ctx context.Context, student people.StudentID, guardian people.GuardianID, purpose string) (bool, error)
// 0004 org and document
Unit(ctx context.Context, id UnitID) (UnitInfo, error)
UnitsOfFoundation(ctx context.Context, f FoundationID) ([]UnitInfo, error)
DownloadURL(ctx context.Context, key string) (string, error)
```

0003 session middleware supplies the authenticated subject. Use 0004's foundation scope and 0005 relation checks: `access.Target{ClassGroupID: &id, On: day}` plus the current-day relation for homeroom access, and `StudentID` where accessing a pupil record. School dates come from the injected clock. Use `people.Staff`'s stable PersonID on both sides of an approval. The HTTP role, and attendance scope's assigned-slot guard when applicable, both pass. Unit principals can grant report-card export to an authorised operator per 0005. The 0008 generic export source remains suitable for simpler tabular projections; this workflow owns its bounded profile-aware workbook because it needs a frozen report watermark and format-specific metadata. The existing 0015 `Enqueue(ctx context.Context, tx pgx.Tx, m Message) error` takes staff recipients or specific address templates, so it cannot accept a guardian attendance notice as-is.

- **0007 roster (declared in spec 0007)**. Add scoped working facts without changing any existing signature. For completeness and revisions, enumerate authorised live class IDs for a bounded range (maximum one school year), then call existing `StudentsIn`. For mutation, a guard reads/locks a class/day fact version through the owning roster contract in the same transaction, including relevant effective placement and staff-authority writes. Acquire in sort order for cross-class facts. Read-only snapshots repeat if the owner watermark changes during collection.
- **0010 settings (declared in spec 0010)**. Register attendance keys through its existing KeyDef interface. To prevent policy changes racing a write, add a scoped transactional calendar revision guard. A relevant setting write takes the same lock and advances the revision. There is no public holidays feed dependency.
- **0015 notifications (declared in spec 0015)**. Add a scoped guardian decision port and compatible templates. Notify owns resolution to a verified, authenticated guardian channel, rechecks the child/guardian authority and consent immediately before provider handoff, and never relies on an email passed by attendance. If guardian account/channel support is absent, the port suppresses delivery with a visible staff disposition. Do not use an unverified fallback.
- **0009 privacy (declared in spec 0009).** Apply the child-specific `guardian_attendance` purpose to each guardian notice.
- **Academic timetable**. Lesson flag requires a separately approved academic slot lookup contract. No timetable API from v0.4.0 is assumed. Below is the required additive boundary, owned by academic in the timetable spec, gated independently of daily attendance.

```go
// Declared in 0007 (roster); these methods do not alter the five roster readers.
AttendanceClassGroups(ctx context.Context, from, through value.Date) ([]ClassGroupID, error)
LockAttendanceFacts(ctx context.Context, tx pgx.Tx, class ClassGroupID, on value.Date) (revision int64, err error)
// Declared in 0010 (setting).
LockAttendanceCalendar(ctx context.Context, tx pgx.Tx, on value.Date) (revision int64, err error)
// Declared in 0015 (notify). Transactional update; stable source per unit and notice intent.
type GuardianAttendanceIntent struct {
    SourceKey string
    Child people.StudentID
    Guardian people.GuardianID
    AuthorityVersion value.ID
    IntentRevision int32
    Eligible bool
    LinkTarget value.ID // suppress if no authenticated route for this guardian and child
}
ReconcileGuardianAttendanceNotice(ctx context.Context, tx pgx.Tx, intent GuardianAttendanceIntent) error
// Proposed to academic. Invalid or another unit's slot is not-found.
type AttendanceSlot struct {
    ID value.ID
    ClassGroupID roster.ClassGroupID
    Teacher people.StaffID
    SchoolDay value.Date
    StartsAt, EndsAt time.Time
    Version int32
    Cancelled bool
}
LockAttendanceSlot(ctx context.Context, tx pgx.Tx, id value.ID) (AttendanceSlot, error)
```

## Data

Schema `attendance`. All rows below have `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`, ENABLE and FORCE RLS, ADR 0006 policies and usage grants for `cendekia_app`. Grant SELECT and INSERT on immutable tables, and UPDATE on named projections and workflows only. No application DELETE on history. Within the module use composite `(unit_id,id)` foreign keys and unique indexes. References to other modules are scoped IDs resolved through contracts. Jobs enter the saved actor's revalidated scope. The board aggregate table has the foundation read policy on allowed unit IDs with no write in a foundation context. Private object keys are scoped to requester and unit. `id` values use UUIDv7, dates are date, instants timestamptz, versions positive int default 1.

| Table                      | Columns beyond unit_id                                                                                                                                                                                                                                                                                                                            | Keys, checks and indexes                                                                                                                                                                                                   |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| register                   | `id uuid PK, class_group_id uuid, semester_id uuid, school_day date, lesson_slot_id uuid NULL, state text, version int, latest_revision_id uuid, correction_closes_at timestamptz NULL, created_at timestamptz, updated_at timestamptz`                                                                                                           | Composite unique unit/class/day/slot NULLS NOT DISTINCT; unique unit/slot for lesson; index unit/semester/day/class/id. State: accepted, held or voided.                                                                   |
| register_revision          | `id uuid PK, register_id uuid, version int, change text, basis bytea, roster_revision bigint, calendar_revision bigint, slot_version int NULL, actor_subject uuid, reason text NULL, request_id uuid NULL, deadline timestamptz NULL, created_at timestamptz`                                                                                     | Unique unit/register/version, unit/request when present. Check non-initial reason. Basis is a 32-byte digest.                                                                                                              |
| revision_mark              | `revision_id uuid, student_id uuid, status text, late boolean`                                                                                                                                                                                                                                                                                    | PK unit/revision/student. Enum check and late implies hadir. Full immutable snapshot at each revision, including retained snapshot on hold or void. No medical detail.                                                     |
| daily_claim                | `id uuid PK, student_id uuid, school_day date, register_id uuid, revision_id uuid, effective boolean`                                                                                                                                                                                                                                             | Unique live unit/student/day where effective. Updated only with corresponding revision inside the same transaction. Index unit/day/register.                                                                               |
| correction_request         | `id uuid PK, register_id uuid, base_version int, basis bytea, kind text, reason text, marks jsonb NULL, maker_staff_id uuid, maker_person_id uuid, reviewer_staff_id uuid NULL, reviewer_person_id uuid NULL, decision_reason text NULL, status text, applied_version int NULL, version int, created_at timestamptz, decided_at timestamptz NULL` | Partial unique unit/register while pending. Index unit/status/created_at/id. Rebase/amend need marks; void has none. Reviewer differs at PersonID level.                                                                   |
| report_slice               | `id uuid PK, school_day date, class_group_id uuid, semester_id uuid, student_id uuid, revision_id uuid NULL, watermark bytea, coverage text, category text NULL, late boolean`                                                                                                                                                                    | Unique unit/day/student/watermark for daily reports. Coverage expected but missing, recorded or held. Index unit/semester/student/day/watermark and unit/day/class/watermark. No case writes a row for a non-expected day. |
| report_watermark           | `id uuid PK, window_start date, window_end date, digest bytea, status text, computed_at timestamptz`                                                                                                                                                                                                                                              | Unit/window/digest unique. Immutable ready snapshots and time-based retention; job publishes latest ready version separately from source dirty range.                                                                      |
| dirty_range                | `id uuid PK, from_day date, through_day date, source_event_id uuid, status text, created_at timestamptz`                                                                                                                                                                                                                                          | Unique unit/source event/range. Index unit/status/from_day. Prevent use of superseded watermarks until recompute.                                                                                                          |
| board_month                | `id uuid PK, month date, published_at timestamptz, digest bytea, coverage text, totals jsonb NULL`                                                                                                                                                                                                                                                | Unique unit/month, day of month=1. Totals null unless released. Fixed release retains exactly one disclosure snapshot.                                                                                                     |
| guardian_notice            | `id uuid PK, register_id uuid, student_id uuid, guardian_id uuid, authority_version uuid NULL, source_key text, target_revision int, desired boolean, disposition text, attempts int, retry_at timestamptz NULL, updated_at timestamptz`                                                                                                          | Unique unit/register/student/guardian and unit/source_key; index unit/retry_at for pending. No address or text. Retain through correction/retry window.                                                                    |
| export_job                 | `id uuid PK, requester_subject uuid, class_group_id uuid, semester_id uuid, profile text, template_revision text NULL, purpose text, watermark bytea, status text, progress smallint, object_key text NULL, error_code text NULL, expires_at timestamptz, version int, created_at timestamptz`                                                    | Requester/unit/expiry index, progress 0–100, object only for succeeded. Purpose and template revision frozen.                                                                                                              |
| idempotency, inbox, outbox | 0001 Data module-local layouts                                                                                                                                                                                                                                                                                                                    | Actor, route, keyed digest, request digest, outcome and retention for idempotency. Outbox relay limited to publication stamp. No raw command in outbox.                                                                    |
| guardian_day_key           | `id uuid, student_id uuid, school_day date`. Stores stable day keys for v0.4.0 Mobile (0025), including eligible days with missing marks. The attendance coverage projection creates keys and retains them through class switches and corrections.                                                                                                | PK (unit_id, id), UNIQUE (unit_id, student_id, school_day), index (unit_id, student_id, school_day DESC, id DESC). SELECT/INSERT.                                                                                          |

Use the approved retention schedule and legal holds for histories and audit. Purge short-lived export artifacts within 24 hours unless an incident hold requires restricted retention. Keep only opaque artifact metadata after purge. Migrations add tables and permissions, activate policies before grants and verify same-class cross-unit ID forgeries using fixture units from a school and a madrasah. Create no marks from missing historical records. Any approved historical import is separate, staged and explicitly sourced.

## Behaviour

### Calendar and permissions

Attendance uses 0010's effective `finance.school_week` as the shared school-week starting value solely if the unit confirms the same school week. Register a principal-confirmed boolean key `attendance.calendar_confirmed` (default false), `attendance.school_week` (weekdays 1–7, distinct) for the unit's own effective calendar, and require principal confirmation before initial release. Register `attendance.holidays` (dates, sorted unique, up to 50 per effective policy as required by 0010. Schedule a new effective list for later dates), `attendance.correction_school_days` (integer 1–10, default 3) and `attendance.lesson_enabled` (boolean, default false). An agreed baseline takes the unit's chosen working week and published days off; school holidays and local closures override weekdays. Calendar writers require effective dates and audit through 0010. This feature uses the upstream `Policy` method with the correct output type. A missing confirmed policy blocks starting registers. Routine correction closes at the start of the day after the Nth subsequent school-working day, Asia/Jakarta. Persist the deadline at first acceptance. Calendar facts later changed may open a hold; they never extend a stored deadline implicitly.

For every write, resolve membership and scope before reading existing IDs. Recheck current-day and historical authority for the class under the locked facts. First creation is eligible for an authorised working day; a very late first entry after the correction window is principal-only and produces audited late-entry evidence. The principal must provide lateEntryReason after the deadline. Routine first entry rejects that field. Teacher preview reports the threshold even for a missing register. The lesson path additionally verifies exact unit/class/date, assigned teacher or principal, slot start time and active timetable binding. Slot removal places the lesson register on hold. The lesson path never discloses an unassigned register via another slot.

### Register, review and replay

```mermaid
stateDiagram-v2
    [*] --> LocalDraft: Load scoped preview
    LocalDraft --> Queued: Validate whole-class marks
    Queued --> LocalDraft: Conflict requires refresh
    Queued --> Accepted: Commit initial revision
    Accepted --> Accepted: Append direct or approved correction
    Accepted --> Held: Day or roster basis invalidated
    Held --> Accepted: Independent rebase approved
    Held --> Voided: Independent void approved
    Voided --> Accepted: Approved replacement for eligible day
```

```mermaid
stateDiagram-v2
    [*] --> Pending: Store reason and register version
    Pending --> Approved: Different principal commits revision
    Pending --> Rejected: Different principal declines
    Pending --> Stale: Register version or basis superseded
    Approved --> [*]
    Rejected --> [*]
    Stale --> [*]
```

```mermaid
sequenceDiagram
    actor Teacher
    participant Web
    participant Attendance
    participant Owners as 0007 roster and 0010 settings
    participant DB as Scoped DB and 0009 audit
    participant Notify as 0015 notify
    Teacher->>Web: Open class and mark pupils
    Web->>Attendance: Preview for class and school day
    Attendance->>Owners: Read effective policy and roster
    Attendance-->>Web: Eligible roster and preview basis
    Teacher->>Web: Submit
    Web->>Web: Encrypt frozen draft if offline
    Web->>Attendance: POST register with stable Idempotency-Key
    Attendance->>DB: Reauthorize and look up scoped key
    Attendance->>Owners: Lock facts and verify preview basis
    Attendance->>DB: Commit revision, claims, audit, outbox and key
    Attendance-->>Web: Accepted register or exact replay
    DB-->>Attendance: Dispatch committed register event
    Attendance->>Notify: Reconcile eligible guardian intent
    Notify->>Notify: Verify authority, consent and secure route before dispatch
```

Hash canonical class/day/semester, variant, sorted roster IDs, dated assignment, calendar conclusions and fact versions into the opaque basis. Lock in a single order: scope key, owning roster fact, calendar fact, optional lesson slot, then register and sorted pupil claims. Authoritative reads in an owner guard share the transaction or the locked owner revision so concurrent changes cannot slip between validation and commit. Check idempotency before current precondition after authorisation. An exact retry gets the original 201 or 200. A different body with the same key gets 422. A different key cannot replace an existing natural key. Persist the response only after all marks, claims, audit and outbox succeed. One invalid mark rolls back the batch. Corrections append a full snapshot with unchanged marks copied and updated marks applied. A held or voided register changes only by an approved review. Request rejection never edits the register. After a valid request precondition, a newly superseded basis records the stale decision and returns 412 with the resulting workflow version. An ordinary request precondition failure does not write. The maker refreshes and opens a fresh request.

Whenever upstream effective dates change, mark the impacted report range dirty before refreshing its slices. Revalidate owner facts when building official exports and refuse stale watermarks. For a changed accepted roster or calendar recheck the old class and replacement class. Hold invalidated revisions. Keep historical rows and never move a person's mark to a different class automatically. Resolve an old active pupil claim by adjudicating its held register before accepting a conflicting live claim. Hold invalidation suspends future notices and initiates withdrawal review for notices already released.

The local outbox is bound to session, subject and unit, persists no account token, names, NISN, national IDs or attachments, and is not accessible to another signed-in user. Freeze marks, key and preconditions once queued. Replay in stable order per register after network recovery. A session expiry waits for verified same-account access within the local-key lifetime. Unit switch suspends its queue. Exact replay returns durable state after a lost response. On 409/412 refresh preview and reconcile manually. If expired or invalid scope, erase the queued payload and show how to verify the saved register online. Audit and dependency outages back off without changing the key. No queue work after logout or key expiry.

### Guardian notices

Check 0007 active links and same pupil-specific verified authority, then 0009 consent for the approved `guardian_attendance` purpose. Scope lookup to the register's unit and use 0015's approved guardian endpoint. The guardian message is `Ada pembaruan absensi. Masuk untuk melihat rincian.` Include no direct pupil ID in URL or preview. The engine compares the latest desired status to the last attempted intent by source key and revision. Under provider timeouts, treat acknowledgement as uncertain, reconcile by the same provider identity and send no unauthorised duplicate. The notify owner can atomically suppress an unsent obsolete intent or issue one revision-keyed neutral correction when a prior delivery is uncertain or confirmed and authority still holds. On revocation or no verified route, suppress without fallback. Retry for 24 hours with 1, 5, 30 and 120 minute intervals, then surface a neutral operational alert in the principal report. Register acceptance and report accuracy are independent of outside delivery.

### Calculations, exports and reporting

For every expected pupil/date pair in the school calendar resolve placement in 0007 and an eligible daily effective mark. Count an accepted present, sick, excused or unexcused mark once. Recorded equals their sum, late is a subset of present, expected equals recorded + missing + held. Missing covers an eligible pupil without an accepted mark, including an eligible day after a void. Held covers an eligible pupil whose day is under review. A corrected day that becomes non-working is removed from expected when adjudicated. A period ends at the configured end date or applies the current as-of school date, whichever is earlier. The principal sees class/day completeness across working days. Lesson registers are queried only through the register preview and lesson register details. The unit principal report incorporates the latest corrections and exposes terminal delivery failure counts without contact or pupil identity. Release a single immutable foundation slice for a closed month at the seventh subsequent Gregorian day, or suppress it if still incomplete. Do not expose fresh snapshots for the same month, differences, per-class filters, suppressed totals, or combined totals from which suppressed counts can be derived. Entitlement and readable unit set are checked on every board page.

The XLSX profile `erapor_reference_v1` is a worksheet for transcribing the official fields with fixed columns in this order: **No**, **Nama Siswa**, **NISN**, **NIS**, **Sakit**, **Izin**, **Tanpa Keterangan**. The [SLB guide](https://pkplk.kemendikdasmen.go.id/wp-content/uploads/2026/04/Panduan-Lengkap-eRapor-SLB-V20251.pdf#page=196) shows the matching row and column structure, with Ijin spelling there. The [SMK guide](https://smk.kemendikdasmen.go.id/storage/Panduan%20Lengkap%20eRapor%20SMK.pdf#page=201) describes manual input. The workbook notes say to compare destination unit, semester and roster before copying totals, and list held or incomplete rows on a second sheet. Identity cells are text, attendance counts integer days and no formulas or executable objects are emitted. NIS/NISN are read from 0007 at export time and matched against the teacher-verified identity. Preserve leading zeros and do not infer missing identifiers. Use the unit's NPSN for a school profile where recorded. The madrasah reference uses NSM where recorded and school-neutral three totals in a separate profile with no RDM compatibility claim. Missing official fields stay blank, flagged and reconciled in the unit before use.

A native e-Rapor profile is closed by default. Its enablement requires an official empty template for the exact level/build and a successful round trip in that build with synthetic pupils. Record immutable profile revision and checksum, exact sheet, header order/spelling, identity match rules and target data types. Render only against a validated local copy of that template. No universal XLSX importer or network push is assumed. If a build has no such importer, continue using manual handoff. A queued export fails on revoked rights, outdated data or unsupported profile. Workbook generation is fixed to the requesting authorised cohort and report watermark. Formula-looking text is emitted as string data. A result object expires after 24 hours and its URL after 15 minutes.

## Threat model

| Asset and boundary                                                    | Abuse or failure                                                                           | Control and evidence                                                                                                                                                                               |
| --------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Child data, reports and files across tenant and foundation boundaries | Spoofing scope, transferring a pupil, sharing an object URL or inferring a small cohort    | FORCE RLS, scope FKs, historical and current role checks, 404 for inaccessible IDs, audited exports, short-lived private links and fixed suppressed board slices. AC-004, AC-011, AC-015.          |
| Teacher's device and write API                                        | Shared-device loss, session takeover, offline command replay or stale label matching       | Minimal encrypted scoped queue, expiry, no local contact/identity data, authoritative server times and keyed replay with current rights. AC-005, AC-010.                                           |
| Register and role integrity                                           | Two teachers overwrite, teacher fabricates marks for another class or bypasses locked date | Natural uniqueness, owner locks, mark limits, server calendar, explicit status and maker-checker corrections. AC-002, AC-003, AC-005, AC-006, AC-014.                                              |
| External provider and guardians                                       | Former guardian, stolen email, retry duplication or lock-screen disclosure                 | Child-specific consent at dispatch, verified authority, secure deep link, neutral notice and retry suppression. AC-008, AC-013.                                                                    |
| Audit and health categories                                           | Clinical notes, PII in traces, concealed editing or excessive retention                    | Reason enums, no clinical fields, minimum retention and approved hold policy, transactional audit and allowlisted diff fields. AC-002, AC-007.                                                     |
| Timetable, publisher and dependencies                                 | Provider or ownership failure leaks data or quietly publishes wrong records                | Fail closed, verify signed-off profile revision and quarantined inputs, hold and audit revised facts, redact dependency errors, reject raw filenames/objects from clients. AC-011, AC-013, AC-014. |

Refer suspected disclosure to 0009 and the controller's documented response. The controller records statutory notice within 3×24 hours under art. 46 where applicable. Provider and object-hosting arrangements follow the controller's approved processing, retention and transfer controls. [UU PDP and processor/controller boundaries](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

## Acceptance Criteria

### AC-001: C1 happy path: record one class day

Covers: FR-001, FR-002, BR-001, BR-002, UX-001

Given the wali kelas has a preview for 40 pupils on an approved Monday, When they submit 37 present including one late, one sick, one excused and one unexcused, Then the response is 201 with 40 exact marks, version 1 and a commit instant. A reread uses the same unit, semester and snapshot.

### AC-002: C2 validation: incomplete and invalid entries

Covers: FR-002, FR-010, BR-002, BR-003

Given a valid roster and school week, When a command includes a duplicate pupil, a missing pupil, an absent pupil marked late, an extra field with a diagnosis or an oversized cohort, Then a clear validation error rejects the batch. On a holiday, future date or out-of-semester date the user sees the eligibility problem and no register is created.

### AC-003: C3 permission: historical and current duties

Covers: FR-001, FR-003, FR-007, BR-001

Given a former homeroom teacher with unit membership and an unrelated treasurer, When they query or correct the former class, Then relation-scoped IDs yield 404, missing role yields 403, and actions are hidden. An assigned teacher sees only their authorised days in the report.

### AC-004: C4 tenancy: forged headers and jobs

Covers: FR-007, FR-011, BR-001, BR-007

Given school A and madrasah B in one foundation and a pupil ID outside it, When a school A user uses B's register or job ID, a foreign pupil ID or a forged B header, Then they learn no other unit data. A board user receives entries only for authorised entitled units and cannot write with the foundation header.

### AC-005: C5 concurrency and retries: natural keys and versions

Covers: FR-002, FR-003, FR-004, FR-009, BR-002, BR-008

Given two concurrent submissions and a lost 201 response, When keys and payloads replay, Then one register and outbox event exist, an exact replay returns the original response with the replay header, and a conflicting key/body is rejected. When two amendments use the same If-Match, Then one appends and the other gets 412. A missing If-Match is 428.

### AC-006: C6 limits: school-day correction windows

Covers: FR-003, FR-010, BR-003

Given a Friday acceptance with Saturday excluded and Monday a holiday, When the third subsequent allowed school day ends, Then a routine amendment is rejected at the next midnight in Asia/Jakarta and a reason-coded review remains available. A correction policy outside 1–10 is invalid. There is no money effect.

### AC-007: C7 audit: correction evidence and protected read

Covers: FR-003, FR-011, FR-012, BR-004

Given a correction request made by one authorised person, When a different authorised principal approves and reads the revised original, Then a single applied revision, reviewer reason and transactional audit preserve the prior facts and log the sensitive read. Audit failure denies commit or disclosure. A principal using a second account cannot approve their own request.

### AC-008: C8 notice: unexcused absence and later correction

Covers: FR-005, UX-004

Given two active guardian links, one with current verified authority, consent and secure access, When daily Alpa is accepted, Then only that eligible recipient can get one neutral notice. When corrected, Then the unsent notice is suppressed or a neutral update is sent once after dispatch. Revocation before dispatch suppresses either notice.

### AC-009: C9 entitlement: off and lapsed

Covers: FR-007, FR-008, FR-011, BR-006

Given an inactive unit, a lapsed unit and a daily-only active unit, When they access these flows, Then inactive reads/writes are blocked, the lapsed unit retains authorised history and file export with mutations blocked, and daily-only users cannot enter a lesson slot.

### AC-010: C10 weak network: scoped encrypted offline queue

Covers: FR-009, BR-008, NFR-001, NFR-002, UX-002

Given a warmed Android roster, When connection breaks after submit and returns with the same account, Then pending state survives with no pupil names in persistence and exact replay returns the durable outcome within the rehearsal target. A stale roster prompts review and merge. Switching user, losing the session key or exceeding the queue window prevents replay.

### AC-011: C11 reports and export: semester fields and portability

Covers: FR-006, FR-007, FR-011, FR-013, BR-005, BR-009, NFR-004, UX-003

Given moves between classes, held records, a late arrival and recorded and unrecorded workdays, When a principal requests semester data and a workbook, Then per-pupil totals equal the day-effective marks, unresolved official cells are blank and late is included in Hadir only. The report-card contract matches the complete recap. The workbook has the seven mapped identity/absence columns, preserves leading zeros and is protected by a 15-minute result link. Requesting an unsupported native profile fails clearly. After entitlement lapse the permitted export still works.

### AC-012: C12 usability: keyboard and assistive technology

Covers: UX-001, UX-002, UX-003, UX-004, NFR-005

Given a 360px viewport with a keyboard and screen reader, When marking, reviewing and syncing, Then focus is predictable, every category and error is announced, the status does not depend on colour, and a user can distinguish missing, present, unexcused and late.

### AC-013: C10 dependency failure: retained draft and bounded delivery

Covers: FR-004, FR-005, FR-009, FR-011, NFR-003

Given a settings/roster outage at commit, or a provider or object store timeout after commit, When retries run, Then a pre-commit error leaves no mark and retains the draft. A post-commit error leaves accepted records intact, reconciles the original notice or export intent, and shows a terminal failure after bounded retry without releasing a partial file.

### AC-014: C5 revised facts and lesson separation

Covers: FR-004, FR-008, FR-012, BR-002, BR-009

Given a changed placement after acceptance and enabled scheduled lesson attendance, When the change is processed, Then the old daily register is held, duplicate claims are refused, a separate approved rebase or void preserves history and updates totals, and a lesson-only absence has no effect on daily reports or alerts. A class/day mismatch or cancelled slot refuses a lesson write.

### AC-015: C11 foundation disclosure and stale download

Covers: FR-007, FR-011, BR-004, BR-007, BR-009

Given a small unit and a large published cohort and a prior authorised export, When a board member cycles pages and an operator loses scope before job retrieval, Then the small unit's breakdown stays suppressed across requests and the large unit's released slice is stable. The operator gets no new download and no protected details.

### AC-016: C7 independent rebase and stale review

Covers: FR-003, FR-004, FR-012, BR-004, BR-008

Given a submitted replacement is under review and its owner facts change, When the principal approves using that proposal, Then the proposal becomes stale with a traceable decision and the accepted marks do not change. Rejection leaves the held register intact. A new valid proposal may be approved under a new key.

## Stories

| Story    | Title                                                         | Delivers                                               | Depends on                                | Size |
| -------- | ------------------------------------------------------------- | ------------------------------------------------------ | ----------------------------------------- | ---- |
| ST-28.0  | Contract: operations, types, seeded permissions and 501 stubs | Contract for AC-001–AC-016                             | —                                         | S    |
| ST-28.1  | Backend: scoped school calendar and class preview             | AC-001–AC-004, AC-006                                  | ST-28.0, 0007/0010 additions              | M    |
| ST-28.2  | Backend: atomic whole-class submit, audit and replay          | AC-001, AC-002, AC-004, AC-005, AC-007, AC-009, AC-013 | ST-28.1                                   | M    |
| ST-28.3  | Web: marking, review and scoped encrypted queue               | AC-001, AC-003, AC-005, AC-009, AC-010, AC-012         | ST-28.0                                   | M    |
| ST-28.4  | Backend: correction and independent exception decisions       | AC-003, AC-005–AC-007, AC-014, AC-016                  | ST-28.2                                   | M    |
| ST-28.5  | Web: conflict resolution and correction requests              | AC-003, AC-005, AC-007, AC-010, AC-012, AC-016         | ST-28.0                                   | M    |
| ST-28.6  | Backend: scoped guardian notice reconciler                    | AC-008, AC-013, AC-014                                 | ST-28.2, ST-28.4, 0015 addition           | M    |
| ST-28.7  | Backend: day facts, semester recap and unit month projection  | AC-011, AC-013, AC-014                                 | ST-28.2, ST-28.4                          | M    |
| ST-28.8  | Backend: board disclosure release and pagination              | AC-004, AC-009, AC-015                                 | ST-28.7                                   | S    |
| ST-28.9  | Backend: reference XLSX and scoped result jobs                | AC-004, AC-009, AC-011, AC-013, AC-015                 | ST-28.7                                   | M    |
| ST-28.10 | Web: recap and export controls                                | AC-011, AC-012, AC-015                                 | ST-28.0                                   | M    |
| ST-28.11 | Optional backend: assigned lessons and hold invalidations     | AC-003, AC-009, AC-014                                 | ST-28.4, timetable port                   | M    |
| ST-28.12 | Optional web: scheduled lesson picker and entry               | AC-003, AC-009, AC-012, AC-014                         | ST-28.0, timetable port                   | S    |
| ST-28.13 | Optional backend: first verified native XLSX profile          | AC-011, AC-013, AC-015                                 | ST-28.9, official template and round trip | S    |

The contract story publishes 501 stubs and shared client/interface types so web and backend can start in parallel. Story proofs use synthetic records and exercise unit isolation and versions with PostgreSQL.

## Rollout

- Gate daily entry and reports behind `attendance.daily_register` and the attendance entitlement. Default off. Seed role permissions before granting them. Confirm effective school week, holidays, semester and class coverage for each participating unit. Run a two-week rehearsal including holidays, transfers, permissions, protected export and weak network, and compare teacher tally sheets before wider release.
- Gate 0015 delivery with `attendance.guardian_notice`. Start in a no-delivery rehearsal. Enable only with verified child-specific authority, approved purpose and a proven secure recipient channel. Suspend queued dispatch when disabled and recheck current consent on any resend.
- Gate per-lesson entry separately using `attendance.lesson_register` plus the unit's setting and the approved timetable dependency. Gate verified native imports with `attendance.erapor_native`, ahead of a verified per-release profile. Keep the reference workbook available independently.
- Roll back writes by disabling daily entry and preserving authorised report and export access. Stop new jobs for disabled flows, release no obsolete links or alerts, keep the audit trail and existing facts. Replay dirty ranges using idempotent jobs. Foundation scope never runs a write. Existing units have no synthetic backfill.

## Open Questions

Choices in #988 that are Fariz's, each with the answer that was built:

- [NON-BLOCKING] Should a homeroom teacher propose a replacement or void of a held register? Built: yes, a principal
  decides. With the principal alone proposing, a school with one principal could never release one.
- [NON-BLOCKING] Should the homeroom teacher's recap include a pupil's days in an earlier class? Built: yes, totals
  only, the same numbers the report card already shows them.
- [NON-BLOCKING] Should the board see absence categories? Built: no, coverage only. Releasing them needs a frozen
  monthly release and therefore a scheduled write.
- [NON-BLOCKING] Are five pupil-days and five pupils the right suppression thresholds? Built: five, this spec's own
  proposal, with no outside source. Zero is shown.
- [NON-BLOCKING] Should school days before the calendar was confirmed count as missing? Built: no, as the monthly
  recap already counts.
- [NON-BLOCKING] Should a pupil who joined during the semester get official totals? Built: yes, when every school day
  since joining has a mark.

- [BLOCKING] Which exact e-Rapor levels/builds actually import attendance counts, and can the operator supply a blank official template and round-trip proof for each? Blocks native profile only. The verified workbook mirrors the displayed fields for manual transfer.
- [BLOCKING] What authenticated guardian surface and verified contact channel can show the attendance notice to the right guardian for the right pupil? Blocks external delivery only.
- [NON-BLOCKING] Confirm the academic slot contract and a cancellation/fact revision signal. Default assumed: lesson flag off until scheduling is available.
- [NON-BLOCKING] Confirm a second principal or authorised acting principal for outside-window decisions in single-principal units. Default assumed: no self-approval; unresolved requests stay visible.
- [NON-BLOCKING] Decide EP-28 staff, leave and QR/kiosk slices. Default assumed: separate requirements on the roadmap, with no automatic staff tracking or student device ingestion under this contract.
- [NON-BLOCKING] Confirm unit controller retention schedules, readiness of the report recipient role and whether the proposed board suppression thresholds and publication delay fit foundation reporting. Default assumed: no widening or publication until approved.

## Changes

- 2026-12-30: Adopted the semester recap, late correction requests, held register review, board coverage and the
  workbook (#988) under delegation, pending review.

- 2026-12-27: Adopted for build at Fariz's request: the register is a grid of pupils with a round one-letter button. It starts present instead of empty, "Hadir semua" brings it back to that start, and _alpa_ reads "Tanpa keterangan", the e-Rapor term.

- 2026-12-24: The daily screens say _presensi_, _rombel_ and _murid_, the words e-Rapor and the current curriculum use, and error titles follow. Late is a fifth one-tap choice stored as present with a late flag, so the row needs no second control. The day, class and view live in the URL; changing them, or the class in the header, asks before unsent marks are dropped. The four attendance settings follow maker and checker: an operator proposes, the principal approves.

- 2026-12-23: Adopted the daily scope under delegation, pending review. Clarified phone entry, offline limits, audience and deferred work.

- 2026-12-05: Drafted dated daily and optional per-lesson registers, offline replay, correction review, guardian alerts, monthly and semester reporting, and the e-Rapor handoff.

- 6 December 2026: declared contracts requested by later specs (0005, 0007, 0009, 0010, 0015).

- 6 December 2026: declared contracts requested by later specs (0025).

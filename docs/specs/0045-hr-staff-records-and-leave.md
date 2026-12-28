# 0045. HR: employment records, contracts and leave

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.8.0
Epics: EP-55
Modules: hr, people, attendance, access, audit
Depends on: 0005 (permissions), 0006 (flags), 0007 (staff), 0009 (audit), 0022 (school calendar)
Updated: 2026-12-26

## Objective

The office knows for everyone who works at the school on what terms they work, which contract ends soon, and who is away. A teacher asks
for leave from a phone, the principal decides, and both see how many days are left.

## Evidence and assumptions

- A mother has at least 3 months of maternity leave, and up to 3 more on a doctor's statement; a husband has 2 days and up to 3 more
  at a birth, and 2 days at a miscarriage. [UU 4/2024](https://peraturan.go.id/files/uu-no-4-tahun-2024.pdf), articles 4 and 6, read
  on 25 December 2026.
- The Ministry of Manpower records [UU 27/2026](https://jdih.kemnaker.go.id/peraturan/detail/3126/undang-undang-nomor-27-tahun-2026)
  as promulgated on 28 October 2026. [Articles 310, 311 and 313](https://jdih.kemnaker.go.id/peraturan/baca_digital/3126)
  give that date as the start, repeal UU 13/2003 and the specified amendments, and keep compatible implementing rules.
  Article 82 provides for a fixed term of up to two years, up to two extensions of at most one year each and written notice
  at least seven days before expiry. Article 86 bars probation. A total across all contracts cannot determine this.
  Keep FR-004 out of real use pending review of existing agreements and extensions with Indonesian employment counsel.
- Article 118 provides at least 12 working days of annual leave after 12 continuous months. It separately addresses long
  rest after five years, the annual entitlement in the year it is taken and collective leave. Check the school's
  agreements and calendar before relying on BR-001 to BR-004. Articles 121 and 123 also cover maternity leave and pay.
- [MAN 2 Jakarta's service standard, procedure 25](https://man2jakarta.sch.id/wp-content/uploads/2024/12/STANDAR-PELAYANAN.pdf#page=66)
  asks teachers for curriculum approval. Confirm who arranges class cover before the principal decides. This is one
  school's practice. The three primary sources above were read on 26 December 2026.
- Not settled by any source read: whether a foundation's decree (SK) for a teacher counts as an employment contract, and how the law on
  teachers changes these limits. The system records both kinds of paper and decides nothing about their legal effect.
- Assumption: a school's principal decides on leave of the staff, and the foundation on leave of the principal. If wrong: the
  school needs a second approver, which is a decision for 0005.
- The reason for leave is often about health. It is personal data that needs more care than a name.

## Non-Goals

- Payroll, allowances, BPJS and tax. They follow after this spec and need the money rules.
- Staff attendance, overtime and shifts.
- Certification eligibility, performance reviews, training and exit procedures.
- Files such as scanned contracts or doctor's statements; file storage is not ready.
- Printing a contract or a decree.
- Arranging substitutes in the timetable.

## Requirements

### Employment

- FR-001: When the office opens the staff list, HR shall show everyone with a position today, with employment status, start date and
  the paper in force. People without a record are listed too, marked as not filled in.
- FR-002: When the office saves an employment record, HR shall keep status, first day, last education and whether the person holds an
  educator certificate.
- FR-003: When the office records a contract or a decree, HR shall keep its number, duty, first day and last day. A contract needs a last
  day; a decree may run without one.
- FR-004: The current build refuses contracts longer than five years or overlapping another contract of the same person
  and warns when their total exceeds five years. This legacy check from [PP 35/2021](https://peraturan.go.id/files3/pp-no-35-tahun-2021_asli.pdf)
  needs a dated replacement before release. Preserve the overlap refusal and the historical papers.
- FR-005: When the office ends a paper early, HR shall keep the day and the reason.
- FR-006: The staff list shall show which contracts end within 60 days or have ended without a successor.

### Leave

- FR-007: When a staff member asks for leave, HR shall record kind, days, reason and who takes over. The office may record it for somebody
  who has no account.
- FR-008: HR shall count the days on which the school is open according to its calendar. Without a confirmed calendar it counts Monday to
  Saturday and says so.
- FR-009: If the leave overlaps other leave of the same person, or annual leave exceeds what is left, then HR shall refuse it.
- FR-010: When the principal decides, HR shall keep the decision with a note, which a refusal needs. Nobody decides on their own leave or
  on leave they recorded.
- FR-011: Where the leave is the principal's, the operator shall record the decision of the foundation, with a note that says who decided.
- FR-012: When the person who asked withdraws a request, or the approver revokes leave that was approved, HR shall keep it as
  withdrawn or revoked and give the days back.
- FR-013: Each person shall see their own leave and what is left. The office and the principal shall see everyone's.
- FR-014: When a principal saves the leave rules, HR shall keep the days of annual leave and after how many months they begin.

### All

- FR-015: When any write succeeds, HR shall audit it in the same transaction without names, reasons, numbers or notes.

## Business Rules

- BR-001: Without saved rules, annual leave is 12 days a year from 12 months after the first day. A school may give more or earlier, never
  fewer than 12 days or later than 12 months.
- BR-002: A leave year is a calendar year. Leave counts in the year in which it starts.
- BR-003: Requested and approved annual leave both use up days.
- BR-004: Without a first day on record, annual leave is not held back.
- BR-005: Only annual leave has a limit. For birth leave the screen states the length in the law.

## User experience

- UX-001: "Guru & Staf" of HR opens on what needs work: contracts that end soon, and records not filled in.
- UX-002: "Cuti" opens for a teacher on their own days left and requests, for the principal on requests that wait.
- UX-003: Words: Status kepegawaian, Tetap, Kontrak, Honorer, ASN, Kontrak kerja, SK, Cuti tahunan, Sisa cuti, Ajukan cuti, Setujui, Tolak.

## Contract

Base `/api/v1/hr`. Changes take `If-Match`; creations take `Idempotency-Key`.

| Operation             | Method and path                   | Permission             | Success | Errors (codes)                                       | Covers           |
| --------------------- | --------------------------------- | ---------------------- | ------- | ---------------------------------------------------- | ---------------- |
| `listEmployees`       | GET /employees                    | `hr.employee.read`     | 200     | —                                                    | FR-001, FR-006   |
| `getEmployee`         | GET /employees/{staffId}          | `hr.employee.read`     | 200     | `not-found`                                          | FR-001           |
| `saveEmployment`      | PUT /employees/{staffId}          | `hr.employee.update`   | 200     | `not-found`                                          | FR-002           |
| `createStaffContract` | POST /contracts                   | `hr.employee.update`   | 201     | `hr-contract-too-long`, `hr-contract-overlap`        | FR-003, FR-004   |
| `updateStaffContract` | PUT /contracts/{contractId}       | `hr.employee.update`   | 200     | the same, `hr-contract-ended`                        | FR-003, FR-004   |
| `endStaffContract`    | POST /contracts/{contractId}/end  | `hr.employee.update`   | 200     | `hr-contract-ended`                                  | FR-005           |
| `listStaffLeaves`     | GET /leaves                       | `hr.leave.read`        | 200     | —                                                    | FR-013           |
| `getMyLeave`          | GET /my-leave                     | `hr.leave.read`        | 200     | `hr-no-staff-record`                                 | FR-013           |
| `measureLeave`        | GET /leave-days                   | `hr.leave.read`        | 200     | —                                                    | FR-008           |
| `createStaffLeave`    | POST /leaves                      | `hr.leave.create`      | 201     | `hr-leave-overlap`, `hr-allowance`, `hr-no-open-day` | FR-007 to FR-009 |
| `decideStaffLeave`    | POST /leaves/{leaveId}/decision   | `hr.leave.approve`     | 200     | `hr-own-leave`, `hr-not-yours`, `hr-decided`         | FR-010 to FR-012 |
| `withdrawStaffLeave`  | POST /leaves/{leaveId}/withdrawal | `hr.leave.create`      | 200     | `hr-not-yours`, `hr-decided`                         | FR-012           |
| `getLeaveRules`       | GET /leave-rules                  | `hr.leave.read`        | 200     | —                                                    | FR-014           |
| `saveLeaveRules`      | PUT /leave-rules                  | `hr.leave_rule.update` | 200     | —                                                    | FR-014           |

A decision is `approved`, `declined` or `revoked`; revoking takes back an approval. `listStaffLeaves` answers people without the
right to everybody's leave with their own.

Everything needs the flag `hr.staff_office`, off by default. Without it an operation answers `hr-off`.

Permissions: operator and principal read and change employment. All staff roles ask for leave and read their own. The principal approves;
the operator only for leave of the principal.

## Data

| Table            | Holds                                               |
| ---------------- | --------------------------------------------------- |
| `hr.employment`  | One row per staff member in the school              |
| `hr.contract`    | Contracts and decrees, with how they ended          |
| `hr.leave`       | Requests with days, reason, substitute and decision |
| `hr.leave_rules` | One row per school                                  |

All carry `unit_id`, `FORCE ROW LEVEL SECURITY` and the tenancy policy, and join the school data copy.

## Threat model

| Risk                                           | Control                                                                          |
| ---------------------------------------------- | -------------------------------------------------------------------------------- |
| Colleagues read why somebody is on leave       | Leave of others needs the office or the principal; audit and logs hold no reason |
| Somebody approves their own leave              | Compared by staff record and by account in the use case and by a database check  |
| Two requests at once spend the same days twice | Requests of one person wait for each other in the database                       |
| A teacher asks in the name of a colleague      | Only the office may name somebody else                                           |
| Another unit reads anything                    | Forced row-level security                                                        |

## Acceptance Criteria

- AC-001 (FR-001, FR-002, FR-006): the list shows everyone who works today, who has no record, and whose contract ends soon.
- AC-002 (FR-003 to FR-005): each refused contract names its reason; an ended one keeps its day and reason.
- AC-003 (FR-007 to FR-009): days follow the school calendar; overlap and too many days are refused, also when sent at the same time.
- AC-004 (FR-010, FR-011): nobody decides on their own leave; the operator decides only for the principal, with a note.
- AC-005 (BR-001 to BR-004): what is left is never negative and always adds up, for any order of requests, decisions and cancellations.
- AC-006 (FR-013, FR-015): a teacher reads no leave but their own; another unit sees nothing; audit holds no name or reason.
- AC-007: ask, decide, contract and record end at 360 px and 1280 px on the real API.

## Open Questions

- For Fariz: how long are leave reasons kept? Nothing removes them yet. Decide before a school uses this.
- For Fariz and counsel, which agreements and decrees count as fixed terms, which are extensions and which transition
  applies to each? Confirm how the school records written notice and long rest before enabling HR.
- For Fariz: may the operator read leave reasons of colleagues? Built as: yes, because the office keeps the file.

## Changes

- 25 December 2026: first version.
- 26 December 2026: checked the contract and leave rules against UU 27/2026. Flagged FR-004 for review before use.

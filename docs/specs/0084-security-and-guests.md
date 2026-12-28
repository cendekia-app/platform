# 0084. Security and guests

Status: Adopted for build under Fariz's delegation, 2026-12-26; awaiting his review
Owner: Fariz
Lane: 3
Release: v1.0.0
Epics: EP-70
Modules: security, roster, people, org, access, audit, privacy, apps/frontend/web
Updated: 2026-12-26

## Objective

A guard knows who is still inside. The next shift sees what needs attention. Staff can refuse an unapproved pickup even if the adult holds a visitor pass. See [D104](../plans/decisions.md#d104).

## Evidence

Read 26 December 2026. These procedures and product pages do not specify a school year.

- [MAN 2 Lamongan](https://man2lamongan.sch.id/wp-content/uploads/2024/04/SOP-KEAMANAN.pdf#page=1) (effective 4 January 2024) separates rounds and incident recording from reception. [An Islamic SMP](https://www.smpislamkhahmadbadjuri.sch.id/2025/11/PROSEDUR-OPERASIONAL-STANDAR-POS-PENGELOLAAN-KEGIATAN-PENERIMAAN-TAMU-SEKOLAH.html) (22 November 2025) has a register, host confirmation and returned badge. [SMPN 21 Dumai](https://smpnegeri21dumai.sch.id/e-guest) (undated form) requests origin, time and purpose. A paper signature or phone list need not follow visitors around school.
- [Kepmendikdasmen 17/2026, sample collection procedure](https://bpmpkaltim.kemendikdasmen.go.id/wp-content/uploads/2026/11/1003383211-Kepmendikdasmen-No-17-Th-2026-Sekolah-aman.pdf#page=25) checks authorisation and the collector’s identity with school and guardian confirmation. Adapt locally. Inspect original documents without copying them. Review retention and authority before enabling under [UU 27/2022, arts. 16, 42–44](https://peraturan.bpk.go.id/Download/224884/UU%20Nomor%2027%20Tahun%202022.pdf#page=18). We found no universal visit duration in these sources.
- [Pitt Town Public School, NSW](https://pitttown-p.schools.nsw.gov.au/content/dam/doe/sws/schools/p/pitttown-p/Parent_Handbook.pdf#page=7) (undated) issues an early leave pass through the office. [SchoolPass](https://schoolpass.com/solutions/visitor-management/), [Raptor](https://raptortech.com/protect-your-school/raptor-visitor-management-system/) and [Visitu](https://www.visitu.com/solutions/visitor-management) (undated) illustrate live counts, guardian checks and badges. No screening databases, biometric checks, card photography or external messaging.

## Requirements and user experience

- FR-001. From Buku gerbang, an operator or principal schedules a linked duty officer for a school date and start and end times. Show upcoming and current shifts. Allow cancellation before the end. A teacher, homeroom teacher or operator on duty sees who is inside, can check people out and can record incidents. Other teachers see only their own roster.
- FR-002. A guard selects the host, confirms acceptance, records the visitor’s name and purpose (meeting, delivery, service or other). Give a visible pass with reference, host, purpose and arrival, never a child’s name. Confirm return on exit. Keep an unmatched arrival visible until checked out, even if the visitor’s name has expired.
- FR-003. Log a category, place and immediate action at the time of an incident. Keep it open across shifts. An operator or principal records the final response. Keep identifying details out of the log.
- FR-004. For a school using daily care, go directly to [pickup](0060-preschool-daily-care.md). Otherwise the office selects a class, child and guardian, calls the guardian on file, confirms permission for a named adult and can cancel it. A different duty officer reads the authorisation, compares the original ID, types the name from it and confirms handover once. Refuse discrepancies. Contact the office if in doubt. No automatic attendance corrections.
- BR-001. Use school time. Shifts are same-day half-open intervals. Reject overlapping shifts for one person, ended shifts and assignments without an eligible login. Changing shifts immediately removes access. A pass conveys no pickup rights.
- BR-002. One pending or used early release per active child and school day. Require current processing permission for `early_leave` and verified authority for this pair, checking the same authority version again at collection. Block parallel permissions when `preschool.daily_care` is on. A phone confirmation is a staff attestation with independent verification at handover. It cannot prove what was said.
- BR-003. Erase a visitor or collector name on exit, cancellation or handover. If still open, hide it at the end of that school day and sweep it in the worker. A late checkout uses the pass reference. This is a day gate, with overnight stays outside scope. No contact details, identity numbers or attachments. School copies omit transient names.
- NFR-001. Paid pack and `security.gate` off by default. Require a staff record, unit, purpose-specific permissions and custody checks. Audit reads and changes. No free text in audit. Use private responses, refresh the list on focus and after every mutation. Keep inputs on recoverable errors. No offline handover.

## Contract

Under the security unit API. Prefix permissions with `security.` in [0005](0005-roles-and-permissions.md). GET returns 200. POST takes Idempotency-Key and returns 201 with GateSaved (id, version). Existing records require If-Match (428 absent, 412 stale). Use common authentication, entitlement, validation and service errors.

| Method and path                | Operation           | Permission         | Body         |
| ------------------------------ | ------------------- | ------------------ | ------------ |
| GET `/book`                    | readGateBook        | `book.read`        | GateBook     |
| POST `/duties`                 | planGateDuty        | `duty.create`      | GateDuty     |
| POST `/duties/{id}/cancel`     | cancelGateDuty      | `duty.cancel`      | GateConfirm  |
| POST `/visits`                 | admitVisitor        | `visit.create`     | GateVisit    |
| POST `/visits/{id}/finish`     | signOutVisitor      | `visit.finish`     | GateConfirm  |
| POST `/incidents`              | logGateIncident     | `incident.create`  | GateIncident |
| POST `/incidents/{id}/resolve` | resolveGateIncident | `incident.resolve` | GateResponse |
| POST `/leaves`                 | permitEarlyLeave    | `leave.create`     | GateLeave    |
| POST `/leaves/{id}/cancel`     | revokeEarlyLeave    | `leave.cancel`     | GateConfirm  |
| POST `/leaves/{id}/finish`     | confirmEarlyLeave   | `leave.finish`     | GateCheck    |

| Status | Problem              | Title                                                       |
| ------ | -------------------- | ----------------------------------------------------------- |
| 403    | gate-off             | Sekolah belum membuka buku gerbang                          |
| 409    | gate-staff           | Akun Anda belum terhubung ke data pegawai                   |
| 422    | gate-consent         | Periksa data murid dan wewenang wali                        |
| 404    | not-found            | Catatan tidak ditemukan                                     |
| 422    | idempotency-conflict | Catatan berbeda sudah memakai nomor kiriman ini             |
| 403    | gate-duty            | Anda tidak sedang piket di gerbang                          |
| 422    | gate-fields          | Periksa isian dan konfirmasi petugas                        |
| 409    | gate-busy            | Jadwal piket bertabrakan atau izin sudah tercatat           |
| 409    | gate-closed          | Catatan sudah ditutup atau kedaluwarsa                      |
| 409    | gate-leave           | Gunakan menu Penjemputan untuk mencatat kepulangan          |
| 422    | gate-check           | Penjemput harus sesuai izin wali dan diperiksa petugas lain |

## Data and threats

`security.gate_record` holds each typed entry, school day, opening and closing actors, times, unit keys, request digests and version. Store only a digest of the submission key. The worker clears both request digests after the standard seven-day retry window. The separately erasable name is absent from snapshots. Use forced tenant RLS, no family grants, a relay-only fixed query to find due units, and per-unit cleanup. Never expose a gate directory to the family role. An authorised visitor is still untrusted. Gate staff see pending pickups only during duty. Limit history to the office. Serialize per school, reject stale versions and replay identical submissions without a second handover. Physical checks, emergency calls, evacuation, local safeguarding and longer-term incident retention remain school responsibilities. This feature makes no legal compliance claim.

## Acceptance

- AC-001. Only eligible shifts can overlap across different staff. An unassigned teacher cannot see a visitor or sign someone in.
- AC-002. A guard admits, shows a pass, counts and signs out a visitor. Names disappear on closure and expiry, including abandoned visits. The worker purges overdue names.
- AC-003. The office sees an open incident, follows it up once and can read the result.
- AC-004. Only a verified guardian’s authorised collector can leave with the pupil. Test wrong child, same officer, expiry, cancellation, repeated handover and the daily care branch.
- AC-005. Prove audit, tenant and family isolation, staff binding, feature switch, entitlement lapse, retry, key conflict, races, stale updates and school copy.
- AC-006. Complete the gate journey on a phone and a desktop with a real API.

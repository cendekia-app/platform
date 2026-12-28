# 0083. School transport

Status: Adopted for build under Fariz's delegation, 2026-12-26; awaiting his review
Owner: Fariz
Lane: 3
Release: v1.0.0
Epics: EP-70
Modules: transport, roster, people, org, privacy, access, audit, apps/frontend/web
Updated: 2026-12-26

## Objective

The office sends a staffed vehicle with an authorised list. At each stop a second adult can account for every rider even when the signal drops. A guardian can tell what the attendant actually recorded. See [D103](../plans/decisions.md#d103).

## Evidence

Read on 26 December 2026. Except for the two named school years these are ongoing services, regulations or examples outside a specific school year.

- The [2018 transport regulation, arts. 21–22](https://peraturan.bpk.go.id/Download/93554/PM_117_TAHUN_2018.pdf#page=21) separates school vehicles, public vehicles hired by the school and local government vehicles. School vehicles need periodic testing and reporting. The [2019 amendment](https://peraturan.bpk.go.id/Download/120384/PM_16_TAHUN_2019.pdf) changes art. 44. The dispatch list is evidence for an operator, never a declaration of legal compliance.
- [Solo, 1 July 2025, 2025/26](https://sdmuh1solo.sch.id/berita/siapkan-armada-antar-jemput-sambut-tahun-ajaran-baru/) prepares several vehicles for the school year. A [madrasah handbook, 2024/25, ch. VII](https://mi.pembangunan.sch.id/assets/media/fileUnit/MI/MI%20-%20Buku%20Panduan%202024-2025.pdf#page=38) sets registered stops, handover and monthly payments. [Madiun municipal service](https://dishub.madiunkota.go.id/layanan-angkutan-sekolah-gratis-berikut-rute-dan-cara-mendaftarnya/) (undated) registers riders by route and notifies parents after boarding. [Their workflow](https://dishub.madiunkota.go.id/wp-content/uploads/2023/08/9.-PELAYANAN-ANGKUTAN-SEKOLAH-GRATIS.pdf) (August 2023 upload) includes the return from school. Charging must be optional.
- The [NSW checklist](https://education.nsw.gov.au/content/dam/main-education/early-childhood-education/whats-happening-in-the-early-childhood-education-sector/media/ece-resources/transporting-children-safely/DOC23_405698__Kids_and_Traffic_-_Sample_Safe_Transport_Checklist_2023_Accessible.pdf) and [guidance for early years](https://education.nsw.gov.au/content/dam/main-education/early-childhood-education/whats-happening-in-the-early-childhood-education-sector/media/ece-resources/Safe_transportation_of_children_attending_ECEC_services_2023.pdf) (2023) separate driving from counting people, check papers and record a physical sweep. These are safety practices, not Indonesian legislation.
- [BusRight](https://help.busright.com/en/articles/14253121) (23 October 2026) groups pupils by stop and confirms attendance. [SchoolPass](https://schoolpass.com/solutions/bus-ridership-management/) and [Zum](https://www.ridezum.com/cmx/apps-and-dashboards) (undated) show capacity and trip assignments. A phone list should replace the attendant’s paper ticks and family group chat without collecting a GPS trail.

## Requirements

- FR-001. An operator sets a route label, provider (school, hired or municipal), plate, passenger seats for pupils, expiry of STNK, vehicle test and SIM, driver and attendant. Assign two distinct current staff. Keep names in People and choose ordered stops by entering a public meeting place per pupil in pick-up order. No addresses or coordinates. Reuse the list in reverse going home. Edit between trips. Archive instead of destroying history.
- FR-002. Accept each active pupil once, up to the recorded capacity. At registration and at departure require a current guardian decision for `school_transport` through Privacy. The driver stays off the phone. The attendant is a linked teacher, homeroom teacher or operator. The principal oversees. A treasurer sees only rider lists for billing.
- FR-003. From a loaded roster the assigned attendant starts a trip online for the current school day, choosing the direction. Check papers through that day, current staff, pupils and consent. Refuse an overlapping vehicle, crew member or pupil. Freeze the manifest until close.
- FR-004. An attendant taps Naik, Turun after handover, or Tidak ikut after checking absence. Keep phone observation time separate from server receipt. Before closing they can correct a mistake on that pupil, retaining every prior revision. Distinguish onboard, not yet counted and accounted for. Close only with no one waiting or aboard and explicit confirmation of a physical sweep to the back. This does not prove the vehicle is empty.
- FR-005. With a loaded trip, queue changes without a signal. Keep encrypted pending commands scoped to the account and school. Show what is unsent, retry in order with the same keys on reconnection and surface refusals. Never automatically overwrite a different version. A device without storage must warn the attendant. No roster persisted for a cold offline start.
- FR-006. The family portal shows only the linked child's recent attendance, direction and times after sync, including corrections. State that a report can arrive late. No position, stop, other people or money.
- FR-007. Transport works alone and never decides who owes money. A treasurer with 0019 rights may select a published activity plan for an authorised service and preview just the registered riders through the Finance client (`scopeMode=students`). Confirm the amount and selected pupils before issuing. Finance checks authority, eligibility, consent, relief and replay. No automatic recurring charge or boarding refusal over debt.
- BR-001. One route has one assigned vehicle and crew at a time. Only the assigned attendant can write a trip. All expected riders must have a final outcome. The closed count, roster and directions remain in the school copy. Changing a roster never rewrites a prior trip.
- BR-002. A withdrawal before departure blocks starting. A trip already in progress still needs every rider accounted for. The school follows its emergency and safeguarding procedure if signal, access or equipment fails.
- NFR-001. Off by default behind `transport.shuttle`. Lapse permits staff reads and export only. Every read is audited. A failed audit rolls back the write. No names, plates, stops or request content in logs.
- NFR-002. No GPS, route optimisation, ID images, biometric checks, SMS or new payment system. Test 360 and 1280 px with an actual loss of connectivity. Use existing storage encryption. Verify school policy before any activation.

## Experience

The office edits one route with a roster by class. The attendant opens only their assigned list, checks names and the remaining count at the door, then checks the empty vehicle. A principal opens the same register without write actions. Treasury sees a route and its participants, then the Finance preview. Guardians open the child's page after the network is back.

## Contract

Under `/api/v1/transport`. Every POST takes Idempotency-Key and edits also require If-Match. GET returns 200, successful writes 201 with ID and new version. All responses are private.

| Method and path                | Permission                 | Input or result  |
| ------------------------------ | -------------------------- | ---------------- |
| GET `/routes`                  | `transport.shuttle.read`   | ShuttleList      |
| GET `/riders`                  | `transport.rider.read`     | RiderList        |
| GET `/child`                   | `transport.ride.read`      | ChildJourneys    |
| POST `/routes`                 | `transport.shuttle.create` | ShuttlePlan      |
| POST `/routes/{id}`            | `transport.shuttle.update` | ShuttlePlan      |
| POST `/routes/{id}/departures` | `transport.trip.start`     | ShuttleDeparture |
| POST `/routes/{id}/marks`      | `transport.trip.mark`      | RiderMark        |
| POST `/routes/{id}/checks`     | `transport.trip.finish`    | ShuttleCheck     |

| Status | Title                                                     |
| ------ | --------------------------------------------------------- |
| 403    | Anda tidak bertugas di rute ini                           |
| 404    | Rute tidak ditemukan                                      |
| 409    | Akun Anda belum terhubung ke data pegawai                 |
| 409    | Perjalanan masih berlangsung. Tuntaskan pemeriksaan dulu  |
| 412    | Daftar berubah. Periksa catatan terbaru sebelum mengulang |
| 422    | Periksa izin wali untuk setiap peserta                    |
| 422    | Periksa masa berlaku STNK, uji berkala, dan SIM           |
| 422    | Masih ada murid yang belum turun atau belum diperiksa     |
| 422    | Periksa jumlah kursi, petugas, dan daftar peserta         |
| 422    | Catatan berbeda sudah memakai nomor kiriman ini           |

## Data and threats

Transport owns `shuttle_revision`, append-only by unit, route and version. Keep opaque staff and pupil IDs in the plan, latest trip, per-rider marks and timestamps, actor, action, school day, submission key and digest. The latest version drives the staff view. The school copy includes revisions. Resolve names at read time, including after a change of assignment. Limit rider reads to their job. For family reads, a function owned by the migration role binds unit and child from the session and projects only that child's marks.

- Missing staff is a refusal. Apply the attendant filter **after** choosing the current version. A former attendant cannot read old roster versions.
- Another unit cannot insert a revision or recover one by ID. RLS applies to every query. No table access from the family role. A pupil account has no guardian grant.
- Serialise changes at school level. An identical key and digest replays only for that actor, route and operation. A different request fails. A stale mark must never change a later trip.
- A lost phone risks exposing the loaded page. Keep names out of the persistent queue, use a device lock and follow school incident procedures. Review the offline retention period and processing purpose with Fariz before enabling.

## Acceptance

- AC-001. The operator creates and edits a checked route. Reject duplicate, unknown, unconsented and over-capacity riders, a driver acting as attendant and expired papers at departure.
- AC-002. Only the assigned attendant can start and mark. No overlapping crew, vehicles or pupils. A pending or onboard child prevents close. Corrections and the final sweep leave evidence.
- AC-003. A lost connection keeps the list usable. The same submission is safe after reconnect. One of two stale writes wins. No names in device storage.
- AC-004. Guardians see only their child's latest reported state per trip. A wrong child, family table query, missing staff link and foreign unit are refused. Test switch, lapse, school copy and audit.
- AC-005. A school can complete a free journey on a phone and desktop. The treasurer's preview selects the active riders only and requires separate confirmation. The activity plan and financial controls stay in 0019.

## Stories

ST-70.0 contracts. ST-70.7 dispatch and family projection. ST-70.8 attendant, treasury and guardian screens. All three prove AC-001 through AC-005 together.

# 0085. School events

Status: Adopted for build under Fariz's delegation, 2026-12-26; awaiting his review
Owner: Fariz
Lane: 3
Release: v1.0.0
Epics: EP-70
Modules: events, roster, access, audit, org, privacy, people, apps/frontend/web
Updated: 2026-12-26

## Objective

Run an event from a date on the shared calendar to a printable laporan pertanggungjawaban (LPJ). A teacher at the door can trust the list without seeing guardian paperwork. See [D105](../plans/decisions.md#d105).

## Evidence

Read on 26 December 2026. No school year or publication date identified for the overseas product pages.

- A [private SMA permission slip](https://sma.santaursulajakarta.sch.id/wp-content/uploads/2025/08/buku-panduan-2026-2027-gabungan.pdf#page=42) for 2026/27 names a specific activity, date and place. A reschedule can invalidate an entire pile of forms. [NSW excursion procedures](https://education.nsw.gov.au/policy-library/policies/pd-2005-0290-04) also describe venue information and signed acknowledgements for parents. Overseas example only, version date unconfirmed.
- [MAN 1 Bandar Lampung](https://man1balam.sch.id/read/173/pengurus-osis-man-1-bandar-lampung-sampaikan-lpj) on 12 March 2022 describes a written LPJ with results, obstacles and remedies for the 2020/21 committee. [MAN 5 Bogor](https://man5bogor.sch.id/beritadetail/laporan-pertanggungjawaban-badan-pengurus-harian-osis-dan-ekstrakurikuler-man-5-bogor-2022-2023) adds budget detail for 2022/23. The article gives conflicting August and September 2023 dates. One report per event lets the next committee see what to improve.
- [Permendikdasmen 8/2026](https://ditsd.kemendikdasmen.go.id/upload/pages/permendikdasmen-8-2026_1770859958.pdf#page=15) and the [ministry’s BOS guidance](https://pusatinformasi.rumahpendidikan.kemendikdasmen.go.id/hc/id/articles/52427692181529-Ketentuan-Penggunaan-Dana-BOS-Reguler) include extracurricular activities. This tool neither determines funding eligibility nor replaces ARKAS or any required submission.
- [School Bytes](https://www.schoolbytes.education/features/event-management/) brings permissions and attendance together. [Compass](https://www.compass.education/uk/a-guide-for-parents-families/) surfaces outstanding decisions. [Eventbrite](https://www.eventbrite.com/features/check-in-app/) gives door staff a phone list. Use those patterns with the school's existing written permission channel.

## Requirements and user experience

- FR-001. An operator enters the public schedule in Kalender (0007) then chooses that activity or meeting by day in Acara. Link by identifier and version. Keep planning details out of the public note. Show the calendar link and the frozen title and dates. Require venue, proposal file reference, capacity, funding source, whole-rupiah budget, and at least one task with responsible staff and deadline. The tasks define the committee. Allow editing before approval.
- FR-002. A principal reviews the proposal and opens registrations. Operators and principals can cancel with a reason before the report. Cancellation here stops operations. Use Kalender separately to remove a cancelled public listing. A committee member sees their events, checks off assigned work or reopens it and takes attendance.
- FR-003. The office books an adult guest by unique ticket reference or a pupil by class and active guardian, recording the reference of a signed permission for this event. Allow withdrawal to release a place. Keep the paper originals with the school. No guest names, identity numbers, phone numbers, signature capture or document uploads.
- FR-004. From the door list mark present or absent, allowing corrections on event days. After the last day starts and all tasks and marks are complete the operator records realised expenditure, evidence reference, results, obstacles and next steps. Provide a printable summary with plan, actual, counts and narrative. Freeze the LPJ.
- BR-001. A different staff member and account must approve. Block approval and booking after the end date. A changed or removed calendar record blocks approval, booking and marks. Withdrawals, cancellation and accounting for completed work remain available. Only one active plan per calendar entry.
- BR-002. One active booking per pupil or ticket. Never oversell even for simultaneous submissions. Invoke current guardian authority and child processing checks for registration and for a positive mark. A permission slip and processing consent are distinct. Cancel an unused seat after withdrawal of permission. Teacher access requires assignment. Limit the permission record to the office.
- BR-003. Compare the budget and actual in exact rupiah. No posting, charging, authorisation to spend, payment, public signup, emergency register or risk assessment. The event mark is for participation at least once across the time span. It does not change class attendance.
- NFR-001. Optional pack and `events.programme` off by default. Require unit membership and staff binding. Use school time. Audit reads and changes without names or narrative. The door list is private and online. Provide retries for bad connections.

## Contract

Prefix paths and permissions with events. GET returns 200. POST takes Idempotency-Key and returns 201 with ProgrammeSaved (id and version). Changes require If-Match, 428 if missing and 412 if stale. See [0005](0005-roles-and-permissions.md).

| Method and path             | Operation         | Permission      | Body            |
| --------------------------- | ----------------- | --------------- | --------------- |
| GET `/plans`                | listEventPlans    | `plan.read`     | ProgrammeList   |
| GET `/plans/{id}`           | readProgramme     | `plan.view`     | ProgrammeDesk   |
| POST `/plans`               | planProgramme     | `plan.create`   | ProgrammeDraft  |
| POST `/plans/{id}/change`   | changeProgramme   | `plan.update`   | ProgrammeDraft  |
| POST `/plans/{id}/open`     | openProgramme     | `plan.approve`  | ProgrammeCheck  |
| POST `/plans/{id}/cancel`   | cancelProgramme   | `plan.cancel`   | ProgrammeReason |
| POST `/plans/{id}/tasks`    | setProgrammeTask  | `task.update`   | TaskProgress    |
| POST `/plans/{id}/book`     | bookProgramme     | `seat.create`   | SeatRequest     |
| POST `/plans/{id}/withdraw` | withdrawProgramme | `seat.cancel`   | SeatChange      |
| POST `/plans/{id}/roll`     | markProgramme     | `roll.update`   | SeatMark        |
| POST `/plans/{id}/report`   | reportProgramme   | `report.create` | ProgrammeReport |

| Status | Problem              | Title                                                   |
| ------ | -------------------- | ------------------------------------------------------- |
| 403    | events-off           | Sekolah belum membuka pengelolaan acara                 |
| 409    | events-staff         | Akun Anda belum terhubung ke data pegawai               |
| 422    | events-consent       | Periksa izin wali dan data murid                        |
| 404    | not-found            | Acara tidak ditemukan                                   |
| 422    | idempotency-conflict | Catatan berbeda sudah memakai nomor kiriman ini         |
| 403    | events-duty          | Periksa pembagian tugas panitia                         |
| 422    | events-fields        | Periksa isian dan pembagian tugas                       |
| 403    | events-self          | Minta kepala sekolah lain memeriksa rencana ini         |
| 409    | events-calendar      | Jadwal berubah. Periksa kalender dan susun rencana baru |
| 409    | events-full          | Kuota penuh. Periksa daftar peserta                     |
| 409    | events-repeat        | Peserta sudah terdaftar                                 |
| 409    | events-linked        | Jadwal sudah dipakai. Buka acara yang ada               |
| 409    | events-stage         | Periksa tanggal dan status acara                        |
| 422    | events-incomplete    | Periksa semua tugas dan kehadiran sebelum menyimpan LPJ |

## Data and threats

- The events module owns programme (calendar version, plan, committee, attendance and report, budget and actual bigint) and submission (unit-scoped replay receipt, audit trail link by id and version). Store only internal IDs, opaque ticket and paper references. No names in either table. Unit RLS including forced policy and no direct family access.
- Serialise updates, compare versions, verify scope before disclosing private data and compare request digests before replay. Freshly read the roster calendar in the write transaction. Snapshot the plan before approval. A cancellation is kept with the reason. The office owns retention and access to physical records. Fariz to confirm retention, guardian procedure and `school_event` purpose before activation.

## Acceptance

- AC-001. Start from Kalender, edit a plan, reject self-approval, open registration and stop it on cancellation or a schedule change.
- AC-002. Verify committee scope and task progression. Another teacher cannot read the list or mark attendance.
- AC-003. Check signed permission, wrong guardian, duplicates, withdrawal, guest tickets, consent loss and contention for one place.
- AC-004. Check the date window, corrections, unfinished work, totals, report completion and immutability.
- AC-005. Test tenant and family isolation, audit, missing staff, entitlements and flag, replay, conflicting key, races, stale version and school copy.
- AC-006. On phone and desktop publish the date, plan, approve, book, mark attendance and finish the LPJ on the real API.

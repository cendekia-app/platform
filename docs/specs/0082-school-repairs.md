# 0082. Repairs and planned maintenance

Status: Adopted for build under Fariz's delegation, 2026-12-26; awaiting his review
Owner: Fariz
Lane: 3
Release: v1.0.0
Epics: EP-70
Modules: procurement, notify, access, audit, people, org, apps/frontend/web
Updated: 2026-12-26

## Objective

A teacher can flag a dangerous fitting on a phone between lessons. The operator can direct work,
see the next service date, ask for parts and show the reporter what changed. See [D102](../plans/decisions.md#d102).

## Evidence

Read on 26 December 2026. None of these service procedures prescribes a national school year or interval.

- [A state madrasah service standard](https://man2-tulungagung.sch.id/wp-content/uploads/2025/12/F.3.1-SK-STANDAR-PELAYANAN-MAN-2-TA-2025.pdf#page=31) for 2025, pp. 31–32, accepts faults from teachers,
  staff and pupils at the desk, in person or online. A photo helps. Staff log and inspect the fault,
  escalate purchases to the principal and tell the reporter the result. A register alone leaves callers chasing updates.
- [A madrasah procedure](https://ma-mafaza.sch.id/wp-content/uploads/2026/04/SOP-Pemeliharaan-Sarana-dan-Prasarana.pdf#page=2) (filed April 2026, effective period unclear) separates scheduled work
  from faults, including labour and materials. [A private school group](https://www.sekolah-masehi-kudus.sch.id/layanan-internal/) (undated)
  escalates work its unit cannot complete. A dated job survives a change of staff or a delayed order.
- [The ministry](https://www.kemendikdasmen.go.id/berita/14789-kemendikdasmen-tegaskan-pentingnya-partisipasi-catur-pendidikan-pada-budaya-sekolah-aman-dan-nyaman) discussed physical protection and accessible facilities on 23 February 2026.
  [Dapodik guidance](https://bbpmpjateng.kemendikdasmen.go.id/panduan-pengisian-data-sarpras-di-dapodik-untuk-dak-fisik-2025/) in 2024 concerned DAK 2025. A repair ticket cannot certify a building,
  prove funding eligibility or replace an external submission.
- [A US paper form](https://www.sintegleska.edu/uploads/1/1/3/8/11384118/master_-_maintenance_work_request%5B1%5D.pdf#page=1) (undated) separates emergencies and records who repaired the fault.
  [Limble](https://help.limblecmms.com/en/articles/9827019-submitting-maintenance-requests-using-limble) (1 August 2025) returns updates to the requester. [UpKeep](https://help.onupkeep.com/en/articles/9627833-how-administrators-and-limited-administrators-can-approve-and-manage-work-order-requests) connects triage,
  photos and assignment. [MaintainX](https://help.getmaintainx.com/set-work-order-recurrence) starts repeating work with a due date. The last two are
  ongoing help pages. Schools pick dates to match equipment and service records.

## Requirements and experience

- FR-001. Any linked school staff member can enter a report directly or at the desk for a visitor,
  parent or pupil. Ask for place and defect, an optional photo of the object and a danger switch.
  Tell the reporter to alert staff immediately when danger exists. The desk relays the outcome to walk-ins.
  No public uploads, pupil identities, emergency dispatch or contractor accounts.
- FR-002. Operators see open hazards first, then urgent work, regular work and completed records.
  Show place, issue, status and due date. Operators can assign or reassign current staff, raise urgency,
  set a deadline, and schedule preventive visits directly on the monthly agenda. No automatic repeats.
- FR-003. Operators can ask for parts from the job under 0080 when purchasing is on. Create a normal
  request and associate its ID in the same transaction. Follow approval, ordering and receipt there.
  No supplier commitments from this screen. A separate purchase remains possible after a refusal.
- FR-004. Close assigned work with the result and a photo. Require explicit safety confirmation on hazards.
  Send the reporter an inbox update on assignment and completion, and notify the assignee on assignment.
  The principal can inspect all work. Other staff see their own reports and current assignments only.
- BR-001. Danger survives reassignment. Dates use the school zone. Reject past deadlines, stale edits,
  double closing, conflicting request keys and a second linked order. Require the separate purchase grant.
- NFR-001. Aim for a report within one minute on a phone. Keep photos out of lists, downsize on the phone
  and decode and re-encode bounded JPEGs on the server. Allow retry after disconnection.
  Every write includes Idempotency-Key and every revision requires If-Match.

## Contract

All paths relative to procurement. List and photos return 200 with private caching rules.
Writes return 201 with ID and version or replay the result. Permissions start with `procurement.`.

| Operation          | Method and path           | Permission         | Input            |
| ------------------ | ------------------------- | ------------------ | ---------------- |
| listRepairs        | GET /repairs              | repair.read        | Optional cursor  |
| repairPhotos       | GET /repairs/{id}/photos  | repair.read        | ID               |
| reportRepair       | POST /repairs             | repair.create      | RepairReport     |
| planMaintenance    | POST /maintenance         | maintenance.create | MaintenancePlan  |
| assignRepair       | POST /repairs/{id}/assign | repair.assign      | RepairAssignment |
| requestRepairParts | POST /repairs/{id}/parts  | repair.order       | PurchaseRequest  |
| closeRepair        | POST /repairs/{id}/close  | repair.close       | RepairCompletion |

| HTTP | Title                                               |
| ---- | --------------------------------------------------- |
| 403  | Fitur ini belum dibuka untuk sekolah Anda           |
| 403  | Anda tidak memiliki akses ke catatan ini            |
| 404  | Data tidak ditemukan                                |
| 409  | Status sudah berubah. Muat ulang untuk melanjutkan  |
| 409  | Kepala sekolah perlu mencatat aturan pengadaan dulu |
| 422  | Pilih pegawai yang masih bertugas                   |
| 422  | Gunakan foto JPG yang lebih kecil                   |
| 422  | Periksa tanggal dan lengkapi keterangan             |
| 422  | Permintaan ini sudah dipakai untuk isian lain       |
| 503  | Catatan sekolah belum bisa diproses                 |

Shared precondition and purchase errors follow [0080](0080-purchasing.md).

## Data and threats

Procurement owns repair_revision. Forced tenant RLS, append-only snapshots and separate photo bytes
on the reporting or closing revision allow an export and a trace of responsibility. Limit each photo to
512 KiB and 1600 pixels per side. Tell staff to keep people, documents and identifiers out of photos.
Check access against the latest assignment before reading either photo. Reject guessed IDs as missing.
The family role has no table privileges. Log reads by target and writes by version, never photo bytes.
Keep inbox content generic. Write notices and audits with the job or roll everything back.
Leave the flag off pending a retention decision for school records and images.

## Acceptance

- AC-001. A teacher can submit on a phone, retry once after a lost response and see only relevant reports.
- AC-002. Danger outranks routine work across staff. An operator can set the worker and schedule preventive jobs.
- AC-003. Parts create one ordinary purchase with the existing controls. Turning off purchasing leaves reporting available.
- AC-004. Closing requires evidence and any safety check. The reporter can inspect the result and receives an inbox update.
- AC-005. Other schools, unrelated staff, family sessions, expired access, stale writes and malformed images fail safely.

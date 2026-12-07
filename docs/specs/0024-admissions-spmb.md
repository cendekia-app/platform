# 0024 Admissions (SPMB)

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.4.0
Epics: EP-30
Modules: admission, org, auth, access, entitlement, people, roster, document, privacy, audit, importer, finance, notify
Depends on: 0003, 0004, 0005, 0006, 0007, 0008, 0009, 0015, 0017, 0019
Updated: 5 December 2026

## Summary for approval

- **Decides:** a unit publishes its intake terms and capacity, parents apply from a phone without an account, staff
  verify evidence, run an explainable selection (publishing needs a second person), announce results privately, fill
  vacancies from an auditable reserve list and enrol accepted pupils through 0007. Each unit keeps its own queue.
- **Leaves out:** central foundation admissions; registry lookups; payment processing; public lists of children.
- **Assumed defaults a reviewer may strike:** expired offers are released nightly by a `reconcile` step; no fees
  unless a BLOCKING decision allows them.
- **Risks:** children's documents in a public portal (controls per unit, BLOCKING); local SPMB rules differ by
  region (versioned unit policy).
- **Release split:** every story is v0.4.0.

## Objective

A unit publishes its intake terms and capacity. Parents and legal guardians apply from a phone without creating a
Cendekia account. The unit verifies evidence, runs an explainable selection, announces results privately, fills
vacancies from an auditable reserve list and enrols the accepted pupils. The foundation retains separate queues,
admissions records and accounting for each of its units.

## Evidence and assumptions

- EP-30 covers the branded portal, waves, tracks, documents, selection, announcement and conversion. The roadmap
  places the intake ahead of the July school year. [Roadmap](../ROADMAP.md) · [PRD](../../PRD.md)
- Permendikdasmen 3/2025 sets SPMB routes, general eligibility, inspection of evidence, selection, announcement and
  re-registration. The 2026/27 circular and each competent locality's _juknis_ implement that cycle. Partner
  private schools can be subject to an approved local arrangement. Use the current cycle's operative version,
  including lawful exceptions at levels and units where the route model does not apply.
  [SPMB regulation](https://bpmpbabel.kemendikdasmen.go.id/PPID/wp-content/uploads/2025/07/Permendikdasmen-Nomor-3-Tahun-2025-JDIH-2.pdf) · [Field reference](../architecture/external-systems.md#spmb-and-kemenag-pmb)
- Kemenag issues separate PMB madrasah guidance. Dirjen Pendis 10041/2025 is the 2026/27 example. For MI, MTs
  and MA, use the applicable Kemenag version, madrasah status and local instructions before opening a wave.
  [Kemenag transmittal](https://sulteng.kemenag.go.id/files/show/01kerfhybzfyk168p9n3nga946-AKe.pdf) · [EMIS](../architecture/external-systems.md#emis)
- An NISN syntax check is distinct from matching the pupil at the official lookup or Verval PD. No shared admissions
  or government-write interface is assumed. A KIP credential or evidence of PIP may support eligibility review,
  with the authority verifying the applicable basis. Nomination, programme award and money received are separate.
  [Identifiers](../architecture/external-systems.md#4-identifiers) · [SIPINTAR and PIP](../architecture/external-systems.md#sipintar-pip-and-kip)
- UU 27/2022 treats children's data as specific personal data and requires parent/guardian consent and special
  processing. Undertake a high-risk assessment and determine DPO applicability. Verify deployment classification,
  processor locations, retention and transfer basis before public processing. [UU 27/2022](https://peraturan.bpk.go.id/Details/229798/uu-no-27-tahun-2022) · [Regulatory context](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- Public-school registration under the SPMB rule is free. Applicable financing rules also constrain private units;
  record the legal authority and terms before any proposed charge. Under Permendikbud 75/2016 a school committee
  may raise voluntary donations and aid and is barred from levies. [School financing](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

## Non-Goals

- Central foundation admissions, shared cross-unit priority, a national eligibility authority, automatic civil
  registry or NISN lookup, Dapodik or EMIS synchronisation, or allocation to another institution.
- A test delivery engine, biometric assessment, inferred disability or poverty scoring, payment processing,
  automatic scholarships, automatic applicant account creation or a pre-enrolment receivables ledger.
- A public directory of children's names, rankings, status, proof or identities. The official authority owns any
  additional legally required publication or offline process, with its own lawful disclosure.

## Requirements

- FR-001: When an operator prepares admission, the system shall bind the published unit portal to a versioned
  intake for one target grade and July–June school year, with dated waves, routes, seats, evidence policy,
  authorised ranking, publication dates, response windows and retention policy. When the principal publishes,
  it shall verify the applicable authority and guard against overlapping active waves or excess capacity.
- FR-002: When a guardian opens a published portal, the system shall show branding, the applicable SPMB, PMB
  or private terms, available grades, capacity, deadlines, requirements and assistance contact. When starting or
  recovering a draft, it shall validate Turnstile on the server and verify the guardian's contact without
  requiring an account. If verification is unavailable, the system shall preserve any existing draft.
- FR-003: When a parent or legal guardian submits on behalf of a child, the system shall record the effective
  notice version, purpose-specific consent, claimed relationship and timestamp. It shall require school verification
  of authority before eligibility is confirmed or records move to another module. When consent is withdrawn before
  conversion, it shall stop optional processing, withdraw the candidate and apply the approved retention policy.
- FR-004: When the applicant attaches evidence, the system shall accept only purpose-allowed files to private
  quarantine, validate type/content and scan them before use. It shall support akta kelahiran or lawful equivalent,
  KK or authorised domicile evidence, rapor, KIP/PIP evidence and route-specific proofs. It shall restrict
  document access, allow a correction where the rule permits and keep verification and access evidence.
- FR-005: When staff verify a candidate, the system shall record checklist decisions, verified ranking inputs,
  authority evidence and any manually checked NISN with source, check date, reviewer and outcome. If identity
  is unknown, conflicting or a duplicate is suspected, it shall require documented review, never invent an NISN
  or silently merge records.
- FR-006: Where a track permits an assessment, the system shall let an operator allocate a test or interview
  slot and record attendance and approved results separately. It shall enforce capacity on assignment and
  rescheduling and communicate time and place privately. It shall block disallowed tests, including for SD
  class I when the SPMB rule applies.
- FR-007: When intake closes, the system shall generate a reproducible selection preview from eligible records,
  approved route order and seat limits. When a distinct principal approves a current preview and the publication
  time arrives, it shall commit the offers, reserve order and non-selection decisions, with pending outcomes
  withheld before publication. It shall not publish an unresolved cutoff tie.
- FR-008: When a guardian accepts, declines, or withdraws, the system shall validate the verified session,
  offer deadline and version. When a seat becomes available before the authorised final date, the system shall
  allow the next eligible reserve candidate to receive one offer in the approved order. It shall record each
  transition, including expiry and the released seat.
- FR-009: When authorised staff convert an accepted candidate, the system shall atomically create or explicitly
  resolve the scoped student, create or link the verified guardian, enrol the student in the target semester
  and class through 0007, and save the immutable conversion references. It shall recheck quota, dates, consent,
  duplicates and authority. It shall never silently create an account, reinstate a departed pupil or transfer
  a pupil between units.
- FR-010: When lawful registration and entry charges are approved for a converted candidate, the system shall
  hand the canonical admissions charge references to 0019 for one-time invoicing. Public SPMB, public PMB and
  any unapproved fee basis shall have no admissions charge. Selection shall never depend on payment. Admissions
  shall never accept payment, generate a second invoice, or create receipts.
- FR-011: When a case is withdrawn, rejected, expires or converts, the system shall start the approved
  class-based retention workflow. It shall revoke file and session grants at the appropriate deadlines, purge
  eligibility and identity originals when lawful, and preserve only the approved minimum proof and legal holds.
  Post-conversion student history and finance evidence stay with their owners.
- FR-012: When an authorised operator requests a new-pupil export, the system shall register a scoped 0008 CSV
  and XLSX source for converted, enrolled pupils and the intended unit/period. It shall include documented
  Dapodik comparison fields and verification status, and preserve separate EMIS and NSM context for madrasah.
  A failure outside Cendekia shall leave the enrolled records unchanged.
- FR-013: When an admissions action requires evidence, the system shall audit the protected access, write,
  publication, seat action, conversion, export or disposition with unit, actor/evidence and version. When sending
  admissions notices, the system shall provide a private retrieval link without a child's name, decision,
  documents, candidate status or score in the notice.

## Business Rules

- BR-001: The system shall resolve the unit and admissions regime from verified institutional evidence. A
  public portal ID selects one unit; a foundation cannot combine quotas or authenticate a guardian for sibling
  units. A grade has a published cap for its target year, including held offers, accepted seats and converted
  seats. Route/wave limits sit within that cap. Preserve dates as school-year/semester dates when they describe
  the academic period, using Asia/Jakarta as the school-day basis, and UTC instants for deadlines displayed in WIB or the unit's
  declared civil time. All clients enforce the same saved cutoff instant.
- BR-002: The system shall enforce applicable public SPMB route/level rules and the versioned local guidance,
  including authorised exceptions and evidence alternatives. Public SD does not have Prestasi. SMK uses its
  specific selection and priority rules. Ordinary private units configure their routes, subject to signed
  authority and the applicable fee and nondiscrimination rules. Partner intake follows the participating
  authority's version. Madrasah PMB shall use its own regime. [SPMB arts. 6–7, 28, 30, 33 and 42–48](https://bpmpbabel.kemendikdasmen.go.id/PPID/wp-content/uploads/2025/07/Permendikdasmen-Nomor-3-Tahun-2025-JDIH-2.pdf) · [Kemenag PMB](../architecture/external-systems.md#spmb-and-kemenag-pmb)
- BR-003: The system shall separate eligibility, rank and payment. It shall compare the exact, prepublished
  criteria in order, with integer scores and measured distances from accepted evidence, and require an
  authority-approved final tie rule or documented adjudication. Missing required inputs cannot become zero.
  Personal relationships, application payment, inferred traits and internal IDs never decide a public seat.
- BR-004: The system shall treat pupil and household identifiers as strings, preserve leading zeros and verify
  issuance independently of syntax. NISN is ten digits, NIK and NKK sixteen and NPSN eight uppercase letters
  or digits, NSM twelve digits. A KK number identifies a household and cannot establish an individual match.
  Collect or retain full NKK/NIK only for a recorded permitted purpose, with separate protection and expiry.
  [Identifier rules](../architecture/external-systems.md#4-identifiers)
- BR-005: The system shall retain the least evidence needed for the active intake, review and any lawful dispute.
  It shall use an approved JRA or controller schedule for rejected/withdrawn and converted cases, documented
  legal hold, approved region and processor controls, and enforce separate privacy access. It shall never
  reuse application consent for optional communications or financial actions. [Privacy and archives](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- BR-006: The system shall retain one durable conversion reference per application and unique active seat
  reservation per pupil and unit/year, serialised at the grade and route caps. Decisions, allocations and fee
  issue shall be independently replayable. A charge is integer rupiah, validated by 0019 even after a seat
  is confirmed, with no client-supplied amount in the conversion command.

## Quality Requirements

- NFR-001: When issuing contact proof, the system shall expire a code after 10 minutes, allow at most 5
  failed attempts, and require fresh proof for an admission session after 30 minutes of inactivity. It shall
  bound the absolute session lifetime to 12 hours and store only digests of bearer credentials.
- NFR-002: When accepting a file, the system shall limit it to 5 MiB and PDF, JPEG or PNG, with at most
  12 required or optional attachment types per application. Staff file links expire in at most 5 minutes.
- NFR-003: When ranking or converting, the system shall use 1 atomic tenant commit for each final outcome.
  It shall persist job and evidence keys and replay no side effects. Proposed v0.4.0 target is a 120-second
  ranking preview for 1,000 applications per grade; collections use bounded cursor pages.
- NFR-004: When delivering messages, files and diagnostics, the system shall leak 0 personal document
  fields, raw OTPs or tokens to logs, aggregate metrics, general events or public pages. Admission session
  and personal-data responses use no-store and no-referrer.

### User Experience

- UX-001: When a guardian applies, the portal shall use plain Indonesian labels including “Daftar murid baru”,
  “Unggah dokumen”, “Kirim pendaftaran”, “Perbaiki dokumen” and “Daftar ulang”. It shall show deadlines,
  consent text and “Minta bantuan sekolah” prominently, including an assisted route.
- UX-002: When a connection drops, the applicant shall recover saved server drafts through re-verification
  and see file, correction, schedule or offer status on a 360-pixel screen, using keyboard and screen reader.
  It shall not persist documents or identity fields in offline browser storage.
- UX-003: When staff review applications, the interface shall explain missing evidence, applied rank rules,
  seat availability and stale reviews in plain Indonesian. The results view shall distinguish “Lolos seleksi”,
  “Cadangan”, “Tidak lolos” and “Sudah terdaftar” without exposing other applicants.

## Contract

Base `/api/v1/admission`, tag `admission`. Staff routes use `X-Unit-ID` and usual staff entitlements. The portal
routes use only an opaque portal UUID. They reject client tenant headers and never accept a foundation or unit ID
in a body. Public permission means an explicit `Public` operation registered with the stated policy; guardian
actions additionally require a verified admission session, distinct from an account. Use an HttpOnly, Secure,
same-site session cookie scoped to the admission portal path and a session-bound CSRF header for writes. Restrict
writes to the configured origin. Applicable routes verify both portal and application relation. Another unit's or
guardian's record is `404 not-found`.

Allow `operator` to prepare, verify, schedule, run ranking previews and convert. Only `principal` approves
publication, seat allocation assessments requiring a decision and waiting-list refill. A principal cannot approve
their own preparation or a ranking revision they prepared or scored. Restricted document reads and Dapodik export
require explicit permissions held by designated staff. Ordinary board, support, teacher and console readers have no
admissions access by default. Portal reads continue while published and entitled for read, including notice and
results on lapse. New drafts, submission, selection and conversion require active `admission` and `core` write
entitlement. Contact proof for authorised result retrieval and controller privacy rights (including consent
withdrawal) are allowed in their bounded scope during lapse and are not academic or finance writes.

### Operations (`admission`)

| Operation                      | Method and path                                                    | Permission                          | Idempotency    | Success                       | Errors (codes)                                                                                                                                  | Covers                         |
| ------------------------------ | ------------------------------------------------------------------ | ----------------------------------- | -------------- | ----------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------ |
| `createAdmissionPortal`        | `POST /portal-branding`                                            | `admission.portal.create`           | key            | 201 `AdmissionPortalSettings` | `admission-state-conflict`                                                                                                                      | FR-001, FR-002                 |
| `updateAdmissionPortal`        | `PATCH /portal-branding/{portalId}`                                | `admission.portal.update`           | If-Match       | 200 `AdmissionPortalSettings` | `admission-policy-invalid`                                                                                                                      | FR-001, FR-002                 |
| `getAdmissionPortal`           | `GET /portals/{portalId}`                                          | `admission.portal.read`             | —              | 200 `AdmissionPortal`         | —                                                                                                                                               | FR-001, FR-002, FR-007         |
| `startAdmissionChallenge`      | `POST /portals/{portalId}/challenges`                              | `admission.challenge.create`        | key            | 202 `AdmissionChallenge`      | `admission-challenge-invalid`, `admission-provider-unavailable`                                                                                 | FR-002, NFR-001                |
| `verifyAdmissionChallenge`     | `POST /portals/{portalId}/sessions`                                | `admission.session.create`          | once           | 201 `AdmissionSession`        | `admission-proof-invalid`                                                                                                                       | FR-002, NFR-001                |
| `listMyAdmissionApplications`  | `GET /portals/{portalId}/applications`                             | `admission.own_application.read`    | —              | 200 `ApplicantPage`           | `invalid-cursor`                                                                                                                                | FR-002, FR-007, UX-002         |
| `createAdmissionApplication`   | `POST /portals/{portalId}/applications`                            | `admission.own_application.create`  | key            | 201 `ApplicantView`           | `admission-window-closed`, `admission-policy-changed`                                                                                           | FR-002, FR-003                 |
| `getMyAdmissionApplication`    | `GET /portals/{portalId}/applications/{applicationId}`             | `admission.own_application.read`    | —              | 200 `ApplicantView`           | `audit-unavailable`                                                                                                                             | FR-005, FR-006, FR-007, FR-008 |
| `updateMyAdmissionApplication` | `PATCH /portals/{portalId}/applications/{applicationId}`           | `admission.own_application.update`  | If-Match       | 200 `ApplicantView`           | `admission-state-conflict`, `admission-policy-changed`                                                                                          | FR-003, FR-004                 |
| `presignAdmissionEvidence`     | `POST /portals/{portalId}/applications/{applicationId}/uploads`    | `admission.evidence.create`         | key            | 201 `AdmissionUploadGrant`    | `admission-evidence-invalid`, `admission-provider-unavailable`                                                                                  | FR-004                         |
| `submitAdmissionApplication`   | `POST /portals/{portalId}/applications/{applicationId}/submit`     | `admission.own_application.submit`  | key + If-Match | 200 `ApplicantView`           | `admission-window-closed`, `admission-consent-required`, `admission-evidence-pending`, `admission-evidence-invalid`, `admission-policy-changed` | FR-003, FR-004, FR-005         |
| `respondToAdmissionOffer`      | `POST /portals/{portalId}/applications/{applicationId}/respond`    | `admission.own_application.respond` | key + If-Match | 200 `ApplicantView`           | `admission-state-conflict`, `admission-offer-expired`, `admission-proof-invalid`                                                                | FR-008, FR-011                 |
| `createAdmissionIntake`        | `POST /intakes`                                                    | `admission.intake.create`           | key            | 201 `AdmissionIntake`         | `admission-policy-invalid`                                                                                                                      | FR-001                         |
| `listAdmissionIntakes`         | `GET /intakes`                                                     | `admission.intake.read`             | —              | 200 `IntakePage`              | `invalid-cursor`                                                                                                                                | FR-001, FR-002                 |
| `getAdmissionIntake`           | `GET /intakes/{intakeId}`                                          | `admission.intake.read`             | —              | 200 `AdmissionIntake`         | —                                                                                                                                               | FR-001                         |
| `updateAdmissionIntake`        | `PATCH /intakes/{intakeId}`                                        | `admission.intake.update`           | If-Match       | 200 `AdmissionIntake`         | `admission-state-conflict`, `admission-policy-invalid`, `admission-fee-not-authorised`                                                          | FR-001, FR-010, FR-011         |
| `publishAdmissionIntake`       | `POST /intakes/{intakeId}/publish`                                 | `admission.intake.publish`          | key + If-Match | 200 `AdmissionIntake`         | `same-person-refused`, `admission-policy-invalid`, `admission-fee-not-authorised`                                                               | FR-001, FR-002, FR-010         |
| `suspendAdmissionIntake`       | `POST /intakes/{intakeId}/suspend`                                 | `admission.intake.publish`          | key + If-Match | 200 `AdmissionIntake`         | `admission-state-conflict`                                                                                                                      | FR-001, FR-011                 |
| `listAdmissionApplications`    | `GET /intakes/{intakeId}/applications`                             | `admission.application.read`        | —              | 200 `AdmissionStaffPage`      | `invalid-cursor`, `audit-unavailable`                                                                                                           | FR-004, FR-005, FR-006, FR-008 |
| `getAdmissionApplication`      | `GET /applications/{applicationId}`                                | `admission.application.read`        | —              | 200 `AdmissionStaffView`      | `audit-unavailable`                                                                                                                             | FR-004, FR-005, FR-009         |
| `reviewAdmissionApplication`   | `POST /applications/{applicationId}/review`                        | `admission.application.review`      | key + If-Match | 200 `AdmissionStaffView`      | `admission-state-conflict`, `admission-evidence-invalid`, `admission-slot-full`, `admission-policy-invalid`                                     | FR-003, FR-005, FR-006         |
| `getAdmissionEvidenceLink`     | `POST /applications/{applicationId}/documents/{documentId}/access` | `admission.evidence.read`           | —              | 200 `AdmissionEvidenceLink`   | `admission-evidence-pending`, `admission-provider-unavailable`, `audit-unavailable`                                                             | FR-004, FR-011, FR-013         |
| `createAdmissionSlot`          | `POST /intakes/{intakeId}/slots`                                   | `admission.slot.create`             | key            | 201 `AdmissionSlot`           | `admission-policy-invalid`                                                                                                                      | FR-006                         |
| `listAdmissionSlots`           | `GET /intakes/{intakeId}/slots`                                    | `admission.slot.read`               | —              | 200 `SlotPage`                | `invalid-cursor`                                                                                                                                | FR-006                         |
| `previewAdmissionRanking`      | `POST /intakes/{intakeId}/rankings`                                | `admission.ranking.preview`         | key + If-Match | 202 `AdmissionRanking`        | `admission-window-closed`, `admission-state-conflict`                                                                                           | FR-007                         |
| `getAdmissionRanking`          | `GET /rankings/{rankingId}`                                        | `admission.ranking.read`            | —              | 200 `AdmissionRanking`        | `audit-unavailable`                                                                                                                             | FR-007, FR-013                 |
| `listAdmissionRankingRows`     | `GET /rankings/{rankingId}/rows`                                   | `admission.ranking.read`            | —              | 200 `RankingRowPage`          | `invalid-cursor`, `audit-unavailable`                                                                                                           | FR-007, FR-013                 |
| `publishAdmissionRanking`      | `POST /rankings/{rankingId}/publish`                               | `admission.ranking.publish`         | key + If-Match | 200 `AdmissionRanking`        | `same-person-refused`, `admission-ranking-stale`, `admission-ranking-blocked`, `admission-state-conflict`                                       | FR-007, FR-013                 |
| `advanceAdmissionWaitlist`     | `POST /intakes/{intakeId}/waitlist-offers`                         | `admission.offer.create`            | key + If-Match | 201 `AdmissionOffer`          | `admission-seat-unavailable`, `admission-state-conflict`                                                                                        | FR-008, FR-013                 |
| `convertAdmissionApplication`  | `POST /applications/{applicationId}/convert`                       | `admission.application.convert`     | key + If-Match | 200 `AdmissionConversion`     | `admission-state-conflict`, `admission-identity-unresolved`, `admission-placement-invalid`, `student-quota-exceeded`                            | FR-009, FR-010, FR-012         |

| Group     | Operation, Indonesian summary and request body where present                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| --------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Portal    | `createAdmissionPortal` — Buat laman pendaftaran (`WritePortalSettings`); `updateAdmissionPortal` — Ubah tampilan pendaftaran (`WritePortalSettings`); `getAdmissionPortal` — Lihat pendaftaran murid baru; `startAdmissionChallenge` — Kirim kode verifikasi (`StartChallenge`); `verifyAdmissionChallenge` — Verifikasi kode (`VerifyChallenge`).                                                                                                                                                            |
| Applicant | `listMyAdmissionApplications` — Lihat pendaftaran saya; `createAdmissionApplication` — Buat draf pendaftaran (`CreateApplicant`); `getMyAdmissionApplication` — Lihat status pendaftaran; `updateMyAdmissionApplication` — Ubah data pendaftaran (`ApplicantForm`); `presignAdmissionEvidence` — Siapkan unggahan dokumen (`AdmissionUploadRequest`); `submitAdmissionApplication` — Kirim pendaftaran (`SubmitApplicant`); `respondToAdmissionOffer` — Tanggapi atau tarik pendaftaran (`ApplicantResponse`). |
| Intake    | `createAdmissionIntake` — Buat periode pendaftaran (`CreateIntake`); `listAdmissionIntakes` — Lihat daftar periode; `getAdmissionIntake` — Lihat periode; `updateAdmissionIntake` — Ubah aturan pendaftaran (`IntakePolicy`); `publishAdmissionIntake` — Terbitkan pendaftaran; `suspendAdmissionIntake` — Hentikan sementara pendaftaran.                                                                                                                                                                     |
| Review    | `listAdmissionApplications` — Lihat daftar calon murid; `getAdmissionApplication` — Lihat data calon murid; `reviewAdmissionApplication` — Periksa pendaftaran (`ApplicationReview`); `getAdmissionEvidenceLink` — Buka dokumen; `createAdmissionSlot` — Tambah jadwal seleksi (`WriteAdmissionSlot`); `listAdmissionSlots` — Lihat jadwal seleksi.                                                                                                                                                            |
| Selection | `previewAdmissionRanking` — Periksa urutan seleksi (`WaveSelection`); `getAdmissionRanking` — Lihat hasil pemeriksaan; `listAdmissionRankingRows` — Lihat urutan seleksi; `publishAdmissionRanking` — Umumkan hasil seleksi (`PublishRanking`); `advanceAdmissionWaitlist` — Tawarkan kursi cadangan (`ReserveSelection`); `convertAdmissionApplication` — Daftarkan sebagai murid (`ConvertAdmission`).                                                                                                       |

Descriptions in English explain the corresponding scope and transition in Behaviour. For generated clients, each
operation uses the body named above and the success schema in the operations table. Commands without a body
accept an empty request. All IDs are UUIDv7. Versions start at one. PATCH and keyed versioned commands return
or check the strong ETag of the named mutable resource. Ranking publication checks the ranking ETag and saved
intake and wave revisions together. An offer response checks the public application ETag and currently bound
offer. A replay first rechecks access, then returns the committed response and replay header for the same canonical
input. OTP verification consumes proof once and sets a cookie; a lost response requires renewed proof and never
creates another application. Keep ordinary replay keys for seven days; keep accepted conversion and finance issue
identities for the life of their evidence. A link is never stored as an idempotent response after its own expiry.

Paginate collections with `limit` 1–200 (default 50) and opaque `cursor`. Intakes order by academic start and ID
descending. Staff and guardian applications order by creation and ID descending; staff filters are `state`,
`waveCode`, `routeCode`. Slots order by start instant then ID. Ranking rows order by route code, ranked position
(null last), then ID. Cursors bind unit, relation, applicable revision and filters. Scope before counting.
Staff create one branded portal per unit and update its institutional support information by ETag. The public
portal returns the unit's brand name, contact, notice and up to 40 published intake summaries. The canonical
unit name and published branding approval remain visible. It
contains no candidate data. Staff-only responses and guardian responses separate reasons and scores. A guardian
only sees approved public-facing issue codes for their own case. A 202 ranking returns
`Location: /api/v1/admission/rankings/{rankingId}` and the client polls that resource.

Admissions registers `admission.new_students` with 0008 `createExport` and existing export polling. Required filter
`intakeId`, formats CSV/XLSX, source permission `admission.new_student_export.read` along with the existing
importer permission. Financial read permission remains with 0019; no public applicant renderer receives invoice
balances, provider references or unapproved banking instructions.

### Schemas

```yaml
components:
  schemas:
    AdmissionID: { type: string, format: uuid, maxLength: 36 }
    AdmissionDay: { type: string, format: date, maxLength: 10 }
    AdmissionInstant: { type: string, format: date-time, maxLength: 40 }
    AdmissionCode: { type: string, maxLength: 32, pattern: "^[a-z][a-z0-9_]{0,31}$" }
    AdmissionReference:
      type: string
      maxLength: 96
      pattern: "^[A-Za-z0-9][A-Za-z0-9_.:/-]{0,95}$"
    AdmissionName:
      type: string
      minLength: 1
      maxLength: 120
      pattern: '^[^\x00-\x1f\x7f]+$'
    AdmissionText:
      type: string
      minLength: 1
      maxLength: 500
      pattern: '^[^\x00-\x1f\x7f]+$'
    AdmissionDigest: { type: string, maxLength: 64, pattern: "^[a-f0-9]{64}$" }
    AdmissionNisn: { type: string, maxLength: 10, pattern: "^[0-9]{10}$" }
    AdmissionNik: { type: string, maxLength: 16, pattern: "^[0-9]{16}$" }
    AdmissionNkk: { type: string, maxLength: 16, pattern: "^[0-9]{16}$" }
    AdmissionCount: { type: integer, format: int32, minimum: 0 }
    AdmissionVersion: { type: integer, format: int32, minimum: 1 }
    AdmissionRegime:
      type: string
      enum: [public_spmb, private_partner, private_unit, public_pmb, private_pmb]
      maxLength: 15
    ApplicantState:
      type: string
      enum:
        [
          draft,
          submitted,
          needs_correction,
          eligible,
          ineligible,
          waitlisted,
          offered,
          not_selected,
          accepted,
          withdrawn,
          expired,
          converted,
        ]
      maxLength: 16
    AdmissionDocumentKind:
      type: string
      enum:
        [
          birth_record,
          family_card,
          domicile_proof,
          report_card,
          kip_pip_proof,
          transfer_proof,
          achievement_proof,
          guardian_authority,
          other_approved,
        ]
      maxLength: 21
    WritePortalSettings:
      type: object
      additionalProperties: false
      required: [displayName, assistance, theme]
      properties:
        displayName: { $ref: "#/components/schemas/AdmissionName" }
        assistance: { $ref: "#/components/schemas/AdmissionText" }
        theme: { type: string, enum: [indigo, green, neutral], maxLength: 7 }
    AdmissionPortalSettings:
      type: object
      additionalProperties: false
      required: [id, version, settings]
      properties:
        id: { $ref: "#/components/schemas/AdmissionID" }
        version: { $ref: "#/components/schemas/AdmissionVersion" }
        settings: { $ref: "#/components/schemas/WritePortalSettings" }
    AdmissionPortal:
      type: object
      additionalProperties: false
      required: [id, unitName, settings, intakes]
      properties:
        id: { $ref: "#/components/schemas/AdmissionID" }
        unitName: { $ref: "#/components/schemas/AdmissionName" }
        brandImageUrl: { type: string, format: uri, maxLength: 2048 }
        settings: { $ref: "#/components/schemas/WritePortalSettings" }
        intakes:
          type: array
          maxItems: 40
          items: { $ref: "#/components/schemas/PublicIntake" }
    PublicIntake:
      type: object
      additionalProperties: false
      required:
        [id, gradeLabel, schoolYear, capacity, waves, policyVersion, noticeVersion, noticeText]
      properties:
        id: { $ref: "#/components/schemas/AdmissionID" }
        gradeLabel: { $ref: "#/components/schemas/AdmissionName" }
        regime: { $ref: "#/components/schemas/AdmissionRegime" }
        schoolYear: { type: string, maxLength: 9, pattern: "^[0-9]{4}/[0-9]{4}$" }
        capacity: { type: integer, format: int32, minimum: 1, maximum: 10000 }
        policyVersion: { $ref: "#/components/schemas/AdmissionVersion" }
        noticeVersion: { $ref: "#/components/schemas/AdmissionReference" }
        noticeText: { type: string, minLength: 1, maxLength: 6000 }
        waves:
          type: array
          minItems: 1
          maxItems: 12
          items: { $ref: "#/components/schemas/AdmissionWave" }
        officialResultsUrl: { type: string, format: uri, maxLength: 2048 }
        feeNotice: { $ref: "#/components/schemas/AdmissionText" }
    AdmissionWave:
      type: object
      additionalProperties: false
      required:
        [
          code,
          opensAt,
          closesAt,
          correctionsCloseAt,
          publishesAt,
          initialOfferUntil,
          finalOfferUntil,
          conversionUntil,
          reserveOfferHours,
          capacity,
          routes,
        ]
      properties:
        code: { $ref: "#/components/schemas/AdmissionCode" }
        opensAt: { $ref: "#/components/schemas/AdmissionInstant" }
        closesAt: { $ref: "#/components/schemas/AdmissionInstant" }
        correctionsCloseAt: { $ref: "#/components/schemas/AdmissionInstant" }
        publishesAt: { $ref: "#/components/schemas/AdmissionInstant" }
        initialOfferUntil: { $ref: "#/components/schemas/AdmissionInstant" }
        finalOfferUntil: { $ref: "#/components/schemas/AdmissionInstant" }
        conversionUntil: { $ref: "#/components/schemas/AdmissionInstant" }
        reserveOfferHours: { type: integer, format: int32, minimum: 1, maximum: 168 }
        capacity: { type: integer, format: int32, minimum: 1, maximum: 10000 }
        routes:
          type: array
          minItems: 1
          maxItems: 16
          items: { $ref: "#/components/schemas/AdmissionRoute" }
    AdmissionRoute:
      type: object
      additionalProperties: false
      required: [code, label, capacity, evidence, criteria, selectionNotice, finalTie, assessment]
      properties:
        code: { $ref: "#/components/schemas/AdmissionCode" }
        label: { $ref: "#/components/schemas/AdmissionName" }
        capacity: { $ref: "#/components/schemas/AdmissionCount" }
        evidence:
          type: array
          maxItems: 12
          items: { $ref: "#/components/schemas/EvidenceRule" }
        criteria:
          type: array
          minItems: 1
          maxItems: 10
          uniqueItems: true
          items: { $ref: "#/components/schemas/RankCriterion" }
        selectionNotice: { $ref: "#/components/schemas/AdmissionText" }
        finalTie:
          type: string
          enum: [authority_order, witnessed_draw, submission_time]
          maxLength: 16
        assessment:
          type: string
          enum: [none, test, interview, both]
          maxLength: 9
    EvidenceRule:
      type: object
      additionalProperties: false
      required: [kind, required, description]
      properties:
        kind: { $ref: "#/components/schemas/AdmissionDocumentKind" }
        required: { type: boolean }
        description: { $ref: "#/components/schemas/AdmissionText" }
        alternateGroup: { $ref: "#/components/schemas/AdmissionCode" }
    RankCriterion:
      type: string
      enum:
        [
          older_age,
          nearer_home,
          academic_score,
          achievement_score,
          skill_score,
          interview_score,
          approved_priority,
        ]
      maxLength: 20
    CreateIntake:
      type: object
      additionalProperties: false
      required: [schoolYearId, semesterId, gradeLevelId]
      properties:
        schoolYearId: { $ref: "#/components/schemas/AdmissionID" }
        semesterId: { $ref: "#/components/schemas/AdmissionID" }
        gradeLevelId: { $ref: "#/components/schemas/AdmissionID" }
    IntakePolicy:
      type: object
      additionalProperties: false
      required:
        [
          capacity,
          authorityReference,
          authorityVersion,
          eligibilityReference,
          retentionPlanId,
          noticeVersion,
          waves,
        ]
      properties:
        capacity: { type: integer, format: int32, minimum: 1, maximum: 10000 }
        authorityReference: { $ref: "#/components/schemas/AdmissionReference" }
        authorityVersion: { $ref: "#/components/schemas/AdmissionReference" }
        eligibilityReference: { $ref: "#/components/schemas/AdmissionReference" }
        retentionPlanId: { $ref: "#/components/schemas/AdmissionID" }
        noticeVersion: { $ref: "#/components/schemas/AdmissionReference" }
        waves:
          type: array
          minItems: 1
          maxItems: 12
          items: { $ref: "#/components/schemas/AdmissionWave" }
        feePlanIds:
          type: array
          maxItems: 2
          uniqueItems: true
          items: { $ref: "#/components/schemas/AdmissionID" }
        officialResultsUrl: { type: string, format: uri, maxLength: 2048 }
    AdmissionIntake:
      type: object
      additionalProperties: false
      required: [id, version, state, regime, target]
      properties:
        id: { $ref: "#/components/schemas/AdmissionID" }
        version: { $ref: "#/components/schemas/AdmissionVersion" }
        state: { type: string, enum: [draft, published, suspended, closed], maxLength: 9 }
        regime: { $ref: "#/components/schemas/AdmissionRegime" }
        target: { $ref: "#/components/schemas/CreateIntake" }
        policy: { $ref: "#/components/schemas/IntakePolicy" }
    StartChallenge:
      type: object
      additionalProperties: false
      required: [email, turnstileToken]
      properties:
        email: { type: string, format: email, maxLength: 254 }
        turnstileToken: { type: string, minLength: 1, maxLength: 2048 }
    AdmissionChallenge:
      type: object
      additionalProperties: false
      required: [id, expiresAt]
      properties:
        id: { $ref: "#/components/schemas/AdmissionID" }
        expiresAt: { $ref: "#/components/schemas/AdmissionInstant" }
    VerifyChallenge:
      type: object
      additionalProperties: false
      required: [challengeId, code]
      properties:
        challengeId: { $ref: "#/components/schemas/AdmissionID" }
        code: { type: string, maxLength: 6, pattern: "^[0-9]{6}$" }
    AdmissionSession:
      type: object
      additionalProperties: false
      required: [expiresAt, csrfToken]
      properties:
        expiresAt: { $ref: "#/components/schemas/AdmissionInstant" }
        csrfToken: { type: string, minLength: 43, maxLength: 128, pattern: "^[A-Za-z0-9_-]+$" }
    CreateApplicant:
      type: object
      additionalProperties: false
      required: [intakeId, policyVersion, waveCode, routeCode, noticeVersion, consentGranted]
      properties:
        intakeId: { $ref: "#/components/schemas/AdmissionID" }
        policyVersion: { $ref: "#/components/schemas/AdmissionVersion" }
        waveCode: { $ref: "#/components/schemas/AdmissionCode" }
        routeCode: { $ref: "#/components/schemas/AdmissionCode" }
        noticeVersion: { $ref: "#/components/schemas/AdmissionReference" }
        consentGranted: { type: boolean, const: true }
    ApplicantForm:
      type: object
      additionalProperties: false
      minProperties: 1
      properties:
        pupilName: { $ref: "#/components/schemas/AdmissionName" }
        gender: { type: string, enum: [male, female], maxLength: 6 }
        birthOn: { $ref: "#/components/schemas/AdmissionDay" }
        guardianName: { $ref: "#/components/schemas/AdmissionName" }
        relationship:
          { type: string, enum: [father, mother, legal_guardian, self_adult], maxLength: 14 }
        nisn: { $ref: "#/components/schemas/AdmissionNisn" }
        nik: { $ref: "#/components/schemas/AdmissionNik" }
        nkk: { $ref: "#/components/schemas/AdmissionNkk" }
        priorUnitNpsn: { type: string, pattern: "^[A-Z0-9]{8}$", maxLength: 8 }
        priorUnitNsm: { type: string, pattern: "^[0-9]{12}$", maxLength: 12 }
        contactPhone: { type: string, pattern: '^\+62[0-9]{8,13}$', maxLength: 16 }
    AdmissionUploadRequest:
      type: object
      additionalProperties: false
      required: [kind, mediaType, sizeBytes]
      properties:
        kind: { $ref: "#/components/schemas/AdmissionDocumentKind" }
        mediaType: { type: string, enum: [application/pdf, image/jpeg, image/png], maxLength: 15 }
        sizeBytes: { type: integer, format: int32, minimum: 1, maximum: 5242880 }
    AdmissionUploadGrant:
      type: object
      additionalProperties: false
      required: [id, putUrl, expiresAt, mediaType]
      properties:
        id: { $ref: "#/components/schemas/AdmissionID" }
        putUrl: { type: string, format: uri, maxLength: 4096 }
        expiresAt: { $ref: "#/components/schemas/AdmissionInstant" }
        mediaType: { type: string, maxLength: 15 }
    SubmitApplicant:
      type: object
      additionalProperties: false
      required: [noticeVersion, evidenceIds, attestAuthority]
      properties:
        noticeVersion: { $ref: "#/components/schemas/AdmissionReference" }
        evidenceIds:
          type: array
          maxItems: 12
          uniqueItems: true
          items: { $ref: "#/components/schemas/AdmissionID" }
        attestAuthority: { type: boolean, const: true }
    ApplicantResponse:
      type: object
      additionalProperties: false
      required: [action]
      properties:
        action: { type: string, enum: [accept, decline, withdraw, withdraw_consent], maxLength: 16 }
        offerId: { $ref: "#/components/schemas/AdmissionID" }
    ApplicantView:
      type: object
      additionalProperties: false
      required: [id, intakeId, waveCode, routeCode, version, state, createdAt]
      properties:
        id: { $ref: "#/components/schemas/AdmissionID" }
        intakeId: { $ref: "#/components/schemas/AdmissionID" }
        waveCode: { $ref: "#/components/schemas/AdmissionCode" }
        routeCode: { $ref: "#/components/schemas/AdmissionCode" }
        version: { $ref: "#/components/schemas/AdmissionVersion" }
        state: { $ref: "#/components/schemas/ApplicantState" }
        createdAt: { $ref: "#/components/schemas/AdmissionInstant" }
        correctionCodes:
          type: array
          maxItems: 12
          items: { $ref: "#/components/schemas/AdmissionCode" }
        pupilName: { $ref: "#/components/schemas/AdmissionName" }
        gender: { type: string, enum: [male, female], maxLength: 6 }
        birthOn: { $ref: "#/components/schemas/AdmissionDay" }
        guardianName: { $ref: "#/components/schemas/AdmissionName" }
        relationship:
          { type: string, enum: [father, mother, legal_guardian, self_adult], maxLength: 14 }
        hasNisn: { type: boolean }
        slots:
          type: array
          maxItems: 2
          items: { $ref: "#/components/schemas/WriteAdmissionSlot" }
        documents:
          type: array
          maxItems: 12
          items: { $ref: "#/components/schemas/AdmissionEvidence" }
        offer: { $ref: "#/components/schemas/AdmissionOffer" }
    AdmissionOffer:
      type: object
      additionalProperties: false
      required: [id, expiresAt, state]
      properties:
        id: { $ref: "#/components/schemas/AdmissionID" }
        expiresAt: { $ref: "#/components/schemas/AdmissionInstant" }
        state: { type: string, enum: [offered, accepted, released, converted], maxLength: 9 }
    AdmissionStaffView:
      type: object
      additionalProperties: false
      required: [application, evidence, authorityVerified, nisnStatus, reviewRequired, feeState]
      properties:
        application: { $ref: "#/components/schemas/ApplicantView" }
        evidence:
          type: array
          maxItems: 12
          items: { $ref: "#/components/schemas/AdmissionEvidence" }
        authorityVerified: { type: boolean }
        nisnStatus: { $ref: "#/components/schemas/NisnStatus" }
        reviewRequired: { type: boolean }
        feeState: { type: string, enum: [none, pending, issued, blocked], maxLength: 8 }
        studentId: { $ref: "#/components/schemas/AdmissionID" }
        conversionId: { $ref: "#/components/schemas/AdmissionID" }
        feeInvoiceIds:
          type: array
          maxItems: 2
          items: { $ref: "#/components/schemas/AdmissionID" }
    AdmissionEvidence:
      type: object
      additionalProperties: false
      required: [id, kind, state]
      properties:
        id: { $ref: "#/components/schemas/AdmissionID" }
        kind: { $ref: "#/components/schemas/AdmissionDocumentKind" }
        state: { type: string, enum: [pending, clean, verified, refused, purged], maxLength: 8 }
    AdmissionEvidenceLink:
      type: object
      additionalProperties: false
      required: [url, expiresAt]
      properties:
        url: { type: string, format: uri, maxLength: 4096 }
        expiresAt: { $ref: "#/components/schemas/AdmissionInstant" }
    NisnStatus: { type: string, enum: [absent, pending, verified, conflict], maxLength: 8 }
    NisnDecision:
      type: object
      additionalProperties: false
      required: [status]
      properties:
        status: { $ref: "#/components/schemas/NisnStatus" }
        nisn: { $ref: "#/components/schemas/AdmissionNisn" }
        source: { type: string, enum: [nisn_reference, verval_pd], maxLength: 14 }
        checkedOn: { $ref: "#/components/schemas/AdmissionDay" }
        reference: { $ref: "#/components/schemas/AdmissionReference" }
    VerifiedMetric:
      type: object
      additionalProperties: false
      required: [criterion, value, reference]
      properties:
        criterion: { $ref: "#/components/schemas/RankCriterion" }
        value: { type: integer, format: int32, minimum: 0, maximum: 100000000 }
        reference: { $ref: "#/components/schemas/AdmissionReference" }
    ApplicationReview:
      type: object
      additionalProperties: false
      required: [action]
      properties:
        action:
          type: string
          enum:
            [verify, request_correction, mark_ineligible, schedule, record_assessment, adjudicate]
          maxLength: 20
        authorityReference: { $ref: "#/components/schemas/AdmissionReference" }
        evidenceIds:
          type: array
          maxItems: 12
          uniqueItems: true
          items: { $ref: "#/components/schemas/AdmissionID" }
        metrics:
          type: array
          maxItems: 10
          items: { $ref: "#/components/schemas/VerifiedMetric" }
        nisnDecision: { $ref: "#/components/schemas/NisnDecision" }
        reasonCode: { $ref: "#/components/schemas/AdmissionCode" }
        correctionUntil: { $ref: "#/components/schemas/AdmissionInstant" }
        slotId: { $ref: "#/components/schemas/AdmissionID" }
        assessmentOutcome: { type: string, enum: [attended, absent, rescheduled], maxLength: 11 }
        decisionReference: { $ref: "#/components/schemas/AdmissionReference" }
    WriteAdmissionSlot:
      type: object
      additionalProperties: false
      required: [waveCode, routeCode, kind, startsAt, endsAt, place, capacity]
      properties:
        waveCode: { $ref: "#/components/schemas/AdmissionCode" }
        routeCode: { $ref: "#/components/schemas/AdmissionCode" }
        kind: { type: string, enum: [test, interview], maxLength: 9 }
        startsAt: { $ref: "#/components/schemas/AdmissionInstant" }
        endsAt: { $ref: "#/components/schemas/AdmissionInstant" }
        place: { $ref: "#/components/schemas/AdmissionText" }
        capacity: { type: integer, format: int32, minimum: 1, maximum: 200 }
    AdmissionSlot:
      type: object
      additionalProperties: false
      required: [id, slot, booked]
      properties:
        id: { $ref: "#/components/schemas/AdmissionID" }
        slot: { $ref: "#/components/schemas/WriteAdmissionSlot" }
        booked: { $ref: "#/components/schemas/AdmissionCount" }
    WaveSelection:
      type: object
      additionalProperties: false
      required: [waveCode]
      properties:
        waveCode: { $ref: "#/components/schemas/AdmissionCode" }
    AdmissionRanking:
      type: object
      additionalProperties: false
      required: [id, state, version, waveCode, progress]
      properties:
        id: { $ref: "#/components/schemas/AdmissionID" }
        state:
          {
            type: string,
            enum: [queued, running, review, blocked, failed, published],
            maxLength: 9,
          }
        version: { $ref: "#/components/schemas/AdmissionVersion" }
        waveCode: { $ref: "#/components/schemas/AdmissionCode" }
        progress: { type: integer, format: int32, minimum: 0, maximum: 100 }
        digest: { $ref: "#/components/schemas/AdmissionDigest" }
        eligibleCount: { $ref: "#/components/schemas/AdmissionCount" }
        proposedOffers: { $ref: "#/components/schemas/AdmissionCount" }
        cutoffTieCount: { $ref: "#/components/schemas/AdmissionCount" }
        failureCode: { $ref: "#/components/schemas/AdmissionCode" }
    AdmissionRankingRow:
      type: object
      additionalProperties: false
      required: [id, applicationId, routeCode, outcome]
      properties:
        id: { $ref: "#/components/schemas/AdmissionID" }
        applicationId: { $ref: "#/components/schemas/AdmissionID" }
        routeCode: { $ref: "#/components/schemas/AdmissionCode" }
        outcome: { type: string, enum: [offer, reserve, reject, blocked], maxLength: 7 }
        position: { type: integer, format: int32, minimum: 1 }
        values:
          type: array
          maxItems: 10
          items: { type: integer, format: int32, minimum: 0, maximum: 100000000 }
    PublishRanking:
      type: object
      additionalProperties: false
      required: [digest, approvalReference]
      properties:
        digest: { $ref: "#/components/schemas/AdmissionDigest" }
        approvalReference: { $ref: "#/components/schemas/AdmissionReference" }
    ReserveSelection:
      type: object
      additionalProperties: false
      required: [waveCode, routeCode]
      properties:
        waveCode: { $ref: "#/components/schemas/AdmissionCode" }
        routeCode: { $ref: "#/components/schemas/AdmissionCode" }
    ConvertAdmission:
      type: object
      additionalProperties: false
      required: [classGroupId, startsOn, evidenceReference]
      properties:
        classGroupId: { $ref: "#/components/schemas/AdmissionID" }
        startsOn: { $ref: "#/components/schemas/AdmissionDay" }
        evidenceReference: { $ref: "#/components/schemas/AdmissionReference" }
    AdmissionConversion:
      type: object
      additionalProperties: false
      required: [id, applicationId, studentId, enrolmentId, feeState]
      properties:
        id: { $ref: "#/components/schemas/AdmissionID" }
        applicationId: { $ref: "#/components/schemas/AdmissionID" }
        studentId: { $ref: "#/components/schemas/AdmissionID" }
        enrolmentId: { $ref: "#/components/schemas/AdmissionID" }
        feeState: { type: string, enum: [none, pending, issued, blocked], maxLength: 8 }
    ApplicantPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          type: array
          maxItems: 200
          items: { $ref: "#/components/schemas/ApplicantView" }
        nextCursor: { type: string, maxLength: 512 }
    IntakePage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          type: array
          maxItems: 200
          items: { $ref: "#/components/schemas/AdmissionIntake" }
        nextCursor: { type: string, maxLength: 512 }
    AdmissionStaffPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          type: array
          maxItems: 200
          items: { $ref: "#/components/schemas/AdmissionStaffView" }
        nextCursor: { type: string, maxLength: 512 }
    SlotPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          type: array
          maxItems: 200
          items: { $ref: "#/components/schemas/AdmissionSlot" }
        nextCursor: { type: string, maxLength: 512 }
    RankingRowPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          type: array
          maxItems: 200
          items: { $ref: "#/components/schemas/AdmissionRankingRow" }
        nextCursor: { type: string, maxLength: 512 }
```

The policy freezes school year and grade after intake creation. A wave requires
`opensAt < closesAt <= correctionsCloseAt <= publishesAt < initialOfferUntil <= finalOfferUntil <= conversionUntil`. The published policy defines its
assistance, access, grade label, evidence alternatives, allowed ages and exceptions, selection checklist,
decision window and result route. The staff policy contains source references. The public projection shows
only instructions meant for that portal. Use only the authority-approved HTTPS results origin; do not redirect
by a caller-supplied URL. A fee notice describes the verified plan and exemptions in plain Indonesian, without
allowing a guardian to pay from the intake form.

An `ApplicantForm` PATCH merges supplied fields; null clears optional fields before submission. Full civil
numbers are allowed only when the selected policy explicitly requires them. Require pupil name, recorded gender and birth date plus authority information at submission. Optional canonical
person fields not required by the intake can be completed separately by authorised school staff. The system derives the contact email from session proof. An adult
applying on their own behalf follows the recorded adult basis and attends the same contact and evidence checks.
Guardian consent is required for a child. A review `verify` requires resolved eligibility facts, active consent
and an authority reference; mark separately whether individual submitted files were verified. `request_correction`
needs an approved reason and cutoff, `mark_ineligible` a reason and evidence reference, `schedule` a slot,
`record_assessment` a matching booking and result, and `adjudicate` an approved tie decision reference and official
order metric. Reject fields that cannot apply to that action. A verified NISN requires all provenance fields
and a matched pupil. Pending or absent identifiers carry no claim of verification. Conflicts block conversion
until resolved by the authorised reviewer. Proof for `accept` or `withdraw_consent` must be no more than
10 minutes old, and `accept` and `decline` require the current offer ID.

### Errors

| Code                             | Status | Title (shown to users)                 | When                                                                              |
| -------------------------------- | ------ | -------------------------------------- | --------------------------------------------------------------------------------- |
| `admission-challenge-invalid`    | 422    | Pemeriksaan pendaftaran perlu diulang  | Token is invalid, expired, reused, or misbound to origin/action.                  |
| `admission-proof-invalid`        | 403    | Verifikasi ulang diperlukan            | Contact proof is invalid, spent, stale or outside the portal session.             |
| `admission-provider-unavailable` | 503    | Layanan pendaftaran belum tersedia     | Required challenge, dispatch, scan or storage service is temporarily unavailable. |
| `admission-window-closed`        | 409    | Pendaftaran sudah ditutup              | No applicable submission, review or publication window.                           |
| `admission-policy-changed`       | 409    | Aturan pendaftaran sudah berubah       | Published policy or required notice version differs.                              |
| `admission-policy-invalid`       | 422    | Periksa aturan pendaftaran             | Regime, target, assessment, capacity, dates or eligibility rule fail validation.  |
| `admission-state-conflict`       | 409    | Status pendaftaran sudah berubah       | Action is unavailable in the saved state.                                         |
| `admission-consent-required`     | 422    | Persetujuan wali diperlukan            | Active purpose-specific consent or attestation is missing.                        |
| `admission-evidence-invalid`     | 422    | Periksa dokumen pendaftaran            | Attachment fails scope, policy, type, size or verification.                       |
| `admission-evidence-pending`     | 409    | Dokumen masih diperiksa                | Object verification or malware review has not cleared.                            |
| `admission-slot-full`            | 409    | Jadwal seleksi sudah penuh             | Slot has no remaining capacity or clashes with another active booking.            |
| `admission-ranking-stale`        | 409    | Periksa ulang urutan seleksi           | Candidate, authority, result or seat snapshot changed.                            |
| `admission-ranking-blocked`      | 409    | Urutan seleksi belum bisa diumumkan    | Missing facts, unresolved cutoff tie or invalid published authority.              |
| `admission-seat-unavailable`     | 409    | Belum ada kursi yang tersedia          | Capacity or reserve eligibility prevents another offer.                           |
| `admission-offer-expired`        | 409    | Masa daftar ulang sudah berakhir       | Accepted-intent action arrived at or after the offer cutoff.                      |
| `admission-identity-unresolved`  | 409    | Identitas calon murid perlu diperiksa  | Duplicate, authority or issuer mismatch needs authorised review.                  |
| `admission-placement-invalid`    | 422    | Kelas tujuan belum sesuai              | Scoped year, semester, class or school day cannot accept enrolment.               |
| `admission-fee-not-authorised`   | 422    | Biaya pendaftaran belum memiliki dasar | The fee plan, unit, source or legal authority will not permit the charge.         |
| `same-person-refused`            | 422    | Persetujuan harus oleh orang lain      | Publisher and maker cannot be the same account.                                   |
| `audit-unavailable`              | 503    | Catatan akses belum tersedia           | Protected read audit did not commit.                                              |

Use existing shared permission, cursor, rate limit, module, quota, validation and version problems. OTP
failures never confirm whether a guardian, inbox or application exists. All errors and audits exclude raw
forms, consent proofs, credentials, object storage keys, documents and scoring values.

### Events

Publish through `admission/events.go` with same-transaction outbox and unit scope. Credentials, civil
identifiers, scores, amounts and public URLs are absent from events.

| Event                             | Published when                                                      | Payload                  | Consumers                                |
| --------------------------------- | ------------------------------------------------------------------- | ------------------------ | ---------------------------------------- |
| `admission.application_submitted` | A valid evidence revision is submitted (FR-003, FR-004).            | `ApplicationSubmittedV1` | None in v0.4.0.                          |
| `admission.ranking_published`     | Offers and results are committed at the approved time (FR-007).     | `RankingPublishedV1`     | Admissions notice worker.                |
| `admission.application_converted` | People, roster and conversion references commit (FR-009).           | `ApplicationConvertedV1` | Admissions finance handoff worker.       |
| `admission.application_withdrawn` | Withdrawal or verified consent withdrawal commits (FR-008, FR-011). | `ApplicationWithdrawnV1` | Admissions retention and notice workers. |

```yaml
components:
  schemas:
    ApplicationSubmittedV1:
      type: object
      additionalProperties: false
      required: [unit_id, intake_id, application_id, revision]
      properties:
        unit_id: { type: string, format: uuid, maxLength: 36 }
        intake_id: { type: string, format: uuid, maxLength: 36 }
        application_id: { type: string, format: uuid, maxLength: 36 }
        revision: { type: integer, format: int32, minimum: 1 }
    RankingPublishedV1:
      type: object
      additionalProperties: false
      required: [unit_id, intake_id, ranking_id]
      properties:
        unit_id: { type: string, format: uuid, maxLength: 36 }
        intake_id: { type: string, format: uuid, maxLength: 36 }
        ranking_id: { type: string, format: uuid, maxLength: 36 }
    ApplicationConvertedV1:
      type: object
      additionalProperties: false
      required: [unit_id, intake_id, application_id, conversion_id, student_id]
      properties:
        unit_id: { type: string, format: uuid, maxLength: 36 }
        intake_id: { type: string, format: uuid, maxLength: 36 }
        application_id: { type: string, format: uuid, maxLength: 36 }
        conversion_id: { type: string, format: uuid, maxLength: 36 }
        student_id: { type: string, format: uuid, maxLength: 36 }
    ApplicationWithdrawnV1:
      type: object
      additionalProperties: false
      required: [unit_id, intake_id, application_id]
      properties:
        unit_id: { type: string, format: uuid, maxLength: 36 }
        intake_id: { type: string, format: uuid, maxLength: 36 }
        application_id: { type: string, format: uuid, maxLength: 36 }
```

| Consumed event                    | Owner and payload             | Reaction                                                                                                         |
| --------------------------------- | ----------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| `admission.ranking_published`     | 0024 `RankingPublishedV1`     | Queue each neutral result notice once, using current case and contact authority.                                 |
| `admission.application_converted` | 0024 `ApplicationConvertedV1` | Schedule a fee handoff under the stable conversion ID if the scoped policy has approved charge plans.            |
| `admission.application_withdrawn` | 0024 `ApplicationWithdrawnV1` | Re-evaluate retention and remove stale notice/session/upload grants.                                             |
| `entitlement.module_lapsed`       | 0006 `ModuleLapsedV1`         | Recheck current `admission`/Core state and portal write availability. Late events cannot disable a renewed unit. |

Each handler uses `event.Once` for durable capture. Payment or fee events do not drive selection or offers.
Use 0007's regular student, guardian and placement events emitted by their owner contracts; do not republish
them from admissions.

### Module contracts

#### Module contracts exposed

The owning module registers its `export.Source` with the shared export registry. Other modules consume
stable conversion and intake references through the declared versioned events.

#### Release v0.4.0, for 0027

**Admissions task source.** Register the 0027 `TaskSource` implementation using the `kernel/discovery` types.

```go
PendingTasks(ctx context.Context, after *TaskKey, limit int32) ([]PendingTask, error)
ObserveTask(ctx context.Context, tx pgx.Tx, key TaskKey, lock bool) (*PendingTask, error)
CanActOnTask(ctx context.Context, tx pgx.Tx, key TaskKey, staffID value.ID) (bool, error)
TaskActors(ctx context.Context, tx pgx.Tx, key TaskKey, after value.ID, limit int32) ([]value.ID, error)
```

Expose `admission_review` for the current submitted revision awaiting review and `admission_conversion` for a
current accepted offer awaiting conversion. Use the submitted evidence revision and accepted offer identity
as the respective generations. Use approved staff review and conversion cutoffs when supplied. Check the
current owner relation, conflicts and maker-checker constraints with `admission.application.review` or
`admission.application.convert`. Lock the owner transition when requested and recheck eligibility on the
same transaction for assignment. Discover accepted offers from owner state. Task metadata carries only the
scoped references and dates allowed by 0027.

#### Module contracts consumed

| Owner              | Existing signature or interface                                                                                                                                                                                                                                      | Use                                                                                                                                                                                                                                   |
| ------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 0003 auth          | `Subject(ctx context.Context) (AccountID, bool)`                                                                                                                                                                                                                     | Resolve the signed-in staff maker and approver. Applicant session is separate.                                                                                                                                                        |
| 0004 org           | `Unit(ctx context.Context, id UnitID) (UnitInfo, error)`                                                                                                                                                                                                             | Resolve education level, original institution keys and scope.                                                                                                                                                                         |
| 0004 document      | `PresignUpload(ctx context.Context, target *org.UnitID, purpose, contentType string, sizeBytes int64) (Upload, error)`, `ClaimUpload(ctx context.Context, tx pgx.Tx, target *org.UnitID, upload value.ID, purpose string) (StoredFile, error)`                       | Reuse document upload and claiming only under the new restricted admission subject/purpose.                                                                                                                                           |
| 0005 access        | `Can(ctx context.Context, permission string, target Target) error`                                                                                                                                                                                                   | Staff permissions and current exam/reviewer assignment.                                                                                                                                                                               |
| 0006 entitlement   | `Check(ctx context.Context, module string, write bool) error`                                                                                                                                                                                                        | Gate staff actions and published portal scope.                                                                                                                                                                                        |
| 0007 people        | `ImportStudents(ctx context.Context, tx pgx.Tx, rows []StudentRow) ([]RowOutcome, error)`, `ImportGuardians(ctx context.Context, tx pgx.Tx, rows []GuardianRow) ([]RowOutcome, error)`, `StudentsByIDs(ctx context.Context, ids []StudentID) ([]StudentInfo, error)` | Convert the verified single application via supported owner rows, and project authorised converted pupils for export in batches up to 500.                                                                                            |
| 0007 roster        | `ImportPlacements(ctx context.Context, tx pgx.Tx, rows []PlacementRow) ([]people.RowOutcome, error)`                                                                                                                                                                 | Write the canonical effective placement into the scoped semester using the caller transaction.                                                                                                                                        |
| 0008 kernel/export | `Name() string`, `Title() string`, `Permission() string`, `Filters() []string`, `Columns() []Column`, `Rows(ctx context.Context, filters map[string]string, yield func(row []any) error) error`                                                                      | Reuse the exact source interface and CSV/XLSX job, scope, signing and expiry behaviour.                                                                                                                                               |
| 0009 audit         | `Record(ctx context.Context, tx pgx.Tx, e Entry) error`, `RecordRead(ctx context.Context, r Read) error`                                                                                                                                                             | Write and protected read audit before returning a result or file link.                                                                                                                                                                |
| 0015 notify        | `Enqueue(ctx context.Context, tx pgx.Tx, m Message) error`                                                                                                                                                                                                           | Queue neutral notices and contact proof after authorisation, with the restricted new templates below.                                                                                                                                 |
| 0019 finance       | `PayableFeeInvoice(ctx context.Context, invoiceID value.ID) (FeePayable, error)`                                                                                                                                                                                     | For an entitled finance user, staff detail may resolve issued references through this exact read. Omit unavailable or unauthorised references; never reuse invoice balances in admissions. No invoice data enters guardian responses. |

Proposals below describe additions owned by the referenced specs. Existing signatures remain as declared.

- **0003 auth and request routing (declared in spec 0003).** Extend registration of `Public` for named
  admission operations with a verified session capability as applicable and no authenticated user requirement.
  `WithAdmissionSubject(ctx context.Context, subject AdmissionSubject) (context.Context, error)` resolves a
  verified session actor to a purpose-limited portal, unit and contact-handle scope without minting a Cendekia
  user or enabling ordinary tenant routes. Admission owns OTP and grant validation and passes only an opaque
  verified handle. Record an appropriate pseudonymous guardian actor in the existing audit chain.
- **0004 org/document (declared in spec 0004).**
  `AdmissionAuthority(ctx context.Context, tx pgx.Tx, unit UnitID, schoolYear value.ID) (AdmissionAuthority, error)`
  returns verified education stream/ownership, registry keys, cooperation and authority versions, local
  eligibility/capacity/ranking terms, approved results origin and documented applicability exceptions.
  `AdmissionEvidence(ctx context.Context, tx pgx.Tx, grant AdmissionEvidenceGrant) (AdmissionEvidence, error)`
  verifies an immutable object version, current application/grant/purpose and scan state before proof is
  consumed. The grant carries unit, application, upload ID and request permission. Register
  `admission.evidence` with the 5 MiB policy and special scoped presign/claim, private quarantine, per-grant
  short-lived audited access and deletion evidence. Add
  `OpenAdmissionEvidence(ctx context.Context, grant AdmissionEvidenceGrant) (EvidenceAccess, error)`
  implementing up to five-minute download. It shares stored file ownership with 0004 and refuses personal
  keys from the caller. The regular 15-minute `DownloadURL` stays unchanged.
- **0005 access (declared in spec 0005).** Seed staff admission grants and the purpose-bound public
  policy grants listed above, including the export permission. Require the verified portal/contact/applicant
  relation for all own-application operations. Add
  `AdmissionWorkerAccess(ctx context.Context, tx pgx.Tx, unit value.ID, action string, grant value.ID) error`
  for verified admission jobs only. Recheck controller and current permission before publication or conversion.
- **0006 entitlement (declared in spec 0006).**
  `CheckAdmissionWrite(ctx context.Context, tx pgx.Tx, on value.Date) error` rechecks Core and Admission write
  authority under the scoped entitlement owner lock through the selection or conversion commit.
- **0007 people (declared in spec 0007).**
  `AdmissionIdentity(ctx context.Context, tx pgx.Tx, in AdmissionIdentityInput) (AdmissionIdentity, error)`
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
- **0007 roster (declared in spec 0007).**
  `ValidateAdmissionPlacement(ctx context.Context, tx pgx.Tx, in AdmissionPlacement) error`
  checks scoped year, semester, grade, effective date, class capacity and an approved placement before the
  unchanged import writes run. It serialises class capacity and conflicting placement decisions. A planned
  semester is only eligible if owner policy already permits scoped initial placement; otherwise leave the seat
  accepted and await opening of that semester.
- **0009 audit/privacy (declared in spec 0009).**
  `AdmissionDecision(ctx context.Context, tx pgx.Tx, in AdmissionPrivacyInput) (AdmissionPrivacyDecision, error)`
  validates notice version, purpose, authority, consent, processing basis and holds. It records the
  decision/withdrawal with a pseudonymous case reference before the child exists in people, and checks
  continuity at conversion without copying secrets or national numbers to audit.
  `AdmissionNotice(ctx context.Context, unit value.ID, version string) (AdmissionNotice, error)` reads
  the approved, privacy-reviewed public notice document for that version.
  `AdmissionDisposition(ctx context.Context, unit value.ID, operation value.ID) (DispositionEvidence, error)`
  returns verified scoped copies, held classes and proof under the approved retention plan. Admission invokes
  owner storage deletion or expiry once per stable operation and reports pending until proven.
- **0015 notify (declared in spec 0015).** Register `admission_contact_code` and `admission_status` with
  a purpose-bound verified or verifying contact-handle recipient, scoped to the portal and stored case. For
  proof allow only `unitName` and ephemeral secret `code`; for status allow only `unitName` and the fixed
  portal entry link. No contact data in event payloads. Recipient resolution fails closed on changes,
  withdrawal or wrong portal. Use the existing message and enqueue lifecycle, with the restricted contact-handle reference as a new
  recipient field. Encrypt one-time message secrets and erase them after dispatch.
- **0019 finance (declared in spec 0019).**
  `ValidateAdmissionCharges(ctx context.Context, tx pgx.Tx, in AdmissionChargePlan) (AdmissionChargePolicy, error)`
  validates independently versioned legal authority, scope, published fee plans, fee codes and disclosed relief.
  `IssueAdmissionCharges(ctx context.Context, tx pgx.Tx, in AdmissionChargeIssue) ([]AdmissionInvoice, error)`
  takes stable conversion, person, year, policy and plan IDs. It issues only canonical 0019 `admission` kind
  invoices, with separate charge codes for registration and _uang pangkal_ and `once` occurrence per code.
  It revalidates BR-006 and returns invoice references. Finance uses its existing receivable posting path
  for positive net invoices. The handoff creates no payment or collection instruction.
  A second issue for the same conversion with changed identifiers is a conflict, not a second receivable.

#### Exit-export dataset (for 0021)

Register the `export.Source` dataset `admission.records` through the 0008 export registry: intakes, applications, rankings, offers, decisions and evidence documents still within retention. It is included in the
full export (rule "Pay for what you use") and excludes contact codes and other one-time secrets.

## Data

Tenant tables in `admission` use `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`, `ENABLE` and `FORCE
ROW LEVEL SECURITY`, the 0004 scoped unit policy and grants to `cendekia_app` limited to the defined actions.
Parent FKs include unit and stay in the same schema. External IDs have no SQL FK. A verified guardian sub-scope
also binds portal/contact handles and appends only authorised case changes; a public request cannot take the
ordinary tenant role. A narrow portal directory lookup by exact public UUID returns the verified unit scope and
public document projection only. Expose no directory listing or write grant to the app's public role. Store
all instants as `timestamptz`; school days as `date`. Columns are non-null unless marked nullable.

| Table                | Columns and keys                                                                                                                                                                                                                                                                                                                              | Checks and indexes                                                                                                                                                                                                                                                                                                                               |
| -------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `portal`             | `unit_id, id uuid` PK; `state, brand_label, assistance, theme text`; `version integer DEFAULT 1`; `brand_object_ref uuid` nullable; `published_at timestamptz` nullable                                                                                                                                                                       | Unique public ID and one published portal per unit. Configured origin and branding store public material only. Directory lookup projects publication state, unit and approved fields.                                                                                                                                                            |
| `intake`             | `unit_id, id uuid` PK; `portal_id, school_year_id, semester_id, grade_level_id, maker_account_id uuid`; `regime, state text`; `capacity integer` nullable in draft; `version integer DEFAULT 1`; `published_policy_id uuid` nullable; `created_at, updated_at timestamptz`                                                                    | Portal FK, unique `(unit_id, school_year_id, grade_level_id)`. Capacity 1–10000 when set, positive version, require policy and capacity for published/suspended. Index `(unit_id, school_year_id, id)`.                                                                                                                                          |
| `intake_policy`      | `unit_id, intake_id, id uuid` PK; `revision integer`; `authority_ref, authority_version, eligibility_ref, notice_version text`; `retention_plan_id uuid`; `reviewed_by uuid` nullable; `fee_refs jsonb`; `document jsonb`; `created_at timestamptz`                                                                                           | Intake FK, unique `(unit_id, intake_id, revision)`, version >0, typed versioned payload from policy and approved authority, no child data. Append-only revision while intake points to the effective one.                                                                                                                                        |
| `wave` / `route`     | Wave PK `(unit_id, intake_id, policy_id, code)`; `opens_at, closes_at, corrections_close_at, publishes_at, initial_offer_until, final_offer_until, conversion_until timestamptz`; `capacity, reserve_offer_hours integer`. Route PK adds `route_code text`; `route_capacity integer`; `criteria, evidence jsonb`; `tie_rule, assessment text` | Policy and wave FKs, dates ordered as schema, no overlapping sibling submission waves per grade, capacities validated against policy. Reserve counters computed under wave and grade locks. Index `(unit_id, opens_at, closes_at)`.                                                                                                              |
| `contact_challenge`  | `unit_id, id uuid` PK; `portal_id uuid`; `email_digest, email_ciphertext, otp_digest, challenge_digest bytea`; `attempts smallint DEFAULT 0`; `expires_at timestamptz`; `used_at timestamptz` nullable                                                                                                                                        | Portal FK, digest lengths 32, 0–5 attempts, unique locally used provider token digest under portal context, expiry index. Code hash keyed with secret and challenge-specific context.                                                                                                                                                            |
| `applicant_session`  | `unit_id, id uuid` PK; `portal_id uuid`; `contact_digest, cookie_digest, csrf_digest bytea`; `verified_at, touched_at, expires_at timestamptz`; `revoked_at timestamptz` nullable                                                                                                                                                             | Portal FK, unique cookie digest, 32-byte digests. Idle/absolute expiry indexes, only scoped grant lookup and refresh actions.                                                                                                                                                                                                                    |
| `application`        | `unit_id, id uuid` PK; `intake_id, policy_id uuid`; `wave_code, route_code, state text`; `contact_digest bytea`; `child_fingerprint bytea` nullable; `version integer DEFAULT 1`; `submitted_at, correction_until, terminal_at timestamptz` nullable; `created_at, updated_at timestamptz`                                                    | Composite route FK, state/version from schema, index `(unit_id, intake_id, state, created_at DESC, id DESC)` and contact-scoped listing index. Partial unique scoped verified pupil fingerprint for a live case per intake. Suspected collisions go to restricted review before verification, never expose them to another guardian.             |
| `applicant_private`  | `unit_id, application_id uuid` PK and FK; `profile_ciphertext, contact_ciphertext bytea`; `nisn_ciphertext, nik_ciphertext, nkk_ciphertext, nik_digest bytea` nullable; `key_ref text`; `purge_on date` nullable                                                                                                                              | Envelope encryption with per-unit keys and purpose-bound access; civil values validated before encryption with keyed scope digests when necessary. Separate row-level relation for designated evidence processing. Purge index and idempotent deletion grant to retention only.                                                                  |
| `consent_decision`   | `unit_id, application_id, id uuid` PK; `purpose, notice_version, decision text`; `contact_handle bytea`; `authority_ref uuid` nullable; `recorded_at timestamptz`                                                                                                                                                                             | Application FK, grant/withdraw decision, stable per-application purpose and current epoch. Append-only minimally identifying evidence with class-based expiry. Index `(unit_id, application_id, purpose, recorded_at DESC, id DESC)`.                                                                                                            |
| `evidence`           | `unit_id, application_id, id uuid` PK; `upload_id, object_version_id uuid`; `kind, state text`; `sha256 bytea`; `media_type text`; `size_bytes integer`; `purge_on date`; `replaced_at, purged_at timestamptz` nullable                                                                                                                       | Application FK, unique claim per upload and one active evidence type per application. Restricted to saved, immutable object versions; for pending rows object version, hash and verified content may be null until claim. Declared media/size checked separately. 32-byte digest when set. Index `(purge_on, unit_id, id)` for unheld disposals. |
| `review_revision`    | `unit_id, application_id, id uuid` PK; `application_version integer`; `actor_account_id uuid`; `action, result text`; `private_facts_ciphertext bytea`; `authority_ref, nisn_source_ref text` nullable; `nisn_checked_on date` nullable; `created_at timestamptz`                                                                             | Application FK, positive revision, immutable evidence until approved cohort disposition. Index `(unit_id, application_id, application_version, id)`. Encrypted material includes qualifying metrics, sources, correction basis and NISN decision.                                                                                                |
| `assessment_slot`    | `unit_id, id uuid` PK; `intake_id, policy_id uuid`; `wave_code, route_code, kind, place text`; `starts_at, ends_at timestamptz`; `capacity integer`                                                                                                                                                                                           | Same-intake route FK, capacity 1–200, allowed kind, ends after starts. Index `(unit_id, intake_id, starts_at, id)`.                                                                                                                                                                                                                              |
| `assessment_booking` | `unit_id, id uuid` PK; `application_id, slot_id uuid`; `kind, state text`; `created_at timestamptz`; `superseded_at timestamptz` nullable                                                                                                                                                                                                     | App and slot FKs, one current booking per application/kind, state and kind from booking policy. Index `(unit_id, slot_id, state)`. Owner locks application and slots before booking and overlap checks.                                                                                                                                          |
| `ranking`            | `unit_id, id uuid` PK; `intake_id, policy_id, maker_account_id uuid`; `wave_code, state text`; `version, attempt, progress integer`; `digest bytea` nullable; `revision_snapshot jsonb`; `created_at, next_attempt_at timestamptz`; `published_at timestamptz, approval_ref text` nullable                                                    | Wave FK, checks for enum, attempts and progress, unique active ranking job per wave. Unique published ranking per wave, with no double publication after retry.                                                                                                                                                                                  |
| `ranking_row`        | `unit_id, ranking_id, id uuid` PK; `application_id uuid`; `route_code, outcome text`; `position integer` nullable; `sealed_comparison bytea` nullable                                                                                                                                                                                         | Ranking and app FKs; unique case and unique rank by route where assigned. Immutable preview and final references with rank/scores expired separately according to privacy policy. Listing index `(unit_id, ranking_id, route_code, position, id)`.                                                                                               |
| `offer`              | `unit_id, id uuid` PK; `application_id, ranking_id, intake_id uuid`; `wave_code, route_code, state text`; `offered_at, expires_at timestamptz`; `resolved_at timestamptz` nullable                                                                                                                                                            | FKs to application, ranking and intake; one active offer/acceptance/conversion per pupil's canonical application. Index `(unit_id, intake_id, wave_code, route_code, state)`; expiry index for offered seats.                                                                                                                                    |
| `conversion`         | `unit_id, id uuid` PK; `application_id, offer_id, student_id, guardian_authority_id, enrolment_id uuid`; `starts_on date`; `created_at timestamptz`; `fee_state text`; `fee_invoice_ids uuid[]`                                                                                                                                               | Unique `(unit_id, application_id)` and `(unit_id, offer_id)`; canonical roster/people IDs have no SQL FK. At most two invoices; units and approved plan IDs checked by 0019. Adult self cases may omit guardian-authority ID. Scoped worker updates invoice handoff only.                                                                        |
| `disposition`        | `unit_id, id uuid` PK; `application_id, retention_plan_id uuid`; `class, state text`; `eligible_on date`; `verified_at timestamptz, result_digest bytea` nullable                                                                                                                                                                             | Application FK; stable unique case, plan and class. Holds and verified results checked with owner. Index `(state, eligible_on, unit_id, id)`.                                                                                                                                                                                                    |

Ordinary mutable tables receive SELECT, INSERT and the specified UPDATEs only. Immutable policy, decision,
published rank history and consent evidence reject UPDATE and DELETE except an independently authorised
retention path for eligible whole records/cohorts. Distinguish public directory projection grants, rate-limit
tokens, job scopes and object operations from staff review grants. Reuse kernel tenant idempotency/outbox/inbox.
No migration synthesizes applicant records or legal consent.

## Behaviour

### Lifecycles

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> submitted: send application
    submitted --> needs_correction: further evidence required
    needs_correction --> submitted: revised submission
    submitted --> eligible: verified review
    submitted --> ineligible: eligibility decision
    eligible --> offered: publish
    eligible --> waitlisted: publish reserve order
    eligible --> not_selected: publish
    ineligible --> not_selected: publish
    waitlisted --> offered: authorised vacancy
    offered --> accepted: verified response
    offered --> expired: deadline
    accepted --> converted: commit enrolment
    draft --> withdrawn: withdraw
    submitted --> withdrawn: withdraw
    needs_correction --> withdrawn: withdraw
    needs_correction --> ineligible: evidence deadline
    draft --> expired: draft expires
    eligible --> withdrawn: withdraw
    ineligible --> withdrawn: withdraw before publication
    waitlisted --> not_selected: final offer date
    waitlisted --> withdrawn: withdraw
    offered --> withdrawn: decline or withdraw
    accepted --> withdrawn: withdraw before conversion
    converted --> [*]
```

```mermaid
stateDiagram-v2
    [*] --> queued
    queued --> running: claim ranking work
    running --> review: reproducible preview
    running --> blocked: unresolved inputs or tie
    running --> failed: attempts exhausted
    review --> published: fresh principal approval and seat commit
    review --> blocked: stale review
    blocked --> [*]: new preview needed
    failed --> [*]: new preview needed
    published --> [*]
```

```mermaid
sequenceDiagram
    actor G as Guardian
    participant A as Admissions portal
    participant V as Contact and challenge service
    participant D as Private document store
    actor O as Operator
    actor P as Principal
    participant R as People and roster
    participant F as Fees
    G->>A: Start contact verification
    A->>V: Verify Turnstile and dispatch code
    G->>A: Confirm code and save consent and draft
    A-->>G: Scoped session and upload grant
    G->>D: Upload permitted evidence
    G->>A: Submit checked evidence
    O->>A: Verify authority and evidence and preview ranking
    P->>A: Approve and publish current ranking
    G->>A: Retrieve and accept own offer
    O->>A: Convert accepted applicant
    A->>R: Check identity and capacity and enrol in one transaction
    A-->>O: Saved conversion references
    A->>F: Queue approved one-time charges after commit
```

### Publication, legal rules and capacity

Store the applicable cycle, jurisdiction, official regulation and local implementation version. Each
intake has one operative authority packet per grade and school year. If a grade needs simultaneous partner and
ordinary private paths under incompatible terms, do not open it in this release without an approved combined
packet whose constraints and fee prohibition the unit can enforce. Confirm
whether statutory guidance applies and who approves a deviation, not just the type of school. Principal
publication freezes the rule packet and consent text for that wave. An authorised suspension disables new
submissions and offers, preserves evidence and already published results, and identifies help contacts.
Resume unchanged terms only after verifying they remain valid. Material amendments affecting applicants
need a fresh approved intake policy, notice and case-by-case consent review before reopening; preserve all
existing reservations against the same annual grade cap and never reuse an approved ranking under a new rule.
Where the operator helps an offline guardian, use the assisted session route and record authority and consent
before entering or copying any document. A public authority's approved official registration and reporting
workflow may operate separately; retain the signed official reference and never claim government submission.

| Regime                   | Required behaviour                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| ------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Public SD/SMP/SMA SPMB   | Validate Arts. 6–7 and 30 route applicability. Domisili minima SD/SMP/SMA 70/40/30%, Afirmasi minima 15/20/30%, Prestasi minima 25/30% for SMP/SMA and no Prestasi for SD, Mutasi maximum 5%. Use approved integer seat allocation/rounding for the full grade; refuse a packet that does not follow applicable minima/maxima and written authority. Apply published origin, age and prior completion terms, as relevant to level, verified age as of 1 July and approved exceptions. SD class I refuses selection tests and ranks by age then distance for Domisili. SMP Domisili compares distance then age; SMA compares authorised academic score, distance, age. Afirmasi and Mutasi compare distance; Prestasi compares approved weighted achievement then distance. |
| Public SMK SPMB          | Apply Art. 48 and operative programme and local criteria rather than the four-route SD/SMP/SMA split. Use applicable prior five-semester rapor evidence, achievement and/or approved aptitude criteria, with the statutory vulnerable applicant priority of at least 15% and any approved nearest-home priority of at most 10%. Enforce type/priority partitions, give a documented eligibility decision and never assume distance alone establishes eligibility.                                                                                                                                                                                                                                                                                                          |
| Partner private intake   | Verify written allocation, authority and calendar under the local participation arrangement and bind each offered place to its approved stream. Implement partner approval rules on that intake; never infer that the school's separate private application inherits partner fees or quotas. Issue no admissions charge on the partnered path in v0.4.0.                                                                                                                                                                                                                                                                                                                                                                                                                   |
| Ordinary private sekolah | Permit published custom routes, capacity, qualifying evidence, structured ranking and authorised assessments within applicable law. No paid selection criterion or mandatory committee contribution.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| Kemenag PMB for madrasah | Apply the specific current PMB publication, levels, routes, deadlines, selection methods, assistance and fee policy issued for that institution. Use distinct madrasah data and registry identity. No generic SPMB quota presets. Public PMB has no admissions charge in this release.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |

A public Domisili checklist verifies the KK issued at least a year before registration where the rule applies,
consistent guardian data, and proof for a permitted change or alternative. A temporary civil-data update or a
lawful domicile exception is a reviewed evidence branch. Afirmasi accepts the applicable verified support or
disability evidence without collecting diagnoses for ranking. Mutasi distinguishes a qualifying parent's
assignment or teacher-child basis from ordinary transfer. Accept certificates or attestations required by the
authority, not only one file label. Store provenance and decision, not a permanent full copy of family proof.
[SPMB arts. 8–24, 37–53](https://bpmpbabel.kemendikdasmen.go.id/PPID/wp-content/uploads/2025/07/Permendikdasmen-Nomor-3-Tahun-2025-JDIH-2.pdf)

Each applicable capacity partition is part of the frozen rule packet. Ordinary waves allocate fixed seats
summing to at most the grade cap. An explicitly authorised carry or redistribution may use a released or
unused seat only if the packet supplies the source bucket, destination, phase and approval method. Account
for both source and destination under the grade lock; never relabel a holder to bypass a cap. If an official
rule, extra eligibility priority or quota formula cannot be represented and tested, keep that intake closed.
Do not substitute an arbitrary sort or rounding rule. [SPMB arts. 30 and 47–48](https://bpmpbabel.kemendikdasmen.go.id/PPID/wp-content/uploads/2025/07/Permendikdasmen-Nomor-3-Tahun-2025-JDIH-2.pdf)

### Contact verification, evidence and review

1. Resolve the public UUID and active origin server-side. Verify Turnstile against the expected hostname and
   `admission_contact` action, with one stable validation retry ID and a short deadline. Enforce a local
   replay digest even if the provider sees concurrent redemptions. Rate-limit per portal, contact digest and
   network signal, issue six-digit random OTPs with keyed digests, and return neutral challenge metadata.
   Bound sends to three per contact per hour and use the same response envelope on suppressed contact checks.
   Scoped sessions never reuse a valid portal grant for another unit. An existing applicant re-verifies and
   opens their saved cases after a reload. For a lost session response, re-verify with a new challenge.
2. Bind the displayed version of the privacy notice and minimum required powers before any child file grant.
   Parent or legal guardian attests authority per child, and staff verify it against scoped evidence before
   marking eligibility. Only collect the pieces the selected route requires; KIP/PIP evidence does not prove
   benefit receipt. A missing verified NISN is normal for new entrants in relevant grades. Store absent when
   unknown. When staff use the official NISN reference or Verval PD, record issuer/source, match outcome,
   reviewer, date and masked reference; resolve a mismatch before sharing or enrolling. An adult self-applicant
   needs validated identity and their own lawful consent and does not bypass route checks.
3. Register the upload purpose and sign the immutable quarantine key for ten minutes. Check the loaded bytes,
   actual MIME, size, object version and clean scan result. Bind the result to the same portal, application,
   type and verified contact handle. An uploaded key cannot be supplied by the client. Only a clean version
   enters review; reject PDFs with active content, malformed payloads, disguised containers and unreadable
   media. Download only to a designated reviewer for their unit and role, after an audit entry. Residual
   already issued five-minute links are invalidated where supported; after expiry or purge no new link is
   issued. Return neutral error status and retain no rejected payload beyond quarantine expiry.
4. Operator records each checked criterion, controlled reason, effective dates and evidence reference.
   School-level authorisation verifies measured residence input against the approved local method.
   Returning a case requests precise corrections with a versioned deadline not later than the verified
   correction cutoff. Approval, corrected truth and rejected evidence remain attributable. School test and
   interview allocation locks the relevant slots in stable order, enforces one active booking per applicable
   kind and prevents overlaps; rescheduling releases the old slot only after securing the new one. Notices
   direct the verified guardian to the portal for the venue, timing, accessibility options and next steps.

### Ranking and waitlist

Take a consistent, scoped snapshot after the wave's submission window and authorised evidence correction period.
Separate eligible rows from pending/ineligible rows. Any unresolved eligible input that could change cutoff
blocks publication until reviewed or lawfully resolved. Use ordered lexicographic criteria: nearer uses
ascending verified whole metres; older uses the pupil's age on the authoritative date computed from the
verified calendar record; valid documented scores and approved priority use the published direction
(descending for scores, lower number first for official order). If a weighted score is prescribed, retain
the fixed weights, source version and exact integer arithmetic with a specified rounding rule. Submission-time
tie is allowed only under the written policy of an ordinary private/PMB intake where lawful. A witnessed draw
uses the approved signed order as evidence and never includes an undisclosed random result. Ties that can affect
the seat or reserve order stay blocked until resolved by authority under the recorded rule.

Persist comparator values privately and a canonical SHA-256 over the sorted unit IDs, policy/authority revisions,
eligible decisions, comparison inputs, ranking choices and applicable cap ledger. Store protected detail
retention separately from the decision digest. On publishing, take grade/wave/bucket locks, recheck the
maker/candidate revisions, publication time, current staff authorisation and remaining caps, then atomically
save results and offers. If the input has changed, reject the preview. Guardian result lookups are scoped and
show no decision until publication, regardless of draft ranking. Record the official signed decision where
required. Public announcements give dates and the approved official reference; no names or applicant lookup
by number alone. Notify asynchronously after commit using neutral messages.

Offer state consumes a seat until expiry, release or conversion. Accept validates the current offer and verified
contact before exclusive deadline. A simultaneous expiry or withdraw takes the same lock. Withdraw before
conversion releases the confirmed seat and prevents conversion. A withdrawal after conversion follows people
and privacy rights and 0019 when relevant; do not remove the pupil, erase history or issue refunds through admissions.
Waitlist refill selects the earliest still eligible reserve in the applicable authority bucket and atomically
records a new offer. A documented disqualification or consent withdrawal can remove a reserve; otherwise staff
cannot jump the order. An offer's response deadline is the policy-approved duration, clipped to the final
cutoff. The `admission.release_expired_offers` step of 0002's nightly `reconcile` job releases expired offers and tracks notice/disposition eligibility; the next offer action
also reconciles expired reservations on the same lock. Keep accepted seats without a second expiry until the
published conversion deadline or verified withdrawal; after that deadline release only through a recorded
school decision following the applicable policy.

### Conversion and fee handoff

Under the same tenant transaction, lock the accepted case and offer, confirm the decision, authority/consent
and minimum enrolment data, and resolve scoped identity and duplicate flags. If distinct and eligible, use
`ImportStudents` with one canonical 0007 row. If a verified safe owner match is approved, link it and do
not re-import or overwrite names and identifiers from the draft. Owner row outcomes are validated against
expected IDs and `created` or explicit authorised match. Refuse any unexpected `updated`, rejected or
duplicate outcome. Use the verified `ImportGuardians` relation where applicable and `ImportPlacements`
for the target semester/class. Check the canonical foundation quota once under the existing 0007 admission
fence, preventing two concurrent new admissions from each claiming the last seat. Use the owner date policy
and keep the seat accepted if the authorised academic semester is not yet open. Record provenance, existing
owner events, conversion outcome, audit and outbox atomically. After conversion, show local next steps and
a separate account onboarding entry where enabled; no applicant code establishes account or guardian login.

The fee worker reads the saved policy and its stable conversion key. Registration fees and entry fees are
disclosed as separate plans if allowed. For v0.4.0 both, if lawful, are assessed after enrolment. No application,
test, shortlist, selection, seat reservation or conversion requires payment. Issue once via 0019, which owns
receipt, waivers, payments, ARKAS classification and compliance. Use 0019's normal payable read for finance
staff, never for unauthenticated admission. Lapse, a failed owner check or a mismatch keeps the handoff blocked
for correction; a verified temporary failure retries from the same key. It cannot undo enrolment, release a seat,
create an invoice manually from an error, or instruct a QRIS, VA or bank provider. [School financing and rails](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

### Retention and Dapodik comparison

Drafts with no active dispute expire after 30 inactive days, unclaimed/unscanned objects after 24 hours.
For rejected, declined, expired and withdrawn applications, the proposed default is purge raw intake files
and applicant identifiers by 90 days after the applicable last review or appeal deadline, only if the controller
approves that schedule for the unit and no longer statutory hold applies. The scheduled date comes from the
applicable JRA or approved schedule, not from a timer alone. Retain minimal signed decision or advice, lawful
cutoff, result class, counts and denial evidence as required. Accepted originals transfer only where authorised
and necessary for the enduring school record. Purge other applicant-only originals on the approved date.
Protect short-lived links, quarantine, replicas and backups. Confirm live and backup deletion or approved expiry
before recording final purge. Hold release resumes evaluation. If an applicant asks to withdraw consent, perform
the rights decision separately from mandated record retention and keep a minimal attributable status. Use the
0009 incident process for unauthorised exposure, distinct from ordinary applicant notices.

Register 0008 export with a versioned mapping date, approved unit and school year, semester, class/rombel,
local student ID, minimum authorised pupil name/date of birth, verified NISN as text, NISN verification status,
and recorded origin-unit registry where available. Put unverified NISN in a separate manual-review indicator
rather than representing it as an official match. Exclude NIK, NKK, contacts, applicant documents, route
eligibility proofs, scoring and invoices. Omit applicants without completed enrolment. For madrasah retain
the NSM and separate EMIS handoff note, retaining known NPSN in its namespace only. Document which columns
match the operator's version. Dapodik entry, local validation and sync remain operator actions; do not infer
programme acceptance. [Dapodik and EMIS](../architecture/external-systems.md#3-external-systems-and-ownership)

## Threat model

| Asset and actor                                | Abuse or failure                                                                                        | Control                                                                                                                                          |
| ---------------------------------------------- | ------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| Public mailbox, application data, rate budgets | Bot submissions, spam, OTP guess or contact enumeration                                                 | Server Turnstile, local replay protection, keyed short-lived proof, per-contact/network limits and neutral replies.                              |
| Child authority, sibling and multi-unit data   | Guardian spoofing, swapped applicant IDs, or access by a foundation-wide role                           | Verified immutable unit/session relation, explicit authority review, per-child consent, forced RLS, scope before query/response.                 |
| Private document contents                      | Malicious file, replaced object, dangerous PDF or stale download link                                   | Immutable object version, size/type/live scan, quarantine, isolated storage, protected reads and audited short-lived links.                      |
| Ranking and seats                              | Unauthorised tie override, duplicate case, double offer, or premature announcement                      | Frozen rules, regulator-specific comparators, published review, distinct approver, dispute evidence and unit cap locks.                          |
| Records and civil IDs                          | Incorrect NISN match or duplicate enrolment                                                             | Official manual verification and provenance, no identity inference from common KK, duplicate fence, canonical owner conversion and replay.       |
| Payment obligations                            | Private fee charged in a public lane, collection as selection filter, duplicate fee issue               | Explicit blocked regimes, separate fee authority/version, no payment check in selection, 0019 stable issue key and no admissions money movement. |
| Hosted application data                        | Overseas routing without approval, retention drift, broad export or unnoticed restore                   | Controller deployment approval, least privilege and field masking, approved schedule and legal holds, verified purges and scoped reports.        |
| Applicant service availability                 | OTP, object store or provider failure leaves a false proof, partial enrolment or silent deadline change | Fail closed, show assistance, preserve server draft, audited current authority and retries with stable keys; no silent deadline extension.       |

## Acceptance Criteria

### AC-001: C1 happy path: guardian applies without an account

Covers: FR-001, FR-002, FR-003, FR-004, BR-001, BR-005, NFR-001, UX-001

Given an approved intake with an open wave and a guardian with verified contact, when they complete consent,
save a draft, upload clean required evidence and submit, then the unit receives exactly one submitted case
for that grade and wave, and no identity account or fee has been created.

### AC-002: C2 validation: apply the right public rules

Covers: FR-001, FR-005, FR-006, FR-007, BR-001, BR-002, BR-003

Given a public SD rule packet with Prestasi, an entry test or inapplicable route quotas, when an operator
configures it and a principal attempts publication, then validation identifies the disallowed element and
publication fails. A lawful SD Domisili snapshot ranks by age then distance and verifies local evidence
alternatives without applying an SMK or madrasah policy.

### AC-003: C2 validation: check actual unit authority and cycle

Covers: FR-001, FR-002, FR-007, FR-010, BR-001, BR-002

Given an ordinary private unit, a partnered private intake, a four-route public school, and an MI operating
under approved public PMB guidance, when each configures an intake, then only the relevant rules and sources
apply. Mismatched cycle, unsupported partner authority or unavailable PMB evidence keeps the portal closed.

### AC-004: C3 permission: separate staff duties and protect proofs

Covers: FR-003, FR-004, FR-005, FR-007, FR-013, BR-005, NFR-002, NFR-004

Given a teacher without admission permission, a permitted reviewer without evidence permission and a principal
who prepared the ranking, when they try to open protected documents or publish their own ranking, then each
unauthorised operation is denied and no URL or result is disclosed.

### AC-005: C4 tenancy: portal and case scope cannot be swapped

Covers: FR-002, FR-004, FR-008, FR-009, FR-012, BR-001, BR-004

Given two units of one foundation and two household cases, when a user swaps portal IDs, session, case ID,
upload ID or staff unit header, then scope resolution refuses the request without counting, mutating or
revealing another case. Shared KK and foundation do not share consent, queue or pupil identity.

### AC-006: C5 concurrency: replay and version conflicts

Covers: FR-003, FR-004, FR-007, FR-008, FR-009, BR-006, NFR-003

Given a keyed draft submission, ranking command and competing applicant edit, when a request replays, then the
same body returns the first committed result and the replay header, a changed body is rejected, and a stale
If-Match is rejected without changing the current revision or duplicating an event.

### AC-007: C6 money: issue lawful charges once and never condition admission

Covers: FR-007, FR-009, FR-010, BR-002, BR-003, BR-006

Given a private unit with documented eligible plans for registration and _uang pangkal_, a fee-exempt public
intake, and a failed fee service, when candidates are selected and converted, then no ranking uses willingness or
ability to pay. Only the authorised completed private conversion creates, after retry, the two eligible 0019
one-time references; the public applicant is charged nothing and existing enrolment remains intact.

### AC-008: C7 audit: evidence and authority without secret leakage

Covers: FR-003, FR-004, FR-005, FR-011, FR-013, BR-004, BR-005, NFR-004

Given a clean document with a KK number and restricted child proof, when designated staff obtain a link or
record verification, then audit records unit, actor, approved purpose, action and evidence reference without
copying the document, national number or contact value. An unavailable audit store blocks release.

### AC-009: C8 notice: private assessment and result retrieval

Covers: FR-002, FR-006, FR-007, FR-008, FR-013, NFR-004, UX-003

Given a rescheduled interview and a scheduled result publication, when the corresponding notices are sent and
retried, then a verified guardian sees the current slot and later their own result, with no score, result or
name in sent notices or public announcements. No draft result is visible before the approved time.

### AC-010: C9 entitlement: off or lapsed intake

Covers: FR-001, FR-002, FR-008, FR-009, FR-011

Given Admission off, Admission lapsed, or Core lapsed while work is queued, when users attempt intake mutations
or conversion, then the current entitlement gate prevents those writes and exposes its documented status.
Previously authorised status reads and lawful privacy withdrawal remain bounded during lapse under their own
policy. The module never enables a new submission just because an older grant remains valid.

### AC-011: C10 weak network: provider failure and lost response

Covers: FR-002, FR-004, FR-007, FR-013, NFR-001, NFR-002, NFR-003, UX-002

Given a Turnstile timeout, unreachable mail provider, unfinished scan or response lost after a saved draft,
when the guardian retries or re-verifies, then no unverified case or duplicate submission is created, the
existing draft is recoverable, and unsupported files remain quarantined. The screen points to authorised
school assistance without silently extending the official deadline.

### AC-012: C11 reports and export: a scoped new-pupil list

Covers: FR-005, FR-009, FR-012, BR-001, BR-004, BR-005, NFR-004

Given a Dapodik-using school, a madrasah, a pupil with leading-zero verified NISN, a missing NISN and an
accepted but unconverted pupil, when the operator generates the export, then only the scoped enrolled results
appear. Leading zeros are exact, absent NISN is flagged, madrasah namespace stays distinct, and no contact,
NIK, KK, rank or funding evidence appears. A failed download can be retried without touching the school roster.

### AC-013: C12 usability: low-bandwidth and accessible intake

Covers: FR-002, FR-004, FR-005, UX-001, UX-002, UX-003

Given a phone at 360 pixels and keyboard or screen reader access, when a guardian opens instructions,
corrects a file or recovers a saved case, then focus, status and next actions use plain Indonesian and remain
usable. No offline browser state contains an identity field or document.

### AC-014: C5 concurrency: the last seat never doubles

Covers: FR-007, FR-008, FR-009, BR-001, BR-003, BR-006, NFR-003

Given one vacant seat, a pending expiry, two refill requests and one eligible reserve order, when operations
interleave, then at most one current offer consumes the seat, the approved next candidate is chosen, and an
expired or already withdrawn case cannot claim it. Two concurrent conversions respect both the intake cap
and canonical Core quota.

### AC-015: C2 validation: stable ranking and documented ties

Covers: FR-005, FR-006, FR-007, BR-002, BR-003

Given a missing required metric and two candidates tied at the offer boundary, when the operator previews,
then missing evidence and the unresolved tie block publication. When the authority's witnessed or documented
order is verified and the principal approves a fresh preview, then ranking is reproducible and no private
payment, internal ID or unapproved submission-time rule breaks a public tie.

### AC-016: C7 audit: rejected files, consent withdrawal and lawful holds

Covers: FR-003, FR-004, FR-008, FR-011, FR-013, BR-005, NFR-004

Given a rejected case, a withdrawing guardian and a scoped dispute hold, when expiry and rights jobs run,
then application-only copies and expired grants are removed when eligible, held copies remain restricted
and verified disposition evidence distinguishes backup expiry from completed purge. A previously converted
school record and lawful finance record keep their owner retention.

### AC-017: C2 validation: conversion refuses identity conflicts

Covers: FR-003, FR-005, FR-009, BR-004, BR-006, NFR-003

Given a duplicate NISN, an ambiguous guardian, a sibling with the same NKK and a class already full, when
staff try to convert, then unresolved identity, authority or capacity blocks the whole transaction.
A forced provider timeout or unexpected owner row update creates no partial person, guardian or placement.

### AC-018: C5 concurrency: assessment slots and genuine reschedule

Covers: FR-006, FR-013, BR-002, BR-003, NFR-003

Given a permitted test/interview and one free place, when two reviewers book simultaneously or a target
reschedule fails, then at most one is assigned, the original booking remains on a failed move, and attendance
and selection result stay separate. The successful guardian can retrieve the correct scheduled time.

## Stories

| Story    | Title                                                                  | Delivers                                       | Depends on | Size |
| -------- | ---------------------------------------------------------------------- | ---------------------------------------------- | ---------- | ---- |
| ST-30.0  | Contract: operation stubs, permissions, schemas and event declarations | Contract                                       | —          | S    |
| ST-30.1  | Backend: intake scope, authority profiles, waves and public directory  | AC-002, AC-003, AC-005                         | ST-30.0    | M    |
| ST-30.2  | Backend: Turnstile, contact verification, scoped sessions and recovery | AC-001, AC-005, AC-011                         | ST-30.0    | M    |
| ST-30.3  | Backend: consent, submission and protected evidence lifecycle          | AC-001, AC-004, AC-006, AC-008, AC-016         | ST-30.0    | M    |
| ST-30.4  | Backend: verification, NISN provenance and assessment slots            | AC-002, AC-009, AC-017, AC-018                 | ST-30.0    | M    |
| ST-30.5  | Backend: ranking preview, authority rules and principal publication    | AC-003, AC-004, AC-006, AC-009, AC-015         | ST-30.0    | M    |
| ST-30.6  | Backend: waitlist, responses and exclusive seats                       | AC-005, AC-009, AC-014, AC-016                 | ST-30.0    | M    |
| ST-30.7  | Backend: atomic conversion and 0019 handoff                            | AC-007, AC-010, AC-014, AC-017                 | ST-30.0    | M    |
| ST-30.8  | Backend: Dapodik comparison, private notices and retention sweeps      | AC-008, AC-009, AC-012, AC-016                 | ST-30.0    | M    |
| ST-30.9  | Web: public portal, accessible form and evidence recovery              | AC-001, AC-005, AC-009, AC-011, AC-013         | ST-30.0    | M    |
| ST-30.10 | Web: staff calendar, review, ranking and conversion                    | AC-002, AC-003, AC-004, AC-012, AC-013, AC-015 | ST-30.0    | M    |

## Rollout

Start with `admission.public_intake` off. Seed the protected permissions and enrolment/fee handoff protocols
before activating a portal. Prove representative private school, public partner and madrasah plans with
synthetic data, including regulator-specific quota and ranking tests, privacy withdrawal, verified contacts,
R2 outage and simultaneous last-seat acceptance. Open per unit only after verifying its deployment
classification, controller notice, approved schedule, named principals, academic capacity and any legal
financial policy. Run finance handoff with plans explicitly disabled until a verified 0019 rule exists.
On pause, refuse new acquisition and selection, preserve committed records and official references, continue
privacy rights, and drain only authorised already-committed evidence/export/invoice work under its owner policy.

## Open Questions

- [BLOCKING] Which official cycle/local rules and capacity decisions are approved for each participating
  unit and grade, including private partnerships, SMK priority rules, exceptions and current Kemenag PMB
  instructions? Keep unsupported intakes closed until the authority signs the applicable policy and tie rules. Decides: each unit's principal and foundation under the regional rules. By: before that unit publishes an intake. Meanwhile ST-30.0 models cycle rules as versioned unit policy.
- [BLOCKING] Who signs each controller notice, child-processing assessment and retention schedule, approves
  incident contacts, approved region and processors, and verifies deletion and dispute holds? Blocks public
  handling of children's documents until those unit-specific controls are accepted. Decides: the data controller of each unit. By: before the public portal accepts documents for that unit. Meanwhile ST-30.0 includes the evidence routes and they stay off.
- [BLOCKING] Which private units may charge registration and entry fees, at what approved basis, exemptions
  and disclosure, and can 0019 issue both after conversion? Blocks those charges; a lawful no-fee intake can proceed. Decides: each private unit's foundation, checked by Fariz. By: before 0019 issues an admission charge. Meanwhile intakes have no fees.
- [NON-BLOCKING] Which stable Dapodik and madrasah comparison columns are verified for the relevant cycle?
  Until confirmed, provide the documented manual worksheet with issuer and calendar provenance.

## Changes

- 5 December 2026 — Drafted unit intake, public application, selection, conversion and controlled education and fee handoffs for EP-30.

- 6 December 2026: declared contracts requested by later specs (0003, 0004, 0005, 0006, 0007, 0009, 0015).

- 6 December 2026: declared contracts requested by later specs (0019, 0027).
- 2026-12-07: the nightly cleanup is the `admission.release_expired_offers` step of 0002's `reconcile` job ([ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Scheduler jobs).
- 2026-12-07: exit-export dataset `admission.records` declared for 0021 (ADR 0020 Review fixes).
- 2026-12-07: each BLOCKING question names who decides, by when, and what the contract story assumes meanwhile.
- 2026-12-07: Summary for approval added.
- 2026-12-07: cursor errors use the convention's `400 invalid-cursor`; same-person refusal titled "Persetujuan harus oleh orang lain" (ADR 0020 Review fixes).

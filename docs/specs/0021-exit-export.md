# 0021 Exit export

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.3.0
Epics: EP-34
Modules: importer, access, auth, org, document, entitlement, people, roster, finance, audit, privacy, setting
Depends on: 0003, 0004, 0005, 0006, 0007, 0008, 0009, 0010, 0011, 0012, 0013, 0014, 0019, 0020
Integrates with: 0017, 0018 and 0022–0030 (each registers its own exit-export dataset when its release ships)
Updated: 2026-12-07

## Summary for approval

- **Decides:** the foundation owner, after step-up, can export every record the foundation entrusted to Cendekia (every
  enabled module's data and documents, each module declaring its dataset) in CSV and `.xlsx` with a dictionary and
  manifest, and verify that each unit's books balance. A narrower export serves a verified individual's portability
  request. Packages are encrypted and delivered through short-lived links.
- **Leaves out:** government submissions; moving money; re-importing an archive. Disposal of retained copies and the
  deletion certificate (FR-009, FR-010) are marked for v0.5.0.
- **Assumed defaults a reviewer may strike:** start with manual reference sheets for Dapodik and ARKAS columns.
- **Risks:** where retained books may live (BLOCKING); an export missing a module (each module must register its
  dataset before its module counts as complete).
- **Release split:** v0.3.0, except ST-34.7, ST-34.8 and ST-34.10 (disposal), v0.5.0.

## Objective

A departing yayasan can recover the records it entrusted to Cendekia and verify the completeness and balance of each
unit's books. A foundation can also fulfil a verified individual's portability request through a separate, narrower
export. At the end of service, the foundation receives evidence of what Cendekia deleted, what it transferred into
restricted custody, and when Cendekia will revisit any records it still holds.

## Evidence and assumptions

- EP-34 promises a self-serve export in open formats. The PRD keeps lapsed modules read-only and exportable. The
  controller determines recipients, eligible fields, retention and instructions. Cendekia executes and records those
  instructions in its processor role. [Roadmap](../ROADMAP.md#epics-and-their-specs) · [PRD](../../PRD.md)
- UU 27/2022 art. 13 provides for obtaining personal data in an interoperable form and transmitting it subject to the
  law's safeguards. Arts. 20 and 25 govern purpose, lawful basis and children's data. Arts. 43–45 address deletion and
  destruction. Arts. 46 and 56 govern breach response and overseas transfers.
  [UU 27/2022](https://peraturan.bpk.go.id/Details/229798/uu-no-27-tahun-2022) · [Regulatory context](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- A yayasan may run several schools and madrasahs with separate books, learner placements and official reporting.
  Dapodik uses NPSN, pupils, personnel, rombel and semester membership. EMIS has its own madrasah keys and workflows.
  ARKAS records fund sources, BKU cash books and realisation. Operators reconcile local records and handle official
  validation. The field reference establishes no common upload schema or delegated public API for this handoff.
  [External systems](../architecture/external-systems.md#3-external-systems-and-ownership) · [Field practices](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- KUP art. 28(11) requires ten years in Indonesia for covered tax records. UU 8/1997 art. 11 applies a separate
  ten-year rule from fiscal year end to specified company records where applicable. Covered school records follow the
  approved archive retention schedule (_Jadwal Retensi Arsip_, JRA). Singapore hosting does not satisfy an Indonesia
  custody requirement. [Regulatory context](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- The configured notice duration and effective end come from the signed agreement. This spec defines a seven-day
  lifetime for an individual sealed bundle. It does not assign a default contract notice term or legal retention period.

## Non-Goals

- Government submission, approval, synchronisation or guaranteed acceptance of an extract by Dapodik, EMIS, ARKAS,
  e-RKAM or any successor system.
- Moving school funds, reopening postings, transferring an acquiring relationship, closing a bank or payment-provider
  account, discharging liabilities, or certifying a finance category for public funding.
- An individual case intake portal, exercising erasure by creating a portability request, or re-importing an exit
  archive into Cendekia. The controller remains the point of contact for subjects and any receiving controller.

## Requirements

- FR-001: When the foundation owner submits a request in the administration unit, the importer shall validate
  their current authority and create a draft with a server-derived scope, purpose, agreement or case reference,
  and delivery window. When an ordinary board member,
  support grant or console user attempts the operation, the importer shall refuse it.
- FR-002: When the owner confirms a draft, the importer shall atomically consume fresh step-up proof bound to
  the session, request, version and action, record the approved scope and queue one asynchronous
  export using the 0008 job pattern. When the owner cancels a draft or confirmed request, the importer shall end
  delivery, stop or clean up the associated job, and leave any separately signed agreement notice in effect.
- FR-003: When a verified agreement notice is registered, the importer shall show the notice date, operative
  end date and last permitted export date. When all units reach the recorded end and enter the owner-approved exit
  window, the importer shall offer a final snapshot after the finance owners attest that accepted in-flight
  postings are accounted for. When one module lapses, the importer shall update exit readiness independently of
  ending the agreement, closing the books or authorising disposal. The controller records delivery of the
  notice and deadlines to its nominated owner and records-custody contacts through its agreement channel. [0006 entitlement](0006-entitlement-and-feature-flags.md)
- FR-004: When the worker captures a package, it shall inventory every in-scope unit and dataset from a consistent
  read boundary and write CSV, XLSX, a data dictionary, original retained documents and a manifest. It shall cover
  stored unit, people, roster, settings, savings, fees, payments, audit and document records, including inactive records and history
  where held, and disclose every permitted exclusion, withheld class, never-enabled dataset, and recorded source
  retention gap. If an expected source or original fails verification or is inaccessible, it shall fail the job.
- FR-005: When a unit has finance history, the worker shall export the accounts, complete posting history, source
  transactions and evidence links, corrections, balances and reconciliation at the capture boundary. It shall retain
  the distinction between savings liabilities, custody accounts, unclaimed balances, fees, waived amounts, voluntary
  donations, refunds and money awaiting settlement when the source records them. If postings, balances, fee allocations
  or cross-file evidence cannot be reconciled as specified in BR-004, it shall withhold the package.
  [Daily cash and proof](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- FR-006: When the worker exports an applicable school, it shall include a Dapodik-friendly people and placement
  extract and, where finance columns match, an ARKAS-friendly evidence extract with dated mapping notes. When a
  madrasah uses its own registry, the worker shall preserve its namespace and give it the canonical open export. If
  an identifier or external classification is unknown, the extract shall leave it blank and describe the omission.
- FR-007: When the controller requests portability for a verified individual, the importer shall restrict rows
  and fields to the current approved case and applicable subjects, including a verified legal representative where
  required. It shall apply field-level third-party redaction, include a dictionary and manifest, and keep the
  agreement and deletion lifecycle independent. The verified owner receives it on behalf of the controller. The
  controller fulfils delivery to the verified subject, representative or authorised receiving controller. [UU 27/2022 arts. 13, 20 and 25](https://peraturan.bpk.go.id/Details/229798/uu-no-27-tahun-2022)
- FR-008: When the worker seals a validated package, it shall encrypt it before uploading to private R2 storage in
  an approved jurisdiction, verify the ciphertext and publish its availability. When the authorised requester
  renews step-up for delivery, the importer shall issue a 15-minute ciphertext link and permit a separate
  authenticated key retrieval bound to that grant. When the grant, authority, case, delivery window or artifact
  expires or is revoked, the importer shall deny new key releases and remove the hosted artifact on cancellation
  or expiry.
- FR-009: (Release v0.5.0; the self-serve export of v0.3.0 needs no disposal.) Before disposal becomes eligible, the importer shall require a controller-approved, versioned schedule
  by unit, record class and custodian. When the earliest permitted disposition date arrives, the worker shall recheck
  the actual agreement end, end-of-window, holds, final handoff and finance readiness and either destroy eligible
  copies or verify lawful retention or transfer. When a hold is added, it shall block the affected disposal until
  the approved release and next review. [Tax and school records](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- FR-010: (Release v0.5.0, with FR-009.) When all scheduled classes for a disposition pass have verified outcomes, the importer shall issue an
  immutable deletion certificate with scope, dates, verified evidence, surviving classes, custodians, legal bases
  and review dates. When any active copy or backup remains pending verification, the importer shall expose the
  pending status and refrain from certifying it as deleted. It shall append a later certificate on subsequent disposal.
- FR-011: When the owner reads case progress, the importer shall show unit coverage, ready or failed stage,
  relevant dates, available delivery and certificates without revealing record values. When the provider or worker
  fails transiently, the importer shall retry from safe checkpoints or rebuild from a new identified boundary,
  without duplicate packages, outbox notices or deletion evidence.
- FR-012: When the exit workflow is accessed or advanced, the importer shall record
  creation, confirmation, cancellation, retry, disposition, status or certificate read, delivery grant and key
  release in the relevant 0009 audit entry before treating the action as successful. When exposure is suspected, the importer shall revoke
  outstanding delivery and route the incident through 0009.

## Business Rules

- BR-001: The system shall bind exit authority to an individually named board account, current foundation and
  designated administration unit, supported by the controller's recorded authorisation. That unit anchors the
  lifecycle commands. The server shall derive all member units, including inactive units whose records still belong
  to the foundation, and shall verify each unit separately before each snapshot and delivery. A jointly operated
  unit or a unit which changed controller shall require explicit evidence of the covered historical scope.
- BR-002: Where exit privileges remain valid during notice or after lapse, the system shall allow the dedicated
  workflow until the approved last export date even if an ordinary entitlement guard rejects the module. It shall
  permit only scoped reads of source records and writes to the exit workflow and approved disposition path.
  For portability, the current case decision shall independently govern approved recipients, fields and due date.
- BR-003: The system shall separate source data from credentials and internal material. It shall exclude login
  secrets, PINs and hashes, account recovery data, signing material, vendor tokens, unneeded full bank or national
  identifiers, unrelated controller data and internal console records. It shall reveal full identifiers only when
  stored reversibly, authorised and necessary for an approved purpose. Digest-only identifiers shall remain
  unavailable. A child's full identifier shall require the recorded lawful basis and applicable guardian authority
  and consent. A portability package shall exclude shared rows or attachments that cannot be safely projected.
- BR-004: For each unit, the system shall check that every exported journal balances across accounts, that signed
  posting changes and per-account balance chains agree with the authoritative book, and that opening balance plus
  movement equals ending balance in integer rupiah. It shall reconcile fee invoice net due minus allocations plus
  reversed allocations and any classified credits according to 0019, and match represented receivable and
  settlement postings to the fee subledger. It shall record cutoff instant, Asia/Jakarta date and each unit's last
  locked day. A snapshot with an open period shall identify it, and a final snapshot shall require finance
  readiness. Portability shall show the subject's reconciled projection without disclosing counterparties' rows.
- BR-005: The system shall preserve the recorded July–June school-year label and actual dated semester 1 and
  2 membership, and store the fiscal year separately. It shall retain integer rupiah, keep identifier strings
  including leading zeros and label NPSN, NSM, NISN, NIK, NUPTK, NIP and NKK as distinct namespaces. It shall use
  recorded registry validation status and shall never treat syntax or an exported value as official verification.
  NPSN has eight uppercase letters or digits, NSM twelve digits, NISN ten digits, NIK and NUPTK sixteen digits and
  NIP eighteen digits. NKK is a sixteen-digit household identifier excluded from the v0.3.0 roster extract.
  [Identifier rules](../architecture/external-systems.md#4-identifiers)
- BR-006: When evaluating the disposition date, the system shall take the latest applicable contractual,
  statutory or archive requirement and any active hold. It shall require verified Indonesia custody for applicable
  KUP records for the period specified by that law, keep the applicable UU 8/1997 fiscal-year anchor separately,
  and retain the minimum complete books and original proofs, independently of transient download packages. It
  shall require an approved deployment and transfer decision before staging, backup, retention or delivery crosses
  a jurisdiction. [PP 71/2019 and UU PDP art. 56](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- BR-007: The system shall require separate privacy approval for a disposition plan, distinct from the exit
  requester, and a verified original-record custody receipt or destruction acknowledgement for each class.
  Ordinary users shall never acquire delete access to audit or ledger rows. The record owner shall implement
  controlled disposal of expired whole cohorts or keys only when lawful and restorable evidence proves no protected
  cohort was affected. A restore shall first reapply completed dispositions before any restored copy becomes readable.

## Quality Requirements

- NFR-001: When a write commits, the system shall persist workflow, audit and outbox in 1 transaction. It shall use a
  request-version lock, a stable job identity and per-class operation keys; all source jobs shall run with one unit
  of read scope at a time. Destruction shall run through owner contracts under a distinct, time-limited worker scope.
- NFR-002: When bytes are written, the system shall encrypt staging and final files and hash each member with SHA-256.
  It shall authenticate the package and report a SHA-256 for the complete ciphertext. It shall
  stream output and split oversized tables into deterministic numbered parts. It shall treat spreadsheet text as
  text, protect formula-like CSV fields using a documented reversible policy and preserve exact amounts beyond
  spreadsheet numeric precision as typed decimal text.
- NFR-003: When the owner polls a job, the system shall respond from saved metadata without waiting for R2 or
  extracting records. A disconnected browser shall resume polling by job ID. The worker shall use bounded attempts
  and snapshot leases as defined in Behaviour. Allow at most two running capture attempts per foundation and
  five delivery grants per request per rolling hour (proposed release limits set by this spec). When a sealed file expires, it shall purge its copies and wrapped
  key independently of source and evidence retention.
- NFR-004: When handling personal data, the system shall emit 0 protected field values in logs, events and metrics.
  It shall restrict errors to approved identifiers and metadata, and set delivery responses to `Cache-Control: no-store`
  and `Referrer-Policy: no-referrer`. It shall present no object keys, tokens or credentials in notices, job
  metadata, error diagnostics or audit diffs.

### User Experience

- UX-001: When the owner opens the exit screen, it shall show purpose, unit coverage, notice, agreement end,
  download deadline and next steps in plain Indonesian. It shall separate “Ekspor data yayasan” from “Salinan data
  pribadi” and show “Unduh arsip terenkripsi” alongside accessible verification and decryption instructions.
- UX-002: While a job runs or a disposition is pending, the screen shall show text status and recovery actions
  that work on a 360-pixel viewport, by keyboard and with a screen reader. It shall use distinct messages for “Tautan sudah kedaluwarsa”,
  “Saldo belum cocok”, and “Sebagian arsip masih wajib disimpan”, with no row values in the message.

## Contract

Follows [the conventions](conventions.md#how-a-spec-writes-its-contract). Operation tags are `importer`.
The administration unit is selected with `X-Unit-ID`. The scoped exit role from BR-001 belongs to a verified
foundation-owner board account and is recognised only on these operations, including during the approved exit
window. No generic foundation write scope is created. No operation accepts a unit ID in its body or path. The duty
of recording a schedule or verified notice stays with the owning modules. Only the authorised requester or a
controller-approved replacement can read a request. For an existing archive, replacement requires fresh step-up, cancellation of
the old request and a fresh package. A controller-approved successor can read historical certificates under
a fresh certificate access grant without regenerating a package.

### Operations (`importer`)

| Operation            | Method and path                                                           | Permission                           | Idempotency    | Success               | Errors (codes)                                                                                                                           | Covers                          |
| -------------------- | ------------------------------------------------------------------------- | ------------------------------------ | -------------- | --------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------- |
| `createExitRequest`  | `POST /exit-requests`                                                     | `importer.exit_request.create`       | key            | 201 `ExitRequest`     | `exit-basis-unverified`, `exit-window-closed`, `exit-request-open`                                                                       | FR-001, FR-003, FR-007          |
| `getExitRequest`     | `GET /exit-requests/{exitRequestId}`                                      | `importer.exit_request.read`         | —              | 200 `ExitRequest`     | `audit-unavailable`                                                                                                                      | FR-003, FR-010, FR-011, UX-001  |
| `listExitUnits`      | `GET /exit-requests/{exitRequestId}/units`                                | `importer.exit_unit.read`            | —              | 200 `ExitUnitPage`    | `invalid-cursor`, `audit-unavailable`                                                                                                    | FR-003, FR-011, UX-001          |
| `confirmExitRequest` | `POST /exit-requests/{exitRequestId}/confirm`                             | `importer.exit_request.confirm`      | key + If-Match | 202 `ExitJob`         | `step-up-invalid`, `exit-state-conflict`, `exit-window-closed`, `exit-basis-unverified`, `final-cutoff-not-ready`                        | FR-002, FR-003, FR-007, NFR-001 |
| `cancelExitRequest`  | `POST /exit-requests/{exitRequestId}/cancel`                              | `importer.exit_request.cancel`       | key + If-Match | 200 `ExitRequest`     | `exit-state-conflict`                                                                                                                    | FR-002, FR-008                  |
| `getExitJob`         | `GET /exit-jobs/{jobId}`                                                  | `importer.exit_job.read`             | —              | 200 `ExitJob`         | `audit-unavailable`                                                                                                                      | FR-011, NFR-003, UX-002         |
| `createExitDelivery` | `POST /exit-requests/{exitRequestId}/deliveries`                          | `importer.exit_delivery.create`      | key            | 201 `ExitDelivery`    | `step-up-invalid`, `exit-basis-unverified`, `exit-window-closed`, `exit-package-unavailable`, `storage-unavailable`, `audit-unavailable` | FR-008, FR-012, NFR-004         |
| `releaseExitKey`     | `POST /exit-requests/{exitRequestId}/deliveries/{deliveryId}/release-key` | `importer.exit_delivery.release_key` | once           | 200 `ExitKey`         | `exit-delivery-expired`, `storage-unavailable`, `audit-unavailable`                                                                      | FR-008, FR-012, NFR-004         |
| `getExitCertificate` | `GET /exit-requests/{exitRequestId}/certificates/{certificateId}`         | `importer.exit_certificate.read`     | —              | 200 `ExitCertificate` | `audit-unavailable`                                                                                                                      | FR-009, FR-010, FR-012          |

| Operation            | Summary                    | Description                                                           | Body                |
| -------------------- | -------------------------- | --------------------------------------------------------------------- | ------------------- |
| `createExitRequest`  | Ajukan ekspor data         | Check controller authority and compute the covered scope.             | `CreateExitRequest` |
| `getExitRequest`     | Lihat permintaan ekspor    | Read approved coverage, dates and evidence pointers.                  | —                   |
| `listExitUnits`      | Lihat unit yang tercakup   | List the authorised unit inventory and snapshot stage.                | —                   |
| `confirmExitRequest` | Konfirmasi ekspor data     | Queue the confirmed export using an action-bound step-up proof.       | `ExitStepUp`        |
| `cancelExitRequest`  | Batalkan permintaan ekspor | Revoke delivery and cancel generation without changing the agreement. | —                   |
| `getExitJob`         | Lihat proses ekspor        | Poll an exit job in the request's scope.                              | —                   |
| `createExitDelivery` | Buat tautan unduhan        | Authorise delivery to the current requester and session.              | `ExitStepUp`        |
| `releaseExitKey`     | Ambil kunci arsip          | Release the decryption key once to the authenticated grant holder.    | —                   |
| `getExitCertificate` | Lihat bukti penghapusan    | Read a verified outcome for a disposition pass.                       | —                   |

All paths use UUIDv7 IDs. Creation returns its request in `Location: /api/v1/importer/exit-requests/{exitRequestId}`.
Confirmation returns `Location: /api/v1/importer/exit-jobs/{jobId}`. Keyed writes retain replay keys for seven
days, except that a delivery response is reusable only while the original unspent grant is current. `listExitUnits` orders by unit ID ascending using `limit` (1–200, default 50) and
an opaque `cursor` bound to the request and coverage revision. Each item code explains the current capture
stage only. The request records the server-derived candidate scope at creation and freezes it at confirmation. Create accepts exactly the agreement or approved-case reference for its purpose. The
identity step-up challenge is declared by 0003 and is not fulfilled by a PIN, a session refresh
or a proof for another purpose. The request version is an ETag. A confirmed draft becomes immutable apart from
workflow state, generated evidence and server-derived eligibility. A cancelled or expired package requires a fresh
request. A failed retryable job is retried by the queue; a terminally failed job permits a new request after remediation.

Replays check current access before returning any response. Delivery replay returns the original grant and URL only
while the grant is unspent, current and before its original deadline. Its cached response is encrypted and purged by its expiry.
Issuing another grant requires a new proof and idempotency key, and supersedes the old grant. Release consumes the
grant and appends audit in one transaction before returning a key. A lost response or key-store failure after
commit requires a fresh grant. No API stores a plaintext decryption key.
`ExitJob` omits `resultUrl` by design: the job polling endpoint cannot issue a download. The delivery operation
supplies `resultUrl` with the same 15-minute limit as 0008.

### Schemas

```yaml
components:
  schemas:
    ExitID:
      type: string
      format: uuid
      maxLength: 36
    ExitInstant:
      type: string
      format: date-time
      maxLength: 40
    ExitDay:
      type: string
      format: date
      maxLength: 10
    ExitDigest:
      type: string
      pattern: "^[a-f0-9]{64}$"
      maxLength: 64
    CreateExitRequest:
      oneOf:
        - type: object
          additionalProperties: false
          required: [purpose, agreementId, snapshotKind]
          properties:
            purpose: { const: foundation_exit, type: string, maxLength: 15 }
            agreementId: { $ref: "#/components/schemas/ExitID" }
            snapshotKind: { type: string, enum: [preview, final], maxLength: 7 }
        - type: object
          additionalProperties: false
          required: [purpose, portabilityCaseId]
          properties:
            purpose: { const: subject_portability, type: string, maxLength: 19 }
            portabilityCaseId: { $ref: "#/components/schemas/ExitID" }
    ExitStepUp:
      type: object
      additionalProperties: false
      required: [proof]
      properties:
        proof: { type: string, minLength: 32, maxLength: 4096, pattern: "^[A-Za-z0-9._~-]+$" }
    ExitRequest:
      type: object
      additionalProperties: false
      required: [id, purpose, status, version, createdAt, requestsThrough, unitCount]
      properties:
        id: { $ref: "#/components/schemas/ExitID" }
        purpose: { type: string, enum: [foundation_exit, subject_portability], maxLength: 19 }
        snapshotKind: { type: string, enum: [preview, final], maxLength: 7 }
        status:
          {
            type: string,
            enum: [draft, queued, running, ready, failed, cancelled, expired],
            maxLength: 9,
          }
        version: { type: integer, format: int32, minimum: 1 }
        createdAt: { $ref: "#/components/schemas/ExitInstant" }
        noticeOn: { $ref: "#/components/schemas/ExitDay" }
        endsOn: { $ref: "#/components/schemas/ExitDay" }
        requestsThrough: { $ref: "#/components/schemas/ExitDay" }
        downloadUntil: { $ref: "#/components/schemas/ExitInstant" }
        unitCount: { type: integer, format: int32, minimum: 1 }
        jobId: { $ref: "#/components/schemas/ExitID" }
        dispositionStatus:
          type: string
          enum: [scheduled, waiting, running, verified]
          maxLength: 9
        latestCertificateId: { $ref: "#/components/schemas/ExitID" }
    ExitUnitPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          type: array
          maxItems: 200
          items: { $ref: "#/components/schemas/ExitUnitCoverage" }
        nextCursor: { type: string, maxLength: 512 }
    ExitUnitCoverage:
      type: object
      additionalProperties: false
      required: [id, status]
      properties:
        id: { $ref: "#/components/schemas/ExitID" }
        status: { type: string, enum: [pending, running, verified, failed], maxLength: 8 }
        cutoffAt: { $ref: "#/components/schemas/ExitInstant" }
        lockedThrough: { $ref: "#/components/schemas/ExitDay" }
    ExitJob:
      type: object
      additionalProperties: false
      required: [id, exitRequestId, status, stage, progress, unitsCompleted, unitsTotal]
      properties:
        id: { $ref: "#/components/schemas/ExitID" }
        exitRequestId: { $ref: "#/components/schemas/ExitID" }
        status: { type: string, enum: [queued, running, succeeded, failed], maxLength: 9 }
        stage: { type: string, enum: [snapshot, reconcile, seal, done], maxLength: 9 }
        progress: { type: integer, format: int32, minimum: 0, maximum: 100 }
        unitsCompleted: { type: integer, format: int32, minimum: 0 }
        unitsTotal: { type: integer, format: int32, minimum: 1 }
        failure:
          type: string
          maxLength: 24
          enum:
            [
              snapshot_unavailable,
              source_missing,
              source_unavailable,
              ledger_mismatch,
              scope_changed,
              storage_unavailable,
              cancelled,
            ]
        cutoffAt: { $ref: "#/components/schemas/ExitInstant" }
        artifactExpiresAt: { $ref: "#/components/schemas/ExitInstant" }
    ExitDelivery:
      type: object
      additionalProperties: false
      required: [id, resultUrl, expiresAt, ciphertextSha256, manifestSha256, encryption]
      properties:
        id: { $ref: "#/components/schemas/ExitID" }
        resultUrl: { type: string, format: uri, maxLength: 4096 }
        expiresAt: { $ref: "#/components/schemas/ExitInstant" }
        ciphertextSha256: { $ref: "#/components/schemas/ExitDigest" }
        manifestSha256: { $ref: "#/components/schemas/ExitDigest" }
        encryption: { type: string, const: age_v1, maxLength: 6 }
    ExitKey:
      type: object
      additionalProperties: false
      required: [passphrase]
      properties:
        passphrase: { type: string, minLength: 43, maxLength: 43, pattern: "^[A-Za-z0-9_-]{43}$" }
    ExitCertificate:
      type: object
      additionalProperties: false
      required: [id, schemaVersion, issuedAt, sequence, unitCount, classes, sha256]
      properties:
        id: { $ref: "#/components/schemas/ExitID" }
        schemaVersion: { type: integer, format: int32, const: 1 }
        issuedAt: { $ref: "#/components/schemas/ExitInstant" }
        sequence: { type: integer, format: int32, minimum: 1 }
        unitCount: { type: integer, format: int32, minimum: 1 }
        previousCertificateId: { $ref: "#/components/schemas/ExitID" }
        sha256: { $ref: "#/components/schemas/ExitDigest" }
        classes:
          type: array
          minItems: 1
          maxItems: 1000
          items: { $ref: "#/components/schemas/ExitCertificateClass" }
    ExitCertificateClass:
      type: object
      additionalProperties: false
      required: [unitId, recordClass, outcome, verifiedAt, evidenceSha256]
      properties:
        unitId: { $ref: "#/components/schemas/ExitID" }
        recordClass:
          type: string
          enum:
            [
              people,
              roster,
              savings,
              fees,
              tax_books,
              audit,
              documents,
              backups,
              exit_artifacts,
              other,
            ]
          maxLength: 20
        outcome: { type: string, enum: [destroyed, retained, transferred], maxLength: 11 }
        verifiedAt: { $ref: "#/components/schemas/ExitInstant" }
        evidenceSha256: { $ref: "#/components/schemas/ExitDigest" }
        custodianRef: { $ref: "#/components/schemas/ExitID" }
        legalBasisCode: { type: string, maxLength: 64, pattern: "^[a-z0-9_.-]{1,64}$" }
        reviewOn: { $ref: "#/components/schemas/ExitDay" }
        jurisdiction: { type: string, pattern: "^[A-Z]{2}$", maxLength: 2 }
```

`ExitCertificateClass` requires custodian, basis, review date and jurisdiction for retained or transferred classes.
Destroyed classes carry evidence of live copies, replicas, staging and backup lifecycle. Certificate parts are
numbered consecutively in scope order if more than 1,000 class outcomes qualify. Each certificate links its
predecessor; every issued part remains available by ID. The request exposes the latest part to navigate backward.
The SHA-256 is over canonical UTF-8 JSON of the certificate with its own `sha256` omitted.

### Errors

| Code                       | Status | Title (shown to users)               | When                                                                                             |
| -------------------------- | ------ | ------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `exit-basis-unverified`    | 422    | Dasar permintaan belum terverifikasi | Agreement notice, case authority or transfer decision is missing, expired or changed.            |
| `exit-window-closed`       | 409    | Masa pengambilan data telah berakhir | The action falls outside the recorded window.                                                    |
| `exit-request-open`        | 409    | Permintaan ekspor masih berjalan     | The same basis and snapshot kind has an open request.                                            |
| `step-up-invalid`          | 403    | Verifikasi ulang diperlukan          | The proof is missing, stale, used or bound to another context.                                   |
| `exit-state-conflict`      | 409    | Status permintaan sudah berubah      | The transition is unavailable from the current state.                                            |
| `final-cutoff-not-ready`   | 409    | Data akhir belum siap                | End of service, final posting boundary or unit readiness is unconfirmed.                         |
| `exit-package-unavailable` | 409    | Arsip belum tersedia                 | The package is incomplete, revoked or past artifact expiry.                                      |
| `exit-delivery-expired`    | 409    | Tautan sudah kedaluwarsa             | The current session's grant is expired, revoked or spent.                                        |
| `storage-unavailable`      | 503    | Penyimpanan arsip belum tersedia     | The object store cannot authorise the ciphertext or the key store cannot release the passphrase. |
| `audit-unavailable`        | 503    | Catatan akses belum tersedia         | Audit cannot commit and no protected material is released.                                       |

`not-found` also covers another foundation's request, another request's grant or certificate, and an object outside
the caller's approved relation. Malformed preconditions and validation use the shared problem types. The API uses the shared rate-limited problem for caps; return Retry-After in seconds. No problem
includes row values, hashes of identifiers or a storage key.

### Events

Published by `importer/events.go`; the unit in the envelope is the administration unit. Events are committed with
the state transition. No event gives access to an archive or conveys a delivery grant.

| Event                                | Published when                                         | Payload                     | Consumers                         |
| ------------------------------------ | ------------------------------------------------------ | --------------------------- | --------------------------------- |
| `importer.exit_requested`            | A request is confirmed and its job is queued (FR-002). | `ExitRequestedV1`           | importer export worker scheduling |
| `importer.exit_package_ready`        | A package is verified and sealed (FR-008).             | `ExitPackageReadyV1`        | None                              |
| `importer.exit_disposition_recorded` | A certificate is committed (FR-010).                   | `ExitDispositionRecordedV1` | None                              |

```yaml
components:
  schemas:
    ExitRequestedV1:
      type: object
      additionalProperties: false
      required: [unit_id, exit_request_id, job_id]
      properties:
        unit_id: { type: string, format: uuid, maxLength: 36 }
        exit_request_id: { type: string, format: uuid, maxLength: 36 }
        job_id: { type: string, format: uuid, maxLength: 36 }
    ExitPackageReadyV1:
      type: object
      additionalProperties: false
      required: [unit_id, exit_request_id, job_id]
      properties:
        unit_id: { type: string, format: uuid, maxLength: 36 }
        exit_request_id: { type: string, format: uuid, maxLength: 36 }
        job_id: { type: string, format: uuid, maxLength: 36 }
    ExitDispositionRecordedV1:
      type: object
      additionalProperties: false
      required: [unit_id, exit_request_id, certificate_id]
      properties:
        unit_id: { type: string, format: uuid, maxLength: 36 }
        exit_request_id: { type: string, format: uuid, maxLength: 36 }
        certificate_id: { type: string, format: uuid, maxLength: 36 }
```

| Consumed event              | Owner and payload      | Reaction                                                                                                                                                                                                                                                                                             |
| --------------------------- | ---------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `importer.exit_requested`   | 0021 `ExitRequestedV1` | Schedule the confirmed job using its stable ID and `event.Once`.                                                                                                                                                                                                                                     |
| `entitlement.module_lapsed` | 0006 `ModuleLapsedV1`  | Record a readiness refresh for open exit agreements whose verified unit set contains the event unit. Resolve the current agreement revision and current entitlement state again; replay through `event.Once`. A late lapse for a superseded activation cannot alter the agreement or start deletion. |

### Module contracts

#### Module contracts exposed

No new application-facing Go service. The exit workflow is owned by `importer`. Owner modules register scoped
sources through the 0008 kernel export registry. Calls use IDs and typed approvals, with no cross-module SQL.

#### Module contracts consumed

| Owner                 | Existing Go contract                                                                                                                                                                                                                                                                                                                                                                                                        | Use                                                                                                                                                                                                                            |
| --------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 0003 `auth`           | `Subject(ctx context.Context) (AccountID, bool)`                                                                                                                                                                                                                                                                                                                                                                            | Bind caller to the owner account.                                                                                                                                                                                              |
| 0004 `org`            | `UnitsOfFoundation(ctx context.Context, f FoundationID) ([]UnitInfo, error)`                                                                                                                                                                                                                                                                                                                                                | Cross-check the owner's currently readable units. An exit inventory includes inactive units only through the proposed authority contract below.                                                                                |
| 0005 `access`         | `Can(ctx context.Context, permission string, target Target) error`                                                                                                                                                                                                                                                                                                                                                          | Operation permission and controller/request relation.                                                                                                                                                                          |
| 0006 `entitlement`    | `State(ctx context.Context, unit org.UnitID, module string, on value.Date) (State, error)`                                                                                                                                                                                                                                                                                                                                  | Show state by unit and decide whether the final capture can use an approved exit read grant.                                                                                                                                   |
| 0008 `kernel/export`  | `Name() string`, `Title() string`, `Permission() string`, `Filters() []string`, `Columns() []Column`, `Rows(ctx context.Context, filters map[string]string, yield func(row []any) error) error`                                                                                                                                                                                                                             | Reuse `Source` and `Column` unchanged, the queue pattern, row streaming and both renderers. Register dedicated exit sources with the new scope contract, keeping ordinary list permissions and redactions on existing sources. |
| 0009 `audit`          | `Record(ctx context.Context, tx pgx.Tx, e Entry) error`, `RecordRead(ctx context.Context, r Read) error`                                                                                                                                                                                                                                                                                                                    | Append write audit in the caller's transaction. For protected GETs, commit the read audit before responding. Set `Read.Purpose` to `export`.                                                                                   |
| 0007 `people`         | `GuardianAuthority(ctx context.Context, student StudentID, guardian GuardianID, on value.Date) (authorityID value.ID, validFrom value.Date, validUntil *value.Date, err error)`                                                                                                                                                                                                                                             | Resolve representative authority before any disclosure that depends on it.                                                                                                                                                     |
| 0009 `privacy`        | `HasConsent(ctx context.Context, student people.StudentID, guardian people.GuardianID, purpose string) (bool, error)`                                                                                                                                                                                                                                                                                                       | Under each unit's scope, check any child disclosure for which the approved case or exit basis requires consent. Use the approved purpose and resolve current verified guardian authority first.                                |
| 0011 `engines/ledger` | `Account(ctx context.Context, tx pgx.Tx, id AccountID) (Account, error)`, `Journal(ctx context.Context, tx pgx.Tx, id JournalID) (JournalView, error)`, `Movements(ctx context.Context, tx pgx.Tx, id AccountID, from, to value.Date, p Page) (MovementPage, error)`, `LockedThrough(ctx context.Context, tx pgx.Tx) (value.Date, bool, error)`, `Reconcile(ctx context.Context, tx pgx.Tx, unit value.ID) (Report, error)` | Finance-owned sources read the ledger with the caller's scoped snapshot transaction. The balance read that opens its own transaction is unsuitable for this snapshot. The owner enumerates book identifiers.                   |

The following additions apply to the corresponding v0.3.0 stories. Signatures use each owner's package types.

- **0003 `auth` (declared in spec 0003).**
  `ConsumeExitStepUp(ctx context.Context, tx pgx.Tx, proof string, binding ExitStepUpBinding) error`.
  `ExitStepUpBinding` contains account, foundation and request IDs, version and action (`confirm` or `deliver`).
  The verifier binds the token to the current verified session, an enrolled factor verified in the last 5 minutes
  and exactly one binding.
  Its one-time consumption commits with the caller. The browser challenge accepts the request ID,
  version and action, resolves account and foundation server-side, and returns `ExitStepUp.proof` only after
  successful reverification. The browser keeps the proof in memory and sends it to the corresponding operation.
- **0004 `org` (declared in spec 0004).**
  `ExitUnits(ctx context.Context, f FoundationID, approval value.ID) ([]ExitUnit, error)`.
  `ExitUnit` carries the unit, controller, covered historical membership interval and institutional registry identifiers
  plus stream. Register the approved unit and letterhead histories as exit sources. Its result includes inactive units and is bound to the specific current grant, including any exclusions.
  **0004 `document` (declared in spec 0004).**
  `OpenExitDocument(ctx context.Context, tx pgx.Tx, id value.ID) (ExitDocument, io.ReadCloser, error)`.
  `ExitDocument` carries the approved original's immutable version, media type, size, SHA-256 and availability.
  Pin eligible versions only through the snapshot lease or read them under an equivalent immutable version grant.
  Other documents use the source registry for metadata. Use the 0004 private object storage adapter for ciphertext.
- **0005 `access` (declared in spec 0005).**
  `ExitAuthority(ctx context.Context, tx pgx.Tx, requestID value.ID) (ExitAuthority, error)`.
  `ExitAuthority` carries account, foundation, administration unit, approval reference, revision and expiry.
  Support a zero request ID for creation. Register endpoint grants for a verified foundation owner and an
  authenticated read/disposal job capability for an exact unit, approved dataset and request revision. The resolver
  shall respect revocations and shall grant neither ordinary staff nor support sessions an exit capability.
- **0006 `entitlement` (declared in spec 0006).**
  `ExitAgreement(ctx context.Context, tx pgx.Tx, agreementID value.ID) (ExitAgreement, error)`.
  The result carries foundation and agreement IDs, revision, verified notice date, notice evidence reference,
  effective end date, withdrawal or renewal indicator, request deadline, delivery cutoff, certificate access deadline
  and activation summary. The agreement owner records the accepted notice, contract term and actual termination. A module lapse alone cannot fill these fields.
- **0008 `kernel/export` (declared in spec 0008).**
  `WithExitSnapshot(ctx context.Context, scope ExitReadScope, fn func(context.Context, pgx.Tx) error) error`.
  `ExitReadScope` carries the grant ID, unit, cutoff and snapshot token resolved by the job. This scopes the
  unchanged `Source.Rows` method and gives owner sources the same read-only snapshot. Define
  `ExitDisposition.Apply(ctx context.Context, instruction DispositionInstruction) (DispositionEvidence, error)`
  as the registered owner port for either lawful retention transfer or destruction. The instruction binds unit,
  verified plan revision, immutable class and cohort, operation ID, legal basis and target custody. Evidence gives
  covered copy locations, hashes, result, verification date and residual copies. Repeating the same operation
  returns the same verified evidence or its pending status.
- **0007 `people` and `roster` (declared in spec 0007).** Register dedicated `export.Source` datasets for
  full permitted history, identifiers, placements and relations under the new snapshot scope, with disposition
  implementations for the governed cohorts. The existing list exports retain their permissions and masking.
- **0009 `audit` and `privacy` (declared in spec 0009).**
  `ExitDecision(ctx context.Context, tx pgx.Tx, id value.ID) (ExitDecision, error)` returns checked controller,
  subject/representative authority, purpose, allowed fields and units, recipient and delivery deadline for a case.
  `ExitRetention(ctx context.Context, tx pgx.Tx, agreementID value.ID) (ExitRetention, error)` returns plan ID,
  revision, cohort dates, basis/custodian references, approval identities, jurisdiction and holds. The owner
  serialises hold changes with irreversible disposition admission and returns pending state until external evidence
  is independently verified. Register a redacted exit audit-chain source with stable unit sequence and checkpoints,
  and owner-approved disposition for eligible audit cohorts.
- **0010 `setting` (declared in spec 0010).** Register approved unit settings, number-series and calendar
  history as exit sources, with eligible cohort disposition. Exclude service credentials and record counter state
  separately from financial evidence.
- **Finance cutoff and history (declared in specs 0012, 0013 and 0014).**
  The Pilot owners register dedicated exit book, source proof and report history datasets as `export.Source` implementations
  and register eligible class disposition.
  `ExitFinanceCutoff(ctx context.Context, tx pgx.Tx, agreementID value.ID) (ExitFinanceCutoff, error)`
  is owned by 0012, with 0013, 0019 and 0020 contributing pending obligations and accepted settlements. It returns unit,
  last lock date, available history boundary and a readiness decision with unresolved posting exception codes.
  The source uses the exact 0011 ledger reads above. It cannot generate balancing entries, lock a school day or
  close an account to satisfy exit readiness.
- **0019 fee finance (declared in spec 0019).** Register approved fee history and source proof through
  `export.Source` and eligible disposition through `ExitDisposition.Apply`. Supply pending fee obligations
  and unresolved receivable reconciliation exceptions to the 0012 cutoff.
- **0020 gateway finance (declared in spec 0020).** Register approved gateway history and settlement proofs
  through `export.Source` and eligible disposition through `ExitDisposition.Apply`. Supply accepted settlements
  and unresolved capture, settlement and refund posting exceptions to the 0012 cutoff.

## Data

The workflow tables belong to `importer`. Each uses `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()` as
the administration unit of the agreement, with `ENABLE` and `FORCE ROW LEVEL SECURITY`, the 0004 tenant policy
and grants to `cendekia_app` restricted to the verbs below. Target units are data values the server resolves,
never alternate session scope supplied by a client. Composite foreign keys include `unit_id` and stay within
`importer`. Other modules' reference columns have no database FK. Every timestamp below is `timestamptz`;
business dates are `date`. All listed columns are non-null unless marked nullable.

| Table              | Columns and keys                                                                                                                                                                                                                                                                                                                                                                                                                      | Checks and indexes                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `exit_request`     | `unit_id, id uuid` PK; `foundation_id, requester_id, authority_ref uuid`; `authority_revision integer`; `purpose text`; `agreement_id, case_id uuid` nullable; `basis_revision integer`; `snapshot_kind text` nullable; `status text`; `version integer DEFAULT 1`; `notice_on, ends_on date` nullable; `requests_through date`; `created_at, updated_at, delivery_until timestamptz`; `confirmed_at, cutoff_at timestamptz` nullable | Positive revisions; purpose, kind and status from the schema; require agreement and kind only for foundation exit, case only for portability. Notice precedes or equals end and end precedes or equals request deadline for exit. Partial unique indexes on `(unit_id, agreement_id, snapshot_kind)` and `(unit_id, case_id)` in draft, queued, running or ready state. Index `(unit_id, status, requests_through, id)`.                                                                                                                   |
| `exit_unit`        | `unit_id, request_id, source_unit_id uuid` PK; `scope_ref uuid`; `scope_revision integer`; `status text`; `cutoff_at timestamptz, locked_through date` nullable                                                                                                                                                                                                                                                                       | Request FK `(unit_id, request_id)`; positive scope revision; statuses `pending, running, verified, failed`. Covered units and authority scope frozen at confirmation; completion cannot change them. Index `(unit_id, source_unit_id, request_id)` for lapse refresh.                                                                                                                                                                                                                                                                      |
| `exit_job`         | `unit_id, id uuid` PK; `request_id uuid`; `status text`; `stage text`; `progress, attempt integer`; `attempt_lease_until timestamptz` nullable; `next_run_at timestamptz`; `failure_code text` nullable; `created_at, updated_at timestamptz`                                                                                                                                                                                         | Request FK and unique `(unit_id, request_id)`; progress 0–100, attempt 0–5; statuses and failures from schema, stages `snapshot, reconcile, seal, done`; terminal success requires 100 and no failure; terminal failure requires code. Work claim index `(status, next_run_at, unit_id, id)`.                                                                                                                                                                                                                                              |
| `exit_artifact`    | `unit_id, request_id uuid` PK and request FK; `object_key, wrapping_key_ref text`; `wrapped_key, manifest_sha256, ciphertext_sha256 bytea`; `bytes bigint`; `sealed_at, expires_at timestamptz`; `revoked_at, purged_at timestamptz` nullable                                                                                                                                                                                         | Random unique object key, keys 1–512 characters, positive bytes, both digests exactly 32 bytes. Expiry after sealing; partial index `(expires_at, unit_id, request_id) WHERE purged_at IS NULL`. A purged row keeps hashes and timing, with its object key, wrapping reference and wrapped key cleared; these three columns are nullable only once purged.                                                                                                                                                                                 |
| `exit_delivery`    | `unit_id, id uuid` PK; `request_id, account_id uuid`; `session_binding bytea`; `created_at, expires_at timestamptz`; `revoked_at, released_at timestamptz` nullable                                                                                                                                                                                                                                                                   | Artifact FK `(unit_id, request_id)`; digest length 32; expiry later than creation and at most 15 minutes later. Partial unique `(unit_id, request_id) WHERE revoked_at IS NULL AND released_at IS NULL`; revoke prior unspent grants including expired ones before insert. Expiry index for clearing replay payloads.                                                                                                                                                                                                                      |
| `exit_disposition` | `unit_id, id uuid` PK; `request_id, source_unit_id, plan_id, cohort_id uuid`; `plan_revision integer`; `record_class, state, outcome text` (outcome nullable); `eligible_on date`; `next_review_on date` nullable; `evidence_ref, custodian_ref uuid` nullable; `evidence_sha256 bytea` nullable; `verified_at timestamptz` nullable                                                                                                  | Exit-unit FK `(unit_id, request_id, source_unit_id)`; unique `(unit_id, request_id, source_unit_id, plan_revision, cohort_id)`. Positive plan revision; class and outcome from certificate schema. States `scheduled, held, applying, pending_verification, verified`; verified requires outcome, evidence, digest and verification instant. Partial sweep index `(eligible_on, unit_id, id) WHERE state IN ('scheduled','pending_verification','held')`. Only one pass admitted for an agreement and cohort under the privacy owner lock. |
| `exit_certificate` | `unit_id, id uuid` PK; `request_id uuid`; `sequence integer`; `previous_id uuid` nullable; `issued_at timestamptz`; `payload jsonb`; `sha256 bytea`                                                                                                                                                                                                                                                                                   | Request FK; unique `(unit_id, request_id, sequence)`; predecessor FK constrained to same request; sequence positive, null predecessor only at 1. Payload is the certificate schema without digest; digest length 32. Append-only grant and trigger rejecting UPDATE and DELETE outside a later authorised cohort disposal.                                                                                                                                                                                                                 |

Requests, covered units, jobs and disposition rows allow only scoped SELECT/INSERT/UPDATE. Delivery, object metadata
and ordinary idempotency rows may be expired by their dedicated workers, without permitting tenant DELETE. The
audit and certificate chains are append-only. Foundation checks in the relation authorizer bind each operation
to the caller's controller and scope revision as well as RLS. Workers claim opaque work identifiers from the queue
and resolve scope before querying tenant tables. Queue scheduling, idempotency and outbox use the existing importer
pattern. Deletion, signing and key storage credentials are separate from export reads. A controlled restore never
revives wrapped bundle keys or grants. Add these tables and policies without backfilling requests, cases or schedules.

## Behaviour

### Request, job and disposition

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> queued: confirm
    queued --> running: claim
    running --> queued: retry
    running --> ready: verified seal
    running --> failed: terminal error
    draft --> cancelled: cancel
    queued --> cancelled: cancel
    running --> cancelled: cancel
    ready --> cancelled: revoke
    ready --> expired: artifact expires
    cancelled --> [*]
    expired --> [*]
    failed --> [*]
```

```mermaid
stateDiagram-v2
    [*] --> scheduled
    scheduled --> held: hold or condition unsatisfied
    held --> scheduled: recheck and approval
    scheduled --> applying: owner admits operation
    applying --> pending_verification: await evidence
    pending_verification --> applying: reconcile same operation
    pending_verification --> verified: prove outcome
    verified --> [*]
```

```mermaid
sequenceDiagram
    actor Owner as Foundation owner
    participant I as Importer
    participant A as Identity and access
    participant W as Export worker
    participant S as Scoped unit sources
    participant R as Private R2
    Owner->>I: Create request in administration unit
    I->>A: Resolve owner and approved scope
    I-->>Owner: Draft, deadlines and version
    Owner->>A: Complete purpose-bound step-up
    Owner->>I: Confirm with proof and version
    I->>A: Consume proof in transaction
    I-->>Owner: 202 job
    I->>W: Queue confirmed request
    loop Each approved unit under the shared cutoff
        W->>S: Open unit-only snapshot and stream sources
        S-->>W: Rows, original versions and reconciliation
    end
    W->>R: Upload and verify encrypted bytes
    W->>I: Seal package and commit availability
    Owner->>I: Poll job
    Owner->>A: Complete delivery step-up
    Owner->>I: Request a delivery grant
    I-->>Owner: Short-lived ciphertext link and digest
    Owner->>R: Download encrypted object
    Owner->>I: Release key using same authenticated grant
    I-->>Owner: One-time passphrase response
```

### Capture, package and delivery

1. The request records preview, final or subject basis. Before final capture, the job verifies the actual agreement
   revision and end, confirms owner readiness for every covered finance unit, and prevents new ordinary writes under 0006. Owners resolve pending payments and handovers in their own lawful workflows. An unclaimed but fully recorded
   savings liability remains visible and payable by the custodian. An unresolved posting discrepancy stops the final
   snapshot.
2. The worker obtains one consistent committed database snapshot for the captured units and passes it to each scoped
   read transaction. Immutable originals are selected and pinned by version from that snapshot. Workers close
   connections after bounded read leases. The default lease is 15 minutes, with a maximum of five attempts and
   delays of 1, 5, 15 and 60 minutes between attempts. An attempt that loses the shared boundary discards all
   partial member files and retries from a fresh snapshot only when current scope and availability permit. If a
   legal or deployment boundary prevents a shared snapshot, generation fails until an equivalent consistent source
   boundary has been approved. A portability case narrowing after confirmation requires a new request. Check model
   and transfer approval again before exposing a ready package or its key.
3. The authenticated encryption envelope is age v1 with a distinct 256-bit random base64url passphrase per sealed
   bundle. R2 contains only ciphertext, with private ACLs, opaque keys and no public URL. The passphrase is wrapped by
   a separated managed key; serve the release response over TLS only after step-up, grant and audit commit. A download
   may succeed with an already issued URL until expiry or invalidation at R2. Give the owner the digest and the
   instructions to verify it before decrypting. Neither a revoked link nor key recovery can recall a previously
   downloaded and decrypted copy. Instruct the controller to secure that copy locally. Links expire at the earliest
   of 15 minutes, artifact expiry or approved delivery cutoff. A bundle expires at the earliest of seven days after
   sealing and the approved delivery cutoff. If the latest approval revokes the request scope, revoke all grants and
   queue the same purge used at expiry. Release refuses stale scope synchronously, even before cleanup runs.
4. Use a ZIP64 container inside the envelope. Top-level files are `README.txt`, `manifest.json`,
   `dictionary.csv` and `dictionary.xlsx`. Unit folders use stable unit IDs. Give each tabular dataset a CSV and an
   XLSX representation; empty supported datasets include headers and a zero count. Store original documents under
   opaque document ID and the verified media-type extension. Sort by documented domain order, then by stable ID.
   Use UTF-8 CSV with headers, comma separators and documented quoting. For text fields, prepend one apostrophe
   whenever the original starts with an apostrophe or begins with `=`, `+`, `-`, `@` or a tab or line break,
   including a formula marker after leading whitespace. Decoding strips one leading apostrophe from text fields;
   numeric fields use their declared type. Split XLSX into parts at
   1,000,000 data rows per sheet and CSV at the same row boundary. Include original checksum, size, media type,
   record linkage and omitted/destroyed status in the document index. Any expected present original with a mismatched
   hash fails sealing.
5. `manifest.json` uses canonical UTF-8 JSON, schema version `1`, request and approved scope refs, cutoff instant,
   timezone, and one record per dataset per covered unit. Dataset records include owner, source and mapping version,
   capture and history boundaries, availability (`included`, `empty`, `never_enabled`, `withheld` or
   `previously_disposed`), excluded field classes and cited reason codes. Member records include relative path,
   media type, byte count, row count for tabular data and the SHA-256 of the plaintext member. Document and dictionary
   bytes participate. The manifest does not hash itself. Separately keep its hash and R2 ciphertext SHA-256 in
   workflow metadata. The dictionary lists dataset, column, label, meaning, type, unit, nullable status, code list,
   key or reference, applicable period, source field and masking or transformation reversible from exported values.
   Dataset coverage includes any other tenant-owned records held by an enabled release module. An owner must
   register its approved source and exclusions before that module is eligible for a complete exit package.
6. Finance owners export original postings with journal IDs, source references, posting and recorded dates, signed
   movements, normal sides, account identifiers, running balances and reversal/adjustment links. Export complete
   unit history held, so normal opening is zero; a migrated balance appears as its opening posting. If earlier
   history has lawfully left custody, use the verified opening/checkpoint and describe the boundary. Check that
   every included posting is counted exactly once and that every declared evidence link resolves to a member or
   documented disposition. Include collection provider references, settled versus pending and recorded reversals
   where held; omit credentials and never initiate a provider operation.
7. Include an `audit_entries` dataset with in-scope action, role, actor reference where allowed, target ID,
   timestamp and unit sequence. Include official digest checkpoints and stable source hashes where permitted,
   give the redaction projection and gaps by policy, and distinguish package integrity from verification of
   inaccessible original audit values. Exclude unrelated platform and support records. Role-grant and consent
   evidence relating to the requesting controller is included only as allowed by the controller scope and legal basis.

### Reference extracts

| Extract                               | Minimum mappings where recorded                                                                                                                                                       | Handling                                                                                                                                                                                                                                                                                                        |
| ------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Dapodik-friendly people and placement | Education-unit NPSN, pupil NISN and name, personnel NUPTK and name, rombel reference, academic-year label, actual semester and membership dates.                                      | Separate pupil, personnel and placement sheets. Preserve scoped opaque source keys and source revision when present. NIK is optional only if BR-003 permits it. Show unverified/conflicting values in operator notes without submitting them. NSM remains a madrasah identifier and never substitutes for NPSN. |
| ARKAS-friendly finance evidence       | Unit NPSN, posting date, source document number, authorised description, rupiah debit/credit or receipt/spend direction, and verified funding source/BKU mapping where actually held. | Provide matched and unmatched evidence as separate sheets. Preserve SPP, voluntary donation and savings categories and separate school and government funds. Never substitute student-deposit liabilities or fee settlement totals for BOSP income or claims. Exclude subject identifiers from this extract.    |

Include both extracts only where eligible and list applicability, mappings, known mismatches and the source/reference
version or date in the manifest. Provide operator notes in Indonesian. For EMIS/e-RKAM or any unverified target
format, preserve canonical records and the relevant education stream without claiming an official compatible file.
For an individual portability case, use the canonical scoped format and omit any government extract which would
reveal other subjects or serve a different purpose. [External references](../architecture/external-systems.md#3-external-systems-and-ownership)

### End of agreement and disposition

- Contract notice starts on the verified notice date. The agreement authority records the operative end and last
  authorised request date from the signed terms, and records a separate delivery cutoff. During notice, preview
  snapshots carry their own dates. After service ends and readiness is verified, the owner can request its final
  capture until the agreed deadline. Renewal or withdrawal invalidates the previous final-cutoff decision and
  causes re-evaluation under the verified agreement. It never reopens a disposed source.
- For each cohort, use the latest permissible date from the approved schedule, end of the handoff window, and
  controller sign-off on final handoff or an explicit lawful waiver. Treat a litigation, tax, privacy incident
  or archive hold as blocking destruction. Transfer eligible archival or tax evidence to the named custodial
  store with verified hash and handoff receipt. The store location and custody path are checked before transient
  or durable copying. Approval of an overseas processor does not waive local storage for a legally local record.
- Once admitted under the current privacy plan and hold fence, each owner applies the stable disposition operation
  ID. Reconcile ambiguous provider responses against the same ID. Collect confirmation for every active copy,
  object version, index, replica, staging area and applicable backup or supported key destruction. When backup
  expiry remains pending, quarantine scoped copies and wait for verified expiry or lawful cryptographic destruction.
  Restore records the tombstones before granting access. Keep mandatory evidence separate from the delivered bundle
  and outside ordinary tenant access; counsel can require continuing restricted access for the named custodian.
- Generate the certificate only after verified results for the pass; compute and preserve the certificate hash and
  evidence IDs. Record destroyed, retained and transferred classes separately. Retained and transferred records
  need a new review at their scheduled date or the release of a hold. Each next certificate links to its predecessor.
  Keep certificate and delivery/disposition proof according to the approved evidence schedule. Provide the certificate
  through the narrow exit grant or a controller-verified secure handoff when the application window has closed.
  After source disposition, the grant permits only workflow metadata and certificates within the approved evidence
  access period. It cannot regenerate a bundle.

## Threat model

| Asset and actor                                                                  | Abuse or failure                                                                     | Control                                                                                                                                                                                                             |
| -------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Children's identity and guardian links; ordinary board, support or console actor | Impersonates the owner or expands a single-subject request to a whole family.        | Named controller grant, server-derived scope, live representative check and field allowlist, fresh bound step-up, deny support access and cross-scope IDs.                                                          |
| Multi-unit records; worker, joined/removed unit or stolen service credential     | Reads another unit or a department controlled by a different entity.                 | Frozen approved membership intervals, RLS per unit, owner-module capability and revocation, common cutoff with separate scoped reads and no cross-schema SQL.                                                       |
| Data package; leaked URL or identity session                                     | Downloads or decrypts a bulk package.                                                | Private encrypted R2 file, random wrapped key, session-bound release, short deadline, reauthorisation, no logs and incident process. A previously released key and ciphertext require controller breach procedures. |
| Archive members; crafted school data or object-store corruption                  | Executes spreadsheet formulas, injects paths or silently substitutes documents.      | Typed text, reversible CSV policy, ID-derived member paths, checksums, member allowlist and failure on mismatches.                                                                                                  |
| Ledger evidence; incomplete source or concurrent posting                         | Seals a false balance or missing reversal, or mixes tax years.                       | One snapshot and reconciliation per unit, actual dates and lock dates, separate custody and liability classifications, terminal fail on discrepancy.                                                                |
| Disposal and certificate; malicious operator or late legal hold                  | Erases protected books or certifies unverified copies.                               | Separate approvals, per-cohort hold fence, verified Indonesia custody, owner-only disposal, explicit backup status and verified append-only history.                                                                |
| Staging keys or subprocessors; cloud misrouting or backup restore                | Copies children's data across an unapproved boundary or resurrects a deleted record. | Region/transfer check before writing, encrypted short-lived staging, restore gate with disposition evidence, scoped key destruction. Notify through the 0009 incident obligations.                                  |
| Availability; replay, many downloads or partial job execution                    | Starves other schools or duplicates jobs or irreversible work.                       | Per-request and per-foundation limits, queue attempt leases, authenticated grants, stable operation IDs, audit and retry checkpoints.                                                                               |

## Acceptance Criteria

### AC-001: C1 happy path: owner receives a verified multi-unit archive

Covers: FR-001, FR-002, FR-004, FR-008, FR-011, BR-001, NFR-003, UX-001

Given a foundation with an active school and a closed madrasah still under its authority, when the owner creates
and confirms a request, polls the job and completes delivery step-up, then the one job includes both unit folders,
declares coverage and retention gaps, and gives a ciphertext digest and a separate usable passphrase grant.

### AC-002: C2 validation: missing or incompatible authority

Covers: FR-001, FR-002, FR-007, BR-001, BR-003

Given an expired case or a request with both an agreement ID and a case ID, when the owner submits it, then the
operation returns the appropriate validation or basis error. Given a proof for another session, action, version
or request, when the owner confirms, then the request remains a draft and no proof from that other flow is spent.

### AC-003: C3 permission: staff, board and support cannot export

Covers: FR-001, FR-008, BR-001, BR-002, NFR-004, UX-001

Given an ordinary board reader, a console operator or a valid support grant, when they try an exit operation or
a key release outside their permission, then they see no exit action and cannot obtain delivery metadata or a key.

### AC-004: C4 tenancy: swapped unit, job, delivery or certificate identifier

Covers: FR-001, FR-004, FR-007, FR-008, FR-010, BR-001, NFR-001

Given foundations A and B and an owner of A, when they forge B's unit header, substitute one of B's resource
IDs under A's unit, or a job presents the wrong unit grant, then the resolver returns no-membership or not-found
as appropriate and no row, object key, cert hash or document from B is read.

### AC-005: C5 concurrency: confirmation, replays and version conflict

Covers: FR-002, FR-008, FR-011, FR-012, NFR-001

Given a draft version and a valid fresh proof, when the same request is retried with the same key, then it returns
the first job and marks the replay. A different body with that key yields 422. A competing action with a stale
version yields 412, a missing precondition yields 428, and database checks admit one job and one ready artifact.

### AC-006: C6 money and limits: reconcile fee and savings independently

Covers: FR-005, BR-004, BR-005, NFR-002

Given a savings opening posting, custody shortage, unclaimed payout, partial fee settlement and reversal, when
the worker finishes the unit, then each journal's debit and credit sums agree, each opening plus movements equals
ending balance, and the fee allocation, refund and reversal rows explain each invoice and control balance.
A changed total or omitted posting fails verification without changing any ledger balance.

### AC-007: C7 audit: fail closed for protected information

Covers: FR-008, FR-010, FR-012, NFR-001, NFR-004

Given a failure to append to the audit trail, when the owner confirms, obtains a link or releases a key, then no
unaudited job, grant or key is returned. On success, audit records approved actor, relation, time, source, action,
target and allowlisted state changes. Logs, audit and event bodies contain neither national numbers nor secrets.

### AC-008: C8 notice: distinguish notice, phased lapse and end

Covers: FR-003, FR-009, FR-011, FR-012, BR-002, UX-001

Given a signed notice and separately expiring entitlements, when the verified notice is recorded, then the owner
can see notice date, operative end and the remaining collection window. The controller records notice delivery to the
owner and its designated records-custody contact.
When the first unit lapses, then the phase changes for that unit while final capture and disposal stay blocked
until the agreement, remaining units and finance readiness meet their own conditions.

### AC-009: C9 entitlement: bounded exit without reopening writes

Covers: FR-003, FR-004, FR-005, FR-008, BR-002, BR-004

Given lapsed core, a never-enabled fee dataset and an approved final delivery window, when the entitled owner
requests final capture with a reconciled savings book, then the approved exit source runs, the fee manifest says
never enabled, and ordinary module writes remain refused. When the final grant ends, issuing another link fails.

### AC-010: C10 weak network: interrupted confirmation or download grant

Covers: FR-002, FR-008, FR-011, NFR-003, UX-002

Given a dropped connection after a committed confirmation or an interrupted download, when the owner returns,
then the request redisplays its job and resumes from saved progress. An unexpired replay returns the original grant;
an expired or spent grant requires new step-up, and the old grant cannot return a new key.

### AC-011: C11 reports and export: exact identifiers, dates and mapping

Covers: FR-004, FR-005, FR-006, BR-003, BR-004, BR-005, NFR-002

Given July–June membership, a mid-semester move, an NPSN and NSM, leading zeros, formula-like text, integer amounts
beyond spreadsheet precision and unmatched fund codes, when the owner opens the package, then both formats preserve
exact values and the dictionary explains escaped cells. Each map uses the recorded period and namespace.
Unmatched funding stays unmatched and savings liabilities cannot appear as BOSP receipts.

### AC-012: C12 usability: accessible job and delivery screen

Covers: FR-011, NFR-003, NFR-004, UX-001, UX-002

Given a low-end Android screen, a keyboard and a screen reader, when the owner reviews status, opens verification
instructions or encounters a failed stage, then the reading and focus order are accessible, error information
appears in plain Indonesian and the user can resume without losing the request.

### AC-013: C4 tenancy: subject export excludes other household members

Covers: FR-004, FR-007, FR-008, BR-001, BR-002, BR-003, BR-004

Given a verified child case and records shared with a sibling, when the worker generates the package, then filters,
balances and documents reflect the approved subject only, in-scope national data is included only under the
approved purpose, and unsafe shared attachments are withheld. When guardian authority ends before release, then
the package and grant cannot be newly used. The agreement and deletion plan are unaffected.

### AC-014: C10 weak network: recover from an object store outage

Covers: FR-004, FR-008, FR-011, NFR-001, NFR-002, NFR-003

Given loss of R2 connectivity during upload or an unavailable expected original, when the worker retries, then
no partial artifact becomes downloadable. A verified upload results in one sealed bundle. A changed original
hash or exhausted retry budget fails the job with a recoverable action or remediation message and clears staging.

### AC-015: C7 audit: held and pending copies cannot be certified as destroyed

Covers: FR-009, FR-010, FR-012, BR-006, BR-007, NFR-001

Given a three-class plan with verified destruction for an expired operational cohort, required domestic retention
for covered tax books and an unverified backup for the third cohort, when a reviewer evaluates the pass, then
the backup remains pending and the tax books remain under verified Indonesia custody. Once backup evidence
arrives, the certificate distinguishes the verified outcomes and states the next lawful review. A late hold before
irreversible admission blocks destruction and creates a new pending decision rather than rewriting history.

### AC-016: C3 permission: reject unsafe storage and revoke access

Covers: FR-002, FR-008, FR-009, FR-012, BR-006, BR-007, NFR-004

Given a deployment without approved processing or retention location, when generation or transfer is attempted,
then no object is written in that location. Given a secured ready artifact, when the controller revokes approval
or a confirmed request is cancelled, then the server refuses later key releases, revokes grants and queues purge.
The case keeps a redacted incident or cancellation record.

### AC-017: C5 concurrency: repeat disposition and recover from restore

Covers: FR-009, FR-010, FR-011, BR-007, NFR-001

Given an admitted disposal with a response lost after commitment, when the worker retries the same operation,
then it receives the verified result or pending state without destroying another cohort or issuing a second
certificate for the pass. When an old backup is restored, then prior disposal instructions take effect before
serving rows, and no expired archive grants or keys are restored.

## Stories

| Story    | Title                                                                   | Delivers                               | Depends on | Size | Release |
| -------- | ----------------------------------------------------------------------- | -------------------------------------- | ---------- | ---- | ------- |
| ST-34.0  | Contract: exit operations, payloads and permission declarations         | Contract                               | —          | S    | v0.3.0  |
| ST-34.1  | Backend: owner scope, drafts, step-up and queue replay                  | AC-001, AC-002, AC-003, AC-004, AC-005 | ST-34.0    | S    | v0.3.0  |
| ST-34.2  | Backend: verified notice, unit authority and entitlement readiness      | AC-008, AC-009                         | ST-34.0    | S    | v0.3.0  |
| ST-34.3  | Backend: scoped capture, people and roster sources, documents and audit | AC-004, AC-011, AC-013                 | ST-34.0    | S    | v0.3.0  |
| ST-34.4  | Backend: finance books, source reconciliation and external mappings     | AC-006, AC-009, AC-011                 | ST-34.0    | S    | v0.3.0  |
| ST-34.5  | Backend: package dictionary, manifest and encrypted artifact lifecycle  | AC-001, AC-011, AC-014, AC-016         | ST-34.0    | S    | v0.3.0  |
| ST-34.6  | Backend: delivery grants, key release and protected read audit          | AC-003, AC-007, AC-010, AC-016         | ST-34.0    | S    | v0.3.0  |
| ST-34.7  | Backend: class schedules and hold fencing                               | AC-015, AC-016, AC-017                 | ST-34.0    | S    | v0.5.0  |
| ST-34.8  | Backend: certificate chain and evidence access                          | AC-004, AC-007, AC-015, AC-017         | ST-34.0    | S    | v0.5.0  |
| ST-34.9  | Web: request, status, download, verification and certificate screens    | AC-001, AC-003, AC-008, AC-010, AC-012 | ST-34.0    | S    | v0.3.0  |
| ST-34.10 | Backend: owner disposition retries and restore fence                    | AC-015, AC-017                         | ST-34.0    | S    | v0.5.0  |

## Rollout

Start with `importer.exit_export` off. Contract operations and schemas land first. Verify synthetic multi-unit
school and madrasah packages and simulated restore, retention hold, expired artifact and R2 outage in staging.
Enable by approved foundation after recording the signed schedule, transfer review, verified recipient and explicit
release approval. Keep destruction disabled through an operational approval gate until the controller and privacy
owner verify Indonesia custody, backup expiry and evidence handling for that foundation. Disable new requests
without interrupting legal obligations for approved existing cases. On rollback revoke bulk delivery and stop new
destruction admissions, preserve evidence, and reconcile already admitted operations before proceeding with the
controller's authorised recovery workflow. No backfill or change to a source module's ordinary permissions.

## Open Questions

- [BLOCKING] Where will covered Indonesia-resident books and supporting originals be held, and which approved key,
  backup and R2 routes meet the public/private deployment classification and PDP transfer decision? Before enabling
  FR-008 or FR-009 for a foundation, record the approved region, processors, custody and restore evidence. Decides: the data controller of each foundation, with Fariz. By: before the first real export is delivered. Meanwhile ST-34.0 assumes the Singapore R2 bucket of 0002 and records the region on each package.
- [BLOCKING] Who signs the controller authority and archival schedule per foundation, how does it map fiscal and
  JRA triggers to each record class, and who confirms backups, held evidence and final handoff or waiver before
  authorising destruction? Blocks live disposition under FR-009 and FR-010 until agreed. Decides: the data controller of each foundation. By: before the v0.5.0 disposal stories (ST-34.7, ST-34.8, ST-34.10) are enabled. Meanwhile v0.3.0 delivers exports only and disposes of nothing.
- [NON-BLOCKING] Which sample export columns can operators confirm for current Dapodik and ARKAS versions? Start
  with versioned manual reference sheets and stable canonical datasets, and confirm current issuer formats before
  adding any mappings. No automated government submission is required.

## Changes

- 5 December 2026 — Drafted foundation exit, subject portability, reconciled unit archives and verified retention disposition for EP-34.

- 6 December 2026: declared contracts requested by later specs (0003, 0004, 0005, 0006, 0007, 0008, 0009, 0010, 0012, 0013, 0014).

- 6 December 2026: declared contracts requested by later specs (0019, 0020).

- 6 December 2026: renumbered stories ST-21.x to ST-34.x to match epic EP-34.
- 2026-12-07: FR-009 and FR-010 (disposal and deletion certificates) marked v0.5.0 with stories ST-34.7, ST-34.8 and ST-34.10; FR-008 (encrypted delivery) stays in v0.3.0 because the self-serve export cannot be delivered without it ([ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Review fixes). Later modules register their datasets (ADR 0020 Review fixes).
- 2026-12-07: each BLOCKING question names who decides, by when, and what the contract story assumes meanwhile.
- 2026-12-07: Summary for approval added.

# 0009. Audit and privacy

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.1.0
Epics: EP-08
Modules: audit, privacy, apps/frontend/web, apps/frontend/admin
Depends on: 0002 (console, write-once storage, incident runbook, nightly steps), 0003 (actor identity), 0004 (org), 0005 (roles, support access enforcement), 0007 (people, guardian authority for consent)
Integrates with: 0006, 0008 and 0010 (callers of `Record` and `RecordRead`), 0015 (due-soon and incident notices), 0016 (incident register)
Updated: 2026-12-07

## Summary for approval

- **Decides:** every write leaves a hash-chained audit entry per unit, in the same transaction, that nobody can
  update or delete; personal fields keep only the field name. A daily digest of each chain is locked in write-once
  storage and the chain is re-verified every night; a break raises a critical alert. Every read of a child's sensitive
  data is recorded before the response, and no data is returned if the record fails. The principal searches and
  exports the trail and sees chain health. Guardian consent is recorded per child, guardian and purpose against a
  versioned privacy notice. Console staff read a unit only under the unit's time-boxed grant. Breach notices run on
  two independent clocks (24 hours to the foundation, 72 hours to subjects and the institution) with alerts.
- **Leaves to later releases:** the list and search of sensitive reads (FR-013, `listSensitiveReads`, AC-011,
  ST-08.14) and data subject requests (FR-021–FR-023, the request operations, AC-019–AC-021, ST-08.8, ST-08.15) move
  to v0.2.x, not part of v0.1.0 approval; until then reads are still recorded and requests are handled by hand and
  recorded in the incident or support log. The audit and privacy contracts for 0017 to 0026 under Later-release module
  contracts.
- **Assumed defaults a reviewer may strike:** OQ-1 retention waits for an answer and test environments lock 1 day;
  OQ-2 a 72-hour internal target for every request type; OQ-3 seven request types plus `other`; OQ-4 ledger and audit
  entries survive deletion requests; OQ-5 the Pilot's consent purpose is `guardian_email`; OQ-6 consent per unit; OQ-7 and OQ-9
  confirmed with each controller; OQ-8 only records what the later card spec owns.
- **Risks:** the write-once bucket is an infrastructure change that needs approval before ST-08.4, and its lock
  cannot be shortened once set; an audit outage blocks writes and sensitive reads by design; statutory deadlines are
  unconfirmed with counsel (OQ-2).
- **Release split:** every story is v0.1.0 except ST-08.8, ST-08.14 and ST-08.15 (v0.2.x).

## Objective

Every write in Cendekia leaves a tamper-evident record that nobody, Cendekia staff included, can change or delete,
and every read of a child's sensitive data is logged. The principal can search and export the log and see that the
chain is intact. The foundation meets its basic UU PDP duties for the Pilot: a versioned privacy notice, guardian
consent per purpose, data subject requests tracked against a due time, Cendekia support access only with the unit's
time-boxed grant, and breach notice to the foundation within 24 hours. Success: a tamper test (one changed byte in
any entry) is detected by the next nightly verification; every Pilot write operation has an audit entry test; no
Pilot data subject request or foundation breach notice passes its due time unseen.

## Evidence and assumptions

- Evidence: 0002/R13 asks for an append-only activity log including every read of sensitive personal data, which no
  role, including Cendekia staff, can edit or delete; 0001/R13 asks for actor, role, unit, time, source and old → new
  values, hash-chained per unit, with a daily digest in write-once storage.
- Evidence: 0002/R15 asks for a privacy policy, guardian consent records, data subject requests and incident notices,
  each stored with time and actor; 0002/R21 asks that the foundation hears of a personal data breach within 24 hours
  (the Pilot agreement; ROADMAP ST-10.3 says 1×24 hours).
- Evidence: the conventions require an audit entry in the same transaction as every write, and sensitive reads logged
  the same way. Student data is children's specific personal data (spec 0002, Security and privacy).
- Evidence: `modules/audit` and `modules/privacy` are manifests only. Files and backups use object storage in
  Singapore (ADR 0009); the infrastructure has a files bucket and a backup bucket, neither write-once.
- Evidence: guardians have no login during the Pilot (brief; 0002 open question); consent and requests are taken in
  person at the school.
- Assumption: consent is recorded per unit, where the guardian signs. If wrong (the foundation wants one consent for
  all its units): consent moves to a foundation-scoped table read through a contract; operations keep their shape.
- Assumption: the acting role and source (IP, user agent) are in the request context, put there by `auth` (0003) and
  `access` (0005). If wrong: `audit.Entry` gains those fields and every caller passes them.

## Non-Goals

- Statutory interpretation of UU PDP (deadlines, lawful bases, retention): counsel decides; this spec stores what
  staff enter and lists the unknowns as Open Questions.
- The weekly fraud report built from audit and ledger data: spec 0014 (EP-16, 0001/R15).
- The incident response procedure and notice template: spec 0002 (EP-10, ST-10.3). This spec stores the incident and
  its notices.
- Guardian self-service (viewing their consent, filing a request in an app): spec 0025 (v0.4.0).
- Automatic fulfilment of access and portability requests (a generated subject export): spec 0021 (v0.3.0). In the
  Pilot staff fulfil requests by hand and record the outcome.
- A self-service retention editor and automated archive disposal are later work. The Pilot applies the approved schedule through operations.
- Application logs and error reports: ADR 0012 (they never hold personal data).

## Requirements

### Audit trail

- FR-001: When a module records a write, the system shall append an entry in the caller's transaction with actor
  kind, actor subject, role, unit, time, source IP, user agent, action (the permission), target and the old and new values allowed by FR-005.
  (was 0002/R13, 0001/R13; ST-08.1 C1)
- FR-002: When an entry is appended, the system shall give it the next sequence number of its chain and a hash over
  the previous entry's hash and the entry's canonical content (see Behaviour). (ST-08.1 C5)
- FR-003: If the caller's transaction rolls back, then the system shall keep neither the entry nor its sequence number,
  so a chain's sequence has no gaps.
- FR-004: When a tenant transaction records an entry, the system shall put it in the scope unit's chain; when a
  console or system transaction records one, the system shall use the entry's unit, else the platform chain.
- FR-005: When a module appends a change, the system shall allowlist old and new values by audited action and field. For a credential, national personal identifier, contact detail, photo or other personal field, and for any field absent from the allowlist, it shall keep only the field name and that it changed. Apply the rule recursively before hashing or writing, including structured values, free text and evidence references.

- FR-006: When the `audit.digest` step of 0002's nightly `reconcile` job runs (00:30 Asia/Jakarta), the system shall
  write one digest per chain with entries on the previous day to write-once storage under a retention lock, and record
  its object key. (0001/R13)
- FR-007: When the `audit.verify` step runs, after `audit.digest` in the same `reconcile` run, the system shall
  recompute every chain and compare it with its digests.
- FR-008: If verification finds a break, then the system shall record it, raise a critical alert and publish `audit.chain_broken`; a break is a hash mismatch, a sequence gap, or a digest that is missing or differs.
- FR-009: If a digest write fails, then the system shall retry it as a delayed `job.Queue` task every 15 minutes until
  06:00 Asia/Jakarta and then raise a critical alert.

### Sensitive reads

- FR-010: When an operation returns sensitive personal data (BR-002), the system shall record a read entry before the
  response is sent: actor, role, unit, time, source, operation, purpose and up to 200 target IDs. (ST-08.2; was 0002/R13)
- FR-011: If the read entry cannot be recorded, then the system shall answer 503 `audit-unavailable` and return no data.

### Audit viewer

- FR-012: When a principal searches audit entries, the system shall return the unit's matches newest first, filtered by period, actor, action, target type or target. (ST-08.1 C11)
- FR-013: (Release v0.2.x) When a principal searches the unit's read entries by period, actor or target, the system shall return the
  matches, newest first.
- FR-014: When a principal requests an export of entries for at most 366 days, the system shall build a CSV file as a
  job, record the export as a sensitive read and return a link valid 15 minutes. (ST-08.1 C11)
- FR-015: When a principal opens the chain status, the system shall return the last verification time, the last
  digest day and every unresolved break of the unit's chain.

### Privacy notice and consent

- FR-016: When console staff publish a privacy notice version for a foundation, the system shall store it unchanged
  beside every earlier version and make it current from its effective date. (ST-08.3 C1; was 0002/R15)
- FR-017: When a unit member asks for the current notice, the system shall return the version in effect today for the
  unit's foundation, as JSON or as a printable PDF.
- FR-018: When console staff create a consent purpose for a foundation, the system shall store it; a purpose is
  deactivated, never deleted.
- FR-019: When an operator records a consent decision, the system shall append the child, guardian, authority version, purpose, decision (`given`, `refused` or `withdrawn`), notice version, evidence, decision date and applicable controller and processor role references. For `given`, require an active purpose and verified authority for the specified child on the decision date and at recording. A withdrawal by the identified guardian of the original decision can be recorded after authority or purpose expires.

- FR-020: When a module checks consent for a child, guardian and purpose in the request unit, the system shall permit that consent-based processing only if the latest decision for that tuple is `given`, the purpose remains active and the referenced authority version still applies. On withdrawal, expiry, revocation or replacement of authority, the system shall stop new consent-based processing and suppress queued optional sends before delivery. Preserve the earlier decisions for accountability and retain data only under a separate applicable basis or hold.

### Data subject requests (Release v0.2.x, not part of v0.1.0 approval)

Until these ship, staff handle a request by hand and record it as a support ticket (0002) without personal data.

- FR-021: When an operator records a data subject request, the system shall store the subject, the requester's
  relation, the type, the received time and how identity was checked, and set the due time to received time plus the
  type's response period. (ST-08.3 C1; was 0002/R15)
- FR-022: When staff move a request between states, the system shall allow only the transitions in Behaviour and
  record actor, time and note; refusing needs the principal and a reason.
- FR-023: When the `privacy.requests_due` step of 0002's nightly `reconcile` job runs, the system shall publish
  `privacy.request_due_soon` for each open request due within 48 hours or overdue.

### Support access

- FR-024: When console staff read sensitive data about a child under a grant from [0005](0005-roles-and-permissions.md) FR-021–FR-023, the system shall log the read with purpose `support`.
- FR-025: When `access.support_grant_created` or `access.support_grant_revoked` is consumed, the system shall keep the
  grant's ID, level and interval so each `support` read entry names the grant it ran under.
- FR-026: If console staff call a tenant operation of a unit with no grant covering now, then the system shall refuse
  it with 403 `no-membership` (enforced by `access`, 0005).

### Breach notice

- FR-027: When Cendekia becomes aware of a suspected personal-data breach, the system shall create one processor escalation to the affected foundation due at awareness plus 24 hours. When the controller records awareness of a personal-data protection failure, the system shall create required written notices to affected subjects (through their verified representatives for children) and the statutory institution, both due at controller awareness plus 72 elapsed hours. The two clocks run independently.

- FR-028: If any required notice is incomplete four elapsed hours before it is due, then the system shall alert the responsible controller or the Cendekia duty officer, as applicable, and alert again when overdue. A partial delivery leaves the notice incomplete.

- FR-029: When the controller records a written notice, the system shall require the data categories exposed, when and how exposure occurred, mitigation and recovery measures, channel, dispatch time and delivery evidence covering each required recipient. When public notice applies, the system shall add it to the required set. The system shall preserve the statutory due time on edits and refuse closing an incident while a mandatory notice remains incomplete.

- FR-030: When a foundation onboards or changes archival obligations, the system shall retain the approved versioned retention and export schedule alongside the deployment evidence in 0002. When a record reaches disposal eligibility or the unit offboards, the custodians shall apply the recorded schedule and holds, record export or transfer evidence and audit disposal. Expiry of a generated link or copy shall leave the authoritative record available under its own schedule.

### User experience

- UX-001: The audit screen (principal) filters by date range, staff member, action and record; each row reads like
  "Bu Siti (Bendahara) mengubah Batas penarikan dari Rp200.000 menjadi Rp300.000 · 12 Jan 2027 09.14 WIB"; secret
  fields read "diubah"; no match shows "Tidak ada catatan untuk filter ini."
- UX-002: The chain status shows "Catatan audit utuh. Terakhir diperiksa 12 Jan 2027 01.03 WIB." or, with a break,
  "Ditemukan ketidaksesuaian pada catatan audit. Tim Cendekia sudah diberi tahu." with the break's date.
- UX-003: The consent form shows the purposes, the notice version the guardian read, the decision and the evidence
  (photo of the signed form or "disaksikan langsung"), and refuses to save without evidence.
- UX-004: The request list sorts by due time and labels each "Jatuh tempo dalam 5 jam" or "Terlambat 2 jam" in text,
  not only colour.
- UX-005: The audit screen marks reads made under a support grant "Akses dukungan Cendekia" with the grant's end time;
  the grant screen itself is 0005 UX-003.
- UX-006: The console incident screen lists each notice with recipient, due time and a countdown; marking one sent
  asks for the channel and a summary.

## Business Rules

- BR-001: Audit entries, read entries, digests, chain breaks, notice versions and consent decisions are append-only.
  The application role cannot update or delete them; audit entries are inserted only through the chain function. (0002/R13)
- BR-002: Sensitive personal data, whose reads are logged: a student's or guardian's detail record (NISN, NIK, birth
  date, address, phone, email), a named student's savings balance or movements, any export holding personal data,
  audit and read entries themselves, and data subject request details.
- BR-003: Console staff read a unit's personal data only under an unexpired grant from that unit's principal.
- BR-004: The processor’s 24-hour target and the controller’s 72-hour written notice deadline are separate. Reclassification, retries and edits preserve the recorded awareness times.
- BR-005: A consent decision is recorded only with evidence; staff cannot record one for a guardian without it.
- BR-006: Fulfilling a deletion request never deletes ledger or audit entries.
- BR-007: An incident record and its notice summaries hold no personal data: counts and categories only.

## Quality Requirements

- NFR-001: Appending an entry adds at most 10 ms p95 to the caller's transaction at 20 writes per second in one unit
  (set by: this spec, from the Pilot's busiest hour of collective deposits, about 1,000 lines per unit; spec 0030
  re-measures).
- NFR-002: The digest of day D is in write-once storage by 06:00 Asia/Jakarta on D+1 (set by: this spec).
- NFR-003: Retention of audit entries, read entries and digest locks: threshold: unset (Open Question); every environment reads it from configuration, and staging uses 1 day.
- NFR-004: The first page of audit entries returns within 2 s p95 for a unit with 1,000,000 entries (set by: this spec,
  the conventions' 2-second budget for synchronous work).
- NFR-005: An export of 366 days with 1,000,000 entries finishes within 5 minutes (set by: this spec).

## Contract

Base paths `/api/v1/audit` and `/api/v1/privacy`. Tenant operations take `X-Unit-ID`; console operations need
`console_staff` and run in the console scope (spec 0006, Module contracts).

### Operations (`audit`)

| Operation                  | Method and path             | Permission                  | Idempotency | Success | Errors (codes)       | Covers         |
| -------------------------- | --------------------------- | --------------------------- | ----------- | ------- | -------------------- | -------------- |
| `listAuditEntries`         | `GET /entries`              | `audit.entry.read`          | —           | 200     | `invalid-date-range` | FR-012, UX-001 |
| `getAuditEntry`            | `GET /entries/{entryId}`    | `audit.entry.read`          | —           | 200     | —                    | FR-001, FR-005 |
| `listSensitiveReads`       | `GET /reads`                | `audit.sensitive_read.read` | —           | 200     | `invalid-date-range` | FR-013         |
| `createAuditExport`        | `POST /exports`             | `audit.entry.export`        | key         | 202     | `period-too-long`    | FR-014         |
| `getAuditExport`           | `GET /exports/{exportId}`   | `audit.entry.export`        | —           | 200     | —                    | FR-014         |
| `getAuditChainStatus`      | `GET /chain-status`         | `audit.entry.read`          | —           | 200     | —                    | FR-015, UX-002 |
| `listPlatformAuditEntries` | `GET /console/entries`      | `audit.platform_entry.read` | —           | 200     | `invalid-date-range` | FR-004         |
| `listChainBreaks`          | `GET /console/chain-breaks` | `audit.platform_entry.read` | —           | 200     | —                    | FR-008         |

`listSensitiveReads` is Release v0.2.x (FR-013). Roles: `audit.entry.read` principal and foundation board (read-only membership); `audit.sensitive_read.read` and
`audit.entry.export` principal; console permissions `console_staff` only. Every successful call to an audit
read operation is itself a sensitive read (BR-002).

| List                       | Filters                                                                 | Order                 | Default / max |
| -------------------------- | ----------------------------------------------------------------------- | --------------------- | ------------- |
| `listAuditEntries`         | `from`, `to` (date), `actorSubject`, `action`, `targetType`, `targetId` | `seq desc`            | 50 / 200      |
| `listSensitiveReads`       | `from`, `to`, `actorSubject`, `targetId`                                | `occurredAt desc, id` | 50 / 200      |
| `listPlatformAuditEntries` | `from`, `to`, `actorSubject`, `action`, `unitId`                        | `seq desc`            | 50 / 200      |
| `listChainBreaks`          | `unitId`, `resolved` (boolean)                                          | `detectedAt desc, id` | 50 / 200      |

### Operations (`privacy`)

| Operation                    | Method and path                                             | Permission                | Idempotency | Success | Errors (codes)                                                                                                | Covers                 |
| ---------------------------- | ----------------------------------------------------------- | ------------------------- | ----------- | ------- | ------------------------------------------------------------------------------------------------------------- | ---------------------- |
| `getCurrentPrivacyNotice`    | `GET /notices/current`                                      | `privacy.notice.read`     | —           | 200     | `no-notice`                                                                                                   | FR-017                 |
| `listConsentPurposes`        | `GET /consent-purposes`                                     | `privacy.consent.read`    | —           | 200     | —                                                                                                             | FR-018                 |
| `listConsentDecisions`       | `GET /consent-decisions`                                    | `privacy.consent.read`    | —           | 200     | —                                                                                                             | FR-019, FR-020         |
| `createConsentDecision`      | `POST /consent-decisions`                                   | `privacy.consent.record`  | key         | 201     | `purpose-inactive`, `notice-not-current`, `evidence-required`, `guardian-not-found`, `authority-not-verified` | FR-019, BR-005, UX-003 |
| `listDataSubjectRequests`    | `GET /data-subject-requests`                                | `privacy.request.read`    | —           | 200     | —                                                                                                             | FR-021, UX-004         |
| `createDataSubjectRequest`   | `POST /data-subject-requests`                               | `privacy.request.create`  | key         | 201     | `subject-not-found`                                                                                           | FR-021                 |
| `getDataSubjectRequest`      | `GET /data-subject-requests/{requestId}`                    | `privacy.request.read`    | —           | 200     | —                                                                                                             | FR-021                 |
| `startDataSubjectRequest`    | `POST /data-subject-requests/{requestId}/start`             | `privacy.request.update`  | —           | 200     | `invalid-transition`                                                                                          | FR-022                 |
| `completeDataSubjectRequest` | `POST /data-subject-requests/{requestId}/complete`          | `privacy.request.update`  | —           | 200     | `invalid-transition`                                                                                          | FR-022                 |
| `refuseDataSubjectRequest`   | `POST /data-subject-requests/{requestId}/refuse`            | `privacy.request.refuse`  | —           | 200     | `invalid-transition`                                                                                          | FR-022                 |
| `listPrivacyNotices`         | `GET /console/foundations/{foundationId}/notices`           | `privacy.notice.manage`   | —           | 200     | —                                                                                                             | FR-016                 |
| `createPrivacyNotice`        | `POST /console/foundations/{foundationId}/notices`          | `privacy.notice.manage`   | key         | 201     | `effective-date-passed`, `foundation-not-found`                                                               | FR-016                 |
| `createConsentPurpose`       | `POST /console/foundations/{foundationId}/consent-purposes` | `privacy.purpose.manage`  | key         | 201     | `purpose-code-taken`                                                                                          | FR-018                 |
| `deactivateConsentPurpose`   | `POST /console/consent-purposes/{purposeId}/deactivate`     | `privacy.purpose.manage`  | —           | 200     | `already-inactive`                                                                                            | FR-018                 |
| `listIncidents`              | `GET /console/incidents`                                    | `privacy.incident.manage` | —           | 200     | —                                                                                                             | FR-027, UX-006         |
| `createIncident`             | `POST /console/incidents`                                   | `privacy.incident.manage` | key         | 201     | `detected-in-future`                                                                                          | FR-027, BR-007         |
| `updateIncident`             | `PATCH /console/incidents/{incidentId}`                     | `privacy.incident.manage` | If-Match    | 200     | `invalid-transition`                                                                                          | FR-027                 |
| `createIncidentNotice`       | `POST /console/incidents/{incidentId}/notices`              | `privacy.incident.manage` | key         | 201     | —                                                                                                             | FR-029                 |
| `markIncidentNoticeSent`     | `POST /console/incident-notices/{noticeId}/send`            | `privacy.incident.manage` | —           | 200     | `already-sent`                                                                                                | FR-028, FR-029, UX-006 |

The six data subject request operations are Release v0.2.x. Roles: `privacy.notice.read` every school role; `privacy.consent.read`, `privacy.consent.record`,
`privacy.request.read`, `privacy.request.create`, `privacy.request.update` operator and principal;
`privacy.request.refuse` principal; `*.manage` `console_staff` only.
`getCurrentPrivacyNotice` answers `application/pdf` when asked with `Accept: application/pdf`.

| List                      | Filters                                                             | Order                 | Default / max |
| ------------------------- | ------------------------------------------------------------------- | --------------------- | ------------- |
| `listConsentPurposes`     | `active` (boolean)                                                  | `code`                | 100 / 200     |
| `listConsentDecisions`    | `studentId`, `guardianId`, `purposeId`, `latestOnly` (default true) | `recordedAt desc, id` | 50 / 200      |
| `listDataSubjectRequests` | `status`, `dueBefore` (date-time)                                   | `dueAt, id`           | 50 / 200      |
| `listPrivacyNotices`      | —                                                                   | `version desc`        | 50 / 200      |
| `listIncidents`           | `status`                                                            | `detectedAt desc, id` | 50 / 200      |

### Schemas

```yaml
components:
  schemas:
    Text500: { type: string, maxLength: 500, pattern: '^[^\x00-\x1f]*$' }
    Cursor: { type: string, maxLength: 200, pattern: "^[A-Za-z0-9_-]+$" }
    ActorKind: { type: string, enum: [staff, console, system, guardian_pin] }

    AuditChange:
      type: object
      additionalProperties: false
      required: [field, secret]
      properties:
        field: { type: string, maxLength: 100, pattern: "^[a-zA-Z][a-zA-Z0-9_.\\[\\]]*$" }
        secret:
          {
            type: boolean,
            description: True means the value is never stored; old and new are absent.,
          }
        old: { description: JSON value before; absent on create. }
        new: { description: JSON value after; absent on archive or removal. }
    AuditEntry:
      type: object
      additionalProperties: false
      required: [id, seq, occurredAt, actorKind, action, targetType, changes, hash]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        seq: { type: integer, format: int64, minimum: 1 }
        occurredAt: { type: string, format: date-time }
        actorKind: { $ref: "#/components/schemas/ActorKind" }
        actorSubject: { type: string, maxLength: 100, pattern: '^[^\x00-\x1f]*$' }
        actorName:
          {
            type: string,
            maxLength: 200,
            pattern: '^[^\x00-\x1f]*$',
            description: Resolved at read time,
            not stored.,
          }
        role: { type: string, maxLength: 50, pattern: "^[a-z_]+$" }
        sourceIp: { type: string, maxLength: 45 }
        userAgent: { type: string, maxLength: 300, pattern: '^[^\x00-\x1f]*$' }
        action:
          {
            type: string,
            maxLength: 100,
            pattern: "^[a-z][a-z0-9_]*(\\.[a-z][a-z0-9_]*){2}$",
            examples: [finance.deposit.create],
          }
        targetType:
          {
            type: string,
            maxLength: 60,
            pattern: "^[a-z][a-z0-9_]*\\.[a-z][a-z0-9_]*$",
            examples: [finance.deposit],
          }
        targetId: { type: string, format: uuid, maxLength: 36 }
        changes: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/AuditChange" } }
        note: { $ref: "#/components/schemas/Text500" }
        unitId: { type: string, format: uuid, maxLength: 36, description: Console lists only. }
        hash: { type: string, pattern: "^[0-9a-f]{64}$" }
    AuditEntryList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/AuditEntry" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    SensitiveRead:
      type: object
      additionalProperties: false
      required: [id, occurredAt, actorKind, operation, purpose, targetType, targetCount]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        occurredAt: { type: string, format: date-time }
        actorKind: { $ref: "#/components/schemas/ActorKind" }
        actorSubject: { type: string, maxLength: 100, pattern: '^[^\x00-\x1f]*$' }
        actorName: { type: string, maxLength: 200, pattern: '^[^\x00-\x1f]*$' }
        role: { type: string, maxLength: 50, pattern: "^[a-z_]+$" }
        sourceIp: { type: string, maxLength: 45 }
        operation:
          { type: string, maxLength: 80, pattern: "^[a-z][A-Za-z0-9]*$", examples: [getStudent] }
        purpose: { type: string, enum: [view, export, print, support] }
        targetType: { type: string, maxLength: 60, pattern: "^[a-z][a-z0-9_]*\\.[a-z][a-z0-9_]*$" }
        targetCount: { type: integer, format: int32, minimum: 0, maximum: 1000000 }
        targetIds: { type: array, maxItems: 200, items: { type: string, format: uuid } }
    SensitiveReadList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/SensitiveRead" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    AuditExportCreate:
      type: object
      additionalProperties: false
      required: [from, to]
      properties:
        from: { type: string, format: date }
        to: { type: string, format: date, description: Inclusive; at most 366 days after from. }
        action: { type: string, maxLength: 100, pattern: "^[a-z][a-z0-9_.]*$" }
        actorSubject: { type: string, maxLength: 100, pattern: '^[^\x00-\x1f]*$' }
    AuditExport:
      type: object
      additionalProperties: false
      required: [id, status, progress, createdAt]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        status: { type: string, enum: [queued, running, succeeded, failed] }
        progress: { type: integer, format: int32, minimum: 0, maximum: 100 }
        resultUrl:
          {
            type: string,
            format: uri,
            maxLength: 2000,
            description: Present when succeeded; expires after 15 minutes.,
          }
        createdAt: { type: string, format: date-time }
    ChainBreak:
      type: object
      additionalProperties: false
      required: [id, unitId, kind, detectedAt, resolved]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        unitId: { type: string, format: uuid, maxLength: 36 }
        kind: { type: string, enum: [hash_mismatch, sequence_gap, digest_missing, digest_mismatch] }
        seq: { type: integer, format: int64, minimum: 1 }
        day: { type: string, format: date }
        detectedAt: { type: string, format: date-time }
        resolved: { type: boolean }
    ChainBreakList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/ChainBreak" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    ChainStatus:
      type: object
      additionalProperties: false
      required: [entryCount, breaks]
      properties:
        entryCount: { type: integer, format: int64, minimum: 0 }
        lastVerifiedAt: { type: string, format: date-time }
        lastDigestDay: { type: string, format: date }
        breaks:
          {
            type: array,
            maxItems: 20,
            items: { $ref: "#/components/schemas/ChainBreak" },
            description: Unresolved only,
            newest 20.,
          }

    PrivacyNotice:
      type: object
      additionalProperties: false
      required: [id, foundationId, version, effectiveFrom, title, body, publishedAt]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        foundationId: { type: string, format: uuid, maxLength: 36 }
        version: { type: integer, format: int32, minimum: 1 }
        effectiveFrom: { type: string, format: date }
        title: { type: string, minLength: 3, maxLength: 200, pattern: '^[^\x00-\x1f]*$' }
        body:
          {
            type: string,
            minLength: 100,
            maxLength: 50000,
            pattern: '^[^\x00-\x08\x0b\x0c\x0e-\x1f]*$',
            description: Plain text; blank lines separate paragraphs.,
          }
        publishedAt: { type: string, format: date-time }
    PrivacyNoticeList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/PrivacyNotice" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    PrivacyNoticeCreate:
      type: object
      additionalProperties: false
      required: [effectiveFrom, title, body]
      properties:
        effectiveFrom: { type: string, format: date, description: Today or later. }
        title: { type: string, minLength: 3, maxLength: 200, pattern: '^[^\x00-\x1f]*$' }
        body:
          {
            type: string,
            minLength: 100,
            maxLength: 50000,
            pattern: '^[^\x00-\x08\x0b\x0c\x0e-\x1f]*$',
          }

    ConsentPurpose:
      type: object
      additionalProperties: false
      required: [id, code, title, description, active]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        code:
          {
            type: string,
            pattern: "^[a-z][a-z0-9_]{2,40}$",
            maxLength: 41,
            examples: [guardian_email],
          }
        title: { type: string, minLength: 3, maxLength: 120, pattern: '^[^\x00-\x1f]*$' }
        description:
          {
            type: string,
            minLength: 10,
            maxLength: 1000,
            pattern: '^[^\x00-\x08\x0b\x0c\x0e-\x1f]*$',
          }
        active: { type: boolean }
    ConsentPurposeList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          { type: array, maxItems: 200, items: { $ref: "#/components/schemas/ConsentPurpose" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    ConsentPurposeCreate:
      type: object
      additionalProperties: false
      required: [code, title, description]
      properties:
        code: { type: string, pattern: "^[a-z][a-z0-9_]{2,40}$", maxLength: 41 }
        title: { type: string, minLength: 3, maxLength: 120, pattern: '^[^\x00-\x1f]*$' }
        description:
          {
            type: string,
            minLength: 10,
            maxLength: 1000,
            pattern: '^[^\x00-\x08\x0b\x0c\x0e-\x1f]*$',
          }
    ConsentDecision:
      type: object
      additionalProperties: false
      required:
        [
          id,
          studentId,
          guardianId,
          authorityId,
          purposeId,
          decision,
          noticeId,
          evidence,
          decidedOn,
          recordedAt,
        ]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        studentId: { type: string, format: uuid }
        authorityId: { type: string, format: uuid }
        guardianId: { type: string, format: uuid, maxLength: 36 }
        purposeId: { type: string, format: uuid, maxLength: 36 }
        decision: { type: string, enum: [given, refused, withdrawn] }
        noticeId: { type: string, format: uuid, maxLength: 36 }
        evidence: { type: string, enum: [signed_form, witnessed_in_person] }
        uploadId: { type: string, format: uuid, maxLength: 36 }
        decidedOn: { type: string, format: date }
        recordedAt: { type: string, format: date-time }
    ConsentDecisionList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          { type: array, maxItems: 200, items: { $ref: "#/components/schemas/ConsentDecision" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    ConsentDecisionCreate:
      type: object
      additionalProperties: false
      required:
        [studentId, guardianId, authorityId, purposeId, decision, noticeId, evidence, decidedOn]
      properties:
        studentId: { type: string, format: uuid }
        authorityId: { type: string, format: uuid }
        guardianId: { type: string, format: uuid, maxLength: 36 }
        purposeId: { type: string, format: uuid, maxLength: 36 }
        decision: { type: string, enum: [given, refused, withdrawn] }
        noticeId:
          {
            type: string,
            format: uuid,
            maxLength: 36,
            description: Must be the version in effect on decidedOn.,
          }
        evidence: { type: string, enum: [signed_form, witnessed_in_person] }
        uploadId:
          {
            type: string,
            format: uuid,
            maxLength: 36,
            description: Required when evidence is signed_form; JPEG,
            PNG up to 1 MiB (0004).,
          }
        decidedOn:
          { type: string, format: date, description: Not in the future, at most 30 days ago. }

    DataSubjectRequest:
      type: object
      additionalProperties: false
      required:
        [
          id,
          subjectType,
          subjectId,
          requesterRelation,
          type,
          identityCheck,
          receivedAt,
          dueAt,
          status,
          version,
        ]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        subjectType: { type: string, enum: [student, guardian, staff] }
        subjectId: { type: string, format: uuid, maxLength: 36 }
        requesterRelation: { type: string, enum: [self, guardian_of_student, legal_representative] }
        type:
          {
            type: string,
            enum: [access, correction, deletion, restriction, portability, objection, other],
          }
        identityCheck: { type: string, enum: [identity_card_seen, known_guardian_in_person, other] }
        description: { type: string, maxLength: 2000, pattern: '^[^\x00-\x08\x0b\x0c\x0e-\x1f]*$' }
        receivedAt: { type: string, format: date-time }
        dueAt: { type: string, format: date-time }
        status: { type: string, enum: [received, in_progress, completed, refused] }
        outcome: { type: string, maxLength: 2000, pattern: '^[^\x00-\x08\x0b\x0c\x0e-\x1f]*$' }
        closedAt: { type: string, format: date-time }
        version: { type: integer, format: int32, minimum: 1 }
    DataSubjectRequestList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          { type: array, maxItems: 200, items: { $ref: "#/components/schemas/DataSubjectRequest" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    DataSubjectRequestCreate:
      type: object
      additionalProperties: false
      required: [subjectType, subjectId, requesterRelation, type, identityCheck, receivedAt]
      properties:
        subjectType: { type: string, enum: [student, guardian, staff] }
        subjectId: { type: string, format: uuid, maxLength: 36 }
        requesterRelation: { type: string, enum: [self, guardian_of_student, legal_representative] }
        type:
          {
            type: string,
            enum: [access, correction, deletion, restriction, portability, objection, other],
          }
        identityCheck: { type: string, enum: [identity_card_seen, known_guardian_in_person, other] }
        description: { type: string, maxLength: 2000, pattern: '^[^\x00-\x08\x0b\x0c\x0e-\x1f]*$' }
        receivedAt:
          { type: string, format: date-time, description: Not in the future, at most 7 days ago. }
    DataSubjectRequestTransition:
      type: object
      additionalProperties: false
      required: [note]
      properties:
        note:
          {
            type: string,
            minLength: 3,
            maxLength: 2000,
            pattern: '^[^\x00-\x08\x0b\x0c\x0e-\x1f]*$',
            description: The outcome on complete,
            the reason on refuse.,
          }

    SupportAccessGrant:
      type: object
      additionalProperties: false
      required: [id, reason, startsAt, endsAt, grantedBy, active]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        reason: { type: string, minLength: 3, maxLength: 500, pattern: '^[^\x00-\x1f]*$' }
        startsAt: { type: string, format: date-time }
        endsAt: { type: string, format: date-time }
        grantedBy: { type: string, maxLength: 100, pattern: '^[^\x00-\x1f]*$' }
        revokedAt: { type: string, format: date-time }
        active: { type: boolean }
    SupportAccessGrantList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          { type: array, maxItems: 200, items: { $ref: "#/components/schemas/SupportAccessGrant" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    SupportAccessGrantCreate:
      type: object
      additionalProperties: false
      required: [reason, hours]
      properties:
        reason: { type: string, minLength: 3, maxLength: 500, pattern: '^[^\x00-\x1f]*$' }
        hours: { type: integer, format: int32, minimum: 1, maximum: 72 }

    Incident:
      type: object
      additionalProperties: false
      required: [id, foundationId, unitIds, detectedAt, severity, summary, status, notices, version]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        foundationId: { type: string, format: uuid, maxLength: 36 }
        unitIds: { type: array, minItems: 1, maxItems: 50, items: { type: string, format: uuid } }
        detectedAt: { type: string, format: date-time }
        severity: { type: string, enum: [critical, major, minor] }
        summary:
          {
            type: string,
            minLength: 10,
            maxLength: 2000,
            pattern: '^[^\x00-\x08\x0b\x0c\x0e-\x1f]*$',
            description: No personal data (BR-007).,
          }
        processorAwareAt:
          {
            type: string,
            format: date-time,
            description: Cendekia awareness of a suspected breach.,
          }
        controllerAwareAt:
          {
            type: string,
            format: date-time,
            description: Controller awareness of a personal-data protection failure.,
          }
        publicNoticeRequired: { type: boolean }
        affectedSubjectCount: { type: integer, format: int32, minimum: 0, maximum: 10000000 }
        status: { type: string, enum: [open, contained, closed] }
        notices:
          { type: array, maxItems: 20, items: { $ref: "#/components/schemas/IncidentNotice" } }
        version: { type: integer, format: int32, minimum: 1 }
    IncidentList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/Incident" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    IncidentCreate:
      type: object
      additionalProperties: false
      required: [foundationId, unitIds, detectedAt, severity, summary]
      properties:
        foundationId: { type: string, format: uuid, maxLength: 36 }
        unitIds:
          {
            type: array,
            minItems: 1,
            maxItems: 50,
            uniqueItems: true,
            items: { type: string, format: uuid },
          }
        detectedAt: { type: string, format: date-time }
        severity: { type: string, enum: [critical, major, minor] }
        summary:
          {
            type: string,
            minLength: 10,
            maxLength: 2000,
            pattern: '^[^\x00-\x08\x0b\x0c\x0e-\x1f]*$',
          }
        processorAwareAt:
          {
            type: string,
            format: date-time,
            description: Cendekia awareness of a suspected breach.,
          }
        controllerAwareAt:
          {
            type: string,
            format: date-time,
            description: Controller awareness of a personal-data protection failure.,
          }
        publicNoticeRequired: { type: boolean }
        affectedSubjectCount: { type: integer, format: int32, minimum: 0, maximum: 10000000 }
    IncidentUpdate:
      type: object
      additionalProperties: false
      minProperties: 1
      properties:
        severity: { type: string, enum: [critical, major, minor] }
        summary:
          {
            type: string,
            minLength: 10,
            maxLength: 2000,
            pattern: '^[^\x00-\x08\x0b\x0c\x0e-\x1f]*$',
          }
        processorAwareAt:
          {
            type: string,
            format: date-time,
            description: Cendekia awareness of a suspected breach.,
          }
        controllerAwareAt:
          {
            type: string,
            format: date-time,
            description: Controller awareness of a personal-data protection failure.,
          }
        publicNoticeRequired: { type: boolean }
        affectedSubjectCount: { type: integer, format: int32, minimum: 0, maximum: 10000000 }
        status: { type: string, enum: [contained, closed] }
    IncidentNotice:
      type: object
      additionalProperties: false
      required: [id, recipient, dueAt, status]
      properties:
        id: { type: string, format: uuid }
        recipient: { type: string, enum: [foundation, data_subjects, authority, public] }
        dueAt: { type: string, format: date-time }
        status: { type: string, enum: [pending, partial, sent] }
        sentAt: { type: string, format: date-time }
        channel: { type: string, enum: [email, letter, statutory_portal, public_notice] }
        evidenceRef: { type: string, format: uuid }
    IncidentNoticeCreate:
      type: object
      additionalProperties: false
      required: [recipient]
      properties:
        recipient: { type: string, enum: [public] }
    IncidentNoticeSend:
      type: object
      additionalProperties: false
      required:
        [
          channel,
          sentAt,
          exposureCategories,
          exposureTimingAndMethod,
          mitigationAndRecovery,
          evidenceRef,
          complete,
        ]
      properties:
        channel: { type: string, enum: [email, letter, statutory_portal, public_notice] }
        sentAt: { type: string, format: date-time }
        exposureCategories: { type: string, minLength: 1, maxLength: 2000 }
        exposureTimingAndMethod: { type: string, minLength: 1, maxLength: 2000 }
        mitigationAndRecovery: { type: string, minLength: 1, maxLength: 2000 }
        evidenceRef:
          {
            type: string,
            format: uuid,
            description: Restricted written dispatch and receipt manifest.,
          }
        complete:
          {
            type: boolean,
            description: Every required recipient for this notice has dispatch evidence.,
          }
```

### Errors

| Code                     | Status | Title (shown to users)                                       | When                                                                   |
| ------------------------ | ------ | ------------------------------------------------------------ | ---------------------------------------------------------------------- |
| `audit-unavailable`      | 503    | Data belum bisa ditampilkan. Coba lagi sebentar lagi.        | FR-011                                                                 |
| `invalid-date-range`     | 422    | Tanggal akhir harus sama dengan atau sesudah tanggal awal    | `to` before `from`                                                     |
| `period-too-long`        | 422    | Periode ekspor paling lama 366 hari                          | FR-014                                                                 |
| `no-notice`              | 404    | Pemberitahuan privasi belum diterbitkan                      | No notice in effect for the foundation                                 |
| `authority-not-verified` | 422    | Kewenangan wali belum terverifikasi                          | Consent relies on unverified or expired authority (FR-019).            |
| `purpose-inactive`       | 422    | Tujuan persetujuan ini sudah tidak aktif                     | FR-019, FR-020                                                         |
| `notice-not-current`     | 422    | Versi pemberitahuan privasi tidak sesuai tanggal persetujuan | `noticeId` not in effect on `decidedOn`                                |
| `evidence-required`      | 422    | Lampirkan foto formulir yang ditandatangani                  | `signed_form` without `uploadId` (BR-005)                              |
| `guardian-not-found`     | 422    | Wali tidak ditemukan                                         | Unknown guardian, or not linked to a student of the unit               |
| `subject-not-found`      | 422    | Data orang yang dimaksud tidak ditemukan                     | Unknown subject in the unit                                            |
| `invalid-transition`     | 409    | Status permintaan tidak bisa diubah ke langkah ini           | FR-022; incident status going backwards                                |
| `grant-active`           | 409    | Masih ada akses dukungan yang aktif                          | A second grant while one is active                                     |
| `grant-ended`            | 409    | Akses dukungan ini sudah berakhir                            | Revoking an expired or revoked grant                                   |
| `effective-date-passed`  | 422    | Tanggal berlaku tidak boleh sebelum hari ini                 | Notice effective date in the past                                      |
| `foundation-not-found`   | 422    | Yayasan tidak ditemukan                                      | Unknown foundation                                                     |
| `purpose-code-taken`     | 409    | Kode tujuan ini sudah dipakai                                | Duplicate code in the foundation                                       |
| `already-inactive`       | 409    | Tujuan ini sudah tidak aktif                                 | Second deactivation                                                    |
| `detected-in-future`     | 422    | Waktu ditemukan tidak boleh di masa depan                    | Detection or awareness time after now                                  |
| `already-sent`           | 409    | Pemberitahuan ini sudah dicatat terkirim                     | `markIncidentNoticeSent` after full written delivery has been recorded |

### Events

| Event                      | Published when                        | Payload            | Consumers                               |
| -------------------------- | ------------------------------------- | ------------------ | --------------------------------------- |
| `audit.chain_broken`       | Verification records a break (FR-008) | `ChainBrokenV1`    | `notify` (0015): console alert          |
| `privacy.request_due_soon` | FR-023                                | `RequestDueSoonV1` | `notify` (0015): principal and operator |

```yaml
components:
  schemas:
    ChainBrokenV1:
      type: object
      required: [unit_id, break_id, kind, detected_at]
      properties:
        unit_id: { type: string, format: uuid, description: The nil UUID for the platform chain. }
        break_id: { type: string, format: uuid }
        kind: { type: string, enum: [hash_mismatch, sequence_gap, digest_missing, digest_mismatch] }
        seq: { type: integer, format: int64 }
        detected_at: { type: string, format: date-time }
    RequestDueSoonV1:
      type: object
      required: [unit_id, request_id, due_at, overdue]
      properties:
        unit_id: { type: string, format: uuid }
        request_id: { type: string, format: uuid }
        due_at: { type: string, format: date-time }
        overdue: { type: boolean }
```

Consumed with `event.Once`: `access.support_grant_created` and `access.support_grant_revoked` (0005, FR-025). These events maintain audit references. Access checks the live grant on each request.

### Module contracts

`modules/audit/contract.go`:

```go
package audit

// PlatformChain is the chain for entries with no unit (agreements, global flags, foundations).
var PlatformChain = value.ID{} // the nil UUID

type Change struct {
	Field    string          // JSON field name, e.g. "endsOn" or "lines[3].amount"
	Old, New json.RawMessage // nil when absent
	Secret   bool            // Force omission. Record also applies the central action-and-field allowlist (FR-005).
}

type Entry struct {
	Unit       *org.UnitID // console and system transactions only; ignored in a tenant scope (FR-004)
	Action     string      // the operation's permission, e.g. "finance.deposit.create"
	TargetType string      // module.resource, e.g. "finance.deposit"
	TargetID   value.ID
	Changes    []Change
	Note       string // at most 500 characters, no personal data
}

type Read struct {
	Operation  string     // operationId, e.g. "getStudent"
	Purpose    string     // view, export, print, support
	TargetType string
	TargetIDs  []value.ID // first 200 kept; the count is always kept
	SupportGrantID *value.ID // set from the access resolver for support reads
	TargetCount int32
}

type Service interface {
	// Record appends e in tx, the caller's own transaction. Actor kind, subject, role, IP and user agent come from
	// ctx (tenancy.ActorFrom). It returns an error, never panics; the caller fails its write on error.
	Record(ctx context.Context, tx pgx.Tx, e Entry) error
	// RecordRead commits a read entry in its own transaction before the caller responds (FR-010, FR-011).
	RecordRead(ctx context.Context, r Read) error
}
```

`modules/privacy/contract.go`:

```go
package privacy

type IncidentSummary struct {
	ID               value.ID
	OpenedAt         time.Time
	ResolvedAt       *time.Time
	Severity         string
}

type Service interface {
	CriticalIncidents(ctx context.Context, foundation org.FoundationID, from, to value.Date) ([]IncidentSummary, error) // authorised console scope
	// HasConsent applies FR-020 in the ctx unit. purpose is a purpose code, e.g. "guardian_email".
	HasConsent(ctx context.Context, student people.StudentID, guardian people.GuardianID, purpose string) (bool, error)
}
```

Kernel addition: `tenancy.ActorFrom(ctx context.Context) tenancy.Actor` with `Kind`, `Subject`, `Role`, `IP`, `UserAgent`, filled by the
sign-in middleware (0003) and the authorizer (0005); jobs and event handlers set `Kind: system`.

Consumed: `org.Unit`, `org.UnitsOfFoundation` (0004); `people.Student(ctx, StudentID)` and
`people.Guardian(ctx, GuardianID) (GuardianInfo, error)` that returns not-found for a guardian with no student in
the ctx unit (0007 adds it); `document.RenderPDF` for the notice PDF and `document.ClaimUpload(ctx, tx, nil, uploadID, "privacy.consent_form")` for the signed consent form photo.
Optional child-related email callers pass the child and guardian IDs, and recheck at dispatch. Mandatory breach notices use the controller’s statutory process. Privacy verifies authority through `people.GuardianAuthority(ctx, student, guardian, on)` (0007).

Manifests: audit `Requires: [org]`; privacy `Requires: [audit, org, people, document]`.

### Later-release module contracts

These contracts are later releases and are not part of Pilot approval.

Each declaration applies starting with the indicated release and remains subject to that release’s activation and scope checks.

#### Release v0.3.0, for 0017

**Pre-tenant audit and processing acceptance.** Extend audit to a verified provisional actor and a dedicated
pre-tenant chain partition. `Record` and `RecordRead` must support guarded application references and
disclosure purpose without logging raw contact or evidence. Add
`RecordSignupProcessingAcceptance(ctx context.Context, tx pgx.Tx, in SignupProcessingAcceptance) (value.ID, error)`
for immutable controller and processor documents bound to verified provisional identity and revision. This
record neither replaces a pupil consent decision nor enables new processing purposes.

#### Release v0.3.0, for 0018

**Commercial audit scope.** Extend platform audit read/write casing for scoped commercial debtor
ID and Cendekia merchant service actors. Store billing action, audit attachment category, old/new safe state
and opaque correlation, without raw accounts, buyer tax identifier values or child data. Existing audit signatures
remain.

#### Release v0.3.0, for 0019

**Child fee processing.** `CheckChildFeeProcessing(ctx context.Context, tx pgx.Tx, studentID people.StudentID, purpose string) error`.
For `fee_administration`, check and serialise against the unit's recorded child-specific authority, purpose and
applicable basis/consent. For `fee_guardian_view`, also verify the requesting guardian's current authority over
the specific child. Preserve legally retained financial evidence and allow its access only under recorded
retention/legal authority. Refusal and unavailable service must be distinguishable without leaking child data.

#### Release v0.3.0, for 0021

**Exit privacy authority and audit source.** `ExitDecision(ctx context.Context, tx pgx.Tx, id value.ID) (ExitDecision, error)` returns checked controller,
subject/representative authority, purpose, allowed fields and units, recipient and delivery deadline for a case.
`ExitRetention(ctx context.Context, tx pgx.Tx, agreementID value.ID) (ExitRetention, error)` returns plan ID,
revision, cohort dates, basis/custodian references, approval identities, jurisdiction and holds. The owner
serialises hold changes with irreversible disposition admission and returns pending state until external evidence
is independently verified. Register a redacted exit audit-chain source with stable unit sequence and checkpoints,
and owner-approved disposition for eligible audit cohorts.

#### Release v0.4.0, for 0022

**Guardian attendance notice purpose.** Register child-specific `guardian_attendance`. Apply the existing authority, notice, consent and withdrawal rules to the child/guardian pair. Missing or withdrawn authority or consent suppresses the optional delivery. Daily attendance can still be accepted.

#### Release v0.4.0, for 0023

**Communication purposes and audit fields.** Register separate authority-backed child/guardian purposes `communication_in_app`, `communication_whatsapp`, `communication_sms`, `communication_email` and `communication_push` through the existing notice and consent workflow. Imported contacts give no consent. Apply the existing authority checks and withdrawal rules.

Allow Communication action, state, version, enum outcome and aggregate count in audit records. Exclude free-text reasons, message and template bodies, individual ballots, addresses and provider references. Record recipient authorization and disclosure separately from transport settlement.

#### Release v0.4.0, for 0024

**Admission privacy and audit.** `AdmissionDecision(ctx context.Context, tx pgx.Tx, in AdmissionPrivacyInput) (AdmissionPrivacyDecision, error)`
validates notice version, purpose, authority, consent, processing basis and holds. It records the
decision/withdrawal with a pseudonymous case reference before the child exists in people, and checks
continuity at conversion without copying secrets or national numbers to audit.
`AdmissionNotice(ctx context.Context, unit value.ID, version string) (AdmissionNotice, error)` reads
the approved, privacy-reviewed public notice document for that version.
`AdmissionDisposition(ctx context.Context, unit value.ID, operation value.ID) (DispositionEvidence, error)`
returns verified scoped copies, held classes and proof under the approved retention plan. Admission invokes
owner storage deletion or expiry once per stable operation and reports pending until proven.

#### Release v0.4.0, for 0025

**Mobile consent guard and audit fields.**

```go
LockConsent(ctx context.Context, tx pgx.Tx, student people.StudentID, guardian people.GuardianID, authorityID value.ID, purpose string) (bool, error)
```

Register `mobile_view` and `mobile_debit_decision` alongside the `guardian_attendance` purpose declared for 0022. Serialise the transactional guard against consent decisions and recheck the child-specific authority version. The notice covers mobile disclosure and optional push. Withdraw through the existing decision workflow.

Allow mobile pairing, link/revocation, session lifecycle, role selection, sensitive reads, decisions and delivery audit actions. Keep reason enums, outcome, role, revisions, safe counts and opaque references. Exclude provider claims, credentials, tokens, contact details, device keys and child content.

## Data

Schemas `audit` and `privacy` use the following layouts. The nil UUID identifies the platform
audit chain. The module-local outbox, inbox and replay tables follow 0001 Data. Console publishers have
an INSERT-only outbox policy under `tenancy.console_scope()`. The relay can update only publication time.

```sql
CREATE TABLE audit.entry (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    seq bigint NOT NULL CHECK (seq > 0),
    prev_hash bytea NOT NULL CHECK (octet_length(prev_hash) = 32),
    hash bytea NOT NULL CHECK (octet_length(hash) = 32),
    occurred_at timestamptz NOT NULL DEFAULT now(),
    actor_kind text NOT NULL CHECK (actor_kind IN ('staff','console','system','guardian_pin')),
    actor_subject text CHECK (length(actor_subject) <= 100),
    role text CHECK (length(role) <= 80),
    source_ip inet,
    user_agent text CHECK (length(user_agent) <= 300),
    action text NOT NULL CHECK (length(action) BETWEEN 1 AND 120),
    target_type text NOT NULL CHECK (length(target_type) BETWEEN 1 AND 80),
    target_id uuid NOT NULL,
    changes jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(changes) = 'array'),
    note text CHECK (length(note) <= 500),
    UNIQUE (unit_id, seq)
);
CREATE INDEX audit_entry_listing_idx ON audit.entry (unit_id, occurred_at DESC, id);
CREATE TABLE audit.chain_head (
    unit_id uuid PRIMARY KEY,
    last_seq bigint NOT NULL CHECK (last_seq >= 0),
    last_hash bytea NOT NULL CHECK (octet_length(last_hash) = 32)
);
CREATE TABLE audit.daily_digest (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    day date NOT NULL,
    entry_count bigint NOT NULL CHECK (entry_count > 0),
    first_seq bigint NOT NULL CHECK (first_seq > 0),
    last_seq bigint NOT NULL CHECK (last_seq >= first_seq),
    last_hash bytea NOT NULL CHECK (octet_length(last_hash) = 32),
    previous_digest_sha256 bytea CHECK (octet_length(previous_digest_sha256) = 32),
    object_key text NOT NULL UNIQUE CHECK (length(object_key) BETWEEN 1 AND 512),
    written_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (unit_id, day)
);
CREATE TABLE audit.chain_break (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    kind text NOT NULL CHECK (kind IN ('hash_mismatch','sequence_gap','digest_missing','digest_mismatch')),
    seq bigint CHECK (seq > 0),
    day date NOT NULL,
    detected_at timestamptz NOT NULL DEFAULT now(),
    resolved_at timestamptz CHECK (resolved_at >= detected_at),
    resolution_note text CHECK (length(resolution_note) <= 500),
    CHECK ((resolved_at IS NULL) = (resolution_note IS NULL))
);
CREATE INDEX chain_break_listing_idx ON audit.chain_break (unit_id, detected_at DESC, id);
CREATE TABLE audit.read_entry (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    occurred_at timestamptz NOT NULL DEFAULT now(),
    actor_kind text NOT NULL CHECK (actor_kind IN ('staff','console','system','guardian_pin')),
    actor_subject text CHECK (length(actor_subject) <= 100),
    role text CHECK (length(role) <= 80),
    source_ip inet,
    user_agent text CHECK (length(user_agent) <= 300),
    operation text NOT NULL CHECK (length(operation) BETWEEN 1 AND 120),
    purpose text NOT NULL CHECK (purpose IN ('view','export','print','support')),
    target_type text NOT NULL CHECK (length(target_type) BETWEEN 1 AND 80),
    target_ids uuid[] NOT NULL DEFAULT '{}' CHECK (cardinality(target_ids) <= 200),
    target_count integer NOT NULL CHECK (target_count >= cardinality(target_ids)),
    support_grant_id uuid,
    CHECK ((purpose = 'support') = (support_grant_id IS NOT NULL))
);
CREATE INDEX audit_read_listing_idx ON audit.read_entry (unit_id, occurred_at DESC, id);
CREATE TABLE audit.export (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    status text NOT NULL CHECK (status IN ('queued','running','succeeded','failed')),
    progress integer NOT NULL DEFAULT 0 CHECK (progress BETWEEN 0 AND 100),
    object_key text CHECK (length(object_key) <= 512),
    error text CHECK (length(error) <= 100),
    filters jsonb NOT NULL CHECK (jsonb_typeof(filters) = 'object'),
    requested_by text NOT NULL CHECK (length(requested_by) BETWEEN 1 AND 100),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz,
    CHECK (expires_at IS NULL OR expires_at >= created_at)
);
CREATE INDEX audit_export_scope_idx ON audit.export (unit_id, requested_by, created_at DESC);
```

Enable and force RLS on every audit table. With the tenant policy, `cendekia_app` can SELECT the
entry, digest and break, SELECT and INSERT read entries and export jobs, and update only export job columns.
Export lookup also checks the requester. The console role has read access to entry, digest, break and read metadata
under `tenancy.console_scope()`. The console grant excludes source IP and user-agent columns. Grant INSERT on
read entries to the console role for console read audit, and restrict the break-resolution update to its
resolution fields. Entry, read and digest tables use the append-only trigger. The append function uses a
dedicated non-login owner with forced-RLS policies on entry and chain head; the latter has no ordinary-role
grant. The nightly audit role can read and insert digest/break results in its authorised scope.

```sql
CREATE TABLE privacy.notice (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    version integer NOT NULL CHECK (version > 0),
    effective_from date NOT NULL,
    title text NOT NULL CHECK (length(title) BETWEEN 3 AND 200),
    body text NOT NULL CHECK (length(body) BETWEEN 100 AND 50000),
    published_by text NOT NULL CHECK (length(published_by) BETWEEN 1 AND 100),
    published_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (foundation_id, version)
);
CREATE INDEX privacy_notice_effective_idx ON privacy.notice (foundation_id, effective_from DESC, version DESC);
CREATE TABLE privacy.consent_purpose (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    code text NOT NULL CHECK (code ~ '^[a-z][a-z0-9_]{2,40}$'),
    title text NOT NULL CHECK (length(title) BETWEEN 3 AND 120),
    description text NOT NULL CHECK (length(description) BETWEEN 10 AND 1000),
    active boolean NOT NULL DEFAULT true,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (foundation_id, code)
);
CREATE TABLE privacy.consent_decision (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id uuid NOT NULL,
    guardian_id uuid NOT NULL,
    authority_id uuid NOT NULL,
    purpose_id uuid NOT NULL REFERENCES privacy.consent_purpose (id),
    controller_ref uuid NOT NULL,
    processor_ref uuid NOT NULL,
    decision text NOT NULL CHECK (decision IN ('given','refused','withdrawn')),
    notice_id uuid NOT NULL REFERENCES privacy.notice (id),
    evidence text NOT NULL CHECK (evidence IN ('signed_form','witnessed_in_person')),
    upload_id uuid,
    decided_on date NOT NULL,
    recorded_by text NOT NULL CHECK (length(recorded_by) BETWEEN 1 AND 100),
    recorded_at timestamptz NOT NULL DEFAULT now(),
    CHECK (evidence <> 'signed_form' OR upload_id IS NOT NULL)
);
CREATE INDEX consent_decision_latest_idx
    ON privacy.consent_decision (unit_id, student_id, guardian_id, purpose_id, decided_on DESC, recorded_at DESC, id);
CREATE TABLE privacy.request_type_period (
    type text PRIMARY KEY CHECK (type IN ('access','correction','deletion','restriction','portability','objection','other')),
    response_hours integer NOT NULL CHECK (response_hours > 0)
);
CREATE TABLE privacy.data_subject_request (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    subject_type text NOT NULL CHECK (subject_type IN ('student','guardian','staff')),
    subject_id uuid NOT NULL,
    requester_relation text NOT NULL CHECK (requester_relation IN ('self','guardian_of_student','legal_representative')),
    type text NOT NULL REFERENCES privacy.request_type_period (type),
    identity_check text NOT NULL CHECK (identity_check IN ('identity_card_seen','known_guardian_in_person','other')),
    description text CHECK (length(description) <= 2000),
    received_at timestamptz NOT NULL,
    due_at timestamptz NOT NULL CHECK (due_at >= received_at),
    status text NOT NULL DEFAULT 'received' CHECK (status IN ('received','in_progress','completed','refused')),
    outcome text CHECK (length(outcome) <= 2000),
    closed_at timestamptz CHECK (closed_at >= received_at),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id),
    CHECK ((status IN ('completed','refused')) = (closed_at IS NOT NULL))
);
CREATE INDEX privacy_request_due_idx ON privacy.data_subject_request (unit_id, status, due_at);
CREATE TABLE privacy.request_transition (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    request_id uuid NOT NULL,
    from_status text NOT NULL CHECK (from_status IN ('received','in_progress')),
    to_status text NOT NULL CHECK (to_status IN ('in_progress','completed','refused')),
    note text NOT NULL CHECK (length(note) BETWEEN 3 AND 2000),
    actor text NOT NULL CHECK (length(actor) BETWEEN 1 AND 100),
    at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (unit_id, request_id) REFERENCES privacy.data_subject_request (unit_id, id),
    CHECK (from_status <> to_status)
);
CREATE INDEX request_transition_listing ON privacy.request_transition (unit_id, request_id, at, id);
CREATE TABLE privacy.support_grant_reference (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    grant_id uuid NOT NULL,
    level text NOT NULL CHECK (level IN ('read','write')),
    starts_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL CHECK (expires_at > starts_at),
    revoked_at timestamptz CHECK (revoked_at >= starts_at),
    PRIMARY KEY (unit_id, grant_id)
);

CREATE TABLE privacy.incident (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    unit_ids uuid[] NOT NULL CHECK (cardinality(unit_ids) BETWEEN 1 AND 50),
    detected_at timestamptz NOT NULL,
    severity text NOT NULL CHECK (severity IN ('critical','major','minor')),
    summary text NOT NULL CHECK (length(summary) BETWEEN 10 AND 2000),
    processor_aware_at timestamptz,
    controller_aware_at timestamptz,
    public_notice_required boolean NOT NULL DEFAULT false,
    affected_subject_count integer CHECK (affected_subject_count BETWEEN 0 AND 10000000),
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open','contained','closed')),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0)
);
CREATE INDEX incident_foundation_listing ON privacy.incident (foundation_id, detected_at DESC, id);
CREATE TABLE privacy.incident_notice (
    id uuid PRIMARY KEY,
    incident_id uuid NOT NULL REFERENCES privacy.incident (id),
    recipient text NOT NULL CHECK (recipient IN ('foundation','data_subjects','authority','public')),
    due_at timestamptz NOT NULL,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','partial','sent')),
    sent_at timestamptz,
    channel text CHECK (channel IN ('email','letter','statutory_portal','public_notice')),
    evidence_ref uuid,
    UNIQUE (incident_id, recipient),
    CHECK ((status = 'sent') = (sent_at IS NOT NULL)),
    CHECK (status <> 'sent' OR (channel IS NOT NULL AND evidence_ref IS NOT NULL))
);
CREATE INDEX incident_notice_due ON privacy.incident_notice (due_at, id) WHERE status <> 'sent';
CREATE TABLE privacy.incident_notice_attempt (
    id uuid PRIMARY KEY,
    notice_id uuid NOT NULL REFERENCES privacy.incident_notice (id),
    attempted_at timestamptz NOT NULL,
    channel text NOT NULL CHECK (channel IN ('email','letter','statutory_portal','public_notice')),
    exposure_categories text NOT NULL CHECK (length(exposure_categories) BETWEEN 1 AND 2000),
    exposure_timing_and_method text NOT NULL CHECK (length(exposure_timing_and_method) BETWEEN 1 AND 2000),
    mitigation_and_recovery text NOT NULL CHECK (length(mitigation_and_recovery) BETWEEN 1 AND 2000),
    evidence_ref uuid NOT NULL,
    delivery_status text NOT NULL CHECK (delivery_status IN ('partial','failed','complete')),
    recorded_by uuid NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (notice_id, evidence_ref)
);
CREATE INDEX incident_notice_attempt_timeline ON privacy.incident_notice_attempt (notice_id, attempted_at, id);

CREATE TABLE privacy.retention_schedule (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    record_class text NOT NULL CHECK (record_class IN ('finance_ledger','signed_source','privacy_proof','temporary_copy')),
    version integer NOT NULL CHECK (version > 0),
    owning_entity_ref uuid NOT NULL,
    custodian_ref uuid NOT NULL,
    trigger_code text NOT NULL CHECK (length(trigger_code) BETWEEN 1 AND 80),
    duration_value integer NOT NULL CHECK (duration_value >= 0),
    duration_unit text NOT NULL CHECK (duration_unit IN ('minute','day','month','year')),
    authority_ref text NOT NULL CHECK (length(authority_ref) BETWEEN 1 AND 300),
    storage_country text NOT NULL CHECK (storage_country ~ '^[A-Z]{2}$'),
    export_format text NOT NULL CHECK (length(export_format) BETWEEN 1 AND 60),
    export_scope text NOT NULL CHECK (length(export_scope) BETWEEN 1 AND 120),
    approved_by uuid NOT NULL,
    approved_at timestamptz NOT NULL DEFAULT now(),
    review_by date NOT NULL,
    UNIQUE (foundation_id, record_class, version),
    UNIQUE (foundation_id, id)
);
CREATE TABLE privacy.retention_hold (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    schedule_id uuid NOT NULL,
    unit_id uuid,
    record_ref uuid,
    reason text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
    placed_by uuid NOT NULL,
    placed_at timestamptz NOT NULL DEFAULT now(),
    review_by date NOT NULL,
    released_by uuid,
    released_at timestamptz CHECK (released_at >= placed_at),
    FOREIGN KEY (foundation_id, schedule_id) REFERENCES privacy.retention_schedule (foundation_id, id),
    CHECK ((released_by IS NULL) = (released_at IS NULL))
);
CREATE INDEX retention_hold_active ON privacy.retention_hold (foundation_id, unit_id, record_ref)
    WHERE released_at IS NULL;
CREATE TABLE privacy.retention_disposition (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    schedule_id uuid NOT NULL,
    unit_id uuid,
    action text NOT NULL CHECK (action IN ('exported','transferred','disposed')),
    manifest_ref uuid NOT NULL,
    record_count bigint NOT NULL CHECK (record_count >= 0),
    authorized_by uuid NOT NULL,
    acknowledged_at timestamptz,
    occurred_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (foundation_id, schedule_id) REFERENCES privacy.retention_schedule (foundation_id, id)
);
CREATE INDEX retention_disposition_listing ON privacy.retention_disposition (foundation_id, occurred_at DESC, id);
```

Enable and force RLS on all privacy tables. Apply the standard tenant policy to consent decisions,
requests, request transitions and support-grant references. Grant `SELECT, INSERT` to `cendekia_app`, with
UPDATE restricted to request state, outcome, close time and version or support-grant revocation time.
Notice and purpose content can be read through the authorised foundation context. Their SELECT policy
uses the foundation IDs resolved for the current or readable units by the organisation contract. The console role
reads and inserts both and updates purpose activity and version only. The type-period catalogue is
SELECT for `cendekia_app` and SELECT, INSERT and UPDATE for the console role.

Incident, notice, attempt, schedule, hold and disposition use role-bound console policies. Grant the console role
SELECT and INSERT only on attempt, schedule and disposition. The incident updater can set awareness,
severity, status, summary, actual count, public decision and version. The notice updater changes
delivery status, channel, sent time and evidence while recording each attempt. The hold updater releases a hold
and can revise its review date. No case or retention table has a DELETE grant. Append-only triggers protect
notice versions, consent decisions, request transitions, delivery attempts, schedule versions and dispositions.
For a hold or disposal decision, lock the owning foundation, record class and scoped subject key before checking
active holds or recording the disposition. A null unit or record selector widens a hold within its class.
Authorisation over a unit, notice, purpose, grant, subject and evidence ID is checked by their owners. There are
no cross-schema foreign keys. The incident summary uses rows from `incident_notice`. Attempt evidence references
identify the restricted recipient manifest, never recipients’ details stored in the incident.

`audit.append_entry(...)` is a definer-rights function owned by the dedicated non-login append owner. It refuses a unit other than
`tenancy.current_unit()` when one is set, and a missing unit outside the console or a system scope; locks the
chain's `chain_head` row (`INSERT ... ON CONFLICT DO UPDATE ... RETURNING`), computes the hash, inserts the entry and
advances the head, all inside the caller's transaction (FR-002, FR-003). Application role: `EXECUTE` on it, no
`INSERT` on `entry`, no grant on `chain_head`, which is stricter than plain append-only.

Seed `privacy.request_type_period` with 72 hours for each type as the internal target until counsel confirms (Open Question).

Retention schedule (FR-030). Keep a versioned, access-controlled foundation record with class, owning legal entity,
custodian, retention trigger, period and authority, approved storage country, export format and scope, hold status,
review date and eventual disposition. The Pilot custodian applies the schedule through the approved offboarding
and retention runbooks. Offboarding transfers originals or verifiable copies with a manifest, counts and
acknowledgement, within the school’s own authority and permitted storage location. Preserve holds across offboarding.

| Class                                                                                      | Trigger                                                                              | Pilot treatment                                                                                                                        |
| ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------- |
| Ledger journals, postings, reconciliation and locked close evidence                        | End of the applicable fiscal record period                                           | Preserve append-only finance records and verification evidence.                                                                        |
| Original signed receipts, handover acknowledgements, bank slips and related source records | End of the applicable fiscal record period or the completion of their governing case | Retain evidence separately from regenerable reports, with stable references and integrity checks.                                      |
| Audit, notice, consent, authority and incident proof                                       | Relevant record, decision, relationship or case closure as approved per class        | Retain under the documented privacy or archival basis. Limit access to necessary evidence.                                             |
| Generated report copy, download URL and raw staging file                                   | Export generation, link issuance or import purge trigger                             | Apply the owner’s short-lived TTL. Preserve underlying records. If evidence is needed for a hold, retain a separately controlled copy. |

Where KUP art. 28(11) applies, the custodian maintains covered records in Indonesia for at least ten years in the
applicable tax entity’s custody. Record each unit’s filing entity and keep signed evidence and account records
separate from download copies. A hold suspends disposal, with reason, authorised actor and review date. Routine
application roles cannot delete immutable records. Disposal or transfer follows the approved class schedule and
records what happened without retaining unnecessary personal content.

## Behaviour

Canonical content and hash (FR-002): fields joined with the unit separator (0x1F) in this order: `unit_id`, `seq`,
`occurred_at` (UTC, RFC 3339 with microseconds), `actor_kind`, `actor_subject`, `role`, `source_ip`, `user_agent`,
`action`, `target_type`, `target_id`, `changes` (normalized JSON text, keys sorted), `note`; an absent field is the
empty string. `hash = SHA-256(prev_hash ‖ UTF-8 bytes)`; the first entry's `prev_hash` is 32 zero bytes.

Digest step `audit.digest` (in 0002's `reconcile` job, 00:30 Asia/Jakarta, FR-006, FR-009): for each chain with entries on day D, write
`audit/{unitId}/{YYYY}/{MM}/{DD}.json` holding `unitId`, `day`, `entryCount`, `firstSeq`, `lastSeq`, `lastHash` and
`previousDigestSha256`, with a compliance-mode retention lock; then insert `daily_digest`. The writer holds a
write-only credential for that bucket; the API holds none. No personal data is in a digest.

Verification step `audit.verify` (after `audit.digest` in the same run, FR-007, FR-008): per chain, recompute every hash from seq 1, check sequence
continuity, read each day's digest object and compare; write one `chain_break` per finding.

Request states (FR-022):

```mermaid
stateDiagram-v2
    [*] --> received
    received --> in_progress: start
    in_progress --> completed: complete (outcome)
    received --> refused: refuse (principal, reason)
    in_progress --> refused: refuse (principal, reason)
```

Incident: `open → contained → closed`. Set processor and controller awareness separately on first classification.
Classifying a breach creates the mandatory notices atomically, unique by incident and recipient group. For a public
notice use the controller deadline unless counsel specifies an earlier externally binding deadline in the register.
Keep updates versioned. Restrict the written notices and manifest to the responsible controller’s authorised incident
staff. The incident register stores opaque evidence IDs and counts instead of recipients’ contact details. Each
evidence reference identifies the written version, channel, recipient coverage, dispatch time and delivery status.
Append attempts so retrying partial sends cannot erase prior evidence. Alerts are delayed `job.Queue` tasks scheduled
when a notice is created, at its due time minus 4 hours and at its due time; each checks the notice when it runs, and
the nightly `reconcile` run re-schedules any task found missing. Refuse a future awareness time or closing an incident before required evidence is complete with
`invalid-transition`.

Due-soon step `privacy.requests_due` (in 0002's `reconcile` job, from v0.2.x, FR-023). Support grants and their expiry are `access`'s ([spec 0005](0005-roles-and-permissions.md)).

## Threat model

Assets: the audit trail's integrity; children's personal data; consent evidence; the breach timeline.

| Abuse case                                                          | Actor                                   | Control                                                                                                                         |
| ------------------------------------------------------------------- | --------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| Rewrite or delete an entry to hide a fraud                          | Staff, console staff, a stolen DB login | No UPDATE or DELETE grant; hash chain; daily digest under retention lock outside the database (FR-006–FR-008)                   |
| Forge entries in another unit's chain                               | A compromised handler                   | `append_entry` refuses a unit other than the scope's (FR-004)                                                                   |
| Delete a whole chain tail and recompute hashes with database access | Database owner                          | The digest of each past day is locked in object storage; verification compares against it                                       |
| Browse children's records without a trace                           | Staff                                   | Read entry before the response; no log, no data (FR-010, FR-011)                                                                |
| Cendekia support browses a school's data                            | Console staff                           | Time-boxed grant from the principal, enforced by `access` (0005, FR-026); support reads logged with purpose `support`           |
| Staff record consent the guardian never gave                        | Operator                                | Evidence required, signed-form photo kept, entry audited with actor (BR-005)                                                    |
| A breach notice is forgotten                                        | Console staff                           | Automatic foundation notice with due time and alerts (FR-027, FR-028)                                                           |
| Personal data leaks through audit exports                           | Principal account takeover              | Export logged as a sensitive read; links expire after 15 minutes; MFA for principal (0003)                                      |
| Secrets end up in the audit trail                                   | Developer mistake                       | Allowlist by action and field before hashing, including nested personal values (FR-005)                                         |
| Guardian authority for one child is reused for another              | Shared household contact                | Consent binds the unit, child, guardian, purpose and authority version. Expiry or revocation stops processing (FR-019, FR-020). |

## Acceptance Criteria

### AC-001: C7 audit: a write records the full entry in its own transaction

Covers: FR-001, FR-004
Given a treasurer of the MTs signed in from 203.0.113.7, when they change a setting value, then the MTs chain gets one
entry with actor kind `staff`, their subject, role `treasurer`, the IP, the user agent, action
`setting.policy.propose`, the target and old → new values; and a write that fails after `Record` leaves no entry.

### AC-002: C5 concurrency: concurrent writes form one unbroken chain

Covers: FR-002, FR-003
Given 50 concurrent writes in the MTs, of which 10 roll back, when they finish, then the chain holds 40 new entries
with consecutive sequence numbers and each `prev_hash` equals the previous entry's `hash`.

### AC-003: C4 tenancy: no entry lands in another unit's chain

Covers: FR-004
Given a tenant transaction scoped to the MTs, when `Record` is called with `Unit` set to the TK, then the entry goes to
the MTs chain; when `append_entry` is called directly with the TK, then it fails; a console transaction with the TK
writes to the TK chain and one with no unit writes to the platform chain.

### AC-004: C7 audit: secrets never reach the trail

Covers: FR-005
Given a guardian PIN change, when it is audited, then the change reads field `pin`, secret true, with no old or new
value, and the viewer shows "diubah".

### AC-005: C1 happy path: the daily digest is written and locked

Covers: FR-006, NFR-002, NFR-003
Given entries in the MTs on 2027-01-11, when the digest job runs at 00:30 WIB on 2027-01-12, then the object exists
with the day's count, first and last sequence and last hash; an attempt to overwrite or delete it before the lock ends
fails; `daily_digest` holds its key; it is in place before 06:00 WIB; the lock's retention equals the configured
value (1 day on staging).

### AC-006: C5 concurrency: tampering is detected the next night

Covers: FR-007, FR-008
Given a verified chain, when a test with owner rights changes one byte of an entry's `note`, deletes the last entry
of a day, or removes a digest object, then the next verification records `hash_mismatch`, `sequence_gap` (or
`digest_mismatch`) and `digest_missing`, raises a critical alert and publishes one `audit.chain_broken` each.

### AC-007: C10 weak network: a failed digest write is retried, then alerted

Covers: FR-009
Given the storage refuses writes, when the digest job runs at 00:30, then it retries every 15 minutes and raises a
critical alert at 06:00 WIB; when storage returns at 02:00, the digest is written then and no alert fires.

### AC-008: C7 audit: reading a child's record leaves a read entry

Covers: FR-010, BR-002
Given a homeroom teacher, when they open a student's detail, then a read entry with operation `getStudent`, purpose
`view` and the student's ID exists before the response; a class list of 32 students without NIK or birth dates writes
no read entry; an export of 1,200 students keeps 200 IDs and count 1,200.

### AC-009: C10 weak network: no read log, no data

Covers: FR-011
Given the read entry insert fails, when a treasurer opens a student's balance, then the response is 503
`audit-unavailable` and its body holds no balance.

### AC-010: C1 happy path: the principal searches the trail

Covers: FR-012, UX-001
Given 3,000 entries in January, when the principal filters on action `finance.deposit.create` and one teacher, then
the matching entries return newest first in pages of 50 that never repeat or skip; an operator calling
`listAuditEntries` gets 403 `forbidden`; `to` before `from` gets 422 `invalid-date-range`.

### AC-011: C3 permission: read entries are for the principal only

Covers: FR-013
Given read entries in the MTs, when the principal lists them filtered by one student, then they return newest first;
the foundation board and an operator get 403 `forbidden`.

### AC-012: C11 reports and export: the principal exports a period

Covers: FR-014, NFR-005
Given 1,000,000 entries, when the principal exports 2027-01-01 to 2027-12-31, then the job succeeds within 5 minutes,
the CSV matches the entries, the link expires after 15 minutes, and a read entry with purpose `export` exists; 367 days
returns 422 `period-too-long`.

### AC-013: C1 happy path: chain status shows health and breaks

Covers: FR-015, UX-002
Given a verified chain, when the principal opens the status, then it shows the last verification time and digest day
with the UX-002 text; with an unresolved break it shows the break text and date.

### AC-014: C11 reports and export: the first page stays within budget

Covers: NFR-004, NFR-001
Given a unit with 1,000,000 entries, when the principal opens the audit screen, then the first page returns within
2 s p95; and at 20 writes per second in one unit, `Record` adds at most 10 ms p95.

### AC-015: C1 happy path: a new notice version keeps the old one

Covers: FR-016, FR-017
Given notice version 1 for the Pilot foundation, when console staff publish version 2 effective 2027-02-01, then an
operator gets version 1 on 2027-01-31 and version 2 on 2027-02-01, as JSON and as a PDF; version 1 is unchanged; an
effective date in the past is 422 `effective-date-passed`; with no notice, `no-notice`.

### AC-016: C2 validation: consent needs an active purpose, the right notice and evidence

Covers: FR-018, FR-019, BR-005, UX-003
Given purpose `guardian_email` and verified authority for the specified child, when an operator records "given" with a signed-form photo and the notice in effect,
then 201; without the photo, 422 `evidence-required`; with an older notice version, `notice-not-current`; after
console staff deactivate the purpose, `purpose-inactive`; a guardian with no student in the unit, `guardian-not-found`.

### AC-017: C1 happy path: the latest decision decides

Covers: FR-020
Given "given" on 2027-01-05 and "withdrawn" on 2027-02-10 for `guardian_email`, when `notify` asks `HasConsent` on
2027-02-11, then the answer is no; with only "given" and live authority, yes; with the purpose deactivated, no.

### AC-018: C4 tenancy: consent and requests stay in their unit

Covers: FR-019
Given consent recorded in the TK, when an MTs operator lists consent decisions with a forged TK `X-Unit-ID`, then 403
`no-membership`; with the MTs header, the TK rows are absent.

### AC-019: C1 happy path: a request gets its due time (Release v0.2.x)

Covers: FR-021
Given the response period 72 hours, when an operator records an access request received 2027-01-11 09:00 WIB after
seeing the guardian's identity card, then `dueAt` is 2027-01-14 09:00 WIB and status `received`; a received time 8
days ago is 422 `validation-failed`; an unknown subject is `subject-not-found`.

### AC-020: C3 permission: only the principal refuses a request (Release v0.2.x)

Covers: FR-022
Given a request in progress, when an operator calls refuse, then 403 `forbidden`; when the principal refuses with a
reason, then 200 `refused` with a transition row; completing a refused request is 409 `invalid-transition`.

### AC-021: C8 notice: due requests reach the principal (Release v0.2.x)

Covers: FR-023, UX-004
Given one request due in 30 hours, one overdue and one completed, when the `privacy.requests_due` step runs, then two
`privacy.request_due_soon` events publish (one overdue); the list shows "Jatuh tempo dalam 30 jam" and "Terlambat"
as text.

### AC-022: C3 permission: support access only with a live grant

Covers: FR-024, FR-025, FR-026, BR-003, UX-005
Given no grant, when console staff call `listStudents` for the MTs, then 403 `no-membership`; after the principal
grants 4 hours of read access (0005), the call returns 200 and a read entry with purpose `support` naming the grant;
a write is 403; 4 hours later, or as soon as access revokes the grant, 403 again.

### AC-023: C8 notice: the foundation notice is due in 24 hours and alerted

Covers: FR-027, FR-028, BR-004, BR-007
Given Cendekia awareness on 2027-03-01 at 10:00 WIB, when console staff record the suspected breach, then a foundation notice due 2027-03-02 10:00
WIB exists; if unsent at 06:00 WIB on 2 March, a critical alert fires, and again at 10:00; recording complete written dispatch evidence stops the alerts; a second mark is 409 `already-sent`; a detection time in the future is 422.

### AC-024: C2 validation: statutory due times cannot be entered by hand

Covers: FR-029
Given controller awareness on 2027-03-01 at noon, when console staff record a personal-data protection failure,
then both mandatory notices are due on 2027-03-04 at noon. Send attempts without evidence or one of the required
content fields fail. A supplemental public notice does not satisfy either mandatory group.

### AC-025: C7 audit: append-only for everyone

Covers: BR-001, BR-006
Given the application role, when it runs UPDATE or DELETE on `audit.entry`, `audit.read_entry`, `privacy.consent_decision`
or `privacy.notice`, or INSERT on `audit.entry`, then each fails with a privilege error; completing a deletion request
removes no ledger or audit row.

### AC-026: C12 usability: privacy screens work on a phone

Covers: UX-003, UX-004, UX-005, UX-006
Given a 360 px wide screen and a screen reader, when an operator records consent and a request and the principal grants
support access, then every field has a label, errors are announced in Indonesian, due labels are text, and the console
incident screen shows each notice's countdown.

### AC-027: C4 tenancy: consent is specific to the child and current authority

Covers: FR-019, FR-020
Given one guardian with verified authority for two children, when consent is recorded for the first child, then processing for the second is refused. When the first child’s authority expires or consent is withdrawn, queued optional sends are suppressed and the earlier signed record remains available for accountability.

### AC-028: C7 audit: immutable entries preserve field names without personal values

Covers: FR-005
Given an update with a permitted status, an unapproved nested contact field, NIK and a photo reference, when the entry is appended, then only the status has old and new values. The other field names record change without values in the chain, digest or export.

### AC-029: C8 notice: statutory notices use their own clock and evidence

Covers: FR-027, FR-028, FR-029, BR-004
Given processor awareness Monday at 09:00 WIB and controller awareness at noon, when a breach is recorded, then the escalation is due Tuesday at 09:00 and both written statutory notices Thursday at noon. When one affected recipient is outstanding, the alert remains and closing is refused. Sending the foundation escalation never satisfies a statutory notice.

### AC-030: C7 audit: download expiry and offboarding preserve held evidence

Covers: FR-030
Given a held signed slip and a temporary export, when the link expires and the unit offboards, then the link cannot reopen the copy, the authorised custodian can hand off the durable evidence with a manifest, and disposal is refused while the hold remains.

## Stories

| Story    | Title                                                                                                 | Delivers                                     | Depends on            | Release | Size |
| -------- | ----------------------------------------------------------------------------------------------------- | -------------------------------------------- | --------------------- | ------- | ---- |
| ST-08.0  | Contract: audit and privacy operations (501 stubs), regenerated clients                               | Contract                                     | —                     | v0.1.0  | S    |
| ST-08.1  | Backend: hash-chained audit trail (`append_entry`, `Record`, `tenancy.ActorFrom`)                     | AC-001–AC-004, AC-025 (audit part), AC-028   | ST-08.0               | v0.1.0  | L    |
| ST-08.4  | Backend: digest and verification steps of the nightly job, retry task                                 | AC-005–AC-007                                | ST-08.1, ST-08.5      | v0.1.0  | M    |
| ST-08.5  | Ops: write-once bucket with retention lock and a write-only credential (infra change, needs approval) | prerequisite for AC-005                      | —                     | v0.1.0  | S    |
| ST-08.2  | Backend: sensitive-read recording (`RecordRead`)                                                      | AC-008, AC-009                               | ST-08.0               | v0.1.0  | M    |
| ST-08.6  | Backend: audit viewer queries, export job, chain status                                               | AC-010, AC-012–AC-014                        | ST-08.1               | v0.1.0  | M    |
| ST-08.7  | Web: audit screen, chain status and export                                                            | AC-010, AC-013 (web parts)                   | ST-08.0               | v0.1.0  | M    |
| ST-08.3  | Backend: privacy notices, consent purposes and decisions, `HasConsent`                                | AC-015–AC-018, AC-025 (privacy part), AC-027 | ST-08.0, ST-08.1      | v0.1.0  | M    |
| ST-08.8  | Backend: data subject requests with due times and the due-soon step                                   | AC-019–AC-021                                | ST-08.0, ST-08.1      | v0.2.x  | M    |
| ST-08.9  | Backend: consume support grant events, `support` read purpose                                         | AC-022 (privacy part)                        | ST-08.2, 0005 ST-04.7 | v0.1.0  | S    |
| ST-08.10 | Backend: incidents, notices and alert tasks                                                           | AC-023, AC-024, AC-029                       | ST-08.0               | v0.1.0  | M    |
| ST-08.11 | Web: consent screens, support-read marks                                                              | AC-016, AC-022, AC-026 (web parts)           | ST-08.0               | v0.1.0  | L    |
| ST-08.12 | Web: console notices, purposes and incidents (apps/frontend/admin)                                    | AC-015, AC-023, AC-026 (console parts)       | ST-08.0               | v0.1.0  | M    |
| ST-08.13 | Ops: approved archival schedule, holds and offboarding evidence                                       | AC-030                                       | ST-08.1               | v0.1.0  | M    |
| ST-08.14 | Backend and web: sensitive-read list for the principal                                                | AC-011                                       | ST-08.2               | v0.2.x  | S    |
| ST-08.15 | Web: data subject request screens                                                                     | AC-021 (web part)                            | ST-08.8               | v0.2.x  | M    |

## Rollout

- Audit and privacy are platform modules: no entitlement, no flag. `Record` must exist before any other module's first
  write ships, so ST-08.1 precedes every Pilot write story.
- The write-once bucket is an infrastructure change and needs approval before ST-08.4; until then the digest job runs
  in development against a bucket without a lock and refuses to start in production without one.
- Before real data: notice version 1 and the Pilot's consent purposes published; response periods confirmed.
- Rollback: application code only; entries and digests are never removed.

## Open Questions

- [NON-BLOCKING] OQ-1: Retention period for audit entries, read entries and the digest lock (NFR-003)? A compliance-mode lock
  cannot be shortened once set, so the production bucket waits for this answer. Build and staging use 1 day.
- [NON-BLOCKING] OQ-2: Statutory response periods per request type and the statutory breach notice deadlines to data subjects
  and the authority under UU PDP and its implementing regulation: confirm with counsel. Default assumed: 72 hours
  internal target for every request type; breach notices other than the foundation's have no computed due time.
- [NON-BLOCKING] OQ-3: Do the request types cover every data subject right UU PDP grants? Default assumed: the seven types in
  the schema, `other` for the rest.
- [NON-BLOCKING] OQ-4: How does deletion interact with savings records the school must keep? Default assumed: ledger and
  audit entries stay (BR-006); the outcome note cites the retention reason.
- [NON-BLOCKING] OQ-5: Which consent purposes does the Pilot need? Default assumed: `guardian_email` (receipts and notices by
  email, 0001 ST-13.4); data processing for the school's own records relies on the foundation's agreement, not consent.
- [NON-BLOCKING] OQ-6: Should consent be one decision per foundation rather than per unit? Default assumed: per unit.

- [NON-BLOCKING] OQ-7: Confirm with each controller the statutory institution and accepted delivery channel, public notice criteria, and the applicable archival schedule and disposal authority. Record these decisions before the relevant workflow operates.

- [NON-BLOCKING] OQ-8: The v0.4.0 digital-card spec (0026) owns photo purpose, applicable child consent, original and rendered-file retention, outstanding download revocation and printed-card handling. Direct child-facing access will assess applicable safeguards in its release.

- [NON-BLOCKING] OQ-9: Confirm how the controller records the legally applicable awareness trigger if it differs from the operational clock defined here. Escalate earlier if required.

- [NON-BLOCKING] Release v0.3.0, for 0017. The pre-tenant audit and processing acceptance contracts are built with spec 0017.
- [NON-BLOCKING] Release v0.3.0, for 0018. The commercial audit scope contracts are built with spec 0018.
- [NON-BLOCKING] Release v0.3.0, for 0019. The child fee processing contracts are built with spec 0019.
- [NON-BLOCKING] Release v0.3.0, for 0021. The exit privacy authority and audit source contracts are built with spec 0021.
- [NON-BLOCKING] Release v0.4.0, for 0022. The guardian attendance notice purpose contracts are built with spec 0022.
- [NON-BLOCKING] Release v0.4.0, for 0023. The communication purposes and audit fields contracts are built with spec 0023.
- [NON-BLOCKING] Release v0.4.0, for 0024. The admission privacy and audit contracts are built with spec 0024.
- [NON-BLOCKING] Release v0.4.0, for 0025. The mobile consent guard and audit fields contracts are built with spec 0025.

## Changes

- 2026-12-05: first draft.

- 5 December 2026: aligned with specs 0004, 0005, 0007 and 0016 (audit actor, support grant ownership, permissions and incident contract).

- 5 December 2026: closed real-world gaps from external-systems (child-specific consent, independent breach clocks, audit allowlist and records retention).

- 5 December 2026: declared full data layouts (typed audit and privacy tables, incident dispatch evidence, retention versions, holds and dispositions).

- 6 December 2026: declared contracts requested by later specs (0017, 0018, 0019, 0021, 0022, 0023, 0024, 0025).

- 2026-12-07: Pilot cut: the sensitive-read list (FR-013, `listSensitiveReads`, AC-011, ST-08.14) and data subject requests (FR-021–FR-023, AC-019–AC-021, ST-08.8, ST-08.15) move to Release v0.2.x; recording sensitive reads stays in v0.1.0 so no read goes unlogged at go-live.
- 2026-12-07: [ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Scheduler jobs: the digest and verification jobs became the `audit.digest` and `audit.verify` steps of 0002's `reconcile` job; retries and breach alerts are delayed worker tasks; the due-soon job became the `privacy.requests_due` step.
- 2026-12-07: the `Cursor` pattern is quoted so the schema block parses; ST-08.13 joined the stories table so it delivers AC-030.
- 2026-12-07: ADR 0020 Depends on: Depends on lists only build-first specs; 0015 moved to Integrates with. ADR 0020 Event payloads: event payloads in snake_case.
- 2026-12-07: Summary for approval and the stories' Release column added.

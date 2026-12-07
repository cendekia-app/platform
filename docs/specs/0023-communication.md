# 0023. Communication

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.4.0
Epics: EP-29
Modules: communication, notify, auth, org, access, entitlement, people, roster, privacy, audit, setting, billing
Depends on: 0003 (subject), 0004 (unit), 0005 (permissions and relations), 0006 (entitlement and flags), 0007 (roster, people and authority), 0009 (privacy and audit), 0010 (policy), 0015 (notifications), 0018 (prepaid extras)
Integrates with: 0025 / EP-31 (verified adult guardian sessions and push enrolment; guardian-side reads switch on when 0025 ships), 0021 (exit-export dataset)
Updated: 2026-12-07

## Summary for approval

- **Decides:** school staff publish notices to the school or a class, a homeroom teacher and an authorised guardian
  exchange private messages about one child within service hours, and a notice may carry a one-question survey.
  Every selected delivery has an explainable status, and the original is always readable in Cendekia even if an
  optional alert fails. Paid routes (WhatsApp, SMS) use prepaid credit from 0018.
- **Leaves out:** student accounts, family chat, attachments, a general form builder, statutory notices.
- **Assumed defaults a reviewer may strike:** service hours and quiet hours from unit settings (07:00 start).
- **Risks:** guardian reads depend on 0025's guardian sessions (Integrates with, not Depends on); paid senders need
  approval (BLOCKING).
- **Release split:** every story is v0.4.0.

## Objective

School staff can publish a notice to their school or rombel, and a wali kelas and an authorised wali murid can
exchange messages about one child in a private thread. Guardians can find the original in Cendekia even if an
optional alert fails. At release acceptance, a sekolah and a madrasah in the same yayasan each complete a school notice,
a class notice, a teacher–guardian exchange and a one-question survey, with an explainable status for every selected
delivery and zero disclosures to an ineligible recipient.

## Evidence and assumptions

- [EP-29](../ROADMAP.md#v040-daily-operations--next) calls for announcements, teacher–parent messages with service hours,
  WhatsApp credits, forms and surveys. The [PRD](../../PRD.md#what-roughly-what-does-this-look-like-in-the-product)
  sells Communication by unit and treats WhatsApp and SMS as prepaid extras at cost. EP-31 supplies the guardian app.
- A yayasan can share staff and families across TK, MI and MTs with separate records. Dapodik and EMIS maintain separate
  institutional and roster references. The common tahun ajaran is July–June with two semesters. Resolve local
  class membership and authority as of the Asia/Jakarta school day, using configured term dates. A madrasah may
  use a different actual calendar. [Dapodik and EMIS](../architecture/external-systems.md#3-external-systems-and-ownership) and
  [field practices](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- Under UU 27/2022 arts. 4, 25 and 34, use specific purposes, verified parent or guardian authority and a documented
  risk assessment for child data. Apply PP 71/2019 scope and UU PDP art. 56 to vendor routing and destination review.
  Use the controller's statutory notice process for art. 46. [External systems, §5](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- WhatsApp requires opt-in, and a business-initiated alert outside its customer-service window requires an approved
  template. Use approved templates for all alerts in this release. School service hours are independent of the provider's
  24-hour window. [WhatsApp Business Messaging Policy](https://business.whatsapp.com/policy/preview?lang=id_ID)
- Push provider acceptance does not establish receipt by a device or a person. Credit consumption is established by
  supplier evidence under 0018. [FCM delivery reporting](https://firebase.google.com/docs/cloud-messaging/understand-delivery)
- Assumption: initial units use office hours they can publish, and prefer a short in-app exchange to a group chat
  exposing family phone numbers. Units can configure Saturday hours. Validate defaults with both school types.

## Non-Goals

- Student accounts, family-to-family chat, multi-unit casts, public school website news, attachments, and WhatsApp
  or SMS as a reply inbox. Replies go through the authenticated private thread.
- General form builder, admission forms, free-text survey responses, and external survey links. This release embeds
  a one-question, single-choice form in an announcement.
- Platform/security, admissions, attendance, billing and statutory notices continue through their owning flows.
  Communication neither assesses a school fee or committee donation nor issues a QRIS code, VA or payment receipt.
  School payment instructions and bills stay in their regulated finance flows. [External systems, payment rails](../architecture/external-systems.md#banks-virtual-accounts-qris-and-gateways)

## Requirements

- FR-001: When a principal or operator creates or edits a draft announcement, the system shall store its title, plain-text body, one audience (school or rombel), optional local template and survey, and selected alert channels. A wali kelas may draft only for their current rombel.
- FR-002: When an authorised staff member publishes a current draft, the system shall resolve the audience once on the current school day, store the semester and eligible guardian–child pairs, publish the announcement and stage alert fan-out in the same transaction. If the audience is empty, exceeds 5,000 pairs or has no current semester, then the system shall refuse publication.
- FR-003: When a signed-in guardian opens announcements, the system shall show published announcements for which their verified account still has at least one eligible snapshot pair. When authorised staff withdraw a published announcement, the system shall hide it from guardians, freeze survey voting and suppress alerts awaiting handoff.
- FR-004: When a guardian or wali kelas opens a thread for a current child, the system shall return the single private conversation for the unit, semester, rombel, child, guardian and current homeroom staff assignment. If either party loses their relation, or that assignment or term ends, then the system shall hide the thread from those participants and prevent further replies.
- FR-005: When an eligible participant posts a plain-text message during service hours, the system shall commit it once, show it to the two participants and stage a generic alert to the other participant. If a post arrives outside service hours or while the thread is held, then the system shall refuse the post and preserve the compose text in the current screen.
- FR-006: When a viewer reports a visible announcement or message for a stated reason, the system shall open one moderation case per target and reporter. When a principal who neither wrote the item nor filed the report decides the case, the system shall record the outcome and reason, and may hide the item and, for a message, close its thread to further posts. Open message reports hold posting in that thread until resolved, unless already closed. A recused principal needs another authorised principal in the same unit.
- FR-007: When an eligible guardian submits a survey choice before close, the system shall record one immutable answer per guardian record and announcement. When the author or principal reads the survey results, the system shall return totals per choice with no respondent identities. If a guardian tries to answer twice with different keys or after close, then the system shall refuse.
- FR-008: When a principal or operator creates a unit template, the system shall store an immutable reusable Indonesian announcement title and body. When they archive it, the system shall remove it from the draft picker. The system shall copy chosen text at draft creation and retain the existing draft and publication when the template is archived.
- FR-009: When an alert becomes eligible for handoff, notify shall verify the live relation, the authority-backed processing purpose, the channel-specific consent, the verified destination revision and any channel suppression in the scoped unit. If an eligible destination is absent, revoked, suppressed, unapproved or changed since staging, then notify shall record it as suppressed and leave the original available only to viewers who still qualify.
- FR-010: When an eligible external alert falls in quiet hours, notify shall defer it to the next permitted opening, recheck live eligibility and expire it after 48 hours from source commit if it has not been handed off. When an authorised guardian requests a channel stop, the system shall apply it before subsequent handoffs, even on entitlement lapse. Previously handed-off alerts cannot be recalled.
- FR-011: When notify sends an external alert, it shall use a generic message with a fixed authenticated entry point and no content from the announcement or thread. If WhatsApp approval, sender binding, provider readiness or a verified email, phone or push destination is missing, then notify shall suppress or expire the affected route and surface the reason. Each explicitly selected channel runs independently.
- FR-012: When notify receives a verified provider status or a definitive lookup result, it shall update the delivery receipt by its scoped submission reference and preserve the evidence for billing reconciliation. If a timeout leaves the result uncertain, then notify shall report it as uncertain and reconcile using that same reference before any further send or credit disposition.
- FR-013: When an eligible WhatsApp or SMS handoff is due, notify shall reserve prepaid credits through 0018 and shall settle against verified supplier charge evidence and release only on proved non-submission or verified unbillable supplier evidence. If credit is insufficient, then notify shall suppress the affected channel, send nothing on it and expose the reason to staff.
- FR-014: When authorised staff open their publication's or thread's delivery history, the system shall return paginated generic receipt states by channel without email addresses, phone numbers, device tokens or provider IDs. A principal's access to private message content is limited to the reported item.
- FR-015: When an operation changes state or discloses sensitive data, the system shall commit the applicable 0009 audit entry before success and retain only permitted metadata. When content reaches its retention deadline, the system shall retire it unless held under an approved records or privacy process.
- FR-016: While the flow is enabled, if Communication is off or lapsed, then its operations shall follow 0006 with the guardian channel-stop exception and new external handoffs shall stop. The system shall continue processing existing provider evidence, outstanding reservations, privacy withdrawals and expiry. Core notices of 0015 shall continue.
- FR-017: When a trusted source receives the same write or provider event twice, the system shall reconcile it against the original submission. If two state changes use the same version, then the system shall apply one and refuse the stale change.

### User Experience

- UX-001: When composing an announcement, show "Seluruh sekolah" or "Rombel", the year and semester, institution name, alert channels, and a separate "Terbitkan pengumuman" confirmation. Staff see "Menunggu", "Diterima penyedia", "Terkirim ke tujuan", "Status belum pasti" and "Tidak dikirim" with accessible text and a reason.
- UX-002: While replies are closed, show "Pesan dapat dikirim pada jam layanan sekolah" and the next opening when there is one. When the connection drops, retain the draft in the current screen, show "Belum terkirim. Coba lagi." and reuse the submission key. Clear sensitive compose text on sign-out and scope switch.
- UX-003: When a guardian opens alert preferences, show how to read the school's current privacy notice and say how to give or withdraw consent through the school. Provide "Hentikan pemberitahuan" per channel and show "Pesan tetap dapat dibaca di Cendekia" after stopping. Consent, device settings and provider delivery are separate states.
- UX-004: When content is visible, expose "Laporkan" with reason choices, and preview survey choices before publishing. When supplying receipt or moderation status, announce changes to assistive technology and keep controls keyboard accessible.

## Business Rules

- BR-001: While a learner has multiple authorised guardians or siblings in the unit, each guardian has independent access and consent. Announcements alert a guardian at most once per selected channel. Private threads are bound to one child and one guardian and never disclose other families, participant contacts or read presence. Staff and guardian actions use distinct verified identities.
- BR-002: While membership, class placement, staff assignment, verified guardian authority or processing consent is missing, the system shall deny the affected scope. A snapshot is an upper bound on recipients, not an enduring grant. A transfer between units, even within a yayasan, conveys no thread, consent or delivery entitlement.
- BR-003: The system shall evaluate service and quiet hours and school days in Asia/Jakarta. It shall store instants in UTC and show school policy times with an explicit WIB label. Unit-local display of timestamps uses the unit zone and its WIB, WITA or WIT label.
- BR-004: The system shall keep learner names, national numbers (NISN, NIK, NPSN, NSM), message text, consent evidence, endpoints and tokens out of delivery copy, provider metadata outside the destination field, telemetry, event payloads, audit changes and URLs. Access and relation checks apply on every authenticated open. Free text is rendered as text; no clickable links.
- BR-005: The system shall use integer rupiah and billing's ledger for prepaid extras. A delivery receipt distinguishes queued, provider acceptance, proved delivery and failure. A supplier acceptance, device receipt or ballot is never evidence that a guardian read or approved a school decision.
- BR-006: The system shall keep published content and survey choices immutable until retention disposal. Moderation changes visibility, not the original or existing votes. Surveys accept no financial, diagnostic, identity or other sensitive data fields. The principal assigns approved subjects and prohibits coercive fees or sensitive survey prompts as school policy. [External systems, §5](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

## Quality Requirements

- NFR-001: The system shall stage at least 95% of alert intents within 60 seconds of publication in a 5,000-pair synthetic unit with a healthy job queue (set by this spec). The target excludes quiet hours, provider latency and unavailable credits.
- NFR-002: The system shall produce zero duplicate chargeable submissions and zero cross-unit disclosures in 1,000 synthetic duplicate, stale and reordered callback or dispatch cases (set by this spec).
- NFR-003: The system shall meet WCAG 2.2 AA on Communication screens and work at 360 CSS pixels without horizontal scrolling (set by the roadmap and this spec). [External systems, §5](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

## User Experience

Staff select rombel and linked guardians using their authorised roster and people views from 0007. Guardians
enter from their verified EP-31 child list. Both clients show the unit name when switching scopes and put reports
in a separate view from private threads. Display school service hours alongside the compose field before input.

## Contract

Paths are relative to `/api/v1/communication`. Tags use `communication`. Each operation uses the Indonesian summary
below and a description of its linked requirement in English. All operations take `X-Unit-ID` and reject body-supplied
scope. Shared errors follow the conventions. Missing or expired sessions receive 401. Invalid cursor syntax, unit, owner or filter binding returns the convention's `400 invalid-cursor` without any rows. Route permissions apply before target selection. A role denied a
permission receives 403. A permitted role outside a relation receives 404.

### Operations (`communication`)

| Operation                          | Method and path                                      | Permission                                                                                                                        | Idempotency   | Success              | Errors (codes)                                                                                                  | Covers                 |
| ---------------------------------- | ---------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- | ------------- | -------------------- | --------------------------------------------------------------------------------------------------------------- | ---------------------- |
| `listSchoolAnnouncements`          | `GET /announcements`                                 | `communication.announcement.read` (scope below)                                                                                   | —             | 200 AnnouncementPage | —                                                                                                               | FR-003                 |
| `getSchoolAnnouncement`            | `GET /announcements/{announcementId}`                | `communication.announcement.read` (scope below)                                                                                   | —             | 200 Announcement     | —                                                                                                               | FR-003, FR-007         |
| `createSchoolAnnouncement`         | `POST /announcements`                                | `communication.announcement.create` (homeroom: own class)                                                                         | key           | 201 Announcement     | `template-unavailable`                                                                                          | FR-001, FR-008         |
| `updateSchoolAnnouncement`         | `PATCH /announcements/{announcementId}`              | `communication.announcement.update` (author with current scope)                                                                   | If-Match      | 200 Announcement     | `communication-state-conflict`                                                                                  | FR-001, FR-017         |
| `publishSchoolAnnouncement`        | `POST /announcements/{announcementId}/publish`       | `communication.announcement.publish` (author with current scope)                                                                  | If-Match, key | 200 Announcement     | `communication-state-conflict`, `semester-required`, `audience-empty`, `audience-limit`, `survey-close-invalid` | FR-002, FR-017         |
| `withdrawSchoolAnnouncement`       | `POST /announcements/{announcementId}/withdraw`      | `communication.announcement.withdraw` (principal or author with current scope)                                                    | If-Match, key | 200 Announcement     | `communication-state-conflict`                                                                                  | FR-003, FR-017         |
| `listGuardianThreads`              | `GET /guardian-threads`                              | `communication.thread.read` (participant)                                                                                         | —             | 200 ThreadPage       | —                                                                                                               | FR-004                 |
| `openGuardianThread`               | `POST /guardian-threads`                             | `communication.thread.create` (current participant)                                                                               | key           | 200 Thread           | `semester-required`                                                                                             | FR-004, FR-017         |
| `listGuardianMessages`             | `GET /guardian-threads/{guardianThreadId}/messages`  | `communication.message.read` (participant)                                                                                        | —             | 200 MessagePage      | —                                                                                                               | FR-004, FR-006         |
| `sendGuardianMessage`              | `POST /guardian-threads/{guardianThreadId}/messages` | `communication.message.create` (participant)                                                                                      | key           | 201 Message          | `service-hours-closed`, `communication-state-conflict`                                                          | FR-005, FR-017         |
| `createCommunicationReport`        | `POST /moderation-cases`                             | `communication.moderation_case.create` (visible item, other author)                                                               | key           | 201 Case             | `report-already-opened`                                                                                         | FR-006, FR-017         |
| `listCommunicationReports`         | `GET /moderation-cases`                              | `communication.moderation_case.read` (principal or own report)                                                                    | —             | 200 CasePage         | —                                                                                                               | FR-006                 |
| `decideCommunicationReport`        | `POST /moderation-cases/{moderationCaseId}/decide`   | `communication.moderation_case.decide` (principal other than item author or reporter)                                             | If-Match, key | 200 Case             | `communication-state-conflict`                                                                                  | FR-006, FR-017         |
| `submitAnnouncementVote`           | `POST /announcements/{announcementId}/votes`         | `communication.survey.vote` (eligible guardian)                                                                                   | key           | 201 Vote             | `survey-closed`, `survey-already-answered`, `survey-choice-invalid`                                             | FR-007, FR-017         |
| `getAnnouncementSurveyResults`     | `GET /announcements/{announcementId}/survey-results` | `communication.survey.read` (principal or author with current scope)                                                              | —             | 200 SurveyResults    | —                                                                                                               | FR-007                 |
| `listCommunicationTemplates`       | `GET /templates`                                     | `communication.template.read` (staff)                                                                                             | —             | 200 TemplatePage     | —                                                                                                               | FR-008                 |
| `createCommunicationTemplate`      | `POST /templates`                                    | `communication.template.create` (principal, operator)                                                                             | key           | 201 Template         | —                                                                                                               | FR-008, FR-017         |
| `archiveCommunicationTemplate`     | `POST /templates/{templateId}/archive`               | `communication.template.archive` (principal, operator)                                                                            | If-Match, key | 200 Template         | `communication-state-conflict`                                                                                  | FR-008, FR-017         |
| `listCommunicationReceipts`        | `GET /delivery-receipts`                             | `communication.delivery_receipt.read` (staff publication owner, principal for announcements, sending wali kelas for own messages) | —             | 200 ReceiptPage      | —                                                                                                               | FR-012, FR-014         |
| `getCommunicationAlertPreferences` | `GET /alert-preferences`                             | `communication.alert_preference.read` (guardian self)                                                                             | —             | 200 Preferences      | —                                                                                                               | FR-009, FR-010         |
| `stopCommunicationAlertChannel`    | `POST /alert-preferences/stop`                       | `communication.alert_preference.stop` (guardian self)                                                                             | key           | 200 Preferences      | —                                                                                                               | FR-010, FR-016, FR-017 |

| operationId                      | Summary                        | Request body       |
| -------------------------------- | ------------------------------ | ------------------ |
| listSchoolAnnouncements          | Lihat daftar pengumuman        | —                  |
| getSchoolAnnouncement            | Baca pengumuman                | —                  |
| createSchoolAnnouncement         | Buat draf pengumuman           | AnnouncementCreate |
| updateSchoolAnnouncement         | Ubah draf pengumuman           | AnnouncementPatch  |
| publishSchoolAnnouncement        | Terbitkan pengumuman           | —                  |
| withdrawSchoolAnnouncement       | Tarik pengumuman               | Reason             |
| listGuardianThreads              | Lihat percakapan wali          | —                  |
| openGuardianThread               | Buka percakapan wali           | ThreadOpen         |
| listGuardianMessages             | Baca pesan wali                | —                  |
| sendGuardianMessage              | Kirim pesan wali               | MessageCreate      |
| createCommunicationReport        | Laporkan pengumuman atau pesan | CaseCreate         |
| listCommunicationReports         | Lihat daftar laporan           | —                  |
| decideCommunicationReport        | Putuskan laporan               | CaseDecision       |
| submitAnnouncementVote           | Kirim jawaban survei           | VoteCreate         |
| getAnnouncementSurveyResults     | Lihat hasil survei             | —                  |
| listCommunicationTemplates       | Lihat daftar templat           | —                  |
| createCommunicationTemplate      | Buat templat pengumuman        | TemplateCreate     |
| archiveCommunicationTemplate     | Arsipkan templat pengumuman    | —                  |
| listCommunicationReceipts        | Lihat status pengiriman        | —                  |
| getCommunicationAlertPreferences | Lihat pilihan pemberitahuan    | —                  |
| stopCommunicationAlertChannel    | Hentikan pemberitahuan         | ChannelStop        |

Principal and operator can read unit announcements, including drafts and withdrawn items. Homeroom staff read
staff copies for their current rombel. Guardians read published copies via BR-002. Staff edits, publication and
withdrawal use the existing **and** proposed audience when checking author scope. Operators cannot inspect private
threads or reports. A reporter sees their own case metadata only. Listing private case metadata through the reporter view still requires current participant scope. A non-recused principal sees the one reported item as
`reportedText`; a recused principal sees only their own reporter view, if any. Individual votes and message
threads are not available through principal or foundation reads. Every role other than those listed is denied.
Access derives participants from the subject in scope, never from user-supplied account IDs.

All lists take `limit` and `cursor`. Default ordering is `createdAt DESC, id DESC`; messages use
`createdAt ASC, id ASC`. Cursors are opaque and bound to the subject, unit, operation, filters and sort tuple.
`listSchoolAnnouncements` optionally filters by `status` and `classGroupId`; `listCommunicationReports` by
`status`; `listCommunicationTemplates` by `status` (default `active`). Receipts require exactly one
`announcementId` or `guardianMessageId`, with optional `channel` and `state`. Non-owned sources return 404
before paging. All non-list reads without a body use the path ID where declared. The EP-31 app uses
`listSchoolAnnouncements` and `getSchoolAnnouncement` with the same current-audience check. These operations
serve mobile announcement reads in 0025. Mobile scope still requires its own
verified session and disclosure authority.

For POSTs marked key, keep the first committed response for seven days. Scope the key to unit, actor account and
operation. Include the path, normalised body (or empty) and originating version in the fingerprint. Authorise against
current unit and source access before replaying. Replay before the version/state comparison, returning
`Idempotent-Replayed: true`. A changed fingerprint gives 422. PATCH replaces entire supplied nested fields.
Absent or null means unchanged. To remove a survey, set `removeSurvey: true` with no survey. PATCH requires at
least one non-null field and returns the new version. Success responses for versioned single resources include
`ETag: "3"`. Apply `If-Match` to the current version for every row marked If-Match.

### Schemas

```yaml
components:
  schemas:
    Id: { "type": "string", "maxLength": 36, "format": "uuid" }
    Instant: { "type": "string", "maxLength": 35, "format": "date-time", "pattern": "Z$" }
    Version: { "type": "integer", "format": "int32", "minimum": 1 }
    Cursor: { "type": "string", "maxLength": 1024, "minLength": 1 }
    Limit: { "type": "integer", "format": "int32", "minimum": 1, "maximum": 200, "default": 50 }
    IdempotencyKey: { "type": "string", "maxLength": 64, "pattern": "^[A-Za-z0-9_-]{1,64}$" }
    VersionTag: { "type": "string", "maxLength": 12, "pattern": '^"[1-9][0-9]{0,9}"$' }
    Count: { "type": "integer", "format": "int32", "minimum": 0 }
    Title:
      {
        "type": "string",
        "maxLength": 120,
        "minLength": 1,
        "pattern": "^[^\\x00-\\x1f\\x7f-\\x9f]*$",
      }
    Body:
      {
        "type": "string",
        "maxLength": 2000,
        "minLength": 1,
        "pattern": "^[^\\x00-\\x1f\\x7f-\\x9f]*$",
      }
    Question:
      {
        "type": "string",
        "maxLength": 160,
        "minLength": 1,
        "pattern": "^[^\\x00-\\x1f\\x7f-\\x9f]*$",
      }
    ReasonText:
      {
        "type": "string",
        "maxLength": 200,
        "minLength": 10,
        "pattern": "^[^\\x00-\\x1f\\x7f-\\x9f]*$",
      }
    Channel: { "type": "string", "maxLength": 8, "enum": ["whatsapp", "sms", "email", "push"] }
    AnnouncementStatus:
      { "type": "string", "maxLength": 9, "enum": ["draft", "published", "withdrawn"] }
    ThreadStatus: { "type": "string", "maxLength": 6, "enum": ["open", "held", "closed"] }
    CaseStatus: { "type": "string", "maxLength": 9, "enum": ["open", "dismissed", "upheld"] }
    CaseReason:
      {
        "type": "string",
        "maxLength": 21,
        "enum": ["harassment", "personal_data", "inappropriate_content", "other"],
      }
    CaseOutcome:
      { "type": "string", "maxLength": 21, "enum": ["dismiss", "hide", "hide_and_close_thread"] }
    TargetKind: { "type": "string", "maxLength": 12, "enum": ["announcement", "message"] }
    TemplateStatus: { "type": "string", "maxLength": 8, "enum": ["active", "archived"] }
    DeliveryState:
      {
        "type": "string",
        "maxLength": 10,
        "enum":
          [
            "queued",
            "deferred",
            "accepted",
            "delivered",
            "uncertain",
            "failed",
            "suppressed",
            "expired",
          ],
      }
    DeliveryReason:
      {
        "type": "string",
        "maxLength": 23,
        "enum":
          [
            "quiet_hours",
            "ineligible",
            "destination_unavailable",
            "channel_unapproved",
            "credit_insufficient",
            "provider_unavailable",
            "provider_rejected",
            "provider_timeout",
            "source_unavailable",
            "entitlement_inactive",
            "expired",
          ],
      }
    ScopeKind: { "type": "string", "maxLength": 11, "enum": ["school", "class_group"] }
    Audience:
      {
        "oneOf":
          [
            {
              "type": "object",
              "additionalProperties": false,
              "required": ["kind"],
              "properties": { "kind": { "type": "string", "maxLength": 6, "const": "school" } },
            },
            {
              "type": "object",
              "additionalProperties": false,
              "required": ["kind", "classGroupId"],
              "properties":
                {
                  "kind": { "type": "string", "maxLength": 11, "const": "class_group" },
                  "classGroupId": { "$ref": "#/components/schemas/Id" },
                },
            },
          ],
      }
    SurveyDraft:
      type: "object"
      additionalProperties: false
      required: ["question", "options", "closesAt"]
      properties:
        question: { "$ref": "#/components/schemas/Question" }
        options:
          {
            "type": "array",
            "maxItems": 6,
            "items":
              {
                "type": "string",
                "maxLength": 80,
                "minLength": 1,
                "pattern": "^[^\\x00-\\x1f\\x7f-\\x9f]*$",
              },
            "minItems": 2,
            "uniqueItems": true,
          }
        closesAt: { "$ref": "#/components/schemas/Instant" }
    SurveyOption:
      type: "object"
      additionalProperties: false
      required: ["number", "label"]
      properties:
        number: { "type": "integer", "format": "int32", "minimum": 1, "maximum": 6 }
        label:
          {
            "type": "string",
            "maxLength": 80,
            "minLength": 1,
            "pattern": "^[^\\x00-\\x1f\\x7f-\\x9f]*$",
          }
    Survey:
      type: "object"
      additionalProperties: false
      required: ["question", "options", "closesAt", "votingOpen"]
      properties:
        question: { "$ref": "#/components/schemas/Question" }
        options:
          {
            "type": "array",
            "maxItems": 6,
            "items": { "$ref": "#/components/schemas/SurveyOption" },
            "minItems": 2,
          }
        closesAt: { "$ref": "#/components/schemas/Instant" }
        votingOpen: { "type": "boolean" }
        myChoice: { "type": "integer", "format": "int32", "minimum": 1, "maximum": 6 }
    AnnouncementCreate:
      type: "object"
      additionalProperties: false
      required: ["audience", "channels"]
      properties:
        audience: { "$ref": "#/components/schemas/Audience" }
        channels:
          {
            "type": "array",
            "maxItems": 4,
            "items": { "$ref": "#/components/schemas/Channel" },
            "uniqueItems": true,
          }
        title: { "$ref": "#/components/schemas/Title" }
        body: { "$ref": "#/components/schemas/Body" }
        templateId: { "$ref": "#/components/schemas/Id" }
        survey: { "$ref": "#/components/schemas/SurveyDraft" }
      oneOf:
        [
          {
            "required": ["templateId"],
            "not": { "anyOf": [{ "required": ["title"] }, { "required": ["body"] }] },
          },
          { "required": ["title", "body"], "not": { "required": ["templateId"] } },
        ]
    AnnouncementPatch:
      type: "object"
      additionalProperties: false
      properties:
        audience: { "$ref": "#/components/schemas/Audience" }
        channels:
          {
            "type": "array",
            "maxItems": 4,
            "items": { "$ref": "#/components/schemas/Channel" },
            "uniqueItems": true,
          }
        title: { "$ref": "#/components/schemas/Title" }
        body: { "$ref": "#/components/schemas/Body" }
        survey: { "$ref": "#/components/schemas/SurveyDraft" }
        removeSurvey: { "type": "boolean", "const": true }
      minProperties: 1
      not: { "required": ["survey", "removeSurvey"] }
    Announcement:
      type: "object"
      additionalProperties: false
      required: ["id", "title", "body", "audience", "channels", "status", "createdAt", "version"]
      properties:
        id: { "$ref": "#/components/schemas/Id" }
        title: { "$ref": "#/components/schemas/Title" }
        body: { "$ref": "#/components/schemas/Body" }
        audience: { "$ref": "#/components/schemas/Audience" }
        channels:
          {
            "type": "array",
            "maxItems": 4,
            "items": { "$ref": "#/components/schemas/Channel" },
            "uniqueItems": true,
          }
        status: { "$ref": "#/components/schemas/AnnouncementStatus" }
        createdAt: { "$ref": "#/components/schemas/Instant" }
        version: { "$ref": "#/components/schemas/Version" }
        templateId: { "$ref": "#/components/schemas/Id" }
        semesterId: { "$ref": "#/components/schemas/Id" }
        publishedAt: { "$ref": "#/components/schemas/Instant" }
        withdrawnAt: { "$ref": "#/components/schemas/Instant" }
        survey: { "$ref": "#/components/schemas/Survey" }
    Reason:
      type: "object"
      additionalProperties: false
      required: ["reason"]
      properties:
        reason: { "$ref": "#/components/schemas/ReasonText" }
    ThreadOpen:
      type: "object"
      additionalProperties: false
      required: ["studentId"]
      properties:
        studentId: { "$ref": "#/components/schemas/Id" }
        guardianId:
          {
            "$ref": "#/components/schemas/Id",
            "description": "Required for homeroom staff. Omit for guardians.",
          }
    Thread:
      type: "object"
      additionalProperties: false
      required:
        [
          "id",
          "studentId",
          "classGroupId",
          "semesterId",
          "status",
          "canSend",
          "createdAt",
          "version",
        ]
      properties:
        id: { "$ref": "#/components/schemas/Id" }
        studentId: { "$ref": "#/components/schemas/Id" }
        classGroupId: { "$ref": "#/components/schemas/Id" }
        semesterId: { "$ref": "#/components/schemas/Id" }
        status: { "$ref": "#/components/schemas/ThreadStatus" }
        canSend: { "type": "boolean" }
        nextServiceOpensAt: { "$ref": "#/components/schemas/Instant" }
        createdAt: { "$ref": "#/components/schemas/Instant" }
        version: { "$ref": "#/components/schemas/Version" }
    MessageCreate:
      type: "object"
      additionalProperties: false
      required: ["body"]
      properties:
        body: { "$ref": "#/components/schemas/Body" }
    Message:
      type: "object"
      additionalProperties: false
      required: ["id", "threadId", "authorKind", "visibility", "createdAt", "version"]
      properties:
        id: { "$ref": "#/components/schemas/Id" }
        threadId: { "$ref": "#/components/schemas/Id" }
        authorKind: { "type": "string", "maxLength": 8, "enum": ["homeroom", "guardian"] }
        visibility: { "type": "string", "maxLength": 7, "enum": ["visible", "hidden"] }
        body:
          {
            "$ref": "#/components/schemas/Body",
            "description": "Omitted for a moderation tombstone.",
          }
        createdAt: { "$ref": "#/components/schemas/Instant" }
        version: { "$ref": "#/components/schemas/Version" }
    CaseCreate:
      type: "object"
      additionalProperties: false
      required: ["targetKind", "targetId", "reason"]
      properties:
        targetKind: { "$ref": "#/components/schemas/TargetKind" }
        targetId: { "$ref": "#/components/schemas/Id" }
        reason: { "$ref": "#/components/schemas/CaseReason" }
    CaseDecision:
      type: "object"
      additionalProperties: false
      required: ["outcome", "reason"]
      properties:
        outcome: { "$ref": "#/components/schemas/CaseOutcome" }
        reason: { "$ref": "#/components/schemas/ReasonText" }
    Case:
      type: "object"
      additionalProperties: false
      required: ["id", "targetKind", "targetId", "reason", "status", "createdAt", "version"]
      properties:
        id: { "$ref": "#/components/schemas/Id" }
        targetKind: { "$ref": "#/components/schemas/TargetKind" }
        targetId: { "$ref": "#/components/schemas/Id" }
        reason: { "$ref": "#/components/schemas/CaseReason" }
        status: { "$ref": "#/components/schemas/CaseStatus" }
        createdAt: { "$ref": "#/components/schemas/Instant" }
        version: { "$ref": "#/components/schemas/Version" }
        reportedText:
          {
            "type": "string",
            "maxLength": 2121,
            "description": "Principal evidence only. Omit if expired.",
          }
        outcome: { "$ref": "#/components/schemas/CaseOutcome" }
        decidedAt: { "$ref": "#/components/schemas/Instant" }
    VoteCreate:
      type: "object"
      additionalProperties: false
      required: ["choice"]
      properties:
        choice: { "type": "integer", "format": "int32", "minimum": 1, "maximum": 6 }
    Vote:
      type: "object"
      additionalProperties: false
      required: ["id", "announcementId", "choice", "submittedAt"]
      properties:
        id: { "$ref": "#/components/schemas/Id" }
        announcementId: { "$ref": "#/components/schemas/Id" }
        choice: { "type": "integer", "format": "int32", "minimum": 1, "maximum": 6 }
        submittedAt: { "$ref": "#/components/schemas/Instant" }
    SurveyCount:
      type: "object"
      additionalProperties: false
      required: ["choice", "count"]
      properties:
        choice: { "type": "integer", "format": "int32", "minimum": 1, "maximum": 6 }
        count: { "$ref": "#/components/schemas/Count" }
    SurveyResults:
      type: "object"
      additionalProperties: false
      required: ["announcementId", "votingOpen", "counts"]
      properties:
        announcementId: { "$ref": "#/components/schemas/Id" }
        votingOpen: { "type": "boolean" }
        counts:
          {
            "type": "array",
            "maxItems": 6,
            "items": { "$ref": "#/components/schemas/SurveyCount" },
            "minItems": 2,
          }
    TemplateCreate:
      type: "object"
      additionalProperties: false
      required: ["name", "title", "body"]
      properties:
        name:
          {
            "type": "string",
            "maxLength": 80,
            "minLength": 1,
            "pattern": "^[^\\x00-\\x1f\\x7f-\\x9f]*$",
          }
        title: { "$ref": "#/components/schemas/Title" }
        body: { "$ref": "#/components/schemas/Body" }
    Template:
      type: "object"
      additionalProperties: false
      required: ["id", "name", "title", "body", "status", "createdAt", "version"]
      properties:
        id: { "$ref": "#/components/schemas/Id" }
        name:
          {
            "type": "string",
            "maxLength": 80,
            "minLength": 1,
            "pattern": "^[^\\x00-\\x1f\\x7f-\\x9f]*$",
          }
        title: { "$ref": "#/components/schemas/Title" }
        body: { "$ref": "#/components/schemas/Body" }
        status: { "$ref": "#/components/schemas/TemplateStatus" }
        createdAt: { "$ref": "#/components/schemas/Instant" }
        version: { "$ref": "#/components/schemas/Version" }
    Receipt:
      type: "object"
      additionalProperties: false
      required: ["id", "channel", "state", "createdAt", "updatedAt", "version"]
      properties:
        id: { "$ref": "#/components/schemas/Id" }
        channel: { "$ref": "#/components/schemas/Channel" }
        state: { "$ref": "#/components/schemas/DeliveryState" }
        createdAt: { "$ref": "#/components/schemas/Instant" }
        updatedAt: { "$ref": "#/components/schemas/Instant" }
        version: { "$ref": "#/components/schemas/Version" }
        reason: { "$ref": "#/components/schemas/DeliveryReason" }
        nextAttemptAt: { "$ref": "#/components/schemas/Instant" }
    ChannelStop:
      type: "object"
      additionalProperties: false
      required: ["channel"]
      properties:
        channel: { "$ref": "#/components/schemas/Channel" }
    ChannelPreference:
      type: "object"
      additionalProperties: false
      required: ["channel", "stopped"]
      properties:
        channel: { "$ref": "#/components/schemas/Channel" }
        stopped: { "type": "boolean" }
    Preferences:
      type: "object"
      additionalProperties: false
      required: ["channels"]
      properties:
        channels:
          {
            "type": "array",
            "maxItems": 4,
            "items": { "$ref": "#/components/schemas/ChannelPreference" },
            "minItems": 4,
          }
    ProblemField:
      type: "object"
      additionalProperties: false
      required: ["location", "message"]
      properties:
        location: { "type": "string", "maxLength": 160 }
        message: { "type": "string", "maxLength": 200 }
    CommunicationProblem:
      type: "object"
      additionalProperties: false
      required: ["type", "title", "status"]
      properties:
        type: { "type": "string", "maxLength": 200, "format": "uri" }
        title: { "type": "string", "maxLength": 160 }
        status: { "type": "integer", "format": "int32", "minimum": 400, "maximum": 599 }
        detail: { "type": "string", "maxLength": 300 }
        instance: { "type": "string", "maxLength": 200, "format": "uri-reference" }
        errors:
          {
            "type": "array",
            "maxItems": 50,
            "items": { "$ref": "#/components/schemas/ProblemField" },
          }
        currentVersion: { "$ref": "#/components/schemas/Version" }
        nextServiceOpensAt: { "$ref": "#/components/schemas/Instant" }
    AnnouncementPage:
      type: "object"
      additionalProperties: false
      required: ["items"]
      properties:
        items:
          {
            "type": "array",
            "maxItems": 200,
            "items": { "$ref": "#/components/schemas/Announcement" },
          }
        nextCursor: { "$ref": "#/components/schemas/Cursor" }
    ThreadPage:
      type: "object"
      additionalProperties: false
      required: ["items"]
      properties:
        items:
          { "type": "array", "maxItems": 200, "items": { "$ref": "#/components/schemas/Thread" } }
        nextCursor: { "$ref": "#/components/schemas/Cursor" }
    MessagePage:
      type: "object"
      additionalProperties: false
      required: ["items"]
      properties:
        items:
          { "type": "array", "maxItems": 200, "items": { "$ref": "#/components/schemas/Message" } }
        nextCursor: { "$ref": "#/components/schemas/Cursor" }
    CasePage:
      type: "object"
      additionalProperties: false
      required: ["items"]
      properties:
        items:
          { "type": "array", "maxItems": 200, "items": { "$ref": "#/components/schemas/Case" } }
        nextCursor: { "$ref": "#/components/schemas/Cursor" }
    TemplatePage:
      type: "object"
      additionalProperties: false
      required: ["items"]
      properties:
        items:
          { "type": "array", "maxItems": 200, "items": { "$ref": "#/components/schemas/Template" } }
        nextCursor: { "$ref": "#/components/schemas/Cursor" }
    ReceiptPage:
      type: "object"
      additionalProperties: false
      required: ["items"]
      properties:
        items:
          { "type": "array", "maxItems": 200, "items": { "$ref": "#/components/schemas/Receipt" } }
        nextCursor: { "$ref": "#/components/schemas/Cursor" }
    PageQuery:
      type: "object"
      additionalProperties: false
      properties:
        limit: { "$ref": "#/components/schemas/Limit" }
        cursor: { "$ref": "#/components/schemas/Cursor" }
    AnnouncementQuery:
      type: "object"
      additionalProperties: false
      properties:
        limit: { "$ref": "#/components/schemas/Limit" }
        cursor: { "$ref": "#/components/schemas/Cursor" }
        status: { "$ref": "#/components/schemas/AnnouncementStatus" }
        classGroupId: { "$ref": "#/components/schemas/Id" }
    CaseQuery:
      type: "object"
      additionalProperties: false
      properties:
        limit: { "$ref": "#/components/schemas/Limit" }
        cursor: { "$ref": "#/components/schemas/Cursor" }
        status: { "$ref": "#/components/schemas/CaseStatus" }
    TemplateQuery:
      type: "object"
      additionalProperties: false
      properties:
        limit: { "$ref": "#/components/schemas/Limit" }
        cursor: { "$ref": "#/components/schemas/Cursor" }
        status: { "$ref": "#/components/schemas/TemplateStatus" }
    ReceiptQuery:
      type: "object"
      additionalProperties: false
      properties:
        limit: { "$ref": "#/components/schemas/Limit" }
        cursor: { "$ref": "#/components/schemas/Cursor" }
        announcementId: { "$ref": "#/components/schemas/Id" }
        guardianMessageId: { "$ref": "#/components/schemas/Id" }
        channel: { "$ref": "#/components/schemas/Channel" }
        state: { "$ref": "#/components/schemas/DeliveryState" }
      oneOf:
        [
          { "required": ["announcementId"], "not": { "required": ["guardianMessageId"] } },
          { "required": ["guardianMessageId"], "not": { "required": ["announcementId"] } },
        ]
```

Schema mapping: query parameters use the properties of `AnnouncementQuery`, `CaseQuery`, `TemplateQuery` and
`ReceiptQuery` for their respective lists, or `PageQuery` for other lists. Path IDs and `X-Unit-ID` use `Id`.
Headers marked key and If-Match use `IdempotencyKey` and `VersionTag`. A state action with no body accepts
an empty request only. All failures use `CommunicationProblem` with `application/problem+json`. Trim and test
plain text for blank content. For a survey, reject choices equal after normalising whitespace and case, number
them 1–6 in submitted order, and report counts in the same order. For announcement drafts, `semesterId` is omitted.
For guardian responses, omit `templateId` and `channels` would disclose the staff plan, so return an empty array.
`myChoice` is present only for the viewing guardian after they vote. `reportedText` is the body for a message or
title, line feed and body for an announcement. Preferences reflect the guardian's unit-wide self-service stop only.
All specified instants use UTC with a trailing Z. Normalise explicit null on optional inputs to absence before
fingerprinting and constraint checks.

### Errors

| Code                           | Status | Title (shown to users)                                  | When                                                                                |
| ------------------------------ | ------ | ------------------------------------------------------- | ----------------------------------------------------------------------------------- |
| `template-unavailable`         | 409    | Templat ini sudah diarsipkan                            | Same-unit template archived before selection. Unknown or other-unit ID gives 404.   |
| `communication-state-conflict` | 409    | Tindakan ini tidak dapat dilakukan pada status saat ini | State does not allow the requested transition, including held or closed thread.     |
| `semester-required`            | 422    | Semester aktif belum tersedia                           | Roster finds no current semester.                                                   |
| `audience-empty`               | 422    | Tidak ada wali murid yang dapat menerima                | No eligible guardian–child pair.                                                    |
| `audience-limit`               | 422    | Penerima melebihi batas pengumuman                      | More than 5,000 eligible pairs.                                                     |
| `survey-close-invalid`         | 422    | Periksa waktu penutupan survei                          | Close must follow publication and fall no later than 30 days after publication.     |
| `service-hours-closed`         | 409    | Pesan dapat dikirim pada jam layanan sekolah            | Outside service hours. Include `nextServiceOpensAt` when calculable.                |
| `report-already-opened`        | 409    | Laporan untuk pesan atau pengumuman ini sudah tercatat  | Existing case for the same target and verified actor, including decided cases.      |
| `survey-closed`                | 409    | Survei sudah ditutup                                    | Deadline reached. Withdrawn or inaccessible announcements return 404 for guardians. |
| `survey-already-answered`      | 409    | Jawaban Anda sudah tercatat                             | Guardian already voted under another key.                                           |
| `survey-choice-invalid`        | 422    | Pilih salah satu jawaban yang tersedia                  | Number is missing from the published options.                                       |

Outside-system send errors appear in receipts. A failure reading a prerequisite during publication or a user
operation uses the platform service failure response and rolls back. Never represent such a failure as a verified
absence of consent, recipient or credit.

### Events

| Event                                  | Published when                                         | Payload                               | Consumers                                                        |
| -------------------------------------- | ------------------------------------------------------ | ------------------------------------- | ---------------------------------------------------------------- |
| `communication.announcement_published` | FR-002 commits the publication and its frozen audience | `AnnouncementPublishedV1`             | communication fan-out worker                                     |
| `communication.message_created`        | FR-005 commits the message                             | `GuardianMessageCreatedV1`            | communication message alert worker                               |
| `communication.moderation_case_opened` | FR-006 opens a case                                    | `CommunicationModerationCaseOpenedV1` | communication queues a generic principal inbox notice via notify |

Consumed in unit scope with `event.Once` keyed by event ID, plus a unique source/destination key per alert:

| Event                      | Owner                                                     | Payload                             | Effect                                                                                        |
| -------------------------- | --------------------------------------------------------- | ----------------------------------- | --------------------------------------------------------------------------------------------- |
| `people.guardian_unlinked` | [0007 Events](0007-school-structure-and-people.md#events) | `GuardianLinkChangedV1` as declared | Wake pending-alert evaluation for that guardian–child pair. Live checks remain authoritative. |
| `roster.enrolment_changed` | [0007 Events](0007-school-structure-and-people.md#events) | `EnrolmentChangedV1` as declared    | Wake pending-alert evaluation for that pupil. Live checks remain authoritative.               |

Fan-out uses bounded jobs keyed by source and page. Record the event and schedule the first page atomically. Each page
commits its dispatch intents and continuation together. Authenticated records may be read before the first intent is staged.
Provider callbacks are handled by notify. Communication reads notify receipts by source, with no second delivery ledger.

```yaml
components:
  schemas:
    AnnouncementPublishedV1:
      type: object
      required: [schema_version, unit_id, announcement_id, semester_id]
      properties:
        schema_version: { type: integer, const: 1 }
        unit_id: { type: string, format: uuid, maxLength: 36 }
        announcement_id: { type: string, format: uuid, maxLength: 36 }
        semester_id: { type: string, format: uuid, maxLength: 36 }
    GuardianMessageCreatedV1:
      type: object
      required: [schema_version, unit_id, message_id]
      properties:
        schema_version: { type: integer, const: 1 }
        unit_id: { type: string, format: uuid, maxLength: 36 }
        message_id: { type: string, format: uuid, maxLength: 36 }
    CommunicationModerationCaseOpenedV1:
      type: object
      required: [schema_version, unit_id, case_id]
      properties:
        schema_version: { type: integer, const: 1 }
        unit_id: { type: string, format: uuid, maxLength: 36 }
        case_id: { type: string, format: uuid, maxLength: 36 }
```

### Module contracts

#### Exposed by communication

`communication/contract.go` registers a source guard with notify. Notify invokes the registered interface inside
a unit-scoped handoff transaction. Both scopes and the source's registered owner must match. Registration is
by namespace and avoids notify importing communication. The only exposed implementation is the handoff guard.

```go
type AlertGuard struct { /* module-owned service */ }

func (g *AlertGuard) CheckAlert(ctx context.Context, tx pgx.Tx, alert notify.SchoolAlert, now time.Time) (notify.AlertDecision, error)
```

#### Module contracts consumed

As declared:

- 0003 `auth.Subject(ctx context.Context) (auth.AccountID, bool)` for the signed-in account.
- 0004 `org.Unit(ctx context.Context, id org.UnitID) (org.UnitInfo, error)` for the display time zone and unit label.
- 0005 `access.Can(ctx context.Context, permission string, target access.Target) error`,
  `access.Filter(ctx context.Context, permission string, on value.Date) (access.Filter, error)`,
  `access.CurrentStaff(ctx context.Context) (value.ID, error)`, and `access.HoldersOf(ctx context.Context,
  permission string, target access.Target) ([]value.ID, error)` for eligible principals on a moderation case.
- 0006 `entitlement.Check(ctx context.Context, module string, write bool) error` and the kernel flag store.
- 0007 `roster.CurrentSemester(ctx context.Context, on value.Date) (roster.SemesterInfo, error)`,
  `roster.StudentsIn(ctx context.Context, c roster.ClassGroupID, on value.Date) ([]people.StudentID, error)`,
  `roster.ClassGroupOf(ctx context.Context, s people.StudentID, on value.Date) (roster.ClassGroupID, error)`,
  `roster.HomeroomOf(ctx context.Context, c roster.ClassGroupID, on value.Date) (people.StaffID, error)`,
  `people.Student(ctx context.Context, id people.StudentID) (people.StudentInfo, error)`,
  `people.GuardiansOf(ctx context.Context, id people.StudentID) ([]people.GuardianInfo, error)`, and
  `people.GuardianAuthority(ctx context.Context, student people.StudentID, guardian people.GuardianID,
  on value.Date) (value.ID, value.Date, *value.Date, error)`.
- 0009 `privacy.HasConsent(ctx context.Context, student people.StudentID, guardian people.GuardianID,
  purpose string) (bool, error)`, `audit.Record(ctx context.Context, tx pgx.Tx, e audit.Entry) error`, and
  `audit.RecordRead(ctx context.Context, r audit.Read) error`. The unit uses 0009's existing consent-purpose and
  decision operations and keeps signed evidence there. Use `guardian_email` for legacy notices only. Communication uses the dedicated purpose codes below.
- 0010 `setting.Policy(ctx context.Context, key string, on value.Date, out any) error` and `setting.KeyDef`.
- 0015 `notify.Enqueue(ctx context.Context, tx pgx.Tx, m notify.Message) error` for the generic moderation
  notice to eligible staff, in-app only, batches of 50 with source deduplication.
- 0025 `auth.GuardianBinding(ctx context.Context, account auth.AccountID) (auth.MobileGuardianBinding, error)`,
  `auth.GuardianAccountInUnit(ctx context.Context, guardian people.GuardianID) (auth.AccountID, error)`,
  `auth.MobileSessionForDelivery(ctx context.Context, sessionID value.ID, account auth.AccountID) (auth.MobileSessionInfo, error)`,
  and the verified unit-scoped device subscription and push adapter. Apply `access.AuthoriseMobileChild(ctx context.Context,
  child people.StudentID, purpose string) (access.MobileChildAuthorisation, error)` for requests that read or write
  a mobile child's records and the 0025 session and current-role checks before push.
- 0018 `billing.PrepaidExtras` for the notify worker. Feature ownership is explicit in configuration.

```go
ReserveExtra(ctx context.Context, featureKey, sourceKey string, quantity int32) (billing.ExtrasReservation, error)
SettleExtra(ctx context.Context, reservationID value.ID, providerReference string, confirmedAmount value.Rupiah) (value.ID, error)
ReleaseExtra(ctx context.Context, reservationID value.ID, evidenceID value.ID) error
```

Requested additions:

| Owner                               | Addition                                                                                                                                                                                                                                                                         | Behaviour                                                                                                                                                                                               |
| ----------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| access (declared in spec 0005)      | Seed the operation permissions above for the listed roles and extend Access with verified guardian scope, participant, publication-audience and recusal relations.                                                                                                               | Authorise account-to-guardian linkage from EP-31 and keep staff and guardian views distinct. The source of private-record and announcement snapshot facts is communication, after tenant filtering.     |
| entitlement (declared in spec 0006) | Exact-route exemption for the authenticated guardian stop operation.                                                                                                                                                                                                             | Apply the identity, scope and permission guards while accepting stop in every entitlement state. Other paid routes keep the normal guard.                                                               |
| roster (declared in spec 0007)      | `StudentsForSchoolAudience(ctx context.Context, on value.Date, after people.StudentID, limit int32) ([]people.StudentID, error)` and `HomeroomAssignment(ctx context.Context, c roster.ClassGroupID, on value.Date) (assignmentID value.ID, staffID people.StaffID, err error)`. | Active enrolled students only, ascending by StudentID, limit 1–500, zero after on first page. The assignment ID identifies one dated assignment entry. Publication uses one consistent tenant snapshot. |
| notify (declared in spec 0015)      | Source-specific queue, guard and receipt contracts below, plus the fixed generic templates, verified destinations, push token lifecycle integration with EP-31, and channel adapters.                                                                                            | Own staff inbox and all external transport. Extend existing email handling and suppression. WhatsApp and SMS sender approval, generic payloads, receipt verification and prepaid settlement live here.  |
| privacy (declared in spec 0009)     | Register separate child/guardian purposes `communication_in_app`, `communication_whatsapp`, `communication_sms`, `communication_email`, `communication_push`.                                                                                                                    | Register through the existing purpose workflow under the controller's notice, with no migration of imported contacts into consent. Apply the existing authority and withdrawal rules.                   |
| setting (declared in spec 0010)     | Register the Communication keys below.                                                                                                                                                                                                                                           | Effective day, unit scope and validation use 0010 policy conventions.                                                                                                                                   |
| audit (declared in spec 0009)       | Extend the action/field allowlist for this spec.                                                                                                                                                                                                                                 | Record state, versions, enum outcomes, and counts. Redact reasons supplied as text, message bodies, template bodies, ballot contents on individual writes, addresses, and provider references.          |

Guardian access resolves the signed-in account through 0025's `GuardianBinding` and uses 0005's active
guardian role to evaluate the Communication relation. For mobile requests, apply 0025's `mobile_view`
consent in addition to the Communication purpose. For a publication, at least one current snapshot pair
must meet both consent checks before mobile access. The contract story can use synthetic guardian actors
until EP-31 integration is approved.

Notify extension (0015 owns the supporting types, adapter details and any ingress). Account IDs are verified by
the notify destination service and EP-31. A `Recipient` identifies one adult in the scoped unit.

```go
// notify/contract.go additions
type SchoolRecipient struct {
    GuardianID *people.GuardianID
    StaffID    *people.StaffID // exactly one recipient ID is set
}
type SchoolAlert struct {
    SourceKind string // announcement or guardian_message
    SourceID value.ID
    Recipient SchoolRecipient
    Channel string // whatsapp, sms, email or push
    DestinationRevision *value.ID // nil if no verified endpoint at staging
    ExpiresAt time.Time
}
type AlertDecision struct {
    SuppressReason string // receipt reason enum or empty
    DeferUntil *time.Time  // mutually exclusive with suppression
}
type SchoolAlertGuard interface {
    CheckAlert(ctx context.Context, tx pgx.Tx, alert SchoolAlert, now time.Time) (AlertDecision, error)
}
type SchoolAlertReceipt struct {
    ID value.ID
    Channel, State, Reason string
    CreatedAt, UpdatedAt time.Time
    NextAttemptAt *time.Time
    Version int32
}
type SchoolReceiptQuery struct {
    SourceKind string
    SourceID value.ID
    Channel, State string // empty means any
    BeforeCreatedAt *time.Time
    BeforeID *value.ID
    Limit int32 // 1–201, including lookahead
}
type SchoolAlerts interface {
    DestinationRevision(ctx context.Context, to SchoolRecipient, channel string) (*value.ID, error)
    EnqueueSchoolAlert(ctx context.Context, tx pgx.Tx, in SchoolAlert) error
    SchoolAlertReceipts(ctx context.Context, q SchoolReceiptQuery) ([]SchoolAlertReceipt, error)
}
```

The 0025 app consumes the owner announcement HTTP operations and the push worker consumes the source guard above.
Communication uses one outbox-to-notify handoff through `EnqueueSchoolAlert`.
Reuse 0025 device subscriptions and generic push transport. Extend its source-kind and eligibility wiring for
guardian messages and produce one Communication receipt projection over the notify delivery records. The
attendance push path remains in its owner flow. Use the shared 0015 interfaces in both contract stories before enabling production fan-out.

The destination revision represents the verified unit/account/channel binding. For push, it names the current
set of authorised devices. One recipient-level receipt aggregates per-device outcomes, with delivered only if
one device receipt is independently verified. Empty device set is no destination. For SMS and WhatsApp use a
verified Indonesian mobile destination normalised to +62 where applicable, with identity proof and consent kept
distinct. Email uses a verified address, reusing bounce and complaint suppression. Device registration and OS
permission are independent of consent; unregistered, reassigned, signed-out and stale devices are excluded.

School alert text is provider-approved where required. Announcement: "Ada pengumuman baru di Cendekia."
Message: "Ada pesan baru di Cendekia." Moderation staff inbox template key:
`communication_report_opened`, text "Ada laporan komunikasi yang perlu ditinjau.", fixed
moderation-list destination with no case or child identifier. Exclude the item author and reporter from
notice recipients. Notify outbound emails reuse 0015 sender
authentication, plain-text part, automatic footer and no tracking. External templates use a fixed first-party
sign-in entry point without a recipient-specific link. School templates apply to in-app announcements only.
External alerts are in the approved business category, language and sender account. Marketing, personal numbers,
unofficial automation and shared class-contact lists cannot be used. No inbound conversation is processed.
The stop action suppresses the selected channel for the unit. Re-enabling a stopped channel needs a future
verified re-enrolment flow. A consent withdrawal takes effect independently through 0009.

0010 policies, on the current WIB day:

| Key                                  | Type        | Default | Constraint                                                                        |
| ------------------------------------ | ----------- | ------- | --------------------------------------------------------------------------------- |
| `communication.service_days`         | weekdays    | Mon–Fri | 1–7 unique ISO weekday numbers, operator can include Saturday                     |
| `communication.service_open`         | time_of_day | 07:00   | Inclusive                                                                         |
| `communication.service_close`        | time_of_day | 16:00   | Exclusive, later than opening                                                     |
| `communication.service_closed_dates` | dates       | empty   | At most 120 distinct dates for local holidays, school breaks and Lebaran closures |
| `communication.quiet_start`          | time_of_day | 18:00   | Inclusive                                                                         |
| `communication.quiet_end`            | time_of_day | 07:00   | Exclusive, different from start                                                   |

For service hours a closed date overrides the weekday. For quiet hours the start and end define a daily window
that can cross midnight. The setting write validates coupled service and quiet-hour values at each affected
effective date. If configuration is inconsistent or unavailable, fail closed and page the owning operator through
existing operations support. Moderation inbox notices are visible at all hours. Quiet hours apply at submission
to optional external channels, since a carrier that already accepted a message can deliver it later.

#### Exit-export dataset (for 0021)

Register the `export.Source` dataset `communication.records` through the 0008 export registry: announcements, templates, threads and messages, moderation reports and survey results. It is included in the
full export (rule "Pay for what you use") and excludes device tokens, provider credentials and delivery provider evidence.

## Data

Schema `communication`. Every tenant table has `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`,
`ENABLE` and `FORCE ROW LEVEL SECURITY`, the unit tenancy policy (`USING` and `WITH CHECK`), and explicit
`cendekia_app` grants for necessary verbs. Every query uses a scoped transaction. All local FKs include
`unit_id` and target a unique `(unit_id, id)` pair. References to other modules are typed IDs validated through
their contracts. All IDs are UUIDv7. Non-optional fields below are NOT NULL. Mutable versions are positive
integers starting at 1. Status and channel columns have checks against the schema enums.

| Table                   | Columns and constraints                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | Keys and indexes                                                                                                                                                                                                    |
| ----------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `announcement`          | `id uuid`, `author_account_id uuid`, `class_group_id uuid?` (null for school), `semester_id uuid?`, `template_id uuid?`, `title text`, `body text`, `channels text[]` (0–4 distinct), `survey_question text?`, `survey_options text[]?`, `survey_closes_at timestamptz?` (all three present or absent), `status text`, `created_at timestamptz`, `published_at timestamptz?`, `withdrawn_at timestamptz?`, `version int`. Published and withdrawn rows require semester and publication instant. | PK id, unique unit/id, indexes `(unit_id, created_at DESC, id DESC)` and `(unit_id, class_group_id, created_at DESC, id DESC)`.                                                                                     |
| `announcement_audience` | `announcement_id uuid`, `guardian_id uuid`, `student_id uuid`, `authority_id uuid`. Immutable after publish except retention.                                                                                                                                                                                                                                                                                                                                                                    | PK (unit, announcement, guardian, student), unit FK to announcement, index `(unit_id, guardian_id, announcement_id)` and `(unit_id, student_id, guardian_id)`.                                                      |
| `guardian_thread`       | `id uuid`, `semester_id uuid`, `class_group_id uuid`, `student_id uuid`, `guardian_id uuid`, `guardian_authority_id uuid`, `homeroom_staff_id uuid`, `homeroom_assignment_id uuid`, `status text`, `created_at timestamptz`, `version int`. Current homeroom here means this staff ID on the date of every request.                                                                                                                                                                              | PK id, unique unit/id and `(unit_id, semester_id, class_group_id, student_id, guardian_id, guardian_authority_id, homeroom_assignment_id)`, indexes by unit and each participant then `created_at DESC, id DESC`.   |
| `guardian_message`      | `id uuid`, `thread_id uuid`, `author_account_id uuid`, `author_kind text`, `body text`, `visibility text`, `created_at timestamptz`, `version int`. Only visibility/version are mutable.                                                                                                                                                                                                                                                                                                         | PK id, unique unit/id, unit FK to thread, index `(unit_id, thread_id, created_at, id)`.                                                                                                                             |
| `moderation_case`       | `id uuid`, `announcement_id uuid?`, `message_id uuid?` (exactly one), `reporter_account_id uuid`, `reason text`, `status text`, `outcome text?`, `decision_reason text?`, `decider_account_id uuid?`, `created_at timestamptz`, `decided_at timestamptz?`, `version int`. Decision fields present together on decision.                                                                                                                                                                          | PK id, unique unit/id, unit FKs to the selected target. Unique partial index by unit, target and reporter for each kind. Index `(unit_id, status, created_at DESC, id DESC)`. Index open cases by unit and message. |
| `survey_vote`           | `id uuid`, `announcement_id uuid`, `guardian_id uuid`, `choice smallint` (1–6, within stored option count), `submitted_at timestamptz`.                                                                                                                                                                                                                                                                                                                                                          | PK id, unique `(unit_id, announcement_id, guardian_id)`, unit FK to announcement, index `(unit_id, announcement_id, choice)`.                                                                                       |
| `template`              | `id uuid`, `name text`, `title text`, `body text`, `status text`, `created_at timestamptz`, `version int`. Only state/version are mutable after creation.                                                                                                                                                                                                                                                                                                                                        | PK id, unique unit/id, index `(unit_id, status, created_at DESC, id DESC)`.                                                                                                                                         |
| `alert_stop`            | `guardian_id uuid`, `channel text`, `stopped_at timestamptz`. First stop timestamp is immutable.                                                                                                                                                                                                                                                                                                                                                                                                 | PK (unit, guardian, channel).                                                                                                                                                                                       |
| `request_replay`        | `actor_id uuid`, `operation text`, `key text`, `fingerprint bytea` (keyed digest), `status smallint`, `response_ciphertext bytea`, `resource_id uuid?`, `expires_at timestamptz`.                                                                                                                                                                                                                                                                                                                | PK (unit, actor, operation, key), index by unit and expiry.                                                                                                                                                         |
| `outbox`, `inbox`       | Existing relay and `event.Once` protocol, unit, event ID, timestamps and outbox event name and versioned payload.                                                                                                                                                                                                                                                                                                                                                                                | Unit/event PK, pending relay index.                                                                                                                                                                                 |

Use the contract text limits in domain checks and database constraints. Encrypt message and content payloads
at rest, including cache and replay data. Exclude these resources from shared caches. Do not persist draft text
in local storage. Restrict roster joins to owner modules.

In `notify`, extend the existing delivery store to hold the scoped source kind/ID, recipient reference
and destination revision, channel, state, reason, attempt count, next attempt and expiry instants, stable
submission key, provider binding and scoped provider reference, billing reservation ID, timestamps and version.
Reuse existing email provider primitives. Unique source key within a unit is
`(source_kind, source_id, recipient_kind, recipient_id, channel)`. Deduplicate callback evidence on
provider binding plus event ID and correlate only by that binding and the stored submission. Index ready work
by unit/state/next attempt/id, source receipts by unit/source/created-at/id, and unresolved reports by provider
binding/reference. Retain callback evidence ID, kind, timestamp, normalized cost, digest and outcome, with
restricted access for reconciliation. Do not retain raw vendor payloads beyond verified parsing. Billing owns
its prepaid ledger, tariff, debtor and statutory retention. No billing FK crosses tenant schemas.

Create empty tenant tables. No migration of phone lists, chats, stored email or alert subscriptions into consent.
Proposed default retention is 12 months from publication or last thread activity, 90 days for resolved report
notes and receipts, and 7 days for replay. Pending reviews and approved holds suspend disposal for the minimum
linked evidence. On expiry, apply the approved records schedule through privacy, deleting dependent replies,
audience pairs and ballots together, and remove content and receipt lookup data while preserving mandatory
billing evidence and the allowed audit chain. Units with different legal schedules record the controller's
approved override before activation. Consent records and controller evidence follow 0009 and the applicable
JRA, not the communication content deadline. [External systems, §5](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

## Behaviour

### Announcement and moderation

```mermaid
stateDiagram-v2
    [*] --> draft: Create with copied text
    draft --> draft: Patch current version
    draft --> published: Validate audience and publish
    published --> withdrawn: Withdraw or uphold report and hide
    withdrawn --> [*]: Dispose on retention deadline
```

```mermaid
stateDiagram-v2
    [*] --> open: First authorised report
    open --> dismissed: Principal dismisses
    open --> upheld: Principal hides item
    dismissed --> [*]
    upheld --> [*]
```

```mermaid
stateDiagram-v2
    [*] --> open: Resolve current participants and open
    open --> held: Report commits
    held --> open: Last open report resolved without thread closure
    held --> closed: Decision hides message and closes thread
    open --> closed: Assignment, authority or term invalidated
    held --> closed: Assignment, authority or term invalidated
    closed --> [*]
```

Publication audience comes from roster using today's current semester and enrolment, then active student,
guardian link, verified authority, and `communication_in_app` consent. Save all qualifying pairs and group
by guardian for alert fan-out. The snapshot records the guardian record, even if the guardian has yet to enrol. External handoff
requires a verified account and destination binding. An intent staged without a verified destination is suppressed. At read and dispatch, require matching snapshot authority
and active pupil/link/in-app consent; for a rombel also require current placement in that rombel and the
published semester still current. School notices remain readable to still-eligible snapshot families after
semester change until withdrawal or expiry. A new guardian or newly linked child cannot inherit previously
unavailable content. A new term starts a fresh thread. Use the authority ID and stable homeroom assignment ID in the thread key and live checks.
A reassignment creates a new thread even when the same teacher returns to the class. A closed thread after moderation can still show non-hidden history to
eligible participants. Expiry from relation loss hides the entire thread. No route returns a closed historical
conversation to someone outside current eligibility.

The thread row serialises posting, reporting and moderation. Take the thread lock before the message/case
lock. For an announcement case, lock the announcement before the case. Opening a thread upserts its natural key. Verify live account, child, guardian authority and homeroom
association plus in-app consent on each read, post, and dispatch. A reported announcement remains published
until upheld; an upheld announcement is withdrawn. An upheld message becomes a tombstone with its ID,
time and author kind. Closing a thread is available only with a message case. Reporting hidden content or
one's own content is refused before creating a case. The case queue only shows the one target. An unresolved
recusal leaves the report open for another authorised principal. No support or foundation access can
substitute for the unit principal. Messages, votes and withdrawal use locks on the thread or announcement
respectively. Recompute any derived `canSend` from the current state, relations and service window.

### Publication and dispatch

```mermaid
sequenceDiagram
    actor Operator as School staff
    participant Comm as communication
    participant Owners as roster / people / privacy
    participant Notify as notify
    participant Billing as billing
    participant Provider as Channel provider
    actor Guardian as Wali murid
    Operator->>Comm: Publish with version and submission key
    Comm->>Owners: Resolve today's roster, authority and consent
    Comm->>Comm: Commit snapshot, audit and outbox
    Comm-->>Operator: Published announcement
    Comm->>Notify: Stage guardian/channel intent
    Notify->>Comm: Check source, live eligibility and quiet hours
    alt Eligible, permitted and due
        opt WhatsApp or SMS
            Notify->>Billing: Reserve by stable source key
        end
        Notify->>Comm: Recheck before handoff
        Notify->>Provider: Submit generic template with stable reference
        Provider-->>Notify: Verified evidence or uncertain response
        opt Metered disposition established
            Notify->>Billing: Settle or release against evidence
        end
    else Deferred or suppressed
        Notify->>Notify: Save reason and schedule only eligible retry
    end
    Guardian->>Comm: Sign in and open the announcement
    Comm->>Owners: Recheck current authority and consent
    Comm-->>Guardian: Authorised announcement
```

```mermaid
stateDiagram-v2
    [*] --> queued
    queued --> deferred: Quiet window or retryable proven non-submit
    deferred --> queued: Wake and recheck
    queued --> suppressed: Consent, destination, credit or source invalid
    deferred --> suppressed: Eligibility invalidated
    queued --> expired: Deadline before submission
    deferred --> expired: Deadline before submission
    queued --> rejected: Provider rejects submission definitively
    queued --> uncertain: Handoff outcome ambiguous
    queued --> accepted: Provider accepts
    uncertain --> accepted: Verified acceptance
    uncertain --> delivered: Verified delivery
    uncertain --> failed: Definitive negative evidence
    uncertain --> deferred: Proven non-submit and retry allowed
    accepted --> delivered: Verified downstream delivery
    accepted --> failed: Verified final non-delivery
    rejected --> failed: Record definitive rejection
```

`rejected` is an internal step recorded as public `failed` with reason `provider_rejected`. Moderation,
channel stop and entitlement checks apply before each external submission. The guard uses the same
ordering as stop and withdrawal writes for communication-owned rows. Notify uses the current destination
revision and obtains a final authoritative eligibility observation immediately before marking a single
handoff in flight. Commits visible before that decision prohibit the handoff. Once an attempt is in
flight, a revocation or rollback prevents another submission. An in-flight attempt may still deliver.
Route-specific consent must be true for at least one **same** currently eligible snapshot pair. For a
private thread, check the sole child. The guardian's own channel decision is required when the recipient is
that guardian. A message to staff may alert by push only for an opted-in verified staff device and a source
with valid in-app processing consent. A message to a guardian may alert by push only. Announcement channels
are explicitly selected, with no automatic fallback or escalation. All affected staff can still read their
normal 0015 inbox notices.

The handoff job reuses 0015 retry and suppression machinery. Record the intent and stable submission key
before sending, acquire one claim per intent, then do the provider call outside a DB transaction. A crash
after claiming an ambiguous call is reconciled as uncertain. Retry only if the prior attempt is proved
unsubmitted or the provider guarantees idempotent reuse of the same key. For definitively unsubmitted
transient failures use delays of 1, 5, 30 and 120 minutes, respecting provider Retry-After, quiet hours and
the deadline. A definitive permanent rejection is `failed`. Missing or revoked approval is `suppressed`.
When 48 hours pass after source commit, expire unsent work, keep uncertain work in reconciliation, and surface its status to staff.
Use delivery-specific evidence and monotonic provider transitions. A delayed acceptance cannot downgrade proved
delivery or final failure. Contradictory terminal evidence goes to operator reconciliation without changing
the receipt or balance. Both callbacks and lookup results are idempotent. Accepted push may remain accepted
when no device proof is available. Email delivery means the receiving infrastructure accepted the mail when the
signed evidence supports that distinction. A read event from an external provider is not collected.

Reserve one billable unit per WhatsApp or SMS intent before submission, using approved feature keys
`communication.whatsapp` and `communication.sms`. An SMS route must guarantee a single segment for its
approved text and fixed entry point or remain disabled. Reserve by stable intent key and do not release while
acceptance is uncertain. A proved billable submission settles once, with the same reservation and verified
supplier charge, even if downstream delivery fails. A proved unbillable terminal outcome releases once,
including a durable, audited local no-submit record when no provider call was possible. Use that evidence
row's ID with ReleaseExtra. Do not fabricate a provider
reference. If charge exceeds reservation or evidence conflicts, hold the reservation and route to billing
reconciliation. A failure settling or releasing retries only that disposition. Queue and callback processing
can be replayed under a single source identity. Platform fees and the school's fee or savings accounts are separate.

## Threat model

Assets include child relationships and authority, private text, ballot confidentiality, contact bindings,
staff identities, moderation evidence, and the debtor's prepaid balance. Actors include a signed-in guardian,
homeroom teacher, operator, principal, foundation board member, compromised staff or guardian, channel provider
and outsider. Trust changes at browser/session, unit scope, handoff queue, provider callback and billing.

| Abuse or failure                                                                          | Control                                                                                                                                                                                                                |
| ----------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Staff member or board member reads a sibling unit's messages or announces in another unit | Scoped RLS, typed references, unit membership, denied foundation routes, actor-bound cursors and cross-unit ID tests.                                                                                                  |
| Former teacher, pupil's former guardian or wrong recipient inherits a private thread      | Current term, placement, assignment and authority checks. Verify adult identity via EP-31. No contact roster in the API. Recheck destination on each handoff.                                                          |
| Lock-screen or shared-device exposure                                                     | Generic alerts, no child context or deep-link identifiers, rotate destination revision on account change, require signed-in source access and remove cached content on scope change.                                   |
| Coercion, harassment or unreviewed private-message access                                 | Service hours, bounded text-only input, case holds, principal recusal, restricted evidence and auditable decisions. No room with unrelated families.                                                                   |
| Embedded script, identifier disclosure or sensitive survey data                           | Text-only rendering, no external URLs in delivery, no sensitive form fields, moderation and no free-form question responses.                                                                                           |
| Consent assumed from imported number or payment approval                                  | Child- and guardian-specific authority and purpose in 0009, separate channel permission and verified endpoint, stop and withdrawal rechecks.                                                                           |
| Invalid or replayed supplier evidence charges a school                                    | Signature, timestamp and binding checks at notify ingress. Durable scoped dedupe, exclusive billing disposition, stable reconciliation reference and no duplicate submission after ambiguous response.                 |
| Abuse of a valid send permission                                                          | Unit audience cap, one recipient/channel intent, proposed limits of 10 publishes per staff per school day, 20 posts per account per hour, 10 reports per account per day. Verified business sender and funded credits. |
| Vendor routes data to an unapproved jurisdiction                                          | Controller records PP 71/2019 classification, approved vendor/destinations and PDP art. 56 basis before use. Block a route without approval.                                                                           |
| Retained evidence leaks through logs or exports                                           | Encrypt content, record audited sensitive reads, allowlist audit changes, scoped retention and privacy hold, no routine export of private thread content.                                                              |

## Acceptance Criteria

### AC-001: C1 happy path: whole school and rombel announcements

Covers: FR-001, FR-002, FR-003, BR-001, BR-002, UX-001
Given a school and a madrasah in one yayasan and two siblings with the same eligible guardian, when staff publish
school and rombel notices, then each notice uses today's roster and semester, shows only to eligible guardians of that
unit, and stages one alert per guardian and selected channel. When withdrawn, then the guardian loses access and
unhanded alerts are suppressed.

### AC-002: C2 validation: invalid audience, draft and timing

Covers: FR-001, FR-002, FR-007, BR-003
Given a draft form and the July rollover in WIB, when a caller supplies both a template and raw text, omits the rombel
ID for a class, submits an empty audience, supplies 5,001 qualifying pairs, has no current semester, or gives a survey
close at or before publish time, then the matching validation or business error is returned and no publication occurs.
Given two choices differing only by case or spacing, when the draft is submitted, then validation fails.

### AC-003: C3 permission: roles and participant relations

Covers: FR-001, FR-003, FR-004, FR-005, FR-006, FR-008, FR-014, BR-001, BR-002
Given a wali kelas, a principal, an operator and eligible guardians, when staff target a rombel outside their granted
relation or a guardian substitutes another guardian or child, then the requests get 404, or 403 if the role lacks
the operation's permission. A guardian cannot publish or inspect receipts. An operator cannot browse private messages
or reports. Unavailable actions are absent from the menu.

### AC-004: C4 tenancy: selected and forged unit

Covers: FR-003, FR-004, FR-009, FR-014, BR-002, NFR-002
Given units A and B share a foundation, a staff account and a guardian, when an A-scoped subject follows B's resource
ID, cursor or source ID, then data from B is absent, direct lookups get 404 and the foreign cursor gives 422. A nonmember forging B receives 403
no-membership. Direct tenant-role reads and writes prove RLS isolation for every communication table and notify extension row.

### AC-005: C5 concurrency and retries: one publication, message and vote

Covers: FR-002, FR-004, FR-005, FR-006, FR-007, FR-008, FR-017, NFR-002
Given simultaneous edits and repeated publish, withdraw, create-thread, message, report, vote, decision and template
requests, when the same key and fingerprint are reused, then responses replay and committed effects occur once.
A changed fingerprint gives 422 and a distinct stale update gives 412 with the current version. Missing If-Match
gives 428. Two open keys for the same participants return one thread. Two vote keys for one guardian create one vote.
Two decisions with the same version produce one moderation outcome.

### AC-006: C6 money and limits: prepaid extras under concurrent send

Covers: FR-012, FR-013, BR-005, NFR-002
Given approved WhatsApp and SMS routes and a balance that funds one of two intents, when concurrent workers reserve,
then only one may submit and the unfunded channel says `credit_insufficient`. When accepted supplier evidence arrives
twice, then it yields one integer rupiah disposition. A timeout keeps the reservation. A definitive unbillable
outcome releases it once. An above-reservation or contradictory charge enters review without a second debit.

### AC-007: C7 audit: content, consent and reports

Covers: FR-006, FR-010, FR-015, BR-004, BR-006
Given a sensitive read, write, report decision and channel stop, when each succeeds, then its audit row records
actor, role, unit, time, source and permitted old/new metadata. A failed audit prevents success. Logs, outbox,
URLs and receipts contain no message content, personal fields or clear endpoint. Expiry removes eligible content
and replay data but keeps current holds and required billing evidence.

### AC-008: C8 notice: opt-in, quiet hours and a lost relation

Covers: FR-002, FR-009, FR-010, FR-011, BR-002, BR-003, BR-004, NFR-001, UX-003
Given a 5,000-pair synthetic unit with a healthy queue and a 17:59 WIB publication, when 95% of alerts are staged,
then they are staged within 60 seconds and only still-eligible intents may hand off. A job due at 18:00 waits
until 07:00 WIB. Before waking it, withdraw WhatsApp consent, end a guardian link, change a verified device
binding, or select channel stop. Then the affected attempt is suppressed, including on retries, without a send.
A sibling's consent for another child cannot authorise a private thread alert. Empty, failed or unapproved
destinations never receive the generic copy, and an unhanded intent expires at 48 hours.

### AC-009: C9 entitlement: off, lapsed and reactivated

Covers: FR-010, FR-016
Given an off or lapsed Communication entitlement, when a user opens or writes in the module, then off hides
and refuses its operations and lapse preserves reads but refuses ordinary writes. A verified guardian can stop
a channel even while off or lapsed after first activation. Queued alerts do not hand off. Prior verified callbacks, credit settlement
and core 0015 notices continue. Re-enabling never restarts expired, terminal or uncertain work as a new send.

### AC-010: C10 weak network and outside-system failure

Covers: FR-005, FR-011, FR-012, FR-017, BR-005, NFR-002, UX-002
Given a failed client connection after posting and a provider timeout after accepting an alert, when the form
resubmits and the provider callback is delayed, then the form recovers the original post and the receipt displays
`uncertain` until independent evidence arrives. Over 1,000 reordered, repeated and invalid-evidence cases,
no chargeable reference is submitted twice. Forged evidence changes nothing. Acceptance never proves delivery.
A verified delivery cannot regress to queued when an older acceptance arrives.

### AC-011: C11 reports and results: delivery projection and single-choice survey

Covers: FR-007, FR-012, FR-014, BR-005, BR-006
Given reports on delivery and a closed survey, when an authorised staff member pages the delivery projection and
reads results, then pages use stable ordering, expose no addresses or provider IDs, and survey totals equal the
committed answers in choice order without individual votes. An attempt to vote after closing is rejected.
The projection shows suppression, expiry and uncertain outcomes and never reports a family read. Existing privacy
rights workflows handle subject access, including private data, with no general bulk export here.

### AC-012: C12 usability: low-end phone and Indonesian states

Covers: NFR-003, UX-001, UX-002, UX-003, UX-004
Given a 360 CSS pixel viewport, when a guardian reads, votes, reports or stops alerts and staff preview, publish
or check a receipt, then the screens meet WCAG 2.2 AA, work by keyboard and screen reader, expose Indonesian
labels and status messaging, and have no horizontal scrolling. Scope changes clear sensitive compose text.

### AC-013: C1 happy path: service hours and moderation

Covers: FR-004, FR-005, FR-006, BR-001, BR-002, BR-003, FR-011
Given an eligible adult guardian and wali kelas with a configured Saturday service window, when either opens the
thread and posts inside that window, then the other sees the message and an eligible push shows generic copy.
A holiday closure and the exact closing minute refuse subsequent posts. When the guardian reports a message,
then eligible principals get a generic notice and posting is held. A decision hides that message and can close
the thread. A reporting or authoring principal cannot decide. An ended assignment or term removes participant
access, and the succeeding wali kelas cannot receive the earlier conversation.

### AC-014: C2 validation: template and moderation bounds

Covers: FR-001, FR-006, FR-008, BR-004, BR-006
Given an archived template, duplicate report, hidden message, disallowed outcome and a draft with a copied template,
when staff attempt to reuse the archived template, file a second report, report the hidden item or close a thread
from an announcement report, then the requests fail. The existing draft retains the copied text. HTML-like inputs
are rendered literally. User-entered control characters, oversized text and sensitive survey field shapes fail.

## Stories

| Story    | Title                                                                         | Delivers                               | Depends on       | Size |
| -------- | ----------------------------------------------------------------------------- | -------------------------------------- | ---------------- | ---- |
| ST-29.0  | Contract: 501 stubs and generated clients                                     | Contract                               | —                | S    |
| ST-29.1  | Backend: tenant storage, relation scopes and privacy retention                | AC-003, AC-004, AC-007                 | ST-29.0          | M    |
| ST-29.2  | Backend: draft templates, publication snapshot and withdrawal                 | AC-001, AC-002, AC-005, AC-014         | ST-29.1          | M    |
| ST-29.3  | Backend: private threads and service windows                                  | AC-003, AC-005, AC-013                 | ST-29.1          | M    |
| ST-29.4  | Backend: reports, recusal, case resolution and inbox notice                   | AC-003, AC-005, AC-007, AC-013, AC-014 | ST-29.2, ST-29.3 | M    |
| ST-29.5  | Backend: single-choice surveys and aggregate read                             | AC-002, AC-005, AC-011                 | ST-29.2          | S    |
| ST-29.6  | Backend: alert staging, quiet hours, channel stop and receipt projection      | AC-004, AC-008, AC-009, AC-011         | ST-29.2, ST-29.3 | M    |
| ST-29.7  | Backend: verified email and push routes, provider evidence and reconciliation | AC-008, AC-010, AC-011                 | ST-29.6          | M    |
| ST-29.8  | Backend: WhatsApp and SMS sender routes and prepaid disposition               | AC-006, AC-008, AC-010                 | ST-29.7          | M    |
| ST-29.9  | Web: announcements, templates, survey and delivery states                     | AC-001, AC-002, AC-011, AC-012, AC-014 | ST-29.0          | M    |
| ST-29.10 | Web and guardian client: threads, moderation and alert controls               | AC-003, AC-009, AC-010, AC-012, AC-013 | ST-29.0          | M    |

## Rollout

- `communication.announcements` gates drafts, publication, templates and surveys. `communication.guardian_messaging`
  gates threads. Moderation and receipt reads follow the target's flow. The guardian channel-stop privacy route is
  independently available after first activation for verified guardians in scope even if Communication lapses,
  turns off, or a sending flag rolls back. Keep that exact route exception outside the paid write guard while
  keeping access and tenant middleware. A change to recipient policy is never expressed as a rollout flag.
- External routes require the applicable flag `communication.email`, `communication.push`,
  `communication.whatsapp` or `communication.sms` in addition to the source flow's flag and approval. All start
  off. The paid entitlement is `communication`; it does not gate platform notices.
- Prove school and madrasah term boundaries, synthetic provider callback authenticity, worker recovery, wallet
  reconciliation and guardian sign-in in staging. Enable unit by unit after the controller approves the notice,
  purposes, service hours, risk and retention review, and destinations. Enable paid routes only with an approved
  sender, supplier tariff and working evidence reconciliation.
- On rollback stop fresh handoffs, preserve content and disposition evidence, keep processing callbacks,
  opt-outs and expiry, and require a fresh eligibility check before resuming any still-pending unexpired intent.

## Open Questions

- [BLOCKING] EP-31 production dependency. Who signs off the verified adult guardian linkage and revocation path,
  account-to-unit scope, and device binding lifecycle before guardian-facing activation? Decides: Fariz and the data controller of each unit. By: before 0025's guardian sessions go to production. Meanwhile ST-29.0 declares guardian reads, which switch on with 0025.
- [BLOCKING] Paid-route activation. Which approved WhatsApp Business sender and SMS provider bindings satisfy
  opt-in, callback authentication, stable submission reconciliation, supplier charge evidence, and the 0018 tariff
  and wallet contract? Decides: Fariz. By: before ST-29.8 connects a live sender. Meanwhile ST-29.0 keeps routes provider-neutral and paid routes stay off.
- [BLOCKING] Controller approval. Which public/private scope, processor and destination approvals, authority-backed
  consent notice, risk assessment and retention schedule apply to each initial unit and each external route? Decides: the data controller of each unit. By: before external routes are enabled for that unit. Meanwhile the in-app route only.

- [NON-BLOCKING] Confirm service hours and principal-approved closures with the initial schools before external alert activation.

## Changes

- 2026-12-05: first draft for EP-29, using Pilot notice, privacy and roster contracts and v0.3.0 prepaid extras.

- 6 December 2026: declared contracts requested by later specs (0005, 0006, 0007, 0009, 0010, 0015).
- 2026-12-07: exit-export dataset `communication.records` declared for 0021 ([ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Review fixes).
- 2026-12-07: each BLOCKING question names who decides, by when, and what the contract story assumes meanwhile.
- 2026-12-07: Summary for approval added.
- 2026-12-07: cursor errors use the convention's `400 invalid-cursor`; 0025 moved from Depends on to Integrates with to break a cycle (ADR 0020 Review fixes).

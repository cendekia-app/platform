# 0030. Scale to 1,000 students and Help centre

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.5.0
Epics: EP-37, EP-23
Modules: notify (Help centre), billing (support tickets, extending 0002), auth, access, org, entitlement, people, roster, importer, finance, audit, privacy, document (capacity and existing controls)
Depends on: 0001 (collective savings), 0002 (support ticket and scheduler), 0003 (identity), 0004 (scope), 0005 (permissions and support grants), 0006 (entitlement and flags), 0007 (roster), 0008 (import and export), 0009 (audit and privacy), 0011 (ledger), 0012 (day close), 0014 (reports), 0015 (notify), 0020 (optional payment workload), 0028 (rollover), 0029 (payout)
Updated: 2026-12-05

## Summary for approval

- **Decides:** the release passes capacity, accuracy and cost gates for a 1,000-student school while other units do
  the same; staff get role-based Help guides, a public status page and in-app tickets. Tickets extend 0002's support
  ticket (owner `billing`): school-submitted tickets are `billing.support_ticket` rows with a thread, and the console
  keeps 0002's operations. Ticket rights never grant access to school data.
- **Leaves out:** attachments, live chat, email delivery of tickets, a content editor, new billing or finance rules.
- **Assumed defaults a reviewer may strike:** first human response within 1 working day for `work_blocked` and 2 for
  `question`; text redacted 365 days after closure.
- **Risks:** the larger 20-unit fixture is a proposal (BLOCKING); until Fariz decides, the 1,000-student load test of
  the ROADMAP is the gate.
- **Release split:** every story is v0.5.0.

## Objective

A school with 1,000 active students can record morning collections, print receipts, close cash and prepare its new
school year while other units in its yayasan do the same. Staff can find a guide for their task, check whether a
service is down and send a ticket from their unit. The release passes the capacity, accuracy and cost gates below,
and a ticket can be handled without access to school records.

## Evidence and assumptions

- The first yayasan runs a TK, MI and MTs, with 1,000 students across them. The product target also includes a
  single busy unit of 1,000. A yayasan can share staff while maintaining separate books and official reporting per
  unit. [PRD](../../PRD.md) · [Roadmap v0.5.0](../ROADMAP.md#v050-new-school-year--next) · [Field practices](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- Morning class deposits, cash custody handover and year-end payout have different desk roles, peaks and evidence.
  School-held savings and SimPel/SimPel iB have different custodians. [Field practices](../architecture/external-systems.md#6-field-practices-the-specs-must-model) · [School-held savings and SimPel](../architecture/external-systems.md#school-held-savings-simpel-and-kejar)
- Operators reconcile school records with Dapodik or Kemenag EMIS as applicable. NPSN and NSM identify different
  registry records, and formatting a NISN correctly does not verify a child's identity.
  [Dapodik](../architecture/external-systems.md#dapodik) · [EMIS](../architecture/external-systems.md#emis) · [Identifiers](../architecture/external-systems.md#4-identifiers)
- UU 27/2022 treats children's data as specific personal data and requires special handling and verified parent or
  guardian consent where applicable. Apply the Pilot grant and privacy rules to support. A school's instruction
  to investigate and a guardian's decision for a child-specific purpose are two distinct records.
  [Regulations and required coverage](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- The proposed release envelope is 20 units and 20,000 active students in one foundation, plus four units of
  1,000 in another foundation on the same deployment. It is a verification fixture. Commercial enrolment remains
  governed by 0006. Test budgets and operating thresholds below are draft proposals for Fariz unless attributed to
  the PRD or an owner spec.

## Non-Goals

- New billing rules, collection channels, fee structures, financial permissions, or government registry connections.
- A cross-unit ticket inbox for schools, attachments, live chat, provider-mediated ticket delivery, or a content authoring interface.
- Changing the legal scope or duration of support grants, or extending the Pilot's supported deployment jurisdictions.

## Requirements

- FR-001: When a release candidate is assessed, the team shall run every profile and the correctness checks in
  Behaviour using synthetic data, publish the results per operation, and hold promotion on a failed gate.
- FR-002: When a user lists roster, ledger, support or report rows, the system shall apply owner permissions
  and filters before selecting a bounded keyset page, with a stable tie-breaker, scope-bound cursor and no
  unbounded totals or per-row lookups. An invalid cursor shall be refused without returning rows.
- FR-003: When a request includes long work, the system shall use the owner's asynchronous contract, recheck access
  before execution and result delivery, and isolate interactive capacity from batch work. On transient failure it
  shall retry within the limits in Behaviour and continue from committed checkpoints or restart an atomic attempt.
- FR-004: When a caller or unit reaches an admission limit, the system shall return the owner's existing quota
  error or a transient response with `Retry-After` as defined in Behaviour. It shall keep headroom for desk writes,
  signed provider callbacks and reconciliation.
- FR-005: When a board member requests an existing foundation report, the system shall resolve authorised units
  once and use bounded per-unit reads. It shall preserve each owner's date basis and response semantics. If an
  included read fails, the system shall fail that response atomically and record the cause for operations.
- FR-006: When a role opens **Pusat bantuan**, the system shall show published Indonesian guides and FAQs for its
  effective roles and unit type. When a registered screen or error opens contextual help, the system shall offer
  matching guides with a link back to the screen or fall back to the general list.
- FR-007: When an authorised staff member submits a ticket, the system shall save it in the current unit, return
  a stable reference, and make it visible to the author and the Cendekia console queue. It shall validate plain
  text and reject attachments, raw URLs, obvious identifiers and credentials.
- FR-008: When an authorised author or console staff member opens or replies to a ticket, the system shall enforce
  the actor's relation and expose a paged thread. It shall apply the state and version rules in Behaviour before
  accepting a reply, resolution, closure or reopening.
- FR-009: When Cendekia support needs to inspect a school record, the system shall direct the school to the
  existing support grant controls. Each school-data request by a console subject shall use the live Pilot resolver,
  the grant's scope, the original permission and the existing sensitive-read audit. Expiry or revocation shall end
  access on the next request.
- FR-010: When an incident or planned maintenance affects a service, the on-call team shall publish a plain
  Indonesian status update on an independent public page. It shall identify the affected component, current state,
  update time, next update and safe action for the school, and publish resolution after verification.
- FR-011: When a ticket write commits, the system shall record a redacted audit entry in the same transaction.
  Before returning ticket detail or thread messages, it shall commit a sensitive-read audit entry. If required
  audit recording fails, then the system shall fail closed.
- FR-012: When the support team receives a ticket, the system shall expose its first-response deadline and
  overdue state in the console and alert the duty queue at breach. If the case meets existing critical-incident or
  privacy incident criteria, then the team shall open or link the owning incident process and use its deadlines.
- FR-013: When monitoring detects saturation, queue delay, accounting drift or a security event, the team shall
  execute the applicable runbook in Behaviour, record recovery evidence and surface service degradation
  through the status page when users are affected.
- FR-014: When an underlying module is off or lapsed, the system shall preserve its owner entitlement checks
  and offer general help and ticketing to otherwise authorised users. Contextual help shall omit unavailable
  actions and shall never enable an operation that entitlement blocks.

## Business Rules

- BR-001: While a unit operates in a school year, performance and reporting fixtures shall preserve the July–June
  year and the two semesters using the unit's configured dates. Operational school-day grouping for this release
  shall use Asia/Jakarta. Posting days, actual holidays, provider settlement instants and fiscal dates shall retain
  their owner semantics. [Calendars](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- BR-002: While financial traffic runs under load, the system shall preserve integer rupiah, append-only journals,
  source idempotency and unit-level cash reconciliation. Provider outcomes shall retain the finance owner's
  verified payment and settlement rules. A timeout or a displayed QR shall leave the payment unconfirmed until
  the owner has valid evidence. [Banks, VA and QRIS](../architecture/external-systems.md#banks-virtual-accounts-qris-and-gateways)
- BR-003: While handling support, the system shall keep the ticket, temporary school authorisation and child-specific
  processing decision distinct. Ticket and status fields shall exclude child details, files, credentials and payment
  proof. Only the school may grant routine support access through 0005. Ticket rights shall grant no school-data
  rights. [UU PDP](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- BR-004: When the team publishes a help guide, it shall distinguish school and madrasah registry paths, school
  custody and bank savings, and school fees and voluntary donations. Payment guidance shall tell the merchant
  to use the approved provider and reconcile settlement and fees. Committee guidance shall state that
  Permendikbud 75/2016 permits committee fundraising as aid or voluntary donations and prohibits committee levies.
  Schools shall confirm applicable basic-education and local rules before activating a fee. [Registries, payments and regulations](../architecture/external-systems.md#3-external-systems-and-ownership) · [Committee rules](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- BR-005: While storing support data, the system shall keep access limited to the author in the current unit and
  authorised console staff. After 365 days from closure, eligible conversation text shall be redacted by the
  retention job, subject to the controller's retention schedule and legal holds. It shall preserve ticket state and
  redaction evidence under the applicable schedule. [School records and UU PDP](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

## Quality Requirements

- NFR-001: Under each normal load profile, the system shall meet end-to-end API p95 budgets of 500 ms for ordinary
  reads, 800 ms for Help article or ticket operations and 1 second for cash writes, including payout-line payment.
  Each class shall have p99 at most 3 seconds and at most 0.5% unexpected failures (set by draft). Under the
  optional payment load, local instruction reads and verified callback admission keep the 750 ms and 2-second p95
  budgets in [0020](0020-payment-collection.md#quality-requirements).
- NFR-002: Under normal load, the system shall return indexed unit report summaries within 1.5 seconds p95,
  20-unit foundation summaries within 3 seconds p95 and synchronous printable receipts within 2 seconds p95.
  A list at limit 200 shall use at most 8 database statements for a unit or ticket, an ordinary detail 6, a cash write
  20 plus explicit batch statements as budgeted below, and a 20-unit report 83 (set by draft).
- NFR-003: Under mixed load, the system shall start at least 95% of accepted interactive jobs within 60 seconds and
  complete at least 95% of representative 1,000-student exports and import previews within 5 minutes of acceptance.
  A 1,000-student rollover job shall finish within 15 minutes in the July profile. The system shall keep a reserve
  of at least 20% of database connection capacity and recover from the overload profile within 5 minutes (set by draft).
- NFR-004: Over each calendar month, core user availability shall be at least 99% and zero critical incidents
  shall remain open past 3 working days (PRD contract). For the enhanced release, the public status page shall
  achieve at least 99.9% probe availability monthly, with first public update within 30 minutes of confirming user
  impact, further updates at least every 60 minutes during impact, and resolution posted within 30 minutes after
  verification (set by draft).
- NFR-005: When costing the reference release, the team shall report costs against the proposed Rp575
  PRD ceiling per active student-month at the 20,000-student reference load.
  The team shall report the total in integer rupiah. It shall also disclose the 1,000-student footprint and alert at a forecast above 80% of the monthly budget.
- NFR-006: When a ticket is accepted, the support queue shall show it within 30 seconds p95. It shall target
  first human response within 1 working day for `work_blocked` and 2 working days for `question` (set by draft).
- NFR-007: When the help and ticket views render under a 400 kbit/s downlink and 300 ms round-trip time, they shall
  expose the first usable content within 3 seconds p75 after the authenticated shell is ready. The initial route's
  additional compressed transfer shall be at most 80 KiB (set by draft).
- NFR-008: When on-call runs the release recovery drill in staging, the system shall restore within 4 hours from
  declaration from a recovery point at most 24 hours old, with zero unexplained ledger differences before traffic is
  restored (draft maximums subject to any stricter Pilot commitments).

### User Experience

- UX-001: When Help opens, the screen shall show **Pusat bantuan**, **Cari panduan**, **Pertanyaan umum** and
  **Status layanan**. Guides shall give prerequisites, ordered steps, expected results, and a next step if a check
  fails. An empty search shall show “Panduan belum ditemukan. Coba kata lain.”
- UX-002: When a staff member opens **Hubungi tim Cendekia**, the form shall display the active unit and
  “Jangan masukkan nama siswa, NISN, NIK, PIN, atau bukti pembayaran.” On success it shall show the ticket code
  and **Lihat tiket saya**. When a connection drops, it shall retain input in memory for the current tab and
  retry the unchanged submission with its original key.
- UX-003: When users navigate Help or the status page at 360 × 640 CSS pixels, the screens shall work by keyboard
  and screen reader, announce loading and errors and show state as text. They shall meet WCAG 2.2 AA.
  [Accessibility](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- UX-004: When the case needs access, the ticket shall show **Kelola akses bantuan** only to school roles that may
  use the existing access controls. It shall explain “Mengirim tiket tidak memberi tim Cendekia akses ke data
  sekolah.” The access screen shall show the actual scope, purpose, expiry and revocation control from 0005.

## Contract

Written to [the conventions](conventions.md#how-a-spec-writes-its-contract). The platform module `notify` owns
Help. Tickets extend the support ticket of [spec 0002](0002-core-platform-for-the-pilot.md#release-v050-for-0030),
owned by `billing`: a school-submitted ticket is a `billing.support_ticket` row with `source` `school_app` and channel
`in_app`, and its thread is 0002's declared `support_message` table. This spec adds operations with names distinct
from 0002's and reuses 0002's console operations `listSupportTickets`, `getSupportTicket`, `resolveSupportTicket` and
`reopenSupportTicket` for both sources. Existing operational flows keep their owner routes and schemas. Operations
below return JSON. The public `/status` destination serves static HTML from a separate origin. It has no application
operation or account requirement.

### Operations (`notify`)

| Operation          | Method and path                  | Permission                 | Idempotency | Success             | Errors (codes)   | Covers                 |
| ------------------ | -------------------------------- | -------------------------- | ----------- | ------------------- | ---------------- | ---------------------- |
| `listHelpArticles` | `GET /help-articles`             | `notify.help_article.read` | —           | 200 HelpArticlePage | `invalid-cursor` | FR-002, FR-006, FR-014 |
| `getHelpArticle`   | `GET /help-articles/{articleId}` | `notify.help_article.read` | —           | 200 HelpArticle     | —                | FR-006, FR-014         |

### Operations (`billing`)

| Operation                   | Method and path                                    | Permission                                    | Idempotency    | Success                       | Errors (codes)                                                             | Covers                 |
| --------------------------- | -------------------------------------------------- | --------------------------------------------- | -------------- | ----------------------------- | -------------------------------------------------------------------------- | ---------------------- |
| `listUnitSupportTickets`    | `GET /support-tickets`                             | `billing.unit_support_ticket.read` (author)   | —              | 200 UnitSupportTicketPage     | `invalid-cursor`                                                           | FR-002, FR-008         |
| `getUnitSupportTicket`      | `GET /support-tickets/{ticketId}`                  | `billing.unit_support_ticket.read` (author)   | —              | 200 UnitSupportTicketDetail   | `invalid-cursor`, `support-audit-unavailable`                              | FR-008, FR-011         |
| `submitUnitSupportTicket`   | `POST /support-tickets`                            | `billing.unit_support_ticket.create`          | key            | 201 UnitSupportTicket         | `support-text-unsafe`, `support-audit-unavailable`                         | FR-007, FR-011, FR-012 |
| `replyToUnitSupportTicket`  | `POST /support-tickets/{ticketId}/replies`         | `billing.unit_support_ticket.reply` (author)  | key + If-Match | 201 UnitSupportReplyResult    | `support-text-unsafe`, `support-ticket-state`, `support-audit-unavailable` | FR-008, FR-011         |
| `closeUnitSupportTicket`    | `POST /support-tickets/{ticketId}/close`           | `billing.unit_support_ticket.close` (author)  | If-Match       | 200 UnitSupportTicket         | `support-ticket-state`, `support-audit-unavailable`                        | FR-008, FR-011         |
| `reopenUnitSupportTicket`   | `POST /support-tickets/{ticketId}/reopen`          | `billing.unit_support_ticket.reopen` (author) | If-Match       | 200 UnitSupportTicket         | `support-ticket-state`, `support-audit-unavailable`                        | FR-008, FR-011         |
| `listSupportTicketMessages` | `GET /console/support-tickets/{ticketId}/messages` | `billing.support_ticket.read`                 | —              | 200 SupportMessagePage        | `invalid-cursor`, `support-audit-unavailable`                              | FR-008, FR-011, FR-012 |
| `replySupportTicket`        | `POST /console/support-tickets/{ticketId}/replies` | `billing.support_ticket.update`               | key + If-Match | 201 ConsoleSupportReplyResult | `support-text-unsafe`, `support-ticket-state`, `support-audit-unavailable` | FR-008, FR-011, FR-012 |

The console reads and resolves school tickets with 0002's `listSupportTickets` (new filter `source`),
`getSupportTicket` and `resolveSupportTicket`, which return 0002's `SupportTicket` with the fields declared there
for v0.5.0 (`source`, `code`, `topic`, `urgency`, `firstResponseDueAt`, `firstResponseOverdue`, `closedAt`). For an
`in_app` ticket, `resolveSupportTicket` requires a human console reply in the current open cycle and otherwise returns
`support-ticket-state`.

Every tenant operation takes `X-Unit-ID`. Console operations take neither tenancy header and need console role.
Help reads are seeded for all school roles with unit scope, including read-only board members and signed-in
guardians where available. Ticket permissions are seeded for operator, principal, treasurer, teller and homeroom
teacher with writable membership. Boards and guardians use guides and the school's existing contact channel.
Console permissions are 0002's `billing.support_ticket.read` and `.update`, seeded to `console_staff`. Ticket routes in tenant scope require a school staff subject
even when a console caller has a support grant. Deny wrong role with `403 forbidden`, absent membership with
`403 no-membership`, and same-unit non-author or foreign ticket with `404 not-found`. Console ticket access
covers only the ticket and its thread. [0005 role and permission contract](0005-roles-and-permissions.md#contract)

Operation summaries in table order are “Cari panduan”, “Baca panduan”, “Lihat tiket saya”, “Lihat isi tiket”,
“Kirim tiket bantuan”, “Balas tiket saya”, “Tutup tiket saya”, “Buka kembali tiket saya”, “Baca percakapan tiket”
and “Balas tiket bantuan”. Use tag `notify` for Help and `billing` for tickets. The descriptions state
the current scope and the effect in one English sentence per operation.

| Operation                                           | Input and ordering                                                                                                                                                                             |
| --------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `listHelpArticles`                                  | HelpArticleQuery. Search published title, summary and keywords case-insensitively with every normalised word required. Filter to visible articles first. Sort by rank ascending, id ascending. |
| `getHelpArticle`                                    | ArticlePath. Roles and publication constraints also apply to direct reads.                                                                                                                     |
| `listUnitSupportTickets`                            | UnitSupportTicketQuery. Order is createdAt descending, id descending. 0002's console list with `source=school_app` orders by firstResponseDueAt ascending, id ascending.                       |
| `getUnitSupportTicket`, `listSupportTicketMessages` | TicketPath and PageQuery. Messages order by createdAt ascending, id ascending. The initial description is message 1.                                                                           |
| `submitUnitSupportTicket`                           | SubmitUnitSupportTicketRequest. Return `Location: /api/v1/billing/support-tickets/{ticketId}`.                                                                                                 |
| Reply operations                                    | TicketPath and CreateSupportReplyRequest. Return the current ticket and the committed message.                                                                                                 |
| Close, reopen                                       | TicketPath, empty request body. Return the resulting version.                                                                                                                                  |

Cursors bind operation, scope, author or console actor where applicable, filters, order, page size and the last
key. Expire after 15 minutes. Article cursors also bind the catalogue revision. Capture a first-page upper
bound on insertion time for ticket lists and threads. A status filter reflects current matching rows. A refresh
starts a new view and can include changes since page one. Pagination never confers authority.

Ticket success responses are `Cache-Control: no-store`; private Help results may be reused in tab memory for
5 minutes, keyed by unit, role set, entitlements and catalogue revision. Switch scope or sign out clears them.
Single-ticket responses and mutation envelopes set an ETag containing the quoted integer version. Console response adds unitId as read
metadata. Ticket and message writes check authorisation again before idempotent replay. A create or reply
replay returns the committed body, status, Location when applicable and ETag with `Idempotent-Replayed: true`.
A different canonical body under the same key is `422 idempotency-key-reused`. Unchanged replies also replay
when the original If-Match is stale. Different writes with a stale version receive `412 version-conflict` with
`currentVersion`. If-Match missing is `428 precondition-required`.

### Schemas

```yaml
components:
  schemas:
    HelpID: { type: string, format: uuid, maxLength: 36 }
    HelpInstant: { type: string, format: date-time, maxLength: 35, pattern: "Z$" }
    HelpVersion: { type: integer, format: int32, minimum: 1 }
    HelpCursor: { type: string, minLength: 1, maxLength: 512, pattern: "^[A-Za-z0-9_-]+$" }
    HelpLimit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
    HelpTenantHeaders:
      type: object
      required: [X-Unit-ID]
      properties:
        X-Unit-ID: { $ref: "#/components/schemas/HelpID" }
    HelpIdempotencyKey: { type: string, minLength: 1, maxLength: 64, pattern: "^[A-Za-z0-9_-]+$" }
    HelpVersionTag:
      type: string
      minLength: 3
      maxLength: 12
      pattern: '^"[1-9][0-9]{0,9}"$'
    HelpRetryAfter: { type: integer, format: int32, minimum: 1 }
    HelpReplayHeader: { type: string, const: "true", maxLength: 4 }
    HelpTopic:
      {
        type: string,
        enum: [sign_in, school_data, savings, school_fees, reports, privacy, school_year],
      }
    HelpContext:
      type: string
      enum:
        [
          student_import,
          deposit_entry,
          cash_close,
          payout_desk,
          payment_pending,
          year_rollover,
          support_access,
        ]
    HelpArticleKind: { type: string, enum: [guide, faq] }
    SupportUrgency: { type: string, enum: [question, work_blocked] }
    SupportTicketState: { type: string, enum: [open, resolved, closed] }
    SupportText:
      type: string
      minLength: 10
      maxLength: 2000
      pattern: "^[^\\x00-\\x1f\\x7f-\\x9f]*$"
    ArticlePath:
      type: object
      additionalProperties: false
      required: [articleId]
      properties:
        articleId: { $ref: "#/components/schemas/HelpID" }
    TicketPath:
      type: object
      additionalProperties: false
      required: [ticketId]
      properties:
        ticketId: { $ref: "#/components/schemas/HelpID" }
    PageQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { $ref: "#/components/schemas/HelpLimit" }
        cursor: { $ref: "#/components/schemas/HelpCursor" }
    HelpArticleQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { $ref: "#/components/schemas/HelpLimit" }
        cursor: { $ref: "#/components/schemas/HelpCursor" }
        q: { type: string, minLength: 2, maxLength: 100, pattern: "^[^\\x00-\\x1f\\x7f-\\x9f]*$" }
        topic: { $ref: "#/components/schemas/HelpTopic" }
        context: { $ref: "#/components/schemas/HelpContext" }
        kind: { $ref: "#/components/schemas/HelpArticleKind" }
    UnitSupportTicketQuery:
      type: object
      additionalProperties: false
      properties:
        limit: { $ref: "#/components/schemas/HelpLimit" }
        cursor: { $ref: "#/components/schemas/HelpCursor" }
        status: { $ref: "#/components/schemas/SupportTicketState" }
    HelpArticleSummary:
      type: object
      additionalProperties: false
      required: [id, version, kind, topic, title, summary, revisedAt]
      properties:
        id: { $ref: "#/components/schemas/HelpID" }
        version: { $ref: "#/components/schemas/HelpVersion" }
        kind: { $ref: "#/components/schemas/HelpArticleKind" }
        topic: { $ref: "#/components/schemas/HelpTopic" }
        title: { type: string, maxLength: 100 }
        summary: { type: string, maxLength: 240 }
        revisedAt: { $ref: "#/components/schemas/HelpInstant" }
    HelpArticlePage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          { type: array, maxItems: 200, items: { $ref: "#/components/schemas/HelpArticleSummary" } }
        nextCursor: { $ref: "#/components/schemas/HelpCursor" }
    HelpArticle:
      type: object
      additionalProperties: false
      required: [article, body]
      properties:
        article: { $ref: "#/components/schemas/HelpArticleSummary" }
        body:
          {
            type: string,
            minLength: 1,
            maxLength: 8000,
            description: "Restricted Markdown without HTML or images.",
          }
    SubmitUnitSupportTicketRequest:
      type: object
      additionalProperties: false
      required: [topic, urgency, text]
      properties:
        topic: { $ref: "#/components/schemas/HelpTopic" }
        urgency: { $ref: "#/components/schemas/SupportUrgency" }
        context: { $ref: "#/components/schemas/HelpContext" }
        text: { $ref: "#/components/schemas/SupportText" }
    CreateSupportReplyRequest:
      type: object
      additionalProperties: false
      required: [text]
      properties:
        text: { $ref: "#/components/schemas/SupportText" }
    UnitSupportTicket:
      type: object
      additionalProperties: false
      required: [id, code, topic, urgency, status, version, createdAt, updatedAt]
      properties:
        id: { $ref: "#/components/schemas/HelpID" }
        code:
          { type: string, minLength: 16, maxLength: 16, pattern: "^BNT-[0-9A-HJKMNP-TV-Z]{12}$" }
        topic: { $ref: "#/components/schemas/HelpTopic" }
        context: { $ref: "#/components/schemas/HelpContext" }
        urgency: { $ref: "#/components/schemas/SupportUrgency" }
        status: { $ref: "#/components/schemas/SupportTicketState" }
        version: { $ref: "#/components/schemas/HelpVersion" }
        createdAt: { $ref: "#/components/schemas/HelpInstant" }
        updatedAt: { $ref: "#/components/schemas/HelpInstant" }
        resolvedAt: { $ref: "#/components/schemas/HelpInstant" }
        closedAt: { $ref: "#/components/schemas/HelpInstant" }
    SupportMessage:
      type: object
      additionalProperties: false
      required: [id, authorKind, createdAt, redacted]
      properties:
        id: { $ref: "#/components/schemas/HelpID" }
        authorKind: { type: string, enum: [requester, cendekia] }
        createdAt: { $ref: "#/components/schemas/HelpInstant" }
        text: { $ref: "#/components/schemas/SupportText" }
        redacted: { type: boolean }
    UnitSupportTicketPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          { type: array, maxItems: 200, items: { $ref: "#/components/schemas/UnitSupportTicket" } }
        nextCursor: { $ref: "#/components/schemas/HelpCursor" }
    SupportMessagePage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          { type: array, maxItems: 200, items: { $ref: "#/components/schemas/SupportMessage" } }
        nextCursor: { $ref: "#/components/schemas/HelpCursor" }
    UnitSupportTicketDetail:
      type: object
      additionalProperties: false
      required: [ticket, messages]
      properties:
        ticket: { $ref: "#/components/schemas/UnitSupportTicket" }
        messages: { $ref: "#/components/schemas/SupportMessagePage" }
    UnitSupportReplyResult:
      type: object
      additionalProperties: false
      required: [ticket, message]
      properties:
        ticket: { $ref: "#/components/schemas/UnitSupportTicket" }
        message: { $ref: "#/components/schemas/SupportMessage" }
    ConsoleSupportReplyResult:
      type: object
      additionalProperties: false
      required: [ticket, message]
      properties:
        ticket:
          {
            $ref: "#/components/schemas/SupportTicket",
            description: "0002's ticket with its v0.5.0 fields.",
          }
        message: { $ref: "#/components/schemas/SupportMessage" }
    SupportProblem:
      type: object
      description: RFC 9457 problem returned as application/problem+json.
      required: [type, title, status]
      properties:
        type: { type: string, format: uri, maxLength: 160 }
        title: { type: string, maxLength: 160 }
        status: { type: integer, format: int32, minimum: 400, maximum: 599 }
        detail: { type: string, maxLength: 500 }
        currentVersion: { $ref: "#/components/schemas/HelpVersion" }
        errors:
          type: array
          maxItems: 30
          items:
            type: object
            required: [message]
            properties:
              location: { type: string, maxLength: 160 }
              message: { type: string, maxLength: 240 }
```

Use HelpTenantHeaders for every unit operation. Keyed writes bind Idempotency-Key to HelpIdempotencyKey.
Versioned writes bind If-Match to HelpVersionTag and require an int32 version. Success ETag uses the same
tag. Retry-After uses HelpRetryAfter and the replay marker uses HelpReplayHeader. A message has text exactly when `redacted` is false.
Ticket codes are unique human references. Ticket IDs and permissions still govern lookups. An omitted optional
field means absent. Role-specific content comes from the server. Clients treat new enum values as “Lainnya”
and wait for a supported state before offering transitions.

### Errors

| Code                        | Status | Title (shown to users)                           | When                                                                                                |
| --------------------------- | ------ | ------------------------------------------------ | --------------------------------------------------------------------------------------------------- |
| `support-text-unsafe`       | 422    | Hapus data pribadi atau rahasia dari pesan       | Text includes an obvious identifier, credential or URL. Point to the field without echoing content. |
| `support-ticket-state`      | 409    | Tindakan ini tidak tersedia untuk tiket tersebut | Ticket state or reopen window forbids the action.                                                   |
| `support-audit-unavailable` | 503    | Tiket belum dapat diproses. Coba lagi nanti.     | Mandatory audit failed. Return Retry-After of 30 seconds.                                           |
| `service-busy`              | 503    | Layanan sedang sibuk. Coba lagi sebentar.        | Deployment is saturated, or an unavailable dependency has no owner-specific transient response.     |

In overload, existing owners retain their domain errors. Where the shared admission layer stops a valid request
before it reaches an owner, use `429 rate-limited` with whole-second `Retry-After` for a caller or unit ceiling,
and `503 service-busy` with `Retry-After: 30` for deployment-wide saturation. Title for `service-busy` is “Layanan
sedang sibuk. Coba lagi sebentar.” This shared response applies also to the Help operations. When a live dependency
fails mid-request, the owner returns its existing transient problem or `503 service-busy` if it has no specific
transient response. Version, permission, scope and request errors use the conventions.

### Events

None. This spec publishes and consumes no events. The first-response deadline is a delayed `job.Queue` task that
`submitUnitSupportTicket` schedules in its transaction for `firstResponseDueAt`; the task rechecks the ticket in the
unit's transaction and sends one duty alert, deduplicated on ticket ID and deadline. The `billing.support_tickets`
step of 0002's `reconcile` job repairs any missing task.

### Module contracts

#### Module contracts exposed

Help and tickets are HTTP surfaces and one delayed task. No other module needs a Go service for the conversation.
The ticket additions are declared by their owner in
[0002, Release v0.5.0, for 0030](0002-core-platform-for-the-pilot.md#release-v050-for-0030).

#### Module contracts consumed

| Owner                 | Declared signature or boundary                                                                                                                                                        | Use                                                                                                                                                 |
| --------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| 0003 `auth`           | `func Subject(ctx context.Context) (AccountID, bool)` and `Account(ctx context.Context, id AccountID) (AccountInfo, error)`                                                           | Identify ticket author and require an active school staff account for tenant ticket operations.                                                     |
| 0004 `org`            | `Unit(ctx context.Context, id UnitID) (UnitInfo, error)`, `UnitsOfFoundation(ctx context.Context, f FoundationID) ([]UnitInfo, error)`                                                | Guide variants by unit level. Existing foundation-report owners use the authorised unit set.                                                        |
| 0005 `access`         | `Can(ctx context.Context, permission string, target Target) error`, `Authorize(ctx context.Context, permission string) error` via `authz.Authorizer`, and declared `tenancy.Resolver` | Seed and check exact operation permissions. Use resolver for actual support requests, never cache the live grant decision.                          |
| 0005 `access` HTTP    | `getMyAccess`, `listSupportGrants`, `createSupportGrant`, `revokeSupportGrant`                                                                                                        | Existing access screen and live session context. Keep declared schemas and authority.                                                               |
| 0006 `entitlement`    | `Check(ctx context.Context, module string, write bool) error`, `State(ctx context.Context, unit org.UnitID, module string, on value.Date) (State, error)`                             | Existing owner operations keep checks. Help renders available instructions from state for the current unit.                                         |
| 0006 kernel additions | `flag.Store.Enabled` and `db.InConsoleBatch` as declared                                                                                                                              | Gate new flows. Execute audited console operations with the console pool and scope.                                                                 |
| 0009 `audit`          | `Record(ctx context.Context, tx pgx.Tx, e audit.Entry) error`, `RecordRead(ctx context.Context, r audit.Read) error`                                                                  | Ticket mutations and reads. Use a unit on console writes, and audit the actual console actor. Use Pilot grant ID on underlying school-record reads. |

References: [0003](0003-identity-and-sign-in.md#module-contracts), [0004](0004-organisation-and-tenancy.md#module-contracts),
[0005](0005-roles-and-permissions.md#module-contracts), [0006](0006-entitlement-and-feature-flags.md#module-contracts),
[0009](0009-audit-and-privacy.md#module-contracts). Capacity exercises owner routes and job handlers of the
target release. It adds no cross-module Go calls to `people`, `importer`, `finance`, `setting` or `notify` delivery.
The Help interface uses the ticket web thread and console queue for notifications and the owner operator channel
for deadlines. No provider template or new Pilot contract is required. The support and grant flows exercise the
existing sensitive-read audit path and its own resolver.

#### Exit-export dataset (for 0021)

Register the `export.Source` dataset `billing.unit_support_tickets` through the 0008 export registry: the unit's school-submitted tickets and their messages not yet redacted. It is included in the
full export (rule "Pay for what you use") and excludes the Help catalogue and status page, which are Cendekia content.

## Data

Help content is release content, not a table. Tickets live in schema `billing`, extending 0002's `support_ticket` as 0002 declares.
Use UUIDv7 keys unless noted. Tenant tables use `unit_id uuid NOT NULL DEFAULT
tenancy.current_unit()`, ENABLE and FORCE ROW LEVEL SECURITY and grants limited to the listed operations.
The tenant path always uses `db.InTenantBatch`. Console access uses a separate scoped transaction, with the
special-purpose policies below. Product roles and relation checks apply before querying.

| Table or store                            | Columns and constraints                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Indexes and access                                                                                                                                                                                                                                                                                                                                      |
| ----------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `billing.support_ticket` (0002, extended) | New nullable columns on 0002's table: `unit_id uuid` (required for `in_app`), `source text NOT NULL DEFAULT 'console_log'`, `author_account_id uuid`, `code varchar(16) UNIQUE`, `topic text`, `context text`, `urgency text`, `first_response_due_at timestamptz`, and the existing `status` check gains `closed`; `version`, `created_at` and `responded_at` are 0002's; optional `first_responded_at, resolved_at, closed_at, redacted_at timestamptz`. A check requires `unit_id`, `author_account_id`, `code`, `topic`, `urgency` and `first_response_due_at` when `source = 'school_app'`. Closed requires closed_at. Resolved requires resolved_at. | Unique `(unit_id,id)`. Tenant listing `(unit_id,author_account_id,created_at DESC,id DESC)` and equivalent with status before created_at. Console `(status,first_response_due_at,id)`. Partial indexes on `(first_response_due_at,id)` for unresponded open rows and `(closed_at,id)` for unredacted closed rows. SELECT, INSERT and restricted UPDATE. |
| `billing.support_message`                 | `id uuid PK`, `unit_id uuid`, `ticket_id uuid NOT NULL`, `author_account_id uuid NOT NULL`, `author_kind text NOT NULL CHECK IN ('requester','cendekia')`, `created_at timestamptz NOT NULL`, `body_ciphertext bytea`, `key_version int4`, optional `redacted_at timestamptz`. The ciphertext and key version are present until redaction. Composite FK `(unit_id,ticket_id)` to ticket.                                                                                                                                                                                                                                                                   | `(unit_id,ticket_id,created_at,id)`. SELECT and INSERT. UPDATE only for system redaction of ciphertext, key version and redaction time.                                                                                                                                                                                                                 |
| `billing.support_replay`                  | `unit_id uuid`, `scope_kind text NOT NULL` (tenant/console), `actor_account_id uuid NOT NULL`, `operation text NOT NULL`, `key varchar(64) NOT NULL`, `request_mac bytea NOT NULL`, `ticket_id uuid NOT NULL`, `status_code int2 NOT NULL CHECK IN (201)`, `response_ciphertext bytea NOT NULL`, `key_version int4 NOT NULL`, `expires_at timestamptz NOT NULL`. Composite FK `(unit_id,ticket_id)` to ticket, deferred until commit.                                                                                                                                                                                                                      | PK `(unit_id,scope_kind,actor_account_id,operation,key)`. Index `(expires_at)`. INSERT and SELECT for matching scope and actor. System cleanup deletes expired records. Redaction immediately clears the ticket's replay records.                                                                                                                       |
| Help catalogue                            | Versioned release content with UUID, revision, kind, topic, integer rank, audience role set, unit type set, optional module key and access mode, context keys, keywords, title, summary, body and revisedAt. Stable IDs across edits. Published entries only are loaded into the app's catalogue.                                                                                                                                                                                                                                                                                                                                                          | Bound catalogue at 200 articles for this release. Filter and order in memory. General guides use no module or unit-type restriction.                                                                                                                                                                                                                    |
| Public status                             | A release-independent static publication. Store publication time and a reading-ordered list of components plus at most 30 days of reviewed incident entries. Each entry has an ID, component, state, opened time, last update, next update while active, reviewed Indonesian message, and optional resolved time.                                                                                                                                                                                                                                                                                                                                          | Public read. Only the operational publishing role can update. Store publication audit separately. Locations and text use public component names and include no unit identity or user-submitted text.                                                                                                                                                    |

The ticket tenant policy requires current unit, school staff subject and matching author. The message tenant policy
requires a readable parent with the same unit. Tenant inserts check matching author and message kind. Console
policies allow scoped SELECT on ticket metadata, SELECT of a thread after explicit ticket permission, INSERT of
console messages and restricted ticket UPDATE. All console message operations derive unit from the parent and
enforce the composite reference. Where the database role cannot distinguish separate console permissions, its
console policies enforce console scope and the application authorizer enforces the declared permission for each
operation. Console INSERT into the ticket table is forbidden. Operators use console scope for ticket handling
only. No policy changes are made to student, finance or other owner tables. System jobs lease public-independent
operational work then enter one authorised unit per transaction. Purge of replay rows and redaction use narrow
system policies. No app role deletes ticket headers or message history.

Encrypt conversation and replay bodies under the deployment's managed keys. Preserve only changed-field markers
in audit for text. Audit entries carry safe states, acting role, source and record ID. Audit records are not exports
of the ticket body. Store rate limiter state outside tenant record tables under short-lived pseudonymous keys.
Capacity admission and metrics do not write a per-request business table.

Deploy additive empty tables and indexes. Existing owner data stays in place. During capacity work, add owner-local
indexes through the owning migration and verify query plans and plans for rollback before promotion. Large live
tables use online index builds. No rollout changes an existing response schema.

## Behaviour

### Calendar and reference loads

Use mixed school and madrasah levels (including TK, MI and MTs), with 40 class groups and 60 active staff per
1,000-student unit, synthetic guardian relationships, two retained July–June years and an active third year.
Seed 200,000 savings postings, 2,000 fee-payment events and 1,000 ticket messages per full unit, with both
open and closed posting days. Exercise equal sort keys, archived students, overlapping staff roles, duplicate
provider deliveries and a portfolio with one inaccessible unit. Use the latest approved local calendar for
holidays being simulated. Include a three-unit, 1,000-student replay of the Pilot mix as a second fixture.

| Profile                  | Local time and duration                                                             | Offered workload and mix                                                                                                                                                                                                                                                                                                                                                                |
| ------------------------ | ----------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Collection and custody   | 06:45–09:00 WIB, 30-minute peak sample; separate 30-minute 12:00–14:00 close sample | 120 concurrent sessions across 24 units, 100 requests/s sustained with a 2-minute 150 requests/s burst. Mix 60% roster/balance/receipt metadata, 20% cash, custody and payout writes, 15% receipt/report requests, 5% Help. The busiest unit contributes up to 25 sustained requests/s and 8 cash writes/s. Include 20 simultaneous class desks, 40-line deposits and duplicate submit. |
| Month or semester close  | 13:00–16:00 WIB, 30 minutes                                                         | 60 requests/s across units, 65% interactive reads, 10% cash writes, 15% print/report and 10% job status, plus 1 report per second across different board callers, 8 simultaneous accepted import/export submissions with up to 6 running and 2 signed payment callbacks/s. Check current and prior semester filters.                                                                    |
| July rollover and payout | 07:00–12:00 WIB, 30 minutes                                                         | 60 requests/s concurrent with at least 4 offered rollover jobs across units and 4 offered import/export jobs. Mix 60% roster/rollover reads, 20% cash and payout writes, 15% receipts/reports, 5% Help. Include simultaneous year rollover and a retry of an unchanged payout submission after a lost response.                                                                         |
| Overload and recovery    | Immediately after a collection sample                                               | Offer 200 requests/s for 10 minutes with one unit offering 75 requests/s plus excess job submissions. Fail the storage or payment-provider dependency for 5 minutes during the run and restore it. Retry requests and callbacks through their normal durable paths.                                                                                                                     |

Run one cold start from idle and three steady-state runs per profile on the same declared staging instance and
database configuration. Record seed, profile, request totals, concurrency, resource settings and whether payment
calls used a sandbox or deterministic stand-in. Time HTTP from send to complete response at the workload client on
a fixed regional network. Report latency and failures per operation and hot unit, including cold starts and retried
writes. Ensure at least 200 completed samples per gated synchronous operation and 20 accepted samples per gated job
type across runs. Extend workload duration for low-volume paths. Include timeouts and unexpected throttles as
failures in normal runs. Count intentional negative cases separately and record offered, admitted and rejected load
in overload. Confirm a quiet control unit can still open a roster page and post during a neighbour's spike. Verify
the starting fixture plus accepted actions against owner reports, including totals, per-unit membership, payout
receipts, payment settlement evidence and zero unexplained ledger/cash differences.

### Query and pagination budgets

Budgets count application-issued database statements per request, including authorization, audit and tenant-scope
setup, excluding begin and commit. A SQL batch counts each statement. Measure at 1, 50 and 200 results so a row
loop is visible.

| Path                                 | Statement and scan budget                                                                                                                                                                                    |
| ------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Unit lists and single-ticket threads | At most 8 statements. Select at most limit plus one matching result in key order. No per-item identity, balance or membership call. Use a composite index beginning with unit and filter keys for hot paths. |
| Ordinary detail                      | At most 6 statements. Collect related IDs in batches.                                                                                                                                                        |
| Financial write                      | At most 20 statements for a receipt-bearing action, plus at most 4 set-based statements per 50 deposit lines. Permission, idempotency, journal and audit checks stay in the budget.                          |
| Foundation summary                   | At most 3 shared statements plus 4 per included unit, at most 4 workers per request, one tenant context per unit and deterministic merge. Report dates remain those requested under the owner contract.      |

Use an immutable order and ID tie-breaker for new lists. Owner lists with mutable order require a stable owner
snapshot or documented refresh semantics. Date-range reports use the owner range bounds and aggregate in the
database before rendering. Avoid unindexed scans of historic finance postings in synchronous paths. Prefer cached
aggregates only if they represent a specific source version or an as-of boundary and preserve owner reconciliation.
Record slow plans with synthetic parameters. Run with least-privilege roles, because owner-level query plans can
skip tenancy predicates.

### Admission and background work

| Control                | Proposed ceiling and overflow                                                                                                                                                                                                                                                                                                                                |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Authenticated requests | Per subject and unit, 10 requests/s sustained with a burst of 30. Per unit, 30 requests/s sustained with burst 60 across interactive traffic. Console ticket polling every 20 seconds while visible, one request at a time.                                                                                                                                  |
| Ticket writes          | Additional 5 creates per subject per rolling hour and 30 replies per subject per rolling hour. Replays of committed keys count only toward general request capacity. Distinct legitimate messages do not turn into a single reply.                                                                                                                           |
| Foundation reports     | 2 concurrent per foundation and 6 concurrent per deployment. Leave per-unit scope, state and report window checks to the owner.                                                                                                                                                                                                                              |
| User batch             | At most 1 running interactive batch per unit, 3 running per foundation, 8 per deployment, and 10 queued per unit. Admit work in unit round-robin order within each priority class. Retain stricter owner limits, including importer export limits and the 5 MB upload ceiling.                                                                               |
| Recovery and payment   | Reserve two worker slots for signed payment processing, reconciliation and recovery ahead of user batch. At least one slot stays available for reconciliation/recovery even with payment backlog. Reserve at least 20% of database connections for interactive traffic and recovery. Apply separate sender and replay controls to signed provider callbacks. |

Check live membership and authorisation before returning a cached success. Commit a callback acknowledgement only
after its owner durably accepts it. Never discard a verified callback as successful to shed load. Failed admission
with 429 or 503 must leave no partial write. During limiter failure, keep a conservative per-process limit on
interactive work and suspend new heavy jobs until shared admission recovers. Keep already committed work and receipts
available within capacity.

Owner paths keep their `202` and job status contracts. Web polling starts at 2 seconds and backs off to 15 seconds
with jitter, pauses offscreen and honours Retry-After. Continue using 15-minute presigned result URLs, generated
only after current reauthorisation, and the owner's artifact retention. When a workflow requires a resubmission,
show the last known state and reuse its key for the unchanged submission. A worker leases one job at a time,
renews every 15 seconds with a 60-second lease and uses a fencing token on completion. Retry transient failures at
30 seconds, 2 minutes and 10 minutes with jitter, then leave the job failed with a safe user message and ops
signal. Use owner replay, row markers or a fully atomic rollback. Reconciliation and verified payment events
remain durable under their owner retry and evidence rules if the batch limit is exhausted.

### Help and support workflow

Context is a fixed screen code. The web app maps import validation to `student_import`, collection to
`deposit_entry`, day close to `cash_close`, payout to `payout_desk`, pending VA/QRIS to `payment_pending`,
rollover to `year_rollover`, and temporary access to `support_access`. Pass no dynamic path, form contents or
error details. Keep focus on the invoking link when closing embedded Help. Include general guides for sign-in,
finding the right unit, contacting support and checking service status. Include operator guides for Dapodik and
EMIS import checks, class setup and rollover, treasurer guides for deposit, receipts, custody, reconciliation
and payout, and principal, homeroom teacher and board guides for their scoped jobs. Use “Semester ganjil”, “Semester genap”,
“Tahun ajaran”, “Madrasah” and “Sekolah” where appropriate. Provide a help article for pending payment that
says “Pembayaran sedang diperiksa. Cek status sebelum membayar lagi.” External registry and payment guides link to
reviewed official sources. Each guide has an owner and review date. The content owner reviews it each semester
and after a provider or regulatory change affects the steps.

Trim and normalise ticket text before validating and hashing. Reject control characters, URLs, email addresses,
phone number patterns and digit sequences matching national identifiers (including common separators), and
explicit markers followed by credentials such as PIN and OTP. Reject unknown fields, uploads and HTML markup.
Use a fixed allowlist for topic and context. The form warning and operator handling cover prose that validation
cannot classify. Render messages as escaped plain text. If sensitive material nevertheless arrives, operations
freeze further disclosure, refer to the 0009 process and redact under the appropriate controller instruction.
Audit the action and retain only authorised evidence under the retention schedule.

```mermaid
stateDiagram-v2
    [*] --> open: Requester creates ticket
    open --> open: Requester or console replies
    open --> resolved: Console resolves after a human reply
    resolved --> open: Requester reopens within seven days
    resolved --> closed: Requester closes
    resolved --> closed: System closes after seven days
    closed --> [*]
```

Transitions lock a ticket and check the supplied version before mutation. An open ticket accepts replies.
Console may resolve after at least one human response in the current open cycle. On reopen, clear resolvedAt
and retain the first response metrics. A new console reply is needed before re-resolving. A resolved ticket can
reopen while now is earlier than resolvedAt + 7 × 24 hours. At or after that time the API refuses reopen,
regardless of when the row is updated. A resolved ticket whose window has ended reads as `closed` at once (checked on
read), and the `billing.support_tickets` step of 0002's nightly `reconcile` job persists the change. That step changes
only resolved rows whose window has ended, compares the recorded version and audits the result using the close action
with system actor.
Every committed change increments the ticket's version once. For a state action with no replay key, the web
app reads back state after a timeout or conflict before offering another action.

Count support working time from 08:00–17:00 WIB on working days in the glossary. Start the clock at acceptance or
the next opening time. One working day is nine open hours. Persist deadlines calculated against the versioned
national holiday and joint-leave calendar active at acceptance. Alert on the first missed deadline only if the case
is still open and unresponded. Measure response time with the first human console reply. An acknowledgement or
public incident update does not count. Closing a ticket does not close an incident. The console queue has a safe
reference, age, deadline and pagination. The public service page and the case detail show independent status.

```mermaid
sequenceDiagram
    actor Staff as School staff
    participant Help as Help and tickets
    participant Audit as Audit
    participant Console as Cendekia console
    participant Access as Pilot access
    participant Owner as School record owner
    Staff->>Help: Create ticket with key and X-Unit-ID
    Help->>Audit: Record create in ticket transaction
    Help-->>Staff: Return 201 with ticket code
    Console->>Help: Read authorised thread
    Help->>Audit: Record sensitive read before returning
    Console->>Help: Reply if investigation needs school access
    opt School elects to grant read access
        Staff->>Access: Principal or authorised operator uses existing access screen
        Console->>Owner: Read with X-Unit-ID
        Owner->>Access: Resolve current grant and check permission
        Owner->>Audit: Log sensitive read with grant ID
        Owner-->>Console: Return authorised fields only
        Staff->>Access: Revoke grant when work is done
    end
    Console->>Help: Reply and resolve with current versions
    Staff->>Help: Read response in ticket thread
```

The troubleshooting guide suggests a one-hour read grant when the school elects to grant access.
Keep 0005's allowed duration, reason, grant roles and access scope. The authorised school staff enter a reason
that may reference the ticket code. Ticket state has no authority over the grant. Advise revocation when the
investigation ends and let the live owner expire it. The console can read the ticket without entering the
school. Actual investigation follows the operation permissions and school-grant scope.

### Public status and operations

```mermaid
stateDiagram-v2
    [*] --> operational
    operational --> maintenance: Publish planned window
    operational --> degraded: Verify partial impact
    operational --> outage: Verify broad impact
    degraded --> outage: Impact widens
    outage --> degraded: Some functions recover
    maintenance --> degraded: Impact continues after window
    maintenance --> operational: Verify completion
    degraded --> operational: Verify recovery
    outage --> operational: Verify recovery
```

Status components are **Masuk**, **Data sekolah**, **Tabungan**, **Pembayaran daring**, **Laporan dan unduhan** and
**Pusat bantuan**. Show label, text state, timing in WIB, expected action and a link from the shell and signed-out
screen. Serve the page independently of identity, API and primary database, with a 60-second freshness target
for published updates. If an active incident passes its next update time or an optional status preview cannot load, display “Status
belum bisa diperiksa” together with the last known update if available. Keep that same update available as HTML. Publish planned maintenance with start and end times at least one working day in advance
where feasible. Support health and restore probes use synthetic accounts. A publication is a public communication,
with on-call ownership and only reviewed generic descriptions.

| Signal                   | Trigger and runbook decision                                                                                                                                                                                                                                                              | Exit evidence                                                                                              |
| ------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| Request saturation       | Page on two consecutive 5-minute windows above an API p95 budget or DB pool occupancy above 80%. Inspect by operation, plans and queue class. Reduce job admission first, keep interactive and recovery reserves, and revert the offending deployment if the budget remains breached.     | Two 5-minute windows within budget and a synthetic cash write with matching receipt and report.            |
| DB or storage outage     | Pause new heavy work. Keep status independent. Restore from the newest verified recovery point within 24 hours. Verify policies and cross-unit denial before reopening traffic. Compare committed financial activity against source evidence and reconcile duplicates before retrying.    | Tenant isolation, zero unexplained ledger differences, verified recovery point and elapsed restore time.   |
| Queue or provider delay  | Page on oldest admitted interactive job above 5 minutes, oldest unprocessed signed payment above 2 minutes, or failed provider calls above 5% for 5 minutes. Pause low-priority work, check provider status and signature handling, then replay durable owner records in bounded batches. | Backlog age returns below trigger, owner posts at most one effect per verified source, and totals match.   |
| Unexpected finance drift | Page on any unexplained ledger, payout or physical cash difference. Escalate to treasurer and incident lead. Restrict the affected owner flow if required, retain evidence and reconcile per unit.                                                                                        | Existing owner approval and reconciliation show zero unexplained differences.                              |
| Privacy incident         | Revoke access, isolate the affected flow, preserve authorised evidence and invoke 0009. Record processor escalation to the foundation within 24 hours and track controller notification under PDP art. 46 within 3 × 24 hours with required content and recipients.                       | Incident owner confirms containment, notifications and evidence independently of the public status.        |
| Cost or support deadline | Alert finance owner at 80% forecast and duty support at each missed queue deadline. Identify resource or traffic driver, pause discretionary load and set updated ownership.                                                                                                              | Spending returns inside budget or Fariz approves a revised forecast. The ticket receives a human response. |

The runbooks delivered in this release record detection query, role, executable steps by environment,
communication owner, validation after each action, and rollback. Rehearse in staging without school data.
Instrument route and worker class p50/p95/p99, status group, pool use and wait, lock time, query count,
queue age/retries, receipt and callback outcomes, audit failures, restore age, response age and estimated cost.
Correlate through opaque request IDs. Trace at most 1% of successful requests and all errors with redacted
attributes. Never emit query text with parameters, captions, student names, IDs from registries, ticket body,
grant reason, receipts or provider credentials. Metric labels use bounded route, status, job class and region.
Inspect a single unit only through authorised incident views. Probe core sign-in and a complete synthetic scoped
read every minute from two regions. Aggregate monthly availability by minute, counting planned maintenance and
dependency failures. Mark a minute down when both probes fail their checks or server evidence confirms impact
in either region. Count critical incident age by the glossary working-day calendar and show the count of
incidents still open past 3 days at month end plus any monthly breach that later resolved.

### Cost accounting

Use measured request, storage growth, operations, egress, observability volume, backup capacity and staff time.
Include API, worker, jobs, database, object storage and operations/support labour, including shared fixed costs
allocated by usage with the allocation basis published. Apply a dated provider statement or approved cost sheet
and a documented integer rupiah conversion. Show processor charges paid by merchants and pass-through message
credits separately. Keep them out of Cendekia's service cost only to the extent that the school bears them.
Use active student-days divided by days in month for student-months, counted as the agreement counts students.
Measure two complete synthetic school days and the close, rollover and incident profiles. Project 22 school days,
one month close and a separately reported rollover month. Report the 1,000-student slice, 20,000-student reference,
and mixed-deployment allocation. Record assumptions on support tickets, residency, transfer basis and backups.
The Rp575 ceiling represents the Complete bundle launch target. Passing at v0.5.0 is evidence for this scope and
must be remeasured as each additional bundle module is enabled. At 20,000 student-months the reference budget is
Rp11,500,000, with the 80% alert at Rp9,200,000.

## Threat model

Assets include school books, child and guardian records, ticket conversations, access grants, help content and
availability. Actors include school staff, board observers, Cendekia support, external providers, and a malicious
or compromised account.

| Abuse or failure                                                              | Control                                                                                                                                                                                                                                                                         |
| ----------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Claim a different unit by changing a header, cursor or ticket ID              | Live membership, unit policy, author relation, signed cursor and composite message reference. Check console scope independently. Foreign rows are hidden.                                                                                                                       |
| Use a ticket as durable school access or substitute for guardian authority    | Separate ticket rights, Pilot support grant and child-specific processing decision. Revalidate every underlying request and audit the grant reference.                                                                                                                          |
| Submit unsafe evidence or create stored script                                | Block files, markup and detected identifiers. Escape plain text and restrict guide markup and link targets. Redact under controller direction.                                                                                                                                  |
| Mine support conversations through list or replay                             | Lists expose metadata only. Thread reads require fresh permission and audit. Encrypt conversations and replays, scope the key to the actor, expire replay at 7 days and redact under policy.                                                                                    |
| Leak or alter records through log capture or profiling                        | Use synthetic workloads, redacted attributes, bounded labels and least-privilege observability views. Keep app-level incident counts independent of personal data.                                                                                                              |
| Amplify requests across a foundation to starve one unit                       | Quotas, bounded fan-out, admission fairness, ageing across units and reserved resources. Keep cross-unit reads read-only.                                                                                                                                                       |
| Duplicate pay, settle from false proof or bypass finance gates under stress   | Owner row-level security, append-only journals, idempotency, verified provider events and reconciliation. Preserve entitlement, regional and authority gates.                                                                                                                   |
| Advertise false status or phish schools through a link                        | Separate publishing role, protected origin, reviewed links and public updates without account prompts. Support never asks for PIN, OTP or a bank credential.                                                                                                                    |
| Copy protected records across borders in tickets, backups or incident exports | Approved deployment classification and transfer basis, provider inventory, redacted notices and narrow access. Verify PP 71/2019 and PDP art. 56 evidence before enabling in scope. [Regulations](../architecture/external-systems.md#5-regulations-and-required-spec-coverage) |

## Acceptance Criteria

### AC-001: C1 happy path: the release gate passes or holds promotion on the budgets

Covers: FR-001, NFR-001, NFR-002, NFR-003
Given the 1,000-student fixture (and the larger fixture once Fariz approves it, Open Questions) and the declared
staging configuration, when the normal profiles have run with the minimum samples and the gate check reads their
results file, then the check exits 0 and lists every gated operation as passed with its p95, query count, job
acceptance and pool headroom. When the same results file has the payout-payment p95 replaced by 1.1 seconds, then the
check exits non-zero, names `payPayoutLine`, and the staging-to-production promotion is blocked, even though the
aggregate cash-write p95 passes. The measured values themselves are NFR-001–NFR-003 measurements recorded in the
release evidence.

### AC-002: C2 validation: bad page inputs do not start a scan

Covers: FR-002, FR-006, NFR-002
Given a signed-in role and an article list, when it passes limit 201, a one-character query or an unknown context,
then it receives validation-failed. When it passes a forged cursor, a cursor older than 15 minutes or a cursor for
a previous catalogue revision, then it receives `400 invalid-cursor` and no items.

### AC-003: C4 tenancy: pages keep author and scope

Covers: FR-002, FR-007, FR-008, BR-005
Given matching ticket timestamps and two staff members in unit A, when one pages through their tickets, then
each of their eligible tickets appears once in key order. When they reuse a cursor in unit B, then the server
refuses it without rows. A known ticket belonging to the other author or another unit is 404. A forged unit
without membership is 403 no-membership. A console query reaches ticket metadata only and emits no school rows.

### AC-004: C3 permission: guide and ticket actions follow roles

Covers: FR-006, FR-007, FR-008, FR-014, UX-001
Given a homeroom teacher, a board member and a console staff member without a school role in unit A, when they use
the appropriate scoped Help entry, then the homeroom teacher sees relevant published articles and can create a ticket, the
board can read only visible guides and only an authorised console role can open the console queue. A forbidden
tenant create or console reply is 403 and its action does not appear in the wrong role's UI.

### AC-005: C1 happy path: ticket to human response

Covers: FR-007, FR-008, FR-012, NFR-006, UX-002
Given an operator and authorised console staff, when the operator submits a valid work-blocked ticket for unit A,
then a code and version 1 return with 201 and the case is visible in the console within budget. When the console
replies and resolves using the current versions, then the operator reads the response in the ticket, the response
deadline is marked against the actual reply time and the ticket moves to resolved.

### AC-006: C2 validation: support accepts only the declared fields

Covers: FR-007, FR-008, BR-003, UX-002
Given a ticket form and reply form, when a submit includes a forbidden upload ID, an invalid context or text
longer than 2,000 characters, then it returns validation-failed. When either form includes a separated NIK,
a raw URL, HTML markup or a value marked as PIN, then it returns support-text-unsafe. The response contains
no submitted value and no ticket or message commits.

### AC-007: C5 concurrency: replay and version conflict

Covers: FR-007, FR-008, FR-011, UX-002
Given a timed-out create or reply, when the unchanged request is retried within seven days under the same key,
then it returns the saved response with Idempotent-Replayed and no duplicate message or audit. Changing the
payload under that key gives 422. Two different replies with the same ticket version yield one 201 and one 412
with currentVersion. Missing If-Match gives 428. A replay after membership loss is refused.

### AC-008: C3 permission: the grant is optional, temporary and independent

Covers: FR-009, BR-003, UX-004
Given a case that needs school-record inspection, when console staff has no grant or has a revoked or expired
grant, then the owner route denies the school-data read and the ticket thread remains accessible to authorised
console staff. When an authorised school role opens the Pilot access controls and grants one hour of read access,
then permitted reads in that unit succeed and use the grant in audit, while a write or foreign-unit read fails.
Closing or reopening the ticket never creates, extends or revokes a grant.

### AC-009: C7 audit: writes, sensitive reads and payload redaction

Covers: FR-011, BR-003, BR-005
Given tenant and console support actions, when a write and a detail read succeed, then they record the actor,
role, source, target and time, and safe old and new values on writes. The tenant write has its unit from scope.
The console write records the ticket's unit. When Audit becomes unavailable, then required writes roll back and
required reads return 503 without conversation content. When retention runs on an eligible ticket, then text
and stored reply replays are redacted or removed, header and evidence survive, and a held case is skipped.

### AC-010: C5 concurrency: resolve, reopen and close

Covers: FR-008, FR-011
Given a resolved ticket six days after resolution, when the requester reopens with the current version, then
it becomes open and requires a new console reply to resolve again. At the seven-day boundary a reopen fails
with support-ticket-state and the ticket reads as `closed`, even if the nightly step has not run. When close and another state change contend,
then at most one transition commits for the observed version. A closed ticket rejects replies.

### AC-011: C8 notice: support deadline and incident escalation

Covers: FR-012, NFR-004, NFR-006
Given a new work-blocked ticket accepted at 16:00 on a Friday and Monday is a national holiday, when the
calendar calculates nine remaining working hours from acceptance, then the deadline is Tuesday 16:00 WIB.
When the deadline passes without a human reply, then the queue marks it overdue and delivers one duty alert
despite a repeated deadline task or a repair by the nightly step. When it qualifies as a critical incident, then the owning
incident record tracks the 3-working-day target independently.

### AC-012: C9 entitlement: help remains available after lapse

Covers: FR-006, FR-014, FR-009
Given Finance is off for one unit and lapsed for another, when staff opens contextual Help from an old
bookmarked payout screen, then general help and eligible ticketing remain available. Finance actions are hidden
or receive the owner's module-not-active or module-read-only error as applicable. A support grant cannot
override those checks.

### AC-013: C10 weak network: retries retain the form and jobs recover

Covers: FR-003, FR-004, NFR-003, UX-002
Given a slow browser, a committed ticket response lost in transit and an export job interrupted after a
checkpoint, when connectivity returns, then the in-tab form retries with its original key, the job status is
pollable under the owner's contract and the export contains each authorised row once. Revoking access before
execution or result delivery blocks that step. A fourth transient failure leaves an operator-visible failure.

### AC-014: C6 money and capacity limits: abuse does not change school balances

Covers: FR-004, BR-002, NFR-003
Given a noisy unit at its admission ceiling and a quiet unit posting integer cash deposits, when the noisy unit
continues to submit, then excess requests receive 429 with Retry-After and no partial writes, while the quiet
unit records its deposit and reconciliation is exact. At deployment saturation excess work receives 503 and
processing returns to budget within 5 minutes of load normalising. An enrolment over the agreement quota
still returns the existing entitlement error.

### AC-015: C11 reports: many-unit foundation reads stay bounded

Covers: FR-002, FR-005, BR-001, NFR-002
Given a board member with access to 20 of 21 units in a targeted foundation fixture, when the board reads a
permitted existing report for the first semester, then only authorised units affect results, amounts are exact,
the report uses at most 83 statements and meets the 3-second p95. When an included unit's report read fails,
then the system returns a transient problem without partial totals or rows from the failed unit.

### AC-016: C6 money and limits: provider outage is visible without a false settlement

Covers: FR-003, FR-004, FR-010, FR-013, BR-002
Given payment collection is enabled for a participating unit, when the VA/QRIS provider times out and later
delivers its verified event twice, then the bill stays unconfirmed until owner evidence arrives, one effect is
posted, merchant fees and settlement are reconciled separately, and cash operations continue. The Help text
directs a user to check payment status before paying again. The status page shows the actual affected component.

### AC-017: C10 outside system failure: status and disaster recovery

Covers: FR-010, FR-013, NFR-004, NFR-008
Given sign-in and the API are unavailable during a staged incident, when on-call confirms impact and performs
the recovery drill, then the separate status page stays reachable, publication and update deadlines are
recorded, and no tenant data appears. Restore meets the RTO and RPO and verifies ledger totals and isolation.
When a publication's next update time passes during an active incident, the independently served page shows the stale-state message and last update.

### AC-018: C12 usability: accessible and relevant Indonesian Help

Covers: FR-006, BR-004, NFR-007, UX-001, UX-003, UX-004
Given a low-bandwidth 360 × 640 viewport and keyboard and screen reader, when a TK operator opens import
help, an MI operator opens the same context, and a treasurer checks pending payment, then guides show the
appropriate Dapodik or EMIS workflow and approved guidance, measure within budget, and expose readable focus,
return and status controls. A missing guide shows the stated empty result or general fallback. Review verifies
the separate treatment of SimPel, cash custody, fees and voluntary donations against the cited sources.

### AC-019: C11 operational evidence: cost and privacy alerts are actionable

Covers: FR-001, FR-013, NFR-004, NFR-005
Given a recorded reference run including backup, labour and both traffic shapes, when operations projects the
monthly cost, then it publishes integer rupiah, student-months, assumptions, forecast and pass or fail against
Rp575. A forecast beyond 80% raises an alert. When a fixture triggers a privacy incident, then the runbook
preserves only authorised evidence and tracks the 24-hour processor and 3 × 24-hour controller deadlines.

### AC-020: C11 import and year boundary: approved sources and result links

Covers: FR-003, FR-005, BR-001, NFR-003
Given synthetic TK and madrasah source files, the second semester in progress and different closing days per
unit, when operators preview imports, generate an authorised report and run year rollover in the July profile,
then the results retain source and unit evidence, existing school and finance dates and per-unit totals.
When someone reuses an expired result link, then it fails and the authorised user can retrieve a new short-lived
link through the owner contract. Attempts to use the link after entitlement or access loss follow the owner's
export and delivery restrictions.

## Stories

| Story   | Title                                                                    | Delivers                               | Depends on       | Size |
| ------- | ------------------------------------------------------------------------ | -------------------------------------- | ---------------- | ---- |
| ST-23.0 | Contract: Help and ticket 501 operations, permissions, schemas and event | Contract                               | —                | S    |
| ST-37.0 | Contract: capacity response and owner budget inventory                   | Contract                               | —                | S    |
| ST-23.1 | Backend: role-scoped article catalogue and cursor                        | AC-002, AC-004, AC-012, AC-018         | ST-23.0          | M    |
| ST-23.2 | Backend: ticket store, creation, reads, tenancy and audit                | AC-003–AC-007, AC-009                  | ST-23.0          | M    |
| ST-23.3 | Backend: replies, versioned transitions and retention                    | AC-005–AC-007, AC-009, AC-010          | ST-23.2          | M    |
| ST-23.4 | Backend: first-response deadline and duty alert                          | AC-005, AC-011                         | ST-23.2          | S    |
| ST-23.5 | Web: Help and contextual guides, including role paths                    | AC-004, AC-012, AC-018                 | ST-23.0          | M    |
| ST-23.6 | Web: submit, follow and reply, with access screen link                   | AC-005–AC-010, AC-012, AC-013          | ST-23.0          | M    |
| ST-23.7 | Web: console queue and reply workflow                                    | AC-004, AC-005, AC-008, AC-010, AC-011 | ST-23.0          | S    |
| ST-23.8 | Operations: independent status page and publishing runbook               | AC-016, AC-017, AC-018                 | ST-23.0          | M    |
| ST-37.1 | Capacity: synthetic fixtures and repeatable peak profiles                | AC-001, AC-014–AC-016, AC-020          | ST-37.0          | M    |
| ST-37.2 | Backend: roster and fund workspace query budgets                         | AC-001, AC-003, AC-015                 | ST-37.0          | M    |
| ST-37.3 | Backend: report plans and authorised foundation fan-out                  | AC-001, AC-015, AC-020                 | ST-37.0          | M    |
| ST-37.4 | Backend: admission, fair work queues and checkpoint recovery             | AC-013, AC-014, AC-016, AC-020         | ST-37.0          | M    |
| ST-37.5 | Operations: budgets, telemetry, cost worksheet and rehearsals            | AC-001, AC-011, AC-016, AC-017, AC-019 | ST-37.1, ST-23.8 | M    |

## Rollout

- `notify.help_centre` gates the catalogue and navigation, `billing.support_tickets` gates the conversation
  routes and console queue. Ship Help and public status first, ticketing after permissions, grant boundaries
  and audit tests pass. Disabled new flows return module-not-active. Access, privacy requests and support grants
  remain on their original paths. The platform flow does not require a paid module.
- `billing.support_tickets` is checked per target unit for console reads and writes. Console lists omit disabled
  units before paginating. Rollback disables new case activity while keeping committed cases and audit history.
  Deadline, retention and scope rules remain in force. On-call handles already escalated cases through the
  operational process and posts service impact if needed.
- Graduated capacity gates apply to staged traffic and capacity admission. `org.capacity_admission` enables
  the new shared thresholds per unit, beginning in staging. A rollback restores the prior admission profile
  while preserving owner quotas, security throttles and already admitted jobs. Tenancy and financial correctness
  are unconditional. Do not remove a safe database index during an active incident.
- Prove restore, quiet-unit isolation during overload, cash and payout reconciliation, report accuracy, status
  publishing and queue recovery before enabling for the Pilot foundation. Expand from the three-unit deployment
  to the larger envelope after reviewing the burst and cost evidence. Production enablement requires Fariz's
  approval and verified deployment classification, transfer basis and retention instructions.
- Public status keeps an independent release and is available throughout staged rollout and rollback. Restore
  its most recent verified publication if a status deployment fails.

## Open Questions

- [BLOCKING] Will Fariz approve the proposed 20-unit / 24,000-student deployment fixture, latency gates and the
  v0.5.0 cost ceiling, or set a different staging budget before release-gate approval? Decides: Fariz. By: before ST-37.1 builds the fixtures; it can stop that story. Meanwhile the 1,000-student fixture and the ROADMAP's 1,000-student load test are the gate (AC-001).
- [BLOCKING] Who owns the duty queue and publication credentials, and will the response targets and holiday
  calendar be staffed before support tickets open to schools? Decides: Fariz. By: before `billing.support_tickets` is enabled in production. Meanwhile ST-23.0 declares the operations and tickets stay off.
- [BLOCKING] Has the data controller approved classification, transfer safeguards, retention schedule and incident
  recipients for the deployed support stack and backup locations before production activation? Decides: the data controller of each foundation. By: before production activation. Meanwhile staging uses synthetic tickets only.
- [NON-BLOCKING] Should cases later notify staff by email? Default assumed for this release is the in-app thread
  and queue. Email remains a separate delivery design with templates, consent and routing reviewed then.
- [NON-BLOCKING] Should a board member open tickets for a foundation? Default assumed is read-only guidance,
  with staff raising cases in the unit concerned.

## Changes

- 2026-12-05: first draft for EP-37 and EP-23 using the Next release gates, Pilot contracts and Indonesian ecosystem evidence.
- 2026-12-07: exit-export dataset `billing.unit_support_tickets` declared for 0021 ([ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Review fixes).
- 2026-12-07: each BLOCKING question names who decides, by when, and what the contract story assumes meanwhile.
- 2026-12-07: Summary for approval added.
- 2026-12-07: tickets extend 0002's `billing.support_ticket` (operations renamed with the Unit prefix, console reuses 0002's operations, event and outbox removed, deadline is a delayed task, close is checked on read and by the `billing.support_tickets` step); flag renamed `billing.support_tickets`; "teacher" is the homeroom teacher of 0005; AC-001 is a gate check; cursor errors use the convention's `400 invalid-cursor`; 0002 added to Depends on.

# 0015. Notifications

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.1.0 (transactional email: invitation, sign-in reset, incident notice, delivery list), v0.2.0 (inbox, finance and work notices)
Epics: EP-17
Modules: notify, adapters (email provider), apps/frontend/web
Depends on: 0002 (outbox relay in the cloud, nightly steps, working days), 0003 (invitations and sign-in resets), 0004 (foundation contacts), 0005 (`access.HoldersOf`, roles), 0007 (`people.Staff`, staff record bounce flag), 0009 (audit)
Integrates with: 0001 and 0012–0014 (finance events, v0.2.0 part; 0013 events from v0.2.x), 0008 and 0010 (work events), 0006 (activation notices, later)
Updated: 2026-12-07

## Summary for approval

- **Decides:** `notify.Enqueue` writes a notice in the caller's transaction, so a notice exists only if the change
  commits. Transactional email (invitation, sign-in reset and the incident notice to the foundation) ships in v0.1.0
  ([ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Email in v0.1.0), with retries, bounce and complaint handling that flags the staff record, suppression per unit, and an
  operator delivery list with retry. In v0.2.0 staff get an in-app inbox per unit and notices for handovers waiting
  for verification, approval requests and finance status changes, with coalesced emails and rate limits. Emails carry
  no student or guardian data, only the unit, the action, a count and a link; one-time links are erased after
  delivery.
- **Leaves to later releases:** messages to guardians (receipts by email, v0.3.0 with 0010; app notices with 0025,
  v0.4.0); WhatsApp, SMS and push (0023, 0025); preferences and quiet hours; the cross-module task inbox (0027,
  v0.4.0); the later-release templates and contracts.
- **Assumed defaults a reviewer may strike:** OQ-1 the email provider is chosen in an ADR before ST-17.7, with a data
  processing agreement before production; OQ-2 a no-reply sender on a product subdomain; OQ-3 no guardian email
  receipts in the Pilot; OQ-4 the teller sees deduction requests in-app only.
- **Risks:** the provider choice (OQ-1) blocks real invitations in staging and production, so it must land before the
  v0.1.0 due date; bounced addresses block onboarding of the affected staff until the operator fixes the address.
- **Release split:** ST-17.0, ST-17.1, ST-17.3, ST-17.6 to ST-17.10 are v0.1.0; ST-17.2, ST-17.4 and ST-17.5 are
  v0.2.0.

## Objective

Staff learn on time that something needs them: an invitation to join, a reset sign-in, handovers waiting for the
treasurer's verification, and requests waiting for their approval. Each notice appears in the app's inbox for the unit
it belongs to and, where the template says so, as an email in plain Indonesian. Operators can see whether an email
arrived or bounced. Emails never carry more personal data than the recipient may see, and in the Pilot they carry no
student data at all. Success: every Pilot event that requires a notice produces exactly one inbox item per recipient
and at most one email, 95% of emails are handed to the provider within 2 minutes of the triggering commit, and every
hard bounce is flagged on the staff record.

## Evidence and assumptions

- Evidence: EP-17 scope is "in-app and email: invitations, resets, pending verifications, approval requests"; ST-17.1
  cases: "C2 Bounced addresses are flagged on the staff record. C5 One event sends one email." (ROADMAP).
- Evidence: invitations and sign-in resets were 0002/R4; identity is Clerk only, invitations are Cendekia's own records
  with a 7-day link (ADR 0008, ROADMAP ST-02.1, ST-02.2). Clerk's own sign-in code emails are not sent by `notify`.
- Evidence: events carry IDs, amounts and the unit, never names or contacts; delivery is at least once and consumers
  use `event.Once` (conventions, `kernel/event/inbox.go`).
- Evidence: guardians have no login during the Pilot; they approve deductions with a PIN at the teller (spec brief,
  ROADMAP ST-15.3).
- Evidence: in the cloud, outbox events are delivered by the relay trigger of 0002/FR-018; nightly work runs as a step of
  the `reconcile` job (0002, Behaviour).
- Assumption: every Pilot staff member has an email address on their staff record (0007). If wrong: those staff get
  inbox items only, and the delivery list shows `no_address`.
- Assumption: the email provider accepts per-message metadata and reports delivery, bounce and complaint events by a
  signed webhook. If wrong: the adapter polls the provider's event API from the nightly step and bounce flags arrive up
  to a day late.

## Non-Goals

- Messages to guardians (deposit receipts, deduction notices): the receipt channel is 0001's decision; guardian app
  notices arrive with the mobile app in v0.4.0 (0025) and WhatsApp with 0023.
- WhatsApp, SMS and push notifications: 0023 and 0025, v0.4.0.
- Per-user notification preferences and quiet hours: every Pilot notice is transactional and mandatory.
- Announcements and teacher–guardian messages: 0023 (communication).
- Choosing the email vendor: an adapter behind a port, decided in OQ-1.
- A cross-module task inbox: 0027 (search and task inbox), v0.4.0. The inbox here lists notices, not tasks.

## Requirements

### Producing notices

- FR-001: The system shall offer `notify.Enqueue(ctx, tx, Message)`, which writes the inbox items and email deliveries
  of a message in the caller's transaction, so a notice exists if and only if the caller's change commits.
- FR-002: When `auth` creates or resends an invitation or resets a staff member's sign-in (0003), it shall call
  `Enqueue` with template `invitation` or `sign_in_reset`, the address and the one-time link as a secret parameter.
- FR-003: When notify handles `finance.handover_submitted` (0012), it shall create a `verification_pending` inbox item
  for every staff member who holds `finance.handover.count` in that unit, and queue the matching email.
- FR-004: Notify shall create an `approval_requested` item for each holder of the request's approve permission in the
  unit, except the requester, when it handles `finance.withdrawal_requested`, `finance.deposit_correction_requested`,
  `finance.purpose_proposed` or `finance.deduction_requested` (owned by 0001, 0012 and 0013).
  The staff permissions for withdrawals and deductions allow presenting the guardian PIN flow. The guardian makes
  the decision (0013).
- FR-005: When the incident runbook sends a breach notice (0002/FR-030), the console shall call `Enqueue` with template
  `incident_notice`, the foundation's board members and contact address (0004), and the text the console staff wrote.
- FR-006: The system shall handle every consumed event through `event.Once`, so a redelivered event creates no second
  inbox item and no second email.
- FR-007: If a recipient lookup returns no holder for a required permission, then notify shall record the event as
  handled with outcome `no_recipient` and raise the `notify-no-recipient` alert with the unit and template.
- FR-008: When notify handles a finance status event listed in the event table, it shall create an inbox item for the eligible recipients. For the weekly report it shall also queue email. Notices contain a status and a link, with access checked again when the recipient opens the link.
- FR-009: When notify receives a work event in the event table, it shall route the inbox item to the specified
  recipients after checking current scope. A platform audit chain break raises a console alert. Account
  deactivation cancels queued email deliveries to the account.

### Email delivery

- FR-010: When a delivery is queued, the system shall render the template in Indonesian, send it through the
  `EmailSender` port, and record the provider message ID and status `sent`.
- FR-011: If the provider returns a temporary error, then the system shall retry after 1, 5, 30, 120 and 360 minutes,
  and set status `failed` with the provider's error code after the 5th retry fails.
- FR-012: The system shall coalesce emails of the same template to the same address within 15 minutes into one email
  that states the count, mark the others `coalesced`, and never send more than one email for one event.
- FR-013: If an address has received 10 emails in the last 60 minutes or 30 in the last 24 hours, then the system shall
  hold further deliveries to it as `rate_limited` and send them coalesced when the window allows.
- FR-014: If an address is suppressed in the unit, then the system shall set new deliveries to it to `suppressed`
  without calling the provider; `invitation` and `sign_in_reset` are also shown to the operator as undeliverable.
- FR-015: If the recipient staff record has no email address, then the system shall create the inbox item and record
  the delivery as `no_address` without calling the provider.
- FR-016: The system shall update a delivery's status from the provider's signed webhook, within the unit named in the
  message metadata, when the provider reports `delivered`, `bounced` (hard or soft) or `complained`.
- FR-017: If a webhook's signature is invalid, then the system shall answer `401 invalid-signature`; if its delivery ID and
  unit match no sent delivery, it shall answer `204` without change; both record a counter metric.
- FR-018: When a hard bounce or complaint arrives, the system shall suppress the address in that unit and publish
  `notify.email_bounced` with the staff ID and unit, so the staff record shows the flag (0007).
- FR-019: When 3 soft bounces for an address arrive within 72 hours, the system shall suppress it for 72 hours.
- FR-020: When an operator retries a `failed` delivery, the system shall queue a new attempt and keep the old one.
- FR-021: If the delivery to retry is not `failed`, then the system shall refuse it with `409 delivery-not-retryable`.

### Inbox

- FR-030: When a staff member opens the inbox, the system shall list only their own items in the current unit, newest
  first, with unread items marked.
- FR-031: When a staff member marks an item read, or all items up to a time, the system shall record the read time and
  return the new state; marking a read item read again changes nothing.
- FR-032: If a staff member asks for another person's item, then the system shall answer `404 not-found`.
- FR-033: The system shall return the unread count of the current unit for the inbox badge.

### Content and retention

- FR-040: The system shall render only the typed parameters a template declares; an undeclared parameter fails the
  `Enqueue` call with an error and the caller's transaction rolls back.
- FR-041: When a delivery reaches a final status, or 7 days after it was queued, the system shall erase its secret
  parameters (one-time links).
- FR-042: The nightly step shall delete inbox items older than 180 days and email deliveries older than 90 days, and
  replace the address of deliveries older than 30 days with its hash.

### User experience

- UX-001: The top bar shows a bell with the unread count (hidden at 0, "99+" above 99) and an accessible label
  "Notifikasi, 3 belum dibaca".
- UX-002: The inbox lists title, short body, relative time ("5 menit lalu") and a link; empty state "Belum ada
  notifikasi."; error state "Notifikasi tidak dapat dimuat. Coba lagi."; on a weak connection the last loaded list
  stays visible with "Menampilkan data terakhir".
- UX-003: The operator's delivery list shows template, recipient name (resolved from people), masked address
  (`f***@contoh.sch.id`), status in Indonesian ("Terkirim", "Diterima", "Ditolak alamat", "Gagal", "Ditahan",
  "Tanpa alamat") and a "Kirim ulang" action only on `failed`.

## Business Rules

- BR-001: An email carries no student or guardian name, national identifier, class, balance or amount. It names the
  unit, the action and a count, and links to the app, where sign-in and permissions apply.
- BR-002: An inbox item's text contains only data its recipient's role may read in that unit at creation time.
- BR-003: Inbox items belong to one recipient in one unit; no role, including the principal and console staff, reads
  another person's items.
- BR-004: Templates are code: each has a key, a version, an Indonesian subject and body, and declared parameters.
  Copy changes go through review like any other code.
- BR-005: Email addresses never appear in events, logs, metrics or problem details.
- BR-006: Suppression is per address per unit; correcting the staff member's address (a new address) is not suppressed.

## Quality Requirements

- NFR-001: Delivery latency: 95% of emails handed to the provider within 2 minutes of the triggering commit (set by:
  this spec from the treasurer's handover flow; measured from the delivery's `queuedAt` to `sentAt`).
- NFR-002: Inbox latency: an inbox item is listable within 60 seconds of the triggering event's commit (set by: 0002
  relay delivery target, AC-012 there).
- NFR-003: Inbox reads: the list and the unread count respond within 500 ms at the 95th percentile for 1,000 items per
  recipient (set by: this spec; checked in the integration suite).
- NFR-004: Sending domain authentication: SPF, DKIM and DMARC pass for 100% of sent mail (set by: this spec; OQ-2 for
  the domain).
- NFR-005: Provider cost: threshold: unset (OQ-1). The Pilot volume estimate is below 3,000 emails a month.

## Contract

### Operations (`notify`)

| Operation                    | Method and path                             | Permission                                  | Idempotency | Success | Errors (codes)           | Covers                 |
| ---------------------------- | ------------------------------------------- | ------------------------------------------- | ----------- | ------- | ------------------------ | ---------------------- |
| `listNotifications`          | `GET /notifications`                        | `notify.notification.read` (own items)      | —           | 200     | —                        | FR-030, BR-003, UX-002 |
| `countUnreadNotifications`   | `GET /notifications/unread-count`           | `notify.notification.read` (own items)      | —           | 200     | —                        | FR-033, UX-001         |
| `readNotification`           | `POST /notifications/{notificationId}/read` | `notify.notification.update` (own items)    | —           | 200     | —                        | FR-031, FR-032         |
| `readAllNotifications`       | `POST /notifications/read-all`              | `notify.notification.update` (own items)    | —           | 200     | —                        | FR-031                 |
| `listEmailDeliveries`        | `GET /email-deliveries`                     | `notify.delivery.read`                      | —           | 200     | —                        | FR-014, FR-015, UX-003 |
| `retryEmailDelivery`         | `POST /email-deliveries/{deliveryId}/retry` | `notify.delivery.retry`                     | key         | 201     | `delivery-not-retryable` | FR-020, FR-021         |
| `receiveEmailProviderEvents` | `POST /provider-events`                     | none: provider signature checked by adapter | —           | 204     | `invalid-signature`      | FR-016, FR-017         |

- Roles (seeded by 0005): `notify.notification.read` and `.update` for every staff role; `notify.delivery.read` for
  operator and principal; `notify.delivery.retry` for operator. Tenant operations take `X-Unit-ID`.
- `receiveEmailProviderEvents` is the one operation without a user session or unit header: the adapter verifies the
  provider signature, and the unit comes from the message metadata set at send time. It is rate limited to 600
  requests a minute per source IP (`429 rate-limited`).
- `retryEmailDelivery`: at most 10 calls a minute per user (`429 rate-limited`).
- `notify` is a platform module: no entitlement check. Email sending is behind flag `notify.email`; inbox items are
  always created.
- Lists: `limit` default 50, maximum 200; `listNotifications` order `createdAt` desc then `id` desc, filter `status`
  (`unread`, `read`); `listEmailDeliveries` order `queuedAt` desc then `id` desc, filters `status`, `template`,
  `recipientStaffId`, `queuedFrom`, `queuedTo`.

### Schemas

```yaml
components:
  schemas:
    Template:
      type: string
      enum:
        [
          invitation,
          sign_in_reset,
          verification_pending,
          approval_requested,
          finance_status,
          weekly_report_ready,
          work_status,
          incident_notice,
        ]
    Notification:
      type: object
      required: [id, template, title, body, status, createdAt, version]
      additionalProperties: false
      properties:
        id: { type: string, format: uuid }
        template: { $ref: "#/components/schemas/Template" }
        title: { type: string, maxLength: 120 }
        body: { type: string, maxLength: 500 }
        linkPath:
          {
            type: string,
            maxLength: 200,
            pattern: "^/[A-Za-z0-9/_?=&.-]*$",
            description: Path in the web app.,
          }
        status: { type: string, enum: [unread, read] }
        createdAt: { type: string, format: date-time }
        readAt: { type: string, format: date-time }
        version: { type: integer, format: int32, minimum: 1 }
    NotificationPage:
      type: object
      required: [items]
      additionalProperties: false
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/Notification" } }
        nextCursor: { type: string, maxLength: 200 }
    UnreadCount:
      type: object
      required: [unread]
      additionalProperties: false
      properties:
        unread: { type: integer, format: int32, minimum: 0 }
    ReadAllRequest:
      type: object
      required: [before]
      additionalProperties: false
      properties:
        before:
          {
            type: string,
            format: date-time,
            description: Marks read every own item created at or before this.,
          }
    ReadAllResult:
      type: object
      required: [updated]
      additionalProperties: false
      properties:
        updated: { type: integer, format: int32, minimum: 0 }
    DeliveryStatus:
      type: string
      enum:
        [
          queued,
          rate_limited,
          sent,
          delivered,
          bounced,
          complained,
          failed,
          suppressed,
          coalesced,
          no_address,
        ]
    EmailDelivery:
      type: object
      required: [id, template, status, attempts, queuedAt, maskedAddress, version]
      additionalProperties: false
      properties:
        id: { type: string, format: uuid }
        template: { $ref: "#/components/schemas/Template" }
        recipientStaffId: { type: string, format: uuid }
        maskedAddress:
          {
            type: string,
            maxLength: 254,
            description: First character and domain only; empty for no_address.,
          }
        status: { $ref: "#/components/schemas/DeliveryStatus" }
        attempts: { type: integer, format: int32, minimum: 0, maximum: 6 }
        errorCode: { type: string, maxLength: 64, pattern: "^[a-z0-9_]+$" }
        queuedAt: { type: string, format: date-time }
        sentAt: { type: string, format: date-time }
        finalAt: { type: string, format: date-time }
        retryOf: { type: string, format: uuid }
        version: { type: integer, format: int32, minimum: 1 }
    EmailDeliveryPage:
      type: object
      required: [items]
      additionalProperties: false
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/EmailDelivery" } }
        nextCursor: { type: string, maxLength: 200 }
```

`receiveEmailProviderEvents` takes the provider's raw body (at most 256 KiB); its shape belongs to the adapter and is
not in the contract.

### Errors

| Code                     | Status | Title (shown to users)              | When                                                      |
| ------------------------ | ------ | ----------------------------------- | --------------------------------------------------------- |
| `delivery-not-retryable` | 409    | Email ini tidak dapat dikirim ulang | Retry of a delivery whose status is not `failed` (FR-021) |
| `invalid-signature`      | 401    | Tanda tangan tidak valid            | Provider webhook signature missing or wrong (FR-017)      |

### Events

Published:

| Event                  | Published when                                 | Payload          | Consumers                    |
| ---------------------- | ---------------------------------------------- | ---------------- | ---------------------------- |
| `notify.email_queued`  | `Enqueue` writes an email delivery             | `EmailQueuedV1`  | `notify` (its own sender)    |
| `notify.email_bounced` | Hard bounce or complaint suppresses an address | `EmailBouncedV1` | `people` (staff record flag) |

Consumed (names owned by the publishing spec; notify maps each to a template and a permission):

| Event                                  | Owner | Template               | Recipients: holders of                                                                                                                         |
| -------------------------------------- | ----- | ---------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| `finance.handover_submitted`           | 0012  | `verification_pending` | `finance.handover.count`                                                                                                                       |
| `finance.withdrawal_requested`         | 0013  | `approval_requested`   | `finance.withdrawal.approve`, not requester; when `needs_authorization`, `finance.withdrawal.authorize` (the unit's treasurers), not requester |
| `finance.withdrawal_authorized`        | 0013  | `approval_requested`   | `finance.withdrawal.approve` (teller desk), not requester                                                                                      |
| `finance.deposit_correction_requested` | 0001  | `approval_requested`   | `finance.correction.approve`, not requester                                                                                                    |
| `finance.purpose_proposed`             | 0013  | `approval_requested`   | `finance.purpose.approve`, not requester                                                                                                       |
| `finance.deduction_requested`          | 0013  | `approval_requested`   | `finance.deduction.approve` (teller desk)                                                                                                      |
| `finance.handover_closed`              | 0012  | `finance_status`       | Holder with `finance.handover.read`                                                                                                            |
| `finance.handover_disputed`            | 0012  | `finance_status`       | Holder and principal with `finance.handover.read`                                                                                              |
| `finance.shortage_recorded`            | 0012  | `finance_status`       | Principal with `finance.cash_difference.read`                                                                                                  |
| `finance.day_closed`                   | 0012  | `finance_status`       | Principal with `finance.day_close.read`                                                                                                        |
| `finance.deposit_correction_decided`   | 0001  | `finance_status`       | Requester with `finance.correction.read`                                                                                                       |
| `finance.deduction_approved`           | 0013  | `finance_status`       | Requester with `finance.deduction.read`                                                                                                        |
| `finance.deduction_declined`           | 0013  | `finance_status`       | Requester with `finance.deduction.read`                                                                                                        |
| `finance.deduction_expired`            | 0013  | `finance_status`       | Requester with `finance.deduction.read`                                                                                                        |
| `finance.withdrawal_paid`              | 0013  | `finance_status`       | Requester with `finance.withdrawal.read`                                                                                                       |
| `finance.purpose_payment_paid`         | 0013  | `finance_status`       | Requester with `finance.purpose_payment.read`                                                                                                  |
| `finance.weekly_report_ready`          | 0014  | `weekly_report_ready`  | Principal with `finance.weekly_report.read`                                                                                                    |
| `auth.account_deactivated`             | 0003  | —                      | Cancel the account’s queued deliveries                                                                                                         |
| `access.membership_changed`            | 0005  | `work_status`          | Affected staff account if it can still read its inbox in the unit                                                                              |
| `roster.homeroom_assigned`             | 0007  | `work_status`          | Assigned staff with `roster.class_group.read`                                                                                                  |
| `people.guardian_pin_locked`           | 0007  | `work_status`          | Operators with `people.guardian.reset_pin`                                                                                                     |
| `importer.export_completed`            | 0008  | `work_status`          | Staff requester with `importer.export.read`                                                                                                    |
| `audit.chain_broken`                   | 0009  | —                      | Console alert for staff with `audit.platform_entry.read`                                                                                       |
| `privacy.request_due_soon`             | 0009  | `work_status`          | Principal and operator with `privacy.request.read`                                                                                             |
| `setting.policy_change_proposed`       | 0010  | `work_status`          | Eligible principal with `setting.policy.approve`                                                                                               |
| `setting.policy_changed`               | 0010  | `work_status`          | Proposer with `setting.policy.read`                                                                                                            |

```yaml
components:
  schemas:
    EmailQueuedV1:
      type: object
      required: [delivery_id, unit_id]
      properties:
        delivery_id: { type: string, format: uuid }
        unit_id: { type: string, format: uuid }
    EmailBouncedV1:
      type: object
      required: [unit_id, staff_id, kind, occurred_at]
      properties:
        unit_id: { type: string, format: uuid }
        staff_id: { type: string, format: uuid }
        kind: { type: string, enum: [hard_bounce, complaint] }
        occurred_at: { type: string, format: date-time }
```

### Templates

| Key                    | Channels      | Subject (Indonesian)                          | Parameters                                                     |
| ---------------------- | ------------- | --------------------------------------------- | -------------------------------------------------------------- |
| `invitation`           | email         | Undangan bergabung di Cendekia – {unitName}   | `unitName`, `roleLabel`, `expiresOn`; secret `link`            |
| `sign_in_reset`        | email, in-app | Akses masuk Cendekia Anda diatur ulang        | `unitName`, `expiresOn`; secret `link`                         |
| `verification_pending` | email, in-app | {count} serah terima menunggu verifikasi      | `unitName`, `count`                                            |
| `approval_requested`   | email, in-app | {count} permintaan menunggu persetujuan Anda  | `unitName`, `count`, `requestKind` (enum, Indonesian label)    |
| `finance_status`       | in-app        | Status transaksi tabungan                     | `unitName`, `statusLabel`, `link`                              |
| `weekly_report_ready`  | email, in-app | Laporan mingguan tabungan tersedia            | `unitName`, `link`                                             |
| `work_status`          | in-app        | Perubahan di Cendekia                         | `unitName`, `statusLabel`, `link`                              |
| `incident_notice`      | email         | Pemberitahuan insiden data – {foundationName} | `foundationName`, `noticeText` (≤ 4,000 characters), `contact` |

Every email has a plain-text part, a footer "Email ini dikirim otomatis oleh Cendekia. Jangan membalas email ini." and
no tracking pixels or click-tracking links.

#### Later-release templates

| Key                             | Channel and audience                  | Parameters and link                                                            | Release                  |
| ------------------------------- | ------------------------------------- | ------------------------------------------------------------------------------ | ------------------------ |
| `signup_review_update`          | Verified applicant notice             | Status and authenticated signup destination                                    | Release v0.3.0, for 0017 |
| `signup_trial_started`          | Verified applicant notice             | Status and authenticated signup destination                                    | Release v0.3.0, for 0017 |
| `signup_conversion_update`      | Verified applicant notice             | Status and authenticated signup destination                                    | Release v0.3.0, for 0017 |
| `fee_due_review`                | In-app scoped staff                   | `school_day`, `invoice_count`, protected fee aging link                        | Release v0.3.0, for 0019 |
| `gateway_reconciliation_review` | In-app scoped staff                   | School day, exception count and protected reconciliation link                  | Release v0.3.0, for 0020 |
| `communication_report_opened`   | In-app eligible Moderation staff      | “Ada laporan komunikasi yang perlu ditinjau.” and a fixed moderation-list link | Release v0.4.0, for 0023 |
| `admission_contact_code`        | Purpose-bound contact-handle delivery | `unitName` and ephemeral `code`                                                | Release v0.4.0, for 0024 |
| `admission_status`              | Verified contact-handle delivery      | `unitName` and fixed portal entry link                                         | Release v0.4.0, for 0024 |
| `payout_approval_requested`     | In-app principals of the unit         | `unitName`, `classGroupName`, `payoutDate`; link to the batch                  | Release v0.5.0, for 0029 |
| `payout_batch_approved`         | In-app the creating treasurer         | `classGroupName`, `payoutDate`; link to the batch                              | Release v0.5.0, for 0029 |
| `payout_unclaimed`              | In-app treasurers of the unit         | `classGroupName`, `count`; link to the batch's unclaimed lines                 | Release v0.5.0, for 0029 |

The 0018 contractual notice templates cover invoice issue, due reminder, grace, read-only, lapse and restored access (Release v0.3.0, for 0018). Resolve the current billing destination before handoff. Carry no protected tax evidence or attachments.

Generic school alert copy is “Ada pengumuman baru di Cendekia.” for announcements and “Ada pesan baru di Cendekia.” for guardian messages (Release v0.4.0, for 0023). Use a fixed first-party sign-in entry point for external channels.

### Module contracts

```go
// notify/contract.go
type Template string // the keys above

type Recipient struct {
	StaffID people.StaffID // set for staff; inbox item plus email to the staff record's address
	Address string         // set only for invitation, sign_in_reset and incident_notice
}

type Message struct {
	Template     Template
	To           []Recipient       // 1–50
	Params       map[string]string // only the template's declared parameters (FR-040)
	SecretParams map[string]string // erased after delivery (FR-041)
	SourceKey    string            // dedupe key per unit, template and recipient, max 120 characters
}

type Service interface {
	Enqueue(ctx context.Context, tx pgx.Tx, m Message) error
}

// notify/internal/application/ports.go; the adapter in apps/backend/adapters/{vendor} implements it.
type EmailSender interface {
	Send(ctx context.Context, e Email) (providerMessageID string, err error) // ErrTemporary or ErrPermanent wrapped
	ParseEvents(r *http.Request) ([]ProviderEvent, error)                    // verifies the signature
}
```

Consumed: `access.HoldersOf(ctx, permission string, target access.Target) ([]value.ID, error)` (0005);
`people.Staff(ctx, StaffID, on) (StaffInfo, error)` with `Email` (0007); `org.Unit(ctx, UnitID)` for the unit name and
`org.FoundationContacts(ctx, FoundationID)` (0004) and `access.BoardAccounts(ctx, FoundationID)` (0005), resolved to verified addresses through `auth.VerifiedEmail` (0003); `audit.Record` (0009) for `retryEmailDelivery`; `job.Queue` with a
delay for retries; the nightly step list (0002).

### Later-release module contracts

These contracts are later releases and are not part of Pilot approval.

Each declaration applies starting with the indicated release and remains subject to that release’s activation and scope checks.

#### Release v0.3.0, for 0017

**Applicant notices.** `EnqueueSignupNotice(ctx context.Context, tx pgx.Tx, msg SignupNotice) error`.
Message carries application ID, verified recipient assertion reference, template key and dedupe key, never the
raw evidence. Register `signup_review_update`, `signup_trial_started` and `signup_conversion_update` with
no child data. Resolve the verified address inside the delivery boundary and retry without re-provisioning.

#### Release v0.3.0, for 0018

**Contractual notices.** `EnqueueSubscriptionNotice(ctx context.Context, tx pgx.Tx, in SubscriptionNotice) error` for verified foundation
billing contact and approved client role inbox. Store event kind, invoice/contract ID and bounded dedupe
key, with current contact resolution inside the delivery boundary. Templates cover issue, due reminder,
grace, read-only, lapse and restored access. No attachments or protected tax evidence in notification bodies.

#### Release v0.3.0, for 0019

**Fee review notice.** Register `fee_due_review` for in-app staff delivery only.
Parameters `school_day` and `invoice_count`. Use an opaque source key and link to fee aging. No pupil detail,
email, WhatsApp or push. Current 0015 staff-recipient contract remains unchanged.

#### Release v0.3.0, for 0020

**Gateway review notice.** Register `gateway_reconciliation_review` as in-app staff only,
with school day and exception count plus protected navigation to the relevant reconciliation. The signature
of `Enqueue` stays unchanged.

#### Release v0.4.0, for 0022

**Guardian attendance notice reconciliation.**

```go
type GuardianAttendanceIntent struct {
    SourceKey string
    Child people.StudentID
    Guardian people.GuardianID
    AuthorityVersion value.ID
    IntentRevision int32
    Eligible bool
    LinkTarget value.ID // suppress if no authenticated route for this guardian and child
}
ReconcileGuardianAttendanceNotice(ctx context.Context, tx pgx.Tx, intent GuardianAttendanceIntent) error
```

Update the stable per-unit recipient intent in the caller's transaction. Resolve only a verified authenticated guardian destination and recheck child authority and `guardian_attendance` consent just before handoff. Use a generic attendance notice and authenticated app link. An absent route yields a visible staff suppression reason. Keep personal marks and addresses out of the handoff.

#### Release v0.4.0, for 0023

**School alert destinations, intents and receipts.**

```go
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

Resolve the verified adult and destination inside notify. A push destination revision represents the currently eligible device set. Use the registered source guard for live audience/participant, consent, channel stop and quiet-hours checks before provider handoff. Record transport acceptance separately from verified delivery. One recipient receipt aggregates per-device results in push, with delivery requiring verified device evidence. Reuse email authentication and suppression. WhatsApp and SMS require approved senders, verified destinations, generic templates and independently verified receipts. Apply existing prepaid settlement contracts for paid channels. The staff moderation template excludes the author and reporter and links to the fixed moderation list.

#### Release v0.4.0, for 0024

**Admission notices.** Register `admission_contact_code` and `admission_status` with
a purpose-bound verified or verifying contact-handle recipient, scoped to the portal and stored case. For
proof allow only `unitName` and ephemeral secret `code`; for status allow only `unitName` and the fixed
portal entry link. No contact data in event payloads. Recipient resolution fails closed on changes,
withdrawal or wrong portal. Use the existing message and enqueue lifecycle, with the restricted contact-handle reference as a new
recipient field. Encrypt one-time message secrets and erase them after dispatch.

#### Release v0.4.0, for 0025

**Mobile push transport and shared receipts.** Reuse `SchoolAlerts` for announcement push and `ReconcileGuardianAttendanceNotice` for attendance. Project the current eligible devices through `DestinationRevision`. `EnqueueSchoolAlert` creates the recipient intent and `SchoolAlertReceipts` aggregates per-device results. Separate provider acceptance from confirmed display. Use one push transport with its own retention, distinct from email. Carry one generic data prompt, opaque device registration tag and deadline across the adapter boundary.

```go
SendMobilePrompt(ctx context.Context, target MobilePushTarget, deadline time.Time) (MobilePushResult, error)
```

`MobilePushTarget` carries `Platform`, `Token` and `DeliveryTag` strings. Decrypt the token only at handoff. `MobilePushResult` distinguishes acceptance, `invalid_token`, retryable failure and uncertain outcome. Exclude the token and tag from diagnostics. Mobile account, role, device, consent and source eligibility are rechecked through the 0025 contracts at handoff.

## Data

Schema `notify`. Every table below is a tenant table: `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`, `ENABLE`
and `FORCE ROW LEVEL SECURITY`, the tenancy policy, grants to `cendekia_app` as listed, and an isolation test.

| Table               | Columns (beyond `unit_id`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Constraints and indexes                                                                                                                                                                                           | Grants                          |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------- |
| `notification`      | `id uuid PK`, `recipient_staff_id uuid NOT NULL`, `template text NOT NULL`, `template_version int NOT NULL`, `title text NOT NULL ≤120`, `body text NOT NULL ≤500`, `link_path text ≤200`, `source_key text NOT NULL ≤120`, `read_at timestamptz`, `created_at timestamptz NOT NULL`, `version int NOT NULL DEFAULT 1`                                                                                                                                                                                                                                                                                 | `UNIQUE (unit_id, recipient_staff_id, source_key)`; index `(unit_id, recipient_staff_id, created_at DESC, id DESC)`; partial index unread `WHERE read_at IS NULL`                                                 | SELECT, INSERT, UPDATE, DELETE  |
| `email_delivery`    | `id uuid PK`, `recipient_staff_id uuid`, `address text`, `address_hash bytea NOT NULL`, `template text NOT NULL`, `template_version int NOT NULL`, `params jsonb NOT NULL`, `secret_params jsonb`, `source_key text NOT NULL`, `status text NOT NULL` (enum above), `attempts int NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 6)`, `next_attempt_at timestamptz`, `provider_message_id text ≤200`, `error_code text ≤64`, `coalesced_into uuid`, `retry_of uuid`, `queued_at timestamptz NOT NULL DEFAULT now()`, `sent_at timestamptz`, `final_at timestamptz`, `version int NOT NULL DEFAULT 1` | `UNIQUE (unit_id, address_hash, source_key, retry_of)` NULLS NOT DISTINCT; index `(unit_id, queued_at DESC, id DESC)`; index `(unit_id, address_hash, queued_at)` for rate limits; `UNIQUE (provider_message_id)` | SELECT, INSERT, UPDATE, DELETE  |
| `email_suppression` | `address_hash bytea`, `reason text NOT NULL CHECK (reason IN ('hard_bounce','complaint','soft_bounce'))`, `until timestamptz` (null = until address changes), `created_at timestamptz NOT NULL`                                                                                                                                                                                                                                                                                                                                                                                                        | `PRIMARY KEY (unit_id, address_hash)`                                                                                                                                                                             | SELECT, INSERT, UPDATE, DELETE  |
| `inbox`             | per `event.Once`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | `PRIMARY KEY (event_id, handler)`                                                                                                                                                                                 | SELECT, INSERT                  |
| `outbox`            | as in `finance`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | relay policy for `cendekia_relay`                                                                                                                                                                                 | SELECT, INSERT (+ relay UPDATE) |

`address_hash` is HMAC-SHA-256 of the lowercased, trimmed address with a per-environment key from Secret Manager.
`DELETE` exists only for the retention step (FR-042) and suppression expiry; these are not history records.

The `incident_notice` email fulfils the processor’s separate 24-hour foundation escalation (0002, 0009).
Its provider status is delivery evidence for that escalation only. The controller records the written statutory
notices and separate evidence under 0009. The template omits personal identifiers and exposure details about
individual people. If an optional child-related email is enabled in a later release, the sender rechecks
`privacy.HasConsent(ctx, student, guardian, purpose)` before dispatch. It suppresses delivery after withdrawal or
loss of authority.

Use the complete module-local storage layouts in [0001 Data](0001-student-savings.md#data) for the outbox and inbox. The relay role only updates publication time.

`email_delivery` also has `UNIQUE (unit_id, id)` and two self FKs
`FOREIGN KEY (unit_id, coalesced_into)` and `FOREIGN KEY (unit_id, retry_of)` to that key.
Both are optional. Coalescing and retry never refer to another unit.

## Behaviour

```mermaid
stateDiagram-v2
    [*] --> queued: Enqueue
    queued --> no_address: no address
    queued --> suppressed: address suppressed
    queued --> coalesced: merged into a newer delivery
    queued --> rate_limited: over 10 per hour or 30 per day
    rate_limited --> queued: window allows
    queued --> sent: provider accepted
    queued --> queued: temporary error (attempts < 6)
    queued --> failed: temporary error after the 5th retry, or permanent error
    sent --> delivered: provider event
    sent --> bounced: provider event
    sent --> complained: provider event
    failed --> [*]: operator retry creates a new delivery (retryOf)
```

- Sender: handler of `notify.email_queued` (through the 0002 relay). It locks the delivery row (`FOR UPDATE SKIP
  LOCKED`), applies FR-012 to FR-015 in that order, then sends. Coalescing waits until 15 minutes after the first
  delivery of a group was queued for `verification_pending` and `approval_requested`; `invitation`, `sign_in_reset` and
  `incident_notice` are never coalesced or rate limited.
- Retries are delayed `job.Queue` tasks at `next_attempt_at`; the nightly step re-queues any delivery left `queued` or
  `rate_limited` for more than 30 minutes.
- Nightly step `notify.nightly` (00:30 Asia/Jakarta, inside 0002's `reconcile` job, per unit): expire soft-bounce suppressions, erase secret
  parameters (FR-041), apply retention (FR-042).

## Threat model

| Asset                     | Actor                                                   | Abuse case                                       | Control                                                                                                              |
| ------------------------- | ------------------------------------------------------- | ------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------- |
| Children's personal data  | Anyone who sees an email (shared inbox, forwarded mail) | Reads student names or balances                  | BR-001: emails carry counts and links only; the app enforces sign-in and permissions                                 |
| One-time invitation links | Someone with database or log access                     | Reuses a link                                    | Secret parameters erased after delivery (FR-041); links expire in 7 days and work once (0003); never logged (BR-005) |
| Inbox items               | Staff member                                            | Reads a colleague's notices by ID                | Own-items relation in the permission and query (BR-003, FR-032)                                                      |
| Webhook                   | Outsider                                                | Forges bounces to suppress a treasurer's address | Signature check in the adapter (FR-017); delivery ID and unit must match a sent delivery                             |
| Recipients                | A bug or loop in a publisher                            | Floods a staff member with email                 | One email per event (FR-006, FR-012); 10 per hour and 30 per day per address (FR-013)                                |
| Breach notice             | Console staff member                                    | Sends a notice to the wrong foundation           | Recipients resolved from the foundation of the incident (0004 contacts), audited (0009)                              |
| Addresses                 | Log or metrics reader                                   | Collects staff emails                            | Addresses never in events, logs or metrics (BR-005); hashed after 30 days (FR-042)                                   |

## Acceptance Criteria

### AC-001: C1 happy path: an invitation email is sent once

Covers: FR-001, FR-002, FR-010, NFR-001
Given an operator invites a staff member, when the invitation commits, then one `invitation` delivery is `sent` within
2 minutes with the unit name and link, and when the invitation transaction rolls back instead, no delivery exists.

### AC-002: C8 notice: the treasurer learns of a pending handover

Covers: FR-003, NFR-002
Given two staff members holding `finance.handover.count` in unit A, when `finance.handover_submitted` for unit A is
handled, then each has one unread `verification_pending` item within 60 seconds and one queued email.

### AC-003: C3 permission: an approval request skips the requester

Covers: FR-004
Given a principal who requested a reversal and also holds `finance.correction.approve`, when `finance.deposit_correction_requested`
is handled, then every other holder gets an `approval_requested` item and the requester gets none.

### AC-004: C8 notice: a breach notice reaches the foundation

Covers: FR-005
Given an incident for foundation F, when console staff send the notice, then F's board members and contact address
each get one `incident_notice` email with the written text, and no other foundation's contact gets one.

### AC-005: C5 retries: a redelivered event notifies once

Covers: FR-006, FR-012
Given `finance.handover_submitted` delivered twice by the relay, when both are handled, then each recipient has one item
and at most one email.

### AC-006: C8 notice: no recipient raises an alert

Covers: FR-007
Given a unit where nobody holds `finance.handover.count`, when a handover is submitted, then the event is handled with
outcome `no_recipient` and `notify-no-recipient` fires with the unit ID and template, without any address.

### AC-026: C8 notice: finance updates reach eligible staff

Covers: FR-008
Given a paid withdrawal, a declined deduction and a stored weekly report, when their events arrive, then each eligible
requester receives one inbox item and each eligible principal receives one inbox item and one email for the weekly
report. Given a requester no longer has access, when the event arrives, then the requester receives no notice.

### AC-027: C8 notice: work updates reach the permitted recipient

Covers: FR-009
Given a stored export, a policy proposal and an account deactivation, when notify processes their events, then the
permitted exporter and eligible principal each see the matching inbox notice and the deactivated account’s queued
deliveries are cancelled.

### AC-007: C10 weak network: temporary provider errors are retried

Covers: FR-011
Given a provider that returns a temporary error 3 times and then accepts, when the delivery runs, then it is `sent` on
the 4th attempt; and given 6 temporary errors, then it is `failed` with the provider's error code after the 5th retry.

### AC-008: C5 concurrency: coalescing and rate limits

Covers: FR-012, FR-013
Given 12 handovers submitted in 10 minutes for one treasurer, when the deliveries run, then the treasurer receives one
email stating 12, 11 deliveries are `coalesced`, and an address that received 10 emails in the last hour gets the next
one as `rate_limited`.

### AC-009: C6 limits: suppressed and missing addresses do not call the provider

Covers: FR-014, FR-015
Given an address suppressed for a hard bounce and a staff member without an address, when deliveries are queued for
both, then they are `suppressed` and `no_address`, the provider fake records 0 calls, and inbox items still exist.

### AC-010: C1 happy path: provider events update status

Covers: FR-016
Given a `sent` delivery, when a signed `delivered` event arrives, then its status is `delivered` with `finalAt`.

### AC-011: C3 permission: a forged webhook changes nothing

Covers: FR-017
Given a webhook with a wrong signature, when it is posted, then the answer is `401 invalid-signature`; and given a valid
signature naming a delivery ID that belongs to another unit, then the answer is `204` and no row changes.

### AC-012: C2 validation: a hard bounce flags the staff record

Covers: FR-018, BR-006
Given a hard bounce for staff member S, when it is processed, then the address is suppressed in that unit,
`notify.email_bounced` is published with S's ID and no address, and after the operator corrects S's address the next
email is sent.

### AC-013: C6 limits: repeated soft bounces suppress for 72 hours

Covers: FR-019
Given 3 soft bounces for an address within 72 hours, when the third arrives, then the address is suppressed until 72
hours later and the nightly step removes the suppression after that time.

### AC-014: C1 happy path: the operator retries a failed delivery

Covers: FR-020, UX-003
Given a `failed` invitation delivery, when the operator presses "Kirim ulang", then a new delivery with `retryOf` is
queued, the old one stays `failed`, and the retry is audited.

### AC-015: C2 validation: only failed deliveries can be retried

Covers: FR-021
Given deliveries in `delivered`, `suppressed` and `no_address`, when retry is called for each, then each returns `409
delivery-not-retryable`; and the same `Idempotency-Key` sent twice for a failed delivery creates one retry.

### AC-016: C3 permission: retry and delivery list need their permissions

Covers: FR-020
Given a homeroom teacher, when they call `listEmailDeliveries` or `retryEmailDelivery`, then both return `403
forbidden` and the menu shows no delivery list.

### AC-017: C1 happy path: the inbox lists own items with a badge

Covers: FR-030, FR-033, UX-001, UX-002
Given 3 unread and 2 read items for a staff member, when they open the app, then the bell reads "Notifikasi, 3 belum
dibaca", the list shows newest first, and an empty inbox shows "Belum ada notifikasi."

### AC-018: C5 retries: marking read is repeatable

Covers: FR-031
Given an unread item, when it is marked read twice, then both calls return it with the same `readAt`; and
`readAllNotifications` with `before` marks only own items created at or before that time and returns the count.

### AC-019: C4 tenancy: no one reads another person's or unit's items

Covers: FR-032, BR-003
Given an item of staff member A in unit 1, when staff member B (a principal in unit 1) reads it by ID, then `404
not-found`; and when A sends `X-Unit-ID` of unit 2 where A has no membership, then `403 no-membership`.

### AC-020: C2 validation: undeclared parameters fail the caller

Covers: FR-040, BR-004
Given an `Enqueue` call for `verification_pending` with a parameter `studentName`, when it runs, then it returns an
error, the caller's transaction rolls back and no item or delivery exists.

### AC-021: C7 audit: secrets and old data are erased

Covers: FR-041, FR-042, BR-005
Given a sent invitation, when it reaches `delivered`, then its secret parameters are null; given items older than 180
days and deliveries older than 90 or 30 days, when the nightly step runs, then they are deleted or their addresses are
hashed; and a search of logs and events from the test run finds no email address.

### AC-022: C11 reports: emails contain no student data

Covers: BR-001, BR-002
Given every template rendered with the Pilot test fixtures, when the output is scanned, then it contains no student or
guardian name, NISN, class name or rupiah amount, and every inbox item text uses only parameters its template declares.

### AC-023: C12 usability: inbox on a phone with a screen reader

Covers: UX-001, UX-002
Given a 360 px screen with a screen reader, when the inbox opens and the connection drops, then the bell label is read,
each item is reachable by keyboard, and the last list stays visible with "Menampilkan data terakhir".

### AC-024: C1 happy path: sent mail passes domain authentication

Covers: NFR-004, NFR-005
Given staging sending through the chosen provider, when a test email is received, then SPF, DKIM and DMARC report
pass, and the provider's monthly cost at 3,000 emails is recorded in OQ-1's answer.

### AC-025: C11 reports: inbox reads stay within budget

Covers: NFR-003
Given 1,000 items for one recipient, when the list and count are requested 100 times, then the 95th percentile is at
most 500 ms in the integration suite.

## Stories

| Story    | Title                                                                                                                  | Delivers                                               | Depends on             | Release | Size |
| -------- | ---------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------ | ---------------------- | ------- | ---- |
| ST-17.0  | Contract: notify operations as 501 stubs, `contract.go`, events, `pnpm gen`                                            | Contract                                               | —                      | v0.1.0  | S    |
| ST-17.1  | Backend: `Enqueue`, the `invitation`, `sign_in_reset` and `incident_notice` templates, sender with retries (fake port) | AC-001, AC-004, AC-007, AC-009, AC-020, AC-022         | ST-17.0, 0002 ST-01.8  | v0.1.0  | L    |
| ST-17.2  | Backend: event handlers, recipient lookup, coalescing and rate limits (0013 events handled once 0013 ships in v0.2.x)  | AC-002, AC-003, AC-005, AC-006, AC-008, AC-026, AC-027 | ST-17.1, 0012 ST-14.0  | v0.2.0  | M    |
| ST-17.3  | Backend: provider webhook, suppression, `notify.email_bounced`                                                         | AC-010, AC-011, AC-012, AC-013                         | ST-17.1                | v0.1.0  | M    |
| ST-17.4  | Backend: inbox operations                                                                                              | AC-018, AC-019, AC-025                                 | ST-17.0                | v0.2.0  | M    |
| ST-17.5  | Web: bell, inbox list and states                                                                                       | AC-017, AC-023                                         | ST-17.0                | v0.2.0  | M    |
| ST-17.6  | Web: operator delivery list with retry                                                                                 | AC-014, UX-003                                         | ST-17.0                | v0.1.0  | S    |
| ST-17.7  | Backend: email provider adapter (after OQ-1)                                                                           | AC-024                                                 | ST-17.1, OQ-1          | v0.1.0  | M    |
| ST-17.8  | Ops: sending domain records and provider secrets per environment                                                       | AC-024                                                 | OQ-2                   | v0.1.0  | S    |
| ST-17.9  | Backend: nightly step for expiry, secret erasure and retention                                                         | AC-021                                                 | ST-17.1, 0002 ST-10.13 | v0.1.0  | S    |
| ST-17.10 | Backend: operator delivery list and retry                                                                              | AC-014, AC-015, AC-016                                 | ST-17.1                | v0.1.0  | M    |

## Rollout

Inbox items are on from the first deploy. Email is behind `notify.email`: on in development with the provider's test
mode, on in staging with synthetic staff addresses, on in production after AC-024 passes. Until the adapter exists,
invitations can be delivered only in development (the fake logs a delivery ID, never the link). Rollback: turning off
`notify.email` holds deliveries as `queued`; turning it on again sends them, coalesced.

## Open Questions

- [NON-BLOCKING] OQ-1: Which email provider (Singapore or Indonesian data handling, signed webhooks, per-message
  metadata, price at 3,000 a month)? Default assumed: decided in an ADR before ST-17.7; a data processing agreement is
  signed before production.
- [NON-BLOCKING] OQ-2: Sending domain and from-address. Default assumed: a subdomain of the product domain used in the
  problem types, with a no-reply sender.
- [NON-BLOCKING] OQ-3: Should guardians with an email address get deposit receipts by email during the Pilot? Default
  assumed: no; 0001 decides the receipt channel, and this spec adds a template if it chooses email.
- [NON-BLOCKING] OQ-4: Does the teller desk need a `finance.deduction_requested` notice, given guardians approve in
  person? Default assumed: yes, in-app only, so the teller sees what is waiting.

- [NON-BLOCKING] Direct child-facing and guardian channels will assess applicable age assurance, parental safeguards and purpose-specific consent in v0.4.0 before enabling those routes.

- [NON-BLOCKING] Release v0.3.0, for 0017. The applicant notices contracts are built with spec 0017.
- [NON-BLOCKING] Release v0.3.0, for 0018. The contractual notices contracts are built with spec 0018.
- [NON-BLOCKING] Release v0.3.0, for 0019. The fee review notice contracts are built with spec 0019.
- [NON-BLOCKING] Release v0.3.0, for 0020. The gateway review notice contracts are built with spec 0020.
- [NON-BLOCKING] Release v0.4.0, for 0022. The guardian attendance notice reconciliation contracts are built with spec 0022.
- [NON-BLOCKING] Release v0.4.0, for 0023. The school alert destinations, intents and receipts contracts are built with spec 0023.
- [NON-BLOCKING] Release v0.4.0, for 0024. The admission notices contracts are built with spec 0024.
- [NON-BLOCKING] Release v0.4.0, for 0025. The mobile push transport and shared receipts contracts are built with spec 0025.

## Changes

- 2026-12-05: First draft from EP-17 and 0002/R4 (delivery part).

- 5 December 2026: aligned with specs 0001, 0003, 0004, 0005, 0007–0010 and 0012–0014 (published finance and work events, recipients and module contracts).

- 5 December 2026: closed real-world gaps from external-systems (processor escalation distinguished from statutory notices and child consent at dispatch).

- 5 December 2026: declared full data layouts (module-local outbox and subscriber inbox layouts).

- 6 December 2026: declared contracts requested by later specs (0017, 0018, 0019, 0020, 0022, 0023, 0024, 0025).

- 2026-12-07: ADR 0020 Email in v0.1.0: transactional email (invitation, sign-in reset, incident notice), bounce handling, the delivery list and retry ship in v0.1.0 (ST-17.0, ST-17.1, ST-17.3, ST-17.6–ST-17.10); the inbox, the finance and work notices, coalescing and rate limits stay in v0.2.0 (ST-17.2, ST-17.4, ST-17.5). ST-17.4 split into ST-17.4 and ST-17.10.
- 2026-12-07: ADR 0020 Depends on: Depends on lists only build-first specs; the finance publishers moved to Integrates with. ADR 0020 Event payloads: event payloads in snake_case.
- 2026-12-07: Summary for approval and the stories' Release column added.
- 2026-12-07: later-release templates `payout_approval_requested`, `payout_batch_approved` and `payout_unclaimed` declared for 0029 (v0.5.0). 0030's tickets notify through the ticket thread and console queue and need no template.
- 2026-12-07: `finance.withdrawal_requested` with `needs_authorization` routes to holders of `finance.withdrawal.authorize`, and `finance.withdrawal_authorized` routes to the desk staff, matching 0013's Events.

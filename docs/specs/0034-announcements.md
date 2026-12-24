# 0034. Announcements

Status: Adopted for build under Fariz's delegation, 2026-12-24; awaiting his review
Owner: Fariz
Lane: 2
Release: v0.4.0
Epics: EP-29
Modules: communication, access, roster, people, audit
Depends on: 0005 (permissions), 0006 (flags), 0007 (classes and staff), 0009 (audit)
Updated: 2026-12-24

## Objective

The school writes a notice once. The staff reads it in Cendekia, and the class teacher passes the same text on to the
families through the group the class already uses. Nobody outside the audience reads it.

## Evidence and assumptions

- EP-29 asks for announcements, messages, WhatsApp credits, forms and surveys. [Roadmap](../ROADMAP.md#v040-daily-operations--next)
- [0023](0023-communication.md) covers all of it, but its guardian half waits for guardian accounts (EP-31), an approved
  WhatsApp sender and a privacy decision. None of that is needed for staff notices.
- Assumption: until guardians sign in, a class's WhatsApp group carries the text. Copying is done by a person, so the
  school sends nothing through Cendekia and pays nothing.

## Non-Goals

- Sending to guardians, delivery receipts, threads, surveys, templates and moderation. They stay in 0023.
- Attachments, scheduled publishing and read receipts.
- Notices the law prescribes, such as a data breach notice (0009).

## Requirements

- FR-001: When an operator, a principal or a homeroom teacher writes an announcement, communication shall keep its title,
  plain text and one audience as a draft: the staff, the whole school or one class. A homeroom teacher writes only to a
  class they lead today.
- FR-002: While an announcement is a draft, communication shall show it only to people who may write to its audience.
- FR-003: When such a person publishes a draft, communication shall show it to its readers at once and keep its text.
- FR-004: When such a person withdraws a published announcement with a reason, communication shall hide it from its
  readers and keep it for the writers. Withdrawing a draft throws it out and needs no reason.
- FR-005: When a member of the staff or the board opens the announcements, communication shall list, newest first, what is
  published for the staff or the school. An announcement for one class is shown to the operator, the principal, that
  class's homeroom teacher and its author.
- FR-006: When any of these actions succeeds, communication shall record it in the audit log with the audience and state,
  without the text.

## Business Rules

- BR-001: A published text never changes. A correction is a new announcement.
- BR-002: The class name is kept as it was when the announcement was written.
- BR-003: The text is shown as text. Control and text-direction characters are removed.

## Quality Requirements

- NFR-001: A page holds at most 50 announcements.

### User Experience

- UX-001: The page `Pengumuman` lists title, audience, author and date. Opening one shows the whole text.
- UX-002: `Salin teks` copies the title, text and school name for a WhatsApp group; on a phone `Bagikan` opens the share
  sheet. The page says that Cendekia sends nothing to guardians yet.
- UX-003: Publishing asks for confirmation and names who will read it.
- UX-004: The home page shows the three newest announcements the person may read, and nothing when there are none.

## Contract

| Operation              | Method and path                               | Permission                            | Precondition | Success              | Errors (codes)                                                   | Covers         |
| ---------------------- | --------------------------------------------- | ------------------------------------- | ------------ | -------------------- | ---------------------------------------------------------------- | -------------- |
| `listAnnouncements`    | GET /announcements                            | `communication.announcement.read`     | —            | 200 AnnouncementPage | `invalid-cursor`                                                 | FR-002, FR-005 |
| `getAnnouncement`      | GET /announcements/{announcementId}           | `communication.announcement.read`     | —            | 200 Announcement     | `not-found`                                                      | FR-002, FR-005 |
| `createAnnouncement`   | POST /announcements                           | `communication.announcement.create`   | key          | 201 Announcement     | `audience-forbidden`, `staff-required`, `idempotency-key-reused` | FR-001         |
| `updateAnnouncement`   | PATCH /announcements/{announcementId}         | `communication.announcement.update`   | version      | 200 Announcement     | `audience-forbidden`, `announcement-state`                       | FR-001         |
| `publishAnnouncement`  | POST /announcements/{announcementId}/publish  | `communication.announcement.publish`  | version      | 200 Announcement     | `audience-forbidden`, `announcement-state`                       | FR-003         |
| `withdrawAnnouncement` | POST /announcements/{announcementId}/withdraw | `communication.announcement.withdraw` | version      | 200 Announcement     | `audience-forbidden`, `announcement-state`, `validation-failed`  | FR-004         |

Every operation needs the flag `communication.announcements`, which is off for every real unit until this spec is
approved, and answers `announcements-off` without it. The module publishes no events.

## Data

`communication.announcement`: title, body, audience, class ID and name, status (`draft`, `published`, `withdrawn`), author,
who published and withdrew it and when, reason, submission key, version. Row-level security is forced, the application
role cannot delete, and a trigger refuses a change to a published text.

## Threat model

| Abuse or failure                                 | Control                                                               |
| ------------------------------------------------ | --------------------------------------------------------------------- |
| A teacher writes to another class or the school  | The audience is checked against the class relation on every write     |
| A former homeroom teacher keeps publishing       | The relation is read for today                                        |
| Somebody rewrites what families were told        | BR-001, enforced in the database                                      |
| A child's private matter is posted for everybody | The form warns not to name a child; withdrawing hides it from readers |
| Another unit reads a notice                      | Forced row-level security                                             |

## Acceptance Criteria

- AC-001 (FR-001, FR-002): an operator's draft for the school is read by the principal and not by a treasurer or teacher.
- AC-002 (FR-003, BR-001): after publishing, every member of the staff reads it and its text cannot change.
- AC-003 (FR-004): withdrawing without a reason is refused; with one, readers get 404 and writers still read it.
- AC-004 (FR-001, FR-005): a homeroom teacher is refused every audience but their own class, and a colleague of another
  class cannot read what they publish there.
- AC-005: another unit sees nothing, and the database refuses a changed published text.
- AC-006 (UX-001 to UX-003): a homeroom teacher writes, publishes and copies a class notice at 360 px and 1280 px.

## Open Questions

- For Fariz: may a homeroom teacher publish to their class without the principal's agreement? Built as yes, as in 0023.

## Changes

- 24 December 2026: taken out of 0023 so that staff notices need not wait for guardian accounts and WhatsApp approval.
- 24 December 2026: UX-004, the newest announcements on the home page.

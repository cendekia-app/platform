# 0037. Family messages and announcement read status

Status: Adopted for build under Fariz's delegation, 2026-12-24; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.4.0
Epics: EP-29, EP-31
Modules: communication, access, auth, roster, people, setting, audit, apps/frontend/web
Depends on: 0005 (permissions), 0009 (audit), 0010 (policies), 0034 (announcements), 0036 (guardian accounts)
Updated: 2026-12-24

## Objective

A guardian and the homeroom teacher of their child write to each other in Cendekia, without giving out a phone number.
The teacher gets messages during the hours the school set. The school sees how many guardians opened an announcement.

## Evidence and assumptions

- [0023](0023-communication.md) describes messages, moderation, surveys, templates and outside channels together. This
  slice builds messages and read status. The rest stays in 0023.
- 0023 FR-005 refuses a guardian's message outside service hours and keeps the text on the screen. Service hours are
  07:00 to 16:00, when many parents work. A refused text is lost when the app closes, and the parent turns to the
  teacher's private number. This slice accepts the message at any hour and holds it until the next opening, so the
  teacher is still left alone outside service hours (FR-003).
- 0023 FR-004 starts a new conversation every semester. The class, the teacher, the child and the guardian stay the same
  within a school year, so nobody new could read the old messages. This slice keeps one conversation per class.
- 0023 BR-003 counts service hours in Western Indonesia Time. A school in Makassar or Jayapura means its own clock, so
  this slice uses the time zone of the unit.

## Non-Goals

- Email, WhatsApp, SMS and push. A new message is visible in Cendekia only.
- Reporting a message to the principal, and hiding one (0023 FR-006). A school must not get the flag before that
  exists or the school has agreed in writing who handles a complaint.
- Attachments, group conversations, surveys, templates, and messages to anyone but the homeroom teacher.
- Showing the other person whether their message was read.

## Requirements

### Messages

- FR-001: When a guardian opens a child, communication shall show the conversation between that guardian and the teacher
  who leads the child's class today. A child without a class or a class without a homeroom teacher has no conversation,
  and the portal says so.
- FR-002: When a homeroom teacher opens a child of their class, communication shall offer the guardians who can use the
  portal for that child now (0036 FR-005). A guardian without access is not offered.
  A guardian whose account was deactivated stays on the list until the office ends the link.
- FR-003: When a guardian sends a message, communication shall store it at once and show it to the teacher at the next
  moment inside service hours. The guardian sees when that is. If the school has no service hours in the coming year,
  the message is refused and the text stays on the screen.
- FR-004: When a homeroom teacher sends a message, communication shall show it to the guardian at once.
- FR-005: On every request communication shall check again that the teacher leads the class today, that the child is in
  it, and that the guardian may see the child. When one of these ends, both sides lose the conversation. A new class or
  teacher starts an empty one.
- FR-006: Only the guardian and the teacher of a conversation shall read it. The principal, the operator, the board, the
  other guardian of the child and Cendekia support do not.
- FR-007: When the same message arrives twice with one key, communication shall keep one.
- FR-008: Communication shall mark for each side which messages are new to them, and never tell the other side. What
  arrives while somebody reads stays new.

### Announcements

- FR-009: When a guardian opens an announcement, communication shall record it once for that guardian, however many
  children they have in the unit, and stop marking it as new.
- FR-010: When somebody who may change a published announcement opens it, communication shall show how many guardians
  opened it. It names nobody.

### Audit

- FR-011: When a message is sent or a teacher reads a conversation, communication shall record it in the audit log
  without the text.

## Business Rules

- BR-001: A message never changes and is never deleted by its writer. Retention follows 0023.
- BR-002: A message is 1 to 2,000 characters of plain text. Control and text-direction characters are removed. Links are
  not clickable.
- BR-003: Service hours come from the policies below, in the time zone of the unit. A closed date wins over a weekday.
- BR-004: That somebody opened an announcement proves neither consent nor agreement.

| Policy                               | Type        | Default |
| ------------------------------------ | ----------- | ------- |
| `communication.service_days`         | weekdays    | Mon–Fri |
| `communication.service_open`         | time of day | 07:00   |
| `communication.service_close`        | time of day | 16:00   |
| `communication.service_closed_dates` | dates       | none    |

## Quality Requirements

- NFR-001: A page holds at most 50 messages.

### User Experience

- UX-001: The portal shows `Pesan` with the teacher's name and `Baru` when there is a message the guardian has not
  opened. The service hours stand next to the text field before anything is typed.
- UX-002: A held message reads `Sampai ke guru Senin, 11 Jan 07.00`.
- UX-003: The teacher's page `Percakapan` lists conversations, the newest first, with the child, the guardian and the
  class, and `Tugas` counts the ones with a new message.
- UX-004: When sending fails, the text stays in the field and the same key is used again.

## Contract

| Operation                  | Method and path                                    | Permission                        | Scope |
| -------------------------- | -------------------------------------------------- | --------------------------------- | ----- |
| `listGuardianThreads`      | GET /communication/guardian-threads                | `communication.thread.read`       | unit  |
| `listGuardianContacts`     | GET /communication/guardian-contacts               | `communication.thread.create`     | unit  |
| `listGuardianMessages`     | GET /communication/guardian-messages               | `communication.message.read`      | unit  |
| `sendGuardianMessage`      | POST /communication/guardian-messages              | `communication.message.create`    | unit  |
| `markGuardianMessagesSeen` | POST /communication/guardian-messages/seen         | `communication.message.read`      | unit  |
| `listTeacherMessages`      | GET /communication/family/messages                 | `communication.message.read`      | child |
| `sendTeacherMessage`       | POST /communication/family/messages                | `communication.message.create`    | child |
| `markTeacherMessagesSeen`  | POST /communication/family/messages/seen           | `communication.message.read`      | child |
| `openChildAnnouncement`    | POST /communication/family/announcements/{id}/open | `communication.announcement.read` | child |

A teacher names a conversation by child and guardian, so writing the first message needs no separate step. Messages are
behind the flag `communication.family_messages`, announcements behind `communication.announcements`; both are off.

## Acceptance criteria

- AC-001 (FR-001, FR-003, FR-004): a guardian writes in the evening; the teacher sees nothing until the school opens,
  then answers, and the guardian sees the answer.
- AC-002 (FR-005): after the child changes class, the teacher changes, or consent ends, the old teacher and the guardian
  get no message of the old conversation.
- AC-003 (FR-006): the principal, the operator, another teacher, the child's other guardian and another family get none
  of the messages; as `cendekia_family` the database returns none either.
- AC-004 (FR-002): a guardian without portal access is not offered and cannot be written to.
- AC-005 (FR-007, FR-008): a repeated send keeps one message; `Baru` disappears after opening and the other side's answer
  carries no trace of it.
- AC-006 (FR-009, FR-010): two guardians open an announcement, one of them twice; the writer sees 2, a colleague sees no
  number.
- AC-007 (BR-003): the next opening is right across weekends, closed dates and the unit's time zone.
- AC-008: a guardian and a teacher finish the exchange on the live stack at 360 and 1280 px.

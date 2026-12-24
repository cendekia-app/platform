# 0037. Family messages, announcement read status and leave notices

Status: Adopted for build under Fariz's delegation, 2026-12-24; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.4.0
Epics: EP-28, EP-29, EP-31
Modules: communication, attendance, access, auth, roster, people, setting, audit, apps/frontend/web
Depends on: 0005 (permissions), 0009 (audit), 0010 (policies), 0022 (attendance), 0034 (announcements), 0036 (guardian accounts)
Updated: 2026-12-24

## Objective

A guardian and the homeroom teacher of their child write to each other in Cendekia, without giving out a phone number.
The teacher gets messages during the hours the school set. The school sees how many guardians opened an announcement.

A guardian tells the school that the child is sick or away, and the teacher finds it in the register of that day. A day
recorded as _Alpa_ (unexcused) shows up in the portal, so the guardian can explain it while it can still be corrected.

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
- Schools set their own rules for a letter. Published rules ask for a doctor's letter after two days, after three days, or
  accept one day from a parent. They agree that a day without word counts as _Alpa_
  ([one example](https://sdn-kranggan2.mojokertokota.go.id/assets/upload/files/Tatatertib.pdf)). Cendekia therefore
  carries the word of the guardian and leaves the judgement to the teacher. It approves and refuses nothing.
- 0022 UX-001 opens every pupil as `Belum diisi`. A teacher who then uses `Tandai sisanya hadir` would mark a sick child
  present, so a pupil with a notice opens with the mark the guardian named (FR-014).

## Non-Goals

- Email, WhatsApp, SMS and push. A new message is visible in Cendekia only.
- Reporting a message to the principal, and hiding one (0023 FR-006). A school must not get the flag before that
  exists or the school has agreed in writing who handles a complaint.
- Attachments, group conversations, surveys, templates, and messages to anyone but the homeroom teacher.
- Showing the other person whether their message was read.
- A photo of a doctor's letter with a leave notice. The school asks for it as it does today.
- Leave for staff, and notices outside Cendekia about an absence (0022 FR-005 stays for that).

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

### Leave notices

- FR-012: When a guardian sends a notice for their child, attendance shall store the kind (_Sakit_ or _Izin_), the first
  and last day and the reason at once. The same key twice keeps one notice.
- FR-013: When a guardian cancels a notice of their own before its last day has passed, attendance shall stop using it. A
  register that was already sent stays as it is.
- FR-014: When a teacher opens a register that was not sent yet, attendance shall name the notice for each pupil it
  covers, and the form starts with that mark. The teacher can change it. Nothing is recorded until they send it.
- FR-015: When a homeroom teacher or the principal opens the notices, attendance shall list those of the classes they may
  open, with the days that are recorded as _Alpa_ and can still be corrected.
- FR-016: When the newest register records a child as _Alpa_ within the last 14 days and the guardian has no notice for
  that day, attendance shall point the guardian to that day. It stops when the mark is corrected or a notice is sent.
- FR-017: Only the guardian who wrote a notice, the homeroom teacher of the child's class and the principal shall read its
  reason. The other guardian of the child does not.

### Audit

- FR-011: When a message is sent, a teacher reads a conversation, a notice is sent or cancelled, or staff read notices,
  the module shall record it in the audit log without the text.

## Business Rules

- BR-001: A message never changes and is never deleted by its writer. Retention follows 0023.
- BR-002: A message is 1 to 2,000 characters of plain text. Control and text-direction characters are removed. Links are
  not clickable.
- BR-003: Service hours come from the policies below, in the time zone of the unit. A closed date wins over a weekday.
- BR-004: That somebody opened an announcement proves neither consent nor agreement.
- BR-005: A notice starts at most 14 days ago and at most 90 days ahead, and covers at most 31 days.
- BR-006: When several notices cover one day, the newest one that is not cancelled counts.
- BR-007: A reason is 1 to 500 characters of plain text. It may hold health data, so the register shows the kind only.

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
- UX-005: The portal puts a day recorded as `Alpa` at the top of the child's page and marks the child in the list. The
  button there opens the form with that day filled in.
- UX-006: The page `Izin` lists the notices, the ones to check first, with a link to the register of that day, and `Tugas` counts those.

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
| `listChildLeaveNotices`    | GET /attendance/family/leave-notices               | `attendance.leave_notice.read`    | child |
| `createChildLeaveNotice`   | POST /attendance/family/leave-notices              | `attendance.leave_notice.create`  | child |
| `cancelChildLeaveNotice`   | POST /attendance/family/leave-notices/{id}/cancel  | `attendance.leave_notice.cancel`  | child |
| `listLeaveNotices`         | GET /attendance/leave-notices                      | `attendance.leave_notice.read`    | unit  |

`getAttendanceRegisterPreview` names the notice of a pupil and `getChildAttendance` the unexplained days.

A teacher names a conversation by child and guardian, so writing the first message needs no separate step. Messages are
behind the flag `communication.family_messages`, announcements behind `communication.announcements`, leave
notices behind `attendance.leave_notices`, which also needs `attendance.daily_register`; all are off.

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
- AC-009 (FR-012, FR-014): a guardian sends a notice for today; the teacher's register opens with that mark, is sent, and
  the guardian sees the mark.
- AC-010 (FR-015, FR-016): a child recorded as _Alpa_ is shown to the guardian; after their notice the teacher finds the
  day to check, corrects it, and both signals disappear.
- AC-011 (FR-017): the other guardian, another family, another class's teacher, the operator and another unit get no
  notice; as `cendekia_family` the database returns none either.
- AC-012 (FR-012, FR-013, BR-005, BR-006): a repeated send keeps one notice; a cancelled notice, days out of range and
  a notice of somebody else are refused; the newest notice counts.
- AC-013: a guardian and a teacher finish the exchange about an absence on the live stack at 360 and 1280 px.

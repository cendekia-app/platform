# 0030. Scale to 1,000 students and Help centre

Status: Adopted for build under Fariz's delegation, 2026-12-26; awaiting his review
Owner: Fariz
Lane: 2 (questions of a school), 1 (guides, status page)
Release: v0.5.0
Epics: EP-37, EP-23
Modules: billing (support tickets), access, notify, apps/frontend/web, apps/frontend/admin, apps/frontend/site (status page)
Depends on: 0002 (support tickets and their hours), 0005 (permissions and support grants), 0006 (flags), 0009 (audit and privacy), 0015 (notices)
Updated: 2026-12-29

## Objective

Somebody at school who is stuck gets to the guide for the page they are on in one press. When that is not enough, they ask Cendekia without leaving the app and read the answer there. When the service has a problem, they can see that it
is known, even while the app itself is down. All of it keeps working in a school with 1,000 pupils.

## Evidence and assumptions

- Help works best when it is about the action a person is doing right now, uses the words of the screen, and stays out of the way
  of those who do not need it ([Apple, Offering help](https://developer.apple.com/design/human-interface-guidelines/offering-help)).
  So help opens for the page a person comes from, and there are no tip cards on pages.
- The government's own guide for Dapodik is one PDF for all roles
  ([2024](https://cdn-dapodik.kemdikbud.go.id/panduan/Panduan_Lengkap_Aplikasi_Dapodik_versi_2024.pdf)). An operator has to search it
  for their own task; a guide per task and role is what is missing.
- Plan the words for a disturbance before it happens and keep them in one public place
  ([Atlassian, incident communication](https://www.atlassian.com/incident-management/incident-communication)).
- The console already keeps support tickets: channel, category, waiting time in working hours, state (0002, FR-044 and FR-045). Today
  Cendekia types in what a school sends by WhatsApp.
- Not found: how other Indonesian school products answer their schools. The hours are those of 0002: working days,
  08.00 to 16.00 WIB.

What changed from the first draft (2026-12-05): it planned a second ticket system in `notify` beside the one of `billing`, twelve
operations, an API for guides with cursors and roles, and encryption with replay tables. One team reads one queue, so questions
from the app join the tickets of 0002.

Changed on 2026-12-29: guides are not written into the app. They live only at [docs.cendekia.app](https://docs.cendekia.app), which is
already public and has a guide for the savings pages, the master data and every role but the subject teacher. One source means
a guide is corrected once and a colleague can be sent its address. The app links to the guide that fits, so it has no guide texts, no
list of guides and no search.

## Non-Goals

- Live chat, files with a question, a phone line, guide texts, a list or a search of guides in the app, guides for guardians and pupils
  (they ask their school).
- Cendekia reading a school's data because of a question: that stays a support grant (0005), given by the school.
- A second person of the school reading somebody else's questions.

## Requirements

### Guides

- FR-001: **Pusat Bantuan** opens from the menu of the signed-in person, on every page of a school. First of all it has one link: the guide of
  the page they came from.
- FR-002: A page without its own guide links to the guide of the person's role, and a role without one to the start of the docs site. A link
  never promises a guide that does not exist.
- FR-003: The link opens a new tab and says so, because the person may be in the middle of something. Its address and its referrer say nothing
  about the person, the school, the unit or a record.
- FR-004: The app keeps one list of the docs pages it links to and one map from its pages to them. The address of the docs site is
  one constant.

### Questions

- FR-010: Staff of a school send a question with a subject and a text of 10 to 2,000 characters. The page they came from goes with it.
  It becomes a support ticket of 0002 with the channel `app`, in the unit they work in.
- FR-011: A person sees their own questions of that unit, each with its messages, its state and the hours in which Cendekia
  answers. The app promises no time until Fariz sets one (0002 OQ-4).
- FR-012: They can add a message, and the question waits for Cendekia again. On a solved question the waiting time also starts over.
- FR-013: Cendekia reads the messages in the ticket and answers there. The first answer is the first response of FR-045 in 0002.
  Solving it needs a last message, which the school reads too, and is refused when the person wrote something in between.
- FR-014: An answer sends the person a notice in the app that opens the question.
- FR-015: A text that holds an email, a phone number or a number of 10 or 16 digits is refused, on both sides.

### Status page

- FR-020: One public page tells which part has a problem, since when, what a school can do meanwhile and when the next news comes. It is
  a static file on another host than the app, built from one file that the person on duty edits.
- FR-021: Where the address of that page is set, Pusat Bantuan and the screen for a failed page link to it.

### Scale

- FR-030: The release check (EP-72) measures a school day of 1,000 pupils and names the machine it ran on. Its budgets are in
  Quality Requirements.

## Business Rules

- BR-001: At most 30 messages per person per hour in a unit, and at most 5 unsolved questions at a time.
- BR-002: Messages are never changed or deleted by the app. A message that holds personal data after all is taken out by the
  procedure of 0009.
- BR-003: With `billing.support_questions` off, nobody can send; questions that exist stay readable and Cendekia can still answer.
- BR-004: Asking gives Cendekia no access to the school's data, and the form says so.

## Quality Requirements

- NFR-001: At normal load, 95 of 100 requests answer within 500 ms for ordinary reads and 1 s for recording money; a unit report within 1.5 s;
  a foundation of 20 units within 3 s.
- NFR-002: A list of 200 rows takes at most 8 database statements, whatever the number of rows.
- NFR-003: Pusat Bantuan loads when it opens and not before, and stays under 80 KiB compressed beyond the app's frame. The app itself
  requests nothing from the docs site.
- NFR-004: WCAG 2.2 AA, from 320 px.

## User Experience

- **Pusat Bantuan** has the link to the guide on top, then the person's own questions with the button "Tulis pertanyaan", and the way back to the
  page they came from.
- **Tulis pertanyaan** is a centred modal: subject, text, and the page it is about. Under the text: "Jangan tulis nama murid, NISN,
  nomor HP, atau PIN. Pertanyaan ini tidak memberi Cendekia akses ke data sekolah." Closing it keeps the text. When the answer of the server is
  lost, the text cannot change until the app has asked what happened to it, so no question is sent twice.
- **A question** is a conversation, oldest message first, with the field for the next message at the bottom.
  Above it stands who answers next and in which hours.
- The console shows a question from the app like any ticket, with the conversation and a reply field in place of the button
  "Catat balasan". Solving it asks for the last message and shows the newest message of the school beside it.

## Contract

| Operation             | Method and path                                   | Permission                        | Scope   |
| --------------------- | ------------------------------------------------- | --------------------------------- | ------- |
| `listMyQuestions`     | GET /questions                                    | `billing.support_question.read`   | unit    |
| `getMyQuestion`       | GET /questions/{questionId}                       | `billing.support_question.read`   | unit    |
| `askQuestion`         | POST /questions                                   | `billing.support_question.create` | unit    |
| `addToQuestion`       | POST /questions/{questionId}/messages             | `billing.support_question.create` | unit    |
| `listTicketMessages`  | GET /console/support-tickets/{ticketId}/messages  | `billing.support_ticket.read`     | console |
| `answerSupportTicket` | POST /console/support-tickets/{ticketId}/messages | `billing.support_ticket.update`   | console |

`listSupportTickets` and the other operations of 0002 give the channel `app` too. `createSupportTicket` does not accept it.

| Code                    | Status | Title (shown to users)                           | When                                            |
| ----------------------- | ------ | ------------------------------------------------ | ----------------------------------------------- |
| `support-questions-off` | 403    | Pertanyaan ke Cendekia belum dibuka              | The flag is off                                 |
| `personal-data-in-text` | 422    | Hapus dulu nomor HP, email, atau NISN dari pesan | FR-015                                          |
| `too-many-questions`    | 409    | Tunggu jawaban pertanyaan yang ada dulu          | Five unsolved questions                         |
| `rate-limited`          | 429    | Terlalu banyak pesan. Coba lagi nanti            | BR-001                                          |
| `not-from-the-app`      | 409    | Tiket ini tidak dikirim dari aplikasi            | An answer to a ticket from another channel      |
| `ticket-resolved`       | 409    | Tiket sudah selesai                              | An answer to a solved ticket                    |
| `answer-in-the-app`     | 409    | Jawab pertanyaan ini lewat percakapan            | `respondSupportTicket` on a ticket from the app |

## Data

`billing.support_ticket` gains the channel `app`, `asked_by` (the account), `page` and the reporter role `teacher`. A ticket has
`asked_by` and a unit exactly when its channel is `app`, and it cannot move to another unit. `page` holds the path of a page of the
app and never the number of a record. New: `billing.support_message` (ticket, unit, whether it is from the school, account, text, time), which only
accepts new rows. A person of a school reaches a ticket or message only in the unit they work in and only when `asked_by` is
their own account; row security checks both, and the grants name columns, so what Cendekia notes for itself stays out of reach. The console policies stay as they are.

Questions are records between Cendekia and a person, kept like the tickets of 0002 (OQ-8 there). They are not part of a school's copy
of its data (0050).

## Threats

| Threat                                               | Answer                                                                                 |
| ---------------------------------------------------- | -------------------------------------------------------------------------------------- |
| A colleague or another school reads a question       | Row security on unit and account; another person's question is a 404                   |
| A child's data ends up in a question                 | The form says not to; numbers and contacts are refused; no files                       |
| A question is used to reach into a school's data     | It gives no access; a grant is a separate act of the school                            |
| The queue is flooded                                 | Limits per person, five unsolved at a time                                             |
| Somebody pretends to be Cendekia in the conversation | The side that wrote is stored by the server from the sign-in, never sent by the client |

## Acceptance Criteria

- AC-001 (FR-001 to FR-003): from Setoran Kelas a homeroom teacher reaches the guide for class deposits; a page without a guide leads to the
  guide of the role.
- AC-002 (FR-004): every mapped page exists in the app and every docs path is on the one checked list. No test calls the docs site.
- AC-003 (FR-010, FR-011): a question becomes a ticket in the console with unit, role and page; its author reads it back.
- AC-004 (FR-012, FR-013): Cendekia answers, the ticket counts as answered with its waiting time; the author answers on a solved one and it is
  open again.
- AC-005 (FR-014): the author gets one notice for an answer, and nobody else does.
- AC-006 (threats): a colleague, the principal, another unit, a guardian and the foundation board cannot read it; the application role reads no
  row of another account.
- AC-007 (FR-015, BR-001, BR-003): a phone number is refused; the sixth open question is refused; with the flag off nothing can be sent.
- AC-008 (FR-020): the built page shows the state in words, holds no script and says when it was last updated.
- AC-009: a homeroom teacher at 360 px and a treasurer at 1280 px reach a guide, ask, and read the answer on the live stack.

## Rollout

Flags `billing.help_guides` (the links to the docs site) and `billing.support_questions`, both off. Each works without the other. The second needs people who answer during the hours of 0002. The
status page needs a host apart from the app, which is infrastructure: [runbook](../runbooks/status-page.md).

## Open Questions

- [BLOCKING for `billing.support_questions`] Who answers on working days, and who watches when they are away?
- [BLOCKING for the status page] Its host and address, and who may publish.
- [NON-BLOCKING] The first draft proposed 20 units with 20,000 pupils as the load to prove. This version proves one school of 1,000 pupils
  and the three-unit foundation; more follows the first real customers of that size.

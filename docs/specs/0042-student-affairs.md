# 0042. Student affairs: conduct, achievements, clubs, counselling notes and PIP aid

Status: Adopted for build under Fariz's delegation, 2026-12-30; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.7.0
Epics: EP-47
Modules: affairs, people, roster, access, audit
Depends on: 0005 (permissions), 0006 (flags), 0007 (staff, pupils and classes), 0009 (audit)
Updated: 2026-12-30

## Objective

A teacher reports a breach of the school rules in a minute, and the homeroom teacher or principal concludes it before it
counts. Achievements, clubs and club attendance are kept in the same place. A counsellor writes notes that nobody else in
the school can open.

## Evidence and assumptions

- A breach of the school rules is identified, handled and concluded, and the first aims are protecting a victim, teaching the
  pupil who broke the rule and restoring safety (article 23). A breach of the law goes to the local working group through the
  principal (article 24). Handling never interrupts schooling, and a claim that is not proven restores the pupil's good name
  (article 26). Regulation of the Minister of Primary and Secondary Education 6/2026, in force since 9 January 2026, read in the
  [official text](https://peraturan.go.id/files/Permendikdasmen-no-6-tahun-2026.pdf). It neither asks for points nor forbids
  them, so points are the school's choice.
- Counselling is confidential and serves personal, learning, social and career guidance: Regulation of the Minister of
  Education and Culture 111/2014, articles 3 and 4, read in an
  [unofficial copy](https://pasal.id/peraturan/permen/permendikbud-no-111-tahun-2014). The ministry said in September 2026 that
  it is being revised; no replacement was found on 24 December 2026.
- Madrasahs may follow rules of the Ministry of Religious Affairs. Not checked.
- The [roadmap](../ROADMAP.md) asks for a data protection impact assessment (DPIA) before counselling is used.
- Assumption: a counsellor signs in as a teacher and has the position `counselor` in their staff record. If wrong: `access`
  gets a role of its own, and the permissions here stay the same.

- [Permendikdasmen 11/2026](https://peraturan.bpk.go.id/Download/413843/Permendikdasmen-no-11-Tahun-2026-Program%20Indonesia%20Pintar%20Pendidikan%20Dasar%20dan%20Menengah.pdf)
  gives the minister responsibility for amounts (article 5), sets the criteria (9), separates verification and proposals
  from the centre's decisions and payments (13 through 18), and sets duties, prohibitions and sanctions (22 through 24).
  Schools verify proposals, ensure no education charge or deduction and leave control of accounts with recipients.
  Activation or withdrawal requires recipient consent. Current Kemenag procedure and SIPINTAR API not checked.
  See [external systems](../architecture/external-systems.md#sipintar-pip-and-kip) and issue #990.

## Non-Goals

- SIPINTAR integration, account operations, transfers, fee changes, automatic awards and copying KIP numbers.

- Rankings of pupils or classes by points, achievements or attendance.
- Messages to guardians, and what guardians or pupils see. That follows with the family portal.
- Student council elections, health room and alumni.
- Club results on the report card. The homeroom teacher types them there today (0033).
- Counselling notes in an export, a search, a report, or on a printed page.

## Requirements

### Conduct

- FR-001: When an operator or principal saves the school rules, affairs shall keep each rule with its points from 0 to 100, and
  the steps that follow from a number of points. A school that uses no points gives every rule 0.
- FR-002: When a member of the teaching staff reports a breach, affairs shall keep the pupil, their class and school year on that
  day, the day, what happened, and a copy of the rule and its points. The report counts for nothing yet.
- FR-003: When a homeroom teacher of that class or a principal concludes a report, affairs shall keep the outcome `confirmed` or
  `unfounded` and the guidance given. Only a principal may conclude `referred`, for a breach
  of the law that goes to the working group, or change a conclusion.
- FR-004: While a report has no conclusion, its author may correct it.
- FR-005: When someone who may see a pupil's record opens it, affairs shall show the points of confirmed breaches of the current
  school year, the step they reach, the reports and the achievements.

### Achievements

- FR-006: When staff record an achievement, affairs shall keep its title, organiser, level, field, day and one or more pupils.
  The author, an operator or a principal may change or remove it.

### Clubs

- FR-007: When an operator or principal saves a club, affairs shall keep its name, coach, weekday, hours and place.
- FR-008: When the coach, an operator or a principal saves the members, affairs shall keep the active pupils named.
- FR-009: When the coach records a meeting, affairs shall keep the day, what was done and whether each member was present, excused
  or absent. Saving the same day again replaces it, and saving nobody takes the meeting back.
- FR-010: When a club is opened, affairs shall count each member's attendance in the current semester.

### Counselling

- FR-011: When a counsellor saves a note, affairs shall keep the pupil, day, field of guidance, note, follow-up and its day.
- FR-012: affairs shall let only staff with an active position `counselor` in the unit read or write notes, whatever their role.
  The database shall refuse the table to every transaction that did not pass this check.
- FR-013: When notes are read, affairs shall record the read before it answers, by the ID of the note and never of the pupil.
- FR-014: Only the author of a note may change it.

### All

- FR-015: When any write succeeds, affairs shall audit it in the same transaction without names, texts or points.

### PIP aid

- FR-016: An operator shall record one proposal per pupil, source and period with its ground and date. The operator
  records the official decision, date and awarded rupiah verbatim. Activation and receipt each have an independent
  optional date. Leave unreported events blank. No action moves money or changes school accounts.
- FR-017: For Kemendikdasmen only, the screen warns about article 9 while a decision is awaited: an age outside five
  until before 22 on the day of the proposal, read from the birth date in the pupil's biodata; a pupil who is not active
  in Cendekia; and Indonesian citizenship or active Dapodik status that the operator has not confirmed. The age warning says
  that the limit does not apply to a pupil with a disability, and nothing asks or records whether one applies. A warning
  never blocks saving, and no confirmation is stored. Keep Kemenag separate.
- FR-018: Only operators and principals shall read the register. Log reads and audit writes by record ID alone.
  Require a separate transaction setting and current unit. Exclude aid from pupil pages, searches, exports and notices.
- FR-019: Before saving a pasted official result (columns NISN and Nominal, awarded pupils only), preview matches against
  proposals by exact NISN within one source and period (0008 preview principle). Reject invalid, duplicate, ambiguous,
  unmatched and already decided rows. Show failures on save. Only a NISN that the school has checked (0007) can match;
  the screen says so.

## Business Rules

- BR-001: Points of a pupil are the sum over confirmed breaches in one school year. The step is the one with the highest number
  of points that does not exceed the sum.
- BR-002: An unfounded report leaves the pupil's record. Only its author and those who may conclude it still see it.
- BR-003: A change in the rules never changes an earlier report.
- BR-004: Lists are ordered by time or by name, never by points or counts.
- BR-005: Guidance must be written for a confirmed breach. It has to teach, so the form asks what was agreed with the pupil.

## User experience

- UX-001: "Perilaku" opens with the reports that still need a conclusion: those a person may conclude, and their own.
- UX-002: Reporting takes class, pupil, rule, day and a sentence. It works with one hand on a phone.
- UX-003: The coach marks everybody present at once and changes the exceptions.
- UX-004: Counselling pages say who can read them, because the person who writes needs to know.
- UX-005: Words: Tata tertib, Catatan perilaku, Perlu ditindaklanjuti, Terbukti, Tidak terbukti, Dirujuk, Pembinaan, Prestasi,
  Ekstrakurikuler, Pembina, Konseling, Tindak lanjut.
- UX-006: "Tata tertib" shows the rules and steps to all teaching staff. An operator or principal edits them as one document,
  or pastes them from a spreadsheet.

## Contract

Base `/api/v1/affairs`. Changes take `If-Match`, except a club meeting, which its day identifies; creations take
`Idempotency-Key`. A counselling address names a note and never the pupil, because addresses end up in request logs.

| Operation               | Method and path                                 | Permission                   | Success | Errors (codes)                                       | Covers         |
| ----------------------- | ----------------------------------------------- | ---------------------------- | ------- | ---------------------------------------------------- | -------------- |
| `listAffairsPupils`     | GET /pupils                                     | `affairs.pupil.read`         | 200     | —                                                    | FR-002         |
| `getConductPolicy`      | GET /conduct/policy                             | `affairs.policy.read`        | 200     | —                                                    | FR-001         |
| `saveConductPolicy`     | PUT /conduct/policy                             | `affairs.policy.update`      | 200     | `validation-failed`                                  | FR-001         |
| `listConductReports`    | GET /conduct/incidents                          | `affairs.incident.read`      | 200     | —                                                    | FR-005, BR-002 |
| `createConductReport`   | POST /conduct/incidents                         | `affairs.incident.create`    | 201     | `affairs-rule-invalid`                               | FR-002         |
| `updateConductReport`   | PUT /conduct/incidents/{incidentId}             | `affairs.incident.create`    | 200     | `affairs-concluded`, `not-found`                     | FR-004         |
| `concludeConductReport` | POST /conduct/incidents/{incidentId}/conclusion | `affairs.incident.conclude`  | 200     | `affairs-concluded`, `not-found`                     | FR-003         |
| `getPupilRecord`        | GET /pupils/{studentId}/record                  | `affairs.incident.read`      | 200     | `not-found`                                          | FR-005         |
| `listAchievements`      | GET /achievements                               | `affairs.achievement.read`   | 200     | —                                                    | FR-006         |
| `createAchievement`     | POST /achievements                              | `affairs.achievement.update` | 201     | `validation-failed`                                  | FR-006         |
| `updateAchievement`     | PUT /achievements/{achievementId}               | `affairs.achievement.update` | 200     | `not-found`                                          | FR-006         |
| `discardAchievement`    | POST /achievements/{achievementId}/discard      | `affairs.achievement.update` | 204     | `not-found`                                          | FR-006         |
| `listClubs`             | GET /clubs                                      | `affairs.club.read`          | 200     | —                                                    | FR-007         |
| `createClub`            | POST /clubs                                     | `affairs.club.create`        | 201     | `validation-failed`                                  | FR-007         |
| `getClub`               | GET /clubs/{clubId}                             | `affairs.club.read`          | 200     | `not-found`                                          | FR-010         |
| `updateClub`            | PUT /clubs/{clubId}                             | `affairs.club.create`        | 200     | `not-found`                                          | FR-007         |
| `saveClubMembers`       | PUT /clubs/{clubId}/members                     | `affairs.club.update`        | 200     | `not-found`                                          | FR-008         |
| `getClubMeeting`        | GET /clubs/{clubId}/meetings/{day}              | `affairs.club.read`          | 200     | `not-found`                                          | FR-009         |
| `saveClubMeeting`       | PUT /clubs/{clubId}/meetings/{day}              | `affairs.club.update`        | 200     | `not-found`, `affairs-meeting-taken`                 | FR-009         |
| `listCounselled`        | GET /counselling                                | `affairs.counselling.read`   | 200     | `affairs-counsellors-only`                           | FR-012, FR-013 |
| `createCounsellingNote` | POST /counselling/notes                         | `affairs.counselling.update` | 201     | `affairs-counsellors-only`                           | FR-011         |
| `getCounselling`        | GET /counselling/notes/{noteId}                 | `affairs.counselling.read`   | 200     | `affairs-counsellors-only`, `not-found`              | FR-012, FR-013 |
| `updateCounsellingNote` | PUT /counselling/notes/{noteId}                 | `affairs.counselling.update` | 200     | `affairs-counsellors-only`, `not-found`              | FR-014         |
| `listAidRecords`        | GET /aid                                        | `affairs.aid.read`           | 200     | -                                                    | FR-018         |
| `createAidRecord`       | POST /aid                                       | `affairs.aid.update`         | 201     | `validation-failed`, `idempotency-key-reused`        | FR-016         |
| `updateAidRecord`       | PUT /aid/{aidId}                                | `affairs.aid.update`         | 200     | `version-conflict`, `not-found`, `validation-failed` | FR-016, FR-019 |

Under `affairs.student_life`, `AidProposal` identifies the pupil, period and authority (`kemendikdasmen`
or `kemenag`). Creation uses an idempotency key. A second proposal for the same pupil, period and authority
is a validation error. An edit replaces only `AidProgress` and requires the version in `If-Match`.

`AidProgress` holds the ground, proposal day and decision. A pending decision has neither day nor amount.
An award requires both, and a refusal only the decision day. The decision cannot predate the proposal.
An existing account may already be active. Receipt requires an award and cannot predate it. No reported
day may be in the future. No date implies another.

`AidList` follows the module's cursor pagination. Each `AidRecord` includes the proposal, its ID and version,
and the current name and NISN from people. The paste preview reads all pages, accepts only pending proposals
and submits each confirmed decision with the version shown. A changed record requires a fresh review.
No events. Store only the record and retry metadata in `affairs.aid_record`.

Conduct, achievements and clubs need the flag `affairs.student_life`; counselling needs `affairs.counselling`. Both are off by
default. Without them an operation answers `affairs-off`; a writer without a staff record gets `affairs-no-staff-record`, and
`affairs-unavailable` says that another module failed.

`listAffairsPupils` gives every teacher the names of the classes and, for one class, its pupils. A teacher on duty has to be able
to report a pupil of another class. `open` on a class says whether the caller may open the records of its pupils, and `canRefer`
on a report whether they may refer it, so the screen offers only what the server accepts.

## Data

| Table                       | Holds                                                                             |
| --------------------------- | --------------------------------------------------------------------------------- |
| `affairs.conduct_policy`    | One row per unit: the rules and the steps                                         |
| `affairs.incident`          | A report with its copy of the rule, its class and school year, and its conclusion |
| `affairs.achievement`       | Title, organiser, level, field and day                                            |
| `affairs.achievement_pupil` | Who achieved it, with the class at that time                                      |
| `affairs.club`              | Name, coach, weekday, hours and place                                             |
| `affairs.club_member`       | Current members                                                                   |
| `affairs.club_meeting`      | A day of a club and what was done                                                 |
| `affairs.club_attendance`   | Present, excused or absent per member and meeting                                 |
| `affairs.counselling_note`  | A counsellor's note about one pupil                                               |
| `affairs.aid_record`        | Proposal, decision and reported dates, restricted to the unit's aid register      |

All carry `unit_id`, `FORCE ROW LEVEL SECURITY` and the tenancy policy. `counselling_note` accepts only the caller's own unit, so
a foundation's read-only scope sees none, and has a second, restrictive policy that needs a setting only the counselling path
of `affairs` makes.

## Threat model

| Risk                                                        | Control                                                                                |
| ----------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| Staff, principal or foundation read counselling notes       | FR-012: position checked on every request and a restrictive database policy            |
| A log tells that a pupil sees the counsellor                | FR-013: entries and addresses name the note, not the pupil                             |
| An operator gives an accomplice the position `counselor`    | The change is audited in `people` and visible to the principal; see the open questions |
| A false report follows a pupil                              | FR-003, BR-002                                                                         |
| A teacher concludes a report about a pupil they do not lead | Homeroom classes are checked on the day of the request                                 |
| Notes or reports leak through logs or audit                 | FR-015                                                                                 |
| A pupil's financial circumstances become public             | FR-018: separate policy, record IDs only in audit and no secondary uses                |
| A pupil is shamed by a ranking                              | BR-004                                                                                 |
| Another unit reads anything                                 | Forced row-level security                                                              |

## Acceptance Criteria

- AC-001 (FR-001, BR-003): changing a rule leaves an earlier report as it was.
- AC-002 (FR-002 to FR-004): only the author corrects an open report; only the pupil's homeroom teacher or a principal concludes it.
- AC-003 (FR-005, BR-001, BR-002): points count only confirmed breaches of this school year; an unfounded one leaves the record.
- AC-004 (FR-006): a team achievement appears in the record of each pupil; a colleague cannot change it.
- AC-005 (FR-007 to FR-010): only the coach, an operator or a principal changes members and meetings; the counts match them.
- AC-006 (FR-011 to FR-014): a counsellor writes and reads notes; a teacher, operator, principal and board are refused; the
  database hides the table without the setting; the read log holds no pupil ID.
- AC-007 (FR-015): audit entries and logs hold no name or text; another unit sees nothing.
- AC-008 (UX-001 to UX-004): each journey ends at 360 px and 1280 px on the real API.

- AC-009 (FR-016): both sources retain independent dates. A grant requires an exact positive whole rupiah amount.
  A refusal has no amount. Retry creates once and stale edits fail.
- AC-010 (FR-017): article 9 warns without blocking. The age limit's exception is named without asking who it applies to.
  Kemenag has no check.
- AC-011 (FR-018): operator writes and principal reads. A teacher, board and another unit see nothing.
  Check the restrictive policy and audit targets and exercise the register and refusal at both widths.
- AC-012 (FR-019): preview preserves leading zeroes, identifies bad rows and changes nothing until confirmation.

## Open Questions

- For Fariz, who edits and when? Built with operator edits only, principal read access and the student life switch.
- For Fariz, how to check eligibility? Built as: age and pupil status from the biodata; citizenship and Dapodik status ticked by
  the operator, because Cendekia holds neither.
- For Fariz, how to handle a partial import? Built with one versioned save per matched proposal and explicit results.
- For Fariz, how long to keep records? Built without automatic removal.

- [BLOCKING for turning on `affairs.counselling`] Who signs the DPIA, and how long are notes kept after a pupil leaves? The
  flag stays off until this is answered. Nothing deletes notes today.
- For Fariz: may an operator give someone the position `counselor`, or only a principal? Built as: as today in 0007, an operator may.
- For Fariz: do counsellors of one school share their notes? Built as: yes, they read each other's and change only their own.
- For Fariz: do guardians see confirmed breaches once the family portal is open? Built as: no.

## Changes

- 30 December 2026: add PIP tracking for #990.
- 24 December 2026: first version.

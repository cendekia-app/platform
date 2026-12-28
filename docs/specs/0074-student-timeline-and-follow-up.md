# 0074. Student timeline and follow-up

Status: Adopted for build under Fariz's delegation, 2026-12-26; awaiting his review
Owner: Fariz
Lane: 3
Release: v1.0.0
Epics: EP-52
Modules: search, attendance, access, roster, grading, affairs, administration, finance, boarding, apps/frontend/web
Depends on: 0005, 0019, 0022, 0027, 0033, 0042, 0043, 0063
Updated: 2026-12-26

## Objective

Before a family meeting a homeroom teacher can check the pupil's recent school record and see whether repeated absences or lateness need a conversation. A principal can try a rule against the school's actual register before assigning any work.

## Evidence and assumptions

- [SMAN 3 Mandau](https://www.sma3mandau.sch.id/read/116/sman-3-mandau-laksanakan-pembagian-hasil-belajar-siswa-tahun-ajaran-20242025) reported on 28 June 2025 that parents collected second-semester reports for 2024/25 in the classroom on 20 June. A teacher switching between the register, paper reports and letters has little time to check context. Put recent facts on one dated page.
- [MAN 1 Halmahera Utara](https://man1halut.sch.id/program-kerja-kesiswaan/) lists the 2023/24 student affairs programme. It distinguishes three unexplained absences, referral to a homeroom teacher, subsequent family contact and separate records of lateness. [MTsN 1 Pandeglang](https://docs.mtsn1pandeglang.sch.id/menu-siswa/presensi-siswa/) documents digital attendance by class and follow-up of frequent absences (undated, no school year). Neither sets a universal weekly threshold. Let each school decide before enabling either rule.
- [Victoria Education](https://www2.education.vic.gov.au/pal/attendance/guidance/7-attendance-improvement-strategies) describes attendance improvement strategies (18 March 2026, no specific year). Follow the pattern of reviewing causes and coordinating support. Repeated entries on a tally sheet must not produce duplicate interventions.
- [Arbor student profiles](https://support.arbor-education.com/hc/en-us/articles/211750965-Student-Profile-Introduction-Navigation) (11 November 2025) restrict sections by permission. Its [incident workflows](https://support.arbor-education.com/hc/en-us/articles/11564038857757-Customise-your-Behaviour-Incident-Workflows) (3 December 2025) assign work to staff. [Panorama Student Success](https://academy.panoramaed.com/articles/8832654532) brings attendance, behaviour and academic evidence together (no fixed publication date shown). These product articles specify no school year. Borrow the joint view and staff assignment, omit notifications and predictive scores.

## Non-Goals

No general expression evaluator, outside messages, sanctions, admission decisions, automatic grade changes, collections, profile export, guardian access, foundation-wide history or guidance session data. A conversation and any subsequent decision belong to staff.

## Requirements

- FR-001. When a current staff member opens Catatan murid, list pupils by current class. Principals and teachers appointed as counsellors can select any current class. Homeroom teachers see only classes they lead. Others cannot use this page.
- FR-002. When they open a pupil, audit the access and return recent facts newest first for the last 90 local days including today, plus outstanding fee balances by due date. Read each source only if open to that person. Omit inaccessible sections entirely, including counts and filters.
- FR-003. Show final daily attendance, scores on issued report cards, unpaid invoices in whole rupiah, achievements, confirmed incidents, dates of valid health visits and issued letters. Omit narratives, diagnoses, contact details, allegations and counselling records.
- FR-004. When a principal sets an unexplained absence or late threshold, show the number of tasks the proposed rule would have created over the last 30 local days including today. Preview never writes or replays tasks. Each rule has its own switch, initially off with no threshold.
- FR-005. On a register save or correction, use the latest revisions. Assign a task to the class's homeroom teacher if a rule applies. The principal can review the recent log with pupil, current class label when available, rule, observed count, threshold, week and status.
- FR-006. When the homeroom teacher sees an open task in their class they can check the pupil's timeline and mark the follow-up done. Recheck class and pupil on completion. Preserve the reason the rule fired.

## Business Rules

- BR-001. Count distinct days per pupil in a class from Monday through Sunday. Only alpa counts for absence. Count late only on a present mark. A threshold is a whole number from 1 to 7. Start the preview at the Monday containing its first day and include only first crossings inside the preview window.
- BR-002. Live evaluation is limited to the week of the saved register, in the current local week. Never backfill on enable. Ignore events older than the rule change. A later save can trigger a qualifying week. A task describes what was observed then. A later correction cannot erase that log or reopen a completed task.
- BR-003. Each unit can create at most two tasks per pupil per week, one per kind even after a transfer, retry or concurrent change. No rule consumes follow-up events. Never send a message, change an invoice or write a score.
- BR-004. Only a current staff record permits these reads. Attendance also checks the homeroom assignment on the day. Health requires an active health-post assignment. Source permissions, feature switches and module access still apply. A role without a source sees the same page as if the source had no records.

## Quality requirements

- NFR-001. Keep no second timeline or browser persistence of pupil history. Route unavailability and unknown records disclose no pupil details. Audit failures prevent disclosure.
- NFR-002. Store the event with the revision, consume at least once with event.Once and enforce uniqueness in PostgreSQL. No provider calls. Check versions on rule changes and keep completion idempotent.
- NFR-003. Support keyboard use and a single column at 360 px. Clear previous results on selection changes. Distinguish empty, loading and retry states.

## User experience

A homeroom teacher opens Tindak lanjut for their class, checks the dated records on a task and marks it done after the conversation. They can also choose any current pupil in their class on Catatan murid. Show routine on-time attendance as a count with the dates one tap away. Keep other facts for those same days visible. Show the original threshold and count separately from the current register. A counsellor sees the pupil picker without another teacher's task list. A principal can review the same history and open Aturan otomatis, try a number, check the count, turn a rule on or off and see which tasks were created. No disabled category advertises private records.

## Contract

Staff routes under /api/v1/search require X-Unit-ID and the corresponding unit flag, search.timeline or search.automation. Both start off. Only roles with attendance access may use follow-up work.

| Operation             | Method and path                    | Permission               | Idempotency | Success                     |
| --------------------- | ---------------------------------- | ------------------------ | ----------- | --------------------------- |
| listTimelineClasses   | GET /timeline                      | search.timeline.read     | safe        | 200 allowed classes         |
| listTimelinePupils    | GET /timeline/classes/{classId}    | search.timeline.read     | safe        | 200 current pupils          |
| getStudentTimeline    | GET /timeline/students/{studentId} | search.timeline.read     | safe        | 200 dated entries           |
| getAttendanceRules    | GET /rules                         | search.automation.manage | safe        | 200 settings and 30-day log |
| previewAttendanceRule | GET /rules/{kind}/preview?days=N   | search.automation.manage | safe        | 200 task count              |
| updateAttendanceRule  | PUT /rules/{kind}                  | search.automation.manage | version     | 200 current rule            |
| listFollowUps         | GET /follow-ups                    | search.follow_up.manage  | safe        | 200 open tasks              |
| finishFollowUp        | PUT /follow-ups/{taskId}           | search.follow_up.manage  | set done    | 200 done                    |

Rule slots alpa and late always exist, initially at version zero. Send days, enabled and the version seen. The teacher sets done on an existing task. Only the event consumer creates tasks.

| Error           | Status | Title                                  | Cause                                |
| --------------- | ------ | -------------------------------------- | ------------------------------------ |
| history-denied  | 403    | Anda tidak dapat membuka catatan ini   | Role, staff, switch or module        |
| history-staff   | 409    | Akun Anda belum terhubung ke data guru | Staff record missing                 |
| history-missing | 404    | Catatan tidak ditemukan                | Unknown unit record or outside class |
| rule-changed    | 409    | Aturan sudah berubah                   | Another save won                     |
| rule-invalid    | 422    | Periksa jumlah hari                    | Invalid threshold or kind            |

### Event catalogue

Version 1 uses the [bus envelope](../../apps/backend/kernel/event/bus.go) with id, name, unit_id, occurred_at and payload. Each publisher's events.go is the authoritative schema for its V1 payloads. Names below are prefixed by their module and a dot. Accept additive fields. Breaking changes require a new version and a migration for consumers. Only the first row is an input to school rules.

| Module      | Version | Names                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| ----------- | ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| attendance  | 1       | register_saved (v=1, classId UUID, day YYYY-MM-DD, no marks or pupil identifiers)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| access      | 1       | membership_changed, support_grant_created, support_grant_revoked, operator_expiry_refused                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| audit       | 1       | chain_broken                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| auth        | 1       | invitation_sent, invitation_accepted, account_deactivated, account_reactivated                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| billing     | 1       | credit_topped_up, credit_low, support_answered                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| entitlement | 1       | module_activated, module_lapsed                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| finance     | 1       | deposit_created, savings_account_opened, savings_account_status_changed, deposit_credited, deposit_correction_requested, deposit_correction_decided, regional_check_recorded, handover_submitted, handover_closed, handover_disputed, deposit_corrected, shortage_recorded, day_closed, purpose_proposed, deduction_requested, deduction_approved, deduction_declined, deduction_expired, withdrawal_requested, withdrawal_paid, purpose_payment_paid, weekly_report_ready, fees_overdue, fee_invoice_issued, fee_payment_recorded, fee_contribution_recorded, fee_correction_applied |
| importer    | 1       | import_committed, export_completed                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| notify      | 1       | email_queued, email_bounced                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| org         | 1       | unit_created, unit_moved, unit_identity_changed, official_appointed                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| people      | 1       | student_created, student_transferred, student_status_changed, guardian_linked, guardian_unlinked, guardian_pin_locked, guardian_pin_reset, staff_assignment_ended                                                                                                                                                                                                                                                                                                                                                                                                                     |
| privacy     | 1       | request_due_soon                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| roster      | 1       | enrolment_changed, homeroom_assigned                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| setting     | 1       | policy_change_proposed, policy_changed                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |

## Data and threat model

Attendance owns the outbox. Search owns its inbox, rule settings and follow-up rows. Every table is tenant-scoped under forced RLS. School copies include rules and tasks. The family role has no direct grant. Check subject rights before any source read and before marking done. A forged pupil or task ID cannot reveal another class. No zero staff ID may expand a query. Lost updates fail on version mismatch. Duplicate or out-of-order delivery cannot create another task. Invalid event versions cannot create work.

## Acceptance Criteria

- AC-001 C1/C4. Given two classes, when a teacher opens the page, list their pupils only. A counsellor can open both, an ordinary teacher or a missing staff record cannot. Covers FR-001.
- AC-002 C4/C5. Given a pupil with records across modules, when authorised staff open the timeline, audit it and return only allowed details. No counselling content or evidence of a hidden source appears. Covers FR-002–003.
- AC-003 C2/C6. Given corrected and repeated marks, when a principal tries a number, count distinct first crossings in the last 30 days without mutations. A stale edit fails and off prevents new work. Covers FR-004.
- AC-004 C3/C6. Given concurrent or repeated saves, when the worker delivers an event, create at most one task per rule, pupil and week. Preserve the reason after completion. Covers FR-005.
- AC-005 C1/C4. Given another class, unit, family role or disabled feature, when someone tries to read or complete work, deny it. A homeroom teacher can finish their own task twice safely. Covers FR-006.
- AC-006 C12. Given 360 and 1280 px, when staff preview a rule and follow up a pupil, all actions are reachable and previous pupil data clears on change. Covers NFR-003.

## Stories

ST-52.0 contract, ST-52.1 register events and rules, ST-52.2 permission-filtered timeline, ST-52.3 web and live proof.

# 0064. Inclusive education: individual learning plans and accommodations

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v1.0.0
Epics: EP-65
Modules: inclusive, access, academic, roster, people, audit, apps/frontend/web
Depends on: 0005 (permissions), 0009 (audit), 0033 (who teaches what), 0036 (guardian accounts), 0050 (school copy)
Updated: 2026-12-25

## Objective

A child who needs help at school gets the same help in every lesson. The special support teacher writes down what the child
can do, what stands in the way and what helps. The guardian agrees. After that every teacher of the child, and no other
teacher, sees what to do, without the assessment behind it.

## Evidence and assumptions

- [Permendikbudristek 48/2023](https://pasal.id/peraturan/permen/permendikbudriset-no-48-tahun-2023), article 12: a school
  gives accommodations on the result of a functional assessment, which looks at the condition, the barriers and the needs of
  the pupil. It does so in consultation with the pupil, the parent or guardian, and the regional disability service (ULD).
- [PP 13/2020](https://peraturan.go.id/files/pp13-2020bt.pdf), articles 11 to 15, lists the forms: flexible materials,
  process, assessment, place and time, and help while learning. For an exam in braille or read aloud it asks for at least
  50% more time.
- The ministry's
  [guide to inclusive education](https://kurikulum.kemendikdasmen.go.id/wp-content/uploads/2022/08/Panduan-Pelaksanaan-Pendidikan-Inklusif.pdf)
  (2022) gives a plan (PPI) six parts: present ability, long-term goals of about a year, short-term goals, the services,
  when they start and how long they last, and evaluation. It sorts changes to assessment into content, questions, tools,
  time, place and method. A plan is reviewed every year, with progress checks in between.
- A revised guide of 2026 is [reported](https://disdik.lebakkab.go.id/berita/detail/panduan-penyelenggaraan-pendidikan-inklusif-edisi-revisi-tahun-2026).
  The document itself was not opened on the day of writing.
- Data on a child's disability and health is specific personal data (UU 27/2022, article 4). A data protection impact
  assessment comes before real use ([brief](briefs/v1.0.0.md)).
- Assumption: a special support teacher (GPK) signs in with a teacher's role. If wrong: `access` gets a role of its own.

## Non-Goals

- A field for a diagnosis or a kind of disability, uploads of medical letters, and an instrument that scores a child.
- Changing an exam, a mark or a report card because of a plan. Teachers read what was agreed and apply it.
- Therapy sessions, referrals to the ULD and the report to the education office.
- A pupil's own view of the plan.

## Requirements

### Special support teachers

- FR-001: When the principal names the special support teachers, inclusive shall let only them read and write plans. The
  database shall refuse the plan tables to every transaction that did not pass this check.

### Plan

- FR-002: When a support teacher opens the list, inclusive shall show the pupils of the unit with their class, and for each
  the state of the plan: none, being written, with the guardian, in use, or due for review.
- FR-003: A draft edit must match both `planId` and the `If-Match` version read. Version zero starts a plan without an ID. When a support teacher saves a draft, inclusive shall keep the day of the assessment, what the pupil can do, the
  barriers, the needs, up to 10 goals and up to 20 accommodations, the first day and the day of review.
- FR-004: A goal shall name the aim, the steps towards it and how the school sees that it was reached. An accommodation shall
  name its kind (content, questions, tools, time, place, method, other) and what a teacher does.
- FR-005: When a support teacher shares a draft, inclusive shall show it to the child's guardians and close it for changes.
- FR-006: When a verified guardian agrees, in the portal or in a talk that staff record, inclusive shall put the plan in use
  and end the one before it. Both answers must name the shared plan and version read. When the guardian wants to talk first, the plan goes back to draft with their note.
- FR-007: When a support teacher notes progress on a goal, inclusive shall keep the day, whether the goal is not reached,
  partly reached or reached, and a note. A wrong note is voided by its writer with a reason.
- FR-008: When a support teacher ends a plan, inclusive shall keep the reason. An ended plan stays readable.

### Teachers

- FR-009: When a teacher opens accommodations, inclusive shall show the pupils of the classes they lead or teach today who
  have a plan in use, with the accommodations only. The principal sees those of the whole unit.

### Family

- FR-010: When a guardian opens a child, inclusive shall show plans that were shared, in use or ended within a year, with
  their progress. A guardian may answer a shared plan once.

### Audit

- FR-011: When somebody reads a plan or accommodations, and on every write, inclusive shall record it in the audit log
  without names or the content of a plan.

## Business Rules

- BR-001: A pupil has at most one plan in the making (draft or shared) and at most one in use.
- BR-002: Nothing reaches a teacher before a verified guardian agreed.
- BR-003: The review is at most 366 days after the first day. A plan past its review stays in use, so the child does not lose
  help over a date. The list shows it first.
- BR-004: Only a draft changes. To change a plan in use, a support teacher writes a new one, which starts as a copy.
- BR-005: The principal, the office, the treasurer, the board, Cendekia support, a teacher of another class, another family
  and another unit read no plan. The last six read no accommodation either.
- BR-006: A plan can be shared once it holds what the child can do, what they need, a goal and an accommodation.

## Quality Requirements

- NFR-001: Two guardians who answer at once, or a guardian and staff, get one consistent outcome.

## User Experience

- UX-001: The menu group `Inklusif` holds `Rencana Belajar`, `Cara Membantu` and, for the principal, `Guru Pembimbing`.
- UX-002: `Cara Membantu` answers one question: what do I do for this child in class? One line per accommodation.
- UX-003: The form asks for facts about learning and asks not to write a diagnosis.
- UX-004: The guardian reads the plan in plain words and chooses `Setuju` or `Bicarakan dulu`.

## Contract

| Operation             | Method and path                          | Permission                         | Scope |
| --------------------- | ---------------------------------------- | ---------------------------------- | ----- |
| `listSupportTeachers` | GET /inclusive/support-teachers          | `inclusive.support_teacher.read`   | unit  |
| `setSupportTeachers`  | PUT /inclusive/support-teachers          | `inclusive.support_teacher.update` | unit  |
| `listPlanPupils`      | GET /inclusive/pupils                    | `inclusive.plan.read`              | unit  |
| `getStudentPlans`     | GET /inclusive/students/{id}/plans       | `inclusive.plan.read`              | unit  |
| `savePlanDraft`       | PUT /inclusive/students/{id}/draft       | `inclusive.plan.update`            | unit  |
| `sharePlan`           | POST /inclusive/plans/{id}/share         | `inclusive.plan.update`            | unit  |
| `recordPlanAnswer`    | POST /inclusive/plans/{id}/answer        | `inclusive.plan.update`            | unit  |
| `endPlan`             | POST /inclusive/plans/{id}/end           | `inclusive.plan.update`            | unit  |
| `recordGoalProgress`  | POST /inclusive/plans/{id}/progress      | `inclusive.plan.update`            | unit  |
| `voidGoalProgress`    | POST /inclusive/progress/{id}/void       | `inclusive.plan.update`            | unit  |
| `listAccommodations`  | GET /inclusive/accommodations            | `inclusive.accommodation.read`     | unit  |
| `listChildPlans`      | GET /inclusive/family/plans              | `inclusive.plan.read`              | child |
| `answerChildPlan`     | POST /inclusive/family/plans/{id}/answer | `inclusive.plan.approve`           | child |

All are behind the flag `inclusive.learning_plans`, which is off. The guardian's side also needs `access.family_portal`.

| Code                        | Status | Title (shown to users)                                           | When                            |
| --------------------------- | ------ | ---------------------------------------------------------------- | ------------------------------- |
| `inclusive-off`             | 403    | Layanan inklusif belum dibuka untuk sekolah ini                  | The flag is off                 |
| `support-teachers-only`     | 403    | Hanya guru pembimbing khusus yang bisa membuka data ini          | FR-001                          |
| `plan-incomplete`           | 409    | Lengkapi dulu kemampuan, kebutuhan, tujuan, dan cara membantunya | BR-006                          |
| `plan-moved-on`             | 409    | Rencana ini sudah berubah. Muat ulang                            | Another state than asked        |
| `guardian-not-verified`     | 409    | Wali ini belum diverifikasi sekolah                              | FR-006                          |
| `progress-voided`           | 409    | Catatan ini sudah dibatalkan                                     | FR-007                          |
| `inclusive-no-staff-record` | 409    | Akun Anda belum terhubung ke data pegawai                        | The account has no staff record |
| `inclusive-unavailable`     | 503    | Data inklusif belum bisa diperiksa                               | Another module does not answer  |

## Data

`inclusive.support_teacher`, `plan` (with its goals and accommodations as JSON, because a plan is saved, shared and replaced
as a whole) and `progress`. All have forced row security on the unit of the request. `plan` and `progress` have a second,
restrictive policy that opens only in a transaction in which inclusive found the caller among the support teachers. Teachers
and the principal get accommodations through a function that returns nothing else. Guardians read and answer through
functions that act on the child of the request only. The school copy leaves out plans and progress.

## Acceptance criteria

- AC-001 (FR-001, BR-005): a principal, the office, a teacher and a former support teacher read no plan, and the database
  returns none without the check.
- AC-002 (FR-003, FR-005, BR-004, BR-006): a draft that is not complete is not shared; a shared plan refuses
  changes; an old version is refused.
- AC-003 (FR-006, BR-001, BR-002): an unverified guardian cannot agree; an agreement ends the plan before it; a teacher sees
  nothing before it. Property test over every state and step.
- AC-004 (FR-009, BR-005): the homeroom teacher and a subject teacher of the class see the accommodations and nothing of the
  assessment; a teacher of another class sees none.
- AC-005 (FR-010): a guardian reads and answers for their own child only; as `cendekia_family` the database returns no other
  child, no draft and no voided progress; a student account reads nothing.
- AC-006 (NFR-001): two answers at once leave one outcome.
- AC-007 (FR-007): only the writer voids a progress note, and the guardian no longer sees it.
- AC-008 (FR-011): the audit log holds no text of a plan.
- AC-009: principal, support teacher, guardian and class teacher finish the journey on the live stack at 360 and 1280 px.

## Open Questions

1. Should an exam (0040) show the extra time that was agreed to the teacher who supervises it?
2. May a pupil read their own plan, and from what age? Article 12 names the pupil in the consultation.
3. How long is a plan kept after the pupil leaves? The impact assessment decides before the flag is switched on.
4. Must the principal sign a plan? The guide counts the principal in the team; the product asks no signature.

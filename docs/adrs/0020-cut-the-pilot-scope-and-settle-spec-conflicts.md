# 0020. Cut the Pilot scope and settle spec conflicts

- Status: Proposed
- Date: 2026-12-07
- Deciders: Fariz

## Context

Specs 0001 to 0030 were written one at a time. A review of all thirty against each other, the [PRD](../../PRD.md), the
[roadmap](../ROADMAP.md), the [glossary](../../GLOSSARY.md), the [spec conventions](../specs/conventions.md) and the
[data model](../architecture/data-model.md) found scope that did not fit the Pilot date, product rules that two specs
answered differently, and conflicts with no rule to settle them. A spec must be buildable from its Contract section
without guessing, and every acceptance criterion must be an automated test that passes or fails. Specs cite this
record by the name of the section below that settles a point.

## Decision

### Spec approval

- All 30 specs get the same coherence pass. 0017 to 0030 stay `Status: Draft`.
- Each spec opens with a one-page `## Summary for approval`: what it decides, what it leaves out, assumed defaults,
  risks and the release split. The rest of the spec stays the reference.
- Approving a spec from its summary accepts its non-blocking defaults unless the summary strikes them.

### Spreadsheet library

The backend may use one maintained Go `.xlsx` library, chosen and justified in 0008's ST-07.0. 0008's blocking
question about spreadsheets is resolved by this.

### Pilot cut

The Pilot goes live for the first unit on **Tuesday 5 January 2027**. The two months of proof count from that day.

- **v0.1.0 Platform foundation, due 2026-12-22:** delivery pipeline; sign-in (email and Google, invitations,
  recovery, MFA for the treasurer and the operator); organisation, institution, unit, letterhead and officials, unit
  switcher; the six Pilot roles and homeroom class scope; module on and off entitlement (no quota or metering);
  students, guardians, staff, school years, levels, classes and enrolment; import with templates, validation,
  preview, duplicates and an error report (CSV and `.xlsx`); append-only audit log; consent records; numbering
  formats; encrypted daily backup with one restore drill, uptime and error monitoring, incident runbook; transactional
  email (see Email in v0.1.0).
- **v0.2.0 Savings live at the Pilot, due 2027-01-05:** ledger engine; savings accounts, statuses, balance and
  history, passbook PDF; collective deposits by the homeroom teacher; teller deposits (search by name, no camera
  scan); receipts; blind count, handover and disputes; corrections; custody accounts, shortages and surpluses, daily
  close and lock, the treasurer's task list; student, class and unit reports; nightly reconciliation; compliance
  guardrails and the regional check gate; Pilot onboarding with opening balances; the notifications these need (in
  app and email).
- **v0.2.x Pilot proven, due 2027-03-05:** deductions and withdrawals with approval (target end of January 2027,
  before anyone needs one); leavers' accounts; QR savings cards and camera scan; deposit suggestions; offline draft
  for the collective form; foundation report, dormant accounts, weekly fraud report, report exports; sensitive read
  log and data subject requests; custom fields; the tenant console beyond what go-live needs; the second and third
  units; success measurement, the monthly client report, hardening.
- **Moved to a later release** (the text stays in its spec, marked with the release): entitlement quota and metering,
  `moveUnit`, cross-unit transfer offers, the ledger retention export of 0021, email receipts to guardians.
- Each Pilot spec's Stories table has a `Release` column (`v0.1.0`, `v0.2.0` or `v0.2.x`), so a story's milestone comes
  from its spec. A story never depends on a story in a later release.

### Corrections

Every correction of a posted deposit is a reversing journal plus a new correct entry, requested by one person and
approved by a second (the treasurer or the principal, as 0005 grants), with a new receipt. Nobody corrects their own
deposit alone. During a disputed handover the holder may request a correction, and the handover is counted again
only after that request is decided.

### Opening balances

0016 owns one opening-balance import per unit. The operator imports the balances from the paper book with a template
from 0008's importer, and the treasurer and the principal each sign off the totals against the book. The import and
both sign-offs can happen in the days before go-live, once the finance activation is recorded with its start date:
the custody accounts exist from that moment. On the go-live day, before the first deposit, the system posts one
`finance.migration` journal per account, dated the go-live day. The import is allowed once per unit; a mistake found
after posting is an ordinary correction.

### Leavers

When a student leaves (a status change, a transfer out, graduation, or an enrolment that ends for a real reason), the
savings account is frozen for deposits, the balance stays owed to the student, pending deductions are cancelled, and
the balance is paid out through the normal withdrawal flow. An enrolment ended because it was entered in error is not
a leaver: its account is closed when it holds no entries. When a guardian link ends, that guardian's pending
approvals are cancelled. 0013 consumes `student_status_changed`, `student_transferred`, `enrolment_changed` and
`guardian_unlinked`.

### Email in v0.1.0

The transactional email part of 0015 (invitation, password reset, incident notice) ships in v0.1.0. The rest of 0015
stays in v0.2.0.

### Approvals

Deductions and withdrawals are approved by the guardian's PIN at the teller; approval in the app comes later, in
v0.4.0. A withdrawal above a unit setting threshold also needs the treasurer as a second approver. The principal
approves the list of deduction purposes.

### Units

The second and third units go live during v0.2.x. A unit goes live after the previous unit has had a clean week, as
0016 defines it.

### Conflict rules

When specs disagree, these rules decide:

1. **Precedence:** the spec conventions win, then 0005 for roles and permissions, then the owning spec for its own
   module.
2. **Same-person refusal:** one shared error, `422 same-person-refused`, owned by 0005.
3. **Event payloads:** snake_case everywhere.
4. **Scheduler jobs:** exactly three scheduler jobs, owned by 0002. Any other periodic work is a step of one of them at
   its documented time, or an outbox or worker task. Steps are named `module.step_name`. The reconcile time is 0002's.
5. **Branches:** develop, then staging, then main ([CONTRIBUTING](../../CONTRIBUTING.md), [ADR 0016](0016-ci-and-dependencies.md)).
   A merge to develop deploys development, a merge to staging deploys staging, and a tagged merge to main deploys
   production after approval.
6. **Depends on:** lists only what must be built first, with no cycles and never a later release. Integration both
   ways goes in a separate "Integrates with" line.
7. **Testable criteria:** every acceptance criterion has an observable pass or fail outcome. A check that only
   measures becomes an NFR measurement.
8. **Numbering formats:** live in 0010; owning specs reference them.
9. **Horizons:** in the roadmap, Now is committed once its specs are approved; Next specs exist as drafts.
10. **Project fields:** the GitHub Project's own Priority and Effort fields are deleted; the issue fields are the only
    copy.

### Review fixes

Smaller inconsistencies the review found (a missing export dataset, a wrong grant, an error title used twice, an
acceptance criterion in the wrong release) are fixed in the owning spec and listed in its Changes section with a
reference to this section.

## Consequences

- Each Pilot spec states which release each story belongs to, so milestones and issues come from the specs.
- Savings can go live on a fixed date with real opening balances, and the paper book can be retired that day.
- Deductions, withdrawals and leavers' payouts arrive after go-live, during the first month, before anyone needs one.
- A conflict between specs has a written rule, so a reviewer settles it by lookup.
- Accepted risk: the v0.1.0 and v0.2.0 windows are short. Anything that does not fit moves to v0.2.x, never past the
  go-live date.

## Alternatives considered

- **Ship everything in the specs before go-live.** Withdrawals, cards and the foundation report do not fit before
  5 January 2027, and none is needed in the first week.
- **Start the Pilot with zero balances.** The school would run the paper book beside the system and reconcile two
  records for months.
- **Let a holder correct their own deposit.** Simpler at the teller, but it removes the second person who stops a
  quiet change of a posted amount.
- **Settle each conflict case by case.** Each review would reopen the same questions.

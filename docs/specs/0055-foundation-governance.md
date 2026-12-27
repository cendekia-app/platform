# 0055. Foundation governance

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.8.0
Epics: EP-51, EP-60
Modules: consolidation, org, access, audit
Depends on: 0004 (foundation scope), 0005 (permissions), 0006 (flags), 0009 (audit), 0054 (the foundation's office)
Updated: 2026-12-25

## Objective

The office of a foundation keeps its legal record in one place, sends its rules to the schools and knows which principal has read
them. It checks its schools, writes down what it found and follows each finding until the school has fixed it. The board reads all
three without asking anyone for a file.

## Evidence and assumptions

- The organs of a foundation are Pembina, Pengurus and Pengawas. Law 16 of 2001, changed by law 28 of 2004, appoints the Pengurus
  for five years (article 32) and lets them be appointed again. The statutes decide how many times. So the end of a term is a date
  that the office enters, and Cendekia only says that it is near.
- Studies of internal audits in Indonesian schools describe the same path: field work, findings, recommendations, follow-up. A finding
  that is written as condition, criterion, cause, effect and recommendation is common audit practice, not a rule of law.
- Assumption: rules reach schools today as a scan in a chat group, and nobody knows who read them. If wrong: confirming costs one tap.
- Assumption: the person who audits works from the office. If wrong: they get a second role there.

## Non-Goals

- Changing a setting of a school from the foundation. A rule is text; the school applies it in its own settings.
- Signing or numbering decrees. School administration (0043) writes letters.
- Working papers, sampling and risk scores of an auditor.
- Judging a person. A finding is about how a school works.

## Requirements

### Profile

- FR-001: The office may record the deed, the ministry decree, the tax number and the contacts of the foundation.
- FR-002: The office may record who sits in each organ, with position and term. Consolidation shall say when a term ends within 90 days
  or has ended.
- FR-003: The board reads the profile. Schools do not.

### Policies

- FR-010: The office may write a policy with a title, number, text and first day, and change it while it is a draft.
- FR-011: When the office issues a policy to chosen units, consolidation shall fix its text and show it to them.
- FR-012: When a principal confirms a policy, consolidation shall record the day once. A policy can be read without confirming it.
- FR-013: The office sees for each policy which units confirmed it. The board sees the same.
- FR-014: The office may withdraw an issued policy with a reason. It stays readable as withdrawn.

### Internal audit

- FR-020: The office may plan an audit of one unit with a subject, the period checked, the days of the visit and who leads it. The school
  sees it from its first day.
- FR-021: The office may write findings with a condition, a criterion, a recommendation, a weight and the day it must be fixed. Cause
  and effect are optional. A finding stays a draft that the school does not see until the office sends it.
- FR-022: When the principal answers a finding with what was done, consolidation shall show it to the office, which accepts it or
  returns it with a reason.
- FR-023: The office may close an audit with a conclusion when every finding is accepted or withdrawn. Closed audits do not change.
- FR-024: Consolidation shall mark a finding late when its day has passed and the office has not accepted it.
- FR-026: The office may withdraw a finding or a draft policy that was a mistake, with a reason. A school that received it keeps
  seeing it as withdrawn.
- FR-025: The board reads audits, findings that were sent and the conclusion.
- FR-030: Every write shall be audited in the same transaction, without the text.

## Business Rules

- BR-001: Only the office writes profiles, policies and audits. A school writes its own confirmation and answers.
- BR-002: A school sees a policy issued to it and an audit about it, and none about another school. A board member sees those of the
  schools in their membership, which must include the office.
- BR-003: An issued policy and a sent finding never change their text. A mistake is withdrawn and written again.
- BR-004: Every sent finding is in exactly one state: `sent`, `answered`, `accepted` or `withdrawn`. Only the office accepts or
  withdraws.

## Quality Requirements

- NFR-001: Lists of 20 schools answer within 2 seconds at the 95th percentile.

### User Experience

- UX-001: The office sees first what waits: answers to check, then findings that are late, then terms that end.
- UX-002: A principal finds a new policy and a finding in their tasks, and does each on one screen.
- UX-003: The form of a finding asks in the words of a school ("Apa yang ditemukan", "Seharusnya bagaimana") and asks not to name pupils.

## Contract

| Operation                  | Method and path                                   | Permission                       | Added errors                    | Covers                 |
| -------------------------- | ------------------------------------------------- | -------------------------------- | ------------------------------- | ---------------------- |
| `getFoundationProfile`     | GET /consolidation/profile                        | `consolidation.profile.read`     | `office-only`                   | FR-001, FR-002         |
| `saveFoundationProfile`    | PUT /consolidation/profile                        | `consolidation.profile.update`   | `office-only`                   | FR-001, FR-002         |
| `listFoundationPolicies`   | GET /consolidation/policies                       | `consolidation.policies.read`    | —                               | FR-010, FR-013         |
| `createFoundationPolicy`   | POST /consolidation/policies                      | `consolidation.policies.create`  | `office-only`                   | FR-010                 |
| `updateFoundationPolicy`   | PUT /consolidation/policies/{policyId}            | `consolidation.policies.create`  | `office-only`, `policy-issued`  | FR-010                 |
| `issueFoundationPolicy`    | POST /consolidation/policies/{policyId}/issue     | `consolidation.policies.publish` | `office-only`, `policy-issued`  | FR-011                 |
| `withdrawFoundationPolicy` | POST /consolidation/policies/{policyId}/withdraw  | `consolidation.policies.publish` | `office-only`, `policy-closed`  | FR-014                 |
| `confirmFoundationPolicy`  | POST /consolidation/policies/{policyId}/confirm   | `consolidation.policies.confirm` | `policy-closed`                 | FR-012                 |
| `listFoundationAudits`     | GET /consolidation/audits                         | `consolidation.audit.read`       | —                               | FR-020, FR-024         |
| `getFoundationAudit`       | GET /consolidation/audits/{auditId}               | `consolidation.audit.read`       | —                               | FR-021, FR-024         |
| `createFoundationAudit`    | POST /consolidation/audits                        | `consolidation.audit.create`     | `office-only`                   | FR-020                 |
| `updateFoundationAudit`    | PUT /consolidation/audits/{auditId}               | `consolidation.audit.create`     | `office-only`, `audit-closed`   | FR-020                 |
| `closeFoundationAudit`     | POST /consolidation/audits/{auditId}/close        | `consolidation.audit.create`     | `findings-open`, `audit-closed` | FR-023                 |
| `createAuditFinding`       | POST /consolidation/audits/{auditId}/findings     | `consolidation.audit.create`     | `audit-closed`                  | FR-021                 |
| `updateAuditFinding`       | PUT /consolidation/findings/{findingId}           | `consolidation.audit.create`     | `finding-moved`                 | FR-021                 |
| `sendAuditFinding`         | POST /consolidation/findings/{findingId}/send     | `consolidation.audit.create`     | `finding-moved`                 | FR-021                 |
| `answerAuditFinding`       | POST /consolidation/findings/{findingId}/answer   | `consolidation.audit.answer`     | `finding-moved`                 | FR-022                 |
| `decideAuditFinding`       | POST /consolidation/findings/{findingId}/decide   | `consolidation.audit.create`     | `finding-moved`                 | FR-022                 |
| `withdrawAuditFinding`     | POST /consolidation/findings/{findingId}/withdraw | `consolidation.audit.create`     | `finding-moved`                 | FR-026                 |
| `getFoundationGovernance`  | GET /consolidation/foundation/governance          | `consolidation.governance.read`  | —                               | FR-003, FR-013, FR-025 |

The office is run by its `principal` and `operator`; only its `principal` issues a policy. At a school the `principal` confirms and answers,
and the `treasurer` and `operator` read audits. Every staff role reads policies. The board
holds the three read permissions too, so that a page has one permission for everyone who opens it.

## Data

Five tables, all owned by the office through `unit_id`: `foundation_profile` (one row), `policy`, `policy_unit` (one row for each unit it went
to, with its confirmation), `audit`, `finding`. Row-level security shows a policy, an audit and a sent finding to the unit it concerns,
and lets that unit write only its confirmation and its answer. A trigger keeps the text of an issued policy and a sent finding. The profile names the people in the deed of the foundation; it is not
shown to schools. No table names a pupil.

## Threat model

| Risk                                             | Control                                                                             |
| ------------------------------------------------ | ----------------------------------------------------------------------------------- |
| A school reads a finding about another school    | Row-level security on both units, tested with a third unit                          |
| A school sees a finding before it is sent        | The policy of the table leaves drafts out for the school, whatever the query asks   |
| A school marks its own finding as fixed          | Its update may only set `answered`, enforced by row-level security                  |
| A principal of a school issues a foundation rule | The service checks that the unit is the office; the tables take the office as owner |
| A finding names a child                          | The form says not to; the audit log and errors never carry the text                 |

## Acceptance Criteria

- AC-001 (FR-001 to FR-003, BR-001): the office saves the profile twice, the second time on an old version; a school is refused.
- AC-002 (FR-010 to FR-014, BR-002, BR-003): a policy is drafted, issued to one of two schools, confirmed once, withdrawn; the other
  school never finds it.
- AC-003 (FR-020 to FR-025, BR-002, BR-004): a finding is drafted, sent, answered, returned, answered again and accepted, and the audit
  closes only then; a third unit finds nothing and the school does not see the draft.
- AC-004 (BR-004): property test over random steps by both sides: a school never reaches `accepted`, and an audit never closes over an
  open finding.
- AC-005 (UX-001 to UX-003): the office, a principal and the board walk through a policy and a finding on the real API at 360 px and
  1280 px.

## Rollout

Flag `consolidation.governance`, off for every real unit.

## Open Questions

- [NON-BLOCKING] For Fariz: may the treasurer of a school answer a finding about cash? Built as no: the principal answers.
- [NON-BLOCKING] For Fariz: how long are findings kept? Kept until a retention schedule exists.

## Changes

- 2026-12-25: First version.
- 2026-12-25: BR-002 also limits the board. Closing an audit waits for a finding that is being written (FR-023).

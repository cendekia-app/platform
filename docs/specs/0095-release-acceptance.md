# 0095. Release acceptance

Status: Adopted for build under Fariz's delegation, 2026-12-26; awaiting his review
Owner: Fariz
Lane: 3
Release: v1.0.0
Epics: EP-72
Modules: all
Depends on: 0024, 0028, 0030, 0033, 0050, 0058
Updated: 2026-12-26

## Objective

Follow one pupil across the offices of a school. Check that each office works with the same record, including when a
bill remains unpaid. Give Fariz the evidence needed to release a particular revision or hold it.

## Evidence and assumptions

- The [release brief](briefs/v1.0.0.md) calls for cross-module flows, full regression and an API freeze.
  Separate successful demonstrations can use different pupils and hide a broken handover.
- [0030](0030-scale-and-help-centre.md) specifies the school size, workload, sample counts and regional measurements.
  An in-process HTTP sample can show lost work and identify slow operations on this machine. It cannot measure a regional
  network, a cold cloud instance or the effect of busy neighbouring schools.
- [Semantic Versioning 2.0.0](https://semver.org/spec/v2.0.0.html) requires a declared public contract.
  [OWASP ASVS 5.0.0](https://github.com/OWASP/ASVS/tree/v5.0.0/5.0/en) supplies the control families below.
  Both read 26 December 2026. Chapter coverage alone cannot establish an assurance level.
- The synthetic pupil transfers into the final grade in December of the July 2026 to June 2027 school year. The three runs use SD, MI and SMK. A common subject and report test
  the handover. Religious studies and placements also have their own journeys.

## Non-Goals

No release, pricing decision, production data, real payment, school messages or external test traffic. No replacement
for client acceptance, privacy review, an audit, staging tests or the authority to enable a feature.

## Requirements

- FR-001: For each level create the school, two semesters, a final class and staff. Start without a pupil. The office
  admits one child through the counter, a principal approves selection and the office records acceptance and enrolment.
  Carry the returned pupil ID through the year. Failed or missing stages fail that run.
- FR-002: Verify the guardian from the admission record, record separate fee and portal decisions and let the guardian
  accept an invitation. Enrol the same pupil in both semesters. Two different console accounts record and approve fee authority.
  The treasurer creates a plan, a principal publishes it and the treasurer bills the class once. Leave that invoice open.
- FR-003: The teacher records attendance on a school day and submits a subject result. The homeroom teacher finishes
  the report. The principal publishes it. Verify the pupil, date, issued revision and the family's copy. The office records graduation,
  the principal locks the year and the original pupil is a graduate.
- FR-004: Load one school with 1,000 pupils in 40 classes of 25 and 60 staff. Use up to 20 concurrent desks. Each
  teacher reads their register five times, submits it and repeats that submission with the same key. Reconcile receipts,
  40 revisions and 1,000 marks. At the same desks record a synthetic Rp5,000 per pupil, repeat each class deposit,
  print receipts and hand over the cash. A treasurer counts each handover separately and locks the day's close.
  Reconcile all balances. Time each call including the in-process client. Keep errors in the results.
- FR-005: Record the candidate revision, contract inventory, generated changes, verification commands, outcomes and
  approval gaps together. Each owner must review every changed contract and its callers before the freeze.
- FR-006: Apply the regression and control checklists below to the same candidate. Record missing evidence explicitly.

## Business Rules

- BR-001: Use the deployed role boundaries and the actual API for business transitions. Set up fixtures and inspect
  outcomes with the database owner only in the isolated test database. Never use administrative reads to finish a step.
- BR-002: A bill cannot block reporting or graduation. No account may approve its own request. Leave capabilities
  requiring an outside decision off. Only Fariz can approve a release.
- BR-003: Approve only the tested revision. A change after a run invalidates affected results. A failure, missing
  required evidence or an unresolved decision affecting release keeps the candidate on hold.

## Quality Requirements

- NFR-001: Report counts, failures, wall time and nearest-rank p50, p95 and p99 per operation. Record machine, worker
  count, data shape, competing work and excluded time. Never extrapolate throughput to a production fleet.
- NFR-002: For release, run every 0030 profile under its specified conditions and budgets. Include retries, job queues,
  overload, recovery and a quiet control unit. Record timeouts and unexpected throttles as failures.
- NFR-003: Keep evidence synthetic. Use counts, route templates and test names in reports. Exclude pupil details,
  identifiers, response bodies, access material and signed links.

## User Experience

- UX-001: The operator can follow one child from the intake to the class list without entering the child twice.
- UX-002: The treasurer sees one outstanding bill. Teachers see the relevant class. The family can receive the issued
  report despite the balance. The principal sees the year-end warnings before deciding.
- UX-003: Retain browser evidence at 360 and 1280 px for each role and stage. Verify keyboard, visible focus, status,
  refusal, empty and retry states. Distinguish linked API evidence from separate browser journeys.

## Contract

No new operations. Freeze **every** module's generated OpenAPI document at the accepted revision. Keep the commit and
each document's SHA-256 with a row for every verb and full path. Preserve the operation ID, parameters and location,
scope, permission, public marker, security, headers, bodies, required and nullable fields, formats, units, limits, enum
semantics, sort and paging, file types, success and problem responses, version checks, replay behaviour and side effects.
Review additions against existing consumers, including exhaustively handled enums. Never edit generated output.
A compatible fix can be a patch, compatible new functionality a minor version. Breaking changes require a major version,
a migration plan and approval. Within v1 apply 0058 BR-006 to all partner reads.

| Boundary           | Items to freeze                                                                                                                                                                                                                                      |
| ------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| School and console | Every operation under each module server URL, including unit, foundation, account, child and provider paths. Check each permission against the role matrix.                                                                                          |
| No staff session   | Admission pages, submission and applicant actions, invitation inspection, published plans, site and photo reads, partner reads and the inbound provider callback. Preserve each one's own proof. Global scope alone does not indicate public access. |
| Common conventions | Preserve the applicable session, unit and child selection, API key, version, request key, retry and cache headers for each operation. Never infer access from a missing extension.                                                                   |
| Jobs and downloads | Preserve job states, delivery, expiry, media types and the effect of retrying after an unknown outcome.                                                                                                                                              |
| Outbound           | Preserve the 0058 events, envelope, field omission, authentication headers, acknowledgement, retry and stop rules.                                                                                                                                   |

Partner reads are GET under `/api/v1/integration/open` with `X-API-Key`. A key selects exactly one school.
The class ID is a UUID. Periods use inclusive `from` and `to` dates up to 366 days apart. Lists hold at most
500 entries except the calendar, which allows 367 days. Live and sample keys remain distinct.

| Path                                    | Grant      | Meaning to preserve                                                                                      |
| --------------------------------------- | ---------- | -------------------------------------------------------------------------------------------------------- |
| `/school`                               | classes    | id, name, level, npsn, timeZone, schoolYear, semester. Preserve empty values and zero between semesters. |
| `/class-groups`                         | classes    | items with id, name and grade for this school year                                                       |
| `/school-days`                          | classes    | confirmed and days in the period                                                                         |
| `/class-groups/{classGroupId}/students` | students   | items with id, name, nis and status today                                                                |
| `/class-groups/{classGroupId}/absences` | attendance | items with studentId, sick, excused, unexcused and complete for the period                               |

Preserve the per-minute limits in 0058 NFR-002. Keep `student.created`, `student.status_changed`,
`student.class_changed` and `webhook.test`. Preserve `id`, `type`, `createdAt`, `data`, the
`webhook-id`, `webhook-timestamp` and `webhook-signature` headers and the payload rules in 0058 FR-008.
Deduplicate by delivery ID, expect no ordering and preserve the 2xx deadline and backoff in FR-009.

### Error examples to retain

| Code                | Status | Title                                                    | Source |
| ------------------- | ------ | -------------------------------------------------------- | ------ |
| `online-closed`     | 409    | Gelombang ini tidak menerima pendaftaran online saat ini | 0039   |
| `report-incomplete` | 422    | Rapor belum lengkap                                      | 0033   |
| `key-invalid`       | 401    | Kunci API tidak berlaku                                  | 0058   |
| `key-lacks-data`    | 403    | Kunci API ini tidak mencakup data yang diminta           | 0058   |

## Data

No new persisted school data. Each test uses a disposable PostgreSQL database, synthetic accounts and local
stand-ins. Record elapsed durations from the host clock separately from school dates on the injected clock.

## Regression plan

From `apps/backend` run the linked year and the local sample separately from the browser suite.

```sh
CDK_LIVE=test go test -count=1 -tags=e2e -parallel=20 -run '^(TestLivePupilYear|TestLiveSchoolDay)$' -v ./tests/live
```

1. Identify the merge commit, pinned tools and clean generated tree. Apply all migrations to new and upgrade fixtures.
   Compare each module contract and its generated clients with the last accepted version. Check feature flags, prices,
   entitlements, lapsed agreements and inclusion in the school copy for every capability in the roadmap.
2. Run format, lint, type, module and dependency checks, unit, property and contract suites, builds and all real
   PostgreSQL integration and backend end-to-end tests with the race detector. Include time zones, rollover, last seats,
   retries, concurrent writers, reversal approvals and balanced exact-rupiah records. Reconcile the exported copy.
3. Run web, admin, site and shared package tests and builds. Exercise the full browser suite on the real stack and the
   script-free site. Check start, completion, denial, stale and offline recovery at both widths for operator, teacher,
   principal, treasurer, guardian, pupil, foundation and console. Include print, accessibility and supported devices.
4. Run the linked year, school-day sample, full 0030 workload and the checklist below. Verify provider stand-ins,
   queue retries, audit and log handling, backup restoration and rollback. Record any untested deployment step.
5. Attach results by revision to the release review. Triage failures, repair with a failing test, repeat affected checks
   and refresh the final suite on the combined build. Require owner sign-off on external, legal and privacy decisions.

## Threats and ASVS evidence checklist

| ASVS 5.0.0 | Check                                                                         | Evidence to collect                                                                                                                        |
| ---------- | ----------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------ |
| V1–V2      | Treat text as data and enforce rules under retries and concurrency            | Site escaping tests, TestOnlineLastDraft, TestRollingIntakeRespectsPlaces and TestCoopShopRetries                                          |
| V3–V4      | Verify browser controls, route policy, input bounds and uniform errors        | Browser, header and accessibility checks, TestPublicOperations and TestEveryOperationDeclaresAPermission                                   |
| V5         | Check media type, size, consent, storage and withdrawal                       | TestOnlinePhotos, TestSchoolSitePhotos and published copy removal evidence                                                                 |
| V6–V10     | Verify identity, session lifecycle, tokens, federation and resource ownership | Provider configuration review, expiry and logout checks, TestApplicantRoleSeesOneForm, TestAKeyReadsItsOwnSchool and the permission matrix |
| V11–V12    | Check established key management, secure transport and rotation procedures    | Owner's configuration, TLS and rotation records without secrets                                                                            |
| V13–V14    | Check defaults, scope, minimisation, retirement and exports                   | Activation and off-state tests, TestBiodataStaysInItsUnit, TestSchoolSiteAsksTheGuardian, school copy and retention records                |
| V15–V16    | Check module boundaries, audit and safe error reporting                       | modcheck, TestOnlineFormReturnsACode, report isolation tests and review of operational telemetry                                           |
| V17        | Determine whether real-time peer communication is in scope                    | Inventory client and provider capabilities before marking this chapter inapplicable                                                        |

## Acceptance criteria

- AC-001 (FR-001–003, BR-001–002): TestLivePupilYear completes the same pupil's year in SD, MI and SMK on the
  live handlers and PostgreSQL. Retain separate browser evidence under UX-003.
- AC-002 (FR-004, NFR-001): TestLiveSchoolDay runs with 20 parallel desks, records the expected totals and reports
  timings. A replay must return the original receipt. Each pupil has Rp5,000, each desk has zero and the safe
  has Rp5,000,000, with no difference at close.
- AC-003 (FR-005): the inventory covers every generated operation exactly once. Owners review the semantic diff,
  including non-HTTP delivery behaviour, and sign off the intended compatibility level.
- AC-004 (FR-006, NFR-003): each control has evidence or an explicit gap and owner. No result claims certification.
- AC-005 (FR-006, BR-003, NFR-002): the complete regression plan and 0030 profiles pass on the release candidate.
  Unavailable checks remain open and visible to Fariz.

# 0002. Pilot platform: delivery, operations and service levels

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.1.0
Epics: EP-01, EP-10
Modules: infra, kernel (server, db, tenancy, event, value), billing (support log), apps/frontend/admin, apps/frontend/web (footer)
Depends on: none (built first: the kernel, the delivery pipeline, the scheduled jobs and the console scope that every other spec builds on)
Integrates with: 0003 (MFA for `console_staff`), 0004 (console foundation operations), 0005 (`console_staff` role, permission matrix), 0006 (module activation), 0008 (completeness counts), 0009 (incident register, breach notice record), 0015 (`incident_notice` template), 0016 (monthly report content)
Updated: 2026-12-07

## Summary for approval

- **Decides:** one backend image is built per commit and promoted by digest through three branches: a merge to
  `develop` deploys development, a merge to `staging` (a release pull request) deploys staging, and a tag on a merge to
  `main` deploys production after Fariz approves it. Every deploy migrates before traffic, smoke tests a revision at 0%
  and rolls traffic back on failure. Production has exactly three scheduled jobs: `reconcile` at 00:30, `backup` at
  01:00 and `restore-drill` at 02:00 on the 2nd of each month (Asia/Jakarta); every other periodic task in any spec
  is a registered step of `reconcile`, a delayed worker task or a check on read. Alerts cover downtime, errors, missed
  jobs, missing backups, quota and a breach notice due within 24 hours. Cendekia staff run a console that reads no
  school's personal data, and log support contacts without personal data. Working days come from a yearly table.
- **Leaves to later releases:** a public status page and help centre and peak-day load tests (0030, v0.5.0); the
  monthly report's content (0016); support access to personal data (0005, v0.3.0); the self-serve deployment
  clearance (0017, v0.3.0, under Later-release module contracts).
- **Assumed defaults a reviewer may strike:** OQ-1 GitHub Free with an approver-checked production job; OQ-2 email
  plus the Grafana app for on-call; OQ-3 a 4-hour recovery time; OQ-4 a 60-working-minute first response; OQ-5 the
  monthly report by the 5th working day; OQ-6 the browsers in NFR-010; OQ-7 15% of Actions minutes for deploys; OQ-8
  support tickets kept to contract end plus 1 year; OQ-9 no object lock on backups in the Pilot; OQ-10 maintenance
  counts as downtime.
- **Risks:** on the Free plan the production approval is a workflow check, not a GitHub-enforced review; Fariz is the
  only on-call engineer and approver; the three free scheduler slots are all used, so new periodic work must fit
  `reconcile`; the backup private key exists in only two places.
- **Release split:** every story is v0.1.0.

## Objective

Cendekia ships the same tested build through `develop`, `staging` and `main` to development, staging and production,
with one decision for production (an approved, tagged merge to `main`), and runs it within the service levels the Pilot contract promises: 99% monthly availability, a daily
encrypted backup with a restore drill that passes every month, breach notice to the foundation within 24 hours,
support on working days 08.00–16.00 WIB, a monthly usage report, and an accessible Indonesian interface. Cendekia staff
onboard a foundation from a console without database access and without reading any school's personal data. Success
is observable: every production deploy in the Pilot comes from a tag with passing smoke tests, the monthly
availability figure is at least 99.00%, every month has a passing restore drill record, and no console request returns
a student's, guardian's or staff member's personal data.

This spec replaces the earlier "Core platform for the Pilot". Its requirements R1–R16 moved to the specs that own
them; R17–R23 stay here.

| Old requirement | Topic                                                   | Now in                                                                                                               |
| --------------- | ------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| R1              | Sign-in with email or phone, MFA                        | [0003 Identity and sign-in](0003-identity-and-sign-in.md)                                                            |
| R2–R3           | Built-in roles per unit, homeroom and board scope       | [0005 Roles and permissions](0005-roles-and-permissions.md)                                                          |
| R4              | Invitations and resets by email                         | [0003](0003-identity-and-sign-in.md) (delivery in [0015](0015-notifications.md))                                     |
| R5              | Foundation, units, school years, semesters, classes     | [0007 School structure and people](0007-school-structure-and-people.md) and [0004](0004-organisation-and-tenancy.md) |
| R6              | Institution profile, letterhead, officials              | [0004 Organisation and tenancy](0004-organisation-and-tenancy.md)                                                    |
| R7–R9           | Students, transfers, guardians, staff                   | [0007](0007-school-structure-and-people.md)                                                                          |
| R10             | Import and export                                       | [0008 Import and export](0008-import-and-export.md)                                                                  |
| R11             | Numbering formats and custom fields                     | [0010 Settings and numbering](0010-settings-and-numbering.md)                                                        |
| R12             | Student search                                          | [0007](0007-school-structure-and-people.md)                                                                          |
| R13             | Append-only activity log, sensitive reads               | [0009 Audit and privacy](0009-audit-and-privacy.md)                                                                  |
| R14             | Entitlement and student quota                           | [0006 Entitlement and feature flags](0006-entitlement-and-feature-flags.md)                                          |
| R15             | Privacy policy, consent, data subject requests, notices | [0009](0009-audit-and-privacy.md)                                                                                    |
| R16             | Regional check before go-live                           | [0001 Student savings](0001-student-savings.md) (EP-18)                                                              |
| R17–R23         | Service levels                                          | This spec (NFR-001 to NFR-013)                                                                                       |

## Evidence and assumptions

- Evidence: the contract's service levels are 99% monthly availability, a daily encrypted backup with a monthly
  restore drill, encryption in transit, role-based access, unit isolation, breach notice within 24 hours, support on
  working days 08.00–16.00 WIB with a monthly usage report, and an Indonesian accessible UI (old 0002/R17–R23; Pilot
  contract revised 20 November 2026).
- Evidence: hosting is Cloud Run in `asia-southeast1`, Neon Postgres 18 in Singapore and Cloudflare R2 and static
  hosting ([ADR 0009](../adrs/0009-hosting.md)); one image with `/api`, `/worker` and `/job` binaries, `/health` never
  touches the database ([ADR 0010](../adrs/0010-deploy-units.md)); separate environments, one image promoted by digest
  ([ADR 0011](../adrs/0011-environments.md)); OpenTelemetry and Grafana Cloud only ([ADR 0012](../adrs/0012-observability.md)).
- Evidence: three long-lived branches: `develop` (default, every story pull request), `staging` and `main`; a release
  is a pull request from `develop` to `staging`, then from `staging` to `main`, tagged `vX.Y.Z` on `main`
  (CONTRIBUTING.md, ROADMAP Versioning, [ADR 0016](../adrs/0016-ci-and-dependencies.md)).
- Evidence: CI is one billed job, `ci`, run on ready pull requests and weekly; merges themselves are not re-checked;
  GitHub Free gives 2,000 minutes a month plus a USD 20 credit, and each job is billed in whole minutes
  ([ADR 0016](../adrs/0016-ci-and-dependencies.md), `.github/workflows/ci.yml`).
- Evidence: `infra/` is not applied yet; it has no Workload Identity Federation, Cloud Scheduler, Cloud Tasks,
  alerting or static frontend deploy (`infra/README.md`). The three scheduled jobs (`backup`, `reconcile`,
  `restore-drill`) exist as stubs returning "not built yet" (`apps/backend/cmd/job/scheduled.go`). `/health` and
  `/version` exist in `kernel/server/router.go`; the build sets `main.version` by `-ldflags` and the config reads
  `APP_VERSION`.
- Evidence: Cloud Scheduler is free for 3 jobs per billing account (`infra/README.md`), so the three scheduled jobs
  use the whole free quota.
- Evidence: Neon Free has no SLA and a 6-hour point-in-time window (`infra/variables.tf`, ADR 0009).
- Assumption: the GitHub organisation stays on the Free plan through the Pilot. If wrong: the production approval
  moves to a protected GitHub environment with a required reviewer (OQ-1); the workflow logic is unchanged.
- Assumption: the Pilot database stays under a few hundred megabytes, so a full dump and a full restore take
  minutes. If wrong: the restore drill's duration grows and the RTO in NFR-003 must be set from the measured drill.
- Assumption: Fariz is the only on-call engineer and the only production approver during the Pilot. If wrong: the
  approver list in BR-005 and the on-call rota in the incident runbook gain names.

## Non-Goals

- A public status page and a help centre: EP-23, v0.5.0 ([0030](README.md)).
- Load testing of the peak collection day: EP-37, v0.5.0 ([0030](README.md)).
- The content and generation of the monthly client report: [0016](0016-pilot-onboarding-and-proof.md) (EP-21). This
  spec only sets the duty to send it (NFR-007).
- The incident register's data model and the breach notice record: [0009](0009-audit-and-privacy.md) owns them (was
  0002/R15). This spec sets the 24-hour service level, the alerts and the runbook that use them.
- A support-access path that lets Cendekia staff read a unit's personal data with the unit's permission: a later
  story in [0005](0005-roles-and-permissions.md) for v0.3.0. In the Pilot the console has no general access to school personal records. Owner-approved console evidence and audit metadata are listed in Data.
- Foundation, institution and unit creation and module activation logic: owned by [0004](0004-organisation-and-tenancy.md)
  and [0006](0006-entitlement-and-feature-flags.md). The console only calls their console operations.
- Blue-green databases, multi-region failover, or a paid Neon plan.
- Continuous deployment to production without a human approval.

## Requirements

### Delivery pipeline (EP-01)

- FR-001: The deploy workflow shall, when a merge to `develop` changes the backend, image, web or admin areas, build one backend image tagged with the full commit SHA, push it to the development Artifact
  Registry, and deploy that digest and the development web and admin builds to `development`.
- FR-002: The deploy workflow shall build and deploy nothing, and finish in its first step, when a merge to `develop`
  changes only files outside the backend, image, web, admin and infra areas mapped by `.github/scripts/changes.sh`.
- FR-003: The deploy workflow shall, when a release pull request from `develop` is merged into `staging` with a title
  naming a version `vMAJOR.MINOR.PATCH` (SemVer 2.0.0, optional pre-release, no build metadata), deploy to `staging`
  the image digest built for the merged `develop` commit, building the image once only if none exists for it.
- FR-004: If a release pull request title names no valid SemVer version, or a pushed `v` tag is not valid SemVer or is
  not on a merge commit of `main`, then the deploy workflow shall fail in its first step with a message naming the
  version or tag and deploy nothing.
- FR-005: When a tag `vMAJOR.MINOR.PATCH` without a pre-release part is pushed on the merge commit of an approved
  release pull request from `staging` into `main`, and staging serves that version with passing smoke tests, the
  deploy workflow shall deploy the image digest staging serves to `production`.
- FR-006: If a release version has a pre-release part (`v0.2.0-rc.1`), then the deploy workflow shall deploy it to
  `staging` only and shall refuse a production deploy for it.
- FR-007: If the production tag is pushed by anyone off the approver list, or the release pull request into `main` was
  not approved by someone on it, then the production job shall refuse to run and deploy nothing; the same holds for a
  version whose staging smoke tests did not pass (BR-005).
- FR-008: When deploying to any environment, the deploy workflow shall run `/job migrate` from the new image as a Cloud
  Run Job before the new revision receives traffic.
- FR-009: If `/job migrate` fails, then the deploy workflow shall stop, leave the previously serving revision at 100%
  of traffic, and mark the run failed.
- FR-010: When migrations succeed, the deploy workflow shall create the new `api` revision with 0% traffic and a
  revision tag, run the smoke tests (FR-012) against the revision tag URL, and move 100% of traffic to it only when they
  pass.
- FR-011: If the smoke tests fail after traffic has moved, then the deploy workflow shall move 100% of traffic back to
  the previous revision in the same run and mark the run failed.
- FR-012: The smoke tests shall check that `GET /health` returns 200 with `status: ok` within 30 seconds of the
  revision becoming ready, that `GET /version` returns the expected `version` and `commit`, and that the web and admin
  entry pages return 200 and carry the expected version in a `meta name="cendekia-version"` tag.
- FR-013: When `GET /health` is called, the system shall return 200 with `{status, unit}` without opening a database
  connection.
- FR-014: When `GET /version` is called, the system shall return 200 with `{version, commit, unit}`, where `commit` is
  the commit SHA baked into the binary at build time and `version` is the environment's `APP_VERSION`: the release
  version in `staging` and the tag in `production`, and `dev-` followed by the 12-character commit SHA in
  `development` and `local`.
- FR-015: When the production deploy of a tag succeeds, the deploy workflow shall publish a GitHub Release for the tag
  with notes generated from `.github/release.yml` (grouped by kind label, Conventional Commit titles that carry the
  module scope) and mark it latest; a staging deploy publishes no release.
- FR-016: While a deploy to an environment is running, the deploy workflow shall queue any later deploy to the same
  environment until the first finishes, and shall never cancel a running production deploy.
- FR-017: When the web or admin app is deployed, the deploy workflow shall build it from the same commit as the backend
  image with that environment's `VITE_APP_ENV`, API URL, Clerk key and `VITE_APP_VERSION`, and publish it to the
  environment's Cloudflare static site; the admin site of every environment sits behind Cloudflare Access.
- FR-018: When a transaction that wrote outbox rows commits in the `api`, the kernel shall enqueue one relay task on
  `job.Queue` (Cloud Tasks in the cloud) named so that requests within the same 5-second window deduplicate, and the
  OIDC-protected internal endpoint `POST /internal/relay` shall drain undelivered events until none remain or 25
  seconds pass.
- FR-019: If outbox rows stay undelivered for 10 minutes, then the next relay task and the nightly job shall deliver them, and the nightly job shall emit the count of such rows as a metric.
- FR-033: The system shall run exactly three Cloud Scheduler jobs in production (Behaviour, Scheduled jobs). When a
  spec needs periodic work, it shall register a named step of `reconcile` (run at 00:30 Asia/Jakarta, in registration
  order), schedule a delayed `job.Queue` task, or check the condition when the data is read; no spec adds a fourth
  scheduler job.

### Operations baseline (EP-10)

- FR-020: When the clock reaches 01:00 Asia/Jakarta each day, Cloud Scheduler shall start `/job backup` in
  `production`, which shall take a full logical dump, encrypt it to the backup public key inside the job, upload the encrypted file and a JSON manifest (start and end time, size in bytes, SHA-256 of the
  encrypted file, Postgres version, goose version per module schema, row count per table) to the production backup
  bucket, and emit a success heartbeat metric.
- FR-021: If a backup fails, or no successful backup heartbeat has arrived by 03:00 Asia/Jakarta, then the system shall
  raise the `backup-missing` alert.
- FR-022: When the clock reaches 02:00 Asia/Jakarta on the 2nd day of each month, Cloud Scheduler shall start
  `/job restore-drill` in `production`, which shall download the latest backup, verify its SHA-256 against the
  manifest, decrypt it, restore it into a new scratch database in the production Neon project, run the ledger
  reconcile checks and compare row counts per table with the manifest, record the result and the duration from start
  to checks passed, and drop the scratch database.
- FR-023: If any restore drill step fails, then the job shall drop the scratch database, record the failed step, raise
  the `restore-drill-failed` alert, and the incident runbook shall open a major incident in the incident register
  (0009).
- FR-024: The backup bucket shall keep daily backups for 35 days and the backup of the 1st day of each month for 12
  months, deleted by R2 lifecycle rules, and the restore drill result manifests for 24 months.
- FR-025: The system shall run synthetic checks every 60 seconds from at least 2 probe locations against the
  production `api` `GET /health` and the production web entry page, and raise the `service-down` alert after 3
  consecutive failures from 2 locations.
- FR-026: The system shall raise the `error-rate` alert when more than 5% of production `api` responses in a 5-minute
  window are 5xx and the window has at least 20 requests.
- FR-027: If a scheduled job's success heartbeat is older than its schedule plus 2 hours, then the system shall raise
  the `job-missed` alert naming the job.
- FR-028: The system shall raise the `quota` alert when the nightly `reconcile` job finds Neon storage or compute use
  at or above 80% of the plan's quota.
- FR-029: The system shall route every alert to the on-call contact points in Grafana Cloud, and every alert rule
  shall link to the runbook that handles it.
- FR-030: When Cendekia records awareness of a suspected breach, the incident runbook and register (0009) shall notify foundation contacts in writing through `incident_notice` (0015) within 24 elapsed hours and raise `breach-notice-due` at 20 hours if incomplete. When the controller records awareness of a personal-data protection failure, the runbook shall direct it to notify affected subjects and the statutory institution within 72 elapsed hours, record written evidence and escalate missing or late delivery separately.

- FR-031: When the service starts or incident responsibilities change, the release owner shall maintain tested runbooks for release, rollback, backup restore, monthly restore drills, incident response, statutory written notices and evidence, support intake and the alerts in FR-021–FR-030. The incident runbook shall name the controller and processor contacts, recipient verification, public notice decision and escalation for the two clocks.

- FR-032: Before real data enters a deployment or a new processing route is enabled, the release owner shall record the controller, processor, public or private scope, any public commissioning, applicable PSE registration and its responsible party, approved storage and processing locations, and each destination and subprocessor including backups, identity, messaging and support access. For overseas routes, the controller shall record the applicable transfer basis in art. 56 order (equivalent protection, binding safeguards, then consent if the preceding conditions cannot be met) and retain the proof. Public-scope overseas processing requires a documented authorised exception. The controller and Cendekia shall each name who determines DPO applicability and record the decision for their own operations. Pending or refused classification, registration, transfer basis or DPO determination shall block that use.

### Console (EP-10, ST-10.4)

- FR-040: When someone opens the admin console, the system shall require a Cloudflare Access session, a Clerk session
  from the environment's Clerk instance with MFA completed, and the `console_staff` role (0005), and shall show nothing
  but the sign-in screen until all three hold.
- FR-041: When a console staff member opens the tenant list, the console shall list foundations with their units,
  active modules, student quota and module status from the console operations of 0004 and 0006.
- FR-042: When a console staff member creates a foundation with its institutions and units, the console shall call
  0004's console operations and show the created records.
- FR-043: The console shall, when a console staff member activates or deactivates a module or changes a foundation's
  student quota, call 0006's console operations and show the new state.
- FR-044: When a console staff member records a support contact, the system shall store a support ticket with the
  foundation, optional unit, channel, category, reporter role, a summary without personal data, received time, and
  status `open`.
- FR-045: The system shall, when a console staff member records the first response, resolves or reopens a support
  ticket, store the time and actor and move the ticket to the matching state (Behaviour, support ticket).
- FR-046: When a console request runs, the kernel shall run its queries in console scope, which sets no current unit
  and no readable units, so that every tenant table's row-level security returns no rows to it.
- FR-047: If a caller lacks the role or membership an operation needs, then the system shall refuse it and return no
  data: `403 forbidden` for a console operation without `console_staff`, `403 no-membership` for a tenant operation
  without a membership in the unit.

### User experience

- UX-001: The web and admin apps show the running version in the footer as "Versi v0.2.0" (or "Versi dev-…" outside
  staging and production), readable by screen readers, and the same value in `meta name="cendekia-version"`.
- UX-002: The console tenant list has a loading state, an empty state "Belum ada yayasan. Tambahkan yayasan pertama.",
  and an error state "Data tidak dapat dimuat. Coba lagi." with a retry button.
- UX-003: The support ticket form shows, above the summary field, "Jangan tulis nama, NISN, NIK, nomor HP atau email.
  Catat peran pelapor saja." and refuses a summary that matches an email, an Indonesian phone number or a 10- or
  16-digit number with "Ringkasan tidak boleh berisi data pribadi."
- UX-004: Every console screen works with a keyboard alone and at 360 px width, and all its copy is Indonesian.

## Business Rules

- BR-001: One backend image is built per commit and promoted by digest from development to staging to production; no
  later environment rebuilds it ([ADR 0011](../adrs/0011-environments.md)).
- BR-002: Production data is never copied to development or staging. The restore drill restores only into a scratch
  database inside the production Neon project and drops it afterwards.
- BR-003: Every migration released in version N works with the code of version N−1, because the old revision keeps
  serving while and after it runs. A destructive step (drop, rename, tighten a constraint) ships at least one release
  after the release that stopped using the old shape (expand, then contract).
- BR-004: GitHub Actions holds no long-lived cloud key. It authenticates to Google Cloud with Workload Identity
  Federation; the production provider trusts only tag refs of `cendekia-app/platform` running the production job.
  Cloudflare and Neon tokens for deploys are scoped to one environment and stored as GitHub environment secrets.
- BR-005: Only Fariz approves a production deploy during the Pilot; the approver list is a repository variable read
  by the production job, changed only by a reviewed pull request.
- BR-006: A backup is encrypted inside the backup job before it is written anywhere; no plaintext dump is stored on
  disk outside the job's memory-backed temporary directory or uploaded. The backup private key exists in two places:
  production Secret Manager, readable only by the restore-drill job's service account, and Fariz's offline password
  manager.
- BR-007: In the Pilot, console staff read no student, guardian or staff personal data of any school. The console sees
  organisation records (foundation, institution and unit names, NPSN or NSM), entitlement records, aggregate counts and
  its own support records.
- BR-008: Support tickets hold no personal data of students, guardians or staff: no names, national identifiers, phone
  numbers or emails. The reporter is recorded by role only.
- BR-009: A working day is Monday to Friday in Asia/Jakarta, excluding the national public holidays and joint leave
  days (cuti bersama) of that year as published by the government, kept as a yearly table in `kernel/value` and
  updated by pull request before each year starts.
- BR-010: Every write in a console operation records an audit entry through the `audit` contract (0009) with the
  console staff member as actor, in the same transaction.

## Quality Requirements

- NFR-001: Availability: at least 99.00% per calendar month in production (set by: Pilot contract, was 0002/R17). A
  minute counts as down when the `/health` synthetic check fails from 2 locations, or when more than 50% of `api`
  responses in that minute are 5xx with at least 5 requests. The figure is computed in Grafana and kept as uptime
  history for at least 24 months.
- NFR-002: Recovery point: at most 24 hours of data lost from a full backup, and at most 6 hours within Neon's
  point-in-time window (set by: Pilot contract daily backup, was 0002/R18; Neon window from `infra/variables.tf`).
- NFR-003: Recovery time from a full backup: threshold: unset (OQ-3). Every restore drill records its measured
  duration as evidence.
- NFR-004: Restore drill: 1 passing drill per calendar month (set by: Pilot contract, was 0002/R18).
- NFR-005: Breach notice: the foundation is notified within 24 hours of Cendekia becoming aware of a personal data
  breach (set by: Pilot contract, was 0002/R21).
- NFR-006: Support hours: WhatsApp and email answered on working days (BR-009) 08.00–16.00 WIB (set by: Pilot contract,
  was 0002/R22). First-response target within support hours: threshold: unset (OQ-4).
- NFR-007: Monthly usage report: 1 report per calendar month sent to the foundation (set by: Pilot contract, was
  0002/R22). Deadline within the following month: threshold: unset (OQ-5). Content: 0016.
- NFR-008: Accessibility: WCAG 2.2 level AA on every Pilot screen of the web and admin apps (set by: ROADMAP
  cross-cutting track; was 0002/R23 "basic WCAG"), checked by 0 serious or critical violations per screen in
  the automated accessibility check of the end-to-end suite.
- NFR-009: Language: 100% of user-facing strings in the web and admin apps come from the Indonesian message catalogue
  of `@cendekia/i18n` (set by: Pilot contract, was 0002/R23).
- NFR-010: Browsers: the latest 2 major versions of Chrome for Android and of Chrome and Edge on desktop (set by: this
  spec as the default for "browsers staff already use", was 0002/R23; OQ-6).
- NFR-011: Encryption in transit: TLS 1.2 or later on every public endpoint, HSTS with max-age of at least 31,536,000
  seconds on web and API domains, TLS to Neon with certificate verification (set by: Pilot contract, was 0002/R19).
- NFR-012: Access control: 100% of `/api/v1` operations declare exactly one permission, proved by the generated role ×
  operation test of 0005 (set by: Pilot contract, was 0002/R19).
- NFR-013: Unit isolation: 100% of tenant tables have a passing isolation test, and the backend integration tests run on
  every pull request that touches the backend area (set by: Pilot contract, was 0002/R20; mechanism in 0004).
- NFR-014: CI cost: a development deploy run bills at most 6 minutes, a staging or production deploy job at most 8
  minutes, and all deploy runs together at most 300 billed minutes a month, 15% of the 2,000 included minutes (set by:
  ADR 0016 budget; the share is this spec's proposal, OQ-7).
- NFR-015: Release lead time: at most 15 minutes from pushing a tag to staging serving it, and at most 10 minutes from
  production approval to production serving it (set by: this spec, so a Friday release fits the sprint demo).
- NFR-016: Detection: the `service-down` alert fires within 5 minutes of production becoming unreachable (set by: the
  3 × 60-second check rule in FR-025).
- NFR-017: Hosting cost: production, staging and development together stay within the USD 10 monthly Google Cloud
  credit, with Neon, Cloudflare and Grafana on free plans (set by: Fariz, GCP infra budget).

## Contract

Written to [the conventions](conventions.md#how-a-spec-writes-its-contract).

### Operations (root, served by `kernel/server`, no authentication)

These two paths sit outside `/api/v1`, are not Huma operations and are not in any module's `openapi.yaml`; the
contract test calls them directly.

| Operation    | Method and path | Permission          | Idempotency | Success | Errors (codes) | Covers         |
| ------------ | --------------- | ------------------- | ----------- | ------- | -------------- | -------------- |
| `getHealth`  | `GET /health`   | none (public probe) | —           | 200     | —              | FR-013, FR-012 |
| `getVersion` | `GET /version`  | none (public probe) | —           | 200     | —              | FR-014, FR-012 |

`POST /internal/relay` (FR-018) is not public: Cloud Run accepts it only with a Google-signed OIDC token for the
Cloud Tasks service account, checked by middleware; it is not in `openapi.yaml`.

### Operations (`billing`, console)

| Operation              | Method and path                                    | Permission                      | Idempotency | Success | Errors (codes)                                                          | Covers                 |
| ---------------------- | -------------------------------------------------- | ------------------------------- | ----------- | ------- | ----------------------------------------------------------------------- | ---------------------- |
| `listSupportTickets`   | `GET /console/support-tickets`                     | `billing.support_ticket.read`   | —           | 200     | —                                                                       | FR-044, FR-047         |
| `createSupportTicket`  | `POST /console/support-tickets`                    | `billing.support_ticket.create` | key         | 201     | `personal-data-in-summary`, `unit-not-in-foundation`                    | FR-044, BR-008, BR-010 |
| `getSupportTicket`     | `GET /console/support-tickets/{ticketId}`          | `billing.support_ticket.read`   | —           | 200     | —                                                                       | FR-044                 |
| `updateSupportTicket`  | `PATCH /console/support-tickets/{ticketId}`        | `billing.support_ticket.update` | If-Match    | 200     | `personal-data-in-summary`, `unit-not-in-foundation`, `ticket-resolved` | FR-045, BR-008         |
| `respondSupportTicket` | `POST /console/support-tickets/{ticketId}/respond` | `billing.support_ticket.update` | If-Match    | 200     | `already-responded`, `ticket-resolved`                                  | FR-045, NFR-006        |
| `resolveSupportTicket` | `POST /console/support-tickets/{ticketId}/resolve` | `billing.support_ticket.update` | If-Match    | 200     | `ticket-resolved`                                                       | FR-045                 |
| `reopenSupportTicket`  | `POST /console/support-tickets/{ticketId}/reopen`  | `billing.support_ticket.update` | If-Match    | 200     | `ticket-open`                                                           | FR-045                 |

All `billing` console operations: role `console_staff` only, console scope (FR-046), no `X-Unit-ID`, audited with the
staff member as actor (BR-010). `billing` is a platform module and checks no entitlement. List order: `receivedAt`
descending, then `id` descending; default `limit` 50, maximum 200. Filters: `foundationId`, `status`, `receivedFrom`,
`receivedTo` (dates, inclusive, Asia/Jakarta).

### Schemas

```yaml
components:
  schemas:
    Health:
      type: object
      required: [status, unit]
      additionalProperties: false
      properties:
        status: { type: string, enum: [ok] }
        unit: { type: string, enum: [api, worker, job], description: Deploy unit that answered. }
    Version:
      type: object
      required: [version, commit, unit]
      additionalProperties: false
      properties:
        version:
          type: string
          maxLength: 64
          pattern: "^(v(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?|dev-[0-9a-f]{12})$"
          description: Release tag in staging and production; dev- plus 12 hex characters of the commit elsewhere.
        commit:
          {
            type: string,
            pattern: "^([0-9a-f]{40}|unknown)$",
            description: Commit SHA baked in at build time.,
          }
        unit: { type: string, enum: [api, worker, job] }
    SupportChannel:
      type: string
      enum: [whatsapp, email, phone, in_person]
    SupportCategory:
      type: string
      enum: [sign_in, data_import, savings_flow, report, bug, question, privacy, other]
    SupportTicketStatus:
      type: string
      enum: [open, responded, resolved]
    ReporterRole:
      type: string
      enum:
        [
          operator,
          treasurer,
          teller,
          homeroom_teacher,
          principal,
          foundation_board,
          guardian,
          other,
        ]
    SupportSummary:
      type: string
      minLength: 5
      maxLength: 500
      pattern: "^[^\\x00-\\x08\\x0B\\x0C\\x0E-\\x1F]*$"
      description: What was asked or reported, without personal data (BR-008).
    SupportTicket:
      type: object
      required:
        [
          id,
          foundationId,
          channel,
          category,
          reporterRole,
          summary,
          status,
          receivedAt,
          createdBy,
          version,
        ]
      additionalProperties: false
      properties:
        id: { type: string, format: uuid }
        foundationId: { type: string, format: uuid }
        unitId: { type: string, format: uuid }
        channel: { $ref: "#/components/schemas/SupportChannel" }
        category: { $ref: "#/components/schemas/SupportCategory" }
        reporterRole: { $ref: "#/components/schemas/ReporterRole" }
        summary: { $ref: "#/components/schemas/SupportSummary" }
        status: { $ref: "#/components/schemas/SupportTicketStatus" }
        incidentId:
          {
            type: string,
            format: uuid,
            description: Incident in the 0009 register this contact belongs to.,
          }
        receivedAt: { type: string, format: date-time }
        respondedAt: { type: string, format: date-time }
        resolvedAt: { type: string, format: date-time }
        firstResponseWorkingMinutes:
          type: integer
          format: int32
          minimum: 0
          description: Minutes inside support hours between receivedAt and respondedAt (BR-009, NFR-006).
        createdBy: { type: string, format: uuid, description: Console staff member. }
        version: { type: integer, format: int32, minimum: 1 }
    CreateSupportTicketRequest:
      type: object
      required: [foundationId, channel, category, reporterRole, summary, receivedAt]
      additionalProperties: false
      properties:
        foundationId: { type: string, format: uuid }
        unitId: { type: string, format: uuid }
        channel: { $ref: "#/components/schemas/SupportChannel" }
        category: { $ref: "#/components/schemas/SupportCategory" }
        reporterRole: { $ref: "#/components/schemas/ReporterRole" }
        summary: { $ref: "#/components/schemas/SupportSummary" }
        incidentId: { type: string, format: uuid }
        receivedAt:
          type: string
          format: date-time
          description: When the contact arrived; not in the future and not more than 7 days ago.
    UpdateSupportTicketRequest:
      type: object
      minProperties: 1
      additionalProperties: false
      properties:
        unitId: { type: string, format: uuid }
        category: { $ref: "#/components/schemas/SupportCategory" }
        summary: { $ref: "#/components/schemas/SupportSummary" }
        incidentId: { type: string, format: uuid }
    RespondSupportTicketRequest:
      type: object
      required: [respondedAt]
      additionalProperties: false
      properties:
        respondedAt:
          {
            type: string,
            format: date-time,
            description: Not before receivedAt and not in the future.,
          }
    ResolveSupportTicketRequest:
      type: object
      required: [resolution]
      additionalProperties: false
      properties:
        resolution:
          type: string
          minLength: 5
          maxLength: 500
          pattern: "^[^\\x00-\\x08\\x0B\\x0C\\x0E-\\x1F]*$"
          description: What resolved it, without personal data.
    SupportTicketPage:
      type: object
      required: [items]
      additionalProperties: false
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/SupportTicket" } }
        nextCursor: { type: string, maxLength: 200 }
    BackupManifest:
      description: Written next to each backup in R2 (FR-020); not an HTTP schema, listed so the drill and the report agree.
      type: object
      required:
        [
          kind,
          startedAt,
          finishedAt,
          sizeBytes,
          sha256,
          postgresVersion,
          schemaVersions,
          rowCounts,
          imageDigest,
        ]
      properties:
        kind: { type: string, enum: [daily, monthly] }
        startedAt: { type: string, format: date-time }
        finishedAt: { type: string, format: date-time }
        sizeBytes: { type: integer, format: int64, minimum: 1 }
        sha256: { type: string, pattern: "^[0-9a-f]{64}$" }
        postgresVersion: { type: string, maxLength: 20 }
        schemaVersions:
          { type: object, additionalProperties: { type: integer, format: int64, minimum: 0 } }
        rowCounts:
          { type: object, additionalProperties: { type: integer, format: int64, minimum: 0 } }
        imageDigest: { type: string, pattern: "^sha256:[0-9a-f]{64}$" }
    RestoreDrillResult:
      description: Written to drills/YYYY-MM.json in the backup bucket (FR-022, FR-023).
      type: object
      required: [month, backupKey, startedAt, finishedAt, outcome, durationSeconds]
      properties:
        month: { type: string, pattern: "^[0-9]{4}-(0[1-9]|1[0-2])$" }
        backupKey: { type: string, maxLength: 200 }
        startedAt: { type: string, format: date-time }
        finishedAt: { type: string, format: date-time }
        outcome: { type: string, enum: [passed, failed] }
        failedStep:
          {
            type: string,
            enum: [download, checksum, decrypt, restore, reconcile, row_counts, cleanup],
          }
        durationSeconds: { type: integer, format: int32, minimum: 0 }
        reconcileDifferences: { type: integer, format: int32, minimum: 0 }
```

### Errors

| Code                       | Status | Title (shown to users)                          | When                                                                               |
| -------------------------- | ------ | ----------------------------------------------- | ---------------------------------------------------------------------------------- |
| `personal-data-in-summary` | 422    | Ringkasan tidak boleh berisi data pribadi       | Summary or resolution matches an email, a phone number or a 10- or 16-digit number |
| `unit-not-in-foundation`   | 422    | Satuan pendidikan bukan bagian dari yayasan ini | `unitId` does not belong to `foundationId` (checked through the org contract)      |
| `ticket-resolved`          | 409    | Tiket sudah selesai                             | Edit, respond or resolve on a `resolved` ticket                                    |
| `ticket-open`              | 409    | Tiket masih terbuka                             | Reopen on a ticket that is not `resolved`                                          |
| `already-responded`        | 409    | Tanggapan pertama sudah dicatat                 | Respond on a ticket that has `respondedAt`                                         |

`receivedAt` in the future or older than 7 days, and `respondedAt` before `receivedAt` or in the future, are
`422 validation-failed` with the field's location.

### Events

This spec publishes and consumes no domain events. It adds the cloud delivery path for every module's outbox
(FR-018, FR-019).

### Module contracts

Kernel additions (owned by this spec; other specs consume them):

```go
// kernel/tenancy: console scope. Set only after access has confirmed the console_staff role.
func WithConsole(ctx context.Context) context.Context
func IsConsole(ctx context.Context) bool

// The console pool uses a login mapped to cendekia_console, without BYPASSRLS or membership in cendekia_app.
// Module migrations grant only the access their console operations require.
// kernel/db: runs fn in one transaction on the dedicated cendekia_console pool, with app.console = 'on' and no app.unit_id or app.unit_ids,
// so tenant policies return nothing and console policies (tenancy.console_scope()) apply.
func InConsoleBatch(ctx context.Context, pool *pgxpool.Pool, fn func(ctx context.Context, tx pgx.Tx) error) error

// kernel/event: asks for one relay run after the current transaction commits (FR-018).
func RequestRelay(ctx context.Context, q job.Queue) error

// kernel/value: working days (BR-009).
func IsWorkingDay(d Date) bool
func WorkingDaysBetween(from, to Date) int32
func WorkingMinutesBetween(from, to time.Time, open, close time.Duration) int32 // support hours, Asia/Jakarta
```

`billing.DeploymentClearance(ctx context.Context, foundation org.FoundationID, unit org.UnitID) (value.ID, error)`
returns the current approved deployment-evidence version ID for the authorised console unit, or
`ErrDeploymentNotCleared`. Read the current evidence and its revision under a lock shared with readiness revocation before activation commits. No route exposes evidence
contents through this lookup.

Consumed:

- 0004: console operations to list foundations with units and to create a foundation with its institutions and units;
  `org.UnitsOfFoundation(ctx, FoundationID) ([]UnitInfo, error)` for `unit-not-in-foundation`.
- 0005: the `console_staff` role, the `billing.support_ticket.*` permissions in its matrix, and
  `access.Can(ctx, permission, target)`.
- 0006: console operations to activate and deactivate a module and to set the student quota.
- 0008: `importer.Completeness(ctx, unit org.UnitID) (importer.Completeness, error)` for each authorised unit in the console onboarding summary (0016).
- 0009: `audit.Record(ctx, tx, audit.Entry)`; the incident register with severity, awareness time, a breach flag and
  the time the foundation was notified.
- 0015: `notify.Enqueue(ctx, tx, notify.Message)` with template `incident_notice`.
- 0003: MFA enforced for `console_staff`.

### Later-release module contracts

These contracts are later releases and are not part of Pilot approval.

Each declaration applies starting with the indicated release and remains subject to that release’s activation and scope checks.

#### Release v0.3.0, for 0017

**Deployment clearance.** `SignupDeploymentClearance(ctx context.Context, controllerClass string, policyRevision int32) (SignupDeploymentApproval, error)`.
Return scoped approval ID, applicable hosting and purpose restrictions, transfer assessment revision, effective
days and state. The 0002 deployment evidence and signed reviewer exception are authoritative. Existing
`DeploymentClearance(ctx, foundation, unit)` remains the post-provisioned assisted scope. Public-scope processing
requires affirmative deployment classification and the approved hosting path.

#### Release v0.5.0, for 0030

**School-submitted support tickets.** 0030 extends this spec's `billing.support_ticket` instead of adding a second
ticket store. Additions, all optional on existing rows:

- `SupportChannel` gains `in_app`; `SupportTicketStatus` gains `closed` (a resolved `in_app` ticket the author closes,
  or that passes its seven-day reopen window). Console-logged tickets keep their current states.
- `SupportTicket` gains `source` (`console_log`, `school_app`), `code` (`BNT-` plus 12 characters), `topic`,
  `context`, `urgency` (`question`, `work_blocked`), `authorAccountId`, `firstResponseDueAt`, `firstResponseOverdue`
  and `closedAt`. `channel` is `in_app`, `reporterRole` is the author's role and `summary` is the first 500 characters
  of the first message, checked by the same rule (BR-008).
- A `support_message` thread table (encrypted, redactable after the retention period) and a `support_replay` table
  for idempotent replays, both in schema `billing`, and a tenant policy on `support_ticket` and `support_message`
  that lets the author read their own `in_app` tickets in the current unit.
- New operations, with names distinct from this spec's: tenant `listUnitSupportTickets`, `getUnitSupportTicket`,
  `submitUnitSupportTicket`, `replyToUnitSupportTicket`, `closeUnitSupportTicket`, `reopenUnitSupportTicket`
  (permissions `billing.unit_support_ticket.*`), and console `replySupportTicket` and `listSupportTicketMessages`
  (permissions `billing.support_ticket.update` and `billing.support_ticket.read`). The console keeps
  `listSupportTickets`, `getSupportTicket`, `resolveSupportTicket` and `reopenSupportTicket` for both sources.
- The first-response deadline is a delayed `job.Queue` task scheduled when the ticket commits; the
  `billing.support_tickets` step of `reconcile` repairs missing tasks and closes tickets past the reopen window.

## Data

Schema `billing`, migration `0001_support_ticket.sql` (created with `pnpm new:migration "add support ticket"
--module=billing`, then edited for the console policy). This is a Cendekia record about a client, not tenant data, so
it has no `unit_id DEFAULT tenancy.current_unit()`; it is readable and writable only in console scope.

```sql
-- kernel/tenancy migration (this spec): console scope flag.
CREATE FUNCTION tenancy.console_scope() RETURNS boolean
    LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT COALESCE(current_setting('app.console', true), '') = 'on' $$;

CREATE TABLE support_ticket (
    id              uuid PRIMARY KEY,
    foundation_id   uuid NOT NULL,
    unit_id         uuid,
    channel         text NOT NULL CHECK (channel IN ('whatsapp', 'email', 'phone', 'in_person')),
    category        text NOT NULL CHECK (category IN ('sign_in', 'data_import', 'savings_flow', 'report', 'bug',
                                                      'question', 'privacy', 'other')),
    reporter_role   text NOT NULL CHECK (reporter_role IN ('operator', 'treasurer', 'teller', 'homeroom_teacher',
                                                           'principal', 'foundation_board', 'guardian', 'other')),
    summary         text NOT NULL CHECK (length(summary) BETWEEN 5 AND 500),
    status          text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'responded', 'resolved')),
    incident_id     uuid,
    received_at     timestamptz NOT NULL,
    responded_at    timestamptz CHECK (responded_at IS NULL OR responded_at >= received_at),
    resolved_at     timestamptz CHECK (resolved_at IS NULL OR resolved_at >= received_at),
    resolution      text CHECK (resolution IS NULL OR length(resolution) BETWEEN 5 AND 500),
    created_by      uuid NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    version         integer NOT NULL DEFAULT 1 CHECK (version >= 1),
    CHECK ((status = 'resolved') = (resolved_at IS NOT NULL))
);
CREATE INDEX support_ticket_received_idx ON support_ticket (received_at DESC, id DESC);
CREATE INDEX support_ticket_foundation_idx ON support_ticket (foundation_id, received_at DESC, id DESC);
CREATE INDEX support_ticket_open_idx ON support_ticket (status) WHERE status <> 'resolved';

ALTER TABLE support_ticket ENABLE ROW LEVEL SECURITY;
ALTER TABLE support_ticket FORCE ROW LEVEL SECURITY;
CREATE POLICY support_ticket_console ON support_ticket
    TO cendekia_console USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
GRANT SELECT, INSERT, UPDATE ON support_ticket TO cendekia_console;

-- Idempotency keys for console creates, kept 7 days.
CREATE TABLE console_idempotency (
    key         text NOT NULL,
    actor       uuid NOT NULL,
    request_sha bytea NOT NULL,
    resource_id uuid NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (actor, key)
);
ALTER TABLE console_idempotency ENABLE ROW LEVEL SECURITY;
ALTER TABLE console_idempotency FORCE ROW LEVEL SECURITY;
CREATE POLICY console_idempotency_console ON console_idempotency
    TO cendekia_console USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
GRANT SELECT, INSERT, DELETE ON console_idempotency TO cendekia_console;
```

No `DELETE` grant on `support_ticket`. Keep tickets for the Pilot evaluation (OQ-8). Unit scope
returns no rows from the console tables and refuses inserts. Run the isolation test with the actual
`cendekia_console` role and no tenant unit. For tenant tables, require empty results or SQL privilege refusal except
for the following owner-approved reads:

| Console read exception                                                                 | Allowed rows                                                                                                                |
| -------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------- |
| `document.upload` (0004)                                                               | Console purposes `finance.regional_check` and `billing.activation_evidence` only                                            |
| `org.unit_identifier_history` (0004)                                                   | Console-only issuer history for authorised console organisation operations                                                  |
| `entitlement.activation` and `entitlement.quota_check` (0006)                          | Console entitlement rows under the owner’s role policy                                                                      |
| `audit.entry`, `audit.read_entry`, `audit.daily_digest` and `audit.chain_break` (0009) | Console audit metadata under the owner’s role policies. Entry and read-entry queries cannot select source IP or user agent. |
| `finance.regional_check` (0001)                                                        | Regional check rows for validated targets                                                                                   |
| `finance.pilot_usage_week` (0016)                                                      | Aggregate unit snapshots. Console writes are refused.                                                                       |

Seed positive and negative rows for each exception, including tenant-only uploads. Separately verify the owner’s
console-only or foundation-wide tables under their own policies. Test that a console session cannot use forged unit
headers to reach pupils, guardians, staff, account balances or raw importer rows. The console receives importer
completeness through the aggregate contract rather than a raw console table grant.

Infrastructure additions to `infra/` (each a reviewed change; `tofu apply` stays with Fariz):

| Resource                                                                                                             | Environments                      | Purpose                |
| -------------------------------------------------------------------------------------------------------------------- | --------------------------------- | ---------------------- |
| Workload Identity pool and provider for GitHub Actions                                                               | all (prod: tags only)             | BR-004                 |
| Cloud Run Jobs `migrate`, `backup`, `reconcile`, `restore-drill`                                                     | all; scheduled in production only | FR-008, FR-020, FR-022 |
| Cloud Scheduler: `backup` 01:00, `reconcile` 00:30, `restore-drill` 02:00 on day 2, time zone Asia/Jakarta           | production                        | FR-020, FR-022, FR-019 |
| Cloud Tasks queue `relay` and its invoker service account                                                            | all                               | FR-018                 |
| Secrets `DATABASE_OWNER_URL` (migrate only), `BACKUP_PUBLIC_KEY`, `BACKUP_PRIVATE_KEY` (drill only), R2 backup token | per environment                   | FR-008, FR-020, BR-006 |
| R2 lifecycle rules on the backup bucket                                                                              | production                        | FR-024                 |
| Cloudflare static sites for web and admin, Access policy on admin                                                    | all                               | FR-017, FR-040         |
| Grafana synthetic checks, alert rules and contact points                                                             | production                        | FR-025 to FR-029       |

Deployment evidence is append-only by foundation and environment, maintained by the release owner under
restricted console access, with an approved jurisdiction and processing profile. Each version records the controller
and processor roles, scope classification, registration reference or reason it is inapplicable, country and
subprocessor inventory, transfer assessments, DPO decision owners and dates, review date, and approval and evidence
references. Keep signed evidence in approved storage. Supersede the profile when the legal entity, commissioning,
region, vendor, route or approved scope changes. The readiness check uses the current approved version and verifies
that the active environment configuration matches it. No approval is inherited from a different foundation.
Review the versioned archival schedule of 0009 with the same evidence.

`billing.deployment_evidence` stores immutable readiness decisions. A decision uses its own ID even when the
profile remains out of scope. A successor is a complete replacement. The greatest version is the only version the
readiness gate considers. An unapproved or expired latest version blocks activation. Review and publishing lock the
same foundation/environment key as the gate. Restricted evidence objects are held separately.

```sql
CREATE TABLE billing.deployment_evidence (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    environment text NOT NULL CHECK (environment IN ('development','staging','production')),
    version integer NOT NULL CHECK (version > 0),
    scope text NOT NULL CHECK (scope IN ('public','private','undetermined')),
    controller_ref text NOT NULL CHECK (length(controller_ref) BETWEEN 1 AND 200),
    processor_ref text NOT NULL CHECK (length(processor_ref) BETWEEN 1 AND 200),
    commissioning_ref uuid,
    registration_status text NOT NULL CHECK (registration_status IN ('pending','registered','not_applicable')),
    registration_ref text CHECK (length(registration_ref) BETWEEN 1 AND 200),
    registration_responsible text NOT NULL CHECK (length(registration_responsible) BETWEEN 1 AND 200),
    processing_profile jsonb NOT NULL CHECK (jsonb_typeof(processing_profile) = 'object'),
    routes jsonb NOT NULL CHECK (jsonb_typeof(routes) = 'array'),
    dpo_decisions jsonb NOT NULL CHECK (jsonb_typeof(dpo_decisions) = 'object'),
    profile_digest bytea NOT NULL CHECK (octet_length(profile_digest) = 32),
    review_by date NOT NULL,
    decision text NOT NULL CHECK (decision IN ('pending','approved','refused')),
    evidence_ref uuid,
    recorded_by uuid NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (foundation_id, environment, version),
    CHECK ((registration_status = 'pending') = (registration_ref IS NULL)),
    CHECK (decision <> 'approved' OR (scope <> 'undetermined'
        AND registration_status <> 'pending' AND evidence_ref IS NOT NULL))
);
ALTER TABLE billing.deployment_evidence ENABLE ROW LEVEL SECURITY;
ALTER TABLE billing.deployment_evidence FORCE ROW LEVEL SECURITY;
CREATE POLICY deployment_evidence_console ON billing.deployment_evidence
    TO cendekia_console USING (tenancy.console_scope()) WITH CHECK (tenancy.console_scope());
GRANT SELECT, INSERT ON billing.deployment_evidence TO cendekia_console;
```

The unique version key also supports lookup of the latest decision. Restrict insert to the release-owner workflow.
Use the append-only trigger for updates, deletes and truncation. Each route records destination, activity,
subprocessor, assessed basis and evidence reference. The DPO record names the controller and processor
decision makers, outcomes and decision dates. Record the registration number when registered, or the approved
reason when registration does not apply.

## Behaviour

### Deploy workflow (`.github/workflows/deploy.yml`)

One workflow, separate from `ci`. Each run is one job per environment, so a dev deploy bills one job and a release
bills two (staging, production). Every action is pinned to a commit SHA; permissions default to `contents: read`,
with `id-token: write` only on deploy jobs.

```mermaid
stateDiagram-v2
    [*] --> Classify
    Classify --> Skipped: develop, no deployable area changed
    Classify --> Rejected: version not SemVer or tag not on main
    Classify --> Build: no image for commit
    Classify --> Migrate: image exists
    Build --> Migrate
    Migrate --> Failed: migrate job fails (old revision serves)
    Migrate --> Revision: migrations applied
    Revision --> Smoke0: revision at 0% traffic
    Smoke0 --> Failed: smoke fails (revision stays at 0%)
    Smoke0 --> Shift: smoke passes
    Shift --> Smoke100
    Smoke100 --> RolledBack: smoke fails (traffic back to previous)
    Smoke100 --> Done
    Done --> AwaitApproval: staging, final version
    AwaitApproval --> Migrate: approved merge to main, tag pushed by BR-005 approver (production)
    AwaitApproval --> [*]: no approved tag
    Skipped --> [*]
    Rejected --> [*]
    Failed --> [*]
    RolledBack --> [*]
```

- Triggers: `push` to `develop` (development), `push` to `staging` from a merged release pull request (staging), and
  `push` of tags `v*` on `main` (production). The production job reads the approver list (BR-005), checks that
  `github.actor` pushed the tag and is on it, that the release pull request into `main` was approved by someone on
  it, and that the staging deploy run for the same version and digest concluded `success`; otherwise it fails before
  authenticating to Google Cloud (FR-007). If OQ-1 resolves to a paid plan, the production job also uses the
  `production` GitHub environment with Fariz as required reviewer.
- Concurrency group `deploy-{environment}`, `cancel-in-progress: false` (FR-016).
- The web and admin builds run as steps in the same job, after the backend smoke at 0% traffic passes, so a failed
  backend never publishes a new frontend.
- Release notes: `gh release create {tag} --generate-notes --verify-tag` after production (FR-015).

### Scheduled jobs (production, Asia/Jakarta)

| Job             | Schedule       | Steps                                                                                                                          | On failure                         |
| --------------- | -------------- | ------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------- |
| `reconcile`     | daily 00:30    | `ledger.reconcile` (0011); `kernel.sweep_outbox` (FR-019); `kernel.check_neon_quota` (FR-028); steps registered by other specs | alert per step, heartbeat not sent |
| `backup`        | daily 01:00    | FR-020                                                                                                                         | `backup-missing` (FR-021)          |
| `restore-drill` | 02:00 on day 2 | FR-022                                                                                                                         | `restore-drill-failed` (FR-023)    |

The three jobs use the whole free Cloud Scheduler quota. A spec that needs nightly work adds a step to `reconcile`
(registered through a `job.NightlyStep` list in `cmd/job`), never a fourth scheduler job (FR-033). Work that must
happen sooner than nightly is a delayed `job.Queue` task scheduled when the triggering write commits, or a check made
when the data is read. Every step is named `module.step_name`. Steps registered by the v0.1.0, v0.2.0 and v0.2.x
specs, in order:

| Step                            | Owner | What it does                                                                                                       |
| ------------------------------- | ----- | ------------------------------------------------------------------------------------------------------------------ |
| `audit.digest`                  | 0009  | Writes the previous day's digest per chain (0009/FR-006)                                                           |
| `audit.verify`                  | 0009  | Recomputes every chain against its digests after `audit.digest` (0009/FR-007)                                      |
| `auth.expire_invitations`       | 0003  | Marks pending invitations past their expiry as expired (0003/FR-011)                                               |
| `access.end_staff_memberships`  | 0005  | Ends memberships whose staff assignment ended before today (0005, Behaviour)                                       |
| `access.sweep_support_grants`   | 0005  | Writes the expiry audit entry for any support grant whose expiry task did not run (0005/FR-026)                    |
| `entitlement.notices`           | 0006  | Publishes activation and lapse events and sends their notices (0006, Behaviour)                                    |
| `document.purge_uploads`        | 0004  | Purges unclaimed uploads past their expiry (0004, Behaviour)                                                       |
| `importer.purge`                | 0008  | Deletes imports and export files past their 24-hour life (0008, Behaviour)                                         |
| `notify.nightly`                | 0015  | Expires suppressions, erases secrets, applies retention (0015, Behaviour)                                          |
| `privacy.requests_due`          | 0009  | Publishes due-soon notices for data subject requests (0009/FR-023; v0.2.x)                                         |
| `ledger.reconcile`              | 0011  | Checks that every journal balances and every balance matches its entries (0011/FR-014)                             |
| `finance.expire_debit_requests` | 0013  | Records `expired` for deductions and withdrawals past their expiry (0013/FR-016; v0.2.x)                           |
| `finance.weekly_report`         | 0014  | Generates the weekly savings report on Mondays (0014/FR-009; v0.2.x)                                               |
| `finance.report_export_cleanup` | 0014  | Deletes report delivery copies 7 days old or older (0014/FR-014; v0.2.x)                                           |
| `finance.pilot_usage`           | 0016  | Recomputes the current and previous week's usage snapshot per unit, after `ledger.reconcile` (0016/FR-020; v0.2.x) |
| `kernel.sweep_outbox`           | 0002  | Delivers outbox rows undelivered for 10 minutes and emits their count (FR-019)                                     |
| `kernel.check_neon_quota`       | 0002  | Raises the `quota` alert when Neon storage or compute use passes its threshold (FR-028)                            |

Steps registered by later-release specs (not part of Pilot approval), run in the same `reconcile` job at 00:30:

| Step                               | Owner | What it does                                                                                                  |
| ---------------------------------- | ----- | ------------------------------------------------------------------------------------------------------------- |
| `people.expire_transfers`          | 0007  | Expires transfer offers past their expiry (0007, Behaviour; v0.3.0)                                           |
| `billing.daily_usage`              | 0018  | Reads the previous closed day's active-student counts for metering (v0.3.0)                                   |
| `billing.invoice_reminders`        | 0018  | Sends due, grace and read-only reminders and requests lapse for invoices whose deadline passed (v0.3.0)       |
| `finance.fee_reconcile`            | 0019  | Checks fee invoices, allocations and receipts against the receivable journals through the last day (v0.3.0)   |
| `finance.fee_reminders`            | 0019  | Claims one overdue summary per recipient and day, coalescing missed days (v0.3.0)                             |
| `finance.gateway_reconcile`        | 0020  | Schedules a delayed `job.Queue` task for 05:00 that compares the prior school day's provider records (v0.3.0) |
| `admission.release_expired_offers` | 0024  | Releases offers past their response deadline and refills the waitlist (v0.4.0)                                |
| `search.task_scan`                 | 0027  | Rescans owner task sources by unit to repair and backfill the task projection (v0.4.0)                        |
| `finance.payout_batch_total`       | 0029  | Compares each payout batch's paid lines with its `finance.payout` journals (v0.5.0)                           |
| `billing.support_tickets`          | 0030  | Closes resolved school tickets past their reopen window and repairs missing first-response tasks (v0.5.0)     |

### Support ticket

```mermaid
stateDiagram-v2
    [*] --> open: createSupportTicket
    open --> responded: respondSupportTicket
    open --> resolved: resolveSupportTicket (respondedAt set to resolvedAt if absent)
    responded --> resolved: resolveSupportTicket
    resolved --> open: reopenSupportTicket (respondedAt and resolvedAt kept in audit, cleared on the row)
```

`firstResponseWorkingMinutes` is computed on respond with `value.WorkingMinutesBetween(receivedAt, respondedAt,
8h, 16h)`.

### Incident severity (used by the incident runbook and 0016's incident age)

| Severity   | Meaning                                                                                                                    |
| ---------- | -------------------------------------------------------------------------------------------------------------------------- |
| `critical` | Suspected personal data breach, data loss, or sign-in, deposit, handover or daily close unavailable to all users of a unit |
| `major`    | A Pilot flow degraded for some users, a failed backup or restore drill, a reconcile difference                             |
| `minor`    | Anything else that needs follow-up                                                                                         |

## Threat model

| Asset                | Actor                                            | Abuse case                                                | Control                                                                                                             |
| -------------------- | ------------------------------------------------ | --------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| Production database  | Attacker with a stolen GitHub token              | Pushes a workflow change or tag that deploys hostile code | WIF trusts tags only for prod (BR-004); approver check (FR-007, BR-005); tags only on `main` merge commits (FR-004) |
| Production database  | A faulty migration                               | Drops or corrupts data during deploy                      | Expand-contract (BR-003); migrate before traffic, old revision serves on failure (FR-009); daily backup and drill   |
| Backups              | Anyone with R2 access                            | Reads children's data from a dump                         | Encrypted in the job (BR-006); bucket token scoped to backup jobs; key in a different provider                      |
| Backups              | Attacker or mistake                              | Deletes backups                                           | Lifecycle rules only delete by age (FR-024); `backup-missing` alert (FR-021); OQ-9 on object lock                   |
| Production data      | Developer                                        | Copies production into staging to debug                   | BR-002; restore drill only in the production project; separate projects and credentials (ADR 0011)                  |
| Tenant personal data | Console staff member                             | Browses a school's students from the console              | Console scope sets no unit (FR-046); RLS returns nothing; generated console isolation test; BR-007                  |
| Console              | Outsider                                         | Reaches the console                                       | Cloudflare Access, Clerk with MFA and `console_staff` (FR-040); audit of every write (BR-010)                       |
| Support records      | Console staff member                             | Writes children's names into tickets                      | Summary pattern check (UX-003, `personal-data-in-summary`); reporter by role (BR-008)                               |
| Relay endpoint       | Outsider                                         | Triggers relays to cause load                             | OIDC token from the Cloud Tasks service account only (FR-018); relay is idempotent                                  |
| Service levels       | Silent failure                                   | Backup or reconcile stops and nobody notices              | Heartbeats and `job-missed` (FR-027); every alert has a runbook (FR-029)                                            |
| Breach duty          | Overload during an incident                      | 24-hour notice missed                                     | `breach-notice-due` alert at 20 hours (FR-030); notice template ready (FR-031)                                      |
| Evidence and scope   | Overseas route changes after deployment approval | Release or vendor change                                  | A versioned route inventory, documented transfer basis and live readiness gate (FR-032).                            |

## Acceptance Criteria

### AC-001: C1 happy path: a merge to develop deploys to development

Covers: FR-001, FR-008, FR-010, FR-012, BR-001
Given a merged pull request that changes `apps/backend/**`, when the deploy workflow runs on `develop`, then one image
tagged with the commit SHA is pushed, `/job migrate` runs before the revision takes traffic, the smoke tests pass on the
revision URL, development serves 100% from the new revision, and its image digest equals the digest pushed by the
build step.

### AC-002: C1 happy path: a docs-only merge deploys nothing

Covers: FR-002, NFR-014
Given a merged pull request that changes only `docs/**`, when the deploy workflow runs, then it builds nothing, deploys
nothing and bills 1 minute.

### AC-003: C1 happy path: a release reaches staging then production with the same digest

Covers: FR-003, FR-005, FR-015, BR-001, NFR-015
Given commit X on `develop` with an image, when the release pull request "release: v0.1.0" is merged into `staging`,
then staging serves X's digest within 15 minutes; and when Fariz approves and merges the release pull request into
`main` and pushes `v0.1.0` on its merge commit, production serves the same digest within 10 minutes and a GitHub
Release `v0.1.0` with generated notes is marked latest.

### AC-004: C2 validation: an invalid version or off-main tag is refused

Covers: FR-004
Given a release pull request titled "release: v1.2", and tags `v1.2.3+build.5` and `v1.2.4` on a commit that is not a
merge commit of `main`, when each is merged or pushed, then each run fails in its first step with a message naming the
version or tag, and no environment changes revision.

### AC-005: C2 validation: a pre-release version never reaches production

Covers: FR-006, FR-015
Given `v0.2.0-rc.1` deployed to staging from a release pull request, when `v0.2.0-rc.1` is pushed as a tag on `main`,
then the production job fails before authenticating to Google Cloud, production keeps its revision, and no GitHub
Release exists for it.

### AC-006: C3 permission: only an approver deploys to production

Covers: FR-007, BR-005
Given a collaborator not on the approver list, when they push a release tag on `main` for a staged version, then the
job fails before authenticating and production keeps its revision; and given Fariz pushes a tag for a version whose
staging run failed, or whose release pull request into `main` has no approval from the list, then the job also fails
before authenticating.

### AC-007: C5 retries: a failed migration keeps the old revision serving

Covers: FR-009, BR-003
Given a release whose migration fails on staging, when the deploy runs, then the run is marked failed, staging traffic
stays 100% on the previous revision, and `GET /version` still returns the previous version.

### AC-008: C5 retries: smoke failure before and after the traffic shift

Covers: FR-010, FR-011, FR-012
Given a revision whose `/version` returns the wrong commit, when the deploy runs, then the revision stays at 0% and the
run fails; and given a smoke test that fails only after the shift (simulated with a failing web entry page), then
traffic returns to the previous revision in the same run.

### AC-009: C5 concurrency: two deploys to one environment queue

Covers: FR-016
Given a running staging deploy, when a second release pull request is merged into `staging`, then the second run waits
until the first finishes, and a running production deploy is never cancelled by a later tag.

### AC-010: C1 happy path: health and version answer without the database

Covers: FR-013, FR-014
Given the `api` running with an unreachable `DATABASE_URL` host at request time, when `GET /health` and `GET /version`
are called, then both return 200 with the schemas above, `version` matches the environment rule and `commit` is the
built SHA, and no database connection is opened (pool metrics show 0 acquisitions).

### AC-011: C11 reports: the footer and meta tag show the version

Covers: FR-017, UX-001
Given staging deployed from the release pull request for `v0.1.0`, when the web and admin entry pages load, then the footer reads "Versi v0.1.0",
the meta tag `cendekia-version` is `v0.1.0`, and the admin page is reachable only through Cloudflare Access.

### AC-012: C5 retries: outbox events reach consumers in the cloud

Covers: FR-018, FR-019
Given a request that commits an outbox row in development, when the transaction commits, then one relay task is
enqueued and the event is delivered within 60 seconds; and given a relay task that is dropped, then the next nightly
`reconcile` delivers the event and reports 1 stale row; and a call to `POST /internal/relay` without a valid OIDC token
returns 401.

### AC-013: C1 happy path: daily encrypted backup

Covers: FR-020, BR-006, NFR-002
Given production with data, when `/job backup` runs, then the backup bucket holds an encrypted dump and a
manifest whose SHA-256 matches the object, the object does not start with the plaintext dump header,
and a success heartbeat is recorded.

### AC-014: C1 happy path: missing backup raises an alert

Covers: FR-021, FR-029
Given the backup job disabled for a day in a test of the alert rule, when 03:00 Asia/Jakarta passes, then
`backup-missing` fires to the on-call contact points with a link to the restore runbook.

### AC-015: C1 happy path: the monthly restore drill passes

Covers: FR-022, NFR-003, NFR-004, BR-002
Given a backup from the previous night, when `/job restore-drill` runs, then it restores into a scratch database in the
production Neon project, the reconcile checks report 0 differences, row counts equal the manifest, the result file
records `passed` and the duration, and the scratch database no longer exists afterwards.

### AC-016: C6 limits: a corrupted backup fails the drill safely

Covers: FR-023, BR-002
Given a backup whose object bytes do not match the manifest's SHA-256, when the drill runs, then it stops at
`checksum`, drops nothing that exists outside its scratch database, records `failed` with `failedStep: checksum`, and
raises `restore-drill-failed`; no database is created in development or staging.

### AC-017: C11 reports: retention keeps the right backups

Covers: FR-024
Given the bucket's lifecycle rules, when they are read with the R2 API, then daily objects expire after 35 days, the
monthly prefix after 365 days, and drill results after 730 days.

### AC-018: C1 happy path: downtime and errors raise alerts

Covers: FR-025, FR-026, NFR-001, NFR-016
Given production scaled to an image whose `/health` returns 500, when 3 checks fail from 2 locations, then
`service-down` fires within 5 minutes; and given more than 5% 5xx responses over 5 minutes with at least 20 requests,
then `error-rate` fires; and the monthly availability panel counts those minutes as down.

### AC-019: C1 happy path: missed jobs and quota raise alerts

Covers: FR-027, FR-028, FR-029
Given the `reconcile` heartbeat older than 26.5 hours, when the alert rules evaluate, then `job-missed` fires naming `reconcile`; given Neon use at 80%
of quota, then `quota` fires; each alert's annotation links a runbook that exists in `docs/runbooks/`.

### AC-036: C6 limits: exactly three scheduler jobs, steps in order

Covers: FR-033
Given the production infrastructure plan and the `cmd/job` step registry, when they are read by the infra test, then
Cloud Scheduler has exactly the jobs `reconcile` (00:30), `backup` (01:00) and `restore-drill` (02:00 on day 2) in
Asia/Jakarta; and given two registered steps where the first fails, when `reconcile` runs, then the second step still
runs, the failed step raises its alert and no heartbeat is sent.

### AC-020: C8 notice: a breach notice is due within 24 hours

Covers: FR-030, NFR-005
Given an incident flagged as a suspected breach with awareness time T and no notice recorded, when T plus 20 hours
passes, then `breach-notice-due` fires; and when the notice is sent with `incident_notice`, the foundation's board
members and contact receive it and the register records the notice time before T plus 24 hours.

### AC-021: C1 happy path: runbooks exist and are tested

Covers: FR-031
Given the runbook index in `docs/runbooks/README.md`, when it is checked, then release, rollback, restore from backup,
restore drill, incident response, breach notice (with the Indonesian template) and support intake runbooks exist, each
alert of FR-021 to FR-030 links to one, and each has a "Last tested" date on staging.

### AC-022: C3 permission: the console requires Access, MFA and the console role

Covers: FR-040, FR-047
Given a Clerk user with MFA but without `console_staff`, when they open the admin console through Access, then they see
only the sign-in screen and every console operation returns `403 forbidden`; and given a `console_staff` user without
MFA, then the console shows the MFA step and no data.

### AC-023: C1 happy path: console lists, creates and activates

Covers: FR-041, FR-042, FR-043, UX-002
Given a console staff member, when they open the tenant list on an empty environment, then they see "Belum ada
yayasan. Tambahkan yayasan pertama."; when they create a foundation with three units and activate Core and Savings with
a quota of 1,000, then the list shows the foundation, three units, both modules active and the quota.

### AC-024: C4 tenancy: the console sees only owner-approved records

Covers: FR-046, FR-047, BR-007
Given a foundation with students, guardians and staff, when a console staff member calls any tenant operation (for
example `listStudents`) with or without a forged `X-Unit-ID`, then it returns `403 no-membership`; and the console isolation test verifies all tenant reads are empty or denied outside the owner exceptions in Data, with positive and negative fixtures for each exception.

### AC-025: C1 happy path: a support contact is logged and answered

Covers: FR-044, FR-045, NFR-006, BR-010
Given a WhatsApp contact received Monday 09:00 WIB, when the staff member creates the ticket and records the response
at 09:40, then the ticket is `responded` with `firstResponseWorkingMinutes` 40, and both writes have audit entries with
the staff member as actor.

### AC-026: C2 validation: personal data in a support summary is refused

Covers: BR-008, UX-003
Given the summary "Ortu 081234567890 minta reset", when the ticket is created, then the response is `422
personal-data-in-summary` with location `body.summary`, the value is not echoed, and nothing is stored.

### AC-027: C2 validation: a unit outside the foundation is refused

Covers: FR-044
Given a unit of foundation B, when a ticket for foundation A is created with that `unitId`, then the response is `422
unit-not-in-foundation` and nothing is stored.

### AC-028: C5 concurrency: stale ticket edits and replays

Covers: FR-045
Given ticket version 2, when an update is sent with `If-Match: "1"`, then it returns `412 version-conflict` with
current version 2; when it is sent without `If-Match`, then `428 precondition-required`; and when the same create is
sent twice with one `Idempotency-Key`, then one ticket exists and the second response has `Idempotent-Replayed: true`.

### AC-029: C6 limits: ticket state rules

Covers: FR-045
Given a resolved ticket, when respond or update is called, then `409 ticket-resolved`; when reopen is called on an open
ticket, then `409 ticket-open`; and when respond is called twice, the second returns `409 already-responded`.

### AC-030: C11 reports: working days follow the yearly table

Covers: BR-009
Given 2027's holiday table, when `value.WorkingDaysBetween` runs from a Friday before a national holiday Monday to the
Tuesday, then the holiday and the weekend are not counted; and `WorkingMinutesBetween` from Friday 15:30 to Tuesday
08:30 returns 60.

### AC-031: C3 permission: production data stays in production

Covers: BR-002, BR-004
Given the WIF configuration, when the development or staging deploy identity tries to read the production backup
bucket or Secret Manager, then access is denied; and the production provider refuses a token from a branch ref.

### AC-032: C12 usability: accessibility, language and browsers

Covers: NFR-008, NFR-009, NFR-010, UX-004
Given the end-to-end suite on Chrome desktop and a 360 px Android Chrome profile, when every Pilot screen of the web and
admin apps is visited, then the accessibility check reports 0 serious or critical violations, the i18n check reports 0 strings outside
the Indonesian catalogue, and each console screen is operable with the keyboard alone.

### AC-033: C3 permission: transport encryption and access control

Covers: NFR-011, NFR-012, NFR-013
Given the production API and web domains, when tested with a TLS scanner, then TLS below 1.2 is refused and HSTS is at
least 31,536,000 seconds; the generated role × operation test passes with every operation declaring one permission;
and a pull request touching `apps/backend/**` runs the isolation tests in `ci`.

### AC-035: C3 permission: live processing requires current approved routes

Covers: FR-032
Given an approved private-scope Pilot deployment, when an overseas subprocessor changes without an approved assessment, then its route and the activation gate are blocked. Given public commissioning with no documented overseas exception, when the same overseas route is proposed, then it is refused. Approval records the PSE registration decision, each applicable transfer basis and the parties responsible for the DPO determination.

## Stories

| Story    | Title                                                                                                                                                                  | Delivers                                                  | Depends on                       | Release | Size |
| -------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------- | -------------------------------- | ------- | ---- |
| ST-01.0  | Contract: `/version` with `commit`, `Version` schema, contract test for root endpoints                                                                                 | Contract (root)                                           | —                                | v0.1.0  | S    |
| ST-01.1  | Ops: deploy workflow for development, staging and production with the approver check                                                                                   | AC-001, AC-002, AC-003, AC-004, AC-005, AC-006, AC-009    | ST-01.0, ST-01.7                 | v0.1.0  | L    |
| ST-01.2  | Ops: migrate job before traffic, smoke at 0% and 100%, automatic traffic rollback                                                                                      | AC-007, AC-008                                            | ST-01.1                          | v0.1.0  | M    |
| ST-01.3  | Backend: `/version` returns `APP_VERSION` and the baked commit                                                                                                         | AC-010                                                    | ST-01.0                          | v0.1.0  | S    |
| ST-01.4  | Web: version in footer and meta tag for web and admin                                                                                                                  | AC-011                                                    | ST-01.0                          | v0.1.0  | S    |
| ST-01.5  | Ops: GitHub Release with generated notes after production                                                                                                              | AC-003, AC-005                                            | ST-01.1                          | v0.1.0  | S    |
| ST-01.6  | Docs: release and rollback runbooks, tested on staging                                                                                                                 | AC-021 (release, rollback)                                | ST-01.2                          | v0.1.0  | S    |
| ST-01.7  | Ops: infra for WIF, Cloud Run Jobs, Cloud Tasks queue, secrets, Cloudflare static sites                                                                                | AC-031                                                    | —                                | v0.1.0  | L    |
| ST-01.8  | Backend: outbox relay trigger, internal relay endpoint, stale sweep                                                                                                    | AC-012                                                    | ST-01.7                          | v0.1.0  | M    |
| ST-10.0  | Contract: `billing` support ticket operations as 501 stubs; `pnpm gen`                                                                                                 | Contract (billing)                                        | —                                | v0.1.0  | S    |
| ST-10.1  | Backend: daily encrypted backup job with manifest and heartbeat                                                                                                        | AC-013                                                    | ST-01.7                          | v0.1.0  | M    |
| ST-10.2  | Ops: uptime checks, error-rate, job heartbeat and quota alerts in Grafana                                                                                              | AC-014, AC-018, AC-019                                    | ST-10.1                          | v0.1.0  | M    |
| ST-10.3  | Docs: incident response and breach notice runbooks with the notice template                                                                                            | AC-020, AC-021                                            | —                                | v0.1.0  | S    |
| ST-10.4  | Web: console shell, sign-in gate, tenant list, create foundation, activate modules                                                                                     | AC-022, AC-023                                            | ST-10.8, 0004 and 0006 contracts | v0.1.0  | L    |
| ST-10.5  | Backend: monthly restore drill job and result file                                                                                                                     | AC-015, AC-016                                            | ST-10.1                          | v0.1.0  | M    |
| ST-10.6  | Backend: support tickets (use cases, console policy migration, audit, idempotency)                                                                                     | AC-025, AC-026, AC-027, AC-028, AC-029                    | ST-10.0, ST-10.8                 | v0.1.0  | M    |
| ST-10.7  | Web: support log screens in the console                                                                                                                                | AC-025, AC-026, UX-003                                    | ST-10.0                          | v0.1.0  | M    |
| ST-10.8  | Backend: console scope, `cendekia_console` role and dedicated pool in kernel (`tenancy.console_scope()`, `db.InConsoleBatch`) and the generated console isolation test | AC-024                                                    | —                                | v0.1.0  | M    |
| ST-10.9  | Backend: working-day helpers and calendar in `kernel/value` with the 2027 table                                                                                        | AC-030                                                    | —                                | v0.1.0  | S    |
| ST-10.10 | Ops: R2 lifecycle rules and backup bucket token scope                                                                                                                  | AC-017                                                    | ST-01.7                          | v0.1.0  | S    |
| ST-10.11 | Web: accessibility and message-catalogue checks in the end-to-end suite; browser profiles                                                                              | AC-032                                                    | —                                | v0.1.0  | S    |
| ST-10.12 | Ops: TLS and HSTS settings on Cloudflare; monthly service checklist and approved deployment register                                                                   | AC-033, AC-035, NFR-007, NFR-014 and NFR-017 measurements | ST-01.7                          | v0.1.0  | S    |
| ST-10.13 | Backend: `job.NightlyStep` registry in `cmd/job`, step isolation, and the infra test for exactly three scheduler jobs                                                  | AC-036                                                    | ST-01.7                          | v0.1.0  | S    |

ST-01.0 and ST-10.0 can merge first; after them, backend (ST-01.3, ST-01.8, ST-10.1, ST-10.6, ST-10.8, ST-10.9),
web (ST-01.4, ST-10.4, ST-10.7, ST-10.11) and ops (ST-01.7, then ST-01.1) proceed in parallel.

## Rollout

- Order: ST-01.7 infra is planned and applied to development, then staging, then production by Fariz. The first deploy
  to production happens before any real data is imported (ADR 0009: quota alert and a tested backup and restore come
  before real data), so ST-10.1, ST-10.2 and ST-10.5 must pass in production with synthetic data before 0016's data
  import starts.
- No feature flag: the pipeline and jobs are infrastructure. The console ships to all three environments; only
  `console_staff` members see it.
- Rollback: a bad release is rolled back by moving traffic to the previous revision (rollback runbook); migrations are
  never rolled back, only fixed forward (BR-003). A broken deploy workflow is reverted by pull request; until then a
  release can be deployed by the manual steps in the release runbook.
- ADR follow-ups (written with `pnpm new:adr`, outside this spec): amend ADR 0010 for the relay trigger (FR-018) and the
  nightly step list; amend ADR 0016 for the deploy workflow and its minute budget.

## Open Questions

- [NON-BLOCKING] OQ-1: Stay on GitHub Free for the Pilot, with production approval as an approver-checked manual
  dispatch? Default assumed: yes; with a paid plan, add the `production` environment's required reviewer as well.
- [NON-BLOCKING] OQ-2: Which on-call contact points beyond email (phone push, Telegram, WhatsApp)? Default assumed:
  email to the on-call address plus the Grafana mobile app if it is free for one user.
- [NON-BLOCKING] OQ-3: The recovery time objective from a full backup. Default assumed: 4 hours, confirmed from the
  first three drills' measured durations.
- [NON-BLOCKING] OQ-4: First-response target for support within support hours. Default assumed: 60 working minutes.
- [NON-BLOCKING] OQ-5: By when in the following month is the usage report sent? Default assumed: the 5th working day.
- [NON-BLOCKING] OQ-6: Which browsers and devices do Pilot staff use? Default assumed: NFR-010; confirm at the first
  training session and adjust the end-to-end browser profiles.
- [NON-BLOCKING] OQ-7: Is 15% of the included Actions minutes the right deploy budget? Default assumed: yes; if a month
  exceeds it, deploys to development batch to at most one per hour.
- [NON-BLOCKING] OQ-8: Retention of support tickets after the Pilot. Default assumed: kept until the contract ends plus
  1 year, then deleted by a console operation added with 0018.
- [NON-BLOCKING] OQ-9: Use R2 object lock (write-once) on the backup bucket? Default assumed: not in the Pilot; revisit
  with the audit digest of 0009, which needs object lock anyway.
- [NON-BLOCKING] OQ-10: Does the contract exclude announced maintenance from the 99% figure? Default assumed: no; every
  down minute counts.

- [NON-BLOCKING] Confirm PSE classification, registration, public commissioning and DPO applicability for each deployment. Confirm actual vendor destinations and safeguards, including Singapore and any other overseas route. Confirm the statutory recipient and local archival obligation with the responsible party.

- [NON-BLOCKING] Release v0.3.0, for 0017. The deployment clearance contracts are built with spec 0017.

## Changes

- 2026-12-05: Rewritten from "Core platform for the Pilot" to delivery, operations and service levels. R1–R16 moved to
  0001 and 0003–0010 (table in Objective); R17–R23 became NFR-001 to NFR-013. Added the deploy workflow, scheduled jobs,
  console scope, support log and the cloud relay trigger.

- 5 December 2026: aligned with specs 0004, 0006, 0008 and 0016 (console role and pool, working-day helpers and completeness).

- 5 December 2026: closed real-world gaps from external-systems (deployment classification, registration and processing-route evidence, and independent breach duties).

- 5 December 2026: declared full data layouts (console read allowlist and deployment evidence).

- 6 December 2026: declared contracts requested by later specs (0017).

- 2026-12-07: [ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Branches: branches `develop` → `staging` → `main`; a merge to `develop` deploys development, a merge to `staging` deploys staging, and an approved, tagged merge to `main` deploys production (FR-001–FR-007, FR-014, FR-015, AC-001, AC-003–AC-006, AC-009, AC-011, Behaviour).
- 2026-12-07: ADR 0020 Scheduler jobs: FR-033 and AC-036 fix exactly three scheduler jobs and list the `reconcile` steps registered by 0003–0015 (ST-10.13).
- 2026-12-07: ADR 0020 Depends on: Depends on is empty (this spec is built first); every former entry moved to Integrates with.
- 2026-12-07: ADR 0020 Testable criteria: AC-034 (monthly report, cloud bill and deploy minutes checked by hand) became NFR-007, NFR-014 and NFR-017 measurements in ST-10.12.
- 2026-12-07: Summary for approval and the stories' Release column added.
- 2026-12-07: later-release `reconcile` steps registered for 0018, 0019, 0020, 0024, 0027, 0029 and 0030 (ADR 0020 Scheduler jobs), and the v0.5.0 additions to the support ticket that 0030 needs declared here (owner: billing).
- 2026-12-07: the `reconcile` step table lists every step the v0.1.0, v0.2.0 and v0.2.x specs register, named `module.step_name` (`ledger.reconcile`, `finance.expire_debit_requests`, `finance.weekly_report`, `finance.report_export_cleanup`, `finance.pilot_usage`, `kernel.sweep_outbox`, `kernel.check_neon_quota`); `people.expire_transfers` moved to the later-release table (v0.3.0).

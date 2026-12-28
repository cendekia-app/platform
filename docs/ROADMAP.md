# Cendekia roadmap

| Field   | Value                                                                                                                                                |
| ------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| Status  | Accepted by Fariz, 5 December 2026; delivered through GitHub milestones, issues and the Cendekia delivery Project                                    |
| Owner   | Fariz                                                                                                                                                |
| Updated | 5 December 2026                                                                                                                                      |
| Related | Why and for whom: [PRD](../PRD.md) · Requirements: [specs](specs/README.md) · Backlog: GitHub issues ([how](#backlog)) · Delivery: GitHub milestones |

This roadmap is the whole suite Cendekia aims to build, from the Pilot to v1.0.0, and the order it is built in. Each
release states the outcome it must achieve and how that outcome is checked, then the epics that get there. Dates live
on the GitHub milestones and are reset from measured velocity after every release; the school calendar anchors below
are the only fixed points.

## Where we are going

**v1.0.0 is a complete school operating system**: every daily module, every institution and operations pack, the
foundation layer and the government integrations, each sold on its own and all sharing one record per student. A
school runs its whole year in Cendekia (admission → class → attendance → fees → report card → graduation) and a
foundation runs all its units from one place.

Five rules hold for every release:

1. **Pay for what you use.** Every module ships behind entitlement, has a price line, turns read-only when it lapses
   and is included in the full data export.
2. **Engines first, modules as configuration.** Hard logic (money, attendance, scheduling, assessment, approvals)
   lives in shared engines; a module is screens, rules and settings on top, never a reimplementation.
3. **Fit the school's workflow.** Each school's rule becomes a typed policy setting per unit, never a fork.
4. **Runs where the school is.** Low-end Android, weak connections, offline where it matters, Indonesian first.
5. **Trust is not negotiable.** Row-level security with an isolation test per table, an append-only ledger proven by
   property tests, UU PDP by default, Cendekia never holds money.

## Horizons

| Horizon   | Releases        | Outcome                                                         | Confidence                                              |
| --------- | --------------- | --------------------------------------------------------------- | ------------------------------------------------------- |
| **Now**   | v0.1.0 – v0.2.x | The Pilot runs savings daily with zero unexplained differences  | Committed: scoped by contract and spec 0001             |
| **Next**  | v0.3.0 – v0.5.0 | A school can sign up, pay and run its daily operations alone    | [Draft specs 0017–0030](specs/README.md) await approval |
| **Later** | v0.6.0 – v1.0.0 | Any Indonesian school or foundation can run its whole year here | Directional: order may change with evidence             |

### School calendar anchors

| When                        | Event                                   | What must be ready                             |
| --------------------------- | --------------------------------------- | ---------------------------------------------- |
| Early January 2027          | Semester 2 starts; Pilot 2-month count  | v0.2.0 in production at the Pilot              |
| Before Lebaran, ~March 2027 | Savings payout, if the Pilot chooses it | Payout batches (v0.5.0)                        |
| April – July 2027           | Admissions (SPMB)                       | Admissions portal (v0.4.0)                     |
| June 2027                   | Semester report cards                   | Grading and report cards, e-Rapor/RDM (v0.6.0) |
| July 2027                   | New school year; Pilot evaluation       | Year rollover (v0.5.0), conversion proposal    |

## The full suite

Every capability Cendekia will offer, and the release that delivers it. Nothing on this list is left out of v1.0.0
except higher education, which stays a separate future product.

| Layer                  | Capability                                                                                                      | Release |
| ---------------------- | --------------------------------------------------------------------------------------------------------------- | ------- |
| **Platform**           | Sign-in, organisation tree, roles and permissions, entitlement, audit trail, privacy and consent                | v0.1.0  |
|                        | Notifications (in-app, email), approvals inbox, reports and exports                                             | v0.2.0  |
|                        | Self-serve sign-up, billing and metering, full tenant export                                                    | v0.3.0  |
|                        | Global search, task inbox, digital cards                                                                        | v0.4.0  |
|                        | Help centre and status page, success-criteria dashboard                                                         | v0.5.0  |
|                        | Hijri calendar and Arabic text                                                                                  | v0.6.0  |
|                        | Automation rules and student timeline, AI gateway, school website                                               | v0.7.0  |
|                        | Public API and webhooks, physical devices (RFID, attendance machines, kiosks)                                   | v0.8.0  |
|                        | Certified e-signature, dedicated and white-label deployment, kiosk mode, template gallery                       | v1.0.0  |
| **Core data** (free)   | Foundation, institution and unit profile; school years, levels, classes                                         | v0.1.0  |
|                        | Students, guardians, staff; spreadsheet import and export; numbering and custom fields                          | v0.1.0  |
|                        | Year rollover: promotion, graduation, new classes                                                               | v0.5.0  |
|                        | School committee                                                                                                | v1.0.0  |
| **12 daily modules**   | Student Finance: Savings                                                                                        | v0.2.0  |
|                        | Student Finance: fees (SPP), bills, payments, receipts, arrears                                                 | v0.3.0  |
|                        | Attendance · Communication · Admissions (SPMB)                                                                  | v0.4.0  |
|                        | Academics · Grading and Report Cards                                                                            | v0.6.0  |
|                        | Learning (LMS) · Exams (CBT) · Student Affairs · Administration and Services · Library · Quality and Leadership | v0.7.0  |
| **Institution packs**  | Preschool (PAUD/TK), madrasah (EMIS, RDM), tahfizh, diniyah                                                     | v0.6.0  |
|                        | Pocket money (boarding)                                                                                         | v0.8.0  |
|                        | Pesantren, vocational (SMK), inclusive and special needs, PKBM, courses (LKP), international curriculum         | v1.0.0  |
| **Operations packs**   | HR, payroll, institution accounting, canteen, cooperative and shop                                              | v0.8.0  |
|                        | Procurement, transport, nutrition, security, maintenance, events, health (Poskestren)                           | v1.0.0  |
| **Foundation modules** | Foundation profile, member units, consolidated dashboard, central policies, board access, one invoice           | v0.7.0  |
|                        | Consolidated finance (ISAK 35/335), levies and cross-subsidy, internal audit, central HR, central admissions    | v0.8.0  |
|                        | Foundation assets, donations, strategic planning                                                                | v1.0.0  |
| **Integrations**       | Email                                                                                                           | v0.2.0  |
|                        | Payment gateway (into the school's own account), bank statement import                                          | v0.3.0  |
|                        | WhatsApp Business (metered)                                                                                     | v0.4.0  |
|                        | Dapodik, EMIS, e-Rapor, RDM                                                                                     | v0.6.0  |
|                        | ARKAS, SIPLah, Coretax                                                                                          | v0.7.0  |
|                        | BPJS, tax (PPh 21), accounting exports                                                                          | v0.8.0  |
|                        | Google and Microsoft sign-in and classes, SNPMB/PDSS, PSrE                                                      | v1.0.0  |
| **Apps**               | Web app for every role, internal console                                                                        | v0.1.0  |
|                        | Mobile app for parents and teachers                                                                             | v0.4.0  |
|                        | Exam app (locked mode, offline local node)                                                                      | v0.7.0  |

### Shared engines

| Engine                    | First release | Used by                                                       |
| ------------------------- | ------------- | ------------------------------------------------------------- |
| Tenancy and permissions   | v0.1.0        | Everything                                                    |
| Import and export         | v0.1.0        | Core data, every module's lists, government formats           |
| Forms and custom fields   | v0.1.0        | Settings, admissions, surveys                                 |
| Ledger                    | v0.2.0        | Savings, fees, canteen, pocket money, coop, accounting        |
| Approvals (maker-checker) | v0.2.0        | Deductions, corrections, leave, procurement                   |
| Documents and PDF         | v0.2.0        | Passbooks, receipts, report cards, letters, certificates      |
| Notifications             | v0.2.0        | Every module                                                  |
| Reporting                 | v0.2.0        | Every module, foundation consolidation                        |
| Attendance capture        | v0.4.0        | Attendance, exams, clubs, staff check-in, boarding            |
| Scheduling                | v0.6.0        | Timetable, exams, clubs, duty rosters                         |
| Assessment                | v0.6.0        | Gradebook, CBT, admissions selection, tahfizh                 |
| Content                   | v0.7.0        | LMS, digital library, website                                 |
| Catalogue and inventory   | v0.7.0        | Library, assets, shop, canteen                                |
| AI gateway                | v0.7.0        | Report descriptions, question generation (opt-in, anonymised) |

## Releases

Sizes: S up to 3 days, M about a week, L two weeks, XL more than two weeks. Epic numbers become GitHub issues.

### v0.1.0 Platform foundation · Now

**Outcome:** the Pilot's data is in Cendekia and each user sees exactly what their role allows.
**Done when:** sign-in, roles, the organisation tree, core data and import work end to end on staging; the audit log,
daily backup and monitoring are on. Requirements: [spec 0002](specs/0002-core-platform-for-the-pilot.md).

| Epic                                  | Scope                                                                                                                        | Size |
| ------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- | ---- |
| EP-00 Repository scaffold             | Monorepo tooling, backend kernel and 42 module manifests, web and admin apps, shared packages, infra, CI, docs and specs     | M    |
| EP-01 Delivery pipeline               | First deploy to development and staging, migrations in the deploy, smoke tests                                               | S    |
| EP-02 Identity and sign-in            | Email and Google sign-in, account-to-person link, invitations, recovery, MFA for treasurer and admin                         | M    |
| EP-03 Organisation and tenancy        | Foundation, institution and unit screens, letterhead and officials, unit switcher, board read access                         | M    |
| EP-04 Roles and permissions           | Operator, treasurer, teller, homeroom teacher, principal, board; homeroom teacher → class scope                              | L    |
| EP-05 Entitlement and flags           | Active modules and student quota per foundation, read-only on lapse, menus driven by entitlement                             | M    |
| EP-06 Core data                       | Students with class history and transfers, guardians, staff, school years, levels and classes                                | L    |
| EP-07 Import and export               | Templates with validation, preview, duplicate detection and error report; CSV and Excel export                               | M    |
| EP-08 Audit and privacy               | Append-only activity log, sensitive-read log, consent records, data subject requests                                         | M    |
| EP-09 Settings                        | Numbering formats, custom fields, unit policy settings                                                                       | S    |
| EP-10 Operations baseline             | Encrypted daily backup and restore drill, uptime and error monitoring, incident runbook, tenant console                      | M    |
| EP-73 Web design system and app shell | Tokens and DESIGN.md, UI primitives, lint contract, shell with entitlement and lenses, page and chart kits, seeded demo mode | L    |

### v0.2.0 Savings live at the Pilot · Now

**Outcome:** every rupiah of student savings is traceable from the guardian's hand to its current holder.
**Done when:** Savings ([spec 0001](specs/0001-student-savings.md)) runs in production for the first unit and the
contract's activation criteria are met.

| Epic                            | Scope                                                                                                                   | Size |
| ------------------------------- | ----------------------------------------------------------------------------------------------------------------------- | ---- |
| EP-11 Ledger engine             | Append-only entries, reversing corrections, integer rupiah, no negative balances, nightly reconciliation                | M    |
| EP-12 Savings accounts          | One balance per student, statuses, history, passbook PDF                                                                | M    |
| EP-13 Collection                | Collective deposits by the homeroom teacher, blind count and handover, disputes, teller deposits, suggestions           | L    |
| EP-14 Cash custody and closing  | Custody accounts, shortages and surpluses, daily close and lock, treasurer inbox                                        | M    |
| EP-15 Deductions with approval  | Locked purpose list, guardian approval (app or PIN at the teller), per student or per class                             | L    |
| EP-16 Savings reports           | Student, class, unit and foundation reports; dormant accounts; reconciliation; weekly fraud report                      | M    |
| EP-17 Notifications             | In-app and email: invitations, resets, pending verifications, approval requests                                         | S    |
| EP-18 Compliance guardrails     | No interest, fees or loans; registered students only; regional check recorded before go-live                            | S    |
| EP-19 Pilot onboarding          | Data collection, import, roles, training material, activation record                                                    | S    |
| EP-75 Plans and prepaid credits | Plan catalogue, one prepaid credit balance per foundation for AI, WhatsApp and SMS at cost, top-ups verified by console | M    |

### v0.2.x Pilot proven · Now

**Outcome:** the contract's success criteria hold for two months of daily use.
**Done when:** ≥80% of treasurers and homeroom teachers are active weekly, reconciliation shows zero unexplained
differences and no critical incident stays open past 3 working days.

| Epic                          | Scope                                                                   | Size |
| ----------------------------- | ----------------------------------------------------------------------- | ---- |
| EP-20 Success measurement     | Data completeness, daily use, reconciliation rate, uptime, incident age | S    |
| EP-21 Monthly client report   | Usage and service report for the foundation                             | S    |
| EP-22 Hardening from real use | Fixes and workflow changes; reserve about 40% of capacity               | M    |

### v0.3.0 Commercial launch · Next

**Outcome:** a school signs up, picks modules, imports data, collects fees and is invoiced without a sales call.
**Done when:** a second school activates end to end on its own and pays its first invoice.

| Epic                       | Scope                                                                                                     | Size |
| -------------------------- | --------------------------------------------------------------------------------------------------------- | ---- |
| EP-24 Self-serve sign-up   | Price calculator, sign-up, unit setup wizard, module picker, sandbox data                                 | L    |
| EP-25 Billing and metering | Contracts, semester invoices, active-student metering, prepaid credits, tax invoices, BOSP-ready invoices | L    |
| EP-26 Student fees (SPP)   | Fee setup, discounts and waivers, bulk bills, cash desk, receipts, reminders, arrears                     | XL   |
| EP-27 Payment collection   | Gateway into the school's own merchant account (VA, QRIS), bank statement import and reconciliation       | L    |
| EP-34 Exit export          | Self-serve full export of data and documents in open formats                                              | S    |

### v0.4.0 Daily operations · Next

**Outcome:** parents and teachers use Cendekia every school day, not just on payment days.
**Done when:** attendance, messages and the admissions portal are live and the mobile app is in both app stores.

| Epic                        | Scope                                                                                           | Size |
| --------------------------- | ----------------------------------------------------------------------------------------------- | ---- |
| EP-28 Attendance            | Daily and per-lesson attendance (app, QR, kiosk, offline), staff check-in, leave, parent alerts | L    |
| EP-29 Communication         | Announcements, teacher–parent messages with service hours, WhatsApp credits, forms and surveys  | L    |
| EP-30 Admissions (SPMB)     | Branded portal, waves and tracks, documents, selection, announcement, conversion to student     | XL   |
| EP-31 Mobile app            | Parent (balance, approvals, bills, attendance) and homeroom teacher (deposits, attendance)      | XL   |
| EP-32 Digital cards         | Student and staff cards with QR, bulk print                                                     | S    |
| EP-33 Search and task inbox | One search box by permission; cross-module action inbox                                         | M    |

### v0.5.0 New school year · Next

**Outcome:** a school closes one year and opens the next without re-entering data, and all three Pilot units are live.
**Done when:** rollover passes on a copy of the Pilot's data, payout batches reconcile, and a load test at 1,000
students on a peak collection day meets the budgets.

| Epic                          | Scope                                                                | Size |
| ----------------------------- | -------------------------------------------------------------------- | ---- |
| EP-35 Year rollover           | New year, promotion and graduation, new classes, homeroom assignment | M    |
| EP-36 Savings payout          | Payout batches to guardians, closing on graduation or transfer       | M    |
| EP-37 Scale to 1,000 students | k6 load test, query budgets, report performance                      | S    |
| EP-23 Help centre             | Guides per role, FAQ, status page                                    | S    |

### v0.6.0 Academic core and madrasah · Later

**Outcome:** teachers produce the June 2027 report cards in Cendekia and export them to e-Rapor or RDM.
**Done when:** the Pilot's TK, MI and MTs each issue real report cards from Cendekia.

| Epic                           | Scope                                                                                                | Size |
| ------------------------------ | ---------------------------------------------------------------------------------------------------- | ---- |
| EP-38 Scheduling engine        | Slots, recurrence, rooms, clash detection                                                            | L    |
| EP-39 Academics                | Kurikulum Merdeka and madrasah curriculum, timetable, teaching load, teaching journal                | XL   |
| EP-40 Assessment engine        | Items, scores, rubrics, question bank model                                                          | L    |
| EP-41 Grading and report cards | Gradebook, remedial, AI-drafted descriptions approved by teachers, templates, e-Rapor and RDM export | XL   |
| EP-42 Preschool                | Drop-off and pickup, daily notes, development observation, narrative report                          | L    |
| EP-43 Madrasah pack            | EMIS sync, RDM, Hijri calendar, Arabic text, tahfizh and diniyah tracking                            | XL   |
| EP-44 Dapodik assistant        | Readiness check before cut-off, government-format exports                                            | M    |

### v0.7.0 Complete bundle · Later

**Outcome:** a school can buy all 12 daily modules as one bundle and a foundation sees every unit side by side.
**Done when:** every daily module is sellable behind entitlement with a price line, and the foundation dashboard is live.

| Epic                          | Scope                                                                                      | Size |
| ----------------------------- | ------------------------------------------------------------------------------------------ | ---- |
| EP-45 Exams (CBT)             | Question bank, packages, locked exam app, server timer, offline local node, item analysis  | XL   |
| EP-46 Learning (LMS)          | Classes from the timetable, low-data materials, assignments, quizzes, moderated discussion | XL   |
| EP-47 Student affairs         | Discipline points, counselling (restricted), clubs, OSIS e-voting, achievements, PIP/KIP   | XL   |
| EP-48 Administration          | Graduation documents, letters, archive, master register, assets, health room, school meals | XL   |
| EP-49 Library                 | Catalogue, circulation with kiosk, digital library, SLiMS and INLISLite import             | L    |
| EP-50 Quality and leadership  | RKAS and BOSP bookkeeping, ARKAS, SIPLah, Coretax, self-evaluation, principal dashboard    | XL   |
| EP-51 Foundation basics       | Profile, member units, consolidated dashboard, central policies, board scopes, one invoice | L    |
| EP-52 Automation and timeline | Event catalogue, if-then rules, student timeline across modules                            | M    |
| EP-53 AI gateway              | Managed providers, anonymisation, per-unit switch, metered credits                         | M    |
| EP-54 School website          | Static site per school or foundation, news from announcements                              | M    |

### v0.8.0 Operations and foundation finance · Later

**Outcome:** a foundation runs staff, payroll and consolidated finance for all its units in Cendekia.
**Done when:** payroll runs for one full month at the Pilot and consolidated ISAK 35 statements balance.

| Epic                           | Scope                                                                            | Size |
| ------------------------------ | -------------------------------------------------------------------------------- | ---- |
| EP-55 HR                       | Org chart, contracts and decrees, leave, BPJS, teacher certification eligibility | L    |
| EP-56 Payroll                  | Pay components, per-lesson pay, PPh 21, payslips, Coretax and BPJS exports       | XL   |
| EP-57 Institution accounting   | Chart of accounts, journals, ISAK 35 statements, budget vs actual, period close  | XL   |
| EP-58 Canteen and pocket money | Multi-stall POS, card or balance payment, parent limits                          | L    |
| EP-59 Cooperative and shop     | Members, coop savings, profit share, uniform and book shop                       | L    |
| EP-60 Foundation finance       | Consolidation, levies, cross-subsidy, internal audit                             | XL   |
| EP-61 Central admissions       | One portal for all units, internal-student priority                              | M    |
| EP-62 Physical devices         | RFID and NFC cards, attendance machines, kiosks                                  | M    |
| EP-63 Developer platform       | Public API keys, webhooks, sandbox, logs                                         | L    |

### v1.0.0 Complete product · Later

**Outcome:** every kind of Indonesian school and foundation can run its whole year in Cendekia.
**Done when:** every capability in [the full suite](#the-full-suite) is live behind entitlement, priced and in the
export; the cross-module flow admission → student → fees → attendance → report card → graduation passes end to end;
the public API is frozen under SemVer.

| Epic                           | Scope                                                                                                           | Size |
| ------------------------------ | --------------------------------------------------------------------------------------------------------------- | ---- |
| EP-64 Pesantren                | Boarding, dormitories, health post                                                                              | L    |
| EP-65 Inclusive education      | Needs assessment, individual learning plans, accommodations across modules                                      | L    |
| EP-66 PKBM                     | Paket A/B/C, rolling intake, tutors per session                                                                 | M    |
| EP-67 Courses (LKP, bimbel)    | Programmes, cohorts, per-programme billing, certificates                                                        | M    |
| EP-68 Vocational (SMK)         | Internships (PKL), competency tests, teaching factory, job board                                                | L    |
| EP-69 International curriculum | Cambridge and IB scales, bilingual reports                                                                      | M    |
| EP-70 Remaining operations     | Procurement, transport, nutrition, security, maintenance, events, donations, foundation assets and strategy     | XL   |
| EP-71 Platform completion      | PSrE e-signature, dedicated and white-label deployment, Google and Microsoft, SNPMB/PDSS, committee, kiosk mode | XL   |
| EP-72 Release acceptance       | Full regression, cross-module flows, load test, security review, API freeze                                     | M    |

## Cross-cutting tracks

These run through every release and are part of each epic's definition of done.

| Track                        | Guarantee                                                                                         |
| ---------------------------- | ------------------------------------------------------------------------------------------------- |
| Pay for what you use         | Entitlement, price line, read-only on lapse, included in the export                               |
| Low bandwidth and offline    | Page-weight budget, offline queues for attendance, deposits and exams, low-end Android            |
| Privacy and child protection | A DPIA for every module with sensitive data (counselling, health, biometrics), retention, consent |
| Accessibility and language   | WCAG 2.2 AA, Indonesian first, English, Arabic for religious content, Hijri dates                 |
| Regulation calendar          | Yearly rule tables (BOSP limits, tax rates, teacher workload) and government deadlines            |

## Dependencies outside our control

| Dependency            | Why it cannot be rushed                                                       | Mitigation                                             |
| --------------------- | ----------------------------------------------------------------------------- | ------------------------------------------------------ |
| Pilot proof           | The contract requires two months of daily use                                 | Go live before semester 2; count from January 2027     |
| Client data           | Activation needs complete student, guardian and staff data                    | Send import templates before v0.1.0                    |
| School calendar       | Admissions, rollover and report cards are proven only when they happen        | Prove on staging with seeded data first                |
| Third-party approvals | Payment gateway KYC per school, WhatsApp Business, app stores, PSrE contracts | Apply early; ship switched off until approved          |
| Government formats    | e-Rapor, RDM, EMIS, Dapodik, ARKAS and Coretax templates change yearly        | Collect official templates; version importers          |
| SIPLah listing        | Public schools buy through SIPLah                                             | Apply before v0.7.0                                    |
| Review capacity       | One owner reviews every release                                               | Review outcomes per release; reset dates from velocity |

## Versioning

- One SemVer version for the whole product; tags `vX.Y.Z` on `main`.
- Three long-lived branches: `develop` (default; every story PR is squash-merged here and closes its issues),
  `staging` (what runs on staging) and `main` (what runs in production). A release is a pull request from `develop`
  to `staging`, then from `staging` to `main`, each merged with a merge commit so the branches keep one history.
  A hotfix branches from `main`, merges there, and is merged back into `develop`.
- A minor release closes a milestone; patches are fixes only and ship any day; v1.0.0 freezes the public API, after
  which a breaking contract change needs a new major.
- Features merge dark behind entitlement and flags, so a late epic moves to the next release instead of holding one.
- A merge to `staging` deploys to staging, smoke tests pass, Fariz approves the `staging` to `main` pull request,
  then the tag on `main` deploys production. Release notes come from Conventional
  Commits, grouped by module.

## Decisions needed

| #   | Decision                                                                | Suggested answer                                               |
| --- | ----------------------------------------------------------------------- | -------------------------------------------------------------- |
| D1  | Accept this order (fees and payments before attendance and admissions)? | Yes: Indonesian competitors grew by leading with fees or exams |
| D2  | Does the Pilot's 2-month count start in semester 2?                     | Yes; confirm with the foundation in writing                    |
| D3  | Savings payout before Lebaran 2027 or at year end?                      | Ask the Pilot; build for either in v0.5.0                      |
| D4  | Mobile app: one app with roles, or separate parent and teacher apps?    | One app with roles, matching the web app                       |
| D5  | Which payment gateway to apply to first?                                | Decide in a spec before v0.3.0 on fees and school onboarding   |

## Backlog

GitHub is the source of truth for the backlog: one milestone per release, one Epic issue per `EP-nn`, one Story
sub-issue per `ST-nn.m`. Stories come from the **Stories** table of each spec, so requirements live in exactly one
place: the spec. This section says how work is broken down and how it flows; it holds no stories.

### How work is broken down

| Level | What it is                                                                                     | Size limit                                         | Done when                                                       |
| ----- | ---------------------------------------------------------------------------------------------- | -------------------------------------------------- | --------------------------------------------------------------- |
| Epic  | One outcome for a module or engine (`EP-13 Collection`), delivered in one release, with a spec | Fits one sprint; otherwise split into two epics    | All its stories are done and the release demo shows the outcome |
| Story | One pull request: the contract, a backend slice or a web slice of a spec                       | S ≤ half a day, M ≤ 1 day, L ≤ 2 days; XL is split | Every acceptance criterion it lists passes as an automated test |

IDs: epic `EP-13`; story `ST-13.2`; `ST-13.0` is always the epic's contract story. Acceptance criteria are the spec's
`AC-nnn`, and each names its case from the matrix below.

### How work flows

Process matches risk. Every change gets a lane before work starts:

| Lane | Change                                                                         | Needs                                                                  |
| ---- | ------------------------------------------------------------------------------ | ---------------------------------------------------------------------- |
| 0    | Typo, config value, one-file fix with an obvious check                         | The project's checks                                                   |
| 1    | Inside one module, reversible, no contract or schema change                    | A short goal, behaviours and check in the issue                        |
| 2    | New feature, several modules, API or schema change, new dependency             | Approved spec, contract story first, reviewer who did not build it     |
| 3    | Money, sign-in, permissions, children's personal data, destructive data, infra | Lane 2 plus a threat model in the spec and Fariz's approval to release |

1. **Spec.** Written to the [conventions](specs/conventions.md), reviewed by someone who did not write it, and approved
   by Fariz (`Status: Approved by Fariz, <date>`). Releases v0.6.0 and later have [briefs](specs/briefs/README.md)
   until the sprint before they start.
2. **Contract story** (`ST-nn.0`). Operations as stubs returning 501, then `pnpm gen`. When it merges, backend and web
   stories of the epic start in parallel against the generated client.
3. **Stories.** Follow the [pull-request workflow](../CONTRIBUTING.md#workflow) for grouping stories and linking issues.
   List the ACs each PR proves and paste each check's result.
4. **Review.** A reviewer that has not seen the build checks the diff against the spec's ACs; Lane 3 also gets the
   security review ([review criteria](#definition-of-done-a-story-is-done-when)).
5. **Release.** Follow the [release PR sequence](../CONTRIBUTING.md#releases). Fariz approves production.

#### Case matrix

Every story is checked against these cases during refinement. A story lists each case that applies; a case that does
not apply is skipped on purpose, not by accident. This is how the backlog covers the many real situations a school
produces.

| Case | Covers                                                                                           |
| ---- | ------------------------------------------------------------------------------------------------ |
| C1   | Happy path: the normal flow works end to end                                                     |
| C2   | Validation: missing, malformed or out-of-range input is refused with a clear Indonesian message  |
| C3   | Permission: a role without the right gets 403, and the menu does not show the action             |
| C4   | Tenancy: data of another unit can never be read or written, even with a forged `X-Unit-ID`       |
| C5   | Concurrency and retries: double submit, two staff at once and network retries do not duplicate   |
| C6   | Money and limits: integer rupiah, no negative balances, limits from policy                       |
| C7   | Audit: the action writes an audit record with actor, role, unit, time, source and old → new      |
| C8   | Notice: the people who must know (guardian, approver, treasurer) are told                        |
| C9   | Entitlement: with the module off or lapsed, the feature is hidden or read-only                   |
| C10  | Weak network: slow or dropped connections lose no input and show a clear state                   |
| C11  | Reports and export: the data appears in its reports and exports correctly                        |
| C12  | Usability: works on a low-end Android phone screen, keyboard and screen reader, plain Indonesian |

#### Definition of ready (a story may enter a sprint when)

- It has a user, a goal and a reason, and its acceptance cases from the matrix.
- Its dependencies (engine, other stories, decisions D1–D5, outside approvals) are done or not needed.
- It fits the size limit.

#### Definition of done (a story is done when)

- Every acceptance case is an automated test, and it passes.
- `modcheck`, lint, the RLS isolation test for every new table and the generated-contract diff pass.
- A reviewer that has not seen the build checks the change against the story.
- It is behind entitlement or a feature flag, its strings are Indonesian, and the guide for its role is updated.
- It is deployed to staging and shown in the sprint demo.

#### Sprint rhythm

One-week sprints, Monday to Friday. Monday: planning (pick ready stories for the release). Every day: a written
stand-up in `HANDOFF.md`. Friday: demo, release tag and retrospective. Stories for the next release are refined
during the current sprint, so each sprint starts with ready stories.

#### GitHub setup

- Repository `cendekia-app/platform`; Project **Cendekia delivery** (organisation project 2). Priority, Effort,
  Start date and Target date are organisation issue fields, so they show on the issue itself too. Fields:
  - Status: Backlog (planned), Ready (dependencies merged), In progress (on a branch), In review (PR open), Blocked
    (waits on an outside input or Fariz), Done (merged and verified).
  - Priority: Urgent (critical path of the release), High (needed for the release), Medium, Low. Pilot contract
    stories are Urgent and other Pilot stories High; v0.3.0–v0.5.0 Medium; later releases Low.
  - Effort: Low (under a day, story size S), Medium (one PR, M), High (several PRs or unknowns, L, XL and epics).
  - Iteration: one-week sprints starting Monday.
  - Risk (issues labelled `safety`): Correctness, Security, Money, Tenancy, Provider failure, Performance, Cost, Compliance.
  - Workstream: Foundation, Persistence, Identity, Core data, Ledger, Finance, Academic, Engagement, API, Surfaces,
    Platform, Quality, Growth.
  - The release is the issue's milestone; parent issue and sub-issue progress come from the epic links.
- Views: All items (backlog table), Delivery board (kanban by Status), Workstreams, Critical path and active work
  (open Urgent and High items past Backlog), Roadmap (epics by milestone) and High-risk operations (Security, Money,
  Tenancy).
- Built-in workflows (enabled): item added to project, auto-add sub-issues, pull request linked to issue, pull request
  merged, item closed, auto-close issue. They keep Status in step with issues and PRs; check their target status in
  the project's Workflows settings before changing the Status options.
- One milestone per release (`v0.2.0 Savings live at the Pilot`); due dates are set from measured velocity.
- Epics use the issue type Feature and stories use Task, linked as sub-issues of their epic, with GitHub "blocked by"
  links from the spec's Depends on column.
- Labels stay few; the rest is structure: issue type for epic or story, Effort for size, the milestone for the
  release, "blocked by" for blocking. The labels, defined in `.github/labels.yml`:
  - Kind: `bug`, `feature`, `debt`, `security`, `breaking`, `dependencies` (release notes group by these).
  - Risk: `safety` (money, sign-in, children's data or the tenant boundary; Lane 3, the owner reviews) and `contract`
    (a contract story that unblocks backend and web).
  - Severity, for bugs: `sev1`, `sev2`, `sev3`.
  - Area: `area:<backend|web|admin|mobile|packages|infra|ci|docs|tools>`, set on pull requests from the changed paths.
  - Triage: `needs-triage`, `good first issue`, `help wanted`, `question`, `duplicate`, `wontfix`.

#### Epics and their specs

[EP-74 (#533)](https://github.com/cendekia-app/platform/issues/533) tracked web prototype parity until 28 December 2026. Since then the epic of each module
owns its screens.
Use [0031](specs/0031-web-design-system-and-app-shell.md) for the shell and each feature spec for its behaviour.

| Release       | Epics and specs                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| ------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| v0.1.0        | EP-00 scaffold · EP-01, EP-10 [0002](specs/0002-core-platform-for-the-pilot.md) · EP-02 [0003](specs/0003-identity-and-sign-in.md) · EP-03 [0004](specs/0004-organisation-and-tenancy.md) · EP-04 [0005](specs/0005-roles-and-permissions.md) · EP-05 [0006](specs/0006-entitlement-and-feature-flags.md) · EP-06 [0007](specs/0007-school-structure-and-people.md) · EP-07 [0008](specs/0008-import-and-export.md) · EP-08 [0009](specs/0009-audit-and-privacy.md) · EP-09 [0010](specs/0010-settings-and-numbering.md) · EP-73 [0031](specs/0031-web-design-system-and-app-shell.md) |
| v0.2.0        | EP-11 [0011](specs/0011-ledger-engine.md) · EP-12, EP-13, EP-18 [0001](specs/0001-student-savings.md) · EP-14 [0012](specs/0012-cash-custody-and-daily-close.md) · EP-15 [0013](specs/0013-deductions-approval-and-withdrawals.md) · EP-16 [0014](specs/0014-savings-reports-and-reconciliation.md) · EP-17 [0015](specs/0015-notifications.md) · EP-19 [0016](specs/0016-pilot-onboarding-and-proof.md) · EP-75 [0032](specs/0032-plans-and-prepaid-credits.md)                                                                                                                       |
| v0.2.x        | EP-20, EP-21, EP-22 [0016](specs/0016-pilot-onboarding-and-proof.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| v0.3.0–v0.5.0 | Specs 0017–0030, listed in the [spec index](specs/README.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| v0.6.0–v1.0.0 | [Release briefs](specs/briefs/README.md); full specs are written the sprint before each release                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |

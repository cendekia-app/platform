# Cendekia PRD

| Field   | Value                                                                                                       |
| ------- | ----------------------------------------------------------------------------------------------------------- |
| Status  | Draft for review; nothing here is approved until Fariz signs it off                                         |
| Owner   | Fariz                                                                                                       |
| Updated | 7 December 2026                                                                                             |
| Detail  | Requirements in [docs/specs](docs/specs/README.md); technical decisions in [docs/adrs](docs/adrs/README.md) |

This document answers what Cendekia is, why it is worth building, how success is measured, who it is for, what it
looks like, how it is tested with real schools, and when it ships. Feature-level requirements live in the specs.

## Description: What is it?

Cendekia is a cloud school management platform for Indonesian schools and madrasah, public and private, and the
foundations (yayasan) that run private ones. A school buys only the modules it uses, priced per active student per
month and invoiced each semester; the platform and core data are free. Every module shares one record per student,
guardian and staff member, and a foundation sees all its units in one place. Money never passes through Cendekia:
finance modules record what the school's own treasurer receives and pays.

## Problem: What problem is this solving?

Schools run on systems that do not fit them. All-in-one suites force the school to follow the software's workflow and
charge for modules it never uses; finance-only tools and spreadsheets leave the same student data typed into several
places, including the mandatory government systems (Dapodik, EMIS, e-Rapor, ARKAS). Teachers lose teaching time to
administration, foundations cannot see their units side by side, and parents have no proof of what happens to the
money they hand over.

## Why: How do we know this is a real problem and worth solving?

| Signal                                                                                                            | Source                                   |
| ----------------------------------------------------------------------------------------------------------------- | ---------------------------------------- |
| 83.4% of teachers said the national teaching platform added digital admin burden                                  | P2G survey, December 2023                |
| Edulink, the most used suite after Pijar Sekolah, states that its features and modules cannot be customised       | Edulink pricing page                     |
| Suites are sold whole: Pijar about Rp20,000, SkoolaCloud Rp7,500, Edulink Rp4,000–18,000 per student per month    | Published prices, December 2026          |
| A foundation with three units keeps savings on paper and cannot reconcile cash between the people who handle it   | Field research at the Pilot, 2026        |
| Children's data in spreadsheets is a liability now that the Personal Data Protection Law (UU 27/2022) is in force | In force since October 2024              |
| A foundation signed a contract before the product existed                                                         | Pilot contract, revised 20 November 2026 |

No user has ranked these problems yet; interviews at the Pilot will (open question 2).

Why now: the switch from PPDB to SPMB and the new school-meal and mentoring rules force schools to change tools
anyway, and AI-assisted development lets a small team build a full suite at a price small schools can afford.

## Success: How do we know if we've solved this problem?

| Metric                                             | Target          | By                |
| -------------------------------------------------- | --------------- | ----------------- |
| Submitted student and class data recorded          | ≥95% (contract) | Activation        |
| Treasurers and homeroom teachers active each week  | ≥80% (proposed) | Every Pilot week  |
| Unexplained differences between ledger and cash    | 0               | Monthly           |
| Critical incidents open longer than 3 working days | 0 (contract)    | Monthly           |
| Availability                                       | ≥99% (contract) | Monthly           |
| Pilot converts to a paid contract                  | Signed          | July 2027         |
| Net revenue retention                              | ≥110%           | From year 2       |
| Cost to serve a Complete-bundle student            | ≤Rp575 a month  | Commercial launch |

Targets without "(contract)" are proposals for Fariz to confirm. The 80% weekly-use target is a proposed target, to
be written into the contract; until it is, the contract's own criteria decide the Pilot. Revenue and school-count
targets are not set yet (open question 6).

## Audience: Who are we building for?

| Segment                               | Buyer                                                  | How they pay                                             |
| ------------------------------------- | ------------------------------------------------------ | -------------------------------------------------------- |
| Private schools and their foundations | Foundation board or treasurer; principal if standalone | Contract and invoice                                     |
| Public schools and state madrasah     | Principal, within local-government or ministry rules   | BOSP grant funds through SIPLah (government marketplace) |

Private foundations are expected to be most early customers, because they decide faster and the first client is one;
public schools follow once Cendekia is listed on SIPLah.

| User             | Job to be done                                                                     |
| ---------------- | ---------------------------------------------------------------------------------- |
| Treasurer        | Close the day's cash with no unexplained difference, so every rupiah can be proven |
| Homeroom teacher | Record a whole class's deposits in the time it takes to read the list              |
| Operator         | Enter student data once, so no module or government system asks for it again       |
| Principal        | Approve the purpose list and corrections with the facts on one screen              |
| Foundation board | See every unit side by side, read-only                                             |
| Guardian         | Get proof of every deposit and deduction, and approve deductions and withdrawals   |

**The Pilot** is the first client: a foundation in Cirebon with a kindergarten (TK), an MI and an MTs, contracted for
the Core and Savings modules for 1,000 students across its units. Client-facing text calls it "uji coba".

## What: Roughly, what does this look like in the product?

**Principles.** Follow the school's work cycle, not the org chart. One web app and one mobile app, with roles inside.
Day one works: import from a spreadsheet, Dapodik or EMIS. Configuration, not custom code. Each module stands alone
and gets better in combination. Built for low-end Android and weak connections. Strictest privacy by default. Plain
Indonesian with current official terms.

**Structure.** Foundation → institution → unit; one student can belong to several institutions of one foundation.

| Layer                  | Contents                                                                                                                                                                                                         | Sold as                                      |
| ---------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------- |
| Platform and core data | Sign-in, roles, audit trail, privacy, notifications, documents; students, guardians, staff, classes, import                                                                                                      | Free with any module                         |
| 12 daily modules       | Academics, Attendance, Grading and Report Cards, Learning (LMS), Exams (CBT), Student Finance (with Savings), Communication, Student Affairs, Administration, Library, Admissions (SPMB), Quality and Leadership | Per module, or all 12 as the Complete bundle |
| Institution packs      | Tahfizh, diniyah, boarding, vocational, preschool, inclusive, PKBM, courses                                                                                                                                      | Per module                                   |
| Operations packs       | HR, payroll, accounting, procurement, canteen, cooperative, transport                                                                                                                                            | Per employee, outlet or rider                |
| Foundation modules     | Consolidated dashboard and finance, central admissions, planning                                                                                                                                                 | Per foundation                               |
| Integrations           | Dapodik, EMIS, e-Rapor, ARKAS, SIPLah, payment gateways, WhatsApp                                                                                                                                                | Free, bundled or metered                     |

**First release (the Pilot).** Core platform ([spec 0002](docs/specs/0002-core-platform-for-the-pilot.md)) and Savings
([spec 0001](docs/specs/0001-student-savings.md)): one balance per student for school costs, collective deposits by
the homeroom teacher verified by the treasurer, daily close and reconciliation, and reports for the principal and
foundation. Deductions and withdrawals follow in v0.2.x: the guardian approves each one with a PIN at the teller desk
(approval in the app comes with v0.4.0), a withdrawal above the unit's threshold also needs the treasurer as second
approver, and the principal approves the list of purposes a deduction may be for. There is no approvals engine in the
Pilot: each module keeps its own maker-checker on one shared rule (the approver is never the requester, and both are
audited); the shared engine and inbox arrive with v0.4.0. Out of scope: other modules, the mobile app, parent logins,
payment gateways, WhatsApp.

The first unit goes live on Tuesday 5 January 2027, the day the two-month count starts. The second and third units go
live during v0.2.x; a unit goes live after the previous unit has had a clean week.

**Price.** Per active student per month on an annual contract. This is a proposal; the list of 20 October 2026
(Complete bundle Rp4,000) stays until Fariz accepts it.

| Module                                    | Rp        |
| ----------------------------------------- | --------- |
| Student Finance (with Savings)            | 700       |
| Grading and Report Cards; Exams (CBT)     | 500 each  |
| Academics; Attendance; Administration     | 300 each  |
| Quality and Leadership                    | 250       |
| Student Affairs                           | 200       |
| Learning (LMS); Communication; Admissions | 150 each  |
| Library                                   | 100       |
| **Complete bundle (all 12)**              | **2,800** |

- Each module costs at most 10% of the value it creates for the school, less than any free alternative, and at least
  5 times its cost to serve. For the same scope the Complete bundle is 30–39% below Edulink, the cheapest per-student
  rival; schools that need only a few modules pay 74–82% less.
- Discounts come only from published rules: 3–5 modules 10%, 6–11 modules 15%; 501–1,500 students 10%, above 1,500
  20%.
- Contracts: 2 years ×0.9, 1 year ×1.0, one semester ×1.3 plus a Rp1,500,000 onboarding fee (credited on upgrade); no
  monthly plan; floor Rp150,000 per unit per month. Short contracts cost more because onboarding costs the same and a
  cheap short contract is the easiest way for a competitor to study the product.
- Extras (WhatsApp, SMS, AI) are prepaid credits at cost. A lapsed module turns read-only and stays exportable.
- Pilot: Rp2,500 per student per month (Rp30 million a year at 1,000 students). Term 1 fee Rp6,000,000, accepted but
  unpaid as of 22 November 2026.

**Trust.** Built for UU PDP and ready for ISO 27001 and 27701; data stored in Singapore; row-level security per unit;
append-only ledgers; every sensitive read logged. The product resists scraping and AI-assisted cloning through
verified sign-up, server-side business rules, unpublished API contracts and bot controls.

## How: What is the experiment plan?

The Pilot is the experiment. It tests three hypotheses before Cendekia is sold to anyone else:

| Hypothesis                                                         | Measured by                                             | If it fails                               |
| ------------------------------------------------------------------ | ------------------------------------------------------- | ----------------------------------------- |
| Treasurers and homeroom teachers use it daily without being pushed | Weekly active staff ≥80% for 2 months (proposed target) | Watch them work and fix the slowest flow  |
| Cash and records reconcile with no unexplained difference          | Monthly reconciliation report                           | Stop new features until they do           |
| The foundation will pay to keep it and add modules                 | Conversion in July 2027; modules requested              | Revisit scope and price before the launch |

Alongside it: 5–8 interviews at the Pilot to rank the problems, a time study of collective deposits to replace the
value estimates behind the prices, and a willingness-to-pay survey (Van Westendorp) with 20–30 schools before the
price list is published.

## When: When does it ship and what are the milestones?

Each release is a GitHub milestone named after its version; [ROADMAP.md](docs/ROADMAP.md) has the outcome, exit criteria and
epics of every release. Versions follow SemVer for the whole product; v1.0.0
means every module below is live and the API is frozen. The Pilot milestones are due 22 December 2026 (v0.1.0),
5 January 2027 (v0.2.0) and 5 March 2027 (v0.2.x); later dates are set on the milestones from measured velocity.
Work merges to `develop`, a release moves `develop` to `staging` and then `staging` to `main`, and production deploys
from a tag on `main` after Fariz approves it.

| Release | Contents                                                                                       |
| ------- | ---------------------------------------------------------------------------------------------- |
| v0.1.0  | Platform foundation: sign-in, organisation, roles, audit trail, import, transactional email    |
| v0.2.0  | Savings live at the Pilot (first unit)                                                         |
| v0.2.x  | Pilot proven: deductions and withdrawals, custom fields, the second and third units            |
| v0.3.0  | Commercial launch: student fees and payments, self-serve sign-up and billing                   |
| v0.4.0  | Attendance, communication, admissions, parent mobile app                                       |
| v0.5.0  | School-year rollover, savings payout batches, scale to 1,000 students, Help centre             |
| v0.6.0  | Academics, grading and report cards, preschool, madrasah (EMIS, RDM, tahfizh, diniyah)         |
| v0.7.0  | The rest of the 12 daily modules: the Complete bundle                                          |
| v0.8.0  | Operations (HR, payroll, accounting, canteen, cooperative) and consolidated foundation finance |
| v1.0.0  | Remaining packs (vocational, pesantren, special needs, PKBM, courses) and integrations         |

## Non-goals

- Holding, moving or settling money; interest, profit share, fees or loans on savings.
- Goal-based savings (targets, lock dates).
- Per-customer code: dedicated and white-label deployments run the same code.
- Higher education.
- Leaderboards, ads, commercial profiling or addictive mechanics for students.
- Withholding report cards, diplomas or exams over unpaid fees.

## Risks and open questions

| Risk                                                         | Mitigation                                                                   |
| ------------------------------------------------------------ | ---------------------------------------------------------------------------- |
| Scope far beyond one developer                               | Hold v0.2.0 to the Pilot contract; build shared engines once; use generators |
| One client, first invoice unpaid                             | Track payment; keep a demo ready; talk to other foundations now              |
| A ledger error or data leak destroys trust                   | Database-enforced ledger, daily reconciliation, isolation tests, audit log   |
| Regulatory challenge to school savings (Banking Law Art. 46) | Guardrails, regional check before go-live, legal opinion before scaling      |
| Prices do not fit the market                                 | Survey and Pilot data before publishing the list                             |

| #   | Open question                                                                                  | Suggested answer                                       |
| --- | ---------------------------------------------------------------------------------------------- | ------------------------------------------------------ |
| 1   | Are private foundations most early buyers, and when do public schools follow?                  | Interviews at the Pilot                                |
| 2   | Which problems matter most?                                                                    | 5–8 interviews at the Pilot                            |
| 3   | Adopt the proposed price list?                                                                 | Yes, after the survey and the time study               |
| 4   | What does the Pilot's Rp2,500 cover after the Pilot: Core and Savings, or the Complete bundle? | Write it into the follow-up contract                   |
| 5   | Can schools pay subscriptions from BOSP grant funds?                                           | Check Permendikdasmen 8/2026 before claiming it        |
| 6   | Revenue and school-count targets for 12 months                                                 | Set before v0.3.0; break-even is about 27,000 students |
| 7   | Is PSE registration done?                                                                      | Confirm before real data                               |

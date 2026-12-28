# 0052. A school signs up

Status: Adopted for build under Fariz's delegation, 25 December 2026; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.3.0
Epics: EP-24
Modules: billing, auth, access, apps/frontend/web, apps/frontend/admin
Depends on: 0003 (sign-in), 0004 (foundations and units), 0005 (onboarding grant), 0006 (agreements), 0008 (import), 0032 (plans), 0051 (invoices)
Updated: 2026-12-25

## Objective

A school sees what Cendekia would cost, asks to join and follows its request. Cendekia checks the school and prepares it,
and the school's first operator gets in. This is the first part of [0017](0017-self-serve-sign-up.md). The rest of 0017
stays a draft.

## Evidence and assumptions

- 0017 lets a school start a trial by itself when it can prove its legal standing with uploaded deeds. The onboarding
  runbook and 0004 FR-027 already require a person to look a school up in the official register before its unit exists, and
  a new operator can see children's data. So a person accepts every school, and no deed has to be uploaded to ask.
- The console already creates foundations, institutions, units, agreements and module activations, and may invite the first
  operator of a unit that has none (0005 FR-022). Only the request itself was missing.
- Prices are not public: the PRD keeps the price list a proposal until Fariz accepts it. A plan is therefore shown only
  when console staff publish it.

## Non-Goals

- Trials without staff, uploaded deeds, phone codes, online acceptance of legal texts, sample data and online payment. 0017
  describes them.
- Sending email about the request. The page shows its state; staff contact the school themselves.

## Requirements

- FR-001: When somebody opens the sign-up page, billing shall show the published, active plans without signing in.
- FR-002: The page shall estimate the cost per month from the number of students per unit, by the rule an invoice uses
  (0051 BR-001 and BR-002) for a whole month, and name the onboarding fee apart.
- FR-003: When a signed-in person with a verified email address sends the form, billing shall keep one open request for them:
  foundation, 1 to 10 units with level, NPSN or NSM and number of students, the modules they want, a plan, and their name,
  role and phone number.
  A unit has any level of 0004 except the office of a foundation, so MDT, PKBM and LKP may ask too.
- FR-004: While a request is open, its sender may change or cancel it. An edit names the request ID and version the sender read. Nobody else outside the console may read it.
- FR-005: Console staff shall see the requests, oldest open first, and accept one for a foundation that exists, or decline it
  with a reason the sender reads.
- FR-006: When a request is declined or cancelled, billing shall erase the name, role, phone number and email address in the
  same transaction.
- FR-007: For an accepted request the console shall show what is still to do per unit: the agreement, the unit, its
  basic data (`core`) and the first operator. It reads the state from the foundation itself and fills the existing forms from the request.
- FR-008: Console staff shall invite the first operator of a unit in one form. It uses the onboarding grant, the staff record
  and the invitation that exist, each by its own module.
- FR-009: Accepting and declining shall be recorded in the audit trail.
- FR-010: While `billing.self_serve_signup` is off, billing shall show no plans and accept no request. A sender can still read
  or cancel an earlier one.

## Business Rules

- BR-001: A person sends at most 5 requests in 30 days.
- BR-002: A changed or accepted request that a decision has overtaken is refused, never silently replaced.
- BR-003: The request keeps no Clerk user ID, only a one-way key of it.

## Non-Functional Requirements

- NFR-001: The price page works without an account and holds no personal data.
- NFR-002: The database, not only the code, keeps one person's request from another.

## UI/UX

- UX-001: `/sign-up` on the web: plans and an estimate first, then "Ajukan sekolah". Signing in comes after the estimate, and
  the typed numbers survive it.
- UX-002: The form has three short parts: the schools, what they need, who we may contact. After sending, the same address
  shows the request, its state and what happens next.
- UX-003: `/sign-ups` in the console: a list, and a sheet with the request and the steps that remain. A unit whose NPSN or NSM
  already exists is marked before anything is created.

## Contract

| Operation            | Method and path                          | Permission                          | Problems                                                                                                   |
| -------------------- | ---------------------------------------- | ----------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `listPublishedPlans` | GET /signup/plans                        | public                              | `signup-closed`                                                                                            |
| `getMySignup`        | GET /signup                              | `billing.signup_application.read`   | `not-found`                                                                                                |
| `sendSignup`         | PUT /signup                              | `billing.signup_application.submit` | `signup-closed`, `signup-accepted`, `signup-decided`, `signup-limit`, `email-unverified`, `plan-not-found` |
| `cancelMySignup`     | POST /signup/cancel                      | `billing.signup_application.cancel` | `not-found`, `signup-decided`                                                                              |
| `listSignups`        | GET /console/signups                     | `billing.signup_review.read`        |                                                                                                            |
| `getSignup`          | GET /console/signups/{signupId}          | `billing.signup_review.read`        | `not-found`                                                                                                |
| `acceptSignup`       | POST /console/signups/{signupId}/accept  | `billing.signup_review.decide`      | `signup-decided`, `foundation-not-found`                                                                   |
| `declineSignup`      | POST /console/signups/{signupId}/decline | `billing.signup_review.decide`      | `signup-decided`                                                                                           |
| `getUnitOnboarding`  | GET /console/units/{unitId}/onboarding   | `access.onboarding.read`            | `not-found`                                                                                                |

The three `billing.signup_application.*` permissions belong to every signed-in person, with or without a Cendekia account.

## Data

`billing.signup` and `billing.signup_unit`, and `billing.plan.published`. The app login reaches a request only with the key of
its sender in `billing.applicant`; the console login reads all and decides.

## Threat model

| Threat                                                   | Answer                                                                        |
| -------------------------------------------------------- | ----------------------------------------------------------------------------- |
| Somebody asks in the name of a school that is not theirs | A person checks the register and contacts the school before anything exists   |
| A request opens access                                   | It creates no account, unit or role; only an invitation by console staff does |
| One person reads another's request                       | A row policy on the key of the signed-in person, tested with two people       |
| A flood of requests                                      | A signed-in, verified person, one open request, five in 30 days               |
| Private terms leak through the price list                | Only plans marked published leave the console, and none is by default         |

## Acceptance Criteria

- AC-001 (FR-001, FR-010): without signing in, a published plan is listed and an unpublished or inactive one is not; with the
  flag off the answer is `signup-closed`.
- AC-002 (FR-002): 60 students at Rp2.500 × 1,3 give Rp195.000 a month; 20 students give the floor of Rp150.000.
- AC-003 (FR-003, FR-004): sending twice keeps one open request with the last content; a second person reads neither it nor its
  units, not even with SQL as the app login.
- AC-004 (FR-005, BR-002): of a change and a decision at the same moment one is refused, and the request holds the content that
  was decided.
- AC-005 (FR-006): after a decline or a cancellation no name, role, phone number or email address of the sender is left.
- AC-006 (BR-001): the sixth request in 30 days gives `signup-limit`.
- AC-007 (UX-001 to UX-003, FR-007, FR-008): at 360 and 1280 px on the real API a new school estimates its cost, asks to join, is
  accepted and prepared in the console, and its first operator opens the app.

## Rollout

`billing.self_serve_signup` is off. Before it goes on, Fariz publishes a price and answers the blocking question.

## Open Questions

- [BLOCKING] Which terms and privacy notice does a school see before it sends its contact details? Drafted: one sentence that
  says what the details are for and that they are erased on refusal. Fariz or a legal adviser confirms it.
- [NON-BLOCKING] How long may an undecided request wait? Assumed: until staff decide; nothing expires by itself.

## Changes

- 2026-12-25: First version, taken from 0017 with these changes: a person accepts every school, no deeds or phone codes are
  collected, and the preparation uses the console's existing forms instead of an automatic conversion.

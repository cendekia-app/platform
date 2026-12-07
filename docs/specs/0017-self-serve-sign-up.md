# 0017. Self-serve sign-up

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.3.0
Epics: EP-24
Modules: billing, auth, access, org, document, entitlement, people, roster, audit, privacy, notify, apps/backend/adapters, apps/frontend/web, apps/frontend/admin
Depends on: 0002 (deployment clearance), 0003 (identity), 0004 (organisation and uploads), 0005 (membership and console access), 0006 (entitlement; quota and metering, v0.3.0), 0007 (staff and roster), 0009 (audit and privacy), 0015 (notice delivery), 0016 (assisted evidence pattern), 0018 (pricing and paid handoff)
Integrates with: 0021 (exit-export dataset), 0027 (task inbox, v0.4.0)
Updated: 2026-12-07

## Summary for approval

- **Decides:** an authorised representative of a foundation or a standalone school can verify contact details, name
  the legal controller and units, accept the agreements and start a bounded trial without staff when permitted
  evidence proves their authority; any doubtful claim waits in a restricted console review queue. A trial operator can
  ask for a paid agreement, which 0018 prices and invoices. Activation creates one organisation, one controller, the
  agreed units and one scoped first operator, never a duplicate unit.
- **Leaves out:** changing official registry records; importing students in the wizard; payment, metering and tax
  (0018); savings, fees or gateways during a trial.
- **Assumed defaults a reviewer may strike:** a 14-day trial capped at 100 students; synthetic sample data in the
  preview; doubtful evidence always goes to manual review.
- **Risks:** fake authority claims (restricted review, evidence checks); bot sign-ups (rate limits); duplicate units
  (canonical NPSN and NSM keys in 0004).
- **Release split:** every story is v0.3.0. Three BLOCKING questions block live use, not the contract story.

## Objective

An authorised representative of a foundation or a standalone school can verify contact details, identify the legal controller and units, accept the agreements and start a bounded trial without staff intervention when permitted evidence proves their authority. A suspicious or unsupported claim waits in a restricted review queue. A trial operator can request a paid agreement for the same organisation. In the first public cohort, every activated trial has one auditable approval, one controller, one agreed unit set and one scoped first operator, with zero duplicate production units or unsolicited paid agreements.

## Evidence and assumptions

- EP-24 includes a price calculator, unit setup, module selection and sample data. EP-25 and 0018 own billing and paid agreements. 0016/EP-19 owns assisted onboarding and its completeness and savings gates. Reuse its immutable evidence pattern for an activation decision while retaining separate record types and reporting. [Roadmap](../ROADMAP.md#v030-commercial-launch--next) · [0016](0016-pilot-onboarding-and-proof.md#requirements)
- A _yayasan_ (foundation) is a legal body. Verify _akta pendirian_ (notarial deed of establishment) and _surat keputusan pengesahan_ (ministerial legal-entity approval, often called SK Kemenkumham on older documents) against the applicable AHU evidence. A school may be an education unit under another legal body. Record its real _penyelenggara_ (operating authority) and the applicant's authority. A standalone sales relationship does not imply a new foundation in law. [UU 16/2001](https://portal.ahu.go.id/uploads/_uploads/dl/PP_UU/Dit.Perdata/uu%20no.%2016%20thn.%202001%20tentang%20yayasan.pdf) · [UU 28/2004](https://portal.ahu.go.id/uploads/_uploads/dl/PP_UU/Dit.Perdata/UU_NO_28_2004.pdf)
- _Sekolah_ (school) identifiers use NPSN, while _madrasah_ (Islamic school) records use NSM and can also have an NPSN. Formats and duplicate checks are separate from independent corroboration. Use authorised institutional evidence or a reviewer to check Dapodik/EMIS identity and alias mappings. No public write API, bulk credential import or Open API that proves operator authority is assumed. [Identifiers and sources](../architecture/external-systems.md#4-identifiers)
- Under the initial tenancy model the foundation or other actual education operator is controller of school/pupil data and Cendekia acts as processor under its instructions. Cendekia independently determines onboarding security and its own billing purposes. Document the separate purposes and the lawful handling of applicant data. For children, guardian authority and data-processing requirements still apply when live pupil records are later collected. [PDP and overseas data](../architecture/external-systems.md#5-regulations-and-required-spec-coverage) · [UU 27/2022](https://peraturan.bpk.go.id/Download/224884/UU_Nomor_27_Tahun_2022.pdf)
- Indonesia's academic year normally runs July through June across two semesters. The operator can later configure actual local dates in roster. Use the unit level and Asia/Jakarta school dates and keep fiscal and subscription periods separate. [Field practice and calendar](../architecture/external-systems.md#6-field-practices-the-specs-must-model)
- Default proposal for review is a 14-calendar-day trial with up to 100 active students across one enrolment agreement, a maximum of ten units on one application, and an approved v0.3.0 trial catalogue. A verified automation path is available only when authority can be substantiated by an approved independent source. A safe synthetic preview does not require clearance.

## Non-Goals

- Creating or changing an official NPSN, NSM, foundation registration, charity tax status or government account.
- Bypassing verification for an existing tenant, transferring its owner account, merging institutions, consortium contracts, or production enrolment for a pesantren identified only by NSPP. Use assisted follow-up where the launch profile cannot prove authority.
- Importing students or guardian data in the sign-up wizard, charging a card, metering, tax invoice issuance or deciding paid price. 0018 owns commercial records.
- Enabling school savings, compulsory fees or gateway rails without their separate authority and activation checks. The trial creates school management access, subject to all feature gates.
- Creating an assisted activation record or reusing Pilot contract measurement against these applicants. 0016 stays assisted.

## Requirements

### Applicant and verification

- FR-001: When an account holder with a provider-verified email and a valid server-verified Turnstile result starts sign-up, the system shall create or resume the holder's one open application under an isolated applicant scope. It shall reject disposable email domains on the active policy and apply rate budgets without revealing another applicant or organisation. [Verification and bot controls](../../PRD.md) · [Turnstile verification](https://developers.cloudflare.com/turnstile/get-started/server-side-validation/)
- FR-002: When the applicant requests verification of an Indonesian mobile number, the system shall normalise it to +62 E.164 form, send one short-lived challenge and show its masked destination. When the applicant proves the code, it shall record the exact contact and verification time, invalidate the challenge and bind the proof to that application. A changed phone or provider email shall invalidate the applicable proof and any signed snapshot that includes it.
- FR-003: If a challenge is missing, expired, already used, outside its applicant scope or over its attempt or resend budget, then the system shall refuse verification. If its dispatch or Turnstile check is unavailable, then the system shall preserve the prior state and give a retryable or pending response, without marking the contact verified.
- FR-004: When a verified applicant uses the catalogue, calculator or sample view, the system shall show only approved v0.3.0 plan choices and integer rupiah estimates from 0018, and offer a synthetic-only sample with no production write, credentials or provider traffic. If no rate is approved, the calculator shall show a price-unavailable state. [EP-24 and EP-25](../ROADMAP.md#v030-commercial-launch--next)

### Application and evidence

- FR-005: When an applicant saves a draft, the system shall record the actual controlling legal entity, authority basis, applicant role, requested products and one to ten unit declarations with level, locality and academic dates. The standalone flow allows exactly one unit and preserves its actual controller type. A foundation may submit school and madrasah units in one application.
- FR-006: If a sekolah has no valid NPSN or a madrasah has no valid NSM, then the system shall refuse submission. It shall validate supplied alternate codes, normalise known format variants, compare declared stream and unit scope, and reject repeated claims in the same draft. It shall use authoritative evidence for external unit identity and cross-registry aliases. [NPSN and NSM formats](../architecture/external-systems.md#4-identifiers)
- FR-007: When the verified applicant uploads legal evidence, the system shall permit only approved document kinds and scoped PDF uploads, check the actual file and inspection result, and bind it to the draft and evidence revision. For a foundation require the deed, legal-entity approval and evidence of signatory authority. For another standalone authority require the appropriate establishment or operating decree and authority evidence. If a document is missing, rejected, expired or outside scope, then no application can become eligible. [Yayasan law and AHU](https://portal.ahu.go.id/uploads/_uploads/dl/PP_UU/Dit.Perdata/UU_NO_28_2004.pdf)
- FR-008: When the authorised applicant accepts the published terms and data processing agreement, the system shall record both revisions and digests, the legal party and applicant identity, authority attestation, time and current scoped draft digest. Changing material identity, unit, requested modules, evidence or agreement revisions shall require a fresh acceptance before submission or provisioning. [UU PDP](https://peraturan.bpk.go.id/Download/224884/UU_Nomor_27_Tahun_2022.pdf)
- FR-009: When a verified applicant submits, the system shall validate current proofs, authority inputs and immutable acceptance, then check all normalised NPSN/NSM and verified aliases against existing and pending claims in one guarded operation. If a claim belongs elsewhere, is concurrently reserved, uncertain or cannot be reliably checked, then the system shall route the application to review without disclosing the existing owner. A reservation shall never replace an existing unit or block an assisted registration indefinitely.
- FR-010: When evidence is sufficient under the active authority profile and no review rule fired, the system shall approve without a reviewer and schedule provisioning. If evidence cannot corroborate the legal body, unit ownership or representative authority, or the applicant indicates a public commissioning/controller case, then the system shall enter review or request corrected proof. A valid identifier or clean bot verdict alone cannot authorise live activation.
- FR-011: When a scoped console reviewer reads or decides a flagged application, the system shall record the actor and purpose, serve only evidence needed for that application, and require current version and an approved reason. Approval shall need resolved duplicate and independent legal authority evidence plus deployment clearance. Reject, request correction or route an existing-tenant claim into assisted support without granting its existing memberships.

### Trial and conversion

- FR-012: When an approved application provisions, the system shall recheck fresh contact, accepted snapshot, authority profile, deployment clearance and duplicate claims under lock, then create or link the single permitted first operator, the organisation tree, first membership for its approved units, trial entitlements and immutable activation evidence atomically. If any step fails, then retry the same work item without exposing an unfinished tenant or granting privileges.
- FR-013: When trial entitlements start, the system shall use the approved catalogue, trial start/end dates and one foundation-level active-student cap under 0006. It shall grant only selected eligible activations, keep existing feature clearance and quota hooks, and allow authorised historical reads and export after lapse as applicable. A fresh application for the same legal controller or units cannot reset the trial. [Pilot and compliance boundaries](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- FR-014: When an authorised scoped operator requests conversion for the original activation, the system shall pass that foundation, unit set, exact 0018 quote and approved terms to 0018 through a dedicated handoff. It shall show the commercial workflow status without creating a charge or changing trial access. When 0018 proves an effective accepted paid agreement, the system shall record conversion exactly once and preserve the original history and quota accounting. A late callback, stale quote or different foundation shall never grant paid access. [Commercial roadmap](../ROADMAP.md#v030-commercial-launch--next)
- FR-015: When an applicant cancels before provisioning or a draft expires, the system shall end applicant mutations, release tentative claims, invalidate unused challenges and schedule protected evidence cleanup per the approved retention class. A cancelled or declined applicant shall not regain access to an earlier production unit. Legal holds and active agreement evidence remain independently protected. [Retention](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- FR-016: When an application or conversion changes state, the system shall log immutable actor, action, scope, source, rule revision and permitted old/new values, and notify verified contacts with minimal status where appropriate. When a reviewer reads a legal file, it shall record that access before issuing a restricted download. No raw codes, contact values or evidence contents enter general logs or outbox payloads.
- FR-017: If the sign-up flag is off, then the system shall refuse new applications and submission, while preserving authorized state reads and separately authorized pre-existing work. If a paid module is inactive or a trial lapsed, then sign-up, review and conversion shall not bypass its entitlements. If core provisioning or payment conversion has an uncertain dependency result, then the system shall present pending and preserve the same operation key until the authoritative outcome is known.

### User experience

- UX-001: The wizard shows `Verifikasi email`, `Verifikasi nomor HP`, `Identitas penyelenggara`, `Satuan pendidikan`, `Dokumen pendukung` and `Setujui perjanjian`, with a resumable draft and visible review next step. The unit fields explain `NPSN terdiri dari 8 huruf atau angka` and `NSM terdiri dari 12 angka`.
- UX-002: The status screen uses `Perlu pemeriksaan`, `Lengkapi data`, `Menyiapkan ruang sekolah`, `Masa uji coba aktif`, `Masa uji coba berakhir` and `Lanjut ke perjanjian berbayar`. A retry preserves safe form input and says `Belum ada konfirmasi. Periksa lagi.` Secrets and uploaded raw data are not retained by the browser.
- UX-003: Applicant and console critical paths work at 360 CSS pixels, 200% zoom, by keyboard and screen reader, with accessible alternative assistance for a failed challenge. Prices show whole rupiah such as `Rp150.000`, with period and estimate meaning. Pending verification cannot be distinguished only by colour.

## Business Rules

- BR-001: Provisional applicant scope is separate from a Cendekia staff account and grants no tenant permissions. Only first-operator provisioning over explicitly approved units can create memberships. Console identities never enter the applicant workflow.
- BR-002: Entity and unit uniqueness are durable. Approved claims and existing production rows are checked across issuer aliases without revealing ownership. A tentative lease cannot move an existing unit. A standalone school uses an internal organisation root labelled for its actual controller, not a fabricated foundation.
- BR-003: Purpose, authority, contact proof and legal acceptance are bound to the actual provider identity and final snapshot. Email/phone possession and accepted DPA alone confer no legal authority and no permission to process children's data. No pupil identifiers or contact records are collected as sign-up evidence.
- BR-004: All trial management uses Asia/Jakarta school dates, an explicit effective window and one foundation cap. Calendar-year tax or school fee dates do not control licence expiry. All commercial amounts and price estimates are whole rupiah from 0018.
- BR-005: Qualification, quota, membership, trial grant and activation snapshot must agree over the same organisation. A trial cannot activate Savings, fees or gateway writes solely because a box was ticked. Explicit module gates remain in effect for public and private units.
- BR-006: Authentication, SMS, bot checks and document scanning cross provider trust boundaries. Provider secrets, SMS codes and original filenames are never exposed in normalized events, URLs or application logs. Pre-tenant tables are isolated by signed scope and privileged review capability.

## Quality Requirements

- NFR-001: For 100 concurrent applicants on staging, 95% of draft saves and status reads shall finish within 750 milliseconds, excluding third-party challenge and file work. With all dependencies available, 95% of approved one-unit provisioning jobs shall finish within 30 seconds. Draft targets set by this spec.
- NFR-002: In 1,000 concurrent synthetic duplicate, approval/retry and token replay trials, there shall be zero duplicate unit claims, cross-applicant file reads, duplicate trial agreements or premature account grants. Draft target set by this spec.
- NFR-003: The onboarding and review paths shall meet WCAG 2.2 AA at 360 CSS pixels and 200% zoom (roadmap target). Each evidence file is at most 10 MiB and each application has up to ten active evidence files.

## Contract

### Operations (`billing`)

| Operation                      | Method and path                                                                                          | Permission                                                                           | Idempotency   | Success                  | Errors (codes)                                                                                                                                   | Covers                         |
| ------------------------------ | -------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------ | ------------- | ------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------ |
| `getSignupCatalogue`           | `GET /signup-catalogue`                                                                                  | `billing.signup_catalogue.read` (public)                                             | —             | 200 SignupCatalogue      | `signup-paused`                                                                                                                                  | FR-004                         |
| `getSignupQuoteEstimate`       | `GET /signup-quote-estimates`                                                                            | `billing.signup_quote.read` (public)                                                 | —             | 200 SignupEstimate       | `signup-price-unavailable`, `signup-paused`                                                                                                      | FR-004                         |
| `getSignupSample`              | `GET /signup-samples`                                                                                    | `billing.signup_sample.read` (public)                                                | —             | 200 SignupSample         | `signup-paused`                                                                                                                                  | FR-004                         |
| `startSignupApplication`       | `POST /signup-applications`                                                                              | `billing.signup_application.create` (verified provisionally authenticated applicant) | key           | 201 SignupApplication    | `signup-email-ineligible`, `signup-challenge-invalid`, `signup-verification-unavailable`, `signup-paused`                                        | FR-001, FR-003                 |
| `getSignupApplication`         | `GET /signup-applications/{signupApplicationId}`                                                         | `billing.signup_application.read` (owner)                                            | —             | 200 SignupApplication    | `signup-audit-unavailable`                                                                                                                       | FR-001, FR-011, FR-015, FR-017 |
| `updateSignupApplication`      | `PATCH /signup-applications/{signupApplicationId}`                                                       | `billing.signup_application.update` (owner)                                          | version       | 200 SignupApplication    | `signup-state-conflict`, `signup-unit-invalid`, `signup-paused`                                                                                  | FR-005, FR-006, FR-008         |
| `startSignupPhoneVerification` | `POST /signup-applications/{signupApplicationId}/phone-verifications`                                    | `billing.signup_phone.create` (owner)                                                | key + version | 202 SignupPhoneChallenge | `signup-state-conflict`, `signup-verification-unavailable`, `signup-paused`                                                                      | FR-002, FR-003                 |
| `verifySignupPhone`            | `POST /signup-applications/{signupApplicationId}/phone-verifications/{signupPhoneVerificationId}/verify` | `billing.signup_phone.verify` (owner)                                                | key           | 200 SignupApplication    | `signup-phone-proof-invalid`, `signup-state-conflict`, `signup-paused`                                                                           | FR-002, FR-003                 |
| `createSignupEvidenceUpload`   | `POST /signup-applications/{signupApplicationId}/uploads`                                                | `billing.signup_evidence.create` (owner)                                             | key           | 201 SignupUpload         | `signup-evidence-invalid`, `signup-state-conflict`, `signup-temporary`                                                                           | FR-007                         |
| `attachSignupEvidence`         | `POST /signup-applications/{signupApplicationId}/evidence`                                               | `billing.signup_evidence.attach` (owner)                                             | key + version | 202 SignupApplication    | `signup-evidence-invalid`, `signup-state-conflict`, `signup-temporary`                                                                           | FR-007, FR-008                 |
| `getSignupLegalBundle`         | `GET /signup-legal-bundle`                                                                               | `billing.signup_legal.read` (verified applicant)                                     | —             | 200 SignupLegalBundle    | `signup-temporary`                                                                                                                               | FR-008                         |
| `acceptSignupLegalBundle`      | `POST /signup-applications/{signupApplicationId}/accept`                                                 | `billing.signup_legal.accept` (owner)                                                | key + version | 200 SignupApplication    | `signup-legal-stale`, `signup-verification-required`, `signup-state-conflict`                                                                    | FR-008                         |
| `submitSignupApplication`      | `POST /signup-applications/{signupApplicationId}/submit`                                                 | `billing.signup_application.submit` (owner)                                          | key + version | 202 SignupApplication    | `signup-legal-stale`, `signup-unit-invalid`, `signup-verification-required`, `signup-state-conflict`, `signup-evidence-invalid`, `signup-paused` | FR-006–FR-010                  |
| `cancelSignupApplication`      | `POST /signup-applications/{signupApplicationId}/cancel`                                                 | `billing.signup_application.cancel` (owner)                                          | key + version | 200 SignupApplication    | `signup-state-conflict`                                                                                                                          | FR-015                         |
| `listSignupReviews`            | `GET /console/signup-reviews`                                                                            | `billing.signup_review.read` (named reviewer)                                        | —             | 200 SignupReviewPage     | `signup-audit-unavailable`                                                                                                                       | FR-011, FR-016                 |
| `getSignupReview`              | `GET /console/signup-reviews/{signupApplicationId}`                                                      | `billing.signup_review.read` (named reviewer)                                        | —             | 200 SignupReview         | `signup-audit-unavailable`                                                                                                                       | FR-011, FR-016                 |
| `downloadSignupLegalEvidence`  | `GET /console/signup-reviews/{signupApplicationId}/evidence/{signupEvidenceId}`                          | `billing.signup_evidence.read` (named reviewer)                                      | —             | 200 SignupEvidenceLink   | `signup-evidence-invalid`, `signup-audit-unavailable`                                                                                            | FR-007, FR-011, FR-016         |
| `recordSignupAuthorityCheck`   | `POST /console/signup-reviews/{signupApplicationId}/authority-checks`                                    | `billing.signup_review.verify` (named reviewer)                                      | key + version | 201 SignupReview         | `signup-review-ineligible`, `signup-state-conflict`, `signup-temporary`                                                                          | FR-010, FR-011, FR-016         |
| `decideSignupReview`           | `POST /console/signup-reviews/{signupApplicationId}/decide`                                              | `billing.signup_review.decide` (named reviewer)                                      | key + version | 202 SignupReview         | `signup-review-ineligible`, `signup-state-conflict`, `signup-legal-stale`, `signup-temporary`                                                    | FR-009–FR-012, FR-016          |
| `createSignupConversion`       | `POST /signup-conversions`                                                                               | `billing.signup_conversion.create` (operator authorised to act for legal enrolment)  | key forever   | 202 SignupConversion     | `signup-conversion-ineligible`, `signup-conversion-conflict`, `signup-price-unavailable`, `signup-temporary`                                     | FR-013, FR-014, FR-017         |
| `getSignupConversion`          | `GET /signup-conversions/{signupConversionId}`                                                           | `billing.signup_conversion.read` (authorised operator)                               | —             | 200 SignupConversion     | `signup-audit-unavailable`                                                                                                                       | FR-014, FR-017                 |

Public read capabilities have no subject or sensitivity. They use edge rate limits. Applicant operations resolve
the verified provider principal and pre-tenant capability from 0003. Their record relations use the specific
application owner, never email text, a provider callback, a tenant header or an invitation code. Console routes
use console resolver and named review assignments, not a tenant header or a provisional session. Only conversion
routes use `X-Unit-ID`: the home approved unit of the activation, with current membership and legal conversion
authority in the same foundation. No route takes an existing tenant ID in its body or path. IDs in form data
refer only to draft evidence, release catalogue, approved quote or owned records.

All POSTs use `Idempotency-Key`, and PATCH and marked state transitions use `If-Match`. Key scopes are route,
verified principal, record and canonical input. Phone confirmation exact replay returns the original response
only to its still-authorised principal and does not reconsume the challenge. 202 responses include a polling
`Location` for the current application, review or conversion; the phone operation returns its challenge ID and
application status location. Initial evidence link is direct signed upload valid 10 minutes. Reviewer download
is scoped, audited before access and expires in 60 seconds. Responses containing applicant or legal data are
`private, no-store`. A guarded public capability does not grant provisional or tenant access.

| Operation                    | Summary                          | Description                                                           |
| ---------------------------- | -------------------------------- | --------------------------------------------------------------------- |
| getSignupCatalogue           | Lihat paket yang tersedia        | Read the published sign-up catalogue.                                 |
| getSignupQuoteEstimate       | Hitung perkiraan harga           | Estimate approved subscription pricing for example input.             |
| getSignupSample              | Lihat contoh ruang sekolah       | Read a synthetic preview independent of tenant data.                  |
| startSignupApplication       | Mulai pendaftaran                | Start or reuse an application for a verified provisional principal.   |
| getSignupApplication         | Lihat status pendaftaran         | Read the scoped draft, progress and next action.                      |
| updateSignupApplication      | Simpan data pendaftaran          | Save a complete revised draft snapshot for review.                    |
| startSignupPhoneVerification | Kirim kode ke nomor HP           | Queue one scoped, expiring verification challenge.                    |
| verifySignupPhone            | Verifikasi nomor HP              | Prove possession of the challenge for this application.               |
| createSignupEvidenceUpload   | Siapkan unggahan dokumen         | Presign one scoped legal evidence file.                               |
| attachSignupEvidence         | Periksa dokumen yang diunggah    | Bind and inspect the submitted file for the draft.                    |
| getSignupLegalBundle         | Baca ketentuan dan perjanjian    | Read current immutable agreement references and revisions.            |
| acceptSignupLegalBundle      | Setujui ketentuan dan perjanjian | Bind signed acceptance to the selected snapshot.                      |
| submitSignupApplication      | Kirim pendaftaran                | Queue authoritative evidence checks, review or eligible provisioning. |
| cancelSignupApplication      | Batalkan pendaftaran             | End a pending application and release tentative reservations.         |
| listSignupReviews            | Lihat antrean pemeriksaan        | Read assigned or allowed review metadata.                             |
| getSignupReview              | Buka pemeriksaan pendaftaran     | Read the scoped evidence and verification decision facts.             |
| downloadSignupLegalEvidence  | Unduh dokumen pendukung          | Issue a short-lived audited download for a clean file.                |
| recordSignupAuthorityCheck   | Catat bukti pemeriksaan          | Record an independent authority check for the pending revision.       |
| decideSignupReview           | Simpan hasil pemeriksaan         | Record a scoped reviewed decision against the submitted version.      |
| createSignupConversion       | Lanjut ke perjanjian berbayar    | Begin handoff to 0018 for the approved quote and organisation.        |
| getSignupConversion          | Lihat status perjanjian          | Read the current 0018 handoff state and effective date.               |

The catalogue, quote and sample inputs are defined below. Only review list paginates, sorted by queued time
ascending and ID. Cursor binds reviewer, filters and last key. Assignments may be team-wide for active reviewers
whose explicitly granted permission and scope permit the case. Public quote filters use repeated `moduleIds`
and real integer student estimate and unit count, not price amounts supplied by the browser. All operations
carry `billing` as tag.

### Schemas

Every path parameter uses `SignupID`. All GETs have no body. The quote and review-list GETs use their query schemas.
POST submit and cancel take `SignupEmpty` or an omitted body. Other request bodies use their named create, update
or evidence schema below. The application response contains no existing unit or applicant duplicate evidence;
console metadata is limited to the scoped review response. All validation and cross-field rules apply on the server.

```yaml
components:
  schemas:
    SignupID: { type: string, format: uuid, maxLength: 36 }
    SignupDate: { type: string, format: date, maxLength: 10 }
    SignupInstant: { type: string, format: date-time, maxLength: 35 }
    SignupCount: { type: integer, format: int32, minimum: 0 }
    SignupVersion: { type: integer, format: int32, minimum: 1 }
    SignupAmount: { type: integer, format: int64, minimum: 0, maximum: 9007199254740991 }
    SignupText: { type: string, minLength: 1, maxLength: 200, pattern: '^[^\x00-\x1F\x7F]+$' }
    SignupReference: { type: string, minLength: 1, maxLength: 100, pattern: "^[A-Za-z0-9 ._/-]+$" }
    SignupURL: { type: string, format: uri, maxLength: 2048 }
    SignupDigest: { type: string, minLength: 64, maxLength: 64, pattern: "^[a-f0-9]{64}$" }
    SignupCursor: { type: string, minLength: 16, maxLength: 512, pattern: "^[A-Za-z0-9_.-]+$" }
    SignupKey: { type: string, minLength: 1, maxLength: 64, pattern: "^[A-Za-z0-9_-]+$" }
    SignupETag: { type: string, maxLength: 12, pattern: '^"[1-9][0-9]{0,9}"$' }
    SignupModuleKey: { type: string, minLength: 1, maxLength: 31, pattern: "^[a-z][a-z0-9_]+$" }
    SignupNPSN: { type: string, minLength: 8, maxLength: 8, pattern: "^[0-9A-Z]{8}$" }
    SignupNSM: { type: string, minLength: 12, maxLength: 12, pattern: "^[0-9]{12}$" }
    SignupMobile:
      { type: string, minLength: 11, maxLength: 16, pattern: '^\+628[0-9]{7,12}$', writeOnly: true }
    SignupOTP: { type: string, minLength: 6, maxLength: 6, pattern: "^[0-9]{6}$", writeOnly: true }
    SignupBotToken:
      {
        type: string,
        minLength: 1,
        maxLength: 2048,
        pattern: '^[^\x00-\x20\x7F]+$',
        writeOnly: true,
      }
    SignupApplicantShape: { type: string, maxLength: 13, enum: [foundation, single_school] }
    SignupControllerKind:
      { type: string, maxLength: 18, enum: [foundation, other_private_body, public_authority] }
    SignupStream: { type: string, maxLength: 8, enum: [sekolah, madrasah] }
    SignupLevel: { type: string, maxLength: 3, enum: [tk, ra, sd, mi, smp, mts, sma, ma, smk] }
    SignupTimezone:
      {
        type: string,
        maxLength: 14,
        enum: [Asia/Jakarta, Asia/Pontianak, Asia/Makassar, Asia/Jayapura],
      }
    SignupApplicantRole:
      { type: string, maxLength: 25, enum: [authorised_representative, delegated_operator] }
    SignupStatus:
      {
        type: string,
        maxLength: 15,
        enum:
          [
            draft,
            checking,
            review_required,
            needs_changes,
            approved,
            provisioning,
            trial_active,
            trial_lapsed,
            paid,
            rejected,
            cancelled,
            expired,
          ],
      }
    SignupEvidenceKind:
      {
        type: string,
        maxLength: 21,
        enum:
          [
            foundation_deed,
            legal_entity_approval,
            operating_decree,
            authority_letter,
            unit_affiliation,
          ],
      }
    SignupEvidenceState:
      { type: string, maxLength: 10, enum: [scanning, clean, rejected, superseded] }
    SignupPhoneStatus:
      { type: string, maxLength: 8, enum: [queued, sent, failed, verified, expired, locked] }
    SignupDecision:
      { type: string, maxLength: 15, enum: [approve, request_changes, reject, refer_assisted] }
    SignupReason:
      {
        type: string,
        maxLength: 24,
        enum:
          [
            evidence_verified,
            identity_mismatch,
            duplicate_claim,
            authority_unproven,
            document_unreadable,
            public_commissioning,
            verification_unavailable,
            unsupported_entity,
          ],
      }
    SignupConversionState:
      {
        type: string,
        maxLength: 18,
        enum: [queued, in_progress, awaiting_agreement, paid_effective, failed, cancelled],
      }
    SignupEmpty:
      type: object
      additionalProperties: false
    SignupRequestHeaders:
      type: object
      additionalProperties: false
      properties:
        X-Unit-ID: { $ref: "#/components/schemas/SignupID" }
        Idempotency-Key: { $ref: "#/components/schemas/SignupKey" }
        If-Match: { $ref: "#/components/schemas/SignupETag" }
    SignupCatalogueModule:
      type: object
      additionalProperties: false
      required: [moduleKey, label, requestable, trialAvailable]
      properties:
        moduleKey: { $ref: "#/components/schemas/SignupModuleKey" }
        label: { $ref: "#/components/schemas/SignupText" }
        requestable: { type: boolean }
        trialAvailable: { type: boolean }
    SignupCatalogue:
      type: object
      additionalProperties: false
      required: [revision, modules, trialDays, trialStudentCap, maxUnits, estimateAvailable]
      properties:
        revision: { $ref: "#/components/schemas/SignupVersion" }
        modules:
          {
            type: array,
            minItems: 1,
            maxItems: 30,
            items: { $ref: "#/components/schemas/SignupCatalogueModule" },
          }
        trialDays: { $ref: "#/components/schemas/SignupCount" }
        trialStudentCap: { $ref: "#/components/schemas/SignupCount" }
        maxUnits: { type: integer, format: int32, minimum: 1, maximum: 10 }
        estimateAvailable: { type: boolean }
    SignupQuoteQuery:
      type: object
      additionalProperties: false
      required: [catalogueRevision, studentCount, unitCount, moduleKeys, termMonths]
      properties:
        catalogueRevision: { $ref: "#/components/schemas/SignupVersion" }
        studentCount: { type: integer, format: int32, minimum: 1, maximum: 100000 }
        unitCount: { type: integer, format: int32, minimum: 1, maximum: 10 }
        moduleKeys:
          {
            type: array,
            minItems: 1,
            maxItems: 12,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/SignupModuleKey" },
          }
        termMonths: { type: integer, format: int32, minimum: 1, maximum: 36 }
    SignupEstimate:
      type: object
      additionalProperties: false
      required:
        [
          catalogueRevision,
          termMonths,
          unitCount,
          studentCount,
          estimatedMonthlyAmount,
          estimatedTermAmount,
          effectiveOn,
        ]
      properties:
        catalogueRevision: { $ref: "#/components/schemas/SignupVersion" }
        termMonths: { type: integer, format: int32, minimum: 1, maximum: 36 }
        unitCount: { type: integer, format: int32, minimum: 1, maximum: 10 }
        studentCount: { $ref: "#/components/schemas/SignupCount" }
        estimatedMonthlyAmount: { $ref: "#/components/schemas/SignupAmount" }
        estimatedTermAmount: { $ref: "#/components/schemas/SignupAmount" }
        effectiveOn: { $ref: "#/components/schemas/SignupDate" }
    SignupSample:
      type: object
      additionalProperties: false
      required: [schoolDisplay, schoolYearDisplay, studentCount, classCount, synthetic]
      properties:
        schoolDisplay: { $ref: "#/components/schemas/SignupText" }
        schoolYearDisplay: { $ref: "#/components/schemas/SignupText" }
        studentCount: { $ref: "#/components/schemas/SignupCount" }
        classCount: { $ref: "#/components/schemas/SignupCount" }
        synthetic: { type: boolean, const: true }
    SignupApplicationStart:
      type: object
      additionalProperties: false
      required: [challengeToken]
      properties:
        challengeToken: { $ref: "#/components/schemas/SignupBotToken" }
    SignupEntity:
      type: object
      additionalProperties: false
      required: [name, controllerKind, operatingLocality]
      properties:
        name: { $ref: "#/components/schemas/SignupText" }
        controllerKind: { $ref: "#/components/schemas/SignupControllerKind" }
        registrationReference: { $ref: "#/components/schemas/SignupReference" }
        operatingLocality: { $ref: "#/components/schemas/SignupText" }
    SignupUnit:
      type: object
      additionalProperties: false
      required: [name, stream, level, locality, timeZone, schoolYearStart]
      properties:
        name: { $ref: "#/components/schemas/SignupText" }
        stream: { $ref: "#/components/schemas/SignupStream" }
        level: { $ref: "#/components/schemas/SignupLevel" }
        npsn: { $ref: "#/components/schemas/SignupNPSN" }
        nsm: { $ref: "#/components/schemas/SignupNSM" }
        locality: { $ref: "#/components/schemas/SignupText" }
        timeZone: { $ref: "#/components/schemas/SignupTimezone" }
        schoolYearStart: { $ref: "#/components/schemas/SignupDate" }
    SignupApplicationPatch:
      type: object
      additionalProperties: false
      minProperties: 1
      properties:
        shape: { $ref: "#/components/schemas/SignupApplicantShape" }
        entity: { $ref: "#/components/schemas/SignupEntity" }
        units:
          {
            type: array,
            minItems: 1,
            maxItems: 10,
            items: { $ref: "#/components/schemas/SignupUnit" },
          }
        applicantRole: { $ref: "#/components/schemas/SignupApplicantRole" }
        moduleKeys:
          {
            type: array,
            minItems: 1,
            maxItems: 12,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/SignupModuleKey" },
          }
        catalogueRevision: { $ref: "#/components/schemas/SignupVersion" }
    SignupEvidence:
      type: object
      additionalProperties: false
      required: [id, kind, status, createdAt]
      properties:
        id: { $ref: "#/components/schemas/SignupID" }
        kind: { $ref: "#/components/schemas/SignupEvidenceKind" }
        status: { $ref: "#/components/schemas/SignupEvidenceState" }
        createdAt: { $ref: "#/components/schemas/SignupInstant" }
    SignupTrial:
      type: object
      additionalProperties: false
      required: [startsOn, endsOn, studentCap, enabledModuleKeys]
      properties:
        startsOn: { $ref: "#/components/schemas/SignupDate" }
        endsOn: { $ref: "#/components/schemas/SignupDate" }
        studentCap: { $ref: "#/components/schemas/SignupCount" }
        enabledModuleKeys:
          {
            type: array,
            minItems: 1,
            maxItems: 12,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/SignupModuleKey" },
          }
    SignupApplication:
      type: object
      additionalProperties: false
      required:
        [
          id,
          status,
          version,
          maskedEmail,
          emailVerified,
          phoneVerified,
          units,
          moduleKeys,
          evidence,
          updatedAt,
        ]
      properties:
        id: { $ref: "#/components/schemas/SignupID" }
        status: { $ref: "#/components/schemas/SignupStatus" }
        version: { $ref: "#/components/schemas/SignupVersion" }
        maskedEmail: { $ref: "#/components/schemas/SignupText" }
        maskedPhone: { $ref: "#/components/schemas/SignupText" }
        emailVerified: { type: boolean }
        phoneVerified: { type: boolean }
        phoneChallenge: { $ref: "#/components/schemas/SignupPhoneChallenge" }
        shape: { $ref: "#/components/schemas/SignupApplicantShape" }
        entity: { $ref: "#/components/schemas/SignupEntity" }
        units:
          {
            type: array,
            minItems: 0,
            maxItems: 10,
            items: { $ref: "#/components/schemas/SignupUnit" },
          }
        applicantRole: { $ref: "#/components/schemas/SignupApplicantRole" }
        moduleKeys:
          {
            type: array,
            minItems: 0,
            maxItems: 12,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/SignupModuleKey" },
          }
        evidence:
          {
            type: array,
            minItems: 0,
            maxItems: 10,
            items: { $ref: "#/components/schemas/SignupEvidence" },
          }
        catalogueRevision: { $ref: "#/components/schemas/SignupVersion" }
        acceptedLegalDigest: { $ref: "#/components/schemas/SignupDigest" }
        trial: { $ref: "#/components/schemas/SignupTrial" }
        updatedAt: { $ref: "#/components/schemas/SignupInstant" }
        expiresAt: { $ref: "#/components/schemas/SignupInstant" }
    SignupPhoneStart:
      type: object
      additionalProperties: false
      required: [phone]
      properties:
        phone: { $ref: "#/components/schemas/SignupMobile" }
    SignupPhoneVerify:
      type: object
      additionalProperties: false
      required: [code]
      properties:
        code: { $ref: "#/components/schemas/SignupOTP" }
    SignupPhoneChallenge:
      type: object
      additionalProperties: false
      required: [id, status, maskedPhone, expiresAt, resendAfter, applicationVersion]
      properties:
        id: { $ref: "#/components/schemas/SignupID" }
        status: { $ref: "#/components/schemas/SignupPhoneStatus" }
        maskedPhone: { $ref: "#/components/schemas/SignupText" }
        expiresAt: { $ref: "#/components/schemas/SignupInstant" }
        resendAfter: { $ref: "#/components/schemas/SignupInstant" }
        applicationVersion: { $ref: "#/components/schemas/SignupVersion" }
    SignupUploadCreate:
      type: object
      additionalProperties: false
      required: [kind, contentType, sizeBytes]
      properties:
        kind: { $ref: "#/components/schemas/SignupEvidenceKind" }
        contentType: { type: string, maxLength: 15, const: application/pdf }
        sizeBytes: { type: integer, format: int32, minimum: 1, maximum: 10485760 }
    SignupUpload:
      type: object
      additionalProperties: false
      required: [uploadId, putUrl, expiresAt]
      properties:
        uploadId: { $ref: "#/components/schemas/SignupID" }
        putUrl: { $ref: "#/components/schemas/SignupURL" }
        expiresAt: { $ref: "#/components/schemas/SignupInstant" }
    SignupEvidenceAttach:
      type: object
      additionalProperties: false
      required: [uploadId, kind]
      properties:
        uploadId: { $ref: "#/components/schemas/SignupID" }
        kind: { $ref: "#/components/schemas/SignupEvidenceKind" }
        supersedesEvidenceId: { $ref: "#/components/schemas/SignupID" }
    SignupAgreementText:
      type: object
      additionalProperties: false
      required: [id, revision, contentDigest, contentUrl]
      properties:
        id: { $ref: "#/components/schemas/SignupID" }
        revision: { $ref: "#/components/schemas/SignupVersion" }
        contentDigest: { $ref: "#/components/schemas/SignupDigest" }
        contentUrl: { $ref: "#/components/schemas/SignupURL" }
    SignupLegalBundle:
      type: object
      additionalProperties: false
      required: [terms, dataProcessingAgreement, bundleDigest]
      properties:
        terms: { $ref: "#/components/schemas/SignupAgreementText" }
        dataProcessingAgreement: { $ref: "#/components/schemas/SignupAgreementText" }
        bundleDigest: { $ref: "#/components/schemas/SignupDigest" }
    SignupLegalAccept:
      type: object
      additionalProperties: false
      required: [termsId, dataProcessingAgreementId, bundleDigest, authorityAttested]
      properties:
        termsId: { $ref: "#/components/schemas/SignupID" }
        dataProcessingAgreementId: { $ref: "#/components/schemas/SignupID" }
        bundleDigest: { $ref: "#/components/schemas/SignupDigest" }
        authorityAttested: { type: boolean, const: true }
    SignupReviewQuery:
      type: object
      additionalProperties: false
      properties:
        status: { $ref: "#/components/schemas/SignupStatus" }
        reason: { $ref: "#/components/schemas/SignupReason" }
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/SignupCursor" }
    SignupReview:
      type: object
      additionalProperties: false
      required: [application, reasons, queuedAt, reviewDueAt]
      properties:
        application: { $ref: "#/components/schemas/SignupApplication" }
        reasons:
          {
            type: array,
            minItems: 0,
            maxItems: 10,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/SignupReason" },
          }
        queuedAt: { $ref: "#/components/schemas/SignupInstant" }
        reviewDueAt: { $ref: "#/components/schemas/SignupInstant" }
        decision: { $ref: "#/components/schemas/SignupDecision" }
        decisionReason: { $ref: "#/components/schemas/SignupReason" }
        authorityCheckId: { $ref: "#/components/schemas/SignupID" }
        deploymentClearanceId: { $ref: "#/components/schemas/SignupID" }
    SignupReviewPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            minItems: 0,
            maxItems: 200,
            items: { $ref: "#/components/schemas/SignupReview" },
          }
        nextCursor: { $ref: "#/components/schemas/SignupCursor" }
    SignupEvidenceLink:
      type: object
      additionalProperties: false
      required: [url, expiresAt]
      properties:
        url: { $ref: "#/components/schemas/SignupURL" }
        expiresAt: { $ref: "#/components/schemas/SignupInstant" }
    SignupAuthorityCheckCreate:
      type: object
      additionalProperties: false
      required: [sourceKind, sourceReference, entityVerified, unitsVerified, signerVerified]
      properties:
        sourceKind:
          {
            type: string,
            maxLength: 19,
            enum: [issuer_record, verified_delegation, public_commission],
          }
        sourceReference: { $ref: "#/components/schemas/SignupReference" }
        entityVerified: { type: boolean }
        unitsVerified: { type: boolean }
        signerVerified: { type: boolean }
    SignupReviewDecision:
      type: object
      additionalProperties: false
      required: [decision, reason]
      properties:
        decision: { $ref: "#/components/schemas/SignupDecision" }
        reason: { $ref: "#/components/schemas/SignupReason" }
        authorityCheckId: { $ref: "#/components/schemas/SignupID" }
        deploymentClearanceId: { $ref: "#/components/schemas/SignupID" }
    SignupConversionCreate:
      type: object
      additionalProperties: false
      required: [signupApplicationId, billingQuoteId, billingQuoteVersion]
      properties:
        signupApplicationId: { $ref: "#/components/schemas/SignupID" }
        billingQuoteId: { $ref: "#/components/schemas/SignupID" }
        billingQuoteVersion: { $ref: "#/components/schemas/SignupVersion" }
    SignupConversion:
      type: object
      additionalProperties: false
      required: [id, status, version, createdAt, updatedAt]
      properties:
        id: { $ref: "#/components/schemas/SignupID" }
        status: { $ref: "#/components/schemas/SignupConversionState" }
        version: { $ref: "#/components/schemas/SignupVersion" }
        createdAt: { $ref: "#/components/schemas/SignupInstant" }
        updatedAt: { $ref: "#/components/schemas/SignupInstant" }
        billingReferenceId: { $ref: "#/components/schemas/SignupID" }
        effectiveOn: { $ref: "#/components/schemas/SignupDate" }
    SignupProblemField:
      type: object
      additionalProperties: false
      required: [location, message]
      properties:
        location: { $ref: "#/components/schemas/SignupText" }
        message: { $ref: "#/components/schemas/SignupText" }
    SignupProblem:
      type: object
      additionalProperties: false
      required: [type, title, status]
      properties:
        type: { type: string, format: uri, maxLength: 200 }
        title: { $ref: "#/components/schemas/SignupText" }
        status: { type: integer, format: int32, minimum: 400, maximum: 599 }
        detail: { $ref: "#/components/schemas/SignupText" }
        currentVersion: { $ref: "#/components/schemas/SignupVersion" }
        errors:
          {
            type: array,
            minItems: 0,
            maxItems: 40,
            items: { $ref: "#/components/schemas/SignupProblemField" },
          }
```

A madrasah must specify an NSM, plus a verified NPSN if the source has one. A sekolah must specify an NPSN and
cannot specify an NSM. Use `@cendekia/core` normalized identifier rules before transmission and again at the
server. Accept uppercase canonical NPSN and twelve-digit NSM in the API. Preserve leading zeroes. A school
year start proposes one July–June year for initial configuration. Require an applicable July date in the active
or next year offered by the service. The year remains planned until the operator reviews the actual dates in
roster. A PATCH replaces only the supplied top-level fields; provided unit arrays replace the draft set. Invalid
level/stream pairs are refused. Distinct unit identity and legal-controller rules apply across the full batch.

The request maps are `SignupApplicationStart`, `SignupApplicationPatch`, `SignupPhoneStart`,
`SignupPhoneVerify`, `SignupUploadCreate`, `SignupEvidenceAttach`, `SignupLegalAccept`,
`SignupReviewDecision`, `SignupAuthorityCheckCreate` and `SignupConversionCreate`. A presign or attachment can target only the caller's draft,
the same evidence kind and an existing optional superseded evidence ID. 0017 accepts `application/pdf` only
after byte signature and security inspection. No applicant GET serves the original file. The quote supports only
terms published by 0018 and the current catalogue revision. A trial response omits commercial details until
the commercial handoff exists.

### Errors

| Code                              | Status | Title (shown to users)                                             | When                                                                                                             |
| --------------------------------- | ------ | ------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------- |
| `signup-paused`                   | 403    | Pendaftaran baru sedang dijeda                                     | Launch restriction pauses the requested action.                                                                  |
| `signup-email-ineligible`         | 422    | Gunakan alamat email yang dapat menerima verifikasi                | Provider email is unverified or the approved disposable-domain policy refuses it.                                |
| `signup-challenge-invalid`        | 422    | Pemeriksaan pendaftaran perlu diulang                              | Turnstile token expired, reused or invalid for this action, origin or context.                                   |
| `signup-verification-unavailable` | 503    | Verifikasi belum tersedia. Coba lagi                               | Required Turnstile, identity or SMS service is unavailable.                                                      |
| `signup-verification-required`    | 422    | Verifikasi email dan nomor HP terlebih dahulu                      | Valid current contact proof is required.                                                                         |
| `signup-phone-proof-invalid`      | 422    | Kode tidak dapat digunakan. Periksa atau minta kode baru           | Incorrect, expired, superseded or already spent challenge. Budget failures use shared `rate-limited`.            |
| `signup-unit-invalid`             | 422    | Periksa jenis satuan pendidikan, nomor identitas, dan tahun ajaran | Required identity shape, level, calendar or in-batch uniqueness fails.                                           |
| `signup-evidence-invalid`         | 422    | Dokumen belum dapat digunakan. Periksa berkas                      | Wrong type, file state, required evidence kind, owner, upload window or purposes. Foreign records use not-found. |
| `signup-legal-stale`              | 409    | Baca kembali ketentuan dan perjanjian terbaru                      | Document IDs, policy or accepted draft differs from the current required snapshot.                               |
| `signup-state-conflict`           | 409    | Status pendaftaran sudah berubah. Muat ulang halaman               | Current state forbids edit, cancel, submit or decide.                                                            |
| `signup-review-ineligible`        | 422    | Bukti pemeriksaan belum lengkap                                    | Reviewer cannot approve given authority, collision, ownership or deployment evidence.                            |
| `signup-conversion-ineligible`    | 422    | Periksa kewenangan dan penawaran sebelum melanjutkan               | Original activation, operator authority, unit set, or current accepted quote is invalid.                         |
| `signup-conversion-conflict`      | 409    | Permintaan perjanjian berbayar sudah ada                           | A simultaneous or inconsistent handoff already exists.                                                           |
| `signup-price-unavailable`        | 503    | Perkiraan harga belum tersedia                                     | Published 0018 calculator or quote input revision unavailable.                                                   |
| `signup-temporary`                | 503    | Perubahan belum terkonfirmasi. Coba lagi                           | Required state, scanner, queue or transaction cannot be accessed safely.                                         |
| `signup-audit-unavailable`        | 503    | Pencatatan akses belum tersedia. Coba lagi                         | Required access audit fails. Return no record or link.                                                           |

Shared errors apply to version, permission, scope, idempotency and bad input. Over-limit requests return 429 with
`Retry-After` and no identity or claim existence details. An application or file in another applicant scope is 404. Missing reviewer role is 403; a reviewer outside case scope receives 404. A duplicate in another tenant
is presented as `review_required`, never as a uniqueness error naming the organisation or owner.

### Events

| Event                          | Published when                                  | Payload              | Consumers                                                      |
| ------------------------------ | ----------------------------------------------- | -------------------- | -------------------------------------------------------------- |
| `billing.signup_submitted`     | Current submitted snapshot commits              | SignupSubmittedV1    | Eligibility worker through its separately persisted work item. |
| `billing.signup_trial_started` | The complete trial transaction commits          | SignupTrialStartedV1 | Later onboarding analytics.                                    |
| `billing.signup_converted`     | A verified effective 0018 agreement is observed | SignupConvertedV1    | Later onboarding analytics.                                    |

```yaml
components:
  schemas:
    SignupEventID: { type: string, format: uuid, maxLength: 36 }
    SignupEventDate: { type: string, format: date, maxLength: 10 }
    SignupSubmittedV1:
      type: object
      required: [application_id, submitted_revision]
      properties:
        application_id: { $ref: "#/components/schemas/SignupEventID" }
        submitted_revision: { type: integer, format: int32, minimum: 1 }
    SignupTrialStartedV1:
      type: object
      required: [application_id, foundation_id, agreement_id, starts_on, ends_on]
      properties:
        application_id: { $ref: "#/components/schemas/SignupEventID" }
        foundation_id: { $ref: "#/components/schemas/SignupEventID" }
        agreement_id: { $ref: "#/components/schemas/SignupEventID" }
        starts_on: { $ref: "#/components/schemas/SignupEventDate" }
        ends_on: { $ref: "#/components/schemas/SignupEventDate" }
    SignupConvertedV1:
      type: object
      required: [application_id, foundation_id, conversion_id, agreement_id, effective_on]
      properties:
        application_id: { $ref: "#/components/schemas/SignupEventID" }
        foundation_id: { $ref: "#/components/schemas/SignupEventID" }
        conversion_id: { $ref: "#/components/schemas/SignupEventID" }
        agreement_id: { $ref: "#/components/schemas/SignupEventID" }
        effective_on: { $ref: "#/components/schemas/SignupEventDate" }
```

Use a transactional outbox. Payloads carry no council evidence, external identifiers, secrets, contacts or subjects.
No external consumer drives provisioning. **Consumed events.** None. Start eligibility from the guarded local
work item, resolve trial state with 0006, and apply paid conversion through the authenticated 0018 contract. The
existing events from org/entitlement owners retain their existing semantics after successful bootstrap.

### Module contracts

#### Exposed

Billing uses these boundaries for the effective paid workflow. Register authority for the internal completion
caller. The operation requires a settled 0018 result for the exact persisted handoff; no browser result can call it.

```go
type SignupConversionHandoff struct {
    ConversionID, ApplicationID, FoundationID, QuoteID value.ID
    ApprovedUnitIDs []value.ID
    RequestedBy auth.AccountID
    QuoteVersion int32
}

type SignupPaidAgreement struct {
    ConversionID, FoundationID, AgreementID value.ID
    ApprovedUnitIDs []value.ID
    EffectiveOn value.Date
}

type SignupConversionRecorder interface {
    RecordSignupPaidAgreement(ctx context.Context, tx pgx.Tx, in SignupPaidAgreement) error
}
```

0018 calls the recorder only when its accepted paid agreement is effective, or the signed-in operator polls
through the read contract below and schedules the same authoritative handoff. Support exactly one committed
agreement binding per conversion. A different agreement for the same conversion or a different approved unit
set fails closed. 0018 owns quote, offer acceptance, payment and entitlements. 0017 stores the resulting IDs
and outcome, never a duplicate commercial agreement.

#### Outside-system adapters

Billing uses narrow ports for Turnstile, SMS and credential-independent organisation evidence. Adapter credentials
are deployment-owned; endpoints and trusted verifier strategies are fixed per approved profile. All responses bind
to the application/evidence revision. Never call a remote provider while holding a business transaction.

```go
type SignupBotInput struct {
    Token string
    AttemptID value.ID
    ExpectedAction, ExpectedHostname, ExpectedContext string
}
type SignupBotResult struct {
    Verified bool
    IssuedAt time.Time
}
type SignupCodeMessage struct {
    ChallengeID value.ID
    Destination string // normalized Indonesian mobile
    Code string
    ExpiresAt time.Time
}
type SignupAuthorityInput struct {
    ApplicationID value.ID
    Revision int32
    SubjectRef value.ID // opaque identifier of the verified provisional principal
    ControllerRef value.ID
    DeclaredUnits []value.ID  // immutable draft unit slots
    CleanEvidenceIDs []value.ID
    ApprovedProfileID value.ID
}
type SignupAuthorityResult struct {
    VerificationID value.ID
    Revision int32
    ProfileID value.ID
    EntityVerified, UnitsVerified, SignerVerified bool
    ControllerCanonicalRef string
    VerifiedUnits []SignupVerifiedUnit
    SourceRef string
    CheckedAt, ExpiresAt time.Time
}
type SignupVerifiedUnit struct {
    DraftUnitID value.ID
    PrimaryNamespace, PrimaryCode string
    Aliases map[string]string // recognised NPSN/NSM issuer-code pairs
}
type SignupBotVerifier interface {
    Verify(ctx context.Context, in SignupBotInput) (SignupBotResult, error)
}
type SignupCodeSender interface {
    Send(ctx context.Context, m SignupCodeMessage) error
}
type SignupAuthorityVerifier interface {
    Check(ctx context.Context, in SignupAuthorityInput) (SignupAuthorityResult, error)
}
```

The authority port may handle an authorised issuer's digitally provable evidence, an approved independent
verification provider or reviewer-signed evidence. A lookup result without school-controller and signer proof
is unresolved. No credential sharing, registry scraping, statutory claim inferred only from PDF content or
automatic external legal registration. The profile specifies allowlisted issuer, lawful verification data sharing,
evidence freshness, anti-fraud checks and which role can approve exceptions. Treat provider timeouts as unknown,
provider false as failed, and unverifiable material as manual review. SMS provider sends idempotently by challenge
ID or supports a safe delivery lookup before retry.

#### Module contracts consumed

Use existing `auth.Subject(ctx context.Context) (auth.AccountID, bool)` (0003) for provisioned users, existing
`access.Can(ctx context.Context, permission string, target access.Target) error` (0005) for console and conversion
roles, `entitlement.StudentCap(ctx context.Context, foundation org.FoundationID, on value.Date) (int32, error)` and
`entitlement.State(ctx context.Context, unit org.UnitID, module string, on value.Date) (entitlement.State, error)`
(0006) for active trial displays. Existing `CheckStudentQuota` continues to run in 0007's writes.
Use `audit.Record(ctx context.Context, tx pgx.Tx, e audit.Entry) error` and
`RecordRead(ctx context.Context, r audit.Read) error` (0009) with the declared scope additions below.

Declarations for self-serve sign-up follow.

- **0002 deployment (declared in spec 0002).** Add
  `SignupDeploymentClearance(ctx context.Context, controllerClass string, policyRevision int32) (SignupDeploymentApproval, error)`.
  Return scoped approval ID, applicable hosting and purpose restrictions, transfer assessment revision, effective
  days and state. The 0002 deployment evidence and signed reviewer exception are authoritative. Existing
  `DeploymentClearance(ctx, foundation, unit)` remains the post-provisioned assisted scope. Public-scope processing
  requires affirmative deployment classification and the approved hosting path.
- **0003 auth (declared in spec 0003).** Add
  `VerifiedSignupIdentity(ctx context.Context) (SignupIdentity, error)` and
  `BindFirstOperator(ctx context.Context, tx pgx.Tx, in FirstOperatorBinding) (auth.AccountID, error)`.
  Identity proves current provider-verified primary email, encrypted/masked comparison capability, stable
  provisional subject ID, revision, established-account collision state and fresh identity assertion. The provisional authentication bootstrap also returns a short-lived opaque bot context
  for the browser to pass as widget cData. The verifier reads its expected value from server scope.
  Provisional sessions have only the public and signup capabilities. Binding consumes the same subject and
  revision into one active staff account mapped to the generated staff and foundation IDs. It requires no
  provider-side create call in the bootstrap transaction. Existing staff, board or console identities in another
  context are never changed by this path.
- **0004 org and document (declared in spec 0004).** Add
  `CheckSignupClaims(ctx context.Context, tx pgx.Tx, in SignupIdentityClaims) (SignupClaimStatus, error)` and
  `ProvisionSignupOrganisation(ctx context.Context, tx pgx.Tx, in ApprovedSignupOrganisation) (ProvisionedSignupOrganisation, error)`.
  Check/provision under canonical unit and controller locks, with the same canonical keys and race-proof constraints
  as assisted org creation. Respect old records with known NPSN/NSM aliases and return only clear, collided or
  unresolved to billing. Provision scope input is a verified immutable snapshot, never user-provided existing
  tenant IDs, and the result contains new foundation, institution and unit IDs. Add
  `PresignSignupUpload(ctx context.Context, scope SignupEvidenceScope, in SignupUploadRequest) (SignupUpload, error)`,
  `ClaimSignupUpload(ctx context.Context, tx pgx.Tx, scope SignupEvidenceScope, uploadID value.ID) (SignupStoredFile, error)`
  and `SignupEvidenceDownload(ctx context.Context, scope SignupEvidenceScope, fileID value.ID) (SignupEvidenceLink, error)`.
  The pre-tenant scope carries the application ID and verified applicant or assigned reviewer identity. The owner
  enforces type, inspection, expiry, single claim, ownership and short download, then migrates only the necessary
  references to the provisioned controller's protected archive.
- **0005 access (declared in spec 0005).** Add
  `GrantSignupOperators(ctx context.Context, tx pgx.Tx, identity auth.AccountID, newUnits []org.UnitID, evidenceID value.ID) error`.
  Grant operator access to exactly the approved units of the new foundation, never board or finance approval.
  Define provisional signup capabilities, restricted console scope and the verified conversion relation in the
  permission catalogue. A console reviewer cannot act on their own linked application.
- **0006 entitlement (declared in spec 0006).** Add
  `StartSignupTrial(ctx context.Context, tx pgx.Tx, in SignupTrialGrant) (TrialEntitlementAgreement, error)`.
  Input carries activation ID, new foundation and approved units, catalogue revision, `startsOn`, `endsOn`,
  cap and approved modules/features. Store one durable dedupe key per activation. Existing `core`, cap checks,
  source kinds and guard contracts apply. Distinguish trial agreement from paid. Accept a feature only when its
  existing guards and rollout permit; deferred feature picks never imply an active entitlement. 0018 owns the
  transactional replacement or continuation of trial by a paid agreement.
- **0007 people and roster (declared in spec 0007).** Add
  `CreateSignupOperatorStaff(ctx context.Context, tx pgx.Tx, in SignupOperatorStaff) (people.StaffID, error)`
  and `CreateSignupSchoolYears(ctx context.Context, tx pgx.Tx, in []SignupPlannedYear) error`.
  Create one genuine authorised staff record with assignments to the new units and planned school-year date
  ranges with two semesters per unit. Preserve the school level mapping, validation and starter permissions.
  No synthetic student enters the live tenant.
- **0009 audit/privacy (declared in spec 0009).** Extend audit to a verified provisional actor and a dedicated
  pre-tenant chain partition. `Record` and `RecordRead` must support guarded application references and
  disclosure purpose without logging raw contact or evidence. Add
  `RecordSignupProcessingAcceptance(ctx context.Context, tx pgx.Tx, in SignupProcessingAcceptance) (value.ID, error)`
  for immutable controller and processor documents bound to verified provisional identity and revision. This
  record neither replaces a pupil consent decision nor enables new processing purposes.
- **0015 notify (declared in spec 0015).** Add
  `EnqueueSignupNotice(ctx context.Context, tx pgx.Tx, msg SignupNotice) error`.
  Message carries application ID, verified recipient assertion reference, template key and dedupe key, never the
  raw evidence. Register `signup_review_update`, `signup_trial_started` and `signup_conversion_update` with
  no child data. Resolve the verified address inside the delivery boundary and retry without re-provisioning.

**0018 paid handoff (declared in spec 0018).** Consume `PublishedSignupEstimate(ctx context.Context, in SignupEstimateQuery) (SignupPriceEstimate, error)`,
`BeginSignupConversion(ctx context.Context, tx pgx.Tx, in SignupConversionHandoff) (value.ID, error)` and
`SignupPaidAgreementState(ctx context.Context, conversionID value.ID) (SignupPaidAgreement, bool, error)`.
Only published approved rate data appears in the calculator. The offer checks quote version, scope, signer
authority and applicable terms independently. 0018 returns an owned billing reference and supplies the exact
effective-agreement proof later. Pricing absence never creates a default charge.

Data in 0016 is an evidence pattern only. 0017 does not call its assisted completeness checks or create
`billing.activation_record` rows. The self-serve activation rows below carry reviewed evidence references,
source, responsible actor and immutable hashes with independent trial semantics.

## Data

Before activation, application data is platform data. It cannot use a dummy unit or an applicant-supplied
`X-Unit-ID`. Tables below carry `application_id` and verified `applicant_subject` where needed. Enable and force
RLS with owner policy bound to the provisional scope derived by 0003 and narrowly granted review/worker
policies. The bootstrap worker opens a dedicated transaction using the approved immutable snapshot and
minimal bootstrap privilege. No request can set a provisional or worker scope from request body values.
The owner of each resulting tenant table applies normal unit RLS and cross-module contracts. A separate
least-privilege claim lookup may read canonical keys and status, and never returns target other-tenant data.

All domain IDs are UUIDv7 generated on the server. Legal/evidence records are append-only. Use `bigint` for
integer rupiah, `date` for school days, `timestamptz` for instants, `bytea` for hashes/encrypted material,
and `version integer NOT NULL DEFAULT 1` for mutable projections. App-role grants below are scoped via RLS.

| Table (billing unless noted)                 | Key columns and constraints                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Grants                                                                                   |
| -------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `signup_application`                         | `id uuid PK, applicant_subject uuid, provider_identity_digest bytea, email_verification_revision int, encrypted_verified_address bytea, phone_proof_id uuid NULL, shape text NULL, controller_class text NULL, status text, catalogue_revision int NULL, draft_digest bytea NULL, latest_acceptance_id uuid NULL, current_submit_id uuid NULL, version, created_at, updated_at, expires_at`. Partial unique one open application per subject. Index status/updated_at/id. Never persist provider session or plaintext credentials.                                            | Scoped SELECT, INSERT and state fields UPDATE.                                           |
| `signup_entity_draft`                        | `application_id uuid PK, controller_kind text, encrypted_legal_name bytea, registration_digest bytea NULL, encrypted_registration_reference bytea NULL, locality text, representative_role text, module_keys text[], updated_at`. Index application. Created terms bind this row by digest.                                                                                                                                                                                                                                                                                   | Scoped SELECT, INSERT, UPDATE during editable state.                                     |
| `signup_unit_draft`                          | `id uuid PK, application_id uuid, stream text, level text, npsn text NULL, nsm text NULL, name text, locality text, zone text, school_year_start date, slot smallint`. Scoped partial uniqueness on app/NPSN and app/NSM. Check NPSN/NSM patterns, level/stream and max slot. Draft replacements retain superseded slots in submitted evidence.                                                                                                                                                                                                                               | Scoped SELECT, INSERT and editable state UPDATE.                                         |
| `signup_contact_verification`                | `id uuid PK, application_id uuid, contact_digest bytea, encrypted_destination bytea, code_digest bytea, provider_dispatch_digest bytea NULL, status text, attempts smallint, expires_at, resend_after, verified_at NULL, superseded_at NULL, created_at`. One live challenge per application. Counter and code state change together. Expired secret material is purged after completion.                                                                                                                                                                                     | Scoped SELECT of state-only view; writes via narrow owner commands.                      |
| `signup_attempt` and `signup_rate_window`    | Attempt `id uuid PK, nullable application_id, applicant_digest bytea, request_digest bytea, challenge_digest bytea, status text, expires_at`. Unique actor, action and idempotency key digest. Rate row `dimension text, key_digest bytea, window_start, count int, expires_at`, PK dimension/key/window. Atomic counters and short TTL. Raw bot tokens never persist.                                                                                                                                                                                                        | Guard service SELECT, INSERT, UPDATE, scheduled expiry only.                             |
| `signup_evidence`                            | `id uuid PK, application_id uuid, document_id uuid, kind text, object_digest bytea, evidence_revision int, supersedes_evidence_id uuid NULL, created_at`. Unique claimed document; inspection and supersession recorded as append observations. Active evidence count capped at ten. Document owner handles storage.                                                                                                                                                                                                                                                          | Scoped SELECT, INSERT.                                                                   |
| `signup_legal_acceptance`                    | `id uuid PK, application_id uuid, draft_digest bytea, signer_subject uuid, contact_proof_id uuid, terms_id uuid, terms_hash bytea, dpa_id uuid, dpa_hash bytea, privacy_acceptance_id uuid, controller_class text, authority_attested boolean CHECK (authority_attested), source_digest bytea, accepted_at`. Unique application/current draft/contact and legal bundle digest tuple. No edits.                                                                                                                                                                                | Scoped SELECT, INSERT.                                                                   |
| `signup_submission`                          | `id uuid PK, application_id uuid, revision int, draft_digest bytea, snapshot jsonb, acceptance_id uuid, submitted_at`. Unique app/revision. Snapshot stores owned IDs, normalized claims and accepted revisions, no secret codes. Protected by applicant, review and worker scopes.                                                                                                                                                                                                                                                                                           | Scoped SELECT, INSERT.                                                                   |
| `signup_identity_claim`                      | `id uuid PK, application_id uuid, submission_id uuid, namespace text, canonical_digest bytea, claim_kind text, state text, expires_at, created_at`. Unique namespace/canonical digest among current reservations. Expired lease releases in owning transaction. Org maintains the authoritative existing unit uniqueness. Lock in namespace/digest order for assisted/self-serve interoperability.                                                                                                                                                                            | Guard scope SELECT, INSERT, state UPDATE. Applicant output never includes another owner. |
| `signup_authority_check`                     | `id uuid PK, application_id uuid, submission_id uuid, profile_id uuid, revision int, source_kind text, source_reference_digest bytea, protected_source_ref bytea, reviewer_subject uuid NULL, controller_result text, unit_result text, signer_result text, authoritative_claims jsonb, checked_at, expires_at`. Verification and signed reviewer conclusions append independently.                                                                                                                                                                                           | Scoped SELECT, INSERT; no mutable proof.                                                 |
| `signup_review` and `signup_review_decision` | Queue projection `application_id uuid PK, submission_id uuid, assigned_team text, queued_at, due_at, reasons text[], status text, version`. Decision `id uuid PK, application_id uuid, submitted_revision int, decision text, reason text, authority_check_id uuid NULL, deployment_clearance_id uuid NULL, decided_by uuid, decided_at` unique app and decision revision. Review enumeration uses queue assignment and privileged capability.                                                                                                                                | Queue scoped SELECT, INSERT, state UPDATE. Decision SELECT, INSERT.                      |
| `signup_activation`                          | `id uuid PK, application_id uuid UNIQUE, submission_id uuid, foundation_id uuid, activation_evidence_id uuid, operator_id uuid, agreement_id uuid, verified_authority_id uuid, deployment_clearance_id uuid, review_decision_id uuid NULL, trial_catalogue_revision int, cap int, starts_on date, ends_on date, created_at`. Immutable unit membership evidence via `signup_activation_unit` with unique activation/unit; record institution and planned school-year IDs where available. Unique legal-controller trial fingerprint across current and historical activation. | Scope-authorised SELECT, system INSERT only.                                             |
| `signup_conversion`                          | `id uuid PK, activation_id uuid, foundation_id uuid, quote_id uuid, quote_version int, requested_by uuid, scope_digest bytea, billing_reference_id uuid NULL, paid_agreement_id uuid NULL, effective_on date NULL, status text, created_at, updated_at, version`. Unique open handoff per activation. Unique non-null paid agreement and successful conversion per activation.                                                                                                                                                                                                | Verified current conversion scope SELECT, INSERT and workflow fields UPDATE.             |
| `signup_work`, `idempotency`, `outbox`       | Work `id uuid PK, application_id uuid, source_id uuid, kind text, status text, attempt int, retry_at, lease_until NULL, last_failure_code text NULL`. Unique application/source/kind. Existing billing idempotency and transactional outbox use verified scope and safe references. Permanent conversion idempotency, other keys seven days.                                                                                                                                                                                                                                  | Narrow work queue and existing outbox grants.                                            |

Retention defaults pending owner approval: draft idle expiry at 30 days, review lease seven days with a documented
renewal up to 30 days, rejected/cancelled file cleanup at 90 days absent legal hold. Remove raw failed proofs and
secret codes as soon as their purpose ends. Preserve minimal legal agreement, controller, trial dedupe, billing,
audit and activation evidence for approved classes and keep file access purpose-bound. The effect of retention on
tax/company records and overseas hosting is decided by the controller/profile and the applicable rule. [Retention
and cross-border transfer](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

Use additive migrations and no backfill of assisted applications. Seed no live applicants from production data.
The cutoff between pre-tenant and real tenant permissions is the successful provisioning commit.

## Behaviour

### Application state

```mermaid
stateDiagram-v2
    [*] --> Draft
    Draft --> Checking: verified submission
    Checking --> ReviewRequired: unresolved or flagged
    Checking --> Approved: independent evidence and automatic policy
    ReviewRequired --> NeedsChanges: reviewer requests correction
    ReviewRequired --> Rejected: reviewer rejects or refers to assisted
    ReviewRequired --> Approved: reviewer confirms lawful scope
    NeedsChanges --> Checking: current evidence and fresh acceptance
    Draft --> Cancelled: applicant cancels
    Checking --> Cancelled: applicant cancels before bootstrap lease
    ReviewRequired --> Cancelled: applicant cancels
    NeedsChanges --> Cancelled: applicant cancels
    Draft --> Expired: idle deadline
    NeedsChanges --> Expired: idle deadline
    ReviewRequired --> Expired: unrenewed review deadline
    Approved --> Provisioning: guarded worker lease
    Provisioning --> ReviewRequired: valid scope or authority no longer proved
    Provisioning --> TrialActive: complete bootstrap transaction
    TrialActive --> TrialLapsed: entitlement ends
    TrialActive --> Paid: effective 0018 agreement
    TrialLapsed --> Paid: effective 0018 agreement
```

```mermaid
sequenceDiagram
    actor Applicant
    participant Identity as Identity and contact verification
    participant Billing as Sign-up and evidence
    participant Reviewer as Authority verification or console review
    participant Bootstrap as Organisation and trial bootstrap
    participant Paid as Billing agreement 0018
    Applicant->>Identity: Verify email and sign in through provisional scope
    Applicant->>Billing: Submit verified bot challenge and open draft
    Billing->>Identity: Issue SMS challenge and verify submitted code
    Applicant->>Billing: Declare controller and units and attach clean evidence
    Applicant->>Billing: Accept terms and DPA for this revision
    Billing->>Reviewer: Verify authority, claims and deployment eligibility
    Reviewer-->>Billing: Approved evidence or review state
    Billing->>Bootstrap: Provision exact approved snapshot in one transaction
    Bootstrap-->>Applicant: First operator and trial status after commit
    Applicant->>Paid: Request scoped commercial agreement handoff
    Paid-->>Billing: Accepted agreement becomes effective
```

### Contact and abuse checks

Let a provisionally authenticated applicant resume one draft per verified provider account. A fresh email verifier
assertion is required at start, submission and provisioning, and applies the current approved domain list.
Normalise only the email domain to lowercase and internationalised ASCII form. Do not remove plus tags or assume
two providers canonicalise the mailbox the same way. Use server-keyed hashes of issuer subject and contact for
deduplication/rates. Require a server-side Turnstile Siteverify result with expected hostname, action `signup`,
opaque attempt binding and age no more than 300 seconds. Never treat the browser widget result as proof.
Reuse the verification attempt ID for retries allowed by the provider. A matching successful start replay bypasses
re-consuming the same challenge but still requires current verified principal. Treat missing configuration or
unknown evidence as temporary. Policy changes or revocation cannot be bypassed by retry.

Draft limits for review are five starts per verified identity per hour, thirty per source network per hour, three SMS
sends per application and destination per rolling 24 hours, minimum 60 seconds between sends, and five verify
attempts per challenge. Rate identifier buckets rotate under the retention policy and return generic errors.
Apply additional aggregate worker and anonymous catalogue budgets. A new code uses cryptographically random six
digits and expires ten minutes after queueing. Rotate active challenge under one lock. Store only a keyed verifier
and a short-lived encrypted delivery envelope. Do not send multiple fresh codes for a retry of the same request.
An incorrect attempt increments and commits the failed-attempt counter atomically without accepting the code.
Revalidate current proof and its max age (proposed 30 days) before provisioning. Stale proofs return the application
for correction and acceptance. Log safe outcome codes and counts. Preserve a basic accessibility path to assisted
verification when the anti-abuse challenge cannot be completed.

### Evidence, authority and uniqueness

Use isolated upload locations scoped to a draft. Accept 10 MiB PDF files after exact byte count/magic, allowlisted
format inspection and malware checks. Do not open arbitrary or embedded URLs during inspection. Serve reviewer
downloads as protected attachments. A failed scanner leaves evidence pending or rejected; no provisioning uses such
evidence. Replacing a file creates a new history entry and invalidates the affected acceptance. The authority and unit-affiliation documents may cover several units if they identify each one. For foundation
evidence compare the notarised name and ministerial approval to authoritative registration. For school evidence
confirm actual operating authority, published identity and the representative's mandate. Ask for a lawful source
record, not national personal identifiers. A Kemenag stream and a Kemendikdasmen stream can be under one controller,
but each unit has its own evidence. Use document titles as classification only, never as independent proof.

Build the submission digest from canonical legal entity and controller evidence, unit identifiers and aliases when
available, roster starts, approved catalogue, chosen modules, proof IDs and exact evidence hashes. Preserve case and
leading zeroes in canonical unit keys. First check local collisions without exposing any ownership. Reserve all
known canonical keys under sorted locks; before approval also prove aliases and entity-unit ownership.
The org counterpart performs the same locking and production uniqueness checks for assisted work. If an alias or
legal root cannot be confidently matched, review holds the draft and no privileges leak. Reservations expire
separately and are not proof of title. Release unused keys on terminal cancellation or rejection. On conflicting
applications neither can move existing ownership. The verified owner may request assisted access via a separate
process. Store only safe dispute reasons in the applicant view. Keep a minimal approval fingerprint to prevent
trial recycling after cleanup.

Require an active authority profile and verified evidence revision. Automatic approval requires every positive
proof, clear duplicates, current DPA/terms, non-disposable verified contact and a deployment class approved for
that unit. A public case or unsupported entity requires named console review even if a registry result is positive.
The reviewer records a scoped source check with a current application version, then decides the same snapshot. Approval
requires the latest complete independent verification and approved deployment evidence. A reviewer who confirms a claim records a dated approved source for the exact declared identities and controller. If that source identifies an undeclared alternate NPSN or NSM, the reviewer requests a corrected submission rather than approving an incomplete alias set. A new reviewer conclusion
invalidates any in-flight prior approval if it changes the version before provisioning. A request for correction
unlocks only that application's revision, expires old attachments as applicable and forces a current snapshot.
Keep reviewer notes and authority results scoped and minimally identifying. Do not attach authority detail to email.

### Bootstrap and handoff

The approval decision fixes the snapshot and sources. Lease a unique work item. In a single transaction recheck
application state/version, identity revisions, fresh evidence, root and unit keys, deployment clearance and policy.
Create the approved root and institution/unit rows; one default institution per unit keeps the branch structure
reversible. Create one approved staff profile and assignments, bind the same provisional identity into the first
operator account, and grant only operator roles for these units. Seed each planned July–June academic year with two
default semesters, July–December and January–June, and leave exact dates for school review. Record active trial
agreement and the immutable activation evidence, then publish existing module events in their owner transactions.
No external call can approve new permissions between checks and commit. A transaction failure rolls all of these
back. A worker restart observes the existing activation key; it cannot duplicate account, roster, org or agreement.
After commit refresh normal authentication to populate memberships and end provisional writes. The application read may recognise the same bound principal through its current staff session, using the immutable application-to-operator binding and existing membership. This read grant never grants unrelated application or tenant writes.

Start the 14 days at the Asia/Jakarta school date of activation and end inclusively after 13 further days. Keep
one 100-active-student cap across the foundation using 0006 counting and concurrent quota enforcement. Cap and
trial window come from the approved catalogue, not from the price-estimate form. Core and selected available
modules activate through 0006. Separate fee, Savings, gateway and real pupil-data clearance carries across.
Neither a synthetic sample nor this quota overrides article 25 child authority. When no following agreement
covers a school day, use expired/read-only behaviour required by 0006. Retain the original nonrenewal result.
Do not create a new trial after expiry, cancellation of paid onboarding, operator change or unit rearrangement.

For conversion, confirm a current home-unit operator also holds the organisation-specific legal authority, active
DPA and quote for the exact approved set. A sign-up operator alone does not prove contract signing authority.
Pass the stable conversion ID and other keys to 0018 in the guarded handoff transaction. Return pending or
`awaiting_agreement` until the owner proves success. Only 0018 updates paid terms and grants, effective on the
approved date without overlapping or doubling quota. A stale callback or offer revision is rejected. Retries,
cancellations and dependency failures preserve the original trial and its expiry. An effective 0018 agreement
is allowed after lapse under verified scope, with no retroactive reinstatement of trial dates. Published estimate
never becomes a charge, even when it happens to equal the final quote.

## Threat model

Assets include verified identity bindings, contact proof, legal documents, canonical unit claims, trial grants,
audit and paid handoff records. Actors include applicants, existing operators, eligibility workers, reviewers and
external challenge/evidence providers.

| Abuse or failure                                                      | Control and proof                                                                                                                                                                       |
| --------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Impostor opens a tenant for an existing NPSN or a different NSM alias | Independent controller/authority proof, canonical claimed identities and shared uniqueness with assisted org. Return generic review and never attach a new subject to an existing unit. |
| Caller guesses another draft, upload or verification code             | Owner-scoped RLS, verified provisional identity, per-app document scope and code hashes with strict budgets.                                                                            |
| Automated trial farming, alias recycling or oversubscribed enrolment  | Bot validation, disposable email policy, phone and identity rate limits, durable legal controller and unit dedupe, and one transactional foundation quota.                              |
| Legal document attack or cross-scope evidence disclosure              | Isolated PDF intake, inspection and attachment-only download, signed access capability, per-read audit, evidence retention and no raw uploads in logs.                                  |
| A reviewer approves their own claim or a stale manipulated revision   | Review-specific scope, maker separation, immutable signed check, version guard, provider contact refresh and safe fallback.                                                             |
| Partial bootstrap or retry gives duplicate membership or trial rights | Scoped transaction, owner-level idempotency, immutable approval, postcommit scope refresh and no external create calls inside commit.                                                   |
| Fake payment status creates entitlement                               | Authenticated 0018 boundary, exact paid agreement/unit/date verification and no direct paid provisioning via applicant routes.                                                          |
| Guardian/child data is entered in the wrong regulatory profile        | No pupil data in intake; DPA, deployment evidence and child-processing permissions remain prerequisites to actual data processing.                                                      |
| Provider dependency failure causes verification bypass or extra SMS   | Trusted secret configuration, typed retry and unknown statuses, dedupe key tied to the same challenge/attempt and fail-closed state.                                                    |

## Acceptance Criteria

### AC-001: C1 happy path: foundation trial without staff intervention

Covers: FR-001, FR-002, FR-005, FR-006, FR-007, FR-008, FR-009, FR-010, FR-012, FR-013, BR-002, BR-004, UX-001, UX-002

Given an authorised verified applicant, independent proof for a private yayasan with TK and MI, both verified contacts,
the required clean evidence and clear claims, When the applicant accepts the current bundle and submits, Then no
reviewer action is required, both units are registered to that actual controller with separate identities, exactly one
first operator gains scoped membership, and the trial window and cap match the approved catalogue.

### AC-002: C1 happy path: private one-school signup

Covers: FR-005, FR-006, FR-007, FR-009, FR-010, FR-012, BR-001, BR-002

Given a standalone private sekolah with independently verified legal operator and a valid alphanumeric NPSN, When
it completes the wizard, Then the production root names the actual controller, has exactly one approved unit, and
never creates a fictitious foundation status. A second unit on the standalone form is refused before eligibility.

### AC-003: C2 validation: normalised unit identity and local academic dates

Covers: FR-005, FR-006, FR-007, FR-009, BR-002, BR-004, UX-001

Given a madrasah without an NSM, a sekolah with an invalid NPSN, duplicate draft IDs or a mismatched level or July year,
When the applicant submits, Then the relevant field is rejected. Given an NSM with leading zeroes or uppercase
alphanumeric NPSN, When valid canonical data is received, Then the same identifier is retained throughout checking.

### AC-004: C3 permission: verified contacts do not grant authority

Covers: FR-001, FR-002, FR-007, FR-008, FR-010, FR-011, FR-012, BR-001, BR-003

Given an email and phone holder without credible representative authority on the proposed unit, When they submit a signed
attestation or request tenant enrolment, Then they remain provisional or in review, and no staff account, trial rights
or existing unit membership is created. A console staff identity cannot enter that path.

### AC-005: C4 tenancy: draft, document and unit isolation

Covers: FR-001, FR-003, FR-007, FR-009, FR-011, FR-014, FR-016, BR-001, BR-002, BR-006

Given two applicants and two provisioned units, When one applicant calls another's draft, challenge or upload, a reviewer
without assignment requests another case, or an operator tries conversion with a foreign unit header, Then scope is
refused without revealing owner details. Database isolation covers both provisional application policies and ordinary
tenant policies after activation.

### AC-006: C5 concurrency: duplicate claim and existing tenant

Covers: FR-009, FR-010, FR-011, FR-012, FR-015, BR-002, BR-005, NFR-002

Given applications matching the same school by NPSN, linked NSM or canonical verified alias, When two submits or an
assisted creation race, Then at most one legitimate claim can create the unit and neither inherits an existing tenant.
Unresolved claims enter review with generic applicant copy. Expiry releases a tentative lock without weakening
production uniqueness.

### AC-007: C5 concurrency: bootstrap restart and contact change

Covers: FR-001, FR-002, FR-003, FR-008, FR-009, FR-012, FR-017, BR-001, BR-003, BR-005, NFR-002

Given a duplicated request key and one approved job, When provisioning workers race and one fails after staff binding
but before trial commit, Then the failed transaction leaves no visible staff, root, member or quota and retry commits
one result. If the verified contact or snapshot changes before commit, Then the old approval cannot provision.

### AC-008: C2 validation: bot and SMS controls

Covers: FR-001, FR-002, FR-003, FR-016, BR-006, UX-001

Given an expired or reused Turnstile token, disposable email, malformed phone, expired OTP or sixth wrong attempt, When
the applicant advances, Then the request fails or is rate-limited without revealing another application. Five distinct wrong attempts close the active challenge. A replay of one logical attempt does not reset or increment its charged attempt again, and a network retry of a dispatch does not send a new code.

### AC-009: C2 validation: legal file and agreement revision

Covers: FR-007, FR-008, FR-009, FR-010, FR-011, FR-016, BR-003, BR-006, NFR-003

Given a PDF wrapper on an unsafe file, an attachment from another applicant, a mandatory missing deed or an older
DPA revision, When the applicant attaches, accepts or submits, Then none can become eligible. Changing clean evidence
after acceptance requires a fresh current legal acceptance. An approved authority result for an older revision cannot
unlock the new one.

### AC-010: C3 permission: approved reviewer for a public or unsupported case

Covers: FR-009, FR-010, FR-011, FR-012, FR-016, BR-001, BR-003, BR-005

Given a public commissioning case with valid format and a self-interested or unassigned reviewer, When someone tries
to approve it without independent legal and deployment proof or from the wrong console role, Then no activation occurs.
A separately authorised reviewer can request proof or approve only when the exact case and deployment evidence are
valid. Notification contains no reason that exposes another tenant's identity.

### AC-011: C5 concurrency: review version and safe evidence reads

Covers: FR-007, FR-008, FR-011, FR-015, FR-016, BR-003, BR-006, NFR-002

Given a reviewer sees version 4 and a legal proof has just been superseded, When the reviewer approves with version
4, Then the API returns 412 and leaves the newer case pending. When an unaudited or expired evidence link is used,
Then it does not expose the file.

### AC-012: C6 money and limits: quote and foundation cap

Covers: FR-004, FR-012, FR-013, FR-014, BR-004, BR-005, NFR-002, UX-003

Given a two-unit trial with one cap of 100 active pupils and 99 counted under 0006, When each unit concurrently tries
to admit one pupil, Then one admission commits and the other is refused. When a user submits a fabricated price,
an unpublished term or a paid quote for the wrong unit set, Then no commercial change occurs. Calculator fields use
whole rupiah from published pricing only.

### AC-013: C7 audit: immutable acceptance and activation evidence

Covers: FR-007, FR-008, FR-011, FR-012, FR-015, FR-016, BR-003, BR-006

Given a completed authority check and a signed draft, When the reviewer reads evidence or activation commits, Then
the chain records scoped actor, purpose, accepted revisions, rule revision and evidence references. The final
snapshot and decision remain immutable. If the audit write fails, Then no download or activation is granted.
Pupil identifiers, OTPs and raw contact or attachment contents are absent from log output.

### AC-014: C8 notice: verified minimal delivery

Covers: FR-002, FR-003, FR-010, FR-011, FR-012, FR-014, FR-016, BR-006, UX-002

Given a status transition and an initial email or SMS delivery failure, When the sender retries, Then the applicant
receives only the current action and safe portal context after delivery is available, with no duplicate
provisioning, additional verification proof or cross-tenant data.

### AC-015: C9 entitlement: pause, product gates and lapse

Covers: FR-001, FR-004, FR-012, FR-013, FR-014, FR-017, BR-004, BR-005, UX-002

Given a paused launch, unavailable commercial pricing, or a lapsed trial with no paid agreement, When the applicant
starts, estimates or attempts a disabled product write, Then new start is blocked when paused, unpublished
pricing is unavailable, module access follows 0006 and authorised historical reads remain as allowed. A request
to add Savings, fees or gateway does not skip independent clearance.

### AC-016: C10 external failure: verification and scan

Covers: FR-001, FR-003, FR-007, FR-010, FR-012, FR-017, BR-006, UX-002

Given a Turnstile timeout, unknown SMS delivery, scanner failure or inability to verify an external authority source,
When the applicant retries, Then the same safe operation can resume, no contact or document is marked verified
without evidence, and only a checked or reviewed approval can start production.

### AC-017: C5 concurrency: paid handoff and delayed effective agreement

Covers: FR-012, FR-013, FR-014, FR-017, BR-004, BR-005, NFR-002

Given two simultaneous handoff requests or a successful billing outcome delivered twice, When the scoped 0018
record is checked, Then there is one effective agreement binding and no second quota. A wrong unit set, stale quote
or unpaid receipt cannot set paid state. When 0018 is down, Then the original trial dates remain and the handoff
retries the same authenticated business key.

### AC-018: C11 reports and archive: protected activation and sample

Covers: FR-004, FR-011, FR-012, FR-013, FR-015, FR-016, BR-002, BR-006

Given synthetic examples, one assisted client and one completed self-serve trial, When an authorised reviewer
reads its snapshot and the applicant opens sample data, Then the immutable conclusion shows the original cap,
scope and verification sources without assisted-client metrics, and the sample exposes no production unit or
student. When a draft ages out, Then its tentative keys are released and protected retained evidence obeys
the approved schedule.

### AC-019: C12 usability: responsive plain Indonesian sign-up

Covers: FR-002, FR-003, FR-004, FR-005, FR-007, FR-008, FR-011, FR-014, NFR-001, NFR-003, UX-001, UX-002, UX-003

Given synthetic load and an applicant using a 360 CSS pixel screen, keyboard, screen reader and 200% zoom, When
they resume contact verification, submit clear or invalid evidence and follow later status, Then the form has
readable labels, exact next steps and non-colour status, safe retry preserves the draft, and p95 for local
operations meets the stated budget.

## Stories

| Story    | Title                                                                    | Delivers                                       | Depends on                         | Size |
| -------- | ------------------------------------------------------------------------ | ---------------------------------------------- | ---------------------------------- | ---- |
| ST-24.0  | Contract: signup operations with 501 responses and domain contracts      | Contract, AC-003, AC-005 request boundaries    | —                                  | S    |
| ST-24.1  | Backend: provisional scopes, draft ownership, bot policy and rate limits | AC-004, AC-005, AC-008, AC-016                 | ST-24.0, 0003 and 0005 additions   | M    |
| ST-24.2  | Backend: OTP and protected applicant notices                             | AC-008, AC-014, AC-016                         | ST-24.1, 0015 addition             | M    |
| ST-24.3  | Backend: school declarations, upload and legal acceptance                | AC-002, AC-003, AC-005, AC-009, AC-013         | ST-24.1, 0004 and 0009 additions   | M    |
| ST-24.4  | Backend: claims, authority verification and review lease                 | AC-004, AC-006, AC-009, AC-010, AC-011         | ST-24.3, 0002 and 0004 additions   | M    |
| ST-24.5  | Backend: organisation, account, roster, trial and immutable activation   | AC-001, AC-002, AC-007, AC-012, AC-013, AC-015 | ST-24.4, 0003–0007 additions       | M    |
| ST-24.6  | Backend: public catalogue, calculator and synthetic preview              | AC-012, AC-015, AC-018                         | ST-24.0, 0018 published estimates  | S    |
| ST-24.7  | Backend: authorised billing handoff and terminal state                   | AC-005, AC-012, AC-014, AC-015, AC-017         | ST-24.5, 0018 handoff agreement    | M    |
| ST-24.8  | Backend: lifecycle and evidence expiry                                   | AC-006, AC-011, AC-013, AC-018                 | ST-24.4, ST-24.5                   | S    |
| ST-24.9  | Web: public calculator, wizard, proof and status                         | AC-001–AC-004, AC-008, AC-009, AC-016, AC-019  | ST-24.0                            | M    |
| ST-24.10 | Console: queue, document disclosure and decisions                        | AC-010, AC-011, AC-013, AC-018, AC-019         | ST-24.0                            | M    |
| ST-24.11 | Web: first access and paid handoff view                                  | AC-001, AC-012, AC-014, AC-015, AC-017, AC-019 | ST-24.0                            | S    |
| ST-24.12 | Staging: scoped retry and activation verification                        | AC-005, AC-006, AC-007, AC-012, AC-017, AC-019 | ST-24.5, ST-24.7, ST-24.9–ST-24.11 | S    |

## Rollout

Use `billing.self_serve_signup` for the launch switch. Start dark and stage the synthetic sample and calculator
first. Review approved profile and evidence handling before connecting real authority or delivery providers. Test
two distinct establishments (one school and one madrasah), alias and assisted races, review redaction, authority
renewal, trial cutoff and conversion before enabling an approved private cohort. Keep unproven evidence paths in
the review queue and narrow enablement to verified deployment classes. Do not backfill existing assisted clients.

Pause new starts and submissions on rollout problems. Provide current status and cancellation when the requester
remains authorised, preserve existing activation and production scope, and only finish pre-existing work when
its approval and rules are still effective. Review an explicit stop for pending automatic approvals on a
verification or configuration incident. Follow 0002 incident handling and data retention obligations.

## Open Questions

- [BLOCKING] Which independent authority verifier or issuer-backed evidence profile can prove legal existence, unit ownership or authorised operation, and signer authority for the first automatic private cohort? Without it, use synthetic preview or review before a real trial. Decides: Fariz, with the reviewer named in 0017's review queue. By: before ST-24.5 runs on real data. Meanwhile ST-24.0 declares the evidence profile as a provider-neutral enum and every real claim goes to manual review.
- [BLOCKING] Who approves the trial catalogue, 14-day window, 100-student cap, published terms, DPA, retention schedule and 0018 prices before accepting real sign-ups or paid handoffs? Decides: Fariz. By: before the v0.3.0 production release. Meanwhile ST-24.0 uses the proposed values (14 days, 100 students) as settings, not constants.
- [BLOCKING] Which verified email and SMS providers and scope/abuse configuration are approved for first public use, and which 0002 deployment profiles permit live school records under the PDP and PSE rules? Decides: Fariz for providers; the data controller of each foundation for live records. By: before ST-24.2 is enabled outside staging. Meanwhile the contract keeps provider names out of the API and ST-24.2 uses a sandbox provider.

## Changes

- 2026-12-05: Drafted EP-24 applicant verification, independent authority review, scoped activation, trial and 0018 handoff.

- 6 December 2026: declared contracts requested by later specs (0002, 0003, 0004, 0005, 0006, 0007, 0009, 0015).
- 2026-12-07: each BLOCKING question names who decides, by when, and what the contract story assumes meanwhile.
- 2026-12-07: Summary for approval added.

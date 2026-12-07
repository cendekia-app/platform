# 0025. Mobile app

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.4.0
Epics: EP-31
Modules: auth, access, org, people, roster, privacy, audit, entitlement, finance, attendance, communication, notify
Depends on: 0001 (savings and deposits), 0003 (identity), 0004 (unit scope), 0005 (permissions), 0006 (entitlement and flags), 0007 (authority and roster), 0009 (consent and audit), 0013 (debit decisions), 0015 (notifications), 0019 (fees), 0022 (attendance), 0023 (announcements and push handoff)
Updated: 2026-12-05

## Summary for approval

- **Decides:** one app for verified adult guardians (savings balance, bills, attendance, notices, and deciding pending
  deductions under 0013's rules) and for staff (collective deposits, attendance), on the same backend as the web.
  Sessions are bound to the device, a guardian sees only their own children, and the role is fixed per request.
- **Leaves out:** student sign-in; mobile payments (0020); publishing notices (0023); payout codes before 0029.
- **Assumed defaults a reviewer may strike:** offline child views kept four hours.
- **Risks:** the identity provider's mobile flow must prove the device binding (BLOCKING, can stop ST-31.1); push
  processors abroad (off per unit until approved).
- **Release split:** every story is v0.4.0.

## Objective

Give verified adult guardians one app to check each child's tabungan, tagihan, kehadiran and pengumuman, and decide
pending savings deductions. Guardians can view withdrawal requests before visiting the school desk. Give staff
the same app for their assigned work, including collective deposits and attendance. Release on both stores for EP-31. In staging, a guardian with children in the MI and MTs
can switch units and see only their own children. A wali kelas can finish one deposit and one attendance register
against the same backend records as the web app. A returning user can open a limited, dated view during a dropped
connection.

## Evidence and assumptions

- The PRD calls for one app with roles, strict privacy, low-end Android and weak connections. EP-31 adds guardian
  approvals and teacher deposits to the daily release. [PRD](../../PRD.md) · [Roadmap EP-31 and D4](../ROADMAP.md)
- A yayasan may share staff and guardians across a TK, MI and MTs while each unit keeps separate records and books.
  The July–June tahun ajaran usually has semester ganjil and genap. Actual dated assignments and calendars come
  from the unit. Dapodik/Verval PD and Kemenag EMIS are operator reference workflows. NPSN and NSM are institutional
  identifiers, and pupil NISN or NIK does not prove a person's authority. [Ecosystem §§3, 4 and 6](../architecture/external-systems.md)
- UU 27/2022 arts. 4 and 25 drive child-specific authority, an applicable notice and consent. Arts. 34, 46, 53 and
  56 and PP 71/2019 drive impact assessment, incident escalation, DPO applicability and processing location decisions.
  Adult access to pupil records requires a documented applicability assessment under PP 17/2025 and Permenkomdigi
  9/2026. [Ecosystem §§5, 7](../architecture/external-systems.md#5-regulations-and-required-spec-coverage) · [UU 27/2022](https://peraturan.bpk.go.id/Details/229798/uu-no-27-tahun-2022)
- Committee collections are voluntary donations or aid under Permendikbud 75/2016 arts. 10 and 12. Fee eligibility
  depends on level, funding, local rules and the basic-education financing analysis, including MK 3/PUU-XXII/2024.
  Finance owns that assessment and bills. School-held savings are a school liability, separate from bank SimPel or
  SimPel iB. VA and QRIS are payment channels under the payment owner's controls. A reference, QR display or provider
  notification gives the app no basis to mark a bill settled or pass merchant MDR to a guardian.
  [Ecosystem §§3, 5 and 6](../architecture/external-systems.md) · [Bank Indonesia QRIS MDR guidance](https://www.bi.go.id/id/publikasi/ruang-media/cerita-bi/Pages/mdr-qris.aspx)
- Assumption: a school operator can verify an adult in person on first pairing and during recovery. The initial
  rollout requires this workflow. The cache window and device limits below are proposed release criteria.

## Non-Goals

- Student sign-in, family-account sharing, remote proofing by national ID or direct ministry integrations.
- Mobile payment initiation, QRIS/VA issuance, bank savings, and fee-policy administration. See 0019 and 0020.
- Publishing announcements, chat, WhatsApp and surveys (0023). Staff check-in, kiosk and timetable capture remain
  under their owning flows. The initial mobile attendance write surface is the daily register.
- Mobile export, payout codes before 0029, and offline debit decisions or deposit posting.

## Requirements

- FR-001: When an adult completes interactive Clerk sign-in on mobile, the system shall verify the provider session and the installation key proof before binding the session, preserve staff MFA, and map the verified identity to the Cendekia subject.
- FR-002: When an operator pairs a signed-in adult in person using a single-use code and a verified guardian–child relationship with current mobile-view consent, the system shall link the account to that guardian in the operator's unit, granting only the guardian relation. If pairing fails, then the system shall grant nothing.
- FR-003: When the user selects a role or unit, the system shall list current allowed units and only currently authorised children for guardian mode, and scope every request to the selected unit and role. If authority expires or consent is withdrawn, then the system shall refuse the next online request for the child and the app shall remove the affected cache on revalidation.
- FR-004: When a user lists or revokes their device sessions, the system shall show only their sessions and invalidate a revoked session for subsequent requests, including notification delivery. When a school revokes a guardian account link, the system shall remove its unit access without affecting the account's independent links or staff roles.
- FR-005: When a guardian opens a child's savings or bills, the system shall show current committed finance values with their observation time and distinguish no savings account, zero balance, unavailable data and a bill's unpaid balance.
- FR-006: When a verified guardian decides a pending savings deduction online, the system shall use the owner workflow with the authenticated guardian and channel guardian_app, after rechecking child scope, consent, request version and current eligibility. If approval fails, then the system shall post nothing. The app shall show a withdrawal request as a desk workflow because 0013 posts custody on approval.
- FR-007: When an authorised homeroom teacher submits a collective deposit, the app shall use the existing class, deposit and receipt flows and keep the same submission key through a network retry. Only the owner's receipt confirms posting.
- FR-008: When a guardian reads attendance for the selected child and semester, the system shall show effective daily marks and distinguish missing or disputed data from absence. When an authorised staff member opens or submits a daily register, the app shall use the owner preview, register and correction rules, including its bounded offline draft.
- FR-009: When the user opens announcements, the system shall return only published items for the selected unit and current audience, in the 0023 list order. A withdrawn item or an item outside the caller's audience shall be unavailable.
- FR-010: When a bound user opts in to push in the app and permits OS notifications, the system shall register that installation for the current role and unit. When an eligible announcement or attendance notice is due, it shall send a generic prompt after rechecking the target, device and permissions. If delivery fails, then online reads shall remain available.
- FR-011: When the network drops, the app shall show only eligible snapshots under the cache lease, with their last update time. If the lease expires, context changes or revalidation denies access, then the app shall hide the affected data and require an online check before fetching it again.
- FR-012: If a module is off, then the system shall hide its entry points and refuse its operations. If a paid module has lapsed, then the system shall allow authorised reads and refuse domain writes. Device or consent revocation remains available.
- FR-013: When a user write or security state transition commits, or when sensitive data is returned, the system shall record the actor, scope, operation, target and permitted changes through the audit contract. If required audit persistence fails, then the system shall refuse the write or sensitive response.
- FR-014: When a create or money decision is retried, the system shall check current access before exact replay, return the original response for the same key and input, and refuse changed input under that key. Stale writes with a new key shall fail version checks where specified.

### User experience

- UX-001: When opening the app, the user shall see a role switcher only when both roles are available and a unit switcher when multiple units are available. The header shows the school or madrasah name, and guardian mode labels the selected child under “Anak saya”.
- UX-002: While offline, the app shall show “Tidak terhubung” and “Terakhir diperbarui {tanggal dan jam}”. With no eligible snapshot it shows “Sambungkan internet untuk melihat data.” A missing savings account shows “Tabungan belum tersedia”, a zero balance uses “Rp0”, and missing attendance shows “Belum tercatat”.
- UX-003: Before a debit decision, the app shall show the child, unit, purpose and amount in plain Indonesian and request confirmation. For a timeout it shows “Hasil belum diketahui. Periksa kembali.” It never displays a successful payment or approval until the server confirms. A blocked or stale decision requests refresh.
- UX-004: When a user opens a push prompt, the app shall unlock and refresh the home surface. It shall show “Ada pembaruan di Cendekia” on the lock screen and offer notification settings separately from sign-in.
- UX-005: While using the app at 360 × 640 dp with large text, the user shall be able to navigate by keyboard and TalkBack or VoiceOver, with labelled controls, visible focus, text as well as colour for status, and no horizontal scrolling. Apply WCAG 2.2 AA where relevant to native controls. [Ecosystem §5](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)

## Business Rules

- BR-001: While a guardian reads or acts for a child, the system shall require a current account link, verified authority for that child and unit, and the consent for the specific operation under UU 27/2022 art. 25. A contact match, registry identifier, shared surname or teller PIN grants no mobile access. The school retains evidence through people and privacy.
- BR-002: While the app displays finance data, it shall use integer rupiah and separate school savings, fee obligations, relief and payments. A voluntary committee donation creates no required balance. A gateway notification and merchant MDR do not change the amount due. The ledger and the finance owner's confirmed postings determine the balance. [Ecosystem §§3, 5, 6](../architecture/external-systems.md)
- BR-003: While a request is scoped, the system shall use one role and one tenant. School days use Asia/Jakarta. The unit's dated roster and semester determine the attendance window, and the app shall display UTC instants in the unit's time zone when a unit is selected. Shared yayasan membership grants no access to an unrelated child or class.
- BR-004: While cached data or push is enabled, the system shall minimise the disclosed payload. Provider payloads, telemetry, logs, and errors shall omit child identifiers, names, marks, amounts, titles and secrets. Local snapshots shall omit national IDs, contact information, full announcement content, receipt and payment credentials, and decision details.

## Quality Requirements

- NFR-001: Under 512 kbit/s down, 128 kbit/s up, 400 ms RTT and 2% loss, with an authenticated session and synthetic fixtures (two units, three children), the first useful screen shall render within 5 seconds at p95 over 30 cold app launches on a 2 GB Android 10 reference phone. Initial compressed domain response bodies total at most 80 KiB. An offline cached first screen renders within 2 seconds at p95. Proposed by this spec for EP-31.
- NFR-002: While a snapshot is available offline, it shall expire at the earliest of 4 hours after that resource's authorised fetch, device session expiry and known guardian authority expiry. After a clock rollback, process restart with uncertain elapsed time, device reboot or loss of the device lock, the app shall require online validation before unsealing snapshots. Snapshot storage is capped at 5 MiB per installation. Proposed by this spec.
- NFR-003: When binding or pairing, the system shall use a 256-bit pairing code valid 10 minutes, allow at most 5 confirmation attempts per operator and unit per 10 minutes and at most 5 pairing or binding starts per verified identity per 10 minutes. Device sessions shall expire after 30 days absolute or 7 days idle, whichever comes first, with at most 5 active bindings per account. Proposed by this spec.
- NFR-004: When a push provider is healthy, 95% of eligible queued prompts shall reach provider acceptance within 2 minutes over a staging run of 100 notices. When the provider is unavailable, retries shall end at the 24-hour intent deadline or source expiry, whichever is earlier. Proposed by this spec.

## Contract

Each table's paths are relative to its module in /api/v1. All new operations use that module as their tag.
The summaries and descriptions below follow table order. The reused operations retain their owner metadata.

### Operations (`auth`)

| Operation                  | Method and path                                             | Permission                                                                         | Idempotency | Success                    | Errors (codes)                                                                                                                                | Covers                 |
| -------------------------- | ----------------------------------------------------------- | ---------------------------------------------------------------------------------- | ----------- | -------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------- |
| `createGuardianPairing`    | `POST /guardian-pairings`                                   | `auth.guardian_pairing.create` (verified Clerk identity)                           | key         | 201 MobilePairing          | `mobile-proof-invalid`, `mobile-reauth-required`, `identity-provider-unavailable`                                                             | FR-001, FR-002, FR-014 |
| `confirmGuardianPairing`   | `POST /guardian-pairings/confirm`                           | `auth.guardian_pairing.confirm` (operator, no support grant)                       | key         | 200 MobileGuardianLink     | `pairing-invalid`, `guardian-already-bound`, `account-in-other-foundation`, `audit-unavailable`                                               | FR-002, FR-013, FR-014 |
| `listMobileGuardianLinks`  | `GET /mobile-guardian-links`                                | `auth.guardian_account_link.read` (operator, own unit)                             | —           | 200 MobileGuardianLinkPage | `audit-unavailable`                                                                                                                           | FR-002–FR-004, FR-013  |
| `revokeMobileGuardianLink` | `POST /mobile-guardian-links/{mobileGuardianLinkId}/revoke` | `auth.guardian_account_link.revoke` (operator, own unit)                           | If-Match    | 200 MobileGuardianLink     | `audit-unavailable`                                                                                                                           | FR-003, FR-004, FR-013 |
| `createMobileSession`      | `POST /mobile-sessions`                                     | `auth.mobile_session.create` (linked account, self)                                | key         | 201 MobileSession          | `mobile-proof-invalid`, `mobile-reauth-required`, `mobile-device-limit`, `identity-provider-unavailable`, `mfa-required`, `audit-unavailable` | FR-001, FR-013, FR-014 |
| `listMobileSessions`       | `GET /mobile-sessions`                                      | `auth.mobile_session.read` (own account)                                           | —           | 200 MobileSessionPage      | `mobile-proof-invalid`, `mobile-session-inactive`                                                                                             | FR-004                 |
| `revokeMobileSession`      | `POST /mobile-sessions/{mobileSessionId}/revoke`            | `auth.mobile_session.revoke` (own account, fresh verification for another session) | If-Match    | 200 MobileSession          | `mobile-proof-invalid`, `mobile-session-inactive`, `mobile-reauth-required`, `audit-unavailable`                                              | FR-004, FR-013         |

Summaries: “Buat kode penautan wali”, “Tautkan akun wali”, “Lihat akun wali yang tertaut”, “Cabut akses akun wali”, “Daftarkan perangkat ini”,
“Lihat perangkat yang terdaftar”, “Cabut akses perangkat”.

Descriptions:

1. Create an expiring pairing code linked to the recently verified identity and installation key.
2. Confirm one guardian account link in the operator’s unit after checking authority and consent.
3. List guardian links the unit operator can review or revoke.
4. Revoke one unit’s guardian account link.
5. Bind the linked account and provider session to the installation key.
6. List the account’s device sessions and their current state.
7. Revoke one of the account’s device sessions.

### Operations (`access`)

| Operation            | Method and path        | Permission                                       | Idempotency | Success             | Errors (codes)                                    | Covers                         |
| -------------------- | ---------------------- | ------------------------------------------------ | ----------- | ------------------- | ------------------------------------------------- | ------------------------------ |
| `listMobileUnits`    | `GET /mobile-units`    | `access.mobile_unit.read` (own memberships)      | —           | 200 MobileUnitPage  | `mobile-proof-invalid`, `mobile-session-inactive` | FR-003, FR-011, FR-012, BR-003 |
| `listMobileChildren` | `GET /mobile-children` | `access.mobile_child.read` (guardian, own child) | —           | 200 MobileChildPage | `audit-unavailable`                               | FR-003, FR-011, FR-013, BR-001 |

Summaries: “Lihat sekolah dan peran”, “Lihat anak yang terhubung”. Descriptions: List the caller’s current unit roles
and flow states. List the verified guardian’s currently authorised children in the selected unit.

### Operations (`finance`)

| Operation                   | Method and path                                            | Permission                                                         | Idempotency    | Success                  | Errors (codes)                                                                                                                                                        | Covers                        |
| --------------------------- | ---------------------------------------------------------- | ------------------------------------------------------------------ | -------------- | ------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------- |
| `getGuardianSavingsBalance` | `GET /savings/guardian-balances/{studentId}`               | `finance.account.read` (guardian, own child)                       | —              | 200 MobileSavingsBalance | `audit-unavailable`                                                                                                                                                   | FR-005, FR-011–FR-013, BR-002 |
| `listGuardianDebitRequests` | `GET /savings/guardian-debit-requests`                     | `finance.guardian_debit_request.read` (guardian, own child)        | —              | 200 MobileDebitPage      | `audit-unavailable`                                                                                                                                                   | FR-006, FR-012, FR-013        |
| `decideGuardianDeduction`   | `POST /savings/deductions/{deductionId}/guardian-decision` | `finance.deduction.approve` (guardian, own child, distinct person) | key + If-Match | 200 MobileDebit          | `request-expired`, `request-not-pending`, `same-person-refused`, `insufficient-balance`, `account-not-active`, `purpose-inactive`, `ledger-busy`, `audit-unavailable` | FR-006, FR-012–FR-014         |

Summaries: “Lihat saldo tabungan anak”, “Lihat permintaan tabungan”, “Putuskan permintaan potongan”.
Descriptions: Read the latest committed school-held savings balance for one authorised child. List the selected child’s
debit requests and current statuses. Apply the guardian’s decision through the savings workflow.

### Operations (`attendance`)

| Operation                    | Method and path                 | Permission                                           | Idempotency | Success                  | Errors (codes)                                                                      | Covers                        |
| ---------------------------- | ------------------------------- | ---------------------------------------------------- | ----------- | ------------------------ | ----------------------------------------------------------------------------------- | ----------------------------- |
| `listGuardianAttendanceDays` | `GET /guardian-attendance-days` | `attendance.guardian_day.read` (guardian, own child) | —           | 200 MobileAttendancePage | `attendance-semester-missing`, `attendance-source-unavailable`, `audit-unavailable` | FR-008, FR-011–FR-013, BR-003 |

Summary: “Lihat kehadiran anak”. Description: List the effective daily attendance for the selected child and semester.

### Operations (`notify`)

| Operation                      | Method and path                                                     | Permission                                                         | Idempotency | Success                        | Errors (codes)                                    | Covers                 |
| ------------------------------ | ------------------------------------------------------------------- | ------------------------------------------------------------------ | ----------- | ------------------------------ | ------------------------------------------------- | ---------------------- |
| `listMobilePushSubscriptions`  | `GET /mobile-push-subscriptions`                                    | `notify.mobile_push_subscription.read` (current device and role)   | —           | 200 MobilePushSubscriptionPage | `audit-unavailable`                               | FR-010, FR-013         |
| `createMobilePushSubscription` | `POST /mobile-push-subscriptions`                                   | `notify.mobile_push_subscription.create` (current device and role) | key         | 201 MobilePushSubscription     | `push-registration-conflict`, `audit-unavailable` | FR-010, FR-013, FR-014 |
| `updateMobilePushSubscription` | `PATCH /mobile-push-subscriptions/{mobilePushSubscriptionId}`       | `notify.mobile_push_subscription.update` (current device and role) | If-Match    | 200 MobilePushSubscription     | `push-registration-conflict`, `audit-unavailable` | FR-010, FR-013         |
| `revokeMobilePushSubscription` | `POST /mobile-push-subscriptions/{mobilePushSubscriptionId}/revoke` | `notify.mobile_push_subscription.revoke` (current device and role) | If-Match    | 200 MobilePushSubscription     | `audit-unavailable`                               | FR-010, FR-013         |

Summaries: “Lihat pemberitahuan perangkat”, “Aktifkan pemberitahuan perangkat”, “Perbarui pemberitahuan perangkat”, “Matikan pemberitahuan perangkat”. Descriptions: List this device’s push registrations for the current unit and role.
Register the device for optional push. Rotate its token using its version. Revoke a registration for that device.

### Reused operations

Keep owner paths, permissions, input and output components, pagination, audit, entitlement and errors. Do not register
aliases or duplicate their schemas. Apply the mobile session checks to calls from a mobile identity.

| Owner              | Operations                                                                                                                                             | Mobile use                                                                                                                                                                                |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 0003 auth          | `getMyAccount`                                                                                                                                         | Auth bootstrap and staff MFA state.                                                                                                                                                       |
| 0007 roster        | `listClassGroups`                                                                                                                                      | Staff class picker within the existing relation.                                                                                                                                          |
| 0009 privacy       | `getCurrentPrivacyNotice`, `createConsentDecision`                                                                                                     | Staff pairing and revocation of consent through the existing web flow.                                                                                                                    |
| 0001 finance       | `listDepositSuggestions`, `createCollectiveDeposit`, `getDepositReceipts`                                                                              | Collective deposit review, posting and proof in staff mode.                                                                                                                               |
| 0019 finance       | `listGuardianFeeInvoices`                                                                                                                              | Current per-child invoice balances; require studentId in the mobile UI and preserve the owner's amount and status fields.                                                                 |
| 0023 communication | `listSchoolAnnouncements`, `getSchoolAnnouncement`                                                                                                     | Published audience reads with the owner schema, filters and ordering. The mobile consumer sends status=published on the list. Guard detail and list to published audience in mobile mode. |
| 0022 attendance    | `getAttendanceRegisterPreview`, `getAttendanceRegister`, `createAttendanceRegister`, `createAttendanceCorrection`, `createAttendanceCorrectionRequest` | Staff daily capture and corrections. Reuse the owner's dated snapshot, offline draft and review rules.                                                                                    |

Mobile transport:

- Clerk mobile-origin sessions are distinguished by trusted provider configuration or claims. For ordinary mobile resource calls send the verified Clerk session credential, RFC 9449 proof using its hash as ath, and the returned X-Mobile-Session-ID. Bind the proof key thumbprint to the account and verified provider session ID. The provider's raw mobile bearer alone fails on both existing and new API routes. Web-origin staff sessions keep existing behaviour. For pairing creation and initial binding, accept only a fresh interactive mobile provider session (at most five minutes since verification) with a proof from the same key attested by the sign-in exchange. Bootstrapping and getMyAccount are pre-binding exceptions, and getMyAccount requires that same fresh key proof. After fresh key-bound sign-in, a linked user without a current binding may also list and revoke their own devices for recovery. The current field is false in that recovery list. An unlinked identity may create pairing codes but has no tenant access. [RFC 9449](https://www.rfc-editor.org/rfc/rfc9449.html)
- Use ES256, an installation key generated in the platform keystore, and signed htm, htu, iat, jti and ath claims. Check URL and method, token hash, allowed key type and thumbprint, and a maximum 60-second proof age or 10 seconds in the future. Claim each thumbprint + jti atomically in shared storage for 120 seconds. Require a new proof per retry, including an idempotent retry. Deny on replay-store outage. Verify provider subject, session and existing MFA independently of claims supplied by the app. Device keys are non-exportable through app APIs. No hardware serial, IMEI or advertising ID.
- A bound session may request staff or guardian mode. Tenant mobile requests carry X-Mobile-Role and X-Unit-ID, both validated server-side. Confirmation and school link revocation are staff tenant settings and work via the existing web authentication path as well. Pair creation, session management and unit discovery are pre-unit operations. Fix the role before any handler runs and never union both permission sets. Guardian links remain in one foundation per auth account. On mobile, only the explicit guardian operations, guardian fee read and published announcement reads are enabled for guardian mode in v0.4.0.
- Use convention pagination and scope-bound opaque cursors. Sessions sort by createdAt desc, then id desc; units by id; children by student id; debit requests by requestedAt desc, then id desc; days by day desc, then id desc; links and subscriptions by createdAt desc, then id desc. Preserve 0023 announcement ordering. Unit discovery returns flags and paid flow state for the current unit roles. These are menu hints, and resource handlers enforce current permissions independently. A unit may return one item with both available roles. Lists recheck current access per page. Expired or mismatched cursors return the convention's `400 invalid-cursor` and restart at the first page. Attendance defaults to the current semester and at most 30 calendar days ending today or its last day, whichever is earlier. Supplying from and to requires both, within the same selected semester, at most 31 inclusive days. Return only scheduled daily rows for that child's period of enrolment. A missing calendar or roster produces the owner's source error.
- Every scoped result is HTTP Cache-Control: private, no-store. For successful mobile cache-eligible reads return X-Mobile-Read-At and X-Mobile-Cache-Until. Use the resource authorization boundary and its earliest known expiry, including any earlier expiry known to that owner. Local cache projections may use those headers only on the endpoints and fields allowed in Behaviour. Retry-After applies to rate limits and to temporary service outages when the server has an estimate.
- Exact replays recheck live device, role, scope, consent and entitlement, then compare the canonical path, body, If-Match if present and scoped key. Keep non-money keys for seven days and debit decision keys permanently in finance. A committed decision hit returns the original allowlisted response before version checking. A rejected guard does not reserve the key. Keep replay responses containing pairing codes only for that code's valid, unconsumed lifetime. Afterwards a pairing-create replay returns pairing-invalid. Key scope includes the actor, operation and unit where applicable; pairing creation and binding also include the verified Clerk session and installation key. Auth never reissues a revoked session through a replay.

Permission seeds: auth implicitly grants pairing creation to verified mobile identities and session management to linked accounts,
with the checks above. Only the unit operator may list, confirm or revoke guardian links. Confirmation and revocation disallow support grants. Access grants mobile unit discovery to
active staff and guardians and the child list to verified guardians. Finance adds the own-child debit list and guardian
decision grants. Reuse 0005's guardian account read and deduction approval identifiers, 0019's invoice grant and 0022's staff
register grants. Use the 0023 announcement grant and audience rules. Guardian mobile reads also require mobile_view for at least one matching authorised child, including unit-wide items. Push subscription permissions are self-only for either active role. A scoped owner who opts out can still revoke while the push flag or entitlement is off.
None of these role grants are editable or grantable via the generic membership form.

### Schemas

All new JSON bodies and success payloads are below. GET, session bind and revoke operations have no request body.
The DPoP JOSE header supplies the public key for binding. Reused bodies and outputs are the owner references in
Reused operations. Path IDs use MobileID. The named query objects define individual OpenAPI query parameters.
Header components specify required headers where stated above and optional response headers elsewhere.

```yaml
openapi: 3.1.0
components:
  schemas:
    MobileID: { type: string, format: uuid, maxLength: 36, description: Server-issued UUIDv7. }
    MobileInstant: { type: string, format: date-time, maxLength: 35, pattern: "Z$" }
    MobileDay: { type: string, format: date, maxLength: 10 }
    MobileVersion: { type: integer, format: int32, minimum: 1 }
    MobileRole: { type: string, enum: [staff, guardian], maxLength: 8 }
    MobilePlatform: { type: string, enum: [android, ios], maxLength: 7 }
    MobileLabel: { type: string, minLength: 1, maxLength: 200, pattern: '^[^\x00-\x1f\x7f]*$' }
    MobileRupiah: { type: integer, format: int64, minimum: 0 }
    MobileCursor: { type: string, minLength: 1, maxLength: 512, pattern: "^[A-Za-z0-9_-]+$" }
    MobilePageQuery:
      type: object
      properties:
        limit: { type: integer, format: int32, minimum: 1, maximum: 200, default: 50 }
        cursor: { $ref: "#/components/schemas/MobileCursor" }
    MobileChildQuery:
      allOf:
        - { $ref: "#/components/schemas/MobilePageQuery" }
        - type: object
          required: [studentId]
          properties:
            studentId: { $ref: "#/components/schemas/MobileID" }
    MobileAttendanceQuery:
      allOf:
        - { $ref: "#/components/schemas/MobileChildQuery" }
        - type: object
          dependentRequired: { from: [to], to: [from] }
          properties:
            semesterId: { $ref: "#/components/schemas/MobileID" }
            from: { $ref: "#/components/schemas/MobileDay" }
            to: { $ref: "#/components/schemas/MobileDay" }
    MobilePairingCode:
      { type: string, minLength: 43, maxLength: 43, pattern: "^[A-Za-z0-9_-]{43}$" }
    MobilePairing:
      type: object
      additionalProperties: false
      required: [code, expiresAt]
      properties:
        code: { $ref: "#/components/schemas/MobilePairingCode" }
        expiresAt: { $ref: "#/components/schemas/MobileInstant" }
    MobilePairingConfirmation:
      type: object
      additionalProperties: false
      required: [code, guardianId, studentId]
      properties:
        code: { $ref: "#/components/schemas/MobilePairingCode", writeOnly: true }
        guardianId: { $ref: "#/components/schemas/MobileID" }
        studentId: { $ref: "#/components/schemas/MobileID" }
    MobileGuardianLink:
      type: object
      additionalProperties: false
      required: [id, guardianId, state, version]
      properties:
        id: { $ref: "#/components/schemas/MobileID" }
        guardianId: { $ref: "#/components/schemas/MobileID" }
        state: { type: string, enum: [active, revoked], maxLength: 7 }
        version: { $ref: "#/components/schemas/MobileVersion" }
    MobileGuardianLinkQuery:
      allOf:
        - { $ref: "#/components/schemas/MobilePageQuery" }
        - type: object
          properties:
            guardianId: { $ref: "#/components/schemas/MobileID" }
    MobileGuardianLinkPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          { type: array, maxItems: 200, items: { $ref: "#/components/schemas/MobileGuardianLink" } }
        nextCursor: { $ref: "#/components/schemas/MobileCursor" }
    MobileSession:
      type: object
      additionalProperties: false
      required: [id, createdAt, lastSeenAt, expiresAt, state, current, version]
      properties:
        id: { $ref: "#/components/schemas/MobileID" }
        createdAt: { $ref: "#/components/schemas/MobileInstant" }
        lastSeenAt: { $ref: "#/components/schemas/MobileInstant" }
        expiresAt: { $ref: "#/components/schemas/MobileInstant" }
        state: { type: string, enum: [active, revoked, expired], maxLength: 7 }
        current: { type: boolean }
        version: { $ref: "#/components/schemas/MobileVersion" }
    MobileSessionPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/MobileSession" } }
        nextCursor: { $ref: "#/components/schemas/MobileCursor" }
    MobileUnit:
      type: object
      additionalProperties: false
      required: [id, displayName, timeZone, roles, flows]
      properties:
        id: { $ref: "#/components/schemas/MobileID" }
        displayName: { $ref: "#/components/schemas/MobileLabel" }
        timeZone:
          { type: string, enum: [Asia/Jakarta, Asia/Makassar, Asia/Jayapura], maxLength: 14 }
        roles:
          {
            type: array,
            minItems: 1,
            maxItems: 2,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/MobileRole" },
          }
        flows:
          type: object
          additionalProperties: false
          required: [savings, fees, attendance, announcements, push]
          properties:
            savings: { $ref: "#/components/schemas/MobileFlowState" }
            fees: { $ref: "#/components/schemas/MobileFlowState" }
            attendance: { $ref: "#/components/schemas/MobileFlowState" }
            announcements: { $ref: "#/components/schemas/MobileFlowState" }
            push: { $ref: "#/components/schemas/MobileFlowState" }
    MobileFlowState: { type: string, enum: [active, read_only, not_active], maxLength: 10 }
    MobileUnitPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/MobileUnit" } }
        nextCursor: { $ref: "#/components/schemas/MobileCursor" }
    MobileChild:
      type: object
      additionalProperties: false
      required: [id, displayName]
      properties:
        id: { $ref: "#/components/schemas/MobileID" }
        displayName: { $ref: "#/components/schemas/MobileLabel" }
    MobileChildPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/MobileChild" } }
        nextCursor: { $ref: "#/components/schemas/MobileCursor" }
    MobileSavingsBalance:
      type: object
      additionalProperties: false
      required: [studentId, state, asOf]
      properties:
        studentId: { $ref: "#/components/schemas/MobileID" }
        state: { type: string, enum: [no_account, active, frozen, closed], maxLength: 10 }
        balance: { $ref: "#/components/schemas/MobileRupiah" }
        asOf: { $ref: "#/components/schemas/MobileInstant" }
      if: { properties: { state: { const: no_account } } }
      then: { not: { required: [balance] } }
      else: { required: [balance] }
    MobileDebitDecision:
      type: object
      additionalProperties: false
      required: [decision]
      properties:
        decision: { type: string, enum: [approved, declined], maxLength: 8 }
    MobileDebit:
      type: object
      additionalProperties: false
      required: [id, studentId, kind, purposeLabel, amount, status, requestedAt, expiresAt, version]
      properties:
        id: { $ref: "#/components/schemas/MobileID" }
        studentId: { $ref: "#/components/schemas/MobileID" }
        kind: { type: string, enum: [deduction, withdrawal], maxLength: 10 }
        purposeLabel: { $ref: "#/components/schemas/MobileLabel" }
        amount: { $ref: "#/components/schemas/MobileRupiah", minimum: 1 }
        status:
          {
            type: string,
            enum: [pending_approval, approved, declined, expired, cancelled],
            maxLength: 16,
          }
        requestedAt: { $ref: "#/components/schemas/MobileInstant" }
        expiresAt: { $ref: "#/components/schemas/MobileInstant" }
        decidedAt: { $ref: "#/components/schemas/MobileInstant" }
        version: { $ref: "#/components/schemas/MobileVersion" }
    MobileDebitPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/MobileDebit" } }
        nextCursor: { $ref: "#/components/schemas/MobileCursor" }
    MobileAttendanceDay:
      type: object
      additionalProperties: false
      required: [id, day, state]
      properties:
        id:
          {
            $ref: "#/components/schemas/MobileID",
            description: Stable server ID for an eligible child and day,
            including missing marks.,
          }
        day: { $ref: "#/components/schemas/MobileDay" }
        state:
          {
            type: string,
            enum: [present, sick, excused, unexcused, unrecorded, under_review],
            maxLength: 12,
          }
        late: { type: boolean, description: Present only for a recorded present mark. }
      if: { properties: { state: { const: present } } }
      then: { required: [late] }
      else: { not: { required: [late] } }
    MobileAttendancePage:
      type: object
      additionalProperties: false
      required: [studentId, semesterId, from, to, items]
      properties:
        studentId: { $ref: "#/components/schemas/MobileID" }
        semesterId: { $ref: "#/components/schemas/MobileID" }
        from: { $ref: "#/components/schemas/MobileDay" }
        to: { $ref: "#/components/schemas/MobileDay" }
        items:
          { type: array, maxItems: 31, items: { $ref: "#/components/schemas/MobileAttendanceDay" } }
        nextCursor: { $ref: "#/components/schemas/MobileCursor" }
    MobilePushToken:
      { type: string, minLength: 16, maxLength: 512, pattern: "^[!-~]+$", writeOnly: true }
    MobilePushRegistration:
      type: object
      additionalProperties: false
      required: [platform, token]
      properties:
        platform: { $ref: "#/components/schemas/MobilePlatform" }
        token: { $ref: "#/components/schemas/MobilePushToken" }
    MobilePushTokenUpdate:
      type: object
      additionalProperties: false
      required: [token]
      properties:
        token: { $ref: "#/components/schemas/MobilePushToken" }
    MobilePushSubscription:
      type: object
      additionalProperties: false
      required: [id, state, version, deliveryTag]
      properties:
        id: { $ref: "#/components/schemas/MobileID" }
        state: { type: string, enum: [active, revoked, invalid], maxLength: 7 }
        deliveryTag: { $ref: "#/components/schemas/MobileID" }
        version: { $ref: "#/components/schemas/MobileVersion" }
    MobilePushSubscriptionPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            maxItems: 200,
            items: { $ref: "#/components/schemas/MobilePushSubscription" },
          }
        nextCursor: { $ref: "#/components/schemas/MobileCursor" }
    MobileProblem:
      type: object
      required: [type, title, status]
      properties:
        type:
          {
            type: string,
            format: uri,
            maxLength: 200,
            pattern: '^https://cendekia\.app/problems/[a-z0-9-]+$',
          }
        title: { $ref: "#/components/schemas/MobileLabel" }
        status: { type: integer, format: int32, minimum: 400, maximum: 599 }
        detail: { type: string, maxLength: 500, pattern: '^[^\x00-\x1f\x7f]*$' }
        currentVersion: { $ref: "#/components/schemas/MobileVersion" }
        errors:
          type: array
          maxItems: 200
          items:
            type: object
            required: [location, message]
            properties:
              location: { $ref: "#/components/schemas/MobileLabel" }
              message: { $ref: "#/components/schemas/MobileLabel" }
  parameters:
    MobileScope:
      {
        name: X-Unit-ID,
        in: header,
        required: true,
        schema: { $ref: "#/components/schemas/MobileID" },
      }
    MobileRoleHeader:
      {
        name: X-Mobile-Role,
        in: header,
        required: true,
        schema: { $ref: "#/components/schemas/MobileRole" },
      }
    MobileSessionHeader:
      {
        name: X-Mobile-Session-ID,
        in: header,
        required: true,
        schema: { $ref: "#/components/schemas/MobileID" },
      }
    MobileProof:
      { name: DPoP, in: header, required: true, schema: { type: string, maxLength: 4096 } }
    MobileIdempotencyKey:
      {
        name: Idempotency-Key,
        in: header,
        required: true,
        schema: { type: string, minLength: 1, maxLength: 64, pattern: "^[A-Za-z0-9_-]+$" },
      }
    MobileIfMatch:
      {
        name: If-Match,
        in: header,
        required: true,
        schema: { type: string, maxLength: 12, pattern: '^"[1-9][0-9]{0,9}"$' },
      }
  headers:
    MobileReadAt: { schema: { $ref: "#/components/schemas/MobileInstant" } }
    MobileCacheUntil: { schema: { $ref: "#/components/schemas/MobileInstant" } }
    MobileReplayed: { schema: { type: boolean, const: true } }
  responses:
    MobileError:
      description: Shared or operation-specific RFC 9457 problem.
      content:
        application/problem+json:
          schema: { $ref: "#/components/schemas/MobileProblem" }
```

Pair confirmation uses MobilePairingConfirmation; debit decisions use MobileDebitDecision; push creation and token
rotation use MobilePushRegistration and MobilePushTokenUpdate respectively. Session and unit lists, children and
subscription listing use MobilePageQuery. The school link list uses MobileGuardianLinkQuery. Debit queries
require MobileChildQuery, and daily attendance uses MobileAttendanceQuery. Pairing creation takes headers only.
Pairing codes are base64url without padding and canonical decoding is required. Sending an undeclared role, unit,
guardian, amount, channel or evidence field in a write body returns validation-failed. Decline does not post and the
list includes both pending and decided requests. Show “Penarikan tabungan” for a withdrawal purpose.

### Errors

Use shared errors from the conventions and the owner errors of the reused operations. Additional or explicitly reused
codes below follow application/problem+json. Protected mobile calls also return the proof or inactive-session errors
below. A role without a permission gets forbidden. A record outside the caller's current relation or unit gets
not-found. A requested unit outside the live membership gets no-membership.

| Code                              | Status | Title (shown to users)                            | When                                                                                                          |
| --------------------------------- | ------ | ------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| `mobile-proof-invalid`            | 401    | Perangkat ini belum terverifikasi                 | Missing binding proof, wrong key, invalid claims or replayed proof.                                           |
| `mobile-session-inactive`         | 401    | Sesi perangkat sudah berakhir                     | Binding revoked, expired, provider session ended or bound to another provider session.                        |
| `mobile-reauth-required`          | 401    | Masuk kembali untuk melanjutkan                   | Binding, pairing, recovery or remote revocation requires fresh interactive verification.                      |
| `identity-provider-unavailable`   | 503    | Layanan masuk sedang terganggu                    | 0003 provider cannot prove a required identity, freshness or session state. Retry with a fresh proof.         |
| `mobile-device-limit`             | 409    | Batas perangkat aktif tercapai                    | Five active bindings. Revoke an old one after fresh verification.                                             |
| `pairing-invalid`                 | 422    | Kode penautan tidak berlaku                       | Unknown, expired, consumed, replaced or no verified authority and consent for the selected child.             |
| `guardian-already-bound`          | 409    | Akun wali sudah tertaut di unit ini               | Conflicting guardian or account association in the same unit. Resolve the school record before pairing again. |
| `account-in-other-foundation`     | 409    | Akun ini terdaftar di yayasan lain                | Existing account belongs to a different foundation (0003).                                                    |
| `push-registration-conflict`      | 409    | Pemberitahuan sudah terdaftar untuk perangkat ini | An active registration already exists in this device, role and unit. Update the existing subscription.        |
| `audit-unavailable`               | 503    | Riwayat akses belum dapat dicatat                 | 0009 required record could not be committed.                                                                  |
| `mobile-verification-unavailable` | 503    | Verifikasi akses sedang terganggu                 | An authoritative access, proof replay or consent check cannot complete. Do not return protected data.         |

### Events

| Event                       | Published when                                                                                              | Payload            | Consumers     |
| --------------------------- | ----------------------------------------------------------------------------------------------------------- | ------------------ | ------------- |
| `notify.mobile_push_queued` | Once a valid revision creates a delivery row for an eligible subscription, including an eligible correction | MobilePushQueuedV1 | notify worker |

```yaml
components:
  schemas:
    MobilePushQueuedV1:
      type: object
      additionalProperties: false
      required: [schema_version, unit_id, delivery_id]
      properties:
        schema_version: { type: integer, const: 1 }
        unit_id: { type: string, format: uuid, maxLength: 36 }
        delivery_id: { type: string, format: uuid, maxLength: 36 }
```

| Consumed event              | Owner and existing V1 payload                                     | Handling                                                                                                                                                                                                                     |
| --------------------------- | ----------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `auth.account_deactivated`  | [0003](0003-identity-and-sign-in.md#events), AccountDeactivatedV1 | Mark existing device sessions revoked for that account and suppress its queued pushes, scoped one unit at a time for delivery records. A late event may retire an old binding only if the binding predates its deactivation. |
| `access.membership_changed` | [0005](0005-roles-and-permissions.md#events), MembershipChangedV1 | Recheck current unit grants, then suppress any queued staff pushes that lost scope.                                                                                                                                          |

Consume each event with event.Once. On delivery redrive, use the persisted delivery row and its deadline, never
the event alone. Attendance's 0022 consumer already translates effective daily register changes into notice intents.
EP-31 consumes the intent interface. 0023 itself consumes its published announcement event and passes a SchoolAlert into notify. This spec adds no direct attendance or announcement event subscription, and never waits for an event to enforce a permission or revocation.

### Module contracts

#### Module contracts exposed

```go
// auth/contract.go. Scope is taken from ctx. Only the current subject
// may enumerate their links. Lookup in a worker requires an authorised
// system actor, the current unit and an existing notification intent.
type MobileGuardianBinding struct {
    AccountID auth.AccountID
    GuardianID people.GuardianID
}
type MobileSessionInfo struct {
    AccountID auth.AccountID
    ExpiresAt time.Time
}
GuardianBinding(ctx context.Context, account auth.AccountID) (MobileGuardianBinding, error)
GuardianAccountInUnit(ctx context.Context, guardian people.GuardianID) (auth.AccountID, error)
MobileSessionForDelivery(ctx context.Context, sessionID value.ID, account auth.AccountID) (MobileSessionInfo, error)

// access/contract.go. All methods are scoped. A worker may check a
// recipient only for a persisted intent, with the scoped system actor.
type MobileChildAuthorisation struct {
    GuardianID people.GuardianID
    AuthorityID value.ID
    ValidUntil *time.Time
}
AuthoriseMobileChild(ctx context.Context, child people.StudentID, purpose string) (MobileChildAuthorisation, error)
LockMobileChild(ctx context.Context, tx pgx.Tx, child people.StudentID, purpose string) (MobileChildAuthorisation, error)
CanReceiveMobileHint(ctx context.Context, account auth.AccountID, role MobileRole, target MobileHintTarget) error

type MobileRole string // staff or guardian
type MobileHintTarget struct {
    Kind string // announcement or attendance
    Permission string
    StudentID *people.StudentID
}

// notify/internal/application adapter boundary. Only one generic data
// prompt, an opaque device registration tag and the transport deadline
// cross this boundary.
SendMobilePrompt(ctx context.Context, target MobilePushTarget, deadline time.Time) (MobilePushResult, error)
```

Use the 0023 `communication.AlertGuard`, which implements 0015’s `notify.SchoolAlertGuard`, in addition to CanReceiveMobileHint for school announcements. MobilePushTarget contains Platform, Token and DeliveryTag strings. Token is
decrypted only at handoff. MobilePushResult distinguishes accepted, invalid_token, retryable and uncertain. Neither
token nor tag becomes part of a log or diagnostic. Account aliases in the signatures denote the owning package's type.

#### Module contracts consumed

As declared:

```go
// 0003 auth
Account(ctx context.Context, id auth.AccountID) (auth.AccountInfo, error)
Subject(ctx context.Context) (auth.AccountID, bool)

// 0004 org
Unit(ctx context.Context, id org.UnitID) (org.UnitInfo, error)

// 0005 access
Can(ctx context.Context, permission string, target access.Target) error
CurrentStaff(ctx context.Context) (value.ID, error)
MembershipsOf(ctx context.Context, account value.ID) ([]access.Membership, error)
RequiresMFA(ctx context.Context, account value.ID) (bool, error)

// 0006 entitlement
Check(ctx context.Context, module string, write bool) error
State(ctx context.Context, unit org.UnitID, module string, on value.Date) (entitlement.State, error)

// 0007 people and roster
Student(ctx context.Context, id people.StudentID) (people.StudentInfo, error)
Guardian(ctx context.Context, id people.GuardianID) (people.GuardianInfo, error)
GuardianAuthority(ctx context.Context, student people.StudentID, guardian people.GuardianID, on value.Date) (authorityID value.ID, validFrom value.Date, validUntil *value.Date, err error)
CurrentSemester(ctx context.Context, on value.Date) (roster.SemesterInfo, error)

// 0009 audit and privacy
Record(ctx context.Context, tx pgx.Tx, e audit.Entry) error
RecordRead(ctx context.Context, r audit.Read) error
HasConsent(ctx context.Context, student people.StudentID, guardian people.GuardianID, purpose string) (bool, error)

// 0001 finance. Inside finance, call the existing savings use case.
// Its balance already comes from the ledger. No app-side ledger query.
SavingsAccountOf(ctx context.Context, student value.ID) (finance.SavingsAccountInfo, error)

// 0013 finance, same-module use case (not a public module service).
DecideDebit(ctx context.Context, requestID value.ID, version int32, dec GuardianDecision) (domain.DebitRequest, error)
```

The 0019, 0022 and 0001 reused HTTP operations consume owner contracts as listed above. Keep ledger reads, posting,
audit and correction logic inside those owners. For fee reads, apply the 0019 scope plus the current mobile-view authority to every returned child, even if
a client omits the studentId filter. For guardian decisions, set Channel to guardian_app, GuardianID from the authorised child, DeskStaffID
absent, and Approve from the body. For money writes resolve the current device, grant and child authority in the
same transaction boundary as the owner decision. Preserve 0013's same-person comparison using stable PersonID.

Owner additions for the mobile flows follow.

- **Identity (declared in spec 0003).** Add guardian account kind to AccountInfo and the Account schema, with
  foundation fixed. A staff subject may also hold a guardian link in that foundation. Add the trusted mobile session
  provenance and recent key-bound interactive sign-in result to the provider boundary. Extend the existing
  reset-sign-in or deactivation hook to retire mobile bindings in the same auth lifecycle. A reset never restores
  an old binding.
- **Access (declared in spec 0005).** Seed the grants described here. Extend the existing resolver and authorizer
  with a server-selected active role. Guardian scope comes from an account link and at least one currently authorised
  child. Adding/removing the link changes only guardian mode. Use the same 0005 Can plus scope for existing routes.
  For worker delivery use CanReceiveMobileHint against the recipient's live role and target.
- **Entitlement (declared in spec 0006).** Reuse the fee feature guard consumed by 0019
  `CheckFeature(ctx context.Context, module, feature string, write bool) error` for the mobile unit's fee flow hint.
  Savings use 0001's activation and clearance rules. Report read_only and not_active from the owner errors.
- **People (declared in spec 0007).** Scoped keyset enumeration of currently linked child IDs and a transactional
  authority guard for pairing and debit writes. Never add identity documents to the mobile response.
- **Privacy (declared in spec 0009).** Use the existing child-specific consent registry with mobile_view,
  mobile_debit_decision and guardian_attendance purposes. Add a transactional guard that serializes against a new
  consent decision and rechecks the current authority version. Add the mobile audit action/field allowlists. Confirm mobile disclosure and optional push in the
  applicable notice. Keep withdrawal in the existing consent decision workflow.
- **Notifications (declared in spec 0015).** Use `SchoolAlerts` for announcement push and `ReconcileGuardianAttendanceNotice` for attendance. Map DestinationRevision to the current eligible device set. EnqueueSchoolAlert creates the scoped recipient intent, and SchoolAlertReceipts projects aggregate outcomes from its per-device rows. A recipient-level receipt records acceptance separately from confirmed device display. Use a separate push transport and retention from email. Do not
  pass guardian addresses or route mobile delivery through the existing email Enqueue.
- **Attendance (declared in spec 0022).** Call `GuardianDays(ctx context.Context, student people.StudentID, semester roster.SemesterID, from, to value.Date, after *GuardianDayKey, limit int32) (GuardianDayPage, error)`
  using the 0022 types. Use the owner's daily coverage watermark, effective marks and stable day keys for the
  mobile page and cache lease. Attendance owns `attendance.guardian_day_key`.
- **Communication (0023).** Reuse the declared `AlertGuard.CheckAlert(ctx context.Context, tx pgx.Tx,
  alert notify.SchoolAlert, now time.Time) (notify.AlertDecision, error)` for recipient audience, consent, quiet hours
  and stop preferences. Only announcement push is in this release's mobile scope. Keep 0023 publication handoff
  and aggregate receipt state. Mobile guardian reads use mobile_view plus communication_in_app. Guardian push
  additionally checks communication_push. No separate announcement routes, fan-out or delivery ledger.

```go
// Methods declared by 0007 and 0009. ctx provides the current unit.
// The returned cursor position is the last examined ID, including
// any subsequently filtered candidate. The HTTP cursor adds scope.
ChildIDsOfGuardian(ctx context.Context, guardian people.GuardianID, after *people.StudentID, limit int32) ([]people.StudentID, error)
LockGuardianAuthority(ctx context.Context, tx pgx.Tx, student people.StudentID, guardian people.GuardianID, on value.Date) (value.ID, *value.Date, error)
LockConsent(ctx context.Context, tx pgx.Tx, student people.StudentID, guardian people.GuardianID, authorityID value.ID, purpose string) (bool, error)

// 0003: result is verified server-side. No raw provider subjects or
// tokens appear in downstream module contracts.
type MobileIdentity struct {
    Issuer string
    Subject string
    SessionID string
    KeyThumbprint [32]byte
    VerifiedAt time.Time
    ExpiresAt time.Time
}
VerifyMobileAuthentication(ctx context.Context, sessionCredential string) (MobileIdentity, error)

// 0015, from the 0022 attendance boundary, with the same types and semantics.
type GuardianAttendanceIntent struct {
    SourceKey string
    Child people.StudentID
    Guardian people.GuardianID
    AuthorityVersion value.ID
    IntentRevision int32
    Eligible bool
    LinkTarget value.ID
}
ReconcileGuardianAttendanceNotice(ctx context.Context, tx pgx.Tx, intent GuardianAttendanceIntent) error

```

Wire the pairing guard through an injected consumer interface at composition, so auth and access keep their existing
import boundary. Notify uses 0023's registered source guard to avoid importing communication.

Inside attendance, the handler projects one child from the owner revision snapshot. Inside finance, the list and
decision handlers address the existing request record. Neither declares a new inter-module service. In the auth
provider result, ExpiresAt refers to the provider session boundary, separate from the short-lived bearer token.
The auth adapter checks current provider session validity for daily API enforcement using the existing verified
credential plus an authoritative session revocation check, with no positive cache beyond the credential lifetime.
On bind and high-risk decisions, revocation checks are live.

#### Exit-export dataset (for 0021)

Register the `export.Source` dataset `auth.mobile_guardian_links` through the 0008 export registry: guardian pairing confirmations and link history. It is included in the
full export (rule "Pay for what you use") and excludes device keys, session proofs and push tokens.

## Data

Use module-owned migrations. For every tenant table below, unit_id is uuid NOT NULL DEFAULT
tenancy.current_unit(), with ENABLE and FORCE ROW LEVEL SECURITY and the tenancy policy, least grants to
cendekia_app and composite foreign keys containing unit_id inside the owning module. Run tenant operations in
db.InTenantBatch. Other module IDs are opaque references resolved through contracts. No cross-schema joins or
foreign keys. All columns listed are required unless marked nullable.

| Table                           | Columns and constraints                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Indexes and grants                                                                                                                                                                                                                                                                                        |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| auth.mobile_guardian_link       | unit_id, id uuid, account_id uuid, guardian_id uuid, confirmed_by uuid, confirmed_at timestamptz, state text CHECK active/revoked, revoked_at timestamptz NULL, revoked_by uuid NULL, version int DEFAULT 1. Unique (unit_id, id). A revoked row is terminal.                                                                                                                                                                                                                                                                                                      | Unique active (unit_id, account_id) and (unit_id, guardian_id). Self-only discovery policy for an authenticated subject, read-only, indexed by (account_id, unit_id) on active links. Unit operator writes use tenant policy plus authorizer. SELECT/INSERT and UPDATE of revocation columns only.        |
| auth.mobile_pairing             | id uuid PK, provider_identity_digest bytea(32), provider_identity_ciphertext bytea NULL, provider_session_digest bytea(32), key_thumbprint bytea(32), code_digest bytea(32), created_at timestamptz, expires_at timestamptz, state text CHECK pending/consumed/replaced, consumed_unit_id uuid NULL, consumed_link_id uuid NULL, consumed_at timestamptz NULL. Store no plaintext code or provider identity in this table. Provider identity ciphertext is needed only to resolve or create the linked AccountID and is cleared on consume, replacement or expiry. | Unique code digest and unique pending provider identity digest. Owner-scoped RLS for pre-account access, with a narrow validated digest claim for the operator inside the pairing transaction. UPDATE only for consume/replace and DELETE by retention worker.                                            |
| auth.mobile_session             | id uuid PK, account_id uuid, provider_session_digest bytea(32), key_thumbprint bytea(32), created_at timestamptz, last_seen_at timestamptz, absolute_expires_at timestamptz, revoked_at timestamptz NULL, revoke_reason text NULL, version int DEFAULT 1. Provider session never rebinds to a new key.                                                                                                                                                                                                                                                             | Unique provider_session_digest across history. Index (account_id, created_at DESC, id DESC) and (account_id, absolute_expires_at) for non-revoked rows. FORCE RLS self-account SELECT and session create/revoke. A narrowly privileged system path handles account lifecycle and delivery session checks. |
| notify.mobile_push_subscription | unit_id, id uuid, account_id uuid, mobile_session_id uuid, role text CHECK staff/guardian, platform text CHECK android/ios, token_ciphertext bytea NULL, token_digest bytea NULL, delivery_tag uuid, key_version int, state text CHECK active/revoked/invalid, created_at timestamptz, ended_at timestamptz NULL, version int DEFAULT 1. Active rows require token ciphertext and digest.                                                                                                                                                                          | PK (unit_id, id); unique (unit_id, mobile_session_id, role) where active. Index (unit_id, account_id, role) where active and (unit_id, mobile_session_id) for cleanup. SELECT/INSERT/UPDATE limited to lifecycle and token rotation.                                                                      |
| notify.mobile_push_intent       | unit_id, id uuid, kind text CHECK announcement/attendance, source_key text (1–120), source_ref uuid, child_id uuid NULL, guardian_id uuid NULL, staff_id uuid NULL, destination_revision uuid NULL, authority_id uuid NULL, revision int CHECK revision > 0, eligible boolean, expires_at timestamptz, updated_at timestamptz. Attendance requires child, guardian and authority; announcement intents take one owner recipient ID plus the source ID and optional destination revision.                                                                           | PK (unit_id, id), UNIQUE (unit_id, kind, source_key). Index (unit_id, expires_at, id). SELECT/INSERT/UPDATE.                                                                                                                                                                                              |
| notify.mobile_push_delivery     | unit_id, id uuid, intent_id uuid FK, subscription_id uuid FK, intent_revision int, state text CHECK queued/sending/accepted/retry/uncertain/suppressed/expired/invalid, attempts int DEFAULT 0 CHECK attempts >= 0, due_at timestamptz, deadline timestamptz, claim_until timestamptz NULL, claim_generation int DEFAULT 0, provider_message_digest bytea NULL, updated_at timestamptz.                                                                                                                                                                            | PK (unit_id, id); unique (unit_id, intent_id, intent_revision, subscription_id). Due index (unit_id, due_at, id) for queued/retry and (unit_id, claim_until, id) for sending. SELECT/INSERT/UPDATE to worker paths only under scoped tenant transactions.                                                 |

Pairing and device sessions are platform records with no tenant data in credentials or proofs. Only the pairing
result refers to a tenant. Pre-account RLS uses a transaction-local verified identity digest, derived by auth, never
a value from an HTTP header. The operator's pairing lookup uses the exact keyed code digest for one row after
operator scope and permission checks, with no list or bare-row read. The only account-crossing writes are that
consume operation and the audited lifecycle worker. The worker enumerates valid unit scopes from the owner and
handles one tenant at a time. Account-linked histories use append-only audit via 0009. Do not archive raw provider
claims, old tokens or credentials inside audit. Use the platform audit chain for pre-unit actions.

Use module-local convention idempotency and outbox/inbox tables. For scoped writes store the unit, actor,
operation, hashed key and canonical request digest, response code and allowlisted result. The pairing request
digest uses a keyed code hash. Encrypt the short-lived replay response carrying the pairing code. Purge its ciphertext
on consume/replacement/expiry. A shared proof replay registry stores only (key thumbprint, digest of jti, expiry),
with a unique claim and TTL. Pairing lookup digests and token lookup digests are HMAC-SHA-256 under separate
server-side keys. Encrypt provider tokens with authenticated encryption and scoped associated data. Remove token
material on revocation, expiration, invalidation or superseding cleanup. Preserve state and audit evidence under 0009;
purge spent pairing material after seven days and push delivery diagnostics after 30 days unless legal hold applies.

For v0.4.0 client storage: encrypted cache entries carry account, mobile session, role, unit, optional child ID,
operation, canonical filter and cursor, cache schema version, read time and lease deadline. Use an authenticated
cipher under a keystore-wrapped local key, device credential protection and backup exclusion. The selected context
and minimal cache index stay inside the same encrypted store. Thin staff attendance drafts follow 0022's session key
and expiry. A device without a configured lock uses online-only mode. The cache holds no session or provider secret other than the key references held separately by the OS credential store. The app never persists finance write bodies.

## Behaviour

### Pairing and recovery

1. The operator verifies identity and child-specific authority in person and records it in the existing people
   workflow. The adult reads the current unit notice and makes the relevant privacy decisions through the unit's
   0009 process. Capture declines and withdrawals through the same workflow. Evidence stays in its owning module.
2. The adult signs in on their phone, views the short-lived pairing QR and shows it to the operator in person.
   The operator checks that the code comes from that person's unlocked app, selects the verified guardian and one
   child in the current unit and confirms. The code represents a verified Clerk identity, not a guardian record.
3. Auth locks the pairing row and identity, then checks account status and foundation, the unit link, authority
   and mobile_view consent. In one transaction it creates or reuses the AccountID, records the unit binding, consumes
   the code and audits. A duplicate attempt cannot move an account or a guardian to another person. Additional
   children enter the view only if each separately has authority and consent. Each unit pairs independently.
4. A replacement phone with access to the same Clerk identity can bind again after fresh verification. If the
   adult cannot recover that identity, the operator repeats the in-person check, revokes the affected unit link
   and confirms a new code. No old cache, session or token is copied. The app can check for pairing completion with getMyAccount after the operator confirms. If interactive verification has aged out, prompt the adult to sign in again. Existing child consent remains valid
   only if the authority version, purpose and notice still match, otherwise the operator records a new decision.
   Repeat this at each affected unit. Account deactivation or reset also revokes bindings through 0003.

```mermaid
stateDiagram-v2
    [*] --> Pending: fresh keyed sign-in creates code
    Pending --> Consumed: verified operator confirms and audit commits
    Pending --> Replaced: newer code for the same identity
    Pending --> Expired: 10-minute deadline
    Consumed --> [*]
    Replaced --> [*]
    Expired --> [*]
```

```mermaid
stateDiagram-v2
    [*] --> Active: bind fresh Clerk session to installation key
    Active --> Active: valid proof and activity extends idle deadline
    Active --> Revoked: owner, auth reset or account deactivation
    Active --> Expired: idle or absolute deadline, or provider session end
    Revoked --> [*]
    Expired --> [*]
```

### Online reads and authority

```mermaid
sequenceDiagram
    actor Wali
    participant App
    participant Clerk
    participant Operator
    participant Auth
    participant Access
    participant Finance
    participant Audit
    Wali->>App: Sign in and generate pairing code
    App->>Clerk: Interactive sign-in bound to installation key
    App->>Auth: Create pairing with fresh key proof
    Wali->>Operator: Show pairing QR in person
    Operator->>Auth: Confirm for verified child in selected unit
    Auth->>Access: Check operator, child authority and current consent
    Auth->>Audit: Record account link in the same transaction
    Auth-->>Operator: Linked
    App->>Auth: Bind mobile session
    Wali->>App: Select unit and child
    App->>Access: Discover units and list authorised children
    App->>Finance: Request child's savings with scoped device proof
    Finance->>Access: Check current role, child, authority and consent
    Finance->>Audit: Record sensitive read before return
    Finance-->>App: Committed balance and cache deadline
    App-->>Wali: Show balance for selected school
```

For each read, select policy on the server's current Asia/Jakarta date. Guard scope and entitlement, fetch an
owner snapshot, and finish the required audit before responding. A guardian sees only their child's period in
the selected unit, and only the two semesters of each stored school year as dated by the owner. Earlier school
years may be selected while authority and scope still allow, including historical fees and attendance after leaving
if the unit keeps lawful access. Authority does not follow a transfer to another unit. Attendance marks map to
Hadir, Sakit, Izin and Alpa. A late flag is separate from Hadir, held coverage shows “Sedang diperiksa”, voided
coverage returns “Belum tercatat”, and school holidays emit no row. Do not substitute no rows for upstream
unavailability. Use 0023’s announcement ordering and response schema. Render body as plain text, with no embedded
HTML or automatic external media. Request the first page with a small limit. Keep announcement reads online-only until the owner declares an offline-safe category.

For mobile deduction decisions, lock the binding and unit account link, then the people authority row and privacy
decision guard, then acquire the finance locks in 0013's established owner order. Call these guards inside the existing decision transaction. Shared guard locks conflict with
revocation and new consent decisions. Revocation and decisions have a definite commit order. Recheck expiry after
locking. Two decision channels share one request version and decision record. For an app timeout, the live list may
confirm state. If the user retries the unchanged active submission, preserve its key and version. The app never
silently resubmits a changed intent. Keep deposit input in memory across recoverable failures and query the
owner receipt after a successful posting, including a duplicate response. Attendance submissions retain only the
0022 encrypted draft and replay with the original snapshot and key, discarding it on role, unit or account change.

### Cache lifecycle

```mermaid
stateDiagram-v2
    [*] --> Empty
    Empty --> Fresh: authorised online response
    Fresh --> Stale: transport unavailable within lease
    Stale --> Fresh: refetch and reauthorise
    Fresh --> Empty: expire, denial, context change or local sign-out
    Stale --> Empty: expire, denial, context change or local sign-out
```

- Persist only mobile unit and child display labels, savings state and balance, the first fee page's title/due date/
  status/balance, and the first attendance page's day and effective mark. Cache staff unit labels under staff
  scope, plus class name, school day and aggregate marked and expected counts from the last accepted daily register.
  Return a cache lease only for staff permitted to reread that register. The separate attendance draft follows 0022.
  Announcement titles and bodies stay online-only. Staff roster, person details and unsynced deposit details stay
  in memory. A partial fee page must show that more bills need a connection and cannot
  calculate a total from the page.
- Set each lease at the authorised read response using the server clock. Persist an age derived from elapsed
  monotonic time, never extend it on a read failure or local wall-clock correction. Bind the encrypted cache key
  to the installation and OS lock; gate on device credential after app resume. Strip stored data from OS backups,
  recents and shared exports. A failed fetch never overwrites last good data with false zero or absent attendance.
- Only network transport failure and server unavailability allow fallback to an unexpired snapshot. An identity,
  role, entitlement, scope or consent denial clears affected data immediately and wins over any late success.
  Invalidate pending requests with a context generation on role/unit switches and sign-out. Keep cached reads hidden
  when connectivity returns until the corresponding resource is revalidated. If the account or device is revoked
  while truly offline, server revocation becomes visible at the next check, with remaining exposure capped by the
  original lease. On lost-device reports, revoke remotely and use the privacy incident rules when applicable.

### Push and outside-system failure

Delivery is optional and independent from source writes and reads. The app asks permission in settings; disabling
locally stops display immediately. Send the subscription revoke while online and retry on reconnect under the same
bound account if needed. After the OS token rotates, update the active subscription with its version and reconcile
the current version on conflict. Switching account on a shared phone clears the old subscription tag locally,
purges snapshots, ends the old binding when online and registers a fresh token before enabling prompts. Distinct
unit/role registrations may share the same OS installation only under the active account. The client ignores
prompts whose opaque tag does not match a current, locally opted-in registration.

A worker claims a due row with a lease, verifies its latest revision and reruns source eligibility, device status,
account status, consent and role checks immediately before handing it to the provider. For attendance, use 0022's
guardian_attendance purpose and the intent's current authority version. Revocation or replacement drops unsent
obsolete intent; the 0022 reconciliation may enqueue a neutral corrective prompt if still eligible. For an
announcement, 0023 stages the recipient-level intent and its source guard determines current audience eligibility
for each registration. Honour its stop, quiet hours and expiry. Fan-out in scoped pages
with stable source/revision keys. Canonical push payload contains only the generic prompt key and the registration
tag. The device supplies the fixed Indonesian copy, and opening a prompt reauthorises all home data. Never fall back
to staff email, SMS or WhatsApp on a token or provider error.

A permanent invalid-token response marks the matching token version invalid and erases it. A temporary refusal
retries after 1, 5, 30 and then 120 minutes, with bounded jitter and provider Retry-After when present, up to deadline.
Use the same delivery collapse identifier for one revision and ignore duplicate prompts locally by provider
collapse identifier where available. An ambiguous timeout or worker crash after handoff becomes uncertain. If
the adapter cannot establish that handoff failed, do not resend the same ambiguous revision. A worker whose lease
is replaced cannot update a returned result. Uncertain delivery is retained for reconciliation and is terminal for delivery of that revision. Metrics track delivery class and lag without naming recipients. Record system revocations and invalid-token state transitions through the 0009 audit allowlist.
Provider acceptance is distinct from display on a powered-off or background-restricted phone. Pull-to-refresh
works even if operating-system delivery is delayed.

## Threat model

The assets are children's pupil and attendance data, financial balances and approvals, staff roles, legal authority
and consent evidence, and provider credentials. Actors include guardians, school staff, other unit members, support
staff, holders of lost phones, and outside vendors. Trust boundaries are the school desk, app keystore, Clerk,
tenant database, audit chain and push provider.

| Abuse or failure                                                             | Control and residual risk                                                                                                                                                                                                                                                                                              |
| ---------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Adult knows NISN, shares contact details or claims a child in another unit   | In-person pairing, verified authority record and purpose-specific consent for every child, own-child relation and RLS. School resolves conflicting records first. AC-002–AC-004.                                                                                                                                       |
| Forwarded code or compromised bearer                                         | Verified interactive sign-in bound to installation key, in-person unlocked device check, one-use code, proof replay claim and rate limit. A fully compromised unlocked device remains a risk. AC-002, AC-013.                                                                                                          |
| Shared, stolen or reassigned phone                                           | Key and device lock, encrypted bounded cache, no backups, local wipe, remote revoke, grant revalidation and app-level token tag. Offline revocation has the lease bound. AC-014, AC-018.                                                                                                                               |
| Staff role unions with guardian role or school support impersonates guardian | Explicit mode, permission check, no support pairing, no staff grant through pairing. Same-person separation uses PersonID. AC-003, AC-019.                                                                                                                                                                             |
| Staff or guardian repeats approval or edits the amount                       | Server-owned amount and payload allowlist, scope before replay, If-Match, transactional authority and consent guards, append-only ledger and one decision. AC-005, AC-006, AC-019.                                                                                                                                     |
| Revocation races with push, cache response or decision                       | Live checks, lock order, monotonic cache and source revision, minimal push content. An already accepted generic prompt may display until the local tag or transport lease expires. AC-008, AC-014, AC-018, AC-019.                                                                                                     |
| Device clock, offline queue or report confuses actual school days            | Unit date policy, bounded read lease, authoritative attendance upload, immutable accepted revision and source watermark. AC-010, AC-011, AC-017.                                                                                                                                                                       |
| Vendor or recipient sees sensitive data from payload, telemetry or crash     | Generic push, pseudonymous transport token, redacted audit allowlist, notification deep link opens home, vendor and destination assessment. An encrypted push token remains personal data. AC-007, AC-008, AC-020.                                                                                                     |
| Account or push vendor goes down                                             | Protected online decisions fail closed. Cached reads stay bounded, source writes are independent of push provider, queue retries are bounded. AC-010, AC-016.                                                                                                                                                          |
| Hidden public-school fee or PSP status treated as a bill                     | Show only 0019 obligations posted under its lawful authority. Leave contributions and school savings separate. Reconcile via existing owner books. AC-006, AC-011.                                                                                                                                                     |
| Unlawful sharing, international transfer or incident under-reporting         | Unit records controller, processor, purpose and processing locations under 0009; check DPO and registration applicability; perform documented impact and transfer assessment before release. Controller records statutory notices in 3 × 24 hours when applicable, separate from 24-hour processor escalation. AC-020. |

## Acceptance Criteria

### AC-001: C1 happy path: verified guardian and assigned staff share the app

Covers: FR-001, FR-002, FR-003, FR-005, FR-007, FR-008, FR-009, UX-001
Given a verified guardian and wali kelas use the same release with separate Clerk identities,
when the operator pairs the guardian and each signs in, selects the MI and opens home,
then the guardian sees their one child, committed balance, bills, current attendance and announcements, and the
teacher can create one collective deposit and one daily register with the same records visible on the web.

### AC-002: C2 validation: refused or expired pairing proof

Covers: FR-001, FR-002, FR-014, BR-001, NFR-003
Given a pairing with a ten-minute deadline and a guardian record imported without verified authority,
when the operator attempts to confirm it after expiry, with a malformed token, or without current child consent,
then the response is pairing-invalid or validation-failed, no account link or role is granted, and the
sixth confirmation attempt in ten minutes is rate-limited. A contact match, NISN and teller PIN do not substitute.

### AC-003: C3 permission: staff and guardian capabilities remain distinct

Covers: FR-001, FR-002, FR-003, FR-006, FR-007, FR-008, FR-009, FR-010, BR-001, BR-003, UX-001
Given a teacher who also has one verified child, plus an operator's active support substitute,
when the teacher opens guardian mode and calls a staff-only posting or publishing route, and the support
substitute attempts pairing, then guardian mode hides staff actions, the unavailable operations return
forbidden, and the substitute cannot confirm a pair. A forged role string fails validation. In staff mode a class outside the current assignment returns
not-found. A token for another account or stale installation cannot create a push subscription.

### AC-004: C4 tenancy: siblings in two units and a forged header

Covers: FR-003, FR-005, FR-006, FR-008, FR-009, BR-001, BR-003
Given siblings in an MI and MTs under one yayasan and an unrelated child in the same MI,
when the guardian selects each unit then reuses a child ID, cursor or announcement ID outside the selected relation,
then only the correct unit's authorised data returns, an ID from another unit or class is not-found, a foreign
cursor fails validation, and a unit without membership is no-membership. A membership in one unit reveals no child's
data in another. A consent withdrawal for one sibling does not remove access to the other.

### AC-005: C5 concurrency and retries: app and desk decide the same deduction

Covers: FR-006, FR-007, FR-014, UX-003
Given a pending deduction and a collective deposit with a reusable key,
when the app wins a race with the desk, its connection drops after commit and it repeats the
same key, and a deposit is retried unchanged, then one decision, one deduction journal and one deposit exist,
the loser gets version-conflict or request-not-pending, and the matching authorised retry replays its response.
A changed body using the original key gets idempotency-key-reused. A missing version returns 428.

### AC-006: C6 money and limits: ledger, contributions and valid savings decisions

Covers: FR-005, FR-006, FR-007, BR-002, UX-002, UX-003
Given a savings balance 30000, a deduction of 45000, a voluntary committee contribution and a PSP payment
message with no confirmed posting, when the guardian tries approval and opens finance, then insufficient-balance
posts nothing, no required fee is produced by the contribution, the PSP notice does not reduce the bill or add MDR,
and the app displays Rp30.000 and reflects only owner balances. A confirmed decline posts nothing. Distinguish
a zero balance, missing savings account and source error. A withdrawal remains payable only at the desk.

### AC-007: C7 audit: identity, privacy and transactional failure

Covers: FR-002, FR-004, FR-005, FR-010, FR-013, BR-004
Given a successful link, a revoked device and a sensitive finance read, when the audit trail is inspected,
then it contains actor, role, unit or platform scope, time, source, action and target with allowlisted old/new changes.
It contains no name, code, credential, raw token or child detail. When the audit write fails, a new link or
decision does not commit and a sensitive read returns audit-unavailable without the data.

### AC-008: C8 notice: generic alerts, corrected attendance and invalid token

Covers: FR-004, FR-009, FR-010, BR-004, NFR-004, UX-004
Given an eligible announcement, an attendance intent and separately opted-in bound phones,
when a dispatcher runs and an attendance correction or withdrawal of consent arrives before a subsequent handoff,
then eligible current recipients receive a generic prompt, obsolete work is suppressed, and app open reauthorises
home data. The provider sees only the fixed prompt data and registration tag. An invalid token is erased,
a different account sees no old prompt on the shared device, and healthy-provider acceptance meets NFR-004.

### AC-009: C9 entitlement: off, lapsed, and security cleanup

Covers: FR-005, FR-006, FR-007, FR-008, FR-009, FR-010, FR-011, FR-012
Given attendance is off and finance is read-only,
when the app refreshes, tries actions and then revokes its device or a push subscription,
then attendance is hidden, direct attendance calls return module-not-active, permitted finance reads work,
debit and deposit writes return module-read-only, and security cleanup succeeds. Old cache from an off module
is removed upon revalidation.

### AC-010: C10 weak network: bounded offline read and attendance draft

Covers: FR-007, FR-008, FR-011, FR-014, BR-003, BR-004, NFR-001, NFR-002, UX-002, UX-003
Given the NFR-001 Android profile and a completed fetch, when the network drops during home refresh and staff
capture, then the app meets the measured budgets, labels cached data with its date, keeps an encrypted
0022 attendance draft and only aggregate staff register counts, and never background-posts a deposit or debit. Reconnecting with a different roster revision
returns the owner's basis conflict and asks for review. At lease expiry and after clock rollback or reboot no
child data renders until revalidated. A first-ever offline launch displays the empty offline state.

### AC-011: C11 reports and export: mobile reads agree with owner records

Covers: FR-005, FR-007, FR-008, BR-002, BR-003
Given a posted and reversed deposit, applied fee relief, a held day and a present late mark,
when the app and authorised staff see the same unit's owner ledger, receipt and semester report,
then finance agrees with the committed amounts, there is one owner posting per accepted action, held data is
unresolved, and the late day counts once as present. The published school export remains the owner export
and mobile offers no raw identifiers or export bypass.

### AC-012: C12 usability: low-end Android and accessible states

Covers: FR-009, FR-011, UX-001, UX-002, UX-003, UX-004, UX-005
Given the reference phone at 360 × 640 dp with large text and a keyboard, and an iOS device with VoiceOver,
when a user selects a unit, explores cached and empty pages, reads a notice, and confirms a deduction,
then focus follows the reading order, the screen reader names controls and statuses, all target text fits
without horizontal scrolling, and copy uses plain Indonesian.

### AC-013: C2 validation: proof replay and device cap

Covers: FR-001, FR-004, FR-014, NFR-003
Given five active sessions and a valid mobile provider credential, when someone presents a second key, a used
proof ID, a raw mobile bearer against a web route or a sixth binding, then the first three get 401 and the
last gets mobile-device-limit. Fresh verified recovery can revoke an old session and bind a new one. The expired
session and an account reset cannot be reused.

### AC-014: C3 permission: revocation takes precedence on reconnect

Covers: FR-003, FR-004, FR-010, FR-011, BR-001, BR-004, NFR-002
Given a guardian's phone is offline and authority for one child is revoked, when it reconnects and requests that
child or someone attempts to replay an earlier authorised action, then the response refuses access and discards
that child's cache and queued push. While disconnected the residual snapshot ends within four hours and earlier
if the lease already expired. The other child's valid unit remains usable.

### AC-015: C2 validation: wrong date interval, incomplete token and server-owned fields

Covers: FR-006, FR-008, FR-009, FR-010, FR-014
Given a valid mobile session and attendance school year, when a client proposes a date in a different semester,
an interval over 31 days, an over-limit push token, a client-supplied decision amount or guardian ID, or a
valid announcement ID beyond the caller’s audience, then the invalid inputs fail with validation-failed and
the outside announcement returns not-found, with no write or disclosure.

### AC-016: C10 outside-system failure: identity and push vendors unavailable

Covers: FR-001, FR-002, FR-010, FR-011, FR-013, NFR-004
Given the identity provider cannot verify a new binding and the push provider is timing out,
when the user attempts sign-in and the worker handles pending notices, then sign-in returns identity-provider-unavailable
with no grant, a known transient push failure retries within the deadline, an uncertain handoff does not duplicate,
and authorised source reads or eligible cached views stay usable independently of push. A lost worker lease cannot
rewrite a later decision.

### AC-017: C1 happy path: attendance spans the right school days and source revisions

Covers: FR-008, BR-003, UX-002
Given an MI school year July–June with two semesters, a working day at a class transfer, one holiday and an
unsubmitted register, when a guardian reads an authorised semester window, then the day uses the child's
effective class in Asia/Jakarta, no holiday row appears, missing data never becomes Alpa, and a correction
changes the state while preserving the stable day ID.

### AC-018: C5 concurrency: versioned push token rotation and device revocation

Covers: FR-004, FR-010, FR-011, FR-013, FR-014, BR-004
Given a registered device with version 1 and pending pushes, when two token updates race and account switch
or session revoke follows, then one token update commits, the stale update returns 412, and provider rejection for
the old token cannot invalidate the newer version. A revoked session's attempts get 401; the selected account
and role cannot see the old cache or its late in-flight response.

### AC-019: C3 permission and concurrency: same-person refusal and consent cutoff

Covers: FR-003, FR-006, FR-013, FR-014, BR-001, BR-002, UX-003
Given a staff requester who is also the child's guardian and a second guardian with consent about to be withdrawn,
when the requester tries to approve in guardian mode and the second guardian races a decision with withdrawal,
then the requester gets same-person-refused and if withdrawal commits first the second attempt posts nothing.
If the financial decision commits first, its audit and journal remain intact and later access fails.

### AC-020: C7 audit and release gate: privacy and provider assessment

Covers: FR-002, FR-010, FR-013, BR-001, BR-004
Given a staged public-scope unit whose privacy record holds classification, controller and processor roles, a
transfer decision, impact assessment and DPO and registration applicability, and a private madrasah with a proposed
foreign push processor whose impact assessment is missing, when a paired guardian device in each unit calls
`createMobilePushSubscription`, then the first returns 201 and the second returns `403 module-not-active` with push
still disabled for that unit, and the release-gate check over the two units exits non-zero naming the madrasah's missing assessment.
When a synthetic breach is recorded for the first unit through 0009, then the incident shows the processor escalation
time and the statutory written-notice deadline as two separate clocks.

## Stories

| Story    | Title                                                                   | Delivers                                       | Depends on                | Size |
| -------- | ----------------------------------------------------------------------- | ---------------------------------------------- | ------------------------- | ---- |
| ST-31.0  | Contract: operation types, permission metadata and 501 stubs            | Contract for AC-001–AC-020                     | —                         | S    |
| ST-31.1  | Backend: interactive verification, session proof and recovery           | AC-013, AC-016, AC-018                         | ST-31.0                   | M    |
| ST-31.2  | Backend: pairing, decisive lookup, revocation and audit                 | AC-002, AC-007, AC-014                         | ST-31.1                   | M    |
| ST-31.3  | Backend: mobile unit and child discovery, actor mode and consent guards | AC-003, AC-004, AC-009, AC-019                 | ST-31.2                   | M    |
| ST-31.4  | Backend: guardian savings and deductions on existing finance workflows  | AC-005, AC-006, AC-007, AC-011, AC-019         | ST-31.3                   | M    |
| ST-31.5  | Backend: guardian attendance projection                                 | AC-004, AC-011, AC-015, AC-017                 | ST-31.3, 0022             | M    |
| ST-31.6  | Backend: scoped announcement reads and intent                           | AC-004, AC-009, AC-015                         | ST-31.3, 0023             | M    |
| ST-31.7  | Backend: push subscription, rotation and worker                         | AC-008, AC-015, AC-016, AC-018                 | ST-31.3, ST-31.5, ST-31.6 | M    |
| ST-31.8  | Web: school pairing, consent path and guardian link recovery            | AC-002, AC-007, AC-014                         | ST-31.0                   | S    |
| ST-31.9  | Mobile: sign-in, role switch, unit discovery and device settings        | AC-001, AC-003, AC-012, AC-013                 | ST-31.0                   | M    |
| ST-31.10 | Mobile: guardian balances, decisions and attendance                     | AC-001, AC-005, AC-006, AC-011, AC-017         | ST-31.0                   | M    |
| ST-31.11 | Mobile: staff deposits and attendance capture                           | AC-001, AC-005, AC-010, AC-011                 | ST-31.0                   | M    |
| ST-31.12 | Mobile: announcements, offline snapshots and notification settings      | AC-008, AC-009, AC-010, AC-012, AC-014, AC-018 | ST-31.0, ST-31.9          | M    |
| ST-31.13 | Operations: unit privacy approval and store rollout                     | AC-012, AC-016, AC-020                         | ST-31.7, ST-31.12         | S    |

## Rollout

- Default off. Gate binding and role access with auth.mobile_app, tenant guardian linking and reads with
  access.mobile_guardians, decisions with finance.mobile_deduction, guardian attendance with
  attendance.mobile_guardian, announcements with communication.mobile_announcements, and push with
  notify.mobile_push. Keep owner gates in force, including finance entitlement and fee feature state, and the
  attendance daily register gate. Session, link, subscription and consent revocation stay reachable when flags turn off.
- Start with empty binding and device tables. Extend auth account kind additively. Backfill only attendance day
  keys from the owner coverage data for enabled unit/semester windows. Never infer guardians, copy contacts,
  retroactively consent or migrate device tokens from another channel. Record the earliest ready semester coverage.
- Test both stores in staging with synthetic TK, MI and MTs roles. Rehearse school operator onboarding, account loss,
  consent change, no push permission, provider outage and weak network. Adopt owner-approved performance and cache
  budgets before store release. Enable per approved unit after records, permissions, training and school
  calendar verification. Publish store disclosure for adult access, collected data, deletion and support contacts.
- Roll back the mobile flags per unit, then refuse mobile data access and suppress new or queued prompts. Purge on
  reconnect or lease expiry. Keep audit, consent and source records under owner retention. Never reverse a valid
  posting as part of deployment rollback. Web and school desk flows retain independent owner gates.

## Open Questions

- [BLOCKING] Which supported Clerk mobile flow proves both mobile provenance and the installation-key binding at
  interactive sign-in, including existing staff MFA? Confirm against the provider before enabling auth.mobile_app.
  Keep new sessions disabled where a raw mobile bearer could use a web route. Decides: Fariz, after testing against the identity provider. By: before ST-31.1 starts; it can stop that story. Meanwhile ST-31.0 declares the proof headers and session operations and they return 501.
- [BLOCKING] Which deployment classification, controller/processor allocation and push provider and processing locations
  are approved for the first units? Evaluate FCM for supported Android devices and APNs for iOS. Confirm the impact assessment, DPO and registration applicability,
  and Art. 56 safeguards where required before real data or provider tokens enter that path. Decides: the data controller of each unit. By: before push is enabled for that unit. Meanwhile push stays off and the app works by polling.
- [NON-BLOCKING] Is four hours acceptable for offline child views in the first unit? Default assumed: four hours
  with device credential protection, or shorter if required by the unit's impact assessment.

## Changes

- 2026-12-05: Drafted guardian pairing and devices, scoped mobile reads and staff workflows, weak-network cache,
  authority and consent checks, and optional push delivery for EP-31. Aligned announcement reads and push with 0023.

- 6 December 2026: declared contracts requested by later specs (0003, 0005, 0006, 0007, 0009, 0015).

- 6 December 2026: declared contracts requested by later specs (0022).
- 2026-12-07: exit-export dataset `auth.mobile_guardian_links` declared for 0021 ([ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Review fixes).
- 2026-12-07: AC-020 rewritten with observable outcomes (ADR 0020 Testable criteria); `invalid-cursor` from the conventions replaces `validation-failed` for cursors; method and path cells and error codes backticked.
- 2026-12-07: each BLOCKING question names who decides, by when, and what the contract story assumes meanwhile.
- 2026-12-07: Summary for approval added.

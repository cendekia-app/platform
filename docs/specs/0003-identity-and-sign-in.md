# 0003. Identity and sign-in

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.1.0
Epics: EP-02
Modules: auth, notify (invitation email), adapters/clerk, apps/frontend/web, apps/frontend/admin
Depends on: 0002 (kernel, console pool, nightly steps)
Integrates with: 0004 (units), 0005 (memberships, roles, MFA roles), 0007 (staff records), 0009 (audit), 0015 (invitation and reset email, its v0.1.0 part)
Updated: 2026-12-07

## Summary for approval

- **Decides:** staff get into Cendekia only from an emailed invitation, signing in with Google or a one-time email
  code, never a password. An invitation is single-use, bound to one email address and valid for 7 days. Treasurers,
  operators and Cendekia console staff must use a second factor. An operator or principal can deactivate, reactivate
  or reset an account; a deactivated account is refused within 60 seconds and its sign-in provider sessions end.
  Console staff invite foundation board members. Every invitation and account change is audited.
- **Leaves to later releases:** guardian sign-in (0025, v0.4.0); phone sign-in; self-serve sign-up (0017, v0.3.0);
  exam tokens (v0.7.0); whole-school single sign-on (v1.0.0); the identity contracts listed under Later-release module
  contracts for 0017 to 0025.
- **Assumed defaults a reviewer may strike:** OQ-1 email and Google only; OQ-2 10 requests per minute on the public
  invitation operations; OQ-3 sessions of 7 days with a 12-hour idle timeout; OQ-4 the principal needs no second
  factor in the Pilot; OQ-5 console staff invite each unit's first operator under a support grant; OQ-6 one person
  works for one foundation.
- **Risks:** a staff member without a usable email address cannot join (phone sign-in is paid); the sign-in provider is
  outside Indonesia and an outage blocks new sign-ins (existing sessions keep working); the invitation email depends on
  the transactional email of 0015, which therefore ships in v0.1.0 ([ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Email in v0.1.0).
- **Release split:** every story is v0.1.0.

## Objective

Staff of a Pilot unit get into Cendekia from an emailed invitation, without a password, and stay in only while the
school wants them in. An operator invites a staff member; the staff member opens the link, signs up with Google or a
one-time email code, and lands in their unit with the roles the invitation named. Treasurers, operators and Cendekia
console staff cannot work without a second factor. An operator who deactivates an account cuts that person off from
every API call within one minute. Success: every Pilot staff member who handles money or personal data signs in
through an invitation (no shared accounts), and the deactivation test in AC-012 passes on staging.

## Evidence and assumptions

- Evidence: Clerk proves identity only; roles, permissions and membership live in `access`; Clerk user IDs map to an
  internal user ID that no other module stores ([ADR 0008](../adrs/0008-clerk-identity-only.md)).
- Evidence: `modules/auth` today verifies the Clerk session JWT against Clerk's JWKS and stores the Clerk user ID as
  the request subject (`tenancy.WithSubject`); `access.membership` keys rows by that subject
  (`apps/backend/modules/access/migrations/0001_membership.sql`).
- Evidence: the tenancy resolver caches membership answers for one minute and re-asks on every write
  ([ADR 0006](../adrs/0006-postgres-multi-tenancy.md), `kernel/tenancy/cache.go`).
- Evidence: a Clerk session token lives 60 seconds and is refreshed by the frontend SDK every 50 seconds; the default
  `fva` claim gives the minutes since the first and second factor were verified, `-1` meaning no second factor
  verified; `banUser` revokes all sessions and refuses future sign-in; an instance in Invite-only mode (`restricted`)
  admits new users only through invitations; an invitation can be created with `notify: false`, `expiresInDays` and a
  `redirectUrl` (Clerk documentation, checked 2026-12-05).
- Evidence: the Pilot has no WhatsApp and no phone OTP budget (spec 0001 Non-goals); guardians have no login until
  v0.4.0 ([spec 0025](README.md)) and approve deductions with a PIN at the teller desk
  ([spec 0007](0007-school-structure-and-people.md) owns the PIN).
- Assumption: every Pilot staff member who needs to sign in has an email address they can open on their phone. If
  wrong: phone sign-in (Clerk SMS) is needed before go-live, which is a paid integration (Open Questions).
- Assumption: one person works for one foundation. If wrong: an account would need memberships in two foundations,
  which BR-003 refuses today and console staff resolve by hand.

## Non-Goals

- Guardian and student sign-in, and the guardian PIN for approvals at the teller desk: the PIN is a people record
  ([spec 0007](0007-school-structure-and-people.md)); guardian sign-in arrives with the mobile app
  ([spec 0025](README.md), v0.4.0).
- Phone number sign-in (SMS or WhatsApp OTP): paid integration, decided in Open Questions.
- Passwords: the Clerk instance has password sign-in turned off.
- Deciding what a signed-in person may do: roles, permissions and relations are [spec 0005](0005-roles-and-permissions.md).
- Self-serve sign-up of a new school ([spec 0017](README.md), v0.3.0).
- Exam tokens for test takers (CBT, v0.7.0), which `auth` will issue without Clerk.
- Single sign-on with Google Workspace or Microsoft for whole schools (v1.0.0, EP-71).

## Requirements

### Invitations

- FR-001: When an operator or principal invites a staff record, the system shall create a pending invitation
  for the current unit with an email address and one or more grantable roles, expiring 7 days later, create the
  matching Clerk invitation without Clerk's own email, and enqueue the Indonesian invitation email to that address in
  the same transaction. (was 0002/R4)
- FR-002: If the staff record already has an account, then the system shall refuse the invitation with
  `account-exists` and point the operator to adding a membership ([spec 0005](0005-roles-and-permissions.md)).
- FR-003: If the staff record already has a pending invitation in the current unit, then the system shall refuse a
  second one with `invitation-pending`.
- FR-004: When an operator or principal resends a pending or expired invitation, the system shall revoke the old
  invitation and its Clerk invitation, so the old link stops working, and create a new pending invitation with a new
  link and a new 7-day expiry.
- FR-005: When an operator or principal revokes a pending invitation, the system shall mark it revoked and revoke its
  Clerk invitation.
- FR-006: When anyone presents an invitation token to the inspect operation, the system shall return the unit name,
  the role labels, the masked email address, the expiry instant and the status, and nothing else.
- FR-007: When a Clerk user accepts a pending invitation, the system shall, if it is unexpired and the user's
  primary verified email equals the invitation's email, create one account linked to the invitation's staff record,
  ask `access` to grant the invitation's roles in the invitation's unit, and mark the invitation accepted, all in one
  transaction.
- FR-008: If the Clerk user's primary verified email differs from the invitation's email, then the system shall
  refuse the acceptance with `invitation-email-mismatch` and change nothing.
- FR-009: If the invitation is expired, revoked or accepted by a different Clerk user, then the system shall refuse
  the acceptance with `invitation-expired`, `invitation-revoked` or `invitation-used` and show how to ask the operator
  for a new link.
- FR-010: When the same Clerk user accepts an invitation they already accepted, the system shall return the existing
  account and membership without creating anything.
- FR-011: When the `auth.expire_invitations` step of 0002's nightly `reconcile` job runs, the system shall mark every
  pending invitation whose expiry has passed as expired and record an audit entry for each; acceptance and inspection
  check the expiry on read, so a link stops working at its expiry instant whether or not the step has run.
- FR-012: When console staff invite a foundation board member for a foundation, the system shall create a board
  invitation with the same 7-day, single-use rules, whose acceptance creates a board account and asks `access` to grant
  `foundation_board` read-only memberships in every unit of that foundation.

### Sign-in and sessions

- FR-013: When a request reaches `/api/`, the system shall verify the Clerk session JWT, look up the account linked to
  the token's Clerk user ID, and set the request subject to the account ID.
- FR-014: If a verified Clerk user has no account, then the system shall refuse every operation except
  `inspectInvitation`, `acceptInvitation` and `getMyAccount` with `account-not-linked`.
- FR-015: If the account is deactivated, then the system shall refuse every operation with `account-deactivated`.
- FR-016: If a session lacks a required second factor, then the system shall refuse every operation except
  `getMyAccount` with `mfa-required`; a second factor is required when the account holds a role listed in BR-005, and
  missing when the session's `fva` claim shows none verified. (was 0002/R1)
- FR-017: When a signed-in person opens the app, the system shall offer sign-in with Google and with a one-time code
  sent to their email, and no password field.

### Account control and recovery

- FR-018: When an operator or principal deactivates an account, the system shall, for an account with a
  membership in the current unit, mark it deactivated, refuse all its requests within 60 seconds, and ban the Clerk
  user so every Clerk session ends and new sign-in is refused.
- FR-019: When an operator or principal reactivates a deactivated account, the system shall mark it active and lift
  the Clerk ban; memberships removed meanwhile stay removed.
- FR-020: When an operator or principal resets an account's sign-in, the system shall end every Clerk session of that
  account and remove its second factors, so the person signs in again and enrols a new second factor.
- FR-021: When an operator or principal resets an account's sign-in with a new email address, the system shall also
  create a relink invitation to that address; when it is accepted, the system shall link the account to the new Clerk
  user and ban the old Clerk user.
- FR-022: If the caller targets their own account with deactivate, reactivate or reset, then the system shall refuse
  with `self-account-action`.
- FR-023: If an account has no membership in the current unit, then the system shall answer every account operation
  on it in that unit with `not-found`.

### Audit and notice

- FR-024: When an invitation or account changes state, the system shall record an audit entry with actor, role,
  unit, source and old → new status in the same transaction: invitation created, resent, revoked, accepted or
  expired; account deactivated, reactivated, reset or relinked.
- FR-025: When an invitation is created or resent, the system shall publish `auth.invitation_sent`; when accepted,
  `auth.invitation_accepted`; when an account is deactivated, `auth.account_deactivated`.

## Business Rules

- BR-001: An invitation token is 32 random bytes, sent only in the email link, and stored only as its SHA-256 hash.
- BR-002: An invitation is accepted at most once; an accepted, revoked or expired invitation never becomes pending
  again.
- BR-003: One Clerk user maps to at most one account, one staff record to at most one account, and one account to at
  most one foundation.
- BR-004: No module other than `auth` stores a Clerk user ID; every other module refers to people by `AccountID` or
  their people ID. (ADR 0008)
- BR-005: The roles that require a second factor are `treasurer`, `operator` and `console_staff`; the list lives in
  `access` ([spec 0005](0005-roles-and-permissions.md) BR-009). (was 0002/R1)
- BR-006: The invitation link is delivered only to the invited email address; no screen shows it to the operator.
- BR-007: A deactivated account keeps its memberships and history; deactivation is reversible and never deletes.

## Quality Requirements

- NFR-001: Invitation validity: a link works for 7 days (168 hours) after it is sent and never after (set by: roadmap
  ST-02.1 C2).
- NFR-002: Revocation delay: requests of a deactivated account are refused at most 60 seconds after the deactivation
  commits, on every API instance (set by: roadmap ST-02.1 C3; mechanism from ADR 0006).
- NFR-003: Account lookup cost: at most one database query per account per 60 seconds per API instance on reads,
  plus one per write request (set by: ADR 0006 cache pattern).
- NFR-004: Sign-in and invitation screens meet WCAG 2.2 AA at 360 px width with a screen reader (set by: roadmap
  ST-02.1 C12 and the accessibility track).
- NFR-005: Rate limits on `inspectInvitation` and `acceptInvitation`: threshold: unset (proposed 10 requests per
  minute per IP address and per Clerk user).
- NFR-006: Session lifetime and inactivity timeout of the Clerk instance: threshold: unset (proposed 7 days maximum,
  12 hours of inactivity).

## User Experience

- UX-001: Invitation page `/undangan?token=…`: shows "Anda diundang ke {unit} sebagai {peran}" and the expiry date in
  the unit's time zone, then the Clerk sign-up with "Lanjutkan dengan Google" and "Kirim kode ke email". On load the
  page removes the token from the address bar without reloading.
- UX-002: Expired, revoked or used link: the page shows "Tautan undangan ini sudah tidak berlaku" with the reason and
  "Minta operator sekolah mengirim undangan baru"; no sign-up form is shown.
- UX-003: Email mismatch: "Akun Google atau email yang Anda pakai berbeda dengan email undangan ({masked}). Masuk
  dengan email undangan."
- UX-004: MFA required: a full-page step "Lindungi akun Anda" with Clerk's authenticator-app enrolment and backup
  codes; the app shell and menus are not rendered until the session has a verified second factor.
- UX-005: Deactivated: any screen that receives `account-deactivated` signs the person out and shows "Akun Anda
  dinonaktifkan. Hubungi operator sekolah."
- UX-006: Staff list (operator): each staff row shows one sign-in state, "Belum diundang", "Undangan terkirim (berlaku
  sampai {tanggal})", "Undangan kedaluwarsa", "Aktif" or "Nonaktif", with the actions allowed for that state:
  Undang, Kirim ulang, Batalkan undangan, Nonaktifkan, Aktifkan kembali, Atur ulang masuk.
- UX-007: Deactivate and reset ask for confirmation naming the person and the effect ("{nama} tidak bisa masuk lagi
  sampai diaktifkan kembali"); the buttons are reachable by keyboard and labelled for screen readers.
- UX-008: The invitation email is plain Indonesian: subject "Undangan masuk Cendekia – {unit}", the unit, the roles,
  one button "Terima undangan", the expiry date, and "Abaikan email ini jika Anda tidak mengenal sekolah ini".

## Contract

Written to [the conventions](conventions.md#how-a-spec-writes-its-contract). Tenant operations take `X-Unit-ID`;
console operations live under `/console/` and need console staff; the three self operations take no unit.

### Operations (`auth`)

| Operation               | Method and path                                         | Permission                                  | Idempotency | Success | Errors (codes)                                                                                                                                                                     | Covers                         |
| ----------------------- | ------------------------------------------------------- | ------------------------------------------- | ----------- | ------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------ |
| `getMyAccount`          | `GET /me`                                               | `auth.me.read` (every signed-in Clerk user) | —           | 200     | —                                                                                                                                                                                  | FR-013, FR-014, FR-016         |
| `inspectInvitation`     | `POST /invitations/inspect`                             | `auth.invitation.inspect` (token holder)    | —           | 200     | `invitation-not-found`                                                                                                                                                             | FR-006, NFR-005                |
| `acceptInvitation`      | `POST /invitations/accept`                              | `auth.invitation.accept` (token holder)     | key         | 200     | `invitation-not-found`, `invitation-expired`, `invitation-revoked`, `invitation-used`, `invitation-email-mismatch`, `account-in-other-foundation`, `identity-provider-unavailable` | FR-007–FR-010, FR-012, FR-021  |
| `listInvitations`       | `GET /invitations`                                      | `auth.invitation.read`                      | —           | 200     | —                                                                                                                                                                                  | FR-001, UX-006                 |
| `createInvitation`      | `POST /invitations`                                     | `auth.invitation.create`                    | key         | 201     | `account-exists`, `invitation-pending`, `role-not-grantable`, `identity-provider-unavailable`                                                                                      | FR-001–FR-003, BR-006          |
| `resendInvitation`      | `POST /invitations/{invitationId}/resend`               | `auth.invitation.resend`                    | key         | 201     | `invitation-not-resendable`, `identity-provider-unavailable`                                                                                                                       | FR-004                         |
| `revokeInvitation`      | `POST /invitations/{invitationId}/revoke`               | `auth.invitation.revoke`                    | —           | 200     | `invitation-not-pending`                                                                                                                                                           | FR-005                         |
| `listAccounts`          | `GET /accounts`                                         | `auth.account.read`                         | —           | 200     | —                                                                                                                                                                                  | FR-023, UX-006                 |
| `getAccount`            | `GET /accounts/{accountId}`                             | `auth.account.read`                         | —           | 200     | —                                                                                                                                                                                  | FR-023                         |
| `deactivateAccount`     | `POST /accounts/{accountId}/deactivate`                 | `auth.account.deactivate`                   | —           | 200     | `self-account-action`, `account-already-deactivated`, `last-operator`                                                                                                              | FR-018, FR-022, FR-023, BR-007 |
| `reactivateAccount`     | `POST /accounts/{accountId}/reactivate`                 | `auth.account.reactivate`                   | —           | 200     | `self-account-action`, `account-not-deactivated`                                                                                                                                   | FR-019, FR-022                 |
| `resetAccountSignIn`    | `POST /accounts/{accountId}/reset-sign-in`              | `auth.account.reset`                        | key         | 200     | `self-account-action`, `account-deactivated-target`, `identity-provider-unavailable`                                                                                               | FR-020, FR-021, FR-022         |
| `listBoardInvitations`  | `GET /console/board-invitations`                        | `auth.board_invitation.read` (console)      | —           | 200     | —                                                                                                                                                                                  | FR-012                         |
| `createBoardInvitation` | `POST /console/board-invitations`                       | `auth.board_invitation.create` (console)    | key         | 201     | `account-exists`, `invitation-pending`, `identity-provider-unavailable`                                                                                                            | FR-012                         |
| `revokeBoardInvitation` | `POST /console/board-invitations/{invitationId}/revoke` | `auth.board_invitation.revoke` (console)    | —           | 200     | `invitation-not-pending`                                                                                                                                                           | FR-012                         |

Notes:

- `inspectInvitation` is the only operation without a Clerk session; the kernel marks it public (no `security`) and
  the auth middleware lets it through. The token travels in the body, never in a path or query, so request logs never
  hold it.
- `acceptInvitation` needs a Clerk session but no account. Its Idempotency-Key is kept 7 days; the token itself also
  makes acceptance idempotent (FR-010).
- `auth.me.read`, `auth.invitation.inspect` and `auth.invitation.accept` are checked by `auth`, not by a role:
  [spec 0005](0005-roles-and-permissions.md) lists them as implicit.
- Lists: `listInvitations` orders by `createdAt` descending, then `id`; filters `?status=` and `?staffId=`.
  `listAccounts` returns accounts with a membership in the current unit, ordered by `createdAt`, then `id`; filter
  `?status=`. `listBoardInvitations` filters by `?foundationId=` (required), ordered like `listInvitations`.
- Deactivating an account that is the last active operator of any unit it belongs to is refused with
  `last-operator` ([spec 0005](0005-roles-and-permissions.md) BR-006).

### Schemas

```yaml
components:
  schemas:
    AccountKind:
      type: string
      enum: [staff, board, console]
      description: staff links to a people staff record; board is a foundation board member; console is Cendekia staff.
    AccountStatus:
      type: string
      enum: [active, deactivated]
    InvitationStatus:
      type: string
      enum: [pending, accepted, revoked, expired]
    InvitationPurpose:
      type: string
      enum: [new_account, relink]
    RoleKey:
      type: string
      description: A built-in role key from spec 0005.
      enum:
        [operator, treasurer, teller, homeroom_teacher, principal, foundation_board, console_staff]
    InvitationToken:
      type: string
      description: The token from the email link, base64url without padding (32 bytes).
      minLength: 43
      maxLength: 43
      pattern: "^[A-Za-z0-9_-]{43}$"
    MaskedEmail:
      type: string
      description: First character of the local part, asterisks, and the domain, e.g. f***@gmail.com.
      maxLength: 254
      pattern: "^[^\\x00-\\x1f]*$"
    MyAccount:
      type: object
      additionalProperties: false
      required: [linked, mfa]
      properties:
        linked:
          type: boolean
          description: false when the Clerk user has no account yet (only invitations work).
        account:
          $ref: "#/components/schemas/Account"
        mfa:
          type: object
          additionalProperties: false
          required: [required, verified]
          properties:
            required:
              type: boolean
              description: The account holds a role that needs a second factor (spec 0005 BR-009).
            verified:
              type: boolean
              description: The current session's fva claim shows a verified second factor.
    Account:
      type: object
      additionalProperties: false
      required: [id, kind, status, createdAt, version]
      properties:
        id:
          type: string
          format: uuid
          maxLength: 36
        kind:
          $ref: "#/components/schemas/AccountKind"
        staffId:
          type: string
          format: uuid
          maxLength: 36
          description: Present when kind is staff.
        foundationId:
          type: string
          format: uuid
          maxLength: 36
          description: Present when kind is staff or board.
        status:
          $ref: "#/components/schemas/AccountStatus"
        mfaEnrolled:
          type: boolean
          description: Whether the Clerk user has a second factor; only in getAccount and listAccounts.
        deactivatedAt:
          type: string
          format: date-time
        createdAt:
          type: string
          format: date-time
        version:
          type: integer
          format: int32
          minimum: 1
    AccountPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          type: array
          maxItems: 200
          items:
            $ref: "#/components/schemas/Account"
        nextCursor:
          type: string
          maxLength: 200
    Invitation:
      type: object
      additionalProperties: false
      required:
        [id, purpose, staffId, roles, maskedEmail, status, expiresAt, invitedBy, createdAt, version]
      properties:
        id:
          type: string
          format: uuid
          maxLength: 36
        purpose:
          $ref: "#/components/schemas/InvitationPurpose"
        staffId:
          type: string
          format: uuid
          maxLength: 36
        accountId:
          type: string
          format: uuid
          maxLength: 36
          description: Present once accepted, and for relink invitations from the start.
        roles:
          type: array
          minItems: 1
          maxItems: 7
          uniqueItems: true
          items:
            $ref: "#/components/schemas/RoleKey"
        maskedEmail:
          $ref: "#/components/schemas/MaskedEmail"
        status:
          $ref: "#/components/schemas/InvitationStatus"
        expiresAt:
          type: string
          format: date-time
        invitedBy:
          type: string
          format: uuid
          maxLength: 36
          description: AccountID of the operator or principal who sent it.
        acceptedAt:
          type: string
          format: date-time
        createdAt:
          type: string
          format: date-time
        version:
          type: integer
          format: int32
          minimum: 1
    InvitationPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          type: array
          maxItems: 200
          items:
            $ref: "#/components/schemas/Invitation"
        nextCursor:
          type: string
          maxLength: 200
    CreateInvitationRequest:
      type: object
      additionalProperties: false
      required: [staffId, email, roles]
      properties:
        staffId:
          type: string
          format: uuid
          maxLength: 36
          description: A staff record of the current unit (spec 0007).
        email:
          type: string
          format: email
          minLength: 3
          maxLength: 254
          description: Stored lowercased and trimmed. Never echoed in errors.
        roles:
          type: array
          minItems: 1
          maxItems: 6
          uniqueItems: true
          items:
            type: string
            enum: [operator, treasurer, teller, homeroom_teacher, principal]
    InspectInvitationRequest:
      type: object
      additionalProperties: false
      required: [token]
      properties:
        token:
          $ref: "#/components/schemas/InvitationToken"
    InvitationPreview:
      type: object
      additionalProperties: false
      required: [kind, status, maskedEmail, roles, expiresAt]
      properties:
        kind:
          type: string
          enum: [staff, board]
        status:
          $ref: "#/components/schemas/InvitationStatus"
        unitName:
          type: string
          maxLength: 200
          description: Present for staff invitations.
        foundationName:
          type: string
          maxLength: 200
        maskedEmail:
          $ref: "#/components/schemas/MaskedEmail"
        roles:
          type: array
          maxItems: 7
          items:
            $ref: "#/components/schemas/RoleKey"
        expiresAt:
          type: string
          format: date-time
    AcceptInvitationRequest:
      type: object
      additionalProperties: false
      required: [token]
      properties:
        token:
          $ref: "#/components/schemas/InvitationToken"
    AcceptedInvitation:
      type: object
      additionalProperties: false
      required: [account]
      properties:
        account:
          $ref: "#/components/schemas/Account"
        unitId:
          type: string
          format: uuid
          maxLength: 36
          description: The unit to open first; absent for board invitations (the unit switcher decides).
    ResetSignInRequest:
      type: object
      additionalProperties: false
      properties:
        newEmail:
          type: string
          format: email
          minLength: 3
          maxLength: 254
          description: When given, a relink invitation is sent to this address (FR-021).
    ResetSignInResult:
      type: object
      additionalProperties: false
      required: [account]
      properties:
        account:
          $ref: "#/components/schemas/Account"
        relinkInvitation:
          $ref: "#/components/schemas/Invitation"
    BoardInvitation:
      type: object
      additionalProperties: false
      required: [id, foundationId, maskedEmail, status, expiresAt, invitedBy, createdAt, version]
      properties:
        id:
          type: string
          format: uuid
          maxLength: 36
        foundationId:
          type: string
          format: uuid
          maxLength: 36
        maskedEmail:
          $ref: "#/components/schemas/MaskedEmail"
        status:
          $ref: "#/components/schemas/InvitationStatus"
        accountId:
          type: string
          format: uuid
          maxLength: 36
        expiresAt:
          type: string
          format: date-time
        invitedBy:
          type: string
          format: uuid
          maxLength: 36
        createdAt:
          type: string
          format: date-time
        version:
          type: integer
          format: int32
          minimum: 1
    BoardInvitationPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          type: array
          maxItems: 200
          items:
            $ref: "#/components/schemas/BoardInvitation"
        nextCursor:
          type: string
          maxLength: 200
    CreateBoardInvitationRequest:
      type: object
      additionalProperties: false
      required: [foundationId, email]
      properties:
        foundationId:
          type: string
          format: uuid
          maxLength: 36
        email:
          type: string
          format: email
          minLength: 3
          maxLength: 254
```

Common query parameters on the three lists: `limit` (integer, 1–200, default 50), `cursor` (string, maxLength 200).
`status` filters take the enum of the listed resource.

### Errors

| Code                            | Status | Title (shown to users)                                  | When                                                                                         |
| ------------------------------- | ------ | ------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `account-not-linked`            | 403    | Akun Anda belum terhubung ke sekolah                    | A verified Clerk user without an account calls any other operation (FR-014)                  |
| `account-deactivated`           | 403    | Akun Anda dinonaktifkan                                 | The caller's account is deactivated (FR-015)                                                 |
| `mfa-required`                  | 403    | Aktifkan verifikasi dua langkah untuk melanjutkan       | MFA role without a verified second factor in the session (FR-016)                            |
| `invitation-not-found`          | 404    | Undangan tidak ditemukan                                | No invitation has this token's hash                                                          |
| `invitation-expired`            | 409    | Undangan sudah kedaluwarsa                              | Accepting after `expiresAt` (FR-009)                                                         |
| `invitation-revoked`            | 409    | Undangan sudah dibatalkan                               | Accepting a revoked invitation, including one replaced by a resend (FR-009)                  |
| `invitation-used`               | 409    | Undangan sudah dipakai                                  | Accepting an invitation accepted by another Clerk user (FR-009)                              |
| `invitation-email-mismatch`     | 403    | Email akun berbeda dengan email undangan                | Clerk primary verified email differs from the invitation email (FR-008)                      |
| `invitation-pending`            | 409    | Staf ini sudah punya undangan yang belum dipakai        | Second invitation for the same staff record and unit, or board email and foundation (FR-003) |
| `invitation-not-pending`        | 409    | Undangan ini tidak bisa dibatalkan                      | Revoking an invitation that is not pending                                                   |
| `invitation-not-resendable`     | 409    | Undangan ini tidak bisa dikirim ulang                   | Resending an accepted invitation                                                             |
| `account-exists`                | 409    | Staf ini sudah punya akun                               | Inviting a staff record or board email that already has an account (FR-002)                  |
| `account-in-other-foundation`   | 409    | Akun ini terdaftar di yayasan lain                      | Accepting with a Clerk user whose account belongs to another foundation (BR-003)             |
| `account-already-deactivated`   | 409    | Akun sudah nonaktif                                     | Deactivating a deactivated account                                                           |
| `account-not-deactivated`       | 409    | Akun masih aktif                                        | Reactivating an active account                                                               |
| `account-deactivated-target`    | 409    | Aktifkan akun terlebih dahulu                           | Resetting the sign-in of a deactivated account                                               |
| `self-account-action`           | 422    | Anda tidak bisa melakukan ini pada akun sendiri         | Deactivate, reactivate or reset of the caller's own account (FR-022)                         |
| `identity-provider-unavailable` | 503    | Layanan masuk sedang terganggu, coba lagi beberapa saat | The Clerk Backend API failed or timed out (5 s); nothing was committed                       |

`role-not-grantable` and `last-operator` are owned by [spec 0005](0005-roles-and-permissions.md).

### Events

| Event                      | Published when                                      | Payload                | Consumers                                                                                     |
| -------------------------- | --------------------------------------------------- | ---------------------- | --------------------------------------------------------------------------------------------- |
| `auth.invitation_sent`     | An invitation is created or resent (staff or board) | `InvitationSentV1`     | none in the Pilot (email is enqueued directly, FR-001)                                        |
| `auth.invitation_accepted` | An invitation is accepted                           | `InvitationAcceptedV1` | none in the Pilot                                                                             |
| `auth.account_deactivated` | An account is deactivated                           | `AccountDeactivatedV1` | `auth` itself (bans the Clerk user, retried), `notify` (drops queued messages to the account) |
| `auth.account_reactivated` | An account is reactivated                           | `AccountReactivatedV1` | `auth` itself (lifts the Clerk ban)                                                           |

```yaml
components:
  schemas:
    InvitationSentV1:
      type: object
      required: [invitation_id, kind, unit_id, expires_at]
      properties:
        invitation_id: { type: string, format: uuid }
        kind: { type: string, enum: [staff, board] }
        unit_id:
          {
            type: string,
            format: uuid,
            description: "Event unit; for board invitations the foundation's first unit by creation.",
          }
        foundation_id: { type: string, format: uuid }
        staff_id: { type: string, format: uuid }
        replaces_invitation_id: { type: string, format: uuid }
        expires_at: { type: string, format: date-time }
    InvitationAcceptedV1:
      type: object
      required: [invitation_id, account_id, unit_id, accepted_at]
      properties:
        invitation_id: { type: string, format: uuid }
        account_id: { type: string, format: uuid }
        unit_id: { type: string, format: uuid }
        staff_id: { type: string, format: uuid }
        purpose: { type: string, enum: [new_account, relink] }
        accepted_at: { type: string, format: date-time }
    AccountDeactivatedV1:
      type: object
      required: [account_id, unit_id, deactivated_at]
      properties:
        account_id: { type: string, format: uuid }
        unit_id: { type: string, format: uuid, description: "The unit the operator acted in." }
        deactivated_at: { type: string, format: date-time }
    AccountReactivatedV1:
      type: object
      required: [account_id, unit_id, reactivated_at]
      properties:
        account_id: { type: string, format: uuid }
        unit_id: { type: string, format: uuid }
        reactivated_at: { type: string, format: date-time }
```

Payloads carry no email address and no Clerk user ID.

### Module contracts

`auth/contract.go` adds:

```go
// AccountID identifies a Cendekia account. It is also the request subject
// (tenancy.SubjectFrom) on every signed-in request.
type AccountID = value.ID

type AccountKind string // "staff", "board", "console"
type AccountStatus string // "active", "deactivated"

// AccountInfo is the public view of an account. It never carries the Clerk user ID.
type AccountInfo struct {
	ID           AccountID
	Kind         AccountKind
	StaffID      *value.ID // people.StaffID when Kind is staff
	FoundationID *value.ID
	Status       AccountStatus
}

// ErrNotFound is returned for an unknown account.
var ErrNotFound = errors.New("auth: account not found")

type Service interface {
	Account(ctx context.Context, id AccountID) (AccountInfo, error)
	VerifiedEmail(ctx context.Context, id AccountID) (string, error) // authorised console notices for the account’s foundation
	Accounts(ctx context.Context, ids []AccountID) ([]AccountInfo, error) // at most 200
	AccountOfStaff(ctx context.Context, staff value.ID) (AccountInfo, error)
}

// Subject returns the AccountID of the signed-in caller.
func Subject(ctx context.Context) (AccountID, bool)
```

Kernel change (delivered in ST-02.0): the subject stored by `tenancy.WithSubject` becomes the AccountID in its UUID
text form instead of the Clerk user ID, and `tenancy.LocalSubject` becomes the fixed UUID
`00000000-0000-7000-8000-000000000001`, seeded as an active console-and-operator account only
with `APP_ENV=local`. The kernel also gains a per-operation `Public` flag (no `security`, no subject) used only by
`inspectInvitation`, and `getMyAccount`/`acceptInvitation` are marked `AllowUnlinked`.

Consumed:

- `access` ([spec 0005](0005-roles-and-permissions.md)): `GrantFromInvitation(ctx, tx pgx.Tx, unit UnitID, account AccountID, roles []string) error`,
  `GrantBoard(ctx, tx pgx.Tx, foundation FoundationID, account AccountID) error`,
  `RequiresMFA(ctx, account AccountID) (bool, error)`, `AccountsInUnits(ctx, units []UnitID) ([]AccountID, error)`,
  `CanGrant(ctx, roles []string) error` (returns `ErrRoleNotGrantable`), `IsLastOperator(ctx, account AccountID) (bool, error)`,
  and `Can(ctx, permission, target)` for every tenant and console operation above.
- `people` ([spec 0007](0007-school-structure-and-people.md)): `Staff(ctx, StaffID, on) (StaffInfo, error)`, to check
  the staff record exists in the current unit (otherwise `not-found`).
- `org` ([spec 0004](0004-organisation-and-tenancy.md)): `Unit(ctx, UnitID) (UnitInfo, error)` and
  `UnitsOfFoundation(ctx, FoundationID)`, for the invitation preview, the email and board grants.
- `notify` ([spec 0015](0015-notifications.md)): `Enqueue(ctx, tx, notify.Message)` with template
  `invitation` with `unitName`, `roleLabel` and `expiresOn`, plus secret parameter `link`; the email address is the message recipient.
- `audit` ([spec 0009](0009-audit-and-privacy.md)): `Record(ctx, tx, audit.Entry)` with the action set to the
  operation's permission (the expiry job uses `auth.invitation.expire` and actor `system`).

Adapter `adapters/clerk` (no new dependency)
implements the port `auth/internal/application.IdentityProvider`:

```go
type IdentityProvider interface {
	CreateInvitation(ctx context.Context, email, redirectURL string, expiresInDays int) (ClerkInvitation, error) // notify: false; ErrEmailExists when the email is a Clerk user
	RevokeInvitation(ctx context.Context, clerkInvitationID string) error
	PrimaryVerifiedEmail(ctx context.Context, clerkUserID string) (string, error)
	BanUser(ctx context.Context, clerkUserID string) error
	UnbanUser(ctx context.Context, clerkUserID string) error
	RevokeSessions(ctx context.Context, clerkUserID string) error
	DisableMFA(ctx context.Context, clerkUserID string) error
	HasSecondFactor(ctx context.Context, clerkUserID string) (bool, error)
}
```

Every call has a 5-second timeout; a failure before commit returns `identity-provider-unavailable` and rolls back.

### Later-release module contracts

These contracts are later releases and are not part of Pilot approval.

Each declaration applies starting with the indicated release and remains subject to that release’s activation and scope checks.

#### Release v0.3.0, for 0017

**Provisional identity and first operator.** `VerifiedSignupIdentity(ctx context.Context) (SignupIdentity, error)` and
`BindFirstOperator(ctx context.Context, tx pgx.Tx, in FirstOperatorBinding) (auth.AccountID, error)`.
Identity proves current provider-verified primary email, encrypted/masked comparison capability, stable
provisional subject ID, revision, established-account collision state and fresh identity assertion. The provisional authentication bootstrap also returns a short-lived opaque bot context
for the browser to pass as widget cData. The verifier reads its expected value from server scope.
Provisional sessions have only the public and signup capabilities. Binding consumes the same subject and
revision into one active staff account mapped to the generated staff and foundation IDs. It requires no
provider-side create call in the bootstrap transaction. Existing staff, board or console identities in another
context are never changed by this path.

#### Release v0.4.0, for 0019

**Verified fee guardian identity.** Allow a verified foundation-bound guardian account or a verified guardian link on an existing same-foundation staff account for the fee and collection scopes. The groundwork is built with 0019 and available independently of the v0.4.0 mobile session flow. Authority comes from the recorded link and the current child scope checked by access.

#### Release v0.4.0, for 0020

**Collection guardian identity reuse.** Reuse the verified adult account and foundation binding declared for 0019 when a guardian requests a collection instruction. The collection machine scope is owned by 0004.

#### Release v0.3.0, for 0021

**Exit step-up proof.** `ConsumeExitStepUp(ctx context.Context, tx pgx.Tx, proof string, binding ExitStepUpBinding) error`.
`ExitStepUpBinding` contains account, foundation and request IDs, version and action (`confirm` or `deliver`).
The verifier binds the token to the current verified session, an enrolled factor verified in the last 5 minutes
and exactly one binding.
Its one-time consumption commits with the caller. The browser challenge accepts the request ID,
version and action, resolves account and foundation server-side, and returns `ExitStepUp.proof` only after
successful reverification. The browser keeps the proof in memory and sends it to the corresponding operation.

#### Release v0.4.0, for 0024

**Purpose-limited admission subject.** Extend registration of `Public` for named
admission operations with a verified session capability as applicable and no authenticated user requirement.
`WithAdmissionSubject(ctx context.Context, subject AdmissionSubject) (context.Context, error)` resolves a
verified session actor to a purpose-limited portal, unit and contact-handle scope without minting a Cendekia
user or enabling ordinary tenant routes. Admission owns OTP and grant validation and passes only an opaque
verified handle. Record an appropriate pseudonymous guardian actor in the existing audit chain.

#### Release v0.4.0, for 0025

**Guardian account and mobile authentication.** `AccountInfo.Kind` and the HTTP `Account.kind` enum gain `guardian` for a verified adult bound to a fixed foundation. A staff account can hold a guardian link in the same foundation and retains its staff kind. Verify mobile provenance and recent key-bound interactive sign-in server-side. Retire mobile bindings on reset or deactivation through the current auth lifecycle. A reset never restores an old binding.

```go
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

type MobileIdentity struct {
    Issuer string
    Subject string
    SessionID string
    KeyThumbprint [32]byte
    VerifiedAt time.Time
    ExpiresAt time.Time
}
VerifyMobileAuthentication(ctx context.Context, sessionCredential string) (MobileIdentity, error)
```

The current subject alone may enumerate its links. Delivery lookups require an authorised system actor, the current unit and an existing notification intent. Expose no raw provider subject or token in downstream records.

## Data

Schema `auth`. `invitation` is a tenant table with an isolation test.

`auth.account`: one row per person who can sign in. It spans units, so it has no `unit_id`; it holds no name, email
or phone (those stay in Clerk and `people`).

| Column           | Type          | Constraints                                                                      |
| ---------------- | ------------- | -------------------------------------------------------------------------------- |
| `id`             | `uuid`        | PK, UUIDv7 from `value.NewID()`                                                  |
| `clerk_user_id`  | `text`        | NOT NULL, UNIQUE, `length BETWEEN 1 AND 100`                                     |
| `kind`           | `text`        | NOT NULL, `CHECK (kind IN ('staff','board','console'))`                          |
| `staff_id`       | `uuid`        | NULL; UNIQUE where not null; `CHECK ((kind = 'staff') = (staff_id IS NOT NULL))` |
| `foundation_id`  | `uuid`        | NULL; `CHECK ((kind = 'console') = (foundation_id IS NULL))`                     |
| `status`         | `text`        | NOT NULL DEFAULT `'active'`, `CHECK (status IN ('active','deactivated'))`        |
| `deactivated_at` | `timestamptz` | NULL; `CHECK ((status = 'deactivated') = (deactivated_at IS NOT NULL))`          |
| `version`        | `integer`     | NOT NULL DEFAULT 1, `CHECK (version >= 1)`                                       |
| `created_at`     | `timestamptz` | NOT NULL DEFAULT `now()`                                                         |
| `updated_at`     | `timestamptz` | NOT NULL DEFAULT `now()`                                                         |

Row-level security, ENABLE and FORCE. `auth` adds two transaction-local settings with functions in its migration:
`auth.current_clerk_user()` (from `auth.clerk_user`) and `auth.scoped_accounts()` (from `auth.account_ids`, a
comma-separated list). Policies for `cendekia_app`:

- `account_by_clerk_user` FOR SELECT USING `clerk_user_id = (SELECT auth.current_clerk_user())`: the middleware's
  lookup batch sets the setting first, like the membership self policy.
- `account_self` FOR SELECT USING `id = (SELECT tenancy.current_subject())::uuid`.
- `account_in_scope` FOR SELECT, UPDATE USING and WITH CHECK `id = ANY ((SELECT auth.scoped_accounts())::uuid[])`:
  account operations set it from `access.AccountsInUnits` of the request's readable units, so an operator never sees
  or changes an account without a membership in their unit.
- `account_insert` FOR INSERT WITH CHECK `clerk_user_id = (SELECT auth.current_clerk_user())`: only acceptance
  creates accounts.
- For `cendekia_console` (the console pool, [spec 0002](0002-core-platform-for-the-pilot.md)):
  SELECT and INSERT for board and console accounts.

Grants: `GRANT USAGE ON SCHEMA auth`, `GRANT SELECT, INSERT, UPDATE ON auth.account TO cendekia_app` (no DELETE).
Index: unique on `clerk_user_id`; unique partial on `staff_id WHERE staff_id IS NOT NULL`; `(foundation_id)`.

`auth.invitation`: tenant table.

| Column                | Type          | Constraints                                                                                  |
| --------------------- | ------------- | -------------------------------------------------------------------------------------------- |
| `id`                  | `uuid`        | PK                                                                                           |
| `unit_id`             | `uuid`        | NOT NULL DEFAULT `tenancy.current_unit()`                                                    |
| `purpose`             | `text`        | NOT NULL, `CHECK (purpose IN ('new_account','relink'))`                                      |
| `staff_id`            | `uuid`        | NOT NULL                                                                                     |
| `account_id`          | `uuid`        | NULL; NOT NULL when `purpose = 'relink'` or `status = 'accepted'`                            |
| `email`               | `text`        | NOT NULL, `length BETWEEN 3 AND 254`, stored lowercased; personal data, never logged         |
| `roles`               | `text[]`      | NOT NULL, `cardinality BETWEEN 1 AND 6`                                                      |
| `token_hash`          | `bytea`       | NOT NULL, UNIQUE, `octet_length = 32`                                                        |
| `clerk_invitation_id` | `text`        | NULL (null when the email was already a Clerk user)                                          |
| `status`              | `text`        | NOT NULL DEFAULT `'pending'`, `CHECK (status IN ('pending','accepted','revoked','expired'))` |
| `expires_at`          | `timestamptz` | NOT NULL                                                                                     |
| `invited_by`          | `uuid`        | NOT NULL (AccountID)                                                                         |
| `replaces_id`         | `uuid`        | NULL, references `auth.invitation (id)`                                                      |
| `accepted_at`         | `timestamptz` | NULL                                                                                         |
| `version`             | `integer`     | NOT NULL DEFAULT 1                                                                           |
| `created_at`          | `timestamptz` | NOT NULL DEFAULT `now()`                                                                     |

RLS ENABLE and FORCE; the tenancy policy (`USING unit_id = current_unit() OR = ANY(readable_units())`,
`WITH CHECK unit_id = current_unit()`), plus `invitation_by_token` FOR SELECT, UPDATE USING
`token_hash = (SELECT auth.current_token_hash())` (setting `auth.token_hash`, hex) for inspect and accept, which run
before any unit is in scope; acceptance then switches to a writing scope on the invitation's unit for the membership
grant. Grants: `SELECT, INSERT, UPDATE` to `cendekia_app`. Indexes: unique `token_hash`; unique partial
`(unit_id, staff_id) WHERE status = 'pending'`; `(unit_id, created_at DESC, id)`; `(expires_at) WHERE status = 'pending'`.

`auth.board_invitation` records initial board invitations. Staff relink and replacement fields belong to
`auth.invitation` only. A new board invitation after revocation or expiry is a new independent row.

```sql
CREATE TABLE auth.board_invitation (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    account_id uuid REFERENCES auth.account (id),
    email text NOT NULL CHECK (length(email) BETWEEN 3 AND 254 AND email = lower(email)),
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    clerk_invitation_id text,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','accepted','revoked','expired')),
    expires_at timestamptz NOT NULL,
    invited_by uuid NOT NULL REFERENCES auth.account (id),
    accepted_at timestamptz,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((status = 'accepted') = (account_id IS NOT NULL)),
    CHECK ((status = 'accepted') = (accepted_at IS NOT NULL))
);
CREATE UNIQUE INDEX board_invitation_one_pending
    ON auth.board_invitation (foundation_id, email) WHERE status = 'pending';
CREATE INDEX board_invitation_listing ON auth.board_invitation (foundation_id, created_at DESC, id);
CREATE INDEX board_invitation_expiry ON auth.board_invitation (expires_at) WHERE status = 'pending';
ALTER TABLE auth.board_invitation ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth.board_invitation FORCE ROW LEVEL SECURITY;
CREATE POLICY board_invitation_console ON auth.board_invitation TO cendekia_console
    USING (tenancy.console_scope()) WITH CHECK (tenancy.console_scope());
CREATE POLICY board_invitation_token_read ON auth.board_invitation FOR SELECT TO cendekia_app
    USING (token_hash = auth.current_token_hash());
CREATE POLICY board_invitation_token_update ON auth.board_invitation FOR UPDATE TO cendekia_app
    USING (token_hash = auth.current_token_hash()) WITH CHECK (token_hash = auth.current_token_hash());
GRANT SELECT, INSERT, UPDATE ON auth.board_invitation TO cendekia_console;
GRANT SELECT ON auth.board_invitation TO cendekia_app;
GRANT UPDATE (account_id, status, accepted_at, version) ON auth.board_invitation TO cendekia_app;
```

Migration plan: `auth` has no tables today, so this is additive. The kernel subject change ships with
[spec 0005](0005-roles-and-permissions.md)'s membership migration (subject text → `account_id uuid`) in the same
release; neither table holds production data yet.

## Behaviour

Invitation lifecycle:

```mermaid
stateDiagram-v2
    [*] --> pending: createInvitation / resendInvitation (new row)
    pending --> accepted: acceptInvitation (email matches, unexpired)
    pending --> revoked: revokeInvitation / resendInvitation (old row)
    pending --> expired: nightly reconcile step after expiresAt
    expired --> revoked: resendInvitation (old row)
    accepted --> [*]
    revoked --> [*]
```

Acceptance flow:

1. The email link is the Clerk invitation URL; Clerk redirects to
   `{webOrigin}/undangan?token={token}` with its ticket. When the email was already a Clerk user, the link is
   `{webOrigin}/undangan?token={token}` and the page asks the person to sign in.
2. The page calls `inspectInvitation`; on `pending` it shows the Clerk sign-up (ticket) or sign-in; otherwise UX-002.
3. With a session, the page calls `acceptInvitation`. The use case, in order: hash the token; read the invitation by
   hash; check status and expiry against `value.Clock`; fetch the Clerk primary verified email (adapter) and compare;
   then in one transaction scoped to the invitation's unit: insert the account (or, for a relink, update its
   `clerk_user_id`), call `access.GrantFromInvitation`, mark the invitation accepted, write the audit entry and the
   outbox event. A relink also enqueues the old Clerk user's ban through `auth.account_relinked` handling inside `auth`.

Request path (auth middleware, after JWT verification):

1. Look up the account by Clerk user ID through a cache of 60 seconds per Clerk user per instance; a write request
   (any method other than GET and HEAD) bypasses the cache, like `tenancy.WithFresh`.
2. No account → only `AllowUnlinked` operations pass. Deactivated → `account-deactivated`.
3. `access.RequiresMFA` (cached with the account) and `fva[1] = -1` → `mfa-required`, except `getMyAccount`.
4. Set the subject to the AccountID; the tenancy middleware then resolves the unit.

Jobs:

- `auth.expire_invitations`: a registered step of 0002's `reconcile` job (00:30 Asia/Jakarta), one run per unit in
  that unit's scope; marks expired invitations (FR-011) and revokes any Clerk invitation still open. Board invitations expire in
  the same run on the console pool.
- Clerk ban and unban: handlers of `auth.account_deactivated` and `auth.account_reactivated` inside `auth`, with
  `event.Once` and retries every minute for 24 hours, then an alert. Cendekia refuses the account within 60 seconds
  whether or not Clerk has answered (NFR-002).

## Threat model

Assets: staff accounts that move money (treasurer, teller) or read children's data; invitation links; the
Clerk ↔ account mapping; the ability to cut off a former staff member.

| Abuse case                                                                                                   | Control                                                                                                                                                               |
| ------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A forwarded or leaked invitation link is used by someone else                                                | Clerk ticket is single-use; Cendekia token single-use (BR-002); acceptance requires the Clerk primary verified email to equal the invitation's (FR-008); 7-day expiry |
| An operator accepts an invitation in a teacher's name to act as them                                         | The link is never shown in the app (BR-006); email match (FR-008); audit of invitation and acceptance                                                                 |
| Token guessing on the public inspect operation                                                               | 256-bit token, hashed lookup, rate limit (NFR-005), no response difference beyond `invitation-not-found`                                                              |
| Token leaks through logs                                                                                     | Token only in request bodies, never paths or queries to the API; the web page strips it from the address bar (UX-001)                                                 |
| A dismissed treasurer keeps using a session                                                                  | Deactivation refuses within 60 s (NFR-002), writes re-check without cache, Clerk ban ends sessions (FR-018)                                                           |
| Stolen session of a treasurer or operator without a second factor                                            | MFA enforced for those roles (FR-016), checked on every request from the token's `fva` claim                                                                          |
| An operator of unit A locks out the treasurer of unit B                                                      | Account operations need a membership of the target in the caller's current unit (FR-023); every deactivation audited; reactivation by B's operator                    |
| An operator deactivates or resets their own account to cover tracks, or the last operator locks the unit out | `self-account-action` (FR-022); `last-operator` (spec 0005 BR-006)                                                                                                    |
| Clerk user IDs spread into other modules and lock in the vendor                                              | BR-004; only `auth.account` stores them; events and contracts carry AccountID                                                                                         |
| Clerk outage during invite or accept leaves half-created state                                               | Clerk calls happen before commit; a failure returns 503 and rolls back; a stray Clerk invitation expires in 7 days and is revoked by the nightly job                  |

## Acceptance Criteria

### AC-001: C1 happy path: an operator invites a treasurer

Covers: FR-001, FR-025, NFR-001
Shows: UX-008
Given an operator of the MTs and a staff record without an account, when the operator creates an invitation with
role `treasurer`, then the response is 201 with status `pending` and `expiresAt` exactly 168 hours after creation,
one Clerk invitation exists with `notify: false`, one `auth.invitation` email message is queued for the address,
and `auth.invitation_sent` is in the outbox.

### AC-002: C2 validation: invalid invitation input is refused

Covers: FR-001
Given an operator, when they send an email without `@`, an empty role list, or the role `foundation_board`, then the
response is 422 `validation-failed` with the field location, the email value is not echoed, and nothing is stored.

### AC-003: C2 validation: a staff record with an account or a pending invitation is refused

Covers: FR-002, FR-003
Given a staff record that has an account, when an invitation is created for it, then the response is 409
`account-exists`; given a staff record with a pending invitation in this unit, then a second one gets 409
`invitation-pending`.

### AC-004: C3 permission: a homeroom teacher cannot invite or resend

Covers: FR-001, FR-004
Given a homeroom teacher of the MTs, when they call `createInvitation` or `resendInvitation`, then the response is
403 `forbidden` and the staff list shows no invite or resend action to them.

### AC-005: C1 happy path: resend stops the old link

Covers: FR-004, FR-024
Given a pending invitation, when the principal resends it, then the old invitation is `revoked`, its Clerk invitation
is revoked, a new pending invitation with a new token and a new 7-day expiry exists with `replacesId` set, and both
changes are audited; inspecting the old token returns status `revoked`.

### AC-006: C1 happy path: accepting creates one account with the invited roles

Covers: FR-007, FR-017, FR-025
Shows: UX-001
Given a pending invitation to `guru@example.com` for the MTs as `treasurer`, when that person signs up with Google
using `guru@example.com` and the page calls `acceptInvitation`, then one account of kind `staff` linked to the staff
record exists, `access` holds a writing membership with role `treasurer` in the MTs, the invitation is `accepted`,
`auth.invitation_accepted` is in the outbox, and the token is gone from the address bar.

### AC-007: C2 validation: expired, revoked and used links are refused with a way forward

Covers: FR-009, NFR-001
Shows: UX-002
Given invitations that expired 1 second ago, were revoked, or were accepted by another Clerk user, when each is
accepted, then the responses are 409 `invitation-expired`, `invitation-revoked` and `invitation-used`, no account or
membership is created, and the page shows "Tautan undangan ini sudah tidak berlaku" with the ask-the-operator text.

### AC-008: C3 permission: a different email cannot accept

Covers: FR-008, BR-006
Shows: UX-003
Given a pending invitation to `guru@example.com`, when a Clerk user whose primary verified email is
`lain@example.com` accepts it, then the response is 403 `invitation-email-mismatch`, nothing is created, and the
invitation stays `pending`.

### AC-009: C5 concurrency: accepting twice creates one account

Covers: FR-010, BR-002, BR-003
Given a pending invitation, when the same Clerk user sends `acceptInvitation` twice in parallel with different
Idempotency-Keys, then both responses are 200 with the same account ID, and exactly one account and one membership
exist.

### AC-010: C2 validation: inspect reveals only the preview

Covers: FR-006, BR-001
Given a pending invitation, when the token is inspected without a session, then the response holds unit name, role
labels, masked email `g***@example.com`, expiry and status only; a random 43-character token returns 404
`invitation-not-found`; the database holds only the token's SHA-256 hash.

### AC-011: C7 audit: invitation and account events are audited

Covers: FR-011, FR-024
Given invitations and accounts in the MTs, when an invitation is created, resent, revoked, accepted, and another
passes its expiry and the nightly `auth.expire_invitations` step runs, and an account is deactivated, reactivated and reset, then each action has
one audit entry with actor (or `system` for the job), role, unit, source and old → new status.

### AC-012: C3 permission: a deactivated account loses access within one minute

Covers: FR-015, FR-018, NFR-002, BR-007
Shows: UX-005
Given a treasurer with a warm account cache on two API instances, when the operator deactivates the account at T,
then every read request of that treasurer after T+60 s and every write after T gets 403 `account-deactivated`, the
Clerk user is banned (Clerk sessions revoked), the memberships still exist, and the web app signs the person out.

### AC-013: C1 happy path: reactivation restores access

Covers: FR-019
Given a deactivated account, when the operator reactivates it, then the status is `active`, the Clerk ban is lifted,
and the person signs in with their remaining memberships.

### AC-014: C3 permission: MFA is enforced for treasurer and operator

Covers: FR-016, BR-005
Shows: UX-004
Given an account with role `treasurer` whose session token has `fva` `[3, -1]`, when it calls `getSavingsAccount`,
then the response is 403 `mfa-required`, `getMyAccount` returns `mfa.required: true, verified: false`, and the web
shows only the MFA enrolment step; given the same account with `fva` `[3, 0]`, the call succeeds; given a homeroom
teacher with `[3, -1]`, the call succeeds.

### AC-015: C3 permission: an unlinked Clerk user reaches only invitation operations

Covers: FR-013, FR-014, BR-004
Given a Clerk user with no account, when it calls `listStudents`, then the response is 403 `account-not-linked`;
`getMyAccount` returns `linked: false`; `acceptInvitation` is reachable; given any signed-in account, the subject seen
by the tenancy middleware is the AccountID, never the Clerk user ID.

### AC-016: C1 happy path: reset sign-in ends sessions and second factors

Covers: FR-020
Given an operator whose phone with the authenticator app was lost, when the principal resets the operator's sign-in,
then every Clerk session of that account is revoked, the second factor is removed, and the next sign-in requires MFA
enrolment.

### AC-017: C1 happy path: relink to a new email keeps the account

Covers: FR-021
Given a teacher who lost access to their email, when the operator resets the sign-in with `newEmail`, then a relink
invitation is sent to the new address; when it is accepted, the account ID, staff link and memberships stay the same,
`clerk_user_id` points to the new Clerk user, and the old Clerk user is banned.

### AC-018: C3 permission: no action on one's own account

Covers: FR-022
Given an operator, when they deactivate, reactivate or reset their own account, then the response is 422
`self-account-action` and nothing changes.

### AC-019: C4 tenancy: accounts of another unit are not found

Covers: FR-023
Given an operator of the TK and a treasurer whose only membership is in the MTs, when the operator calls
`getAccount`, `deactivateAccount` or `resetAccountSignIn` on that account with `X-Unit-ID` of the TK, then each
response is 404 `not-found`, and `listAccounts` in the TK does not contain it; the same request with a forged
`X-Unit-ID` of the MTs gets 403 from the tenancy middleware.

### AC-020: C4 tenancy: invitations of another unit are invisible

Covers: FR-001, FR-005
Given a pending invitation in the MTs, when an operator of the TK lists invitations or revokes that invitation ID,
then the list does not contain it and the revoke returns 404 `not-found`.

### AC-021: C1 happy path: console staff invite a foundation board member

Covers: FR-012
Given console staff and the Pilot foundation with three units, when they create a board invitation and the invitee
accepts it, then a `board` account exists with read-only `foundation_board` memberships in all three units, and a
board invitation created by a principal is refused with 403 `forbidden`.

### AC-022: C12 usability: sign-in works on a small phone with a screen reader

Covers: NFR-004, FR-017
Shows: UX-006, UX-007
Given a 360 × 640 viewport and a screen reader, when a staff member opens an invitation, signs up with an email code,
and an operator later deactivates an account from the staff list, then every control is reachable by keyboard and
announced with its label, no content needs horizontal scrolling, and an automated WCAG 2.2 AA check reports no violation.

### AC-023: C10 weak network: an interrupted acceptance can be retried

Covers: FR-010, NFR-003
Given acceptance whose response is lost, when the page retries with the same Idempotency-Key, then the response is
the first response with `Idempotent-Replayed: true`; and on a warm cache, 100 reads by one account cause at most one
account query per instance per minute.

### AC-024: C2 validation: inspect and accept are rate limited

Covers: NFR-005
Given the limit set by the open question, when one IP address sends one request more than the limit within a minute
to `inspectInvitation`, then that request gets 429 `rate-limited` with `Retry-After`.

### AC-025: C1 happy path: sessions follow the configured lifetime

Covers: NFR-006
Given the session lifetime and inactivity timeout set by the open question in each environment's Clerk instance,
when a session is idle past the timeout, then the next request returns 401 and the web shows the sign-in page.

### AC-026: C5 retries: a Clerk outage leaves nothing half-made

Covers: FR-001, FR-007
Given the Clerk Backend API times out, when an operator creates an invitation or a person accepts one, then the
response is 503 `identity-provider-unavailable`, no row, email message or event is committed, and a retry after
Clerk recovers succeeds.

## Stories

| Story    | Title                                                                                                                                     | Delivers                                                                  | Depends on                 | Release | Size |
| -------- | ----------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------- | -------------------------- | ------- | ---- |
| ST-02.0  | Contract: auth operations as 501 stubs, kernel `Public`/`AllowUnlinked` flags                                                             | Contract                                                                  | 0005 ST-04.0               | v0.1.0  | S    |
| ST-02.1  | Backend: invitation create, inspect, accept, with Clerk adapter                                                                           | AC-001–AC-003, AC-006–AC-010, AC-020, AC-026                              | ST-02.0, ST-02.3           | v0.1.0  | L    |
| ST-02.2  | Backend: resend, revoke and reset sign-in, relink                                                                                         | AC-004, AC-005, AC-016, AC-017                                            | ST-02.1                    | v0.1.0  | M    |
| ST-02.3  | Backend: auth middleware with AccountID subject, cache, MFA and deactivation checks                                                       | AC-012 (API part), AC-014, AC-015, AC-023                                 | ST-02.0, 0005 ST-04.4      | v0.1.0  | M    |
| ST-02.4  | Backend: deactivate, reactivate, account lists, Clerk ban handlers                                                                        | AC-012, AC-013, AC-018, AC-019                                            | ST-02.3                    | v0.1.0  | M    |
| ST-02.5  | Backend: expiry job and audit entries for every auth action                                                                               | AC-011                                                                    | ST-02.1, 0009 audit writer | v0.1.0  | S    |
| ST-02.6  | Backend: console board invitations                                                                                                        | AC-021                                                                    | ST-02.1, 0002 console pool | v0.1.0  | S    |
| ST-02.7  | Ops: Clerk instances (Invite-only, Google and email code, MFA with TOTP and backup codes, no passwords, session lifetime) per environment | AC-025                                                                    | —                          | v0.1.0  | S    |
| ST-02.8  | Web: invitation page, sign-in, MFA step, deactivated state                                                                                | AC-006 (UI), AC-007 (UI), AC-008 (UI), AC-014 (UI), AC-022, UX-001–UX-005 | ST-02.0                    | v0.1.0  | M    |
| ST-02.9  | Web: staff sign-in states and account actions on the staff list                                                                           | AC-004 (UI), AC-022, UX-006, UX-007                                       | ST-02.0, 0007 staff list   | v0.1.0  | M    |
| ST-02.10 | Backend: invitation email template through `notify.Enqueue`                                                                               | AC-001 (email), UX-008                                                    | ST-02.1, 0015 ST-17.1      | v0.1.0  | S    |
| ST-02.11 | Backend: rate limits on inspect and accept                                                                                                | AC-024                                                                    | ST-02.1                    | v0.1.0  | S    |
| ST-02.12 | Web: console board invitation screen (apps/frontend/admin)                                                                                | AC-021 (UI)                                                               | ST-02.0                    | v0.1.0  | S    |

## Rollout

- No feature flag: sign-in is the gate to everything. Deployed environments already refuse to start without
  `CLERK_SECRET_KEY` (ADR 0008); each environment has its own Clerk instance (ADR 0011) configured by ST-02.7.
- Local: an empty `CLERK_SECRET_KEY` keeps the local subject (seeded account), as today.
- Order: ST-02.3 with 0005's membership migration first (the subject change), then invitations.
- Pilot onboarding: console staff create board invitations; operators are invited by console staff acting under a
  support grant, or the first operator per unit is created by the onboarding job of
  [spec 0016](0016-pilot-onboarding-and-proof.md); every later staff member is invited by their operator.
- Roll back: revert the release; accounts and invitations stay (additive tables).

## Open Questions

- [NON-BLOCKING] OQ-1: Phone sign-in for staff without email (0002/R1 says "email or phone"). Default assumed: email and
  Google only for the Pilot; price Clerk SMS before v0.3.0.
- [NON-BLOCKING] OQ-2: Rate limits for `inspectInvitation` and `acceptInvitation` (NFR-005). Default assumed: 10 requests
  per minute per IP address and per Clerk user.
- [NON-BLOCKING] OQ-3: Clerk session lifetime and inactivity timeout (NFR-006). Default assumed: 7 days maximum, 12 hours
  idle.
- [NON-BLOCKING] OQ-4: Should `principal` also require MFA, since the principal approves corrections and purposes?
  Default assumed: no for the Pilot (BR-005 as written); revisit after the first month.
- [NON-BLOCKING] OQ-5: Who invites each unit's first operator at the Pilot? Default assumed: console staff under a
  support grant ([spec 0005](0005-roles-and-permissions.md)), recorded in the onboarding runbook.
- [NON-BLOCKING] OQ-6: A person who works for two foundations (BR-003). Default assumed: refused with
  `account-in-other-foundation`; console staff decide case by case.

- [NON-BLOCKING] Release v0.3.0, for 0017. The provisional identity and first operator contracts are built with spec 0017.
- [NON-BLOCKING] Release v0.4.0, for 0019. The verified fee guardian identity contracts are built with spec 0019, on the guardian sessions of 0025.
- [NON-BLOCKING] Release v0.4.0, for 0020. The collection guardian identity reuse contracts are built with spec 0020, on the guardian sessions of 0025.
- [NON-BLOCKING] Release v0.3.0, for 0021. The exit step-up proof contracts are built with spec 0021.
- [NON-BLOCKING] Release v0.4.0, for 0024. The purpose-limited admission subject contracts are built with spec 0024.
- [NON-BLOCKING] Release v0.4.0, for 0025. The guardian account and mobile authentication contracts are built with spec 0025.

## Changes

- 2026-12-05: first draft from roadmap EP-02 (ST-02.1, ST-02.2) and spec 0002 R1 and R4.

- 5 December 2026: aligned with specs 0005, 0007, 0015 and 0016 (implicit permissions, route markers, staff lookup and invitation notices).

- 5 December 2026: declared full data layouts (board invitation columns, token policies and staff-only relink).

- 6 December 2026: declared contracts requested by later specs (0017, 0019, 0020, 0021, 0024, 0025).

- 2026-12-07: ADR 0020 Depends on: Depends on lists only 0002; 0004, 0005, 0007, 0009 and 0015 moved to Integrates with (their stories still name the 0005 stories they need).
- 2026-12-07: ADR 0020 Email in v0.1.0: the invitation email uses the v0.1.0 transactional email of 0015 (ST-02.10 depends on 0015 ST-17.1).
- 2026-12-07: ADR 0020 Scheduler jobs: invitation expiry is a step of 0002's `reconcile` job plus a check on read (FR-011, Behaviour).
- 2026-12-07: ADR 0020 Event payloads: event payloads in snake_case.
- 2026-12-07: Summary for approval, numbered open questions and the stories' Release column added.
- 2026-12-07: the guardian identity contracts for 0019 and 0020 move to v0.4.0 with the guardian sessions of 0025 (ADR 0020 Review fixes).

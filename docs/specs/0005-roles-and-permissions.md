# 0005. Roles and permissions

Status: Approved by Fariz, 2026-12-19
Owner: Fariz
Lane: 3
Release: v0.1.0
Epics: EP-04
Modules: access, kernel/tenancy, kernel/app (permission middleware), apps/frontend/web
Depends on: 0003 (AccountID subject), 0004 (units, foundation scope), 0007 (staff, class groups, homeroom assignments), 0009 (audit)
Updated: 2026-12-05

## Objective

Each staff member of a Pilot unit can do exactly what their job needs and nothing else: a homeroom teacher reaches
only their own class, a teller only the desk, a treasurer the money but not the approvals, a principal the approvals
but never their own requests, and the foundation board reads every unit without writing. Every operation in every
Pilot spec declares one permission from the catalogue below, and the server refuses to start if one does not.
Success: the generated role × operation test passes for every operation of specs 0001–0016, and the menus show no
action a role cannot perform.

## Evidence and assumptions

- Evidence: `access` owns roles, permissions and relationships and today provides the kernel's `tenancy.Resolver`
  from a `membership(unit_id, subject, read_only)` table with a tenant policy and a self policy, cached one minute per
  subject and unit, re-asked on every write (`apps/backend/modules/access`, [ADR 0006](../adrs/0006-postgres-multi-tenancy.md)).
- Evidence: authorisation is decided in `access`, never in the identity provider's metadata ([ADR 0008](../adrs/0008-clerk-identity-only.md)).
- Evidence: from this release the request subject is the `AccountID`, not the identity provider's user ID ([spec 0003](0003-identity-and-sign-in.md)).
- Evidence: roster owns homeroom assignments with effective dates and publishes `roster.homeroom_assigned`; people publishes `people.staff_assignment_ended` for access to end role grants ([spec 0007](0007-school-structure-and-people.md)).
- Evidence: spec 0012 already uses `same-person-refused` (422) for a holder counting their own handover.
- Assumption: built-in roles are enough for the Pilot; no school asks for custom roles before v0.3.0. If wrong: a role table replaces the code-defined matrix without changing any operation's permission.
- Assumption: in a small unit one person may hold several roles (a TK teacher who is also teller and treasurer). If wrong: role combinations can be forbidden later; separation is enforced per record instead (BR-004).

## Non-Goals

- Custom roles and per-school permission editing (after v0.3.0).
- Guardian and student sign-in: the guardian account relation supports the scoped fee and collection grants from v0.3.0 and the mobile active role from v0.4.0. During the Pilot guardians approve at the teller desk with a PIN ([spec 0007](0007-school-structure-and-people.md)).
- Identity, invitations, MFA enforcement in the request path ([spec 0003](0003-identity-and-sign-in.md)).
- Recording homeroom assignments and guardian links ([spec 0007](0007-school-structure-and-people.md)); this spec only reads them.
- Board scopes narrower than "every unit of the foundation" (v0.7.0, EP-51).

## Requirements

### Roles and the catalogue

- FR-001: The system shall provide the built-in roles `operator`, `treasurer`, `teller`, `homeroom_teacher`, `teacher`, `principal`, `foundation_board`, `guardian` and `console_staff` with the permissions of the role × permission matrix in this spec. (was 0002/R2)
- FR-002: When the API starts, the system shall refuse to start if any registered operation declares no permission, a permission missing from the catalogue, or a console permission on a non-console route.
- FR-003: When a request reaches an operation, the system shall refuse it with `forbidden` before the handler runs unless one of the caller's roles in the request's scope holds the operation's permission.
- FR-004: When a permission is held only with a relation, the system shall allow a record only if the relation holds for it on the request's school day, and answer `not-found` for any other record.
- FR-005: When a use case lists records under a relation-limited permission, the system shall return only the records the relation allows.
- FR-006: When a signed-in member asks for their access in the current unit, the system shall return their roles, whether the membership is read-only, and each permission they hold with its relation (`all` or `own`). (roadmap ST-04.1 C3)

### Relations

- FR-007: When a homeroom teacher acts under an `own`-class permission, the system shall allow the class groups they lead on that day according to roster, the students enrolled in those class groups that day, and those students' guardians. (was 0002/R3)
- FR-008: When roster publishes `roster.homeroom_assigned`, the system shall move the relation on the assignment's effective date and drop cached answers for both teachers. (roadmap ST-04.2 C4)
- FR-009: When a teller or homeroom teacher acts under an `own`-custody permission, the system shall allow only records whose holder or creator is their own staff record.
- FR-010: When a guardian account acts under a released guardian grant with an `own`-child permission, the system shall allow only students linked to that guardian in people, in the verified current unit of the same foundation. (was 0001/R16)

### Memberships

- FR-011: When an operator or principal grants roles to an existing staff account of the same foundation in the current unit, the system shall create a writing membership with those roles.
- FR-012: When an operator or principal changes or revokes a membership with its current version, the system shall apply it, and the change shall take effect on reads within 60 seconds and on writes at once.
- FR-013: If the caller grants a role they may not grant, then the system shall refuse with `role-not-grantable`; an operator grants `operator`, `treasurer`, `teller`, `homeroom_teacher` and `teacher`; a principal grants those and `principal`; `foundation_board` and `console_staff` are never granted through memberships.
- FR-014: If a caller changes or revokes their own membership, then the system shall refuse with `same-person-refused`.
- FR-015: If a change would leave a unit with no active operator, then the system shall refuse it with `last-operator`.
- FR-016: When an invitation is accepted, the system shall create the membership with the invitation's roles in the invitation's unit in the acceptance transaction ([spec 0003](0003-identity-and-sign-in.md) FR-007).
- FR-017: When a board account is granted a foundation, the system shall create read-only `foundation_board` memberships in every unit of that foundation, and when `org.unit_created` arrives for that foundation, in the new unit too.
- FR-018: When `people.staff_assignment_ended` is consumed for a unit, the system shall revoke the staff member's membership in that unit on the assignment's end date.
- FR-019: When the tenancy middleware resolves a unit, the system shall return a writing scope for a member holding any role with a write permission, a read-only scope for a member whose roles are all read-only, and refuse others. (was 0002/R3)
- FR-020: When the kernel resolves `X-Foundation-ID`, the system shall return a read-only scope over the caller's member units in that foundation.

### Support access

- FR-021: When a principal grants Cendekia support access to the current unit for 1 to 72 hours with a reason and an access level `read` or `write`, the system shall let console staff act in that unit with the support permissions of that level until the grant expires or is revoked. (roadmap ST-08.3 C3, ST-10.4 C3)
- FR-022: When console staff create an onboarding grant for a unit that has no operator or principal membership yet, the system shall create a `write` support grant of at most 14 days; if the unit has one, then the system shall refuse with `unit-has-staff`.
- FR-023: If console staff call a tenant operation without an active grant for that unit, then the system shall refuse with 403 from the tenancy middleware.

### Separation of duties

- FR-024: If the account approving, counting, resolving or presenting for approval a record is the account that requested, recorded or holds it, then the system shall refuse with `same-person-refused`. (roadmap ST-04.3 C1)
- FR-025: When a refusal for permission, relation or separation of duties happens on a write, the system shall record an audit entry of the attempt with actor, role, unit, permission and target. (roadmap ST-04.3 C7)
- FR-026: When a membership, role, board grant or support grant is created, changed, revoked or expires, the system shall record an audit entry with old → new values in the same transaction. (roadmap ST-04.1 C7, ST-04.2 C7)

### Menus

- FR-027: When the web app renders navigation and actions, the system shall show only entries whose permission the caller holds in the current unit. (roadmap ST-04.1 C3)

## Business Rules

- BR-001: Every operation declares exactly one permission named `module.resource.action`; reads use `read` or `list`, writes use the verb.
- BR-002: Permissions belong to roles, roles to memberships, memberships to one account in one unit; nothing grants a permission directly to an account.
- BR-003: A read-only membership never writes, whatever its roles hold; the board's memberships are always read-only.
- BR-004: Separation of duties is checked per record, not by forbidding role combinations: the maker of a record is never its checker.
- BR-005: A record outside the caller's relation is `not-found`, never `forbidden`, so its existence is not revealed.
- BR-006: Every unit with any membership keeps at least one active operator.
- BR-007: Console staff have no tenant permission except through an active support grant; support grants never include finance writes or approvals.
- BR-008: Memberships are revoked, not deleted; revoked memberships stay readable for audit.
- BR-009: The roles that require a second factor are `treasurer`, `operator` and `console_staff`. (was 0002/R1)
- BR-010: The catalogue in this spec is the seed list: an operation of specs 0001–0016 uses a permission named here; a spec that needs a new one adds it here in the same change.

## Quality Requirements

- NFR-001: Role change delay: a revoked or changed membership takes effect on reads within 60 seconds and on writes immediately (set by: ADR 0006).
- NFR-002: Permission check cost: at most one membership query per account and unit per 60 seconds per API instance, and no query per request for the role check on a warm cache (set by: ADR 0006 cache pattern).
- NFR-003: Coverage: 100% of operations × 8 login roles have a generated allow or deny test (set by: roadmap ST-04.1 C3).
- NFR-004: Support grant length: 1 to 72 hours; onboarding grant at most 14 days (threshold: unset for both; proposed values used).

## User Experience

- UX-001: "Pengguna dan peran" page (operator, principal): list of members with name, roles as chips, "Hanya lihat" for read-only, account state; actions Ubah peran, Cabut akses; the caller's own row has no actions.
- UX-002: Role picker shows only grantable roles, each with one line on what it can do ("Bendahara: mengelola kas, setoran ke bank, tutup kas harian").
- UX-003: "Akses dukungan Cendekia" (principal): active grant with remaining time, a form with access level (Hanya lihat / Bisa mengubah), duration 1–72 jam and reason, and Cabut.
- UX-004: Hidden, not disabled: a menu entry or button the role lacks is not rendered; a relation-limited list states its scope ("Kelas 7A").
- UX-005: A `same-person-refused` answer shows "Persetujuan harus oleh orang lain" and names the role that can approve.

## Role × permission matrix

Legend: **Y** all records of the unit; **own** with the relation in the last column; **—** no; **sR** console staff
under an active read or write support grant; **sW** console staff under an active write grant only; **C** console
operation (console staff only, no unit). `foundation_board` holds its cells only as reads (BR-003). `guardian` holds no Pilot permission. Later grants activate at the release shown in the later-release matrix. Implicit permissions (every signed-in account, checked by the owning module):
`auth.me.read`, `auth.invitation.inspect`, `auth.invitation.accept`, `org.me.read`, `org.level.read`,
`access.me.read`. The public webhook uses `notify.provider_event.receive` without a user session. Inbox permissions require staff membership and apply to the caller’s own items.

Editing a guardian link under `people.guardian_link.update` does not authorise attestation or revocation of legal
authority. Those fields require a unit operator acting for the school (0007/FR-072), even during granted support access.

Relations: **class** = FR-007; **custody** = FR-009 (own holder or creator); **holder-not** = allowed except on a
record the caller holds or made (FR-024).

| Permission                            | Spec | op  | tre | tel | hrt | tch | pri | brd | con | Relation and notes                                              |
| ------------------------------------- | ---- | --- | --- | --- | --- | --- | --- | --- | --- | --------------------------------------------------------------- |
| `auth.invitation.read`                | 0003 | Y   | —   | —   | —   | —   | Y   | —   | sW  |                                                                 |
| `auth.invitation.create`              | 0003 | Y   | —   | —   | —   | —   | Y   | —   | sW  | onboarding: first operator                                      |
| `auth.invitation.resend`              | 0003 | Y   | —   | —   | —   | —   | Y   | —   | sW  |                                                                 |
| `auth.invitation.revoke`              | 0003 | Y   | —   | —   | —   | —   | Y   | —   | sW  |                                                                 |
| `auth.account.read`                   | 0003 | Y   | —   | —   | —   | —   | Y   | —   | sR  |                                                                 |
| `auth.account.deactivate`             | 0003 | Y   | —   | —   | —   | —   | Y   | —   | —   | not own account                                                 |
| `auth.account.reactivate`             | 0003 | Y   | —   | —   | —   | —   | Y   | —   | —   | not own account                                                 |
| `auth.account.reset`                  | 0003 | Y   | —   | —   | —   | —   | Y   | —   | —   | not own account                                                 |
| `auth.board_invitation.read`          | 0003 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `auth.board_invitation.create`        | 0003 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `auth.board_invitation.revoke`        | 0003 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `auth.me.read`                        | 0003 | —   | —   | —   | —   | —   | —   | —   | —   | implicit for authenticated callers as defined by 0003           |
| `auth.invitation.accept`              | 0003 | —   | —   | —   | —   | —   | —   | —   | —   | implicit with a session and valid invitation                    |
| `auth.invitation.inspect`             | 0003 | —   | —   | —   | —   | —   | —   | —   | —   | public with a valid invitation token                            |
| `auth.invitation.expire`              | 0003 | —   | —   | —   | —   | —   | —   | —   | —   | system job only                                                 |
| `org.unit.read`                       | 0004 | Y   | Y   | Y   | Y   | Y   | Y   | Y   | sR  |                                                                 |
| `org.unit.update`                     | 0004 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `org.official.read`                   | 0004 | Y   | Y   | Y   | Y   | Y   | Y   | Y   | sR  |                                                                 |
| `org.official.create`                 | 0004 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `org.official.update`                 | 0004 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `org.official.cancel`                 | 0004 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `org.foundation_unit.read`            | 0004 | Y   | Y   | Y   | Y   | Y   | Y   | Y   | —   | foundation scope                                                |
| `org.foundation.read`                 | 0004 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `org.foundation.create`               | 0004 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `org.foundation.update`               | 0004 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `org.institution.read`                | 0004 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `org.institution.create`              | 0004 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `org.institution.update`              | 0004 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `org.unit.list`                       | 0004 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `org.unit.create`                     | 0004 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `org.unit_identity.update`            | 0004 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `org.unit.move`                       | 0004 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `org.fee_authority.read`              | 0004 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `org.fee_authority.propose`           | 0004 | —   | —   | —   | —   | —   | —   | —   | C   | signed decree for one unit                                      |
| `org.fee_authority.decide`            | 0004 | —   | —   | —   | —   | —   | —   | —   | C   | approver differs from proposer                                  |
| `org.level.read`                      | 0004 | Y   | Y   | Y   | Y   | Y   | Y   | Y   | C   | every signed-in account, even without membership                |
| `org.me.read`                         | 0004 | Y   | Y   | Y   | Y   | Y   | Y   | Y   | C   | every signed-in account. Lists only own units                   |
| `document.upload.create`              | 0004 | Y   | —   | —   | —   | —   | —   | —   | sW  | per purpose, see 0004                                           |
| `access.role.read`                    | 0005 | Y   | —   | —   | —   | —   | Y   | —   | sR  |                                                                 |
| `access.membership.read`              | 0005 | Y   | —   | —   | —   | —   | Y   | Y   | sR  |                                                                 |
| `access.membership.create`            | 0005 | Y   | —   | —   | —   | —   | Y   | —   | —   | FR-013 grantable roles                                          |
| `access.membership.update`            | 0005 | Y   | —   | —   | —   | —   | Y   | —   | —   | not own (FR-014)                                                |
| `access.membership.revoke`            | 0005 | Y   | —   | —   | —   | —   | Y   | —   | —   | not own (FR-014)                                                |
| `access.me.read`                      | 0005 | —   | —   | —   | —   | —   | —   | —   | —   | implicit for the caller’s own access summary                    |
| `access.support_grant.read`           | 0005 | Y   | —   | —   | —   | —   | Y   | Y   | sR  |                                                                 |
| `access.support_grant.create`         | 0005 | —   | —   | —   | —   | —   | Y   | —   | —   |                                                                 |
| `access.support_grant.revoke`         | 0005 | Y   | —   | —   | —   | —   | Y   | —   | —   |                                                                 |
| `access.onboarding_grant.create`      | 0005 | —   | —   | —   | —   | —   | —   | —   | C   | FR-022                                                          |
| `access.onboarding.read`              | 0052 | —   | —   | —   | —   | —   | —   | —   | C   | FR-007                                                          |
| `access.board_member.read`            | 0005 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `access.board_member.revoke`          | 0005 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `entitlement.module.read`             | 0006 | Y   | Y   | Y   | Y   | Y   | Y   | Y   | sR  |                                                                 |
| `entitlement.quota.read`              | 0006 | Y   | —   | —   | —   | —   | Y   | Y   | sR  |                                                                 |
| `entitlement.unit_flag.read`          | 0006 | Y   | Y   | Y   | Y   | Y   | Y   | Y   | sR  |                                                                 |
| `entitlement.agreement.read`          | 0006 | Y   | —   | —   | —   | —   | Y   | Y   | C   |                                                                 |
| `entitlement.agreement.create`        | 0006 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `entitlement.agreement.update`        | 0006 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `entitlement.activation.read`         | 0006 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `entitlement.activation.create`       | 0006 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `entitlement.activation.update`       | 0006 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `entitlement.flag.read`               | 0006 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `entitlement.flag.update`             | 0006 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `roster.school_year.read`             | 0007 | Y   | Y   | Y   | Y   | Y   | Y   | Y   | sR  |                                                                 |
| `roster.school_year.create`           | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `roster.school_year.update`           | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `roster.school_year.activate`         | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `roster.school_event.read`            | 0007 | Y   | Y   | Y   | Y   | Y   | Y   | Y   | sR  |                                                                 |
| `roster.school_event.create`          | 0007 | Y   | —   | —   | —   | —   | Y   | —   | sW  |                                                                 |
| `roster.school_event.update`          | 0007 | Y   | —   | —   | —   | —   | Y   | —   | sW  |                                                                 |
| `roster.school_event.remove`          | 0007 | Y   | —   | —   | —   | —   | Y   | —   | sW  |                                                                 |
| `roster.grade_level.read`             | 0007 | Y   | Y   | Y   | Y   | Y   | Y   | Y   | sR  |                                                                 |
| `roster.grade_level.create`           | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `roster.grade_level.update`           | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `roster.grade_level.archive`          | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `roster.class_group.read`             | 0007 | Y   | Y   | Y   | own | —   | Y   | Y   | sR  | class                                                           |
| `roster.class_group.create`           | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `roster.class_group.update`           | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `roster.class_group.assign_homeroom`  | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `roster.class_group.archive`          | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `roster.enrolment.read`               | 0007 | Y   | Y   | Y   | own | —   | Y   | Y   | sR  | class                                                           |
| `roster.enrolment.create`             | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `roster.enrolment.move`               | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `roster.enrolment.cancel`             | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `people.student.list`                 | 0007 | Y   | Y   | Y   | —   | —   | Y   | Y   | sR  | homeroom lists via enrolments                                   |
| `people.student.read`                 | 0007 | Y   | Y   | Y   | own | —   | Y   | Y   | sR  | class                                                           |
| `people.student.reveal`               | 0007 | Y   | —   | —   | —   | —   | Y   | —   | —   | NIK; never board or console                                     |
| `people.student.create`               | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `people.student.update`               | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `people.student.transfer`             | 0007 | Y   | —   | —   | —   | —   | —   | —   | —   |                                                                 |
| `people.student.graduate`             | 0007 | Y   | —   | —   | —   | —   | —   | —   | —   |                                                                 |
| `people.student.withdraw`             | 0007 | Y   | —   | —   | —   | —   | —   | —   | —   |                                                                 |
| `people.student.reinstate`            | 0007 | —   | —   | —   | —   | —   | Y   | —   | —   |                                                                 |
| `people.transfer.read`                | 0007 | Y   | —   | —   | —   | —   | Y   | Y   | —   |                                                                 |
| `people.transfer.accept`              | 0007 | Y   | —   | —   | —   | —   | —   | —   | —   |                                                                 |
| `people.transfer.decline`             | 0007 | Y   | —   | —   | —   | —   | —   | —   | —   |                                                                 |
| `people.guardian.list`                | 0007 | Y   | Y   | —   | —   | —   | Y   | Y   | sR  |                                                                 |
| `people.guardian.read`                | 0007 | Y   | Y   | Y   | own | —   | Y   | Y   | sR  | class (guardians of own students)                               |
| `people.guardian.create`              | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `people.guardian.update`              | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `people.guardian.match`               | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `people.guardian.set_pin`             | 0007 | Y   | —   | —   | —   | —   | —   | —   | —   | in person only                                                  |
| `people.guardian.reset_pin`           | 0007 | Y   | —   | —   | —   | —   | Y   | —   | —   | in person only                                                  |
| `people.guardian_link.create`         | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `people.guardian_link.update`         | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `people.guardian_link.end`            | 0007 | Y   | —   | —   | —   | —   | —   | —   | —   |                                                                 |
| `people.staff.list`                   | 0007 | Y   | —   | —   | —   | —   | Y   | Y   | sR  |                                                                 |
| `people.staff.read`                   | 0007 | Y   | —   | —   | —   | —   | Y   | Y   | sR  |                                                                 |
| `people.staff.create`                 | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `people.staff.update`                 | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `people.staff.match`                  | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `people.staff_assignment.create`      | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `people.staff_assignment.update`      | 0007 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `people.staff_assignment.end`         | 0007 | Y   | —   | —   | —   | —   | —   | —   | —   |                                                                 |
| `importer.template.read`              | 0008 | Y   | —   | —   | —   | —   | —   | —   | sR  |                                                                 |
| `importer.import.create`              | 0008 | Y   | —   | —   | —   | —   | —   | —   | sW  | upload, validate, preview                                       |
| `importer.import.read`                | 0008 | Y   | —   | —   | —   | —   | Y   | —   | sR  |                                                                 |
| `importer.import.commit`              | 0008 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `importer.export.create`              | 0008 | Y   | Y   | —   | own | —   | Y   | Y   | —   | rows limited to what the role reads                             |
| `importer.export.read`                | 0008 | Y   | Y   | —   | own | —   | Y   | Y   | —   | own exports                                                     |
| `audit.entry.read`                    | 0009 | —   | —   | —   | —   | —   | Y   | Y   | sR  |                                                                 |
| `audit.entry.export`                  | 0009 | —   | —   | —   | —   | —   | Y   | —   | —   |                                                                 |
| `audit.sensitive_read.read`           | 0009 | —   | —   | —   | —   | —   | Y   | —   | —   |                                                                 |
| `audit.platform_entry.read`           | 0009 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `privacy.notice.read`                 | 0009 | Y   | Y   | Y   | Y   | Y   | Y   | Y   | sR  |                                                                 |
| `privacy.consent.read`                | 0009 | Y   | —   | —   | —   | —   | Y   | —   | —   |                                                                 |
| `privacy.consent.record`              | 0009 | Y   | —   | —   | —   | —   | Y   | —   | —   |                                                                 |
| `privacy.request.read`                | 0009 | Y   | —   | —   | —   | —   | Y   | —   | —   |                                                                 |
| `privacy.request.create`              | 0009 | Y   | —   | —   | —   | —   | Y   | —   | —   |                                                                 |
| `privacy.request.update`              | 0009 | Y   | —   | —   | —   | —   | Y   | —   | —   |                                                                 |
| `privacy.incident.manage`             | 0009 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `privacy.notice.manage`               | 0009 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `privacy.purpose.manage`              | 0009 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `privacy.request.refuse`              | 0009 | —   | —   | —   | —   | —   | Y   | —   | —   |                                                                 |
| `setting.policy.read`                 | 0010 | Y   | Y   | Y   | Y   | Y   | Y   | Y   | sR  |                                                                 |
| `setting.policy.propose`              | 0010 | Y   | —   | —   | —   | —   | Y   | —   | sW  | maker                                                           |
| `setting.policy.approve`              | 0010 | —   | —   | —   | —   | —   | Y   | —   | —   | holder-not (checker)                                            |
| `setting.numbering.read`              | 0010 | Y   | Y   | —   | —   | —   | Y   | —   | —   |                                                                 |
| `setting.numbering.update`            | 0010 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `setting.custom_field.read`           | 0010 | Y   | Y   | Y   | Y   | Y   | Y   | Y   | sR  |                                                                 |
| `setting.custom_field.create`         | 0010 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `setting.custom_field.update`         | 0010 | Y   | —   | —   | —   | —   | —   | —   | sW  |                                                                 |
| `finance.account.read`                | 0001 | —   | Y   | Y   | own | —   | Y   | Y   | sR  | class                                                           |
| `finance.account.update_status`       | 0001 | —   | Y   | —   | —   | —   | Y   | —   | —   | treasurer freezes or closes. Principal freezes or unfreezes.    |
| `finance.passbook.read`               | 0001 | —   | Y   | Y   | own | —   | Y   | —   | —   | class                                                           |
| `finance.card.read`                   | 0001 | —   | Y   | Y   | —   | —   | —   | —   | —   | QR scan                                                         |
| `finance.savings_card.block`          | 0001 | Y   | Y   | —   | —   | —   | —   | —   | —   |                                                                 |
| `finance.deposit.create`              | 0001 | —   | Y   | Y   | own | —   | —   | —   | —   | class (collective); teller any student                          |
| `finance.deposit.read`                | 0001 | —   | Y   | own | own | —   | Y   | Y   | sR  | tel: custody; hrt: class                                        |
| `finance.receipt.read`                | 0001 | —   | Y   | Y   | own | —   | Y   | —   | —   | class                                                           |
| `finance.regional_check.read`         | 0001 | —   | —   | —   | —   | —   | Y   | Y   | C   |                                                                 |
| `finance.regional_check.create`       | 0001 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `finance.reconciliation.read`         | 0011 | —   | Y   | —   | —   | —   | Y   | Y   | —   |                                                                 |
| `finance.reconciliation_run.read`     | 0011 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `finance.business_day.read`           | 0012 | Y   | Y   | Y   | Y   | —   | Y   | Y   | —   |                                                                 |
| `finance.custody.read`                | 0012 | —   | Y   | own | own | —   | Y   | Y   | —   | custody                                                         |
| `finance.bank_account.create`         | 0012 | —   | —   | —   | —   | —   | Y   | —   | —   |                                                                 |
| `finance.handover.create`             | 0012 | —   | Y   | own | own | —   | —   | —   | —   | custody                                                         |
| `finance.handover.read`               | 0012 | —   | Y   | own | own | —   | Y   | Y   | —   | custody                                                         |
| `finance.handover.count`              | 0012 | —   | Y   | —   | —   | —   | Y   | —   | —   | holder-not                                                      |
| `finance.handover.correct`            | 0012 | —   | —   | own | own | —   | —   | —   | —   | holder only                                                     |
| `finance.handover.resolve`            | 0012 | —   | Y   | —   | —   | —   | Y   | —   | —   | holder-not                                                      |
| `finance.handover.cancel`             | 0012 | —   | Y   | own | own | —   | —   | —   | —   | custody                                                         |
| `finance.cash_difference.read`        | 0012 | —   | Y   | own | own | —   | Y   | Y   | —   | custody                                                         |
| `finance.shortage.settle`             | 0012 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                 |
| `finance.cash_transfer.create`        | 0012 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                 |
| `finance.cash_transfer.read`          | 0012 | —   | Y   | —   | —   | —   | Y   | Y   | —   |                                                                 |
| `finance.day_close.create`            | 0012 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                 |
| `finance.day_close.lock`              | 0012 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                 |
| `finance.day_close.read`              | 0012 | —   | Y   | —   | —   | —   | Y   | Y   | —   |                                                                 |
| `finance.task.read`                   | 0012 | —   | Y   | —   | —   | —   | Y   | —   | —   | tasks the caller can act on                                     |
| `finance.purpose.read`                | 0013 | Y   | Y   | Y   | Y   | —   | Y   | Y   | —   |                                                                 |
| `finance.purpose.propose`             | 0013 | Y   | —   | —   | —   | —   | —   | —   | —   | maker; also proposes deactivation                               |
| `finance.purpose.approve`             | 0013 | —   | —   | —   | —   | —   | Y   | —   | —   | holder-not (checker)                                            |
| `finance.deduction.read`              | 0013 | —   | Y   | Y   | own | —   | Y   | Y   | —   | class                                                           |
| `finance.deduction.create`            | 0013 | —   | Y   | —   | —   | —   | —   | —   | —   | maker; one student or a class                                   |
| `finance.deduction.cancel`            | 0013 | —   | Y   | —   | —   | —   | Y   | —   | —   |                                                                 |
| `finance.withdrawal.read`             | 0013 | —   | Y   | Y   | own | —   | Y   | Y   | —   | Homeroom: own class                                             |
| `finance.withdrawal.create`           | 0013 | —   | Y   | Y   | —   | —   | —   | —   | —   | maker                                                           |
| `finance.withdrawal.approve`          | 0013 | —   | Y   | Y   | —   | —   | —   | —   | —   | desk permission. Guardian decides. Requester excluded           |
| `finance.correction.read`             | 0001 | —   | Y   | —   | own | —   | Y   | Y   | —   | Homeroom: own class                                             |
| `finance.correction.create`           | 0001 | —   | Y   | —   | own | —   | —   | —   | —   | maker. Homeroom: own class                                      |
| `finance.correction.approve`          | 0001 | —   | —   | —   | —   | —   | Y   | —   | —   | holder-not                                                      |
| `finance.report.read`                 | 0014 | —   | Y   | —   | own | —   | Y   | Y   | —   | class                                                           |
| `finance.report.export`               | 0014 | —   | Y   | —   | own | —   | Y   | —   | —   | class                                                           |
| `finance.foundation_report.read`      | 0014 | —   | —   | —   | —   | —   | —   | Y   | —   | foundation scope                                                |
| `finance.fraud_report.read`           | 0014 | —   | —   | —   | —   | —   | Y   | Y   | —   |                                                                 |
| `finance.account.create`              | 0001 | —   | Y   | —   | —   | —   | —   | —   | —   | manual account opening                                          |
| `finance.savings_card.create`         | 0001 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                 |
| `finance.deposit_suggestion.read`     | 0001 | —   | Y   | Y   | own | —   | —   | —   | —   | class                                                           |
| `finance.withdrawal.cancel`           | 0013 | —   | Y   | own | —   | —   | —   | —   | —   | Teller: own request                                             |
| `finance.deduction.approve`           | 0013 | —   | Y   | Y   | —   | —   | —   | —   | —   | desk permission. Guardian decides. Requester excluded           |
| `finance.purpose_payment.approve`     | 0013 | —   | —   | —   | —   | —   | Y   | —   | —   | holder-not                                                      |
| `finance.purpose_payment.create`      | 0013 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                 |
| `finance.purpose_payment.read`        | 0013 | —   | Y   | —   | —   | —   | Y   | Y   | —   |                                                                 |
| `finance.weekly_report.read`          | 0014 | —   | —   | —   | —   | —   | Y   | —   | —   |                                                                 |
| `finance.pilot_metrics.read`          | 0016 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `notify.provider_event.receive`       | 0015 | —   | —   | —   | —   | —   | —   | —   | —   | provider signature checked in ST-17.3                           |
| `notify.delivery.read`                | 0015 | Y   | —   | —   | —   | —   | Y   | —   | C   | bounces on staff records                                        |
| `notify.notification.read`            | 0015 | own | own | own | own | —   | own | own | —   | own items for staff                                             |
| `notify.notification.update`          | 0015 | own | own | own | own | —   | own | own | —   | own items for staff                                             |
| `notify.delivery.retry`               | 0015 | Y   | —   | —   | —   | —   | —   | —   | —   |                                                                 |
| `importer.school_copy.create`         | 0050 | —   | —   | —   | —   | —   | Y   | —   | —   | the whole school's own data, after a fresh proof of identity    |
| `importer.completeness.read`          | 0008 | Y   | —   | —   | —   | —   | Y   | Y   | —   | console accesses counts through 0016                            |
| `billing.activation_record.create`    | 0016 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `billing.activation_record.read`      | 0016 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `billing.client_report.create`        | 0016 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `billing.client_report.read`          | 0016 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `billing.client_report.update`        | 0016 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `billing.support_ticket.create`       | 0002 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `billing.support_ticket.read`         | 0002 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `billing.support_ticket.update`       | 0002 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `billing.plan.read`                   | 0032 | Y   | —   | —   | —   | —   | Y   | Y   | C   | Tenant plan reads and console plan list                         |
| `billing.subscription_invoice.read`   | 0051 | —   | Y   | —   | —   | —   | Y   | Y   | C   | A school sees an invoice only when it may read every unit on it |
| `billing.subscription_invoice.cancel` | 0051 | —   | —   | —   | —   | —   | —   | —   | C   | Only without a payment                                          |
| `billing.subscription_close.create`   | 0051 | —   | —   | —   | —   | —   | —   | —   | C   | Issue an invoice                                                |
| `billing.subscription_close.read`     | 0051 | —   | —   | —   | —   | —   | —   | —   | C   | Preview an invoice                                              |
| `billing.subscription_receipt.create` | 0051 | —   | —   | —   | —   | —   | —   | —   | C   | Record or reverse a payment of an invoice                       |
| `billing.signup_catalogue.read`       | 0052 | —   | —   | —   | —   | —   | —   | —   | —   | Published plans, without signing in                             |
| `billing.signup_application.read`     | 0052 | —   | —   | —   | —   | —   | —   | —   | —   | Own request of a signed-in person                               |
| `billing.signup_application.submit`   | 0052 | —   | —   | —   | —   | —   | —   | —   | —   | Own request of a signed-in person                               |
| `billing.signup_application.cancel`   | 0052 | —   | —   | —   | —   | —   | —   | —   | —   | Own request of a signed-in person                               |
| `billing.signup_review.read`          | 0052 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `billing.signup_review.decide`        | 0052 | —   | —   | —   | —   | —   | —   | —   | C   | Accept or decline                                               |
| `billing.credit.read`                 | 0032 | Y   | —   | —   | —   | —   | Y   | Y   | —   |                                                                 |
| `billing.topup.create`                | 0032 | Y   | —   | —   | —   | —   | Y   | —   | —   | Request or cancel a top-up                                      |
| `billing.plan.create`                 | 0032 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `billing.plan.update`                 | 0032 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `billing.tariff.read`                 | 0032 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `billing.tariff.create`               | 0032 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `billing.topup.verify`                | 0032 | —   | —   | —   | —   | —   | —   | —   | C   | Verify, reject or record a top-up                               |
| `billing.credit.adjust`               | 0032 | —   | —   | —   | —   | —   | —   | —   | C   |                                                                 |
| `document.console_upload.create`      | 0004 | —   | —   | —   | —   | —   | —   | —   | C   | limited document purposes                                       |
| `attendance.register.read`            | 0022 | —   | —   | —   | Y   | —   | Y   | —   | —   | own class today and on the recorded day                         |
| `attendance.register.create`          | 0022 | —   | —   | —   | Y   | —   | Y   | —   | —   | own class today and on the recorded day                         |
| `attendance.correction.create`        | 0022 | —   | —   | —   | Y   | —   | Y   | —   | —   | own class today and on the recorded day                         |
| `attendance.monthly_report.read`      | 0022 | —   | —   | —   | —   | —   | Y   | —   | —   | class totals only                                               |

Rows for 0006, 0007, 0011 and 0012 restate those specs' own seeds; rows for 0001, 0008–0010 and 0013–0016 are the
names those specs' contracts must use. The v0.4.0 mobile grants for the `guardian` role include `finance.account.read`,
`finance.deposit.read`, `finance.receipt.read`, `finance.deduction.read`, `finance.withdrawal.read` and a
`finance.deduction.approve` permission, each with the own-child relation (FR-010). Earlier fee and collection grants use the same relation for their own scoped records.

### Later-release grants

These grants activate only with the requesting release and its feature and scope checks. A dash in every staff column permits only the named capability in the notes. “C” still requires the separately named console scope. Existing Pilot cells retain their meaning.

| Permission                                        | Release                  | op  | tre | tel | hrt | tch | pri | brd | con | Relation and notes                                                                                                                     |
| ------------------------------------------------- | ------------------------ | --- | --- | --- | --- | --- | --- | --- | --- | -------------------------------------------------------------------------------------------------------------------------------------- |
| `billing.signup_quote.read`                       | Release v0.3.0, for 0017 | —   | —   | —   | —   | —   | —   | —   | —   | Public catalogue, estimate or sample                                                                                                   |
| `billing.signup_sample.read`                      | Release v0.3.0, for 0017 | —   | —   | —   | —   | —   | —   | —   | —   | Public catalogue, estimate or sample                                                                                                   |
| `billing.signup_application.create`               | Release v0.3.0, for 0017 | —   | —   | —   | —   | —   | —   | —   | —   | Verified provisional applicant in own application scope                                                                                |
| `billing.signup_application.update`               | Release v0.3.0, for 0017 | —   | —   | —   | —   | —   | —   | —   | —   | Verified provisional applicant in own application scope                                                                                |
| `billing.signup_phone.create`                     | Release v0.3.0, for 0017 | —   | —   | —   | —   | —   | —   | —   | —   | Verified provisional applicant in own application scope                                                                                |
| `billing.signup_phone.verify`                     | Release v0.3.0, for 0017 | —   | —   | —   | —   | —   | —   | —   | —   | Verified provisional applicant in own application scope                                                                                |
| `billing.signup_evidence.create`                  | Release v0.3.0, for 0017 | —   | —   | —   | —   | —   | —   | —   | —   | Verified provisional applicant in own application scope                                                                                |
| `billing.signup_evidence.attach`                  | Release v0.3.0, for 0017 | —   | —   | —   | —   | —   | —   | —   | —   | Verified provisional applicant in own application scope                                                                                |
| `billing.signup_legal.read`                       | Release v0.3.0, for 0017 | —   | —   | —   | —   | —   | —   | —   | —   | Verified provisional applicant in own application scope                                                                                |
| `billing.signup_legal.accept`                     | Release v0.3.0, for 0017 | —   | —   | —   | —   | —   | —   | —   | —   | Verified provisional applicant in own application scope                                                                                |
| `billing.signup_evidence.read`                    | Release v0.3.0, for 0017 | —   | —   | —   | —   | —   | —   | —   | C   | Named reviewer with assigned application scope and no self-review                                                                      |
| `billing.signup_review.verify`                    | Release v0.3.0, for 0017 | —   | —   | —   | —   | —   | —   | —   | C   | Named reviewer with assigned application scope and no self-review                                                                      |
| `billing.signup_conversion.create`                | Release v0.3.0, for 0017 | Y   | —   | —   | —   | —   | —   | —   | —   | Authorised legal enrolment operator and verified conversion relation                                                                   |
| `billing.signup_conversion.read`                  | Release v0.3.0, for 0017 | Y   | —   | —   | —   | —   | —   | —   | —   | Authorised legal enrolment operator and verified conversion relation                                                                   |
| `billing.subscription_tax.read`                   | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | —   | Explicit client grant over complete billed scope, with separate payer or tax authority where required                                  |
| `billing.subscription_usage.read`                 | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | —   | Explicit client grant over complete billed scope, with separate payer or tax authority where required                                  |
| `billing.subscription_status.read`                | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | —   | Explicit client grant over complete billed scope, with separate payer or tax authority where required                                  |
| `billing.subscription_payment_instruction.create` | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | —   | Explicit client grant over complete billed scope, with separate payer or tax authority where required                                  |
| `billing.subscription_payment_instruction.read`   | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | —   | Explicit client grant over complete billed scope, with separate payer or tax authority where required                                  |
| `billing.subscription_account.read`               | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | C   | Explicit debtor scope and applicable reviewer, tax or maker grant                                                                      |
| `billing.subscription_agreement.create`           | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | C   | Explicit debtor scope and applicable reviewer, tax or maker grant                                                                      |
| `billing.subscription_agreement.decide`           | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | C   | Explicit debtor scope and applicable reviewer, tax or maker grant                                                                      |
| `billing.subscription_agreement.read`             | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | C   | Explicit debtor scope and applicable reviewer, tax or maker grant                                                                      |
| `billing.subscription_tax.record`                 | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | C   | Explicit debtor scope and applicable reviewer, tax or maker grant                                                                      |
| `billing.subscription_receipt.read`               | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | C   | Explicit debtor scope and applicable reviewer, tax or maker grant                                                                      |
| `billing.subscription_receipt.propose`            | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | C   | Explicit debtor scope and applicable reviewer, tax or maker grant                                                                      |
| `billing.subscription_receipt.decide`             | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | C   | Explicit debtor scope and applicable reviewer, tax or maker grant                                                                      |
| `billing.subscription_adjustment.read`            | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | C   | Explicit debtor scope and applicable reviewer, tax or maker grant                                                                      |
| `billing.subscription_adjustment.propose`         | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | C   | Explicit debtor scope and applicable reviewer, tax or maker grant                                                                      |
| `billing.subscription_adjustment.decide`          | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | C   | Explicit debtor scope and applicable reviewer, tax or maker grant                                                                      |
| `billing.subscription_hold.create`                | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | C   | Explicit debtor scope and applicable reviewer, tax or maker grant                                                                      |
| `billing.subscription_hold.decide`                | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | C   | Explicit debtor scope and applicable reviewer, tax or maker grant                                                                      |
| `billing.subscription_settlement.read`            | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | C   | Explicit debtor scope and applicable reviewer, tax or maker grant                                                                      |
| `billing.subscription_gateway_event.receive`      | Release v0.3.0, for 0018 | —   | —   | —   | —   | —   | —   | —   | —   | Verified corporate service principal for this merchant and environment                                                                 |
| `finance.fee_plan.read`                           | Release v0.3.0, for 0019 | —   | Y   | —   | —   | —   | Y   | —   | —   |                                                                                                                                        |
| `finance.fee_plan.create`                         | Release v0.3.0, for 0019 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                                                                                        |
| `finance.fee_plan.update`                         | Release v0.3.0, for 0019 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                                                                                        |
| `finance.fee_plan.publish`                        | Release v0.3.0, for 0019 | —   | —   | —   | —   | —   | Y   | —   | —   | Distinct maker and checker where approval applies                                                                                      |
| `finance.fee_plan.archive`                        | Release v0.3.0, for 0019 | —   | —   | —   | —   | —   | Y   | —   | —   | Distinct maker and checker where approval applies                                                                                      |
| `finance.fee_relief.read`                         | Release v0.3.0, for 0019 | —   | Y   | —   | —   | —   | Y   | —   | —   |                                                                                                                                        |
| `finance.fee_relief.propose`                      | Release v0.3.0, for 0019 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                                                                                        |
| `finance.fee_relief.decide`                       | Release v0.3.0, for 0019 | —   | —   | —   | —   | —   | Y   | —   | —   | Distinct maker and checker where approval applies                                                                                      |
| `finance.fee_bill_run.preview`                    | Release v0.3.0, for 0019 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                                                                                        |
| `finance.fee_bill_run.issue`                      | Release v0.3.0, for 0019 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                                                                                        |
| `finance.fee_bill_run.read`                       | Release v0.3.0, for 0019 | —   | Y   | —   | —   | —   | Y   | —   | —   |                                                                                                                                        |
| `finance.fee_opening_arrear.read`                 | Release v0.3.0, for 0019 | —   | Y   | —   | —   | —   | Y   | —   | —   |                                                                                                                                        |
| `finance.fee_opening_arrear.propose`              | Release v0.3.0, for 0019 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                                                                                        |
| `finance.fee_opening_arrear.decide`               | Release v0.3.0, for 0019 | —   | —   | —   | —   | —   | Y   | —   | —   | Distinct maker and checker where approval applies                                                                                      |
| `finance.fee_invoice.read`                        | Release v0.3.0, for 0019 | —   | Y   | Y   | —   | —   | Y   | —   | —   |                                                                                                                                        |
| `finance.fee_payment.read`                        | Release v0.3.0, for 0019 | —   | Y   | Y   | —   | —   | Y   | —   | —   | Teller reads only own payments and receipts                                                                                            |
| `finance.fee_payment.record`                      | Release v0.3.0, for 0019 | —   | Y   | Y   | —   | —   | —   | —   | —   | Teller uses own cash only                                                                                                              |
| `finance.fee_contribution.record`                 | Release v0.3.0, for 0019 | —   | Y   | Y   | —   | —   | —   | —   | —   | Teller uses own cash only                                                                                                              |
| `finance.fee_cash.read`                           | Release v0.3.0, for 0019 | —   | Y   | Y   | —   | —   | Y   | —   | —   | Teller reads only own cash and handovers                                                                                               |
| `finance.fee_handover.submit`                     | Release v0.3.0, for 0019 | —   | Y   | Y   | —   | —   | —   | —   | —   | Own cash only                                                                                                                          |
| `finance.fee_handover.count`                      | Release v0.3.0, for 0019 | —   | Y   | —   | —   | —   | Y   | —   | —   | Holder excluded                                                                                                                        |
| `finance.fee_handover.resolve`                    | Release v0.3.0, for 0019 | —   | —   | —   | —   | —   | Y   | —   | —   | Holder excluded; a shortage also excludes its counter                                                                                  |
| `finance.fee_deposit.read`                        | Release v0.3.0, for 0019 | —   | Y   | —   | —   | —   | Y   | —   | —   |                                                                                                                                        |
| `finance.fee_deposit.record`                      | Release v0.3.0, for 0019 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                                                                                        |
| `finance.fee_correction.read`                     | Release v0.3.0, for 0019 | —   | Y   | —   | —   | —   | Y   | —   | —   |                                                                                                                                        |
| `finance.fee_correction.propose`                  | Release v0.3.0, for 0019 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                                                                                        |
| `finance.fee_correction.decide`                   | Release v0.3.0, for 0019 | —   | —   | —   | —   | —   | Y   | —   | —   | Distinct maker and checker where approval applies                                                                                      |
| `finance.fee_receipt.read`                        | Release v0.3.0, for 0019 | —   | Y   | Y   | —   | —   | Y   | —   | —   | Teller reads only own payments and receipts                                                                                            |
| `finance.fee_aging.read`                          | Release v0.3.0, for 0019 | —   | Y   | —   | —   | —   | Y   | —   | —   |                                                                                                                                        |
| `finance.guardian_fee_invoice.read`               | Release v0.3.0, for 0019 | —   | —   | —   | —   | —   | —   | —   | —   | Verified guardian, currently authorised child                                                                                          |
| `finance.guardian_fee_receipt.read`               | Release v0.3.0, for 0019 | —   | —   | —   | —   | —   | —   | —   | —   | Verified guardian, currently authorised child                                                                                          |
| `finance.collection_capability.read`              | Release v0.3.0, for 0020 | —   | —   | —   | —   | —   | —   | —   | —   | Verified guardian and current child relation when applicable                                                                           |
| `finance.collection_instruction.create`           | Release v0.3.0, for 0020 | —   | —   | —   | —   | —   | —   | —   | —   | Verified guardian and current child relation when applicable                                                                           |
| `finance.collection_instruction.read`             | Release v0.3.0, for 0020 | —   | —   | —   | —   | —   | —   | —   | —   | Verified guardian and current child relation when applicable                                                                           |
| `finance.gateway_payment.read`                    | Release v0.3.0, for 0020 | —   | Y   | —   | —   | —   | Y   | —   | —   |                                                                                                                                        |
| `finance.collection_exception.read`               | Release v0.3.0, for 0020 | —   | Y   | —   | —   | —   | Y   | —   | —   |                                                                                                                                        |
| `finance.collection_match.propose`                | Release v0.3.0, for 0020 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                                                                                        |
| `finance.collection_match.read`                   | Release v0.3.0, for 0020 | —   | Y   | —   | —   | —   | Y   | —   | —   |                                                                                                                                        |
| `finance.collection_match.decide`                 | Release v0.3.0, for 0020 | —   | —   | —   | —   | —   | Y   | —   | —   | Distinct maker and checker                                                                                                             |
| `finance.collection_refund.read`                  | Release v0.3.0, for 0020 | —   | Y   | —   | —   | —   | Y   | —   | —   |                                                                                                                                        |
| `finance.collection_refund.create`                | Release v0.3.0, for 0020 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                                                                                        |
| `finance.collection_refund.decide`                | Release v0.3.0, for 0020 | —   | —   | —   | —   | —   | Y   | —   | —   | Distinct maker and checker                                                                                                             |
| `finance.gateway_bank_import.create`              | Release v0.3.0, for 0020 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                                                                                        |
| `finance.gateway_bank_import.read`                | Release v0.3.0, for 0020 | —   | Y   | —   | —   | —   | Y   | —   | —   |                                                                                                                                        |
| `finance.gateway_settlement.read`                 | Release v0.3.0, for 0020 | —   | Y   | —   | —   | —   | Y   | —   | —   |                                                                                                                                        |
| `finance.gateway_reconciliation.read`             | Release v0.3.0, for 0020 | —   | Y   | —   | —   | —   | Y   | —   | —   |                                                                                                                                        |
| `finance.gateway_reconciliation.retry`            | Release v0.3.0, for 0020 | —   | Y   | —   | —   | —   | —   | —   | —   |                                                                                                                                        |
| `finance.gateway_event.receive`                   | Release v0.3.0, for 0020 | —   | —   | —   | —   | —   | —   | —   | —   | Verified unit-bound machine principal                                                                                                  |
| `finance.savings_va_instruction.create`           | Release v0.3.0, for 0020 | —   | —   | —   | —   | —   | —   | —   | —   | Verified guardian and current child relation when applicable                                                                           |
| `importer.exit_request.create`                    | Release v0.3.0, for 0021 | —   | —   | —   | —   | —   | —   | —   | —   | Explicit verified exit authority, under a grant for the approved request and scope                                                     |
| `importer.exit_request.read`                      | Release v0.3.0, for 0021 | —   | —   | —   | —   | —   | —   | —   | —   | Explicit verified exit authority, under a grant for the approved request and scope                                                     |
| `importer.exit_unit.read`                         | Release v0.3.0, for 0021 | —   | —   | —   | —   | —   | —   | —   | —   | Explicit verified exit authority, under a grant for the approved request and scope                                                     |
| `importer.exit_request.confirm`                   | Release v0.3.0, for 0021 | —   | —   | —   | —   | —   | —   | —   | —   | Explicit verified exit authority, under a grant for the approved request and scope                                                     |
| `importer.exit_request.cancel`                    | Release v0.3.0, for 0021 | —   | —   | —   | —   | —   | —   | —   | —   | Explicit verified exit authority, under a grant for the approved request and scope                                                     |
| `importer.exit_job.read`                          | Release v0.3.0, for 0021 | —   | —   | —   | —   | —   | —   | —   | —   | Explicit verified exit authority, under a grant for the approved request and scope                                                     |
| `importer.exit_delivery.create`                   | Release v0.3.0, for 0021 | —   | —   | —   | —   | —   | —   | —   | —   | Explicit verified exit authority, under a grant for the approved request and scope                                                     |
| `importer.exit_delivery.release_key`              | Release v0.3.0, for 0021 | —   | —   | —   | —   | —   | —   | —   | —   | Explicit verified exit authority, under a grant for the approved request and scope                                                     |
| `importer.exit_certificate.read`                  | Release v0.3.0, for 0021 | —   | —   | —   | —   | —   | —   | —   | —   | Explicit verified exit authority, under a grant for the approved request and scope                                                     |
| `attendance.correction_request.read`              | Release v0.4.0, for 0022 | —   | —   | —   | Y   | Y   | Y   | —   | —   | Own class or assigned lesson slot; current scope and historical authority                                                              |
| `attendance.correction_request.create`            | Release v0.4.0, for 0022 | —   | —   | —   | Y   | Y   | Y   | —   | —   | Own class or assigned lesson slot; current scope and historical authority                                                              |
| `attendance.correction_request.decide`            | Release v0.4.0, for 0022 | —   | —   | —   | —   | —   | Y   | —   | —   | Current principal authority and independent reviewer on decisions                                                                      |
| `attendance.leave_notice.read`                    | Release v0.4.0, for 0022 | —   | —   | —   | Y   | —   | Y   | —   | —   | Reason of a leave notice. Own class for homeroom; a guardian reads only their own notices (0037)                                       |
| `attendance.leave_notice.create`                  | Release v0.4.0, for 0022 | —   | —   | —   | —   | —   | —   | —   | —   | Guardian role only: own child, own notice (0037)                                                                                       |
| `attendance.leave_notice.cancel`                  | Release v0.4.0, for 0022 | —   | —   | —   | —   | —   | —   | —   | —   | Guardian role only: own child, own notice (0037)                                                                                       |
| `attendance.semester_recap.read`                  | Release v0.4.0, for 0022 | Y   | —   | —   | Y   | —   | Y   | —   | —   | Own class for homeroom, designated report-card operator                                                                                |
| `attendance.foundation_report.read`               | Release v0.4.0, for 0022 | —   | —   | —   | —   | —   | —   | Y   | —   | Authorised foundation scope                                                                                                            |
| `attendance.export.create`                        | Release v0.4.0, for 0022 | Y   | —   | —   | —   | —   | Y   | —   | —   | Authorised cohort; job results require requester and current rights                                                                    |
| `attendance.export.read`                          | Release v0.4.0, for 0022 | Y   | —   | —   | —   | —   | Y   | —   | —   | Authorised cohort; job results require requester and current rights                                                                    |
| `communication.announcement.read`                 | Release v0.4.0, for 0034 | Y   | Y   | Y   | Y   | Y   | Y   | Y   | —   | Class announcements only for whoever may write to the class                                                                            |
| `communication.announcement.create`               | Release v0.4.0, for 0034 | Y   | —   | —   | own | —   | Y   | —   | —   | class                                                                                                                                  |
| `communication.announcement.update`               | Release v0.4.0, for 0034 | Y   | —   | —   | own | —   | Y   | —   | —   | class                                                                                                                                  |
| `communication.announcement.publish`              | Release v0.4.0, for 0034 | Y   | —   | —   | own | —   | Y   | —   | —   | class                                                                                                                                  |
| `communication.announcement.withdraw`             | Release v0.4.0, for 0034 | Y   | —   | —   | own | —   | Y   | —   | —   | class                                                                                                                                  |
| `communication.thread.read`                       | Release v0.4.0, for 0023 | —   | —   | —   | own | —   | —   | —   | —   | Class; only the teacher of the conversation                                                                                            |
| `communication.thread.create`                     | Release v0.4.0, for 0023 | —   | —   | —   | own | —   | —   | —   | —   | Class; only the teacher of the conversation                                                                                            |
| `communication.message.read`                      | Release v0.4.0, for 0023 | —   | —   | —   | own | —   | —   | —   | —   | Class; only the teacher of the conversation                                                                                            |
| `communication.message.create`                    | Release v0.4.0, for 0023 | —   | —   | —   | own | —   | —   | —   | —   | Class; only the teacher of the conversation                                                                                            |
| `communication.moderation_case.create`            | Release v0.4.0, for 0023 | Y   | —   | —   | Y   | —   | Y   | —   | —   | Eligible actor, including guardian, and visible item or own report; principal can review                                               |
| `communication.moderation_case.read`              | Release v0.4.0, for 0023 | Y   | —   | —   | Y   | —   | Y   | —   | —   | Eligible actor, including guardian, and visible item or own report; principal can review                                               |
| `communication.moderation_case.decide`            | Release v0.4.0, for 0023 | —   | —   | —   | —   | —   | Y   | —   | —   | Recuse reporter and item author                                                                                                        |
| `communication.survey.vote`                       | Release v0.4.0, for 0023 | —   | —   | —   | —   | —   | —   | —   | —   | Verified eligible guardian, own preference or publication audience                                                                     |
| `communication.survey.read`                       | Release v0.4.0, for 0023 | Y   | —   | —   | Y   | —   | Y   | —   | —   | Principal or author with current scope                                                                                                 |
| `communication.template.read`                     | Release v0.4.0, for 0023 | Y   | Y   | Y   | Y   | —   | Y   | —   | —   | Staff scope                                                                                                                            |
| `communication.template.create`                   | Release v0.4.0, for 0023 | Y   | —   | —   | —   | —   | Y   | —   | —   | Staff scope                                                                                                                            |
| `communication.template.archive`                  | Release v0.4.0, for 0023 | Y   | —   | —   | —   | —   | Y   | —   | —   | Staff scope                                                                                                                            |
| `communication.delivery_receipt.read`             | Release v0.4.0, for 0023 | Y   | —   | —   | Y   | —   | Y   | —   | —   | Publication owner or principal for announcements; sending homeroom teacher for own messages                                            |
| `communication.alert_preference.read`             | Release v0.4.0, for 0023 | —   | —   | —   | —   | —   | —   | —   | —   | Verified eligible guardian, own preference or publication audience                                                                     |
| `communication.alert_preference.stop`             | Release v0.4.0, for 0023 | —   | —   | —   | —   | —   | —   | —   | —   | Verified eligible guardian, own preference or publication audience                                                                     |
| `admission.portal.create`                         | Release v0.4.0, for 0024 | Y   | —   | —   | —   | —   | —   | —   | —   | Designated preparer, reviewer or converter in current unit                                                                             |
| `admission.portal.update`                         | Release v0.4.0, for 0024 | Y   | —   | —   | —   | —   | —   | —   | —   | Designated preparer, reviewer or converter in current unit                                                                             |
| `admission.portal.read`                           | Release v0.4.0, for 0024 | —   | —   | —   | —   | —   | —   | —   | —   | Published portal, bounded session challenge or verified own-application capability as applicable                                       |
| `admission.challenge.create`                      | Release v0.4.0, for 0024 | —   | —   | —   | —   | —   | —   | —   | —   | Published portal, bounded session challenge or verified own-application capability as applicable                                       |
| `admission.session.create`                        | Release v0.4.0, for 0024 | —   | —   | —   | —   | —   | —   | —   | —   | Published portal, bounded session challenge or verified own-application capability as applicable                                       |
| `admission.own_application.read`                  | Release v0.4.0, for 0024 | —   | —   | —   | —   | —   | —   | —   | —   | Published portal, bounded session challenge or verified own-application capability as applicable                                       |
| `admission.own_application.create`                | Release v0.4.0, for 0024 | —   | —   | —   | —   | —   | —   | —   | —   | Published portal, bounded session challenge or verified own-application capability as applicable                                       |
| `admission.own_application.update`                | Release v0.4.0, for 0024 | —   | —   | —   | —   | —   | —   | —   | —   | Published portal, bounded session challenge or verified own-application capability as applicable                                       |
| `admission.evidence.create`                       | Release v0.4.0, for 0024 | —   | —   | —   | —   | —   | —   | —   | —   | Published portal, bounded session challenge or verified own-application capability as applicable                                       |
| `admission.own_application.submit`                | Release v0.4.0, for 0024 | —   | —   | —   | —   | —   | —   | —   | —   | Published portal, bounded session challenge or verified own-application capability as applicable                                       |
| `admission.own_application.respond`               | Release v0.4.0, for 0024 | —   | —   | —   | —   | —   | —   | —   | —   | Published portal, bounded session challenge or verified own-application capability as applicable                                       |
| `admission.intake.create`                         | Release v0.4.0, for 0024 | Y   | —   | —   | —   | —   | —   | —   | —   | Designated preparer, reviewer or converter in current unit                                                                             |
| `admission.intake.read`                           | Release v0.4.0, for 0024 | Y   | —   | —   | —   | —   | Y   | —   | —   | Designated admission staff in current unit                                                                                             |
| `admission.intake.update`                         | Release v0.4.0, for 0024 | Y   | —   | —   | —   | —   | —   | —   | —   | Designated preparer, reviewer or converter in current unit                                                                             |
| `admission.intake.publish`                        | Release v0.4.0, for 0024 | —   | —   | —   | —   | —   | Y   | —   | —   | Current principal; exclude the maker                                                                                                   |
| `admission.application.read`                      | Release v0.4.0, for 0024 | Y   | —   | —   | —   | —   | Y   | —   | —   | Designated admission staff in current unit                                                                                             |
| `admission.application.review`                    | Release v0.4.0, for 0024 | Y   | —   | —   | —   | —   | —   | —   | —   | Designated preparer, reviewer or converter in current unit                                                                             |
| `admission.evidence.read`                         | Release v0.4.0, for 0024 | —   | —   | —   | —   | —   | —   | —   | —   | Designated staff with explicit operation and current cohort or document scope                                                          |
| `admission.slot.create`                           | Release v0.4.0, for 0024 | Y   | —   | —   | —   | —   | —   | —   | —   | Designated preparer, reviewer or converter in current unit                                                                             |
| `admission.slot.read`                             | Release v0.4.0, for 0024 | Y   | —   | —   | —   | —   | Y   | —   | —   | Designated admission staff in current unit                                                                                             |
| `admission.ranking.preview`                       | Release v0.4.0, for 0024 | Y   | —   | —   | —   | —   | —   | —   | —   | Designated preparer, reviewer or converter in current unit                                                                             |
| `admission.ranking.read`                          | Release v0.4.0, for 0024 | Y   | —   | —   | —   | —   | Y   | —   | —   | Designated admission staff in current unit                                                                                             |
| `admission.ranking.publish`                       | Release v0.4.0, for 0024 | —   | —   | —   | —   | —   | Y   | —   | —   | Current principal; exclude the maker                                                                                                   |
| `admission.offer.create`                          | Release v0.4.0, for 0024 | —   | —   | —   | —   | —   | Y   | —   | —   | Current principal; exclude the maker                                                                                                   |
| `admission.application.convert`                   | Release v0.4.0, for 0024 | Y   | —   | —   | —   | —   | —   | —   | —   | Designated preparer, reviewer or converter in current unit                                                                             |
| `admission.new_student_export.read`               | Release v0.4.0, for 0024 | —   | —   | —   | —   | —   | —   | —   | —   | Designated staff with explicit operation and current cohort or document scope                                                          |
| `auth.guardian_pairing.create`                    | Release v0.4.0, for 0025 | —   | —   | —   | —   | —   | —   | —   | —   | Freshly verified key-bound applicant identity; no tenant grant                                                                         |
| `auth.guardian_pairing.confirm`                   | Release v0.4.0, for 0025 | Y   | —   | —   | —   | —   | —   | —   | —   | Own unit; school operator; support grants excluded                                                                                     |
| `auth.guardian_account_link.read`                 | Release v0.4.0, for 0025 | Y   | —   | —   | —   | —   | —   | —   | —   | Own unit; school operator; support grants excluded                                                                                     |
| `auth.guardian_account_link.revoke`               | Release v0.4.0, for 0025 | Y   | —   | —   | —   | —   | —   | —   | —   | Own unit; school operator; support grants excluded                                                                                     |
| `auth.student_account_link.read`                  | Release v0.4.0, for 0038 | Y   | —   | —   | —   | —   | —   | —   | —   | Own unit; school operator; support grants excluded                                                                                     |
| `auth.student_account_link.create`                | Release v0.4.0, for 0038 | Y   | —   | —   | —   | —   | —   | —   | —   | Own unit; school operator; support grants excluded                                                                                     |
| `auth.student_account_link.revoke`                | Release v0.4.0, for 0038 | Y   | —   | —   | —   | —   | —   | —   | —   | Own unit; school operator; support grants excluded                                                                                     |
| `auth.mobile_session.create`                      | Release v0.4.0, for 0025 | Y   | Y   | Y   | Y   | Y   | Y   | —   | —   | Own account, membership or device and role as applicable; verified linked guardian where eligible                                      |
| `auth.mobile_session.read`                        | Release v0.4.0, for 0025 | Y   | Y   | Y   | Y   | Y   | Y   | —   | —   | Own account, membership or device and role as applicable; verified linked guardian where eligible                                      |
| `auth.mobile_session.revoke`                      | Release v0.4.0, for 0025 | Y   | Y   | Y   | Y   | Y   | Y   | —   | —   | Own account, membership or device and role as applicable; verified linked guardian where eligible                                      |
| `access.mobile_unit.read`                         | Release v0.4.0, for 0025 | Y   | Y   | Y   | Y   | Y   | Y   | —   | —   | Own account, membership or device and role as applicable; verified linked guardian where eligible                                      |
| `access.mobile_child.read`                        | Release v0.4.0, for 0025 | —   | —   | —   | —   | —   | —   | —   | —   | Active guardian role, own child, current authority and consent; distinct person on debit decision                                      |
| `finance.account.read`                            | Release v0.4.0, for 0025 | —   | —   | —   | —   | —   | —   | —   | —   | Guardian extension to the Pilot row. Active guardian role, own child, current authority and consent; distinct person on debit decision |
| `finance.guardian_debit_request.read`             | Release v0.4.0, for 0025 | —   | —   | —   | —   | —   | —   | —   | —   | Active guardian role, own child, current authority and consent; distinct person on debit decision                                      |
| `finance.deduction.approve`                       | Release v0.4.0, for 0025 | —   | —   | —   | —   | —   | —   | —   | —   | Guardian extension to the Pilot row. Active guardian role, own child, current authority and consent; distinct person on debit decision |
| `attendance.guardian_day.read`                    | Release v0.4.0, for 0025 | —   | —   | —   | —   | —   | —   | —   | —   | Active guardian role, own child, current authority and consent; distinct person on debit decision                                      |
| `notify.mobile_push_subscription.read`            | Release v0.4.0, for 0025 | Y   | Y   | Y   | Y   | Y   | Y   | —   | —   | Own account, membership or device and role as applicable; verified linked guardian where eligible                                      |
| `notify.mobile_push_subscription.create`          | Release v0.4.0, for 0025 | Y   | Y   | Y   | Y   | Y   | Y   | —   | —   | Own account, membership or device and role as applicable; verified linked guardian where eligible                                      |
| `notify.mobile_push_subscription.update`          | Release v0.4.0, for 0025 | Y   | Y   | Y   | Y   | Y   | Y   | —   | —   | Own account, membership or device and role as applicable; verified linked guardian where eligible                                      |
| `notify.mobile_push_subscription.revoke`          | Release v0.4.0, for 0025 | Y   | Y   | Y   | Y   | Y   | Y   | —   | —   | Own account, membership or device and role as applicable; verified linked guardian where eligible                                      |
| `search.result.read`                              | Release v0.4.0, for 0027 | Y   | Y   | Y   | Y   | Y   | Y   | Y   | —   | Recheck owner permission, relation and eligibility                                                                                     |
| `search.task.read`                                | Release v0.4.0, for 0027 | Y   | Y   | Y   | —   | —   | Y   | —   | —   | Recheck owner permission, relation and eligibility                                                                                     |
| `search.task.update`                              | Release v0.4.0, for 0027 | Y   | Y   | Y   | —   | —   | Y   | —   | —   | Recheck owner permission, relation and eligibility                                                                                     |
| `roster.rollover.read`                            | Release v0.5.0, for 0028 | Y   | —   | —   | —   | —   | Y   | —   | —   | Current unit and plan scope                                                                                                            |
| `roster.rollover.create`                          | Release v0.5.0, for 0028 | Y   | —   | —   | —   | —   | —   | —   | —   | Current unit and plan scope                                                                                                            |
| `roster.rollover.update`                          | Release v0.5.0, for 0028 | Y   | —   | —   | —   | —   | —   | —   | —   | Current unit and plan scope                                                                                                            |
| `roster.rollover.preview`                         | Release v0.5.0, for 0028 | Y   | —   | —   | —   | —   | Y   | —   | —   | Current unit and plan scope                                                                                                            |
| `roster.rollover.rollback`                        | Release v0.5.0, for 0028 | —   | —   | —   | —   | —   | Y   | —   | —   | Current unit and plan scope                                                                                                            |
| `roster.rollover.lock`                            | Release v0.5.0, for 0028 | —   | —   | —   | —   | —   | Y   | —   | —   | Current unit and plan scope                                                                                                            |
| `roster.rollover.reconcile`                       | Release v0.5.0, for 0028 | Y   | —   | —   | —   | —   | —   | —   | —   | Current unit and plan scope                                                                                                            |
| `roster.rollover_export.read`                     | Release v0.5.0, for 0028 | Y   | —   | —   | —   | —   | Y   | —   | —   | Explicit promotion export authority                                                                                                    |
| `notify.help_article.read`                        | Release v0.5.0, for 0030 | Y   | Y   | Y   | Y   | Y   | Y   | Y   | —   | All scoped school roles, including signed-in guardians                                                                                 |
| `notify.support_ticket.read`                      | Release v0.5.0, for 0030 | Y   | Y   | Y   | Y   | Y   | Y   | —   | —   | Writable school staff membership; own ticket                                                                                           |
| `notify.support_ticket.create`                    | Release v0.5.0, for 0030 | Y   | Y   | Y   | Y   | Y   | Y   | —   | —   | Writable school staff membership; own ticket                                                                                           |
| `notify.support_ticket.reply`                     | Release v0.5.0, for 0030 | Y   | Y   | Y   | Y   | Y   | Y   | —   | —   | Writable school staff membership; own ticket                                                                                           |
| `notify.support_ticket.close`                     | Release v0.5.0, for 0030 | Y   | Y   | Y   | Y   | Y   | Y   | —   | —   | Writable school staff membership; own ticket                                                                                           |
| `notify.support_ticket.reopen`                    | Release v0.5.0, for 0030 | Y   | Y   | Y   | Y   | Y   | Y   | —   | —   | Writable school staff membership; own ticket                                                                                           |
| `notify.console_support_ticket.read`              | Release v0.5.0, for 0030 | —   | —   | —   | —   | —   | —   | —   | C   | Explicit console role and case scope                                                                                                   |
| `notify.console_support_ticket.reply`             | Release v0.5.0, for 0030 | —   | —   | —   | —   | —   | —   | —   | C   | Explicit console role and case scope                                                                                                   |
| `notify.console_support_ticket.resolve`           | Release v0.5.0, for 0030 | —   | —   | —   | —   | —   | —   | —   | C   | Explicit console role and case scope                                                                                                   |

| `people.biodata.read` | Release v0.4.0, for 0059 | Y | — | — | own | — | Y | — | — | class |
| `people.biodata.update` | Release v0.4.0, for 0059 | Y | — | — | — | — | Y | — | — | |
| `people.sensitive_biodata.read` | Release v0.4.0, for 0059 | Y | — | — | — | — | Y | — | — | health, income and document numbers; every read is audited |
| `people.sensitive_biodata.update` | Release v0.4.0, for 0059 | Y | — | — | — | — | Y | — | — | |
| `people.card.read` | Release v0.4.0, for 0026 | Y | Y | Y | — | — | Y | — | sR | print and desk only |
| `people.card.create` | Release v0.4.0, for 0026 | Y | Y | — | — | — | — | — | — | treasurer through 0001's facade and directly |
| `people.card.replace` | Release v0.4.0, for 0026 | Y | Y | — | — | — | — | — | — | same role grants as card issuance |
| `people.card.block` | Release v0.4.0, for 0026 | Y | Y | Y | — | — | Y | — | — | teller blocks a reported lost card at desk |
| `people.card_print.read` | Release v0.4.0, for 0026 | Y | Y | — | — | — | — | — | — | |
| `people.card_print_job.create` | Release v0.4.0, for 0026 | Y | Y | — | — | — | — | — | — | |
| `people.card_print_job.read` | Release v0.4.0, for 0026 | Y | Y | — | — | — | — | — | — | |
| `people.card_template.read` | Release v0.4.0, for 0026 | Y | Y | — | — | — | Y | — | sR | |
| `people.card_template.create` | Release v0.4.0, for 0026 | Y | — | — | — | — | — | — | sW | |
| `people.card_template.update` | Release v0.4.0, for 0026 | Y | — | — | — | — | — | — | sW | |
| `people.card_template.activate` | Release v0.4.0, for 0026 | Y | — | — | — | — | — | — | sW | |
| `people.photo.update` | Release v0.4.0, for 0026 | Y | — | — | — | — | — | — | — | |
| `people.photo.delete` | Release v0.4.0, for 0026 | Y | — | — | — | — | — | — | — | |
| `finance.payout.read` | Release v0.5.0, for 0029 | — | Y | Y | own | — | Y | Y | — | class |
| `finance.payout_batch.create` | Release v0.5.0, for 0029 | — | Y | — | — | — | — | — | — | maker |
| `finance.payout_batch.approve` | Release v0.5.0, for 0029 | — | — | — | — | — | Y | — | — | holder-not (checker, BR-003) |
| `finance.payout_batch.cancel` | Release v0.5.0, for 0029 | — | Y | — | — | — | — | — | — | batches |
| `finance.payout_line.cancel` | Release v0.5.0, for 0029 | — | Y | — | — | — | — | — | — | single lines |
| `finance.payout_batch.close` | Release v0.5.0, for 0029 | — | Y | — | — | — | — | — | — | |
| `finance.payout_line.pay` | Release v0.5.0, for 0029 | — | Y | Y | — | — | — | — | — | operates the desk; guardian confirms |
| `finance.payout_confirmation_code.create` | Release v0.5.0, for 0029 | — | — | — | — | — | — | — | — | own child (0005/FR-010). Guardian has the own-child relation. |
| `academic.subject.read` | Release v0.6.0, for 0033 | Y | — | — | Y | Y | Y | — | — | |
| `academic.subject.create` | Release v0.6.0, for 0033 | Y | — | — | — | — | Y | — | — | |
| `academic.subject.update` | Release v0.6.0, for 0033 | Y | — | — | — | — | Y | — | — | |
| `academic.teaching.read` | Release v0.6.0, for 0033 | Y | — | — | Y | Y | Y | — | — | |
| `academic.teaching.update` | Release v0.6.0, for 0033 | Y | — | — | — | — | Y | — | — | |
| `academic.timetable.read` | Release v0.6.0, for 0035 | Y | — | — | Y | Y | Y | — | — | |
| `academic.timetable.update` | Release v0.6.0, for 0035 | Y | — | — | — | — | Y | — | — | |
| `academic.journal.read` | Release v0.6.0, for 0035 | — | — | — | own | own | Y | — | — | Own lessons |
| `academic.journal.update` | Release v0.6.0, for 0035 | — | — | — | own | own | — | — | — | Own lessons only |
| `grading.gradebook.read` | Release v0.6.0, for 0033 | Y | — | — | own | own | Y | — | — | Own subjects; homeroom also reads the other subjects of its class |
| `grading.gradebook.update` | Release v0.6.0, for 0033 | — | — | — | own | own | — | — | — | Own subjects only |
| `grading.gradebook.submit` | Release v0.6.0, for 0033 | — | — | — | own | own | — | — | — | Own subjects only |
| `grading.gradebook.return` | Release v0.6.0, for 0033 | — | — | — | own | — | Y | — | — | Subjects of the class it leads |
| `grading.report_card.read` | Release v0.6.0, for 0033 | Y | — | — | own | — | Y | — | — | Class it leads |
| `grading.report_card.update` | Release v0.6.0, for 0033 | — | — | — | own | — | — | — | — | Class it leads |
| `grading.report_card.submit` | Release v0.6.0, for 0033 | — | — | — | own | — | — | — | — | Class it leads |
| `grading.report_card.publish` | Release v0.6.0, for 0033 | — | — | — | — | — | Y | — | — | |
| `grading.report_card.return` | Release v0.6.0, for 0033 | — | — | — | — | — | Y | — | — | Sends back or reopens |
| `exam.question.read` | Release v0.7.0, for 0040 | — | — | — | own | own | Y | — | — | Own and shared ones for subjects they teach |
| `exam.question.update` | Release v0.7.0, for 0040 | — | — | — | own | own | — | — | — | Own only |
| `exam.paper.read` | Release v0.7.0, for 0040 | — | — | — | own | own | Y | — | — | Own and shared ones for subjects they teach |
| `exam.paper.update` | Release v0.7.0, for 0040 | — | — | — | own | own | — | — | — | Own only |
| `exam.result.read` | Release v0.7.0, for 0040 | — | — | — | own | own | Y | — | — | Classes in which they teach the subject |
| `exam.result.update` | Release v0.7.0, for 0040 | — | — | — | own | own | — | — | — | Classes in which they teach the subject |
| `learning.plan.read` | Release v0.7.0, for 0041 | — | — | — | own | own | Y | — | — | Own and shared ones for subjects they teach |
| `learning.plan.update` | Release v0.7.0, for 0041 | — | — | — | own | own | — | — | — | Own only |
| `learning.assignment.read` | Release v0.7.0, for 0041 | — | — | — | own | own | Y | — | — | Classes in which they teach the subject |
| `learning.assignment.update` | Release v0.7.0, for 0041 | — | — | — | own | own | — | — | — | Classes in which they teach the subject |
| `preschool.gate_record.read` | Release v0.6.0, for 0060 | Y | — | — | own | — | Y | — | — | Class it leads |
| `preschool.gate_record.create` | Release v0.6.0, for 0060 | Y | — | — | own | — | Y | — | — | Class it leads |
| `preschool.gate_record.void` | Release v0.6.0, for 0060 | Y | — | — | own | — | Y | — | — | Class it leads; same day |
| `preschool.collector.read` | Release v0.6.0, for 0060 | Y | — | — | own | — | Y | — | — | Class it leads; a guardian reads those of their own child (0060) |
| `preschool.collector.create` | Release v0.6.0, for 0060 | Y | — | — | own | — | Y | — | — | Class it leads, on the word of a verified guardian; a guardian for their own child (0060) |
| `preschool.collector.withdraw` | Release v0.6.0, for 0060 | Y | — | — | own | — | Y | — | — | Class it leads; any verified guardian of the child (0060) |
| `preschool.diary.read` | Release v0.6.0, for 0060 | — | — | — | own | — | Y | — | — | Class it leads; a guardian reads sent days of their own child (0060) |
| `preschool.diary.update` | Release v0.6.0, for 0060 | — | — | — | own | — | — | — | — | Class it leads |
| `preschool.observation.read` | Release v0.6.0, for 0060 | — | — | — | own | — | Y | — | — | Class it leads |
| `preschool.observation.update` | Release v0.6.0, for 0060 | — | — | — | own | — | — | — | — | Class it leads; changes only their own |
| `affairs.pupil.read` | Release v0.7.0, for 0042 | Y | — | — | Y | Y | Y | — | — | Names of classes and pupils, to choose from |
| `affairs.policy.read` | Release v0.7.0, for 0042 | Y | — | — | Y | Y | Y | — | — | School rules |
| `affairs.policy.update` | Release v0.7.0, for 0042 | Y | — | — | — | — | Y | — | — | School rules |
| `affairs.incident.read` | Release v0.7.0, for 0042 | — | — | — | own | own | Y | — | — | Own reports, own class; counsellors read all |
| `affairs.incident.create` | Release v0.7.0, for 0042 | — | — | — | Y | Y | Y | — | — | Any pupil; corrections only by the author |
| `affairs.incident.conclude` | Release v0.7.0, for 0042 | — | — | — | own | — | Y | — | — | Own class |
| `affairs.achievement.read` | Release v0.7.0, for 0042 | Y | — | — | Y | Y | Y | — | — | |
| `affairs.achievement.update` | Release v0.7.0, for 0042 | Y | — | — | own | own | Y | — | — | Own entries |
| `affairs.club.read` | Release v0.7.0, for 0042 | Y | — | — | own | own | Y | — | — | Clubs they coach |
| `affairs.club.create` | Release v0.7.0, for 0042 | Y | — | — | — | — | Y | — | — | |
| `affairs.club.update` | Release v0.7.0, for 0042 | Y | — | — | own | own | Y | — | — | Clubs they coach |
| `affairs.counselling.read` | Release v0.7.0, for 0042 | — | — | — | own | own | — | — | — | Staff with the position counselor only |
| `affairs.counselling.update` | Release v0.7.0, for 0042 | — | — | — | own | own | — | — | — | Staff with the position counselor only |
| `library.book.read` | Release v0.7.0, for 0044 | Y | — | — | Y | Y | Y | — | — | Library catalogue and lending rules |
| `library.book.update` | Release v0.7.0, for 0044 | Y | — | — | own | own | Y | — | — | Teachers with the position librarian only |
| `library.rules.update` | Release v0.7.0, for 0044 | Y | — | — | own | own | Y | — | — | Teachers with the position librarian only |
| `library.loan.read` | Release v0.7.0, for 0044 | Y | — | — | own | own | Y | — | — | Teachers with the position librarian only |
| `library.loan.update` | Release v0.7.0, for 0044 | Y | — | — | own | own | Y | — | — | Teachers with the position librarian only |
| `hr.employee.read` | Release v0.8.0, for 0045 | Y | — | — | — | — | Y | — | — | Terms of employment and contracts of staff |
| `hr.employee.update` | Release v0.8.0, for 0045 | Y | — | — | — | — | Y | — | — | Terms of employment and contracts of staff |
| `hr.leave.read` | Release v0.8.0, for 0045 | Y | own | own | own | own | Y | — | — | Others see only their own leave |
| `hr.leave.create` | Release v0.8.0, for 0045 | Y | own | own | own | own | own | — | — | Only the operator records leave for somebody else |
| `hr.leave.approve` | Release v0.8.0, for 0045 | own | — | — | — | — | Y | — | — | Operator: leave of the principal only, as the foundation decided |
| `hr.leave_rule.update` | Release v0.8.0, for 0045 | — | — | — | — | — | Y | — | — | Days of annual leave |
| `payroll.setup.read` | Release v0.8.0, for 0046 | — | Y | — | — | — | Y | — | — | How staff are paid, and the rates |
| `payroll.setup.update` | Release v0.8.0, for 0046 | — | Y | — | — | — | — | — | — | How staff are paid, and the rates |
| `payroll.run.read` | Release v0.8.0, for 0046 | — | Y | — | — | — | Y | — | — | Pay of everybody, by month |
| `payroll.run.update` | Release v0.8.0, for 0046 | — | Y | — | — | — | — | — | — | Prepare, submit and pay a month |
| `payroll.run.approve` | Release v0.8.0, for 0046 | — | — | — | — | — | Y | — | — | Never by who prepared it |
| `payroll.payslip.read` | Release v0.8.0, for 0046 | own | own | own | own | own | own | — | — | Only their own payslips |
| `learning.child_work.read` | Release v0.7.0, for 0047 | — | — | — | — | — | — | — | — | A guardian and a student for their own record (0047) |
| `learning.child_work.submit` | Release v0.7.0, for 0047 | — | — | — | — | — | — | — | — | Only the student (0047) |
| `exam.student_exam.read` | Release v0.7.0, for 0047 | — | — | — | — | — | — | — | — | Only the student (0047) |
| `exam.student_exam.take` | Release v0.7.0, for 0047 | — | — | — | — | — | — | — | — | Only the student (0047) |
| `administration.letter.read` | Release v0.7.0, for 0043 | Y | — | — | — | — | Y | — | — | Outgoing and incoming letters |
| `administration.letter.update` | Release v0.7.0, for 0043 | Y | — | — | — | — | Y | — | — | Drafts and incoming letters |
| `administration.letter.approve` | Release v0.7.0, for 0043 | — | — | — | — | — | Y | — | — | Returns, numbers or voids a letter |
| `administration.graduation.read` | Release v0.7.0, for 0043 | Y | — | — | — | — | Y | — | — | Every pupil of the graduating classes |
| `administration.graduation.update` | Release v0.7.0, for 0043 | Y | — | — | — | — | Y | — | — | Decisions, marks and diploma numbers |
| `administration.graduation.approve` | Release v0.7.0, for 0043 | — | — | — | — | — | Y | — | — | Issues or reopens a graduation |
| `tahfizh.halaqah.read` | Release v0.6.0, for 0061 | Y | — | — | own | own | Y | — | — | Circles they teach |
| `tahfizh.halaqah.update` | Release v0.6.0, for 0061 | Y | — | — | — | — | Y | — | — | |
| `tahfizh.progress.read` | Release v0.6.0, for 0061 | — | — | — | own | own | Y | — | — | Circles they teach; also the class it leads; a guardian and a student for their own record (0061) |
| `tahfizh.progress.update` | Release v0.6.0, for 0061 | — | — | — | own | own | Y | — | — | Circles they teach |
| `boarding.dormitory.read` | Release v0.6.0, for 0063 | Y | — | — | own | own | Y | — | — | Dormitories they take care of; a guardian and a student for their own room (0063) |
| `boarding.dormitory.update` | Release v0.6.0, for 0063 | Y | — | — | — | — | Y | — | — | |
| `boarding.resident.update` | Release v0.6.0, for 0063 | Y | — | — | own | own | Y | — | — | Dormitories they take care of |
| `boarding.leave.read` | Release v0.6.0, for 0063 | Y | — | — | own | own | Y | — | — | Dormitories they take care of; a guardian for their own child (0063) |
| `boarding.leave.create` | Release v0.6.0, for 0063 | Y | — | — | own | own | Y | — | — | Dormitories they take care of; a guardian for their own child (0063) |
| `boarding.leave.update` | Release v0.6.0, for 0063 | Y | — | — | own | own | Y | — | — | Dormitories they take care of |
| `boarding.leave.cancel` | Release v0.6.0, for 0063 | Y | — | — | own | own | Y | — | — | Dormitories they take care of; a guardian for their own child (0063) |
| `boarding.leave.approve` | Release v0.6.0, for 0063 | — | — | — | own | own | Y | — | — | Dormitories they take care of |
| `boarding.health_keeper.read` | Release v0.6.0, for 0063 | — | — | — | — | — | Y | — | — | |
| `boarding.health_keeper.update` | Release v0.6.0, for 0063 | — | — | — | — | — | Y | — | — | |
| `boarding.health_record.read` | Release v0.6.0, for 0063 | — | — | — | own | own | — | — | — | Keepers of the health post only; a guardian for their own child (0063) |
| `boarding.health_record.update` | Release v0.6.0, for 0063 | — | — | — | own | own | — | — | — | Keepers of the health post only |
| `inclusive.support_teacher.read` | Release v0.6.0, for 0064 | — | — | — | — | — | Y | — | — | |
| `inclusive.support_teacher.update` | Release v0.6.0, for 0064 | — | — | — | — | — | Y | — | — | |
| `inclusive.accommodation.read` | Release v0.6.0, for 0064 | — | — | — | own | own | Y | — | — | Pupils of the classes they lead or teach today |
| `inclusive.plan.read` | Release v0.6.0, for 0064 | — | — | — | own | own | — | — | — | Special support teachers only; a guardian for their own child (0064) |
| `inclusive.plan.update` | Release v0.6.0, for 0064 | — | — | — | own | own | — | — | — | Special support teachers only |
| `inclusive.plan.approve` | Release v0.6.0, for 0064 | — | — | — | — | — | — | — | — | Guardian role only: own child (0064) |
| `quality.evaluation.read` | Release v0.7.0, for 0056 | Y | Y | — | — | — | Y | Y | — | Levels, evidence and improvements |
| `quality.evaluation.update` | Release v0.7.0, for 0056 | Y | — | — | — | — | Y | — | — | Until the principal finishes it |
| `quality.evaluation.finish` | Release v0.7.0, for 0056 | — | — | — | — | — | Y | — | — | Finishes an evaluation or opens it again |
| `quality.grant.read` | Release v0.7.0, for 0056 | — | Y | — | — | — | Y | Y | — | Plan, limits and cash book of the operational grant |
| `quality.grant.update` | Release v0.7.0, for 0056 | — | Y | — | — | — | — | — | — | While the plan is a draft |
| `quality.grant.approve` | Release v0.7.0, for 0056 | — | — | — | — | — | Y | — | — | Approves a plan or opens it again |
| `quality.grant.record` | Release v0.7.0, for 0056 | — | Y | — | — | — | — | — | — | Records, cancels, and notes reports |
| `admission.central_page.read` | Release v0.8.0, for 0057 | Y | — | — | — | — | — | — | — | Only in the office of a foundation |
| `admission.central_page.update` | Release v0.8.0, for 0057 | Y | — | — | — | — | — | — | — | Only in the office of a foundation |
| `admission.onward.read` | Release v0.8.0, for 0057 | Y | — | — | — | — | Y | — | — | Pupils this school sent; a guardian for their own child (0057) |
| `admission.onward.create` | Release v0.8.0, for 0057 | Y | — | — | — | — | — | — | — | Pupils of this school; a guardian for their own child (0057) |
| `admission.onward.respond` | Release v0.8.0, for 0057 | — | — | — | — | — | — | — | — | Guardian role only: own child (0057) |
| `admission.central.read` | Release v0.8.0, for 0057 | — | — | — | — | — | — | Y | — | Foundation scope: numbers of every school |
| `admission.step_result.update` | Release v0.4.0, for 0059 | Y | — | — | own | own | Y | — | — | Teachers: applicants in a selection session they hold |
| `accounting.book.read` | Release v0.8.0, for 0053 | — | Y | — | — | — | Y | Y | — | Journal, ledgers, statements and budget |
| `accounting.book.update` | Release v0.8.0, for 0053 | — | Y | — | — | — | — | — | — | Opens the books; accounts and funds |
| `accounting.entry.create` | Release v0.8.0, for 0053 | — | Y | — | — | — | — | — | — | Records and cancels entries |
| `accounting.month.close` | Release v0.8.0, for 0053 | — | Y | — | — | — | — | — | — | After finance locked the month |
| `accounting.month.reopen` | Release v0.8.0, for 0053 | — | — | — | — | — | Y | — | — | The last closed month, with a reason |
| `accounting.budget.update` | Release v0.8.0, for 0053 | — | Y | — | — | — | — | — | — | While it is a draft |
| `accounting.budget.approve` | Release v0.8.0, for 0053 | — | — | — | — | — | Y | — | — | Approves a budget or opens it again |
| `consolidation.overview.read` | Release v0.8.0, for 0054 | — | — | — | — | — | — | Y | — | Foundation scope: totals of every unit |
| `accounting.foundation_report.read` | Release v0.8.0, for 0054 | — | — | — | — | — | — | Y | — | Foundation scope: statements added up |
| `consolidation.profile.read` | Release v0.8.0, for 0055 | Y | — | — | — | — | Y | Y | — | Only in the office of a foundation |
| `consolidation.profile.update` | Release v0.8.0, for 0055 | Y | — | — | — | — | Y | — | — | Only in the office of a foundation |
| `consolidation.policies.read` | Release v0.8.0, for 0055 | Y | Y | Y | Y | Y | Y | Y | — | A school reads what it received |
| `consolidation.policies.create` | Release v0.8.0, for 0055 | Y | — | — | — | — | Y | — | — | Drafts, only in the office of a foundation |
| `consolidation.policies.publish` | Release v0.8.0, for 0055 | — | — | — | — | — | Y | — | — | Issues and withdraws, only in the office of a foundation |
| `consolidation.policies.confirm` | Release v0.8.0, for 0055 | — | — | — | — | — | Y | — | — | Says that the school has read a policy |
| `consolidation.audit.read` | Release v0.8.0, for 0055 | Y | Y | — | — | — | Y | Y | — | A school reads what concerns it |
| `consolidation.audit.create` | Release v0.8.0, for 0055 | Y | — | — | — | — | Y | — | — | Plans, writes findings and closes, only in the office of a foundation |
| `consolidation.audit.answer` | Release v0.8.0, for 0055 | — | — | — | — | — | Y | — | — | Answers a finding about the school |
| `consolidation.governance.read` | Release v0.8.0, for 0055 | — | — | — | — | — | — | Y | — | Foundation scope: profile, policies and audits |
| `inclusive.support_teacher.read` | Release v0.6.0, for 0064 | — | — | — | — | — | Y | — | — | |
| `inclusive.support_teacher.update` | Release v0.6.0, for 0064 | — | — | — | — | — | Y | — | — | |
| `inclusive.accommodation.read` | Release v0.6.0, for 0064 | — | — | — | own | own | Y | — | — | Pupils of the classes they lead or teach today |
| `inclusive.plan.read` | Release v0.6.0, for 0064 | — | — | — | own | own | — | — | — | Special support teachers only; a guardian for their own child (0064) |
| `inclusive.plan.update` | Release v0.6.0, for 0064 | — | — | — | own | own | — | — | — | Special support teachers only |
| `inclusive.plan.approve` | Release v0.6.0, for 0064 | — | — | — | — | — | — | — | — | Guardian role only: own child (0064) |
| `course.programme.update` | Release v1.0.0, for 0065 | Y | — | — | — | — | — | — | — | |
| `course.accreditation.update` | Release v1.0.0, for 0065 | — | — | — | — | — | Y | — | — | |
| `course.cohort.read` | Release v1.0.0, for 0065 | Y | — | — | own | own | Y | — | — | Groups in which they have a session |
| `course.cohort.update` | Release v1.0.0, for 0065 | Y | — | — | — | — | — | — | — | |
| `course.attendance.update` | Release v1.0.0, for 0065 | Y | — | — | own | own | — | — | — | Sessions they teach |
| `course.score.update` | Release v1.0.0, for 0065 | Y | — | — | own | own | — | — | — | Groups in which they have a session |
| `course.certificate.create` | Release v1.0.0, for 0065 | Y | — | — | — | — | — | — | — | |
| `course.certificate.cancel` | Release v1.0.0, for 0065 | — | — | — | — | — | Y | — | — | |
| `course.progress.read` | Release v1.0.0, for 0065 | — | — | — | — | — | — | — | — | Guardian and student roles only: own child or oneself (0065) |
| `vocational.partner.read` | Release v1.0.0, for 0066 | Y | — | — | — | — | Y | — | — | |
| `vocational.partner.update` | Release v1.0.0, for 0066 | Y | — | — | — | — | — | — | — | Partners and vacancies |
| `vocational.placement.read` | Release v1.0.0, for 0066 | Y | — | — | own | own | Y | — | — | Pupils they supervise |
| `vocational.placement.update` | Release v1.0.0, for 0066 | Y | — | — | — | — | — | — | — | |
| `vocational.supervision.update` | Release v1.0.0, for 0066 | Y | — | — | own | own | — | — | — | Pupils they supervise |
| `vocational.competency.read` | Release v1.0.0, for 0066 | Y | — | — | — | — | Y | — | — | |
| `vocational.competency.update` | Release v1.0.0, for 0066 | Y | — | — | — | — | — | — | — | |
| `vocational.progress.read` | Release v1.0.0, for 0066 | — | — | — | — | — | — | — | — | Guardian and student roles only: own child or oneself (0066) |
| `vocational.journal.update` | Release v1.0.0, for 0066 | — | — | — | — | — | — | — | — | Student role only: oneself (0066) |
| `canteen.rules.read` | Release v1.0.0, for 0070 | — | Y | — | — | — | Y | — | — | The limit of the school and who keeps the money |
| `canteen.rules.update` | Release v1.0.0, for 0070 | — | Y | — | — | — | Y | — | — | |
| `canteen.pocket.read` | Release v1.0.0, for 0070 | — | Y | own | own | own | Y | — | — | Staff who keep pocket money; a guardian for their own child (0070) |
| `canteen.pocket.create` | Release v1.0.0, for 0070 | — | Y | own | own | own | — | — | — | Staff who keep pocket money |
| `canteen.limit.update` | Release v1.0.0, for 0070 | — | Y | own | own | own | — | — | — | Staff who keep pocket money; a guardian for their own child (0070) |
| `canteen.correction.read` | Release v1.0.0, for 0070 | — | Y | own | own | own | Y | — | — | Staff who keep pocket money |
| `canteen.correction.create` | Release v1.0.0, for 0070 | — | Y | own | own | own | — | — | — | Staff who keep pocket money |
| `canteen.correction.approve` | Release v1.0.0, for 0070 | — | Y | — | — | — | Y | — | — | holder-not (checker) |
| `canteen.report.read` | Release v1.0.0, for 0070 | — | Y | — | — | — | Y | — | — | |
| `canteen.stall.read` | Release v1.0.0, for 0070 | Y | Y | own | own | own | Y | — | — | The stall they sell at |
| `canteen.stall.update` | Release v1.0.0, for 0070 | Y | Y | — | — | — | Y | — | — | |
| `canteen.menu.update` | Release v1.0.0, for 0070 | Y | Y | own | own | own | Y | — | — | The stall they sell at |
| `canteen.payment.create` | Release v1.0.0, for 0070 | — | Y | — | — | — | — | — | — | |
| `canteen.sale.create` | Release v1.0.0, for 0070 | own | own | own | own | own | — | — | — | The stall they sell at |
| `canteen.sale.read` | Release v1.0.0, for 0070 | own | Y | own | own | own | Y | — | — | The stall they sell at |
| `coop.rules.read` | Release v1.0.0, for 0071 | — | — | — | — | — | Y | — | — | The usual savings and who has a task |
| `coop.rules.update` | Release v1.0.0, for 0071 | — | — | — | — | — | Y | — | — | |
| `coop.mine.read` | Release v1.0.0, for 0071 | own | own | own | own | own | own | — | — | Their own savings, purchases and shares |
| `coop.book.read` | Release v1.0.0, for 0071 | own | own | own | own | own | Y | — | — | Officers and supervisors of the cooperative |
| `coop.member.update` | Release v1.0.0, for 0071 | own | own | own | own | own | own | — | — | Officers of the cooperative |
| `coop.money.create` | Release v1.0.0, for 0071 | own | own | own | own | own | own | — | — | Officers of the cooperative |
| `coop.stock.update` | Release v1.0.0, for 0071 | own | own | own | own | own | own | — | — | Officers of the cooperative |
| `coop.sale.create` | Release v1.0.0, for 0071 | own | own | own | own | own | own | — | — | Officers of the cooperative |
| `coop.order.update` | Release v1.0.0, for 0071 | own | own | own | own | own | own | — | — | Officers of the cooperative |
| `coop.correction.create` | Release v1.0.0, for 0071 | own | own | own | own | own | own | — | — | Officers of the cooperative |
| `coop.correction.approve` | Release v1.0.0, for 0071 | own | own | own | own | own | Y | — | — | Supervisors of the cooperative; holder-not (checker) |
| `coop.profit.create` | Release v1.0.0, for 0071 | own | own | own | own | own | own | — | — | Officers of the cooperative |
| `coop.profit.approve` | Release v1.0.0, for 0071 | own | own | own | own | own | Y | — | — | Supervisors of the cooperative; holder-not (checker) |
| `coop.shop.read` | Release v1.0.0, for 0071 | — | — | — | — | — | — | — | — | A guardian reads what the cooperative has for their child |
| `coop.order.create` | Release v1.0.0, for 0071 | — | — | — | — | — | — | — | — | A guardian orders for their child |
| `communication.site.read` | Release v1.0.0, for 0072 | Y | — | — | — | — | Y | — | — | The drafts and what visitors read |
| `communication.site.update` | Release v1.0.0, for 0072 | Y | — | — | — | — | Y | — | — | Prepares pages and photos |
| `communication.site.publish` | Release v1.0.0, for 0072 | — | — | — | — | — | Y | — | — | Only the principal shows something to visitors |
| `communication.public_site.read` | Release v1.0.0, for 0072 | — | — | — | — | — | — | — | — | Any visitor, without an account |
| `attendance.device.read` | Release v1.0.0, for 0073 | Y | — | — | — | — | Y | — | — | Gate desk |
| `attendance.device.manage` | Release v1.0.0, for 0073 | Y | — | — | — | — | Y | — | — | Pair, revoke and link chips |
| `attendance.device.connect` | Release v1.0.0, for 0073 | — | — | — | — | — | — | — | — | A device proves its own credential |
| `procurement.request.read` | Release v1.0.0, for 0080 | Y | Y | — | own | own | Y | — | — | Teachers see only their requests |
| `procurement.rules.update` | Release v1.0.0, for 0080 | — | — | — | — | — | Y | — | — | |
| `procurement.request.create` | Release v1.0.0, for 0080 | Y | Y | — | Y | Y | — | — | — | |
| `procurement.request.approve` | Release v1.0.0, for 0080 | — | — | — | — | — | Y | — | — | |
| `procurement.foundation.record` | Release v1.0.0, for 0080 | Y | — | — | — | — | — | — | — | |
| `procurement.order.create` | Release v1.0.0, for 0080 | Y | — | — | — | — | — | — | — | |
| `procurement.delivery.create` | Release v1.0.0, for 0080 | Y | — | — | — | — | — | — | — | |
| `procurement.invoice.create` | Release v1.0.0, for 0080 | Y | — | — | — | — | — | — | — | |
| `procurement.payment.create` | Release v1.0.0, for 0080 | — | Y | — | — | — | — | — | — | |
| `procurement.payment.correct` | Release v1.0.0, for 0080 | — | Y | — | — | — | — | — | — | |
| `procurement.payment.approve` | Release v1.0.0, for 0080 | — | — | — | — | — | Y | — | — | |
| `procurement.goods.read` | Release v1.0.0, for 0081 | Y | Y | — | — | — | Y | — | — | |
| `procurement.goods.create` | Release v1.0.0, for 0081 | Y | — | — | — | — | — | — | — | |
| `procurement.goods.update` | Release v1.0.0, for 0081 | Y | — | — | — | — | — | — | — | |
| `procurement.loan.create` | Release v1.0.0, for 0081 | Y | — | — | — | — | — | — | — | |
| `procurement.loan.return` | Release v1.0.0, for 0081 | Y | — | — | — | — | — | — | — | |
| `procurement.count.create` | Release v1.0.0, for 0081 | Y | — | — | — | — | — | — | — | |
| `procurement.supply.update` | Release v1.0.0, for 0081 | Y | — | — | — | — | — | — | — | |
| `procurement.goods.retire` | Release v1.0.0, for 0081 | — | — | — | — | — | Y | — | — | |
| `procurement.repair.read` | Release v1.0.0, for 0082 | Y | own | own | own | own | Y | — | — | Reports made by or assigned to this staff member |
| `procurement.repair.create` | Release v1.0.0, for 0082 | Y | Y | Y | Y | Y | Y | — | — | |
| `procurement.maintenance.create` | Release v1.0.0, for 0082 | Y | — | — | — | — | — | — | — | |
| `procurement.repair.assign` | Release v1.0.0, for 0082 | Y | — | — | — | — | — | — | — | |
| `procurement.repair.order` | Release v1.0.0, for 0082 | Y | — | — | — | — | — | — | — | |
| `procurement.repair.close` | Release v1.0.0, for 0082 | Y | — | — | — | — | — | — | — | |
| `transport.shuttle.read` | Release v1.0.0, for 0083 | Y | — | — | own | own | Y | — | — | Only the current attendant handles this route |
| `transport.rider.read` | Release v1.0.0, for 0083 | — | Y | — | — | — | — | — | — | |
| `transport.ride.read` | Release v1.0.0, for 0083 | — | — | — | — | — | — | — | — | A guardian reads only their own child’s journeys |
| `transport.shuttle.create` | Release v1.0.0, for 0083 | Y | — | — | — | — | — | — | — | |
| `transport.shuttle.update` | Release v1.0.0, for 0083 | Y | — | — | — | — | — | — | — | |
| `transport.trip.start` | Release v1.0.0, for 0083 | own | — | — | own | own | — | — | — | Only the current attendant handles this route |
| `transport.trip.mark` | Release v1.0.0, for 0083 | own | — | — | own | own | — | — | — | Only the current attendant handles this route |
| `transport.trip.finish` | Release v1.0.0, for 0083 | own | — | — | own | own | — | — | — | Only the current attendant handles this route |
| `security.book.read` | Release v1.0.0, for 0084 | Y | — | — | own | own | Y | — | — | Duty staff see only their shifts and the live gate while on duty |
| `security.duty.create` | Release v1.0.0, for 0084 | Y | — | — | — | — | Y | — | — | |
| `security.duty.cancel` | Release v1.0.0, for 0084 | Y | — | — | — | — | Y | — | — | |
| `security.visit.create` | Release v1.0.0, for 0084 | own | — | — | own | own | — | — | — | Only on assigned duty |
| `security.visit.finish` | Release v1.0.0, for 0084 | own | — | — | own | own | — | — | — | Only on assigned duty |
| `security.incident.create` | Release v1.0.0, for 0084 | own | — | — | own | own | — | — | — | Only on assigned duty |
| `security.incident.resolve` | Release v1.0.0, for 0084 | Y | — | — | — | — | Y | — | — | |
| `security.leave.create` | Release v1.0.0, for 0084 | Y | — | — | — | — | Y | — | — | |
| `security.leave.cancel` | Release v1.0.0, for 0084 | Y | — | — | — | — | Y | — | — | |
| `security.leave.finish` | Release v1.0.0, for 0084 | own | — | — | own | own | — | — | — | Only on assigned duty |
| `events.plan.read` | Release v1.0.0, for 0085 | Y | — | — | own | own | Y | — | — | Teachers see committee assignments only |
| `events.plan.view` | Release v1.0.0, for 0085 | Y | — | — | own | own | Y | — | — | Committee members only outside the office |
| `events.plan.create` | Release v1.0.0, for 0085 | Y | — | — | — | — | — | — | — | |
| `events.plan.update` | Release v1.0.0, for 0085 | Y | — | — | — | — | — | — | — | |
| `events.plan.approve` | Release v1.0.0, for 0085 | — | — | — | — | — | Y | — | — | |
| `events.plan.cancel` | Release v1.0.0, for 0085 | Y | — | — | — | — | Y | — | — | |
| `events.task.update` | Release v1.0.0, for 0085 | own | — | — | own | own | Y | — | — | An assigned staff member ticks their own tasks |
| `events.seat.create` | Release v1.0.0, for 0085 | Y | — | — | — | — | — | — | — | |
| `events.seat.cancel` | Release v1.0.0, for 0085 | Y | — | — | — | — | — | — | — | |
| `events.roll.update` | Release v1.0.0, for 0085 | Y | — | — | own | own | Y | — | — | Only the committee and office take attendance |
| `events.report.create` | Release v1.0.0, for 0085 | Y | — | — | — | — | — | — | — | |
| `search.timeline.read` | Release v1.0.0, for 0074 | — | — | — | Y | Y | Y | — | — | Current class, active counsellor or principal |
| `search.automation.manage` | Release v1.0.0, for 0074 | — | — | — | — | — | Y | — | — | Preview, set rules and review the log |
| `search.follow_up.manage` | Release v1.0.0, for 0074 | — | — | — | Y | — | — | — | — | Current pupils in classes led today |
| `meals.service.read` | Release v1.0.0, for 0086 | Y | — | — | — | — | Y | — | — | The operator and principal review class totals |
| `meals.allergy.read` | Release v1.0.0, for 0086 | Y | — | — | — | — | — | — | — | Duty operator, sensitive biodata permission and child consent |
| `meals.service.create` | Release v1.0.0, for 0086 | Y | — | — | — | — | — | — | — | The planner handles the service |
| `meals.service.update` | Release v1.0.0, for 0086 | Y | — | — | — | — | — | — | — | |
| `meals.service.cancel` | Release v1.0.0, for 0086 | Y | — | — | — | — | — | — | — | |
| `meals.receipt.create` | Release v1.0.0, for 0086 | Y | — | — | — | — | — | — | — | |
| `meals.handoff.update` | Release v1.0.0, for 0086 | Y | — | — | — | — | — | — | — | |
| `meals.service.close` | Release v1.0.0, for 0086 | Y | — | — | — | — | — | — | — | |
| `integration.key.read` | Release v0.8.0, for 0058 | Y | — | — | — | — | Y | — | — | Keys and what they read |
| `integration.key.create` | Release v0.8.0, for 0058 | Y | — | — | — | — | — | — | — | maker |
| `integration.key.approve` | Release v0.8.0, for 0058 | — | — | — | — | — | Y | — | — | holder-not (checker) |
| `integration.key.revoke` | Release v0.8.0, for 0058 | Y | — | — | — | — | Y | — | — | |
| `integration.webhook.read` | Release v0.8.0, for 0058 | Y | — | — | — | — | Y | — | — | Addresses and their last messages |
| `integration.webhook.create` | Release v0.8.0, for 0058 | Y | — | — | — | — | — | — | — | |
| `integration.webhook.update` | Release v0.8.0, for 0058 | Y | — | — | — | — | — | — | — | Start, stop and test |
| `integration.open.read` | Release v0.8.0, for 0058 | — | — | — | — | — | — | — | — | Whoever holds a key of the school, without an account |

## Contract

Written to [the conventions](conventions.md#how-a-spec-writes-its-contract).

### Operations (`access`)

| Operation               | Method and path                                                             | Permission                       | Idempotency | Success | Errors (codes)                                                                     | Covers                         |
| ----------------------- | --------------------------------------------------------------------------- | -------------------------------- | ----------- | ------- | ---------------------------------------------------------------------------------- | ------------------------------ |
| `getMyAccess`           | `GET /me/access`                                                            | `access.me.read` (implicit)      | —           | 200     | —                                                                                  | FR-006, FR-027                 |
| `listRoles`             | `GET /roles`                                                                | `access.role.read`               | —           | 200     | —                                                                                  | FR-001, FR-013                 |
| `listMemberships`       | `GET /memberships`                                                          | `access.membership.read`         | —           | 200     | —                                                                                  | FR-011, BR-008                 |
| `getMembership`         | `GET /memberships/{accountId}`                                              | `access.membership.read`         | —           | 200     | —                                                                                  | FR-011                         |
| `createMembership`      | `POST /memberships`                                                         | `access.membership.create`       | key         | 201     | `role-not-grantable`, `membership-exists`, `account-in-other-foundation`           | FR-011, FR-013                 |
| `updateMembership`      | `PATCH /memberships/{accountId}`                                            | `access.membership.update`       | If-Match    | 200     | `role-not-grantable`, `same-person-refused`, `last-operator`, `membership-revoked` | FR-012–FR-015                  |
| `revokeMembership`      | `POST /memberships/{accountId}/revoke`                                      | `access.membership.revoke`       | If-Match    | 200     | `same-person-refused`, `last-operator`, `membership-revoked`                       | FR-012, FR-014, FR-015, BR-008 |
| `listSupportGrants`     | `GET /support-grants`                                                       | `access.support_grant.read`      | —           | 200     | —                                                                                  | FR-021                         |
| `createSupportGrant`    | `POST /support-grants`                                                      | `access.support_grant.create`    | key         | 201     | `support-grant-active`                                                             | FR-021, BR-007                 |
| `revokeSupportGrant`    | `POST /support-grants/{grantId}/revoke`                                     | `access.support_grant.revoke`    | —           | 200     | `support-grant-ended`                                                              | FR-021                         |
| `createOnboardingGrant` | `POST /console/units/{unitId}/onboarding-grants`                            | `access.onboarding_grant.create` | key         | 201     | `unit-has-staff`, `support-grant-active`                                           | FR-022                         |
| `listBoardMembers`      | `GET /console/foundations/{foundationId}/board-members`                     | `access.board_member.read`       | —           | 200     | —                                                                                  | FR-017                         |
| `revokeBoardMember`     | `POST /console/foundations/{foundationId}/board-members/{accountId}/revoke` | `access.board_member.revoke`     | —           | 200     | —                                                                                  | FR-017                         |

- Tenant operations take `X-Unit-ID`; `listRoles` takes none; console operations run on the console pool.
- Orders: `listRoles` by display order (operator, principal, treasurer, teller, homeroom_teacher, teacher, foundation_board,
  guardian, console_staff) then key, default limit 50; `listMemberships` by `createdAt`, `accountId`, filters
  `?role=`, `?status=active|revoked` (default `active`); `listSupportGrants` by `startsAt` descending, `id`;
  `listBoardMembers` by `createdAt`, `accountId`. All take `limit` (1–200, default 50) and `cursor`.
- A board grant is created by accepting a board invitation ([spec 0003](0003-identity-and-sign-in.md) FR-012), so
  there is no create operation here.

### Schemas

```yaml
components:
  schemas:
    RoleKey:
      type: string
      enum:
        [
          operator,
          treasurer,
          teller,
          homeroom_teacher,
          teacher,
          principal,
          foundation_board,
          guardian,
          console_staff,
        ]
    UnitRoleKey:
      type: string
      description: Roles that memberships operations may grant (FR-013).
      enum: [operator, treasurer, teller, homeroom_teacher, teacher, principal]
    PermissionKey:
      type: string
      pattern: "^[a-z]+\\.[a-z_]+\\.[a-z_]+$"
      maxLength: 80
    Relation:
      type: string
      enum: [all, own]
    HeldPermission:
      type: object
      additionalProperties: false
      required: [key, relation]
      properties:
        key: { $ref: "#/components/schemas/PermissionKey" }
        relation: { $ref: "#/components/schemas/Relation" }
    MyAccess:
      type: object
      additionalProperties: false
      required: [unitId, roles, readOnly, permissions]
      properties:
        unitId: { type: string, format: uuid, maxLength: 36 }
        roles:
          {
            type: array,
            maxItems: 8,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/RoleKey" },
          }
        readOnly: { type: boolean }
        supportGrant:
          type: string
          enum: [read, write]
          description: Present when the caller is console staff acting under a support grant.
        permissions:
          { type: array, maxItems: 500, items: { $ref: "#/components/schemas/HeldPermission" } }
    Role:
      type: object
      additionalProperties: false
      required: [key, readOnly, mfaRequired, grantableBy, permissions]
      properties:
        key: { $ref: "#/components/schemas/RoleKey" }
        readOnly: { type: boolean, description: "True when the role holds no write permission." }
        mfaRequired: { type: boolean }
        grantableBy: { type: array, maxItems: 8, items: { $ref: "#/components/schemas/RoleKey" } }
        permissions:
          { type: array, maxItems: 500, items: { $ref: "#/components/schemas/HeldPermission" } }
    RolePage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 50, items: { $ref: "#/components/schemas/Role" } }
        nextCursor: { type: string, maxLength: 200 }
    Membership:
      type: object
      additionalProperties: false
      required: [accountId, roles, readOnly, status, accountStatus, createdAt, version]
      properties:
        accountId: { type: string, format: uuid, maxLength: 36 }
        staffId: { type: string, format: uuid, maxLength: 36 }
        displayName:
          {
            type: string,
            maxLength: 200,
            description: "From people; absent for board accounts without a staff record.",
          }
        roles:
          {
            type: array,
            minItems: 1,
            maxItems: 8,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/RoleKey" },
          }
        readOnly: { type: boolean }
        status: { type: string, enum: [active, revoked] }
        accountStatus: { type: string, enum: [active, deactivated] }
        revokedAt: { type: string, format: date-time }
        createdAt: { type: string, format: date-time }
        version: { type: integer, format: int32, minimum: 1 }
    MembershipPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/Membership" } }
        nextCursor: { type: string, maxLength: 200 }
    CreateMembershipRequest:
      type: object
      additionalProperties: false
      required: [accountId, roles]
      properties:
        accountId: { type: string, format: uuid, maxLength: 36 }
        roles:
          {
            type: array,
            minItems: 1,
            maxItems: 5,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/UnitRoleKey" },
          }
    UpdateMembershipRequest:
      type: object
      additionalProperties: false
      required: [roles]
      properties:
        roles:
          {
            type: array,
            minItems: 1,
            maxItems: 5,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/UnitRoleKey" },
          }
    SupportGrant:
      type: object
      additionalProperties: false
      required: [id, access, reason, startsAt, expiresAt, grantedBy, kind, status]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        kind: { type: string, enum: [support, onboarding] }
        access: { type: string, enum: [read, write] }
        reason: { type: string, minLength: 5, maxLength: 500, pattern: "^[^\\x00-\\x1f]*$" }
        startsAt: { type: string, format: date-time }
        expiresAt: { type: string, format: date-time }
        grantedBy: { type: string, format: uuid, maxLength: 36 }
        status: { type: string, enum: [active, expired, revoked] }
        revokedAt: { type: string, format: date-time }
    SupportGrantPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/SupportGrant" } }
        nextCursor: { type: string, maxLength: 200 }
    CreateSupportGrantRequest:
      type: object
      additionalProperties: false
      required: [access, hours, reason]
      properties:
        access: { type: string, enum: [read, write] }
        hours: { type: integer, format: int32, minimum: 1, maximum: 72 }
        reason: { type: string, minLength: 5, maxLength: 500, pattern: "^[^\\x00-\\x1f]*$" }
    CreateOnboardingGrantRequest:
      type: object
      additionalProperties: false
      required: [days, reason]
      properties:
        days: { type: integer, format: int32, minimum: 1, maximum: 14 }
        reason: { type: string, minLength: 5, maxLength: 500, pattern: "^[^\\x00-\\x1f]*$" }
    BoardMember:
      type: object
      additionalProperties: false
      required: [accountId, foundationId, createdAt]
      properties:
        accountId: { type: string, format: uuid, maxLength: 36 }
        foundationId: { type: string, format: uuid, maxLength: 36 }
        createdAt: { type: string, format: date-time }
    BoardMemberPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/BoardMember" } }
        nextCursor: { type: string, maxLength: 200 }
```

### Errors

| Code                          | Status | Title (shown to users)                          | When                                                                                  |
| ----------------------------- | ------ | ----------------------------------------------- | ------------------------------------------------------------------------------------- |
| `same-person-refused`         | 422    | Persetujuan harus oleh orang lain               | FR-014, FR-024; shared by every spec for maker ≠ checker                              |
| `role-not-grantable`          | 422    | Anda tidak bisa memberikan peran ini            | FR-013; also returned by `createInvitation` (0003)                                    |
| `last-operator`               | 422    | Unit harus punya setidaknya satu operator aktif | FR-015; also returned by `deactivateAccount` (0003)                                   |
| `membership-exists`           | 409    | Akun ini sudah punya akses di unit ini          | `createMembership` for an account with an active membership                           |
| `membership-revoked`          | 409    | Akses ini sudah dicabut                         | Changing or revoking a revoked membership                                             |
| `account-in-other-foundation` | 409    | Akun ini terdaftar di yayasan lain              | Granting a unit of another foundation (0003 BR-003); unknown accounts are `not-found` |
| `support-grant-active`        | 409    | Akses dukungan masih aktif                      | A second active grant for the same unit                                               |
| `support-grant-ended`         | 409    | Akses dukungan sudah berakhir                   | Revoking an expired or revoked grant                                                  |
| `unit-has-staff`              | 409    | Unit sudah punya operator atau kepala sekolah   | FR-022                                                                                |

### Events

| Event                          | Published when                                        | Payload                 | Consumers                                                                        |
| ------------------------------ | ----------------------------------------------------- | ----------------------- | -------------------------------------------------------------------------------- |
| `access.membership_changed`    | A membership is created, its roles change, or revoked | `MembershipChangedV1`   | notify (0015: tell the person if their remaining membership allows inbox access) |
| `access.support_grant_created` | A support or onboarding grant is created              | `SupportGrantCreatedV1` | privacy (0009): records the audit reference interval                             |
| `access.support_grant_revoked` | A support or onboarding grant is revoked              | `SupportGrantRevokedV1` | privacy (0009): closes the audit reference interval                              |

Consumed (each with `event.Once`): `org.unit_created` (FR-017), `roster.homeroom_assigned` (FR-008, cache only),
`roster.enrolment_changed` (cache only), `people.staff_assignment_ended` (FR-018), `auth.account_deactivated`
(drop cached answers).

```yaml
components:
  schemas:
    MembershipChangedV1:
      type: object
      required: [unitId, accountId, change, roles]
      properties:
        unitId: { type: string, format: uuid }
        accountId: { type: string, format: uuid }
        change: { type: string, enum: [created, roles_changed, revoked] }
        roles: { type: array, items: { type: string } }
        previousRoles: { type: array, items: { type: string } }
    SupportGrantCreatedV1:
      type: object
      required: [schema_version, unit_id, grant_id, kind, access, starts_at, expires_at]
      properties:
        schema_version: { type: integer, enum: [1] }
        unit_id: { type: string, format: uuid }
        grant_id: { type: string, format: uuid }
        kind: { type: string, enum: [support, onboarding] }
        access: { type: string, enum: [read, write] }
        starts_at: { type: string, format: date-time }
        expires_at: { type: string, format: date-time }
    SupportGrantRevokedV1:
      type: object
      required: [schema_version, unit_id, grant_id, revoked_at]
      properties:
        schema_version: { type: integer, enum: [1] }
        unit_id: { type: string, format: uuid }
        grant_id: { type: string, format: uuid }
        revoked_at: { type: string, format: date-time }
```

### Module contracts

`access/contract.go`:

```go
// Target names the record an operation acts on; set only the fields that apply.
type Target struct {
	StudentID    *value.ID // people
	ClassGroupID *value.ID // roster
	HolderStaff  *value.ID // custody holder or record creator (custody relation)
	Maker        *value.ID // AccountID that requested, recorded or holds the record (FR-024)
	On           value.Date // school day for relations; zero means today in Asia/Jakarta
}

// Filter limits a list to what the caller may see under a permission.
type Filter struct {
	All          bool
	ClassGroups  []value.ID // class relation, resolved for the given day
	HolderStaff  *value.ID  // custody relation
}

type Membership struct {
	UnitID       value.ID
	FoundationID value.ID
	Roles        []string
	ReadOnly     bool
}

var (
	ErrForbidden        = errors.New("access: forbidden")            // role lacks the permission → 403 forbidden
	ErrNotFound         = errors.New("access: not found")            // outside the relation → 404 not-found
	ErrSamePerson       = errors.New("access: same person refused")  // → 422 same-person-refused
	ErrRoleNotGrantable = errors.New("access: role not grantable")
	ErrLastOperator     = errors.New("access: last operator")
)

type Service interface {
	CurrentStaff(ctx context.Context) (value.ID, error) // caller in the scoped unit
	MembersWithRole(ctx context.Context, role string) ([]value.ID, error) // active staff in the scoped unit
	HoldersOf(ctx context.Context, permission string, target Target) ([]value.ID, error) // only staff who can act on target in the scoped unit
	BoardAccounts(ctx context.Context, foundation value.ID) ([]value.ID, error) // active board accounts of the authorised foundation
	Can(ctx context.Context, permission string, target Target) error
	Filter(ctx context.Context, permission string, on value.Date) (Filter, error)
	ClassGroupsOf(ctx context.Context, staff value.ID) ([]value.ID, error) // today; from roster.ClassGroupsLedBy, cached
	MembershipsOf(ctx context.Context, account value.ID) ([]Membership, error) // active, for the caller only
	AccountsInUnits(ctx context.Context, units []value.ID) ([]value.ID, error)
	RequiresMFA(ctx context.Context, account value.ID) (bool, error)
	CanGrant(ctx context.Context, roles []string) error
	IsLastOperator(ctx context.Context, account value.ID) (bool, error)
	GrantFromInvitation(ctx context.Context, tx pgx.Tx, unit, account value.ID, roles []string) error
	GrantBoard(ctx context.Context, tx pgx.Tx, foundation, account value.ID) error
}
```

`access` also provides two kernel interfaces:

- `tenancy.Resolver` (exists), extended with `ResolveFoundation` ([spec 0004](0004-organisation-and-tenancy.md)). A
  console staff subject resolves through an active support grant: `Write` equals the grant's access level.
- `authz.Authorizer` (new, `kernel/authz`): `Authorize(ctx context.Context, permission string) error`, called by a
  kernel middleware after the scope is set, with the permission each operation declares in its registration
  metadata. Console routes call it without a scope and it checks console membership.

Consumed: `roster.ClassGroupsLedBy(ctx, StaffID, value.Date)` and `roster.ClassGroupOf(ctx, StudentID, value.Date)`,
`people.GuardiansOf` (v0.4.0), `people.Staff(ctx, StaffID, on)` for `displayName`, `auth.Account`/`auth.Accounts` for account
kind, foundation and status, `org.Unit`/`org.UnitsOfFoundation`, `audit.Record`.

### Later-release module contracts

Each declaration applies starting with the indicated release and remains subject to that release’s activation and scope checks.

#### Release v0.3.0, for 0017

**Signup capabilities and operator grant.** `GrantSignupOperators(ctx context.Context, tx pgx.Tx, identity auth.AccountID, newUnits []org.UnitID, evidenceID value.ID) error`.
Grant operator access to exactly the approved units of the new foundation, never board or finance approval.
Define provisional signup capabilities, restricted console scope and the verified conversion relation in the
permission catalogue. A console reviewer cannot act on their own linked application.

#### Release v0.3.0, for 0018

**Commercial authority.** Apply the commercial grants in the later-release permission matrix.
Add `CommercialBillingScope(ctx context.Context, foundation org.FoundationID, units []org.UnitID, action string) error`.
Verify authority for the complete billed set and separate scoped grant of corporate billing reviewer,
tax, payer or service capabilities. A support grant or a board title alone is insufficient. Enforce
maker/checker from console subject and human staff identity.

#### Release v0.3.0, for 0019

**Verified guardian fee relation.** Grant guardian relation for the two scoped fee permission keys via
`GuardianFeeStudents(ctx context.Context, on value.Date) ([]value.ID, error)`. Bind verified `auth.Subject` to
a recorded guardian and current student links in this unit. Add the listed role seeds and guardian unit scope
resolver. No inference from email domain, names, national numbers or possession of a receipt. Align binding with
0025 without requiring the mobile app for an already approved binding.

#### Release v0.3.0, for 0020

**Collection roles and verified machines.** Apply the collection grants in the later-release permission matrix and enforce the guardian, maker and verified machine relations. Reuse 0019's verified guardian binding function unchanged.

#### Release v0.3.0, for 0021

**Exit authority and job rights.** `ExitAuthority(ctx context.Context, tx pgx.Tx, requestID value.ID) (ExitAuthority, error)`.
`ExitAuthority` carries account, foundation, administration unit, approval reference, revision and expiry.
Support a zero request ID for creation. Register endpoint grants for a verified foundation owner and an
authenticated read/disposal job capability for an exact unit, approved dataset and request revision. The resolver
shall respect revocations and shall grant neither ordinary staff nor support sessions an exit capability.

#### Release v0.4.0, for 0022

**Permission catalogue.** Apply the exact later-release permission matrix and its owner-specific authorisation rules.

#### Release v0.4.0, for 0023

**Communication relations.** Resolve the verified guardian binding and active role, including staff/guardian role separation. Apply participant and publication-audience relations before returning a record. Use the communication owner's tenant-filtered audience snapshot and recuse the reporter and item author from moderation decisions. Apply the exact Communication grants in the role × permission matrix.

#### Release v0.4.0, for 0024

**Admission grants and worker scope.** Seed staff admission grants and the purpose-bound public
policy grants listed above, including the export permission. Require the verified portal/contact/applicant
relation for all own-application operations. Add
`AdmissionWorkerAccess(ctx context.Context, tx pgx.Tx, unit value.ID, action string, grant value.ID) error`
for verified admission jobs only. Recheck controller and current permission before publication or conversion.

#### Release v0.4.0, for 0025

**Active mobile role and child/recipient authority.**

```go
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
```

The resolver selects one active role from verified current membership or the account link and at least one authorised child. Pairing and revocation update guardian mode independently of staff permissions. Reused routes use the ordinary `Can` under that role. Worker checks require a scoped system actor and a persisted intent. Child writes lock current authority and purpose in the owner transaction. The later-release matrix defines the mobile grants.

#### Release v0.4.0, for 0027

**Permission catalogue.** Apply the exact later-release permission matrix and its owner-specific authorisation rules.

#### Release v0.5.0, for 0028

**Rollover grants and worker authority.** Seed permissions in the operations table including
`roster.rollover_export.read`, resolve them in the recorded unit, and add
`CanRunRollover(ctx context.Context, tx pgx.Tx, account value.ID, permission string) error`
for a worker to recheck the recorded actor at execution. It uses current unit, current role/revocation and
the recorded job capability, and must serialise revocation with the checked commit. The job context is a
system actor carrying attribution, never a user session.

#### Release v0.5.0, for 0030

**Permission catalogue.** Apply the exact later-release permission matrix and its owner-specific authorisation rules.

## Data

Schema `access`. The catalogue and the role → permission matrix are code (a typed table in `access`'s domain), not
database rows, because built-in roles are not editable; the database holds only who has which role where.

`access.membership` (changed): the existing table is rebuilt; it holds no production data.

| Column          | Type          | Constraints                                                                          |
| --------------- | ------------- | ------------------------------------------------------------------------------------ |
| `unit_id`       | `uuid`        | NOT NULL DEFAULT `tenancy.current_unit()`                                            |
| `account_id`    | `uuid`        | NOT NULL (replaces `subject text`)                                                   |
| `foundation_id` | `uuid`        | NOT NULL; copied from org at grant time (units never change foundation, 0004 BR-002) |
| `read_only`     | `boolean`     | NOT NULL; true exactly when every role is read-only                                  |
| `status`        | `text`        | NOT NULL DEFAULT `'active'`, `CHECK IN ('active','revoked')`                         |
| `revoked_at`    | `timestamptz` | NULL; NOT NULL exactly when revoked                                                  |
| `version`       | `integer`     | NOT NULL DEFAULT 1                                                                   |
| `created_by`    | `uuid`        | NOT NULL (AccountID, or the system account for event-driven grants)                  |
| `created_at`    | `timestamptz` | NOT NULL DEFAULT `now()`                                                             |

PK `(unit_id, account_id)`. Policies: the tenancy policy; `membership_self` FOR SELECT USING
`account_id = (SELECT tenancy.current_subject())::uuid`. Grants `SELECT, INSERT, UPDATE` (DELETE revoked). Indexes:
`(account_id) WHERE status = 'active'`, `(account_id, foundation_id) WHERE status = 'active'` for foundation scope.

`access.membership_role`: `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`, `account_id uuid NOT NULL`, `role
text NOT NULL CHECK IN (the eight role keys)`, `created_at timestamptz NOT NULL DEFAULT now()`; PK `(unit_id,
account_id, role)`, FK to `membership`. Same policies; grants `SELECT, INSERT, DELETE` (a role change replaces the set;
the old set is in the audit entry).

`access.support_grant`: tenant table: `id uuid PK`, `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`, `kind text
NOT NULL CHECK IN ('support','onboarding')`, `access text NOT NULL CHECK IN ('read','write')`, `reason text NOT NULL
CHECK (length BETWEEN 5 AND 500)`, `starts_at timestamptz NOT NULL`, `expires_at timestamptz NOT NULL CHECK
(expires_at > starts_at)`, `granted_by uuid NOT NULL`, `revoked_at timestamptz NULL`, `revoked_by uuid NULL`,
`created_at timestamptz NOT NULL DEFAULT now()`. Unique partial `(unit_id) WHERE revoked_at IS NULL` is not used
because expiry is time-based; the use case refuses a second grant whose interval overlaps (`support-grant-active`).
Policies: tenancy policy; `support_grant_console` FOR SELECT TO `cendekia_app` USING `unit_id = (SELECT
tenancy.requested_unit())`, a new kernel function over the setting `app.requested_unit`, which the
resolution batch sets to the unit named in the header. Grants `SELECT, INSERT, UPDATE`. Index
`(unit_id, expires_at DESC)`.

`access.console_member`: non-tenant; `account_id uuid PK`, `created_by uuid NOT NULL`, `created_at timestamptz NOT
NULL DEFAULT now()`. RLS ENABLE and FORCE; `console_member_self` FOR SELECT USING `account_id = (SELECT
tenancy.current_subject())::uuid`; no write grant to `cendekia_app`; rows are written only by the operations job
`access.grant-console`, run by the release owner and recorded in the operations runbook.

`access.board_grant`: non-tenant; `foundation_id uuid`, `account_id uuid`, `created_at timestamptz NOT NULL DEFAULT
now()`, `revoked_at timestamptz NULL`; PK `(foundation_id, account_id)`. Holds IDs only. RLS ENABLE and FORCE;
`cendekia_app` SELECT, INSERT USING and WITH CHECK true (the `org.unit_created` handler reads it; only `GrantBoard`
inserts); revocation (UPDATE) only through the console pool.

Migration plan: one migration drops and recreates `membership` with the new columns and adds the other tables, shipped
with the kernel subject change of [spec 0003](0003-identity-and-sign-in.md); valid only while no deployed environment
holds memberships, which is true until v0.1.0.

## Behaviour

Request path for a tenant operation: authentication (0003) → tenancy middleware (`Resolve`, cached 60 s, fresh on
writes) → `authz` middleware (role holds the permission with any relation, from the cached membership roles) →
entitlement guard (0006) → handler → use case calls `Can` with the record's `Target` or `Filter` for lists.

Relation resolution:

- class: `roster.ClassGroupsLedBy(staffOfAccount, on)` cached per staff and day for 60 seconds; dropped on
  `roster.homeroom_assigned` for the old and new staff. A student is in relation when `roster.ClassGroupOf(student,
  on)` is in that set. A guardian is in relation when one of their linked students is.
- custody: `Target.HolderStaff` equals the caller's staff record.
- same person: `Target.Maker` equals the caller's account, or the caller's staff record equals the maker's staff
  record (a relinked account is the same person).

Board memberships: `GrantBoard` inserts `board_grant` and one read-only membership per unit of the foundation; the
`org.unit_created` handler adds memberships for every unrevoked `board_grant` of that foundation, as the system
account, in the new unit's scope; `revokeBoardMember` revokes all of them.

Jobs: `access.expire_support_grants` every 15 minutes, writing the expiry audit entry once per grant (FR-026);
`access.end_staff_memberships` daily at 00:05 Asia/Jakarta for memberships whose staff assignment ended that day
(FR-018).

## Threat model

Assets: the permission boundary between roles; children's records; money operations and their approvals; the
board's read-only guarantee; Cendekia staff's power over school data.

| Abuse case                                                                                     | Control                                                                                                                                                       |
| ---------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| An operation ships without a permission check                                                  | Server refuses to start (FR-002); generated role × operation tests (NFR-003)                                                                                  |
| A homeroom teacher reads another class by guessing a student ID                                | Relation check returns `not-found` (FR-004, BR-005)                                                                                                           |
| A former homeroom teacher keeps reading the old class                                          | Relation evaluated on the day; cache dropped on `roster.homeroom_assigned` (FR-008)                                                                           |
| A treasurer requests a deduction and approves it, or a principal approves their own correction | `same-person-refused` per record (FR-024, BR-004)                                                                                                             |
| An operator grants themselves `principal` to approve their own proposals                       | Self-change refused (FR-014); operators cannot grant `principal` (FR-013)                                                                                     |
| An operator removes every other operator and the principal                                     | `last-operator` (BR-006); every change audited and notified (FR-026)                                                                                          |
| Board writes through a read-only membership                                                    | Read-only scope plus RLS (BR-003, FR-019)                                                                                                                     |
| Cendekia staff browse a school's data                                                          | No tenant permission without a principal's time-boxed grant (BR-007), notified to the school, audited; onboarding grant only for units without staff (FR-022) |
| A revoked staff member keeps writing                                                           | Writes re-resolve membership without cache (NFR-001)                                                                                                          |
| Probing for denied operations to learn the schema                                              | Denied writes audited (FR-025); responses do not reveal whether a record exists                                                                               |

## Acceptance Criteria

### AC-001: C1 happy path: each role reaches its own operations

Covers: FR-001, FR-003, BR-001, BR-002
Given one account per login role in the MTs, when each calls one operation per permission it holds in the matrix,
then each call passes the permission check; when it calls one it does not hold, then the response is 403 `forbidden`
and the handler did not run.

### AC-002: C3 permission: every operation × role pair is tested

Covers: FR-002, NFR-003, BR-010
Given the registered operations of the build, when the generated suite runs, then it holds one allow-or-deny test per
operation and login role and all pass; registering a test operation with permission `finance.nothing.create` or none
makes the server refuse to start with the operation ID in the error.

### AC-003: C1 happy path: a homeroom teacher sees only their class

Covers: FR-004, FR-005, FR-007, BR-005
Given a homeroom teacher of 7A, when they list enrolments, open a 7A student and open a 7B student by ID, then the
list holds only 7A, the 7A student is returned, and the 7B student is 404 `not-found`.

### AC-004: C4 tenancy: a mid-year homeroom change moves access on the change date

Covers: FR-008
Given teacher A leads 7A until 2027-02-14 and teacher B from 2027-02-15, when `roster.homeroom_assigned` is consumed,
then on 2027-02-14 A reads 7A and B does not, from 2027-02-15 B reads 7A including its earlier deposits and A gets
`not-found`, and the assignment history stays in roster.

### AC-005: C3 permission: custody records are the holder's own

Covers: FR-009
Given tellers T1 and T2, when T1 reads T2's handover or cash difference, then the response is 404 `not-found`; T1
reads their own.

### AC-006: C4 tenancy: a guardian relation never exposes other children

Covers: FR-010
Given a guardian account (v0.4.0 test fixture) linked to a child in the MI and one in the MTs, when it reads each
child and a third student of the MI, then both children are returned and the third is `not-found`.

### AC-007: C1 happy path: an operator grants and changes roles

Covers: FR-011, FR-012, FR-026, NFR-001
Given an existing staff account of the foundation without access to the MTs, when the operator grants `teller`, then
`listMemberships` shows it with version 1 and the teller can record deposits; when the operator changes the roles
to `homeroom_teacher` and the teller makes a write right after, then the write is refused; a read is refused within
60 seconds; both changes are audited with old → new roles.

### AC-008: C3 permission: grantable roles and self-changes are enforced

Covers: FR-013, FR-014
Given an operator, when they grant `principal`, `foundation_board` or `console_staff`, then the response is 422
`role-not-grantable` (or `validation-failed` for roles outside the request enum); when they change their own roles,
then 422 `same-person-refused`; a principal granting `principal` succeeds.

### AC-009: C6 limits: the last operator cannot be removed

Covers: FR-015, BR-006
Given the MTs has one active operator, when the principal revokes that membership or removes its `operator` role, then
the response is 422 `last-operator` and nothing changes.

### AC-010: C5 concurrency: membership edits use versions

Covers: FR-012, BR-008
Given a membership at version 2, when two principals patch it with `If-Match: "2"`, then one gets 200 and the other
412 `version-conflict`; revoking it leaves a `revoked` row that `?status=revoked` lists.

### AC-011: C1 happy path: invitation and board grants create memberships

Covers: FR-016, FR-017
Given an accepted staff invitation, then the membership exists with the invitation's roles in the same transaction;
given a board grant for the Pilot foundation, then read-only memberships exist in its three units, and when console
staff create a fourth unit, the board member gets a read-only membership there after `org.unit_created` is handled.

### AC-012: C4 tenancy: ending a staff assignment ends access

Covers: FR-018
Given a teacher whose MI staff assignment ends on 2027-03-31, when the job runs on that day, then the MI membership is
revoked and the teacher's other units are unchanged.

### AC-013: C4 tenancy: scopes follow the membership

Covers: FR-019, FR-020, BR-003
Given a principal of the MI who is also a board member, when they act on the MI, then the scope writes; on the MTs it is
read-only and a write is 403; with `X-Foundation-ID` the scope lists all three units and refuses every write.

### AC-014: C1 happy path: my access drives the menu

Covers: FR-006, FR-027
Given a teller, when the web app loads, then `getMyAccess` lists `finance.deposit.create` with relation `all` and no
`finance.day_close.lock`, and the menu shows "Setoran" but not "Tutup kas"; a homeroom teacher sees
`finance.deposit.create` with relation `own`.
Shows: UX-004

### AC-015: C3 permission: support access only with a grant

Covers: FR-021, FR-023, BR-007, NFR-004
Given console staff without a grant, when they call `listStudents` for the MTs, then the response is 403; after the
principal grants `read` for 2 hours, the call succeeds and `createStudent` is 403; after expiry or revoke, the call is
403 again; a grant of 73 hours is 422 `validation-failed`; no grant level allows `finance.deposit.create`.

### AC-016: C3 permission: onboarding grants only for units without staff

Covers: FR-022
Given a new unit without memberships, when console staff create an onboarding grant of 14 days, then they can invite
the first operator; for a unit with an operator, the response is 409 `unit-has-staff`.

### AC-017: C3 permission: no one approves their own request

Covers: FR-024, BR-004
Given a correction requested by account P who also holds `principal`, when P approves it, then the response is 422
`same-person-refused` and nothing is posted; another principal's approval succeeds; the same holds for a purpose
proposal, a policy proposal, a withdrawal and a deduction presented by its requester.
Shows: UX-005

### AC-018: C7 audit: refusals and grants are audited

Covers: FR-025, FR-026
Given the refusals in AC-008 and AC-017 and the grants in AC-007, AC-011, AC-015 and AC-016, when each happens, then
each has one audit entry with actor, role, unit, permission and target, and grant expiry writes one entry per grant.

### AC-019: C1 happy path: MFA roles are listed in one place

Covers: BR-009
Given `listRoles`, when it is read, then `treasurer`, `operator` and `console_staff` have `mfaRequired: true` and the
others false, and spec 0003's middleware uses `RequiresMFA` from the same table.

### AC-020: C10 weak network: the permission check costs no extra round trip on a warm cache

Covers: NFR-002
Given a homeroom teacher with warm caches, when they send 100 reads within a minute to one instance, then at most one
membership query and one roster relation query run on that instance.

### AC-021: C12 usability: role management works on a phone with a screen reader

Covers: FR-011, FR-027
Given a 360 px screen and a screen reader, when an operator opens "Pengguna dan peran" and changes a role, then each
role chip and action is announced with its label, only grantable roles are offered, and the own row has no actions.
Shows: UX-001, UX-002, UX-003

## Stories

| Story    | Title                                                                                                                | Delivers                                         | Depends on                    | Size |
| -------- | -------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------ | ----------------------------- | ---- |
| ST-04.0  | Contract: access operations as 501 stubs, `authz` interface, permission metadata on operations                       | Contract                                         | —                             | M    |
| ST-04.1  | Backend: catalogue, role matrix, `authz.Authorizer` and middleware, start-up check, generated role × operation tests | AC-001, AC-002, AC-019                           | ST-04.0                       | L    |
| ST-04.2  | Backend: relations (class, custody) with `Can` and `Filter`                                                          | AC-003, AC-004, AC-005, AC-020                   | ST-04.1, 0007 roster contract | M    |
| ST-04.3  | Backend: separation of duties (`same-person-refused`) and audit of refusals                                          | AC-017, AC-018 (refusals)                        | ST-04.1                       | S    |
| ST-04.4  | Backend: membership migration to `account_id`, roles table, resolver with board membership resolution                | AC-013                                           | ST-04.0, 0003 ST-02.0         | M    |
| ST-04.5  | Backend: membership operations, grantable roles, last operator                                                       | AC-007–AC-010, AC-018 (grants)                   | ST-04.4                       | M    |
| ST-04.6  | Backend: invitation and board grants, `org.unit_created` and staff-assignment handlers                               | AC-011, AC-012                                   | ST-04.4                       | M    |
| ST-04.7  | Backend: support and onboarding grants                                                                               | AC-015, AC-016                                   | ST-04.4                       | M    |
| ST-04.8  | Web: permission-driven menus and actions from `getMyAccess`                                                          | AC-014                                           | ST-04.0                       | S    |
| ST-04.9  | Web: users and roles page, support access page                                                                       | AC-021                                           | ST-04.0                       | M    |
| ST-04.10 | Backend: guardian relation (v0.4.0, with spec 0025)                                                                  | AC-006                                           | ST-04.2, 0025                 | S    |
| ST-04.11 | Backend: v0.3.0 signup, commercial, fee, collection and exit grants                                                  | Later-release permission and authority contracts | 0017–0021                     | L    |
| ST-04.12 | Backend: v0.4.0 attendance, communication, admission, mobile, card and inbox grants                                  | Later-release permission and authority contracts | 0022–0027                     | L    |
| ST-04.13 | Backend: v0.5.0 rollover, payout and Help grants                                                                     | Later-release permission and authority contracts | 0028–0030                     | M    |

## Rollout

- No flag: the permission check guards every operation from the first deploy. ST-04.1 lands before any other
  module's backend story merges, so no operation exists without a permission.
- Membership rebuild ships with the subject change of spec 0003 in v0.1.0, before any environment holds memberships.
- Roll back: revert the release; the old resolver works only with the old table, so the migration's down step
  restores the previous shape (no data to keep).

## Open Questions

- [NON-BLOCKING] Support grant length (NFR-004). Default assumed: 1–72 hours; onboarding grants up to 14 days.
- [NON-BLOCKING] Should the foundation board read student detail, or only reports? Default assumed: reads, logged as
  sensitive reads (spec 0009); never `people.student.reveal`.
- [NON-BLOCKING] In a unit where the operator is also the only principal, maker-checker requests can never be
  approved. Default assumed: a second principal-role holder (for example the foundation's appointee) is required
  before money policies change; onboarding checks it.
- [NON-BLOCKING] May a teller set a guardian PIN at the desk (spec 0007 grants it to the operator only)? Default
  assumed: operator only, in person, as spec 0007 says.

## Changes

- 2026-12-24: added the role `teacher` (Guru mapel) with its column, and the grants of 0033. In an MTs or SMA most
  teachers lead no class, so without it they could not sign in to enter their scores. Awaiting Fariz's review.
- 2026-12-05: first draft from roadmap EP-04 (ST-04.1–ST-04.3) and spec 0002 R1–R3, R19; matrix aligned with the
  seeds in specs 0006, 0007, 0011 and 0012.

- 5 December 2026: aligned with specs 0001, 0002, 0003, 0004, 0007, 0009, 0010 and 0012–0016 (permission matrix, authorizer, access contracts and support grant events).

- 5 December 2026: closed real-world gaps from external-systems (authority attestation restricted to the school operator and support-grant operation clarified).

- 6 December 2026: declared contracts requested by later specs (0017, 0018, 0019, 0020, 0021, 0022, 0023, 0024, 0025, 0026, 0027, 0028, 0029, 0030).

- 24 December 2026: `people.card.read` no longer goes to homeroom teachers, because the first slice of 0026 gives them no use for it.
- 24 December 2026: rows for timetables and teaching journals (0035). A teacher reads and writes only the journals of their own lessons.
- 24 December 2026: rows for the question bank and exams on paper (0040). The office reads no questions or keys.
- 24 December 2026: rows for lesson plans and assignments (0041). The office reads neither.
- 24 December 2026: rows for student affairs (0042). Counselling notes need the position `counselor`; the office, the principal and the foundation read none.
- 26 December 2026: rows for keys and webhooks (0058). The office asks for a key, the principal approves it.

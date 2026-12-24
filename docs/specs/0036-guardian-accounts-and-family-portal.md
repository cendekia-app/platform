# 0036. Guardian accounts and family portal

Status: Adopted for build under Fariz's delegation, 2026-12-24; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.4.0
Epics: EP-31
Modules: auth, access, people, privacy, finance, attendance, grading, communication, apps/frontend/web
Depends on: 0003 (accounts), 0005 (FR-010), 0007 (FR-072, FR-073 authority), 0009 (FR-019, FR-020 consent), 0013 (guardian PIN), 0025 (mobile app)
Updated: 2026-12-24

## Objective

A guardian opens Cendekia on their phone and sees their own children: savings, attendance, published report cards and
announcements. The school decides who gets in. Nobody sees a child whose authority the school has not checked, and
access ends at the next request after the school or the guardian withdraws it.

This is the web step before [0025](0025-mobile-app.md). It uses the same rules for authority and consent, and replaces
the installation key and pairing QR with an invitation and the PIN the guardian already set at the school desk.

## Evidence and assumptions

- 0005 FR-010 lets a guardian act only for a child linked to them in the current unit of the same foundation.
- 0007 keeps authority unverified by default. A phone number, a relationship label or a PIN proves no authority.
- The desk PIN (0013) is set in person after the operator checks who the guardian is. It is therefore the proof that
  the person opening the invitation is the person the operator met.
- Assumption: a guardian has an email address or Google account of their own. An Android phone needs one for its app
  store. Guardians without one keep using the school desk.
- Assumption: siblings are often in two units of one foundation. Each unit checks its own link, as 0025 requires.

## Non-Goals

- Deciding on withdrawals or deductions from the portal. The desk and its PIN stay the only way.
- Fees. The portal shows no bill and no arrears until question 3 of 0019 is answered.
- Accounts across foundations, sign-in by phone number, and one account for two guardians.
- Offline copies of a child's data. The installable app keeps only its own files.

## Requirements

### Getting in

- FR-001: When an operator invites a guardian by email, auth shall create an invitation for that guardian in the
  operator's unit, valid for seven days, only if the guardian has a PIN and may see at least one child there (FR-005).
- FR-002: When the invited person accepts, auth shall require a signed-in identity whose verified email is the invited
  one, and the guardian's PIN. A wrong PIN counts toward the PIN lock of 0013. If any check fails, the system shall
  link nothing.
- FR-003: When the identity already has an active account in the same foundation, such as a teacher whose child attends
  the school, auth shall link the guardian to that account and leave its staff roles unchanged. An account of another
  foundation, a console account and a deactivated account are refused.
- FR-004: An account shall represent at most one guardian per unit, and a guardian shall have at most one account per
  unit. Each unit links separately.

### Seeing a child

- FR-005: For every family request, access shall allow a child only while all of these hold: the account is active and
  linked to the guardian in the child's unit; the guardian has a current link to the child; the authority version in
  force today is verified; the guardian's latest answer to the consent purpose `mobile_view` for that child is
  `given` and names that authority version; and the unit's flag `access.family_portal` is on.
- FR-006: The system shall check FR-005 on every family request without a cache, so that revoking authority, consent,
  the link or the account link ends access at the next request.
- FR-007: When a guardian asks for their children, access shall list only the children FR-005 allows, across all units
  linked to the account.
- FR-008: If a request names any other child, the system shall answer 404 `child-not-found`, whether the child exists,
  belongs to another guardian or another unit, or was visible yesterday.
- FR-009: A family request shall never pass a staff route, and a staff role shall never open a family route. A teacher
  who is also a guardian uses one or the other per request.
- FR-010: When an operator ends an account link, auth shall end it for that unit only and keep the account's other
  links and staff roles.

### Portal

- FR-011: For an allowed child, the portal shall show the savings balance and history, the attendance of a semester,
  published report cards, and announcements published for the school or the child's class.
- FR-012: The portal shall never show another child's data, another guardian's name, contact or decisions, a staff
  note, a draft, or whether a bill is unpaid.
- FR-013: If a module is not active or its data cannot be read, the portal shall say so for that part and keep the rest.
- FR-014: When a link or invitation changes, auth shall record it in the audit log without the email address. When the
  portal returns savings, attendance or a report card, the owning module shall record the read with the role `guardian`.

### On the home screen

- FR-015: The portal shall be installable as an app of its own that opens on `/my-children`. Where the browser can
  start the installation, one button does it; on an iPhone the portal says which two steps to take. The staff
  workspace offers no installation.
- FR-016: When the portal opens without a connection, it shall say so in its own page with a way to try again. That
  page is the only thing the portal keeps on the device: no answer of the API, no page with a name in it, and no code
  of the app itself.
- FR-017: If somebody closes the offer to install, then that device shall not see it again. An installed portal never
  shows it.

## Business Rules

- BR-001: One parent's refusal does not close the portal for the other: `mobile_view` is each guardian's own answer
  for their own view. A court order that limits a parent is recorded by revoking that parent's authority.
- BR-002: The database decides last. A family request runs as the role `cendekia_family`, which can read only the
  tables and columns granted to it, and only rows of the one child ([ADR 0021](../adrs/0021-give-family-requests-their-own-scope-and-database-role.md)).
- BR-003: On a shared phone, signing out removes every loaded answer. No child data is written to the device.
- BR-004: Savings show only money the school has counted. Cash still on its way to the treasurer does not appear
  until it is counted.
- BR-005: Attendance covers the semester of the child's newest mark, so a holiday between semesters does not empty the
  page. The newest accepted revision of a day decides. If the school later declares a marked day a holiday, the report
  card leaves that day out and this list still shows it.
- BR-006: A register holds a whole class in one record. A guardian's request therefore never reads the register; a
  database function returns the marks of the one child.

## Quality Requirements

- NFR-001: A page of the portal shows its first useful content within 5 seconds at 512 kbit/s and 400 ms round trip.
- NFR-002: Acceptance shares the rate limit of staff invitations: 10 attempts a minute per address and per identity.

### User Experience

- UX-001: `Undang wali` on the guardian's page lists what is still missing, such as `PIN belum dibuat` or
  `Persetujuan belum dicatat`, with a link to where it is done.
- UX-002: `/undangan-wali` names the school, asks for the six-digit PIN, and says to visit the school desk when it is
  forgotten or locked.
- UX-003: The home page shows one card per child. With one child it opens directly on that child.
- UX-004: A guardian who can no longer see any child reads `Belum ada data anak yang bisa ditampilkan. Hubungi sekolah.`
  The page gives no reason, because the reason can concern the other parent.
- UX-005: A report card opens as text that fits a phone. The printed sheet comes from the school.
- UX-006: The offer to install stands below the children's data, never over it, and nothing opens by itself.

## Contract

| Operation                   | Method and path                                       | Permission                          | Scope   |
| --------------------------- | ----------------------------------------------------- | ----------------------------------- | ------- |
| `getGuardianAccess`         | GET /auth/guardian-access/{guardianId}                | `auth.guardian_account_link.read`   | unit    |
| `inviteGuardian`            | POST /auth/guardian-invitations                       | `auth.guardian_pairing.confirm`     | unit    |
| `revokeGuardianInvitation`  | POST /auth/guardian-invitations/{invitationId}/revoke | `auth.guardian_pairing.confirm`     | unit    |
| `revokeGuardianAccess`      | POST /auth/guardian-access/{linkId}/revoke            | `auth.guardian_account_link.revoke` | unit    |
| `inspectGuardianInvitation` | POST /auth/guardian-invitations/inspect               | `auth.invitation.inspect`           | public  |
| `acceptGuardianInvitation`  | POST /auth/guardian-invitations/accept                | `auth.invitation.accept`            | account |
| `listMyChildren`            | GET /access/my-children                               | `access.mobile_child.read`          | account |
| `getChildSavings`           | GET /finance/family/savings                           | `finance.account.read`              | child   |
| `getChildAttendance`        | GET /attendance/family/attendance                     | `attendance.guardian_day.read`      | child   |
| `listChildReportCards`      | GET /grading/family/report-cards                      | `grading.report_card.read`          | child   |
| `listChildAnnouncements`    | GET /communication/family/announcements               | `communication.announcement.read`   | child   |

Reads of one child take the header `X-Child-ID`. Their paths are `/<module>/family/...` and belong to the module that
owns the record. A module or flag that is off answers 403 with a title the portal shows in that part. Savings that were
never opened answer 404 `savings-not-opened`.

## Acceptance criteria

- AC-001 (FR-001): an operator cannot invite a guardian without a PIN, without verified authority or without consent.
- AC-002 (FR-002): another email, a wrong PIN, an expired, revoked or used link each link nothing.
- AC-003 (FR-003): a teacher accepts and keeps their roles; an account of another foundation is refused.
- AC-004 (FR-005, FR-008): a guardian gets the same 404 for another family's child, a child of another unit and an
  unknown ID.
- AC-005 (FR-006): after authority, consent, the family link or the account link ends, the next request is refused.
- AC-006 (FR-007): a guardian with children in two linked units sees both; a unit that did not link them adds nothing.
- AC-007 (FR-009): a guardian's session gets 403 on every staff operation, and a treasurer's gets 404 on a family one.
- AC-008 (BR-002): as `cendekia_family`, the database returns no row of another child and no other table.
- AC-009 (FR-011, FR-012): the live portal shows the four parts at 360 and 1280 px, and no other child's name.
- AC-010 (FR-015): the browser reports no obstacle to installing the portal, and the staff workspace has no manifest.
- AC-011 (FR-016): without a connection a guardian reads the offline page, and the device holds nothing else.
- AC-012 (FR-017, UX-006): a closed offer stays closed, and an installed portal shows none.

## Why an installable page before the mobile app

- Chrome offers the installation itself only for a manifest with a name, two icons, a start address and a display mode,
  and a worker that answers requests ([Chrome](https://developer.chrome.com/blog/update-install-criteria),
  [web.dev](https://web.dev/articles/install-criteria)). The worker here does that and nothing more.
- An app on an iPhone's home screen does not share the session of Safari
  ([WebKit 181849](https://bugs.webkit.org/show_bug.cgi?id=181849)), so a guardian signs in once more there. The
  portal says so before they start.
- 0025 allows a copy of a child's data on the device only with a device key, a time limit and a remote wipe. A web page
  has none of these, so the installed portal keeps no data and BR-003 stands.

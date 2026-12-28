# 0038. Student accounts

Status: Adopted for build under Fariz's delegation, 2026-12-24; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.4.0
Epics: EP-31
Modules: auth, access, audit, people, privacy, attendance, grading, communication, apps/frontend/web
Depends on: 0003 (accounts), 0005 (roles), 0007 (students and authority), 0009 (FR-019, FR-020 consent), 0036 (family scope)
Updated: 2026-12-24

## Objective

A school that wants to can let a student sign in with an email address the school already manages. The student sees
their own attendance, published report cards and announcements, and nothing else. A parent agrees first while the
student is under 18, and can take that back. Assignments and exams on screen build on the same answer to one question:
which student is signed in, and in which class.

## Evidence and assumptions

- Schools can download the user IDs of the `belajar.id` accounts that the ministry gives students, and hand them out.
  Those are Google accounts, so a student has an address the school knows without collecting a private one.
- Government Regulation 17 of 2025 on protecting children in electronic systems requires a parent's agreement for a
  child's account and sets stricter limits for younger children. Which risk class Cendekia falls in, and whether a
  school may give the agreement, has not been checked by a lawyer. See the open questions.
- 0009 records consent per child, guardian and purpose, with evidence, and ends it on withdrawal.
- 0036 already gives a request the scope of one child and a database role that reads nothing by default.
- Assumption: a student does not share their school email address with a parent. An address that belongs to a
  guardian or staff account is refused.

## Non-Goals

- Messages, leave notices, savings, fees and consent for students. They stay with the guardian.
- Contact between students, public profiles, photos and any content from outside the school.
- Passwords chosen or reset by the school, sign-in by student number, and inviting a whole class at once.
- Assignments and exams. Their modules use the contract below.

## Requirements

### Getting in

- FR-001: When an operator invites a student by email, auth shall create an invitation for that student in the
  operator's unit, valid for seven days, only if the student may have an account now (FR-005).
- FR-002: When the invited person accepts, auth shall require a signed-in identity whose verified email is the invited
  one, and the student's date of birth. If any check fails, the system shall link nothing.
- FR-003: If the date of birth is wrong five times, auth shall revoke the invitation. A count survives a failed
  request.
- FR-004: An account of a student shall be nobody else's: auth shall refuse an identity that has a staff, board,
  console or guardian account, and shall refuse a student's account for a guardian or staff invitation. A student
  account of the same foundation may be linked again in another unit. A student has at most one account per unit.

### Seeing oneself

- FR-005: For every request of a student, access shall allow only the linked student, and only while all of these hold:
  the account is active and linked in the unit; the student is active there; the unit's flag `access.student_accounts` is
  on; and the student is 18 or older, or a guardian with authority verified today has `given` as the latest answer to
  the consent purpose `student_account`.
- FR-006: The system shall check FR-005 on every request without a cache.
- FR-007: A student shall hold only `attendance.guardian_day.read`, `grading.report_card.read` and
  `communication.announcement.read`, each for themselves. Every other family permission shall be refused.
- FR-008: A request that names any other child shall answer 404 `child-not-found`, as for a guardian.
- FR-009: `listMyChildren` shall return the student themself with `self` true.
- FR-010: When an operator ends the access, auth shall end it for that unit from the next request on.
- FR-011: Audit entries and reads by a student shall carry the actor kind `student`. Invitations and links are audited
  without the email address or the date of birth.

### What other modules build on

- FR-012: `tenancy.PupilFrom(ctx)` shall return the student and their class today when, and only when, the signed-in
  person is that student. For a guardian, a member of staff and a job it shall return nothing.
- FR-013: `tenancy.family_pupil()` shall return the same student inside the database, and null for a guardian. A table
  that only the student may write to uses it in its policy, so a guardian cannot hand in work in the child's name.

## Business Rules

- BR-001: One guardian's consent is enough, and it ends when that guardian withdraws it, loses authority or is
  unlinked, unless another guardian also agreed. When parents disagree, the school ends the access.
- BR-002: On the 18th birthday, counted in Asia/Jakarta, the parent's answer stops deciding. The student decides then
  by accepting or by asking the school to end the access.
- BR-003: The student never learns why access is closed: the reason can concern a parent.
- BR-004: Attendance shows a student the same days as the guardian, without the question to explain an absence.

## User Experience

- UX-001: The student's page shows the card `Akun siswa`: what is missing, the invitation, or the access. While consent
  is missing, it links to where the school records it.
- UX-002: `/undangan-siswa` names the school and asks for the date of birth. It never shows the student's name.
- UX-003: The portal opens directly on the student's own page. It speaks to the student: `Data saya`.
- UX-004: A student whose access is closed reads `Belum ada data yang bisa ditampilkan. Hubungi sekolah.`

## Contract

| Operation                  | Method and path                                      | Permission                         | Scope   |
| -------------------------- | ---------------------------------------------------- | ---------------------------------- | ------- |
| `getStudentAccess`         | GET /auth/student-access/{studentId}                 | `auth.student_account_link.read`   | unit    |
| `inviteStudent`            | POST /auth/student-invitations                       | `auth.student_account_link.create` | unit    |
| `revokeStudentInvitation`  | POST /auth/student-invitations/{invitationId}/revoke | `auth.student_account_link.create` | unit    |
| `revokeStudentAccess`      | POST /auth/student-access/{linkId}/revoke            | `auth.student_account_link.revoke` | unit    |
| `inspectStudentInvitation` | POST /auth/student-invitations/inspect               | `auth.invitation.inspect`          | public  |
| `acceptStudentInvitation`  | POST /auth/student-invitations/accept                | `auth.invitation.accept`           | account |

Only the operator holds the three new permissions. Acceptance shares the rate limit of the other invitations.

## Acceptance criteria

- AC-001 (FR-001, FR-005): without consent, with withdrawn consent or for a student who left, no invitation is made; a
  student of 18 needs no consent.
- AC-002 (FR-002, FR-003): another email, a wrong date, an expired, revoked or used link each link nothing; the fifth
  wrong date ends the invitation.
- AC-003 (FR-004): a guardian's and a teacher's identity cannot take a student invitation, and a student's identity
  cannot take a guardian or staff invitation.
- AC-004 (FR-005, FR-006, FR-010): after the consent, the student's status, the flag or the link ends, the next request
  is refused.
- AC-005 (FR-007, FR-008): a student reads their own attendance, report cards and announcements, gets 403 on savings,
  messages, leave notices and staff operations, and 404 for a classmate.
- AC-006 (FR-012, FR-013): the contract and the database function name the student for the student, and nobody for that
  student's guardian.
- AC-007 (FR-011): the trail names a student as `student`, and holds no address and no date of birth.
- AC-008: the office invites, the student enters and reads, and the office ends the access on the live stack at 360 and
  1280 px.

## Open questions

1. Does Cendekia need the low-risk self-assessment of Government Regulation 17 of 2025 before a school opens student
   accounts, and does recorded consent on paper satisfy it for children under 13? Owner: Fariz with a lawyer. Until it
   is answered, `access.student_accounts` stays off for every school.
2. Must both parents agree when both have verified authority? BR-001 assumes one is enough. Owner: Fariz.

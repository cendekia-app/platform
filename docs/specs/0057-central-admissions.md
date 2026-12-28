# 0057. Central admissions

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.8.0
Epics: EP-61
Modules: admission, people, org, access, audit, apps/frontend/web
Depends on: 0024 (waves and decisions), 0039 (online applications), 0036 (family portal), 0054 (foundation view)
Updated: 2026-12-25

## Objective

A foundation keeps its own children. A pupil who finishes the kindergarten goes to the primary school of the same foundation without
the family typing everything again, in a wave that opens before the public one. Other families find every school of the foundation on one
page. The board sees which school fills up and which one does not while there is still time to act.

## Evidence and assumptions

- Private foundations run a separate track for their own pupils. Ibadurrahman gives pupils of its RA, SDIT and SMPIT a track without a test, with its own
  days in October and November ([page](https://si.ibadurrahman.sch.id/spmb)). Al Muslim has a track for pupils who go on to its next level
  ([page](https://almuslim.sch.id/registration/)). Garuda Cendekia sends its own pupils the link by letter and closes the track early
  ([questions](https://psb.garudacendekia.sch.id/faq/)). So the advantage is **an earlier wave with its own seats**, not a higher rank. 0024/BR-003 stays.
- These pages come from web search results of 25 December 2026, not from talks with the schools.
- Permendikdasmen 3 of 2025 knows four routes for public schools and none for a foundation. Public schools stay outside, as in 0024.
- Assumption: the school a child attends now knows the child, so an application sent from there needs no other proof.

## Non-Goals

- Moving a pupil in the middle of a year. 0007 has transfers between units.
- Discounts for own pupils. The school gives a relief in fees (0019).
- One form for several schools at once, and moving seats between waves or schools by itself.
- Telling a school where else in the foundation a child applied.

## Requirements

- FR-001: When an operator prepares a wave, admission shall ask whether it is for everyone or for pupils of the foundation only. The answer is fixed
  when the wave opens. A wave for pupils of the foundation is not on a public page and refuses a public form. The school needs a page address first, because a family follows its
  application there.
- FR-002: When an operator of the foundation's office publishes the page of the foundation with an address and a name, admission shall show at
  `/daftar/yayasan/{address}` each school of the foundation whose own page is published, with its open waves. Each leads to the form of that
  school. An unpublished, unknown or switched-off page gives one and the same answer.
- FR-003: When an operator opens the list of next schools, admission shall show the waves of the other schools of the foundation that accept applications
  online today, for everyone and for own pupils.
- FR-004: When an operator sends pupils to such a wave and confirms that each guardian agreed, admission shall make a submission (0039) of each active
  pupil with the fields of 0024/FR-003 from the school's own records and the primary guardian. It shall return a code per pupil once, for the
  guardian. A pupil without a guardian or phone, and one already sent to the wave, is left out with the reason. The others still go.
- FR-005: When a guardian with verified authority opens their child in the family portal, admission shall show the same waves and send the child after the
  guardian agrees. The guardian is the one on the submission and gets the code, to add photos of documents (0039/FR-005).
- FR-006: The school of origin and each guardian with verified authority for the child shall see where the application stands. The guardian may take
  an offered seat or withdraw, under 0039/FR-009.
- FR-007: When the receiving office opens a submission that came this way, admission shall name the school of origin. Everything else follows 0039.
- FR-008: When the board opens admissions of the foundation, admission shall show for each school and wave the seats, the applicants, those that wait online,
  the seats held, the pupils enrolled and how many came from the foundation, without names.

## Business Rules

- BR-001: Order and seats follow 0024. Coming from the foundation never changes a rank inside a wave.
- BR-002: A submission crosses to the other school only by an act of the office or the guardian for that child and that wave, with consent.
- BR-003: The school of origin sees the state, the reason and the last day. It sees no score, no place of others and no note of the other office.
- BR-004: A pupil has at most one live application per wave from their school. After a withdrawal the pupil may be sent again.
- BR-005: A school takes part, as origin, as receiver or in the overview, only while `admission.central` is on for it. It is off by default.

## Quality Requirements

- NFR-001: Sending 40 pupils answers within 5 seconds.
- NFR-002: The same request sent twice makes one submission per pupil. The newest code works.
- NFR-003: The public page keeps 0039/NFR-001: an unknown visitor reads published pages and their open public waves only.
- NFR-004: A student who signed in as themself cannot send or answer.

### User Experience

- UX-001: The office sends a class in three steps: the wave, the pupils, the check. Pupils who cannot go show what is missing before sending.
- UX-002: After sending, the codes stand beside the names, to copy or print for the guardians.
- UX-003: The guardian sees one sentence on the child's page and types nothing.
- UX-004: Everything works at 360 and 1280 px, by keyboard and with a screen reader.

## Contract

Base `/api/v1/admission`.

| Operation                 | Method and path                                      | Scope      | Permission                      |
| ------------------------- | ---------------------------------------------------- | ---------- | ------------------------------- |
| `getCentralPage`          | `GET /central-page`                                  | unit       | `admission.central_page.read`   |
| `saveCentralPage`         | `PUT /central-page`                                  | unit       | `admission.central_page.update` |
| `showCentralPage`         | `GET /central-pages/{address}`                       | public     | `admission.portal.read`         |
| `listOnwardWaves`         | `GET /onward-waves`                                  | unit       | `admission.onward.read`         |
| `listOnwardApplications`  | `GET /onward-applications`                           | unit       | `admission.onward.read`         |
| `checkOnwardPupils`       | `GET /onward-checks`                                 | unit       | `admission.onward.read`         |
| `sendOnwardApplications`  | `POST /onward-applications`                          | unit       | `admission.onward.create`       |
| `getChildOnward`          | `GET /family/onward-applications`                    | child      | `admission.onward.read`         |
| `sendChildOnward`         | `POST /family/onward-applications`                   | child      | `admission.onward.create`       |
| `answerChildOnward`       | `POST /family/onward-applications/{onwardId}/answer` | child      | `admission.onward.respond`      |
| `getFoundationAdmissions` | `GET /foundation/admissions`                         | foundation | `admission.central.read`        |

### Errors

| Code             | Status | Title                                                       | When                    |
| ---------------- | ------ | ----------------------------------------------------------- | ----------------------- |
| `central-off`    | 409    | Pendaftaran satu yayasan belum dinyalakan untuk sekolah ini | BR-005                  |
| `not-the-office` | 409    | Halaman yayasan diatur dari kantor yayasan                  | FR-002                  |
| `onward-refused` | 409    | Murid ini belum bisa didaftarkan                            | FR-005, with the reason |

`page-not-found`, `address-taken`, `online-closed`, `submission-state`, `offer-expired` and the general ones are those of 0024 and 0039.

## Data

| Table          | Holds                                                                                                    |
| -------------- | -------------------------------------------------------------------------------------------------------- |
| `central_page` | Address, name and state of the foundation's page, kept by its office                                     |
| `onward`       | At the school of origin: which pupil went to which wave and submission, by whom. No details of the child |

`intake` gains `audience`, and `submission` the school of origin with its name. The family role reads the `onward` rows of its child.

## Threat model

| Risk                                                  | Control                                                                                 |
| ----------------------------------------------------- | --------------------------------------------------------------------------------------- |
| A school reads pupils of another school               | BR-002: data goes one way, by the school that has the pupil. The receiver has no search |
| A school pretends that a child is a pupil             | The origin comes from the caller's scope, never from the request                        |
| A guardian sends or answers for a child of others     | The child scope of 0036 decides on every request. The row must belong to that child     |
| A public visitor finds waves that are not for them    | FR-001 in the policy of the visitor's database role, not only in the list               |
| The origin learns why another office doubted a family | BR-003                                                                                  |

## Acceptance Criteria

- AC-001 (FR-001, NFR-003): a wave for own pupils is on no public page, a public form for it is refused, and the visitor's role does not read it.
- AC-002 (FR-002): the page of the foundation lists published schools only; a unit that is not the office cannot save it.
- AC-003 (FR-003, FR-004, BR-004, NFR-002): the office sends a class; a pupil without a phone stays with the reason; a repeat makes nothing new; after a
  withdrawal the pupil can go again.
- AC-004 (FR-005, FR-006, NFR-004): a guardian sends their child and takes the seat; another guardian and the student themself cannot.
- AC-005 (FR-007, BR-003): the receiving office reads the school of origin; the origin reads the state and nothing else.
- AC-006 (FR-008): the board reads counts per school, without schools that do not take part.
- AC-007 (BR-005): with the flag off every operation refuses, and nothing crosses.
- AC-008 (UX-001 to UX-004): a class goes from one school to the next, the family takes the seat and the board sees it, on the real API at 360
  and 1280 px.

## Open Questions

- For Fariz: is the consent the origin school records enough to give a child's data to another school of the same foundation? Built as: yes for the wave the
  guardian chose, and the flag stays off until the privacy assessment of EP-18 says so.
- For Fariz: may the overview of the board also show which wave prices apply? Built as: no.

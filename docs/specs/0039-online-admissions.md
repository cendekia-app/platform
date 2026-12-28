# 0039. Online admissions for families

Status: Adopted for build under Fariz's delegation, 2026-12-24; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.4.0
Epics: EP-30
Modules: admission, org, access, audit, apps/frontend/web
Depends on: 0024 (the office part), 0005 (roles), 0009 (consent and retention)
Updated: 2026-12-24

## Objective

A family applies to a school from a phone, without an account: they fill in one form, add photos of the documents the
school asks for, and get a private code. With the code they see where the application stands, fix what the office sent
back, and take the seat when it is offered. The office checks each family once, and a family that applied online enters
the same wave, order and decision as one that came to the counter. This is part two of 0024.

## Evidence and assumptions

- Regional intake sites give families a PIN or token, and a common failure is a PIN that never arrives because the phone
  number changed ([Koran Jakarta, June 2026](https://koran-jakarta.com/2026-06-04/pin-spmb-belum-masuk-ini-penyebab-dan-cara-ceknya)).
  A code shown on the screen needs no message and no provider.
- Result pages of such sites often ask for a registration number, NISN or birth date and then show the child's name and
  outcome ([Liputan6](https://www.liputan6.com/hot/read/8196184/link-pengumuman-spmb)). Classmates and neighbours know
  those facts, so they are not used as a key here.
- OWASP advises generated file names, a short list of formats and limits on size for uploads
  ([cheat sheet](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html)).
- Assumption: families photograph their documents. JPEG and PNG are enough, and neither can carry a script or macro.
- Many families share one mobile network address, so a limit per address has to leave room for them.

## Non-Goals

- Confirming the phone number by message, notices outside Cendekia and Turnstile. Each needs a provider.
- Fees, tests, routes of public schools, and a public list of names, as in 0024.
- An account for applicants. A guardian gets one after the child is a student (0036).
- Following an application that was made at the counter.

## Requirements

- FR-001: When an operator publishes the online page with an address of their choice, admission shall show the school's
  name and its open waves at `/daftar/{address}`. An address is 3 to 40 lower-case letters, digits and hyphens and is
  unique across Cendekia. When the page is unpublished, the flag is off or the address is unknown, then the page shall
  give one and the same answer.
- FR-002: When a family sends the form for an open wave between its first and last day, with the consent, admission shall
  save a submission and show a code of 16 characters once. The form has the fields of 0024/FR-003. Admission stores a
  digest of the code only. Sending the same request again shall give the same submission a new code.
- FR-003: If the child may already have applied, then admission shall accept the submission in the same way and tell the
  office only.
- FR-004: When somebody has the code, admission shall show the wave, the child's name, the state, what the office wrote
  and what the family can do next. A wrong, old or erased code gets one and the same answer.
- FR-005: While a submission waits or was sent back, the family may correct the form and add, replace or remove one photo
  per document of the wave. A photo is JPEG or PNG, at most 2 MB and 40 megapixels, and its content must match. The
  family sees that a photo is there, not the photo.
- FR-006: When an operator opens a submission, admission shall show the form, the photos through links that expire, and
  whether the child may already have applied. The read is audited.
- FR-007: When an operator takes a submission in, admission shall make an application of it with the next number, the
  consent of the family and the originals the operator says they saw, under the rules of 0024/FR-003. The wave may
  have reached its last day or be closed, because the family applied in time.
- FR-008: When an operator sends a submission back or refuses it, admission shall keep the reason and show it to the
  family. The family sends a corrected submission in again.
- FR-009: While the application has an offer, the family may take the seat or give it up with the code, on or before the
  last day. While the application waits, or its seat is taken, they may withdraw. Admission shall record that the family
  did it.
- FR-010: When a family lost the code, an operator who knows them at the counter may make a new one. The old code stops
  working and the change is audited.
- FR-011: When 0024/FR-013 erases a wave, admission shall erase the details, the code and the photos of its submissions
  too, and the photos of children who were enrolled.

## Business Rules

- BR-001: A submission holds no seat and no number. Only an application does.
- BR-002: `registered` in 0024/BR-003 ranks by the time the family applied: the submission's time for a family that
  applied online, the time at the counter for the others. The number breaks a tie.
- BR-003: One address may send 10 forms in 10 minutes and make 60 requests with a code in one minute. A wave holds at
  most 20 waiting submissions for each seat, and never fewer than 200.
- BR-004: Nothing in an answer to somebody without a code depends on who applied.

## Quality Requirements

- NFR-001: An online request runs under a database role that can read the published page, its open waves and the one
  submission the code belongs to, and nothing else. Two steps run on the office's side instead: counting the waiting
  submissions of a wave, and an answer to an offer, which moves that one application under the wave's lock.
- NFR-002: Two families, or a family and the office, who act on one application at once cannot both succeed.
- NFR-003: Codes, names and phone numbers never reach logs, addresses, events or audit entries.

### User Experience

- UX-001: The form opens one part at a time (0059/FR-010). Photos are made smaller on the phone before they are sent, which also removes
  the place where they were taken.
- UX-002: The code page asks the family to keep the code and can copy it. The link to follow the application carries the
  code after `#`, so it reaches no server log.
- UX-003: The status page opens with one sentence: what is happening and what the family has to do.
- UX-004: The wave page of the office shows how many online applicants wait. The queue starts with the oldest.
- UX-005: Everything works at 360 and 1280 px, by keyboard and with a screen reader.

## Contract

Base `/api/v1/admission`. Family operations are public and never cached; the code travels in `X-Application-Code`.

### Operations (`admission`)

| Operation              | Method and path                                | Permission                          |
| ---------------------- | ---------------------------------------------- | ----------------------------------- |
| `getAdmissionPage`     | `GET /pages/{address}`                         | `admission.portal.read`             |
| `submitApplication`    | `POST /pages/{address}/submissions`            | `admission.own_application.create`  |
| `getOwnApplication`    | `GET /own-application`                         | `admission.own_application.read`    |
| `updateOwnApplication` | `PUT /own-application`                         | `admission.own_application.update`  |
| `putOwnDocument`       | `PUT /own-application/documents/{document}`    | `admission.evidence.create`         |
| `removeOwnDocument`    | `DELETE /own-application/documents/{document}` | `admission.evidence.create`         |
| `answerOwnOffer`       | `POST /own-application/answer`                 | `admission.own_application.respond` |
| `getAdmissionPortal`   | `GET /portal`                                  | `admission.intake.read`             |
| `saveAdmissionPortal`  | `PUT /portal`                                  | `admission.portal.update`           |
| `listSubmissions`      | `GET /intakes/{intakeId}/submissions`          | `admission.application.read`        |
| `getSubmission`        | `GET /submissions/{submissionId}`              | `admission.application.read`        |
| `takeSubmission`       | `POST /submissions/{submissionId}/take`        | `admission.application.review`      |
| `returnSubmission`     | `POST /submissions/{submissionId}/return`      | `admission.application.review`      |
| `refuseSubmission`     | `POST /submissions/{submissionId}/refuse`      | `admission.application.review`      |
| `renewSubmissionCode`  | `POST /submissions/{submissionId}/code`        | `admission.application.review`      |

The office operations sit behind `admission.office` and everything here behind `admission.online`, off by default.

### Errors

| Code                        | Status | Title                                                    | When             |
| --------------------------- | ------ | -------------------------------------------------------- | ---------------- |
| `page-not-found`            | 404    | Halaman pendaftaran tidak ditemukan                      | FR-001, FR-002   |
| `own-application-not-found` | 404    | Kode pendaftaran tidak cocok                             | FR-004           |
| `online-closed`             | 409    | Gelombang ini tidak menerima pendaftaran online saat ini | FR-002, BR-003   |
| `submission-state`          | 409    | Status pendaftaran sudah berubah                         | FR-005 to FR-010 |
| `photo-invalid`             | 422    | Foto harus JPEG atau PNG, paling besar 2 MB              | FR-005           |
| `address-taken`             | 409    | Alamat ini sudah dipakai                                 | FR-001           |
| `rate-limited`              | 429    | Terlalu banyak permintaan. Coba lagi sebentar.           | BR-003           |

`offer-expired`, `application-state`, `application-duplicate` and the general ones are those of 0024.

## Data

| Table                 | Holds                                                                                      |
| --------------------- | ------------------------------------------------------------------------------------------ |
| `portal`              | The address of a unit's page, the school's name on it, and whether it is published         |
| `submission`          | One form: code digest, child, guardian, consent, state, reason, the application made of it |
| `submission_document` | One photo per document: storage key, type, size, time                                      |

`application` gains `applied_at`, and `application_event` may have no staff member when the family acted. The role
`cendekia_applicant` holds column grants and policies on these tables only.

## Behaviour

```mermaid
stateDiagram-v2
    [*] --> draft: family saves the first step
    draft --> waiting: family sends the form
    waiting --> returned: office, with a reason
    returned --> waiting: family corrects it and sends it again
    waiting --> taken: office makes an application
    waiting --> refused: office, with a reason
    waiting --> withdrawn: family
    returned --> withdrawn: family
```

After `taken` the family sees the state of the application itself.

## Threat model

| Risk                                          | Control                                                                                   |
| --------------------------------------------- | ----------------------------------------------------------------------------------------- |
| Somebody finds out who applied                | BR-004, FR-003, a code of 80 random bits, one answer for every wrong code                 |
| Guessing codes                                | BR-003 and the length of the code; a digest in the database                               |
| Floods of false forms                         | BR-003, BR-001; the office refuses them; the principal closes the page                    |
| A harmful file                                | Two image formats, checked by content and size, generated names, opened from storage only |
| A flaw in a public query opens a whole school | NFR-001                                                                                   |
| A code is seen by others                      | Shown once, never in an address sent to a server, FR-010                                  |
| Photos of family papers linger                | FR-011; the family can remove them until the office decides                               |

## Acceptance Criteria

- AC-001 (FR-001): an unknown, an unpublished and a switched-off page answer the same; an address belongs to one unit.
- AC-002 (FR-002, FR-003, BR-004): a submission returns a code; a child who already applied gets the same answer; no
  consent, a closed wave and a full wave are refused; a repeated request keeps one submission and the newest code works.
- AC-003 (FR-004, NFR-001): a code opens its own submission only; the role itself reads no other row, phone or table.
- AC-004 (FR-005): a wrong type, a renamed file, a large file and a document the wave does not ask for are refused; a
  replaced photo leaves nothing behind.
- AC-005 (FR-006 to FR-008): the office sees the photos and the possible double; taking makes one application with the
  family's consent; sending back and refusing show the reason to the family.
- AC-006 (FR-009, NFR-002): a family takes an offered seat, cannot after the last day, and can withdraw.
- AC-007 (BR-002): a family that applied online first ranks first, whatever its number.
- AC-008 (FR-010, FR-011): a new code ends the old one; erasing leaves no details, code or photo.
- AC-009 (BR-003): the limits answer 429 with `Retry-After`.
- AC-010 (UX-001 to UX-005): a family applies, corrects, and takes the seat, and the office does its part, on the real
  API at 360 and 1280 px.

## Open Questions

- For Fariz: may a school open this page before the privacy assessment of EP-18? Built as: no, the flag stays off.
- For Fariz: which provider confirms a phone number or keeps robots out? Until one is chosen, floods are limited by
  BR-003 only.
- For Fariz: the retention of 180 days in 0024 now also covers photos of a family card. Is that short enough?

## Changes

- 24 December 2026: first version. It replaces "Part two" of 0024, which planned a contact code by message, a scan of
  every file and Turnstile. (1) A code on the screen replaces the message. (2) Photos only, so there is no document
  format to scan. (3) A submission is not an application until the office takes it in, so false forms never touch the
  numbers, seats or order. (4) 0024/BR-003 ranks by the time a family applied.

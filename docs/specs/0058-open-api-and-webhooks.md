# 0058. Open API and webhooks

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.8.0
Epics: EP-63
Modules: integration (new), org, people, roster, attendance, access, audit, apps/frontend/web
Depends on: 0005 (permissions), 0007 (students), 0011 (attendance)
Updated: 2026-12-25

## Objective

A school connects Cendekia to a system it already uses, such as a library, a learning platform or its own website, without typing the student
list twice and without giving anyone a staff account. The principal knows who receives data, why, and can end it in one step.

## Evidence and assumptions

- The PRD keeps the contracts of the app unpublished against scraping and cloning. A public API is therefore a contract of its own, not the same operations
  with another key.
- The signature follows [Standard Webhooks](https://github.com/standard-webhooks/standard-webhooks/blob/main/spec/standard-webhooks.md), so that receivers can
  use an existing library.
- Assumption: a school wants to read classes, students and absences first. No school has been asked yet.

## Non-Goals

- Writing through the API. A mistake in another system would then change school records.
- National numbers, birth dates, addresses, guardians, marks, health, counselling and money.
- A marketplace of apps, OAuth, or keys that work for several schools.

## Requirements

- FR-001: When an operator asks for a key, integration shall record who receives the data, for what, which data and until when, and show the key once.
  A key lasts at most 366 days.
- FR-002: A live key shall answer nothing until the principal approves it. The person who asked cannot approve.
- FR-003: When an operator or the principal ends a key, integration shall refuse the next request with it.
- FR-004: When a request carries a valid live key, integration shall answer from the records of the key's school, only for the data the key was given.
- FR-005: A test key needs no approval, reads no record of any school and answers with a fixed sample school, so that a developer can build before the principal decides.
- FR-006: Integration shall keep of each request the time, the key, the operation, the answer's status and how long it took, for 30 days. The operator
  and the principal can read this. A request refused for its rate is not kept, and when the line cannot be written the request is not answered.
- FR-007: When an operator adds an address for messages, integration shall show the signing secret once and send a message there for every event the operator chose.
- FR-008: A message shall name the event and the IDs only. The receiver reads the rest with a key. An import of a whole list sends no messages; the
  receiver reads the lists after it.
- FR-009: If an address does not answer with a 2xx status within 10 seconds, then integration shall try again after 1 and 5 minutes, half an hour, and 2, 6, 12 and 24 hours. After the
  last failure it stops the address, and the operator sees why.
- FR-010: The operator can send a test message, read the last deliveries, and start or stop an address.

## Business Rules

- BR-001: Everything belongs to one school. A key never says or accepts which school it is for.
- BR-002: The open API only reads.
- BR-003: An address starts with `https://`, uses the standard port and leads to a public network address, checked again at the moment of each connection.
  Redirects are not followed.
- BR-004: An address that fails never delays another address, another school or any other event.
- BR-005: Everything stays off for a school until `integration.api` is on for it. It is off by default. Turning it off silences every key and message within a minute.
- BR-006: Within version 1 a field or operation of the open API is added, never renamed, removed or given another meaning.

## Quality Requirements

- NFR-001: Only a digest of a key is stored, and the signing secret only encrypted.
- NFR-002: A key may ask 120 times a minute. An address on the internet that sends wrong keys may try 30 times a minute.
- NFR-003: An unknown, expired, ended or unapproved key, and a school where the API is off, all get the same answer.
- NFR-004: A message leaves within 10 seconds of the change while the worker runs.
- NFR-005: A receiver may get a message twice and recognises it by its ID.

### User Experience

- UX-001: The operator asks for a key in three steps: the receiver and purpose, the data in plain words, the check. The key is shown once, with a copy button.
- UX-002: The principal sees the request among the things that wait for them, with the receiver, the purpose and the data.
- UX-003: The page shows for each key when it was last used and when it ends, and for each address whether messages arrive.
- UX-004: Everything works at 360 and 1280 px, by keyboard and with a screen reader.

## Contract

Base `/api/v1/integration`. The first group is for the school, the second is the open API.

| Operation               | Method and path                                  | Scope  | Permission                   |
| ----------------------- | ------------------------------------------------ | ------ | ---------------------------- |
| `listApiKeys`           | `GET /keys`                                      | unit   | `integration.key.read`       |
| `createApiKey`          | `POST /keys`                                     | unit   | `integration.key.create`     |
| `approveApiKey`         | `POST /keys/{keyId}/approve`                     | unit   | `integration.key.approve`    |
| `revokeApiKey`          | `POST /keys/{keyId}/revoke`                      | unit   | `integration.key.revoke`     |
| `listApiCalls`          | `GET /keys/{keyId}/calls`                        | unit   | `integration.key.read`       |
| `listWebhooks`          | `GET /webhooks`                                  | unit   | `integration.webhook.read`   |
| `createWebhook`         | `POST /webhooks`                                 | unit   | `integration.webhook.create` |
| `switchWebhook`         | `POST /webhooks/{webhookId}/switch`              | unit   | `integration.webhook.update` |
| `testWebhook`           | `POST /webhooks/{webhookId}/test`                | unit   | `integration.webhook.update` |
| `listWebhookDeliveries` | `GET /webhooks/{webhookId}/deliveries`           | unit   | `integration.webhook.read`   |
| `readOpenSchool`        | `GET /open/school`                               | public | `integration.open.read`      |
| `listOpenClassGroups`   | `GET /open/class-groups`                         | public | `integration.open.read`      |
| `listOpenSchoolDays`    | `GET /open/school-days`                          | public | `integration.open.read`      |
| `listOpenStudents`      | `GET /open/class-groups/{classGroupId}/students` | public | `integration.open.read`      |
| `listOpenAbsences`      | `GET /open/class-groups/{classGroupId}/absences` | public | `integration.open.read`      |

The open operations take the key in the header `X-API-Key`: `cdk_live_…` or `cdk_test_…`. The `Authorization` header stays with staff sessions.

| Data in a key | Opens                                              |
| ------------- | -------------------------------------------------- |
| `classes`     | the school's name, classes and school days         |
| `students`    | ID, name, school number (NIS) and status per class |
| `attendance`  | days sick, excused and absent per student          |

| Event                    | Data                        |
| ------------------------ | --------------------------- |
| `student.created`        | `studentId`                 |
| `student.status_changed` | `studentId`                 |
| `student.class_changed`  | `studentId`, `classGroupId` |
| `webhook.test`           | nothing                     |

`student.status_changed` also tells that a student moved to another school. `classGroupId` is absent when the student left the class and has no other.
Messages to one address leave one at a time, in no promised order: the receiver reads how things are now.

A message is `{"id", "type", "createdAt", "data"}` with the headers `webhook-id`, `webhook-timestamp` and `webhook-signature`.

### Errors

| Code                | Status | Title                                          | When                                  |
| ------------------- | ------ | ---------------------------------------------- | ------------------------------------- |
| `integration-off`   | 409    | Integrasi belum dinyalakan untuk sekolah ini   | BR-005, for staff                     |
| `key-invalid`       | 401    | Kunci API tidak berlaku                        | NFR-003                               |
| `key-lacks-data`    | 403    | Kunci API ini tidak mencakup data yang diminta | FR-004                                |
| `key-state`         | 409    | Kunci ini sudah diputuskan                     | approving or ending twice             |
| `same-person`       | 403    | Harus disetujui orang lain                     | FR-002                                |
| `address-forbidden` | 422    | Alamat ini tidak bisa dipakai                  | BR-003                                |
| `integration-full`  | 409    | Jumlahnya sudah mencapai batas                 | more than 20 live keys or 5 addresses |
| `webhook-stopped`   | 409    | Alamat ini sedang berhenti                     | testing a stopped address             |
| `not-found`         | 404    | Data tidak ditemukan                           | also for a class of another school    |
| `rate-limited`      | 429    | Terlalu banyak permintaan. Coba lagi sebentar. | NFR-002                               |

## Data

| Table              | Holds                                                                                             |
| ------------------ | ------------------------------------------------------------------------------------------------- |
| `api_key`          | Receiver, purpose, data, digest, last characters, who asked, who approved, who ended it, the days |
| `api_call`         | One row per answered request with a live key: operation, status, duration                         |
| `webhook`          | Address, events, encrypted secret, on or stopped, and why                                         |
| `webhook_delivery` | Event, attempts, the next attempt, the last status                                                |

The digest is looked up by the database role `cendekia_integration`, which sees one key by its digest and nothing else.

## Threat model

| Risk                                             | Control                                                                                |
| ------------------------------------------------ | -------------------------------------------------------------------------------------- |
| One person hands the student list to an outsider | FR-002: two people, a named receiver, a purpose and an end date, all in the audit log  |
| A key leaks                                      | It only reads, ends by itself, shows its last use, and can be ended in one step        |
| A key opens another school                       | The school comes from the key's row, and row-level security applies to every read      |
| Someone tries keys                               | 256 random bits, one answer for every failure, and a limit per address                 |
| An address points into our own network           | BR-003, checked on the resolved address when connecting, so a changed name cannot help |
| Someone forges a message to the receiver         | HMAC-SHA256 over ID, time and body, with a time the receiver can check                 |
| A message leaks a child's data on its way        | FR-008: IDs only                                                                       |

## Acceptance Criteria

- AC-001 (FR-001, FR-002, NFR-001): a key works only after someone else approved it, and the table holds no key.
- AC-002 (FR-003, NFR-003): an ended, expired, unapproved or unknown key and a school with the flag off get the same 401.
- AC-003 (FR-004, BR-001): a key reads its own school, and a class of another school is not found.
- AC-004 (FR-004): a key without `students` is refused the student list.
- AC-005 (FR-005): a test key answers with the sample and never opens a transaction on a school.
- AC-006 (FR-006): the log shows the calls of a key and holds no name or query.
- AC-007 (FR-007, FR-008, NFR-005): a new student produces one signed message with IDs only.
- AC-008 (FR-009, BR-004): a failing address is tried again by the schedule and stops at the end, while another one gets its messages.
- AC-009 (BR-003): private, loopback, link-local and metadata addresses are refused, also when a public name leads there.
- AC-010 (UX-001 to UX-004): the operator asks, the principal approves and a program reads a class on the real API at 360 and 1280 px.

## Open Questions

- For Fariz: which agreement must a school have with a receiver before a key with student data may work? Built as: a named receiver, a purpose and the
  principal's approval. The flag stays off until the privacy assessment of EP-18 answers this.
- For Fariz: is the open API part of every subscription? Built as: not priced, a platform module behind its flag.

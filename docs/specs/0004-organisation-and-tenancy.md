# 0004. Organisation and tenancy

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.1.0
Epics: EP-03
Modules: org, document (uploads), kernel/tenancy, apps/frontend/web, apps/frontend/admin
Depends on: 0002 (console pool, nightly steps), 0003 (AccountID subject)
Integrates with: 0005 (memberships, permissions), 0009 (audit), 0014 and 0016 (callers of `RenderPDF` and uploads)
Updated: 2026-12-07

## Summary for approval

- **Decides:** the unit is the tenant. Console staff build the foundation → institution → unit tree, each unit with
  its NPSN or NSM, level and time zone; a unit's level and foundation never change. An operator keeps the unit's
  profile, logo and signing officials, and every document carries the letterhead and officials in office on its date.
  A staff member in several units switches units from the header and can never act on a unit without a membership; a
  board member reads every unit of the foundation and writes nothing. Uploads go straight to storage through
  10-minute presigned URLs, per purpose with a size and type limit, including `finance.opening_balances` for 0016.
- **Leaves to later releases:** moving a unit between institutions (`moveUnit`, v0.3.0, kept below and marked; not part
  of Pilot approval); the organisation contracts for 0017 to 0028 under Later-release module contracts.
- **Assumed defaults a reviewer may strike:** OQ-1 unclaimed uploads deleted 24 hours after expiry; OQ-2 a unit created
  with the wrong level is replaced, not changed; OQ-3 only principal and treasurer positions; OQ-4 school days in
  Asia/Jakarta; OQ-5 the registry evidence format is confirmed with the registries.
- **Risks:** a forged unit header is the main tenancy threat (refused by the membership check and row-level security,
  AC-014); a wrong NPSN or NSM on letterheads; an upload of the wrong type claimed into a flow (purpose limits checked
  at issue and at claim).
- **Release split:** every story is v0.1.0 except ST-03.12 (`moveUnit`, v0.3.0).

## Objective

The Pilot foundation exists in Cendekia exactly as it exists in life: one foundation, its institutions, and three
units (a TK, an MI and an MTs), each with its national school number, profile, logo and signing officials. Every
document a unit prints carries that unit's letterhead and the officials in office on the document's date. A staff
member who works in more than one unit switches units from the header and can never act on a unit they do not
belong to; a foundation board member sees every unit of the foundation and changes nothing. Success: console staff
set up the Pilot tree without database access, and the forged-header and board-write tests (AC-014, AC-016) pass on
staging.

## Evidence and assumptions

- Evidence: `org` already holds `foundation → institution → unit` with `level` and a unique `npsn`, row-level security
  on `unit` and visibility of institutions and foundations through their units, and one operation
  `listUnitLevels` (`GET /levels`) returning a bare array (`apps/backend/modules/org`).
- Evidence: the tenancy middleware already refuses a missing unit header (400), a unit the subject is not a member
  of and an unknown unit alike (403), and writes by a read-only member (403); answers are cached one minute
  ([ADR 0006](../adrs/0006-postgres-multi-tenancy.md)).
- Evidence: NPSN is 8 characters, digits or capital letters; NSM is 12 digits (shared validators in
  `packages/core/src/organization/school-numbers.ts`). The roadmap's "NPSN or NSM must be 8 characters" (ST-03.2 C2)
  applies to NPSN only; this spec follows the validators.
- Evidence: each level has default grade names (TK and RA groups A and B; MI 1–6; MTs 7–9) in
  `packages/core/src/organization/levels.ts`.
- Evidence: the web app keeps the active unit in the URL (`?unit=`), so a shared link opens the same unit.
- Assumption: every Pilot unit has an NPSN, and the MI and MTs also have an NSM. If wrong: a unit is still created
  with whichever number it has (BR-003).
- Assumption: Pilot documents are signed by the principal and, for money documents, the treasurer. If wrong: a new
  position value is added to the enum without a contract break (clients treat unknown values as "other").

## Non-Goals

- Grade levels (kelas 1–6, TK A/B), school years and class groups: `roster`
  ([spec 0007](0007-school-structure-and-people.md)). **Decision:** the education level of a unit (jenjang: `tk`,
  `mi`, `mts`, …) stays in `org` as `unit.level` and `listUnitLevels` stays an `org` operation; grade levels are
  `roster` records, seeded per unit from the unit's level by `seedGradeLevels`.
- Closing, archiving or merging a unit, and moving a unit to another foundation.
- Foundation modules (consolidated dashboard, central policies, one invoice): v0.7.0, EP-51.
- Signature images and certified e-signatures (v1.0.0, EP-71); documents print the official's name for a wet
  signature.
- Billing details of a foundation ([spec 0018](README.md)) and self-serve creation of a school
  ([spec 0017](README.md)).
- Granting memberships and roles ([spec 0005](0005-roles-and-permissions.md)).

## Requirements

### Structure (console)

- FR-001: When console staff create a foundation with a name, the system shall store it and return it with
  version 1.
- FR-002: When console staff create an institution with a name under a foundation, the system shall store it under
  that foundation.
- FR-003: When console staff create a unit, the system shall store it under the named institution with name, level,
  NPSN, NSM and time zone, and publish `org.unit_created`.
- FR-004: If unit input is invalid, then the system shall refuse it with `validation-failed` naming the field:
  neither NPSN nor NSM, an NPSN outside `^[0-9A-Z]{8}$`, an NSM outside `^[0-9]{12}$`, or a level outside the level
  list. (was 0002/R6)
- FR-005: If an NPSN or NSM is already held by another unit, then the system shall refuse the create or update with
  `school-number-taken`.
- FR-006: (Release v0.3.0, not part of Pilot approval) When console staff move a unit to another institution of the same foundation, the system shall re-parent
  it and publish `org.unit_moved`; if the target institution belongs to another foundation, then the system shall
  refuse with `unit-move-across-foundation`.
- FR-007: When console staff edit a structure record, the system shall apply the change if the
  request carries the current version, and increase the version; editable are a foundation's or institution's name
  and a unit's name, NPSN and NSM.
- FR-008: If a caller without console staff membership calls a console operation, then the system shall refuse with
  `forbidden`. (was 0002/R19)

### Unit profile and letterhead

- FR-009: When a member reads the profile of the current unit, the system shall return its identity, address,
  contact, letterhead text, time zone, logo link and version.
- FR-010: When an operator updates the profile of the current unit with the current version, the system shall apply
  the changed fields and increase the version. (was 0002/R6)
- FR-011: When an operator sets a logo from an upload, the system shall accept it only if the stored object is PNG or
  JPEG by its content signature and at most 1,048,576 bytes, and otherwise refuse with `logo-invalid` and the reason.
- FR-012: When a member asks for an upload with a purpose, declared content type and size, the system shall return a
  presigned upload URL valid for 10 minutes and an upload ID.
- FR-013: When an operator appoints an official, the system shall store the appointment (position, name, optional
  staff record, optional identifier, effective date) and end the previous appointment of that position on the day
  before.
- FR-014: If an appointment is dated out of order, then the system shall refuse it with
  `appointment-out-of-order`; out of order means not after the latest appointment of its position.
- FR-015: When an operator corrects an appointment's name or identifier, the system shall apply it if the request
  carries the current version; if the request moves the effective date of an appointment already in effect, then the
  system shall refuse with `appointment-in-effect`.
- FR-016: When an operator cancels an appointment whose effective date is after today, the system shall mark it
  cancelled and restore the previous appointment's open end; if it is already in effect, then the system shall
  refuse with `appointment-in-effect`.
- FR-017: When another module asks for a unit's letterhead on a date, the system shall return the unit's current
  profile and logo with the officials whose appointments are in effect on that date.
- FR-018: When a member asks for the letterhead preview, the system shall render a one-page PDF with the letterhead
  and today's officials.

### Unit switching and scope

- FR-019: When a signed-in account lists its units, the system shall return every unit it holds a membership in,
  with foundation, level, roles and whether the membership is read-only, without a unit header.
- FR-020: When a staff member opens the web app, the system shall act on the unit in the URL if it is one of theirs,
  else the last unit they used on that device, else the first unit in their list.
- FR-021: If a request names a unit in `X-Unit-ID` that the caller has no membership in, then the system shall refuse
  it with 403 before any operation runs, whether or not the unit exists. (was 0002/R20)
- FR-022: If a read-only member sends a write, then the system shall refuse it with 403 and the database shall refuse
  it too. (was 0002/R3)
- FR-023: When a request to a foundation-scope operation names a foundation in `X-Foundation-ID`, the system shall
  scope it read-only to the units of that foundation the caller holds a membership in, and refuse it with
  `no-membership` when there are none.
- FR-024: When a board member lists the foundation's units, the system shall return each unit they may read with
  its profile summary.

### Audit and events

- FR-025: When a foundation, institution, unit, profile, logo or appointment changes, the system shall record an
  audit entry with actor, role, unit, source and old → new values in the same transaction.

- FR-027: When console staff create a unit or change its official number, the system shall require a registry check
  reference for each supplied number and the registry unit type. Staff shall check NPSN against the education unit
  registry and NSM against the Kemenag madrasah record, separately from format. If the evidence conflicts, the system
  shall refuse the change. When an official number changes, the system shall append its former and new identities
  while preserving the internal unit ID and historical documents.

## Business Rules

- BR-001: The unit is the tenant; every unit belongs to exactly one institution and through it to one foundation.
- BR-002: A unit never changes foundation, so a foundation's unit set changes only by creating units.
- BR-003: A unit has at least one of NPSN and NSM; each NPSN and each NSM belongs to at most one unit in Cendekia.
- BR-004: A unit's level is set at creation and never changes.
- BR-005: Each position has at most one official in effect on any day; appointments are never deleted, and an
  appointment in effect keeps its effective date.
- BR-006: Foundation-scope operations only read; no operation under `/foundation/` writes.
- BR-007: Only console staff create or change foundations, institutions, units and school numbers. (roadmap ST-03.1 C3)

## Quality Requirements

- NFR-001: Logo limit: PNG or JPEG, at most 1 MiB (1,048,576 bytes) (set by: roadmap ST-03.2 C2).
- NFR-002: Upload URL validity: 10 minutes; unclaimed uploads deleted after 24 hours (set by: API conventions; 24 h:
  threshold: unset).
- NFR-003: Letterhead preview renders in under 2 seconds at the 95th percentile (set by: API conventions, synchronous
  PDF rule).
- NFR-004: A membership change takes effect for unit switching and foundation scope within 60 seconds (set by:
  ADR 0006 cache).

## User Experience

- UX-001: The header always shows the current unit's short level label and name ("MTs Al-Ikhlas"); with more than one
  unit it is a switcher listing units grouped by foundation, a read-only unit marked "Hanya lihat".
- UX-002: Switching unit keeps the current page when it exists in the new unit, otherwise opens the unit's home; data
  of the previous unit is cleared from screen before the new unit's data shows.
- UX-003: A read-only member sees no create, edit or delete controls.
- UX-004: Profile page ("Profil sekolah"): sections Identitas (read-only, set by Cendekia), Alamat dan kontak, Kop
  surat, Logo, Pejabat penanda tangan, and a "Lihat contoh kop surat" button that opens the preview PDF.
- UX-005: Logo errors: "Logo harus berupa PNG atau JPEG" and "Ukuran logo paling besar 1 MB".
- UX-006: Officials show a timeline per position ("Kepala sekolah", "Bendahara") with name and "berlaku sejak
  {tanggal}"; a future appointment shows "Batalkan".
- UX-007: Console (admin app): foundation list with search, a foundation page with its institutions and units, and
  forms for each create, edit and move.

## Contract

Written to [the conventions](conventions.md#how-a-spec-writes-its-contract).

### Operations (`org`)

| Operation                   | Method and path                               | Permission                                 | Idempotency | Success | Errors (codes)                                   | Covers                 |
| --------------------------- | --------------------------------------------- | ------------------------------------------ | ----------- | ------- | ------------------------------------------------ | ---------------------- |
| `listUnitLevels`            | `GET /levels`                                 | `org.level.read` (every signed-in account) | —           | 200     | —                                                | FR-004, BR-004         |
| `listMyUnits`               | `GET /me/units`                               | `org.me.read` (every signed-in account)    | —           | 200     | —                                                | FR-019, FR-020         |
| `getUnitProfile`            | `GET /unit`                                   | `org.unit.read`                            | —           | 200     | —                                                | FR-009                 |
| `updateUnitProfile`         | `PATCH /unit`                                 | `org.unit.update`                          | If-Match    | 200     | `logo-invalid`                                   | FR-010, FR-011         |
| `getLetterheadPreview`      | `GET /unit/letterhead`                        | `org.unit.read`                            | —           | 200     | —                                                | FR-017, FR-018         |
| `listOfficialAppointments`  | `GET /officials`                              | `org.official.read`                        | —           | 200     | —                                                | FR-013, FR-017         |
| `createOfficialAppointment` | `POST /officials`                             | `org.official.create`                      | key         | 201     | `appointment-out-of-order`                       | FR-013, FR-014, BR-005 |
| `updateOfficialAppointment` | `PATCH /officials/{appointmentId}`            | `org.official.update`                      | If-Match    | 200     | `appointment-in-effect`, `appointment-cancelled` | FR-015                 |
| `cancelOfficialAppointment` | `POST /officials/{appointmentId}/cancel`      | `org.official.cancel`                      | If-Match    | 200     | `appointment-in-effect`, `appointment-cancelled` | FR-016                 |
| `listFoundationUnits`       | `GET /foundation/units`                       | `org.foundation_unit.read`                 | —           | 200     | —                                                | FR-023, FR-024, BR-006 |
| `listFoundations`           | `GET /console/foundations`                    | `org.foundation.read` (console)            | —           | 200     | —                                                | FR-001, FR-008         |
| `createFoundation`          | `POST /console/foundations`                   | `org.foundation.create` (console)          | key         | 201     | —                                                | FR-001, FR-008         |
| `getFoundation`             | `GET /console/foundations/{foundationId}`     | `org.foundation.read` (console)            | —           | 200     | —                                                | FR-001                 |
| `updateFoundation`          | `PATCH /console/foundations/{foundationId}`   | `org.foundation.update` (console)          | If-Match    | 200     | —                                                | FR-007                 |
| `listInstitutions`          | `GET /console/institutions`                   | `org.institution.read` (console)           | —           | 200     | —                                                | FR-002                 |
| `createInstitution`         | `POST /console/institutions`                  | `org.institution.create` (console)         | key         | 201     | —                                                | FR-002, FR-008         |
| `updateInstitution`         | `PATCH /console/institutions/{institutionId}` | `org.institution.update` (console)         | If-Match    | 200     | —                                                | FR-007                 |
| `listConsoleUnits`          | `GET /console/units`                          | `org.unit.list` (console)                  | —           | 200     | —                                                | FR-003                 |
| `createUnit`                | `POST /console/units`                         | `org.unit.create` (console)                | key         | 201     | `school-number-taken`                            | FR-003–FR-005, BR-003  |
| `updateUnitIdentity`        | `PATCH /console/units/{unitId}`               | `org.unit_identity.update` (console)       | If-Match    | 200     | `school-number-taken`                            | FR-005, FR-007, BR-004 |
| `moveUnit`                  | `POST /console/units/{unitId}/move`           | `org.unit.move` (console)                  | If-Match    | 200     | `unit-move-across-foundation`                    | FR-006, BR-002         |

- `getLetterheadPreview` answers `Accept: application/pdf`.
- `moveUnit` is Release v0.3.0 (ST-03.12); it is listed so the contract stays whole and is not part of Pilot approval.
- Tenant operations (`/unit`, `/officials`) take `X-Unit-ID`. `/foundation/units` takes `X-Foundation-ID` instead.
  `/me/units` and `/levels` take neither. Console operations run on the console pool and take neither.
- Lists and orders: `listUnitLevels` in display order then `code` (default and maximum limit 50; the set is fixed);
  `listMyUnits` by foundation name, level display order, unit name, `id` (default limit 200);
  `listOfficialAppointments` by position, `effectiveFrom` descending, `id`, filters `?position=`, `?on=` (date: only
  appointments in effect that day), `?includeCancelled=` (default false); `listFoundationUnits` by level display
  order, name, `id`; `listFoundations` by name, `id`, filter `?q=`; `listInstitutions` requires `?foundationId=`,
  ordered by name, `id`; `listConsoleUnits` requires `?foundationId=`, optional `?institutionId=`, ordered like
  `listFoundationUnits`. Every list takes `limit` (1–200, default 50 unless stated) and `cursor`.
- Contract change: `listUnitLevels` keeps its operation ID and path, and its response changes from a bare string array
  to `UnitLevelPage` (no client uses it yet).

### Operations (`document`)

| Operation             | Method and path         | Permission                       | Idempotency | Success | Errors (codes)                                | Covers          |
| --------------------- | ----------------------- | -------------------------------- | ----------- | ------- | --------------------------------------------- | --------------- |
| `createUpload`        | `POST /uploads`         | `document.upload.create`         | key         | 201     | `upload-type-not-allowed`, `upload-too-large` | FR-012, NFR-002 |
| `createConsoleUpload` | `POST /console/uploads` | `document.console_upload.create` | key         | 201     | `upload-type-not-allowed`, `upload-too-large` | FR-012, NFR-002 |

`createUpload` takes `X-Unit-ID`. The permission is held by every role that uploads in some flow; each purpose
additionally needs the permission of the operation that claims it (`unit_logo` → `org.unit.update`), checked at
creation. The schema limits bound the declared file size. The purpose limits apply at both issuance and claim.

| Purpose                       | Maximum | Media types                                                                                  | Claim permission                   |
| ----------------------------- | ------- | -------------------------------------------------------------------------------------------- | ---------------------------------- |
| `unit_logo`                   | 1 MiB   | PNG, JPEG                                                                                    | `org.unit.update`                  |
| `importer.import`             | 5 MiB   | XLSX (`application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`), CSV (`text/csv`) | `importer.import.create`           |
| `privacy.consent_form`        | 1 MiB   | PNG, JPEG                                                                                    | `privacy.consent.record`           |
| `finance.regional_check`      | 10 MiB  | PDF, PNG, JPEG                                                                               | `finance.regional_check.create`    |
| `billing.activation_evidence` | 10 MiB  | PDF                                                                                          | `billing.activation_record.create` |
| `finance.opening_balances`    | 5 MiB   | XLSX (`application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`)                   | `finance.opening_balance.create`   |

`createConsoleUpload` uses `CreateConsoleUploadRequest` and returns the same `Upload` shape.

For tenant uploads, `PresignUpload` derives the unit from scope. `createConsoleUpload` takes the same request
fields plus a required `unitId` and accepts only `finance.regional_check` and `billing.activation_evidence`. It resolves
the target unit under console scope and passes it to `PresignUpload`. The document service checks the claim permission before giving out the
URL. Claims compare the upload's unit, purpose and original subject with the caller and validate the stored bytes
before persisting a durable reference.

### Schemas

```yaml
components:
  schemas:
    UnitLevel:
      type: string
      enum: [tk, ra, sd, mi, smp, mts, sma, ma, smk, pesantren]
    UnitLevelInfo:
      type: object
      additionalProperties: false
      required: [code, label, ministry]
      properties:
        code: { $ref: "#/components/schemas/UnitLevel" }
        label: { type: string, maxLength: 20, description: "Short name schools use, e.g. MTs." }
        ministry: { type: string, enum: [kemendikdasmen, kemenag] }
    UnitLevelPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 50, items: { $ref: "#/components/schemas/UnitLevelInfo" } }
        nextCursor: { type: string, maxLength: 200 }
    UnitIdentifierCheck:
      type: object
      additionalProperties: false
      required: [namespace, evidenceRef, checkedOn, registryUnitType]
      properties:
        namespace: { type: string, enum: [npsn, nsm] }
        evidenceRef: { type: string, format: uuid }
        checkedOn: { type: string, format: date }
        registryUnitType: { type: string, minLength: 1, maxLength: 40 }
    Npsn: { type: string, pattern: "^[0-9A-Z]{8}$", minLength: 8, maxLength: 8 }
    Nsm: { type: string, pattern: "^[0-9]{12}$", minLength: 12, maxLength: 12 }
    UnitTimeZone:
      type: string
      enum: [Asia/Jakarta, Asia/Makassar, Asia/Jayapura]
      description: WIB, WITA, WIT. Used to display instants.
    Name:
      type: string
      minLength: 1
      maxLength: 200
      pattern: "^[^\\x00-\\x1f]*$"
    Address:
      type: object
      additionalProperties: false
      required: [street, village, district, regency, province, postalCode]
      properties:
        street: { type: string, minLength: 1, maxLength: 200, pattern: "^[^\\x00-\\x1f]*$" }
        village:
          {
            type: string,
            minLength: 1,
            maxLength: 100,
            pattern: "^[^\\x00-\\x1f]*$",
            description: "Desa or kelurahan.",
          }
        district:
          {
            type: string,
            minLength: 1,
            maxLength: 100,
            pattern: "^[^\\x00-\\x1f]*$",
            description: "Kecamatan.",
          }
        regency:
          {
            type: string,
            minLength: 1,
            maxLength: 100,
            pattern: "^[^\\x00-\\x1f]*$",
            description: "Kabupaten or kota.",
          }
        province: { type: string, minLength: 1, maxLength: 100, pattern: "^[^\\x00-\\x1f]*$" }
        postalCode: { type: string, pattern: "^[0-9]{5}$" }
    UnitPhone:
      type: string
      description: Stored in international form.
      pattern: "^\\+62[1-9][0-9]{7,11}$"
      maxLength: 15
    Foundation:
      type: object
      additionalProperties: false
      required: [id, name, createdAt, version]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        name: { $ref: "#/components/schemas/Name" }
        createdAt: { type: string, format: date-time }
        version: { type: integer, format: int32, minimum: 1 }
    FoundationPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/Foundation" } }
        nextCursor: { type: string, maxLength: 200 }
    CreateFoundationRequest:
      type: object
      additionalProperties: false
      required: [name]
      properties:
        name: { $ref: "#/components/schemas/Name" }
    UpdateNameRequest:
      type: object
      additionalProperties: false
      minProperties: 1
      properties:
        name: { $ref: "#/components/schemas/Name" }
    Institution:
      type: object
      additionalProperties: false
      required: [id, foundationId, name, createdAt, version]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        foundationId: { type: string, format: uuid, maxLength: 36 }
        name: { $ref: "#/components/schemas/Name" }
        createdAt: { type: string, format: date-time }
        version: { type: integer, format: int32, minimum: 1 }
    InstitutionPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/Institution" } }
        nextCursor: { type: string, maxLength: 200 }
    CreateInstitutionRequest:
      type: object
      additionalProperties: false
      required: [foundationId, name]
      properties:
        foundationId: { type: string, format: uuid, maxLength: 36 }
        name: { $ref: "#/components/schemas/Name" }
    UnitSummary:
      type: object
      additionalProperties: false
      required: [id, institutionId, foundationId, name, level, timeZone, version]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        institutionId: { type: string, format: uuid, maxLength: 36 }
        foundationId: { type: string, format: uuid, maxLength: 36 }
        name: { $ref: "#/components/schemas/Name" }
        level: { $ref: "#/components/schemas/UnitLevel" }
        npsn: { $ref: "#/components/schemas/Npsn" }
        nsm: { $ref: "#/components/schemas/Nsm" }
        timeZone: { $ref: "#/components/schemas/UnitTimeZone" }
        version: { type: integer, format: int32, minimum: 1 }
    UnitSummaryPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/UnitSummary" } }
        nextCursor: { type: string, maxLength: 200 }
    CreateUnitRequest:
      type: object
      additionalProperties: false
      required: [institutionId, name, level]
      anyOf: [{ required: [npsn] }, { required: [nsm] }]
      properties:
        identifierChecks:
          type: array
          minItems: 1
          maxItems: 2
          items: { $ref: "#/components/schemas/UnitIdentifierCheck" }
        institutionId: { type: string, format: uuid, maxLength: 36 }
        name: { $ref: "#/components/schemas/Name" }
        level: { $ref: "#/components/schemas/UnitLevel" }
        npsn: { $ref: "#/components/schemas/Npsn" }
        nsm: { $ref: "#/components/schemas/Nsm" }
        timeZone: { $ref: "#/components/schemas/UnitTimeZone", default: Asia/Jakarta }
    UpdateUnitIdentityRequest:
      type: object
      additionalProperties: false
      minProperties: 1
      description: Level is not accepted (BR-004). Removing the last school number is refused (BR-003).
      properties:
        identifierChecks:
          type: array
          minItems: 1
          maxItems: 2
          items: { $ref: "#/components/schemas/UnitIdentifierCheck" }
        name: { $ref: "#/components/schemas/Name" }
        npsn: { oneOf: [{ $ref: "#/components/schemas/Npsn" }, { type: "null" }] }
        nsm: { oneOf: [{ $ref: "#/components/schemas/Nsm" }, { type: "null" }] }
    MoveUnitRequest:
      type: object
      additionalProperties: false
      required: [institutionId]
      properties:
        institutionId: { type: string, format: uuid, maxLength: 36 }
    MyUnit:
      type: object
      additionalProperties: false
      required: [unit, foundationName, roles, readOnly]
      properties:
        unit: { $ref: "#/components/schemas/UnitSummary" }
        foundationName: { $ref: "#/components/schemas/Name" }
        roles:
          type: array
          minItems: 1
          maxItems: 8
          items:
            {
              type: string,
              enum:
                [
                  operator,
                  treasurer,
                  teller,
                  homeroom_teacher,
                  principal,
                  foundation_board,
                  console_staff,
                ],
            }
        readOnly: { type: boolean }
    MyUnitPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/MyUnit" } }
        nextCursor: { type: string, maxLength: 200 }
    UnitProfile:
      type: object
      additionalProperties: false
      required: [unit, foundationName, timeZone, version]
      properties:
        unit: { $ref: "#/components/schemas/UnitSummary" }
        foundationName: { $ref: "#/components/schemas/Name" }
        address: { $ref: "#/components/schemas/Address" }
        phone: { $ref: "#/components/schemas/UnitPhone" }
        email: { type: string, format: email, maxLength: 254 }
        website: { type: string, format: uri, maxLength: 200, pattern: "^https://" }
        letterheadTagline:
          type: string
          maxLength: 200
          pattern: "^[^\\x00-\\x1f]*$"
          description: One optional line under the unit name, e.g. accreditation.
        logoUrl:
          type: string
          format: uri
          maxLength: 2000
          description: Presigned download URL, valid 15 minutes.
        timeZone: { $ref: "#/components/schemas/UnitTimeZone" }
        version: { type: integer, format: int32, minimum: 1 }
    UpdateUnitProfileRequest:
      type: object
      additionalProperties: false
      minProperties: 1
      description: Fields set to null are cleared.
      properties:
        address: { oneOf: [{ $ref: "#/components/schemas/Address" }, { type: "null" }] }
        phone: { oneOf: [{ $ref: "#/components/schemas/UnitPhone" }, { type: "null" }] }
        email: { oneOf: [{ type: string, format: email, maxLength: 254 }, { type: "null" }] }
        website:
          {
            oneOf:
              [
                { type: string, format: uri, maxLength: 200, pattern: "^https://" },
                { type: "null" },
              ],
          }
        letterheadTagline:
          {
            oneOf:
              [{ type: string, maxLength: 200, pattern: "^[^\\x00-\\x1f]*$" }, { type: "null" }],
          }
        logoUploadId: { oneOf: [{ type: string, format: uuid, maxLength: 36 }, { type: "null" }] }
        timeZone: { $ref: "#/components/schemas/UnitTimeZone" }
    OfficialPosition:
      type: string
      enum: [principal, treasurer]
    OfficialIdentifier:
      type: object
      additionalProperties: false
      required: [kind, value]
      description: Restricted signatory record. NIP 18 digits, NUPTK 16 digits, NIY up to 30 letters, digits, dots or dashes.
      properties:
        kind: { type: string, enum: [nip, nuptk, niy] }
        value: { type: string, minLength: 1, maxLength: 30, pattern: "^[0-9A-Za-z.-]+$" }
    OfficialAppointment:
      type: object
      additionalProperties: false
      required: [id, position, name, effectiveFrom, status, createdAt, version]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        position: { $ref: "#/components/schemas/OfficialPosition" }
        name: { $ref: "#/components/schemas/Name" }
        staffId: { type: string, format: uuid, maxLength: 36 }
        identifier: { $ref: "#/components/schemas/OfficialIdentifier" }
        effectiveFrom: { type: string, format: date }
        effectiveTo:
          type: string
          format: date
          description: Derived; the day before the next appointment of the same position. Absent while open.
        status: { type: string, enum: [active, cancelled] }
        createdAt: { type: string, format: date-time }
        version: { type: integer, format: int32, minimum: 1 }
    OfficialAppointmentPage:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items:
          {
            type: array,
            maxItems: 200,
            items: { $ref: "#/components/schemas/OfficialAppointment" },
          }
        nextCursor: { type: string, maxLength: 200 }
    CreateOfficialAppointmentRequest:
      type: object
      additionalProperties: false
      required: [position, name, effectiveFrom]
      properties:
        identifierEvidenceRef: { type: string, format: uuid }
        position: { $ref: "#/components/schemas/OfficialPosition" }
        name: { $ref: "#/components/schemas/Name" }
        staffId:
          {
            type: string,
            format: uuid,
            maxLength: 36,
            description: "A staff record of the current unit (spec 0007).",
          }
        identifier: { $ref: "#/components/schemas/OfficialIdentifier" }
        effectiveFrom: { type: string, format: date }
    UpdateOfficialAppointmentRequest:
      type: object
      additionalProperties: false
      minProperties: 1
      properties:
        identifierEvidenceRef: { type: string, format: uuid }
        name: { $ref: "#/components/schemas/Name" }
        identifier:
          { oneOf: [{ $ref: "#/components/schemas/OfficialIdentifier" }, { type: "null" }] }
        effectiveFrom:
          {
            type: string,
            format: date,
            description: "Accepted only while the appointment is in the future.",
          }
    UploadPurpose:
      type: string
      enum:
        [
          unit_logo,
          importer.import,
          privacy.consent_form,
          finance.regional_check,
          billing.activation_evidence,
          finance.opening_balances,
        ]
    CreateUploadRequest:
      type: object
      additionalProperties: false
      required: [purpose, contentType, sizeBytes]
      properties:
        purpose: { $ref: "#/components/schemas/UploadPurpose" }
        contentType:
          {
            type: string,
            enum:
              [
                image/png,
                image/jpeg,
                application/pdf,
                application/vnd.openxmlformats-officedocument.spreadsheetml.sheet,
                text/csv,
              ],
          }
        sizeBytes: { type: integer, format: int32, minimum: 1, maximum: 5242880 }
    CreateConsoleUploadRequest:
      type: object
      additionalProperties: false
      required: [unitId, purpose, contentType, sizeBytes]
      properties:
        unitId: { type: string, format: uuid }
        purpose: { type: string, enum: [finance.regional_check, billing.activation_evidence] }
        contentType: { type: string, enum: [image/png, image/jpeg, application/pdf] }
        sizeBytes: { type: integer, format: int32, minimum: 1, maximum: 10485760 }
    Upload:
      type: object
      additionalProperties: false
      required: [id, uploadUrl, method, headers, expiresAt]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        uploadUrl: { type: string, format: uri, maxLength: 2000 }
        method: { type: string, enum: [PUT] }
        headers:
          type: object
          description: Headers the client must send with the upload (Content-Type, Content-Length).
          maxProperties: 5
          additionalProperties: { type: string, maxLength: 200 }
        expiresAt: { type: string, format: date-time }
```

`NIP` is checked as 18 digits and `NUPTK` as 16 digits by the use case (`validation-failed` otherwise).
`staffId` on an appointment must be a staff record of the current unit, else `validation-failed`.

Console unit creation and identity updates accept `identifierChecks`, an array of `UnitIdentifierCheck` with at
most one entry per supplied namespace and at least one for each new or changed identifier. A check must refer to
the same number, unit and type and cannot be dated in the future. Use `validation-failed` for missing or conflicting
evidence. NPSN is eight uppercase ASCII letters or digits. NSM is twelve ASCII digits. Store both as institutional
text in separate namespaces, preserving leading zeros. Keep an assigned NSM alongside a known NPSN. Never equate an
NSM and NPSN in an import based on the text alone.

NIP is an optional personal 18-digit text identifier checked separately against the BKN record. NUPTK is an
optional personal 16-digit text identifier checked against the education authority (0007). An official appointment
may reference the verification with `identifierEvidenceRef` (UUID, required if a NIP or NUPTK is supplied). NIY is
a separate organisation-issued identifier. The default letterhead, receipts and routine report PDFs omit personal
signatory numbers. Keep a number only in an authorised, purpose-specific signatory record. Never log it or include
it in an immutable audit change value.

### Errors

| Code                          | Status | Title (shown to users)                                     | When                                                                             |
| ----------------------------- | ------ | ---------------------------------------------------------- | -------------------------------------------------------------------------------- |
| `school-number-taken`         | 409    | NPSN atau NSM sudah dipakai unit lain                      | FR-005                                                                           |
| `unit-move-across-foundation` | 422    | Unit tidak bisa dipindah ke yayasan lain                   | FR-006                                                                           |
| `logo-invalid`                | 422    | Logo harus PNG atau JPEG dan paling besar 1 MB             | FR-011; `errors[0].message` is `too_large`, `wrong_type`, `missing` or `expired` |
| `appointment-out-of-order`    | 422    | Tanggal berlaku harus setelah pejabat sebelumnya           | FR-014                                                                           |
| `appointment-in-effect`       | 409    | Penunjukan yang sudah berlaku tidak bisa diubah tanggalnya | FR-015, FR-016                                                                   |
| `appointment-cancelled`       | 409    | Penunjukan ini sudah dibatalkan                            | Updating or cancelling a cancelled appointment                                   |
| `upload-type-not-allowed`     | 422    | Jenis berkas tidak diizinkan                               | Content type not allowed for the purpose                                         |
| `upload-too-large`            | 422    | Berkas terlalu besar                                       | Declared size over the purpose's limit                                           |

### Events

| Event                       | Published when                      | Payload                 | Consumers                                                             |
| --------------------------- | ----------------------------------- | ----------------------- | --------------------------------------------------------------------- |
| `org.unit_created`          | `createUnit` commits                | `UnitCreatedV1`         | access (0005: board memberships for the new unit), entitlement (0006) |
| `org.unit_moved`            | `moveUnit` commits (v0.3.0)         | `UnitMovedV1`           | none                                                                  |
| `org.unit_identity_changed` | `updateUnitIdentity` commits        | `UnitIdentityChangedV1` | none in v0.1.0 (search, 0027)                                         |
| `org.official_appointed`    | `createOfficialAppointment` commits | `OfficialAppointedV1`   | none in v0.1.0                                                        |

```yaml
components:
  schemas:
    UnitCreatedV1:
      type: object
      required: [unit_id, institution_id, foundation_id, level]
      properties:
        unit_id: { type: string, format: uuid }
        institution_id: { type: string, format: uuid }
        foundation_id: { type: string, format: uuid }
        level: { type: string }
    UnitMovedV1:
      type: object
      required: [unit_id, from_institution_id, to_institution_id, foundation_id]
      properties:
        unit_id: { type: string, format: uuid }
        from_institution_id: { type: string, format: uuid }
        to_institution_id: { type: string, format: uuid }
        foundation_id: { type: string, format: uuid }
    UnitIdentityChangedV1:
      type: object
      required: [unit_id, changed_fields]
      properties:
        unit_id: { type: string, format: uuid }
        changed_fields: { type: array, items: { type: string, enum: [name, npsn, nsm] } }
    OfficialAppointedV1:
      type: object
      required: [unit_id, appointment_id, position, effective_from]
      properties:
        unit_id: { type: string, format: uuid }
        appointment_id: { type: string, format: uuid }
        position: { type: string }
        effective_from: { type: string, format: date }
```

### Module contracts

`org/contract.go` (shared names kept; the rest are additions):

```go
type (
	UnitID        = value.ID
	FoundationID  = value.ID
	InstitutionID = value.ID
)

type UnitInfo struct {
	ID            UnitID
	InstitutionID InstitutionID
	FoundationID  FoundationID
	Name          string
	Level         string // jenjang code, e.g. "mts"
	NPSN, NSM     string // empty when absent
	TimeZone      string // IANA name
}

type Official struct {
	Position        string // "principal", "treasurer"
	Name            string
	IdentifierKind  string // "nip", "nuptk", "niy" or empty
	IdentifierValue string
}

type Letterhead struct {
	FoundationName string
	Unit           UnitInfo
	AddressLines   []string // street; village, district; regency, province postal code
	Phone, Email, Website, Tagline string
	LogoKey        string // object storage key, empty when no logo
	LogoType       string // "image/png" or "image/jpeg"
	Officials      []Official // in effect on the requested date, ordered by position
}

type FoundationContacts struct {
	ContactEmail string
}

var ErrNotFound = errors.New("org: not found") // unknown, or not readable in the caller's scope

type Service interface {
	Unit(ctx context.Context, id UnitID) (UnitInfo, error)
	Units(ctx context.Context, ids []UnitID) ([]UnitInfo, error) // at most 200, readable ones only
	UnitsOfFoundation(ctx context.Context, f FoundationID) ([]UnitInfo, error) // readable ones only
	FoundationContacts(ctx context.Context, f FoundationID) (FoundationContacts, error) // authorised console calls only
	Letterhead(ctx context.Context, unit UnitID) (Letterhead, error) // officials in effect today (value.Clock, Asia/Jakarta day)
	LetterheadOn(ctx context.Context, unit UnitID, on value.Date) (Letterhead, error)
}
```

`document/contract.go` adds:

```go
type StoredFile struct {
	Key         string
	ContentType string // from the content signature, not the client
	SizeBytes   int64
}

var (
	ErrUploadNotFound = errors.New("document: upload not found")   // unknown, other unit, or already claimed
	ErrUploadInvalid  = errors.New("document: upload invalid")     // wrapped with the reason: too_large, wrong_type, missing, expired
)

type Service interface {
	PresignUpload(ctx context.Context, target *org.UnitID, purpose, contentType string, sizeBytes int64) (Upload, error)
	// ClaimUpload checks the stored object against the purpose's limits and makes it permanent, in tx.
	ClaimUpload(ctx context.Context, tx pgx.Tx, target *org.UnitID, upload value.ID, purpose string) (StoredFile, error)
	DownloadURL(ctx context.Context, key string) (string, error) // presigned, 15 minutes
	RenderPDF(ctx context.Context, template string, data any) ([]byte, error)
}
```

Kernel change (`kernel/tenancy`, ST-03.10): a foundation header `X-Foundation-ID`; `Scope` gains `Foundation value.ID`
and `Units []value.ID`; `Resolver` gains
`ResolveFoundation(ctx context.Context, subject string, foundation value.ID) (Scope, error)` (implemented by `access`,
[spec 0005](0005-roles-and-permissions.md)); modules mark foundation routes with `Routes.Foundation`, which accept
only GET; the scope sets `app.unit_ids` to `Units` and leaves `app.unit_id` unset. The CORS allow-list adds
`X-Foundation-ID` and `If-Match`.

Consumed: `access.MembershipsOf(ctx, AccountID)` for `listMyUnits`; `access.Can` on every operation; `audit.Record`;
`people.Staff` to validate `staffId`.

### Later-release module contracts

These contracts are later releases and are not part of Pilot approval.

Each declaration applies starting with the indicated release and remains subject to that release’s activation and scope checks.

#### Release v0.3.0, for 0017

**Organisation claims, provisioning and evidence.** `CheckSignupClaims(ctx context.Context, tx pgx.Tx, in SignupIdentityClaims) (SignupClaimStatus, error)` and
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

#### Release v0.3.0, for 0019

**Fee authority.** transactional authority read
`FeeAuthority(ctx context.Context, tx pgx.Tx, on value.Date) (FeeAuthority, error)`. Result has
`Ownership` (`public`, `private`, `unknown`), `EducationStream` (`sekolah`, `madrasah`, `other`, `unknown`),
`AllowedFeeKinds []string`, `AcceptVoluntary bool`, `ValidFrom, ValidThrough value.Date`,
`AuthorityRecordID value.ID`, `Revision int32`. Reads hold the current rule under shared lock through commit.
Authorised administration stores the rule for a unit, issuer evidence, applicable jurisdiction, dates, receipt
capacity and classification. The operator cannot approve its own unit rule. Missing or unknown rule fails closed.

#### Release v0.3.0, for 0020

**Verified machine collection scope.** `WithVerifiedCollectionScope(ctx context.Context, attestation VerifiedCollectionBinding, work func(context.Context) error) error`.
The server-only attestation binds the verified merchant and environment to the unit and scoped machine
permission. Scheduled work obtains scope from persisted verified binding IDs, never from a user header.

#### Release v0.3.0, for 0021

**Historical exit scope and original documents.** `ExitUnits(ctx context.Context, f FoundationID, approval value.ID) ([]ExitUnit, error)`.
`ExitUnit` carries the unit, controller, covered historical membership interval and institutional registry identifiers
plus stream. Register the approved unit and letterhead histories as exit sources. Its result includes inactive units and is bound to the specific current grant, including any exclusions.

Document owns the original-object read.

`OpenExitDocument(ctx context.Context, tx pgx.Tx, id value.ID) (ExitDocument, io.ReadCloser, error)`.
`ExitDocument` carries the approved original's immutable version, media type, size, SHA-256 and availability.
Pin eligible versions only through the snapshot lease or read them under an equivalent immutable version grant.
Other documents use the source registry for metadata. Use the 0004 private object storage adapter for ciphertext.

#### Release v0.4.0, for 0026

**Card photo uploads.** Register upload purpose `people.photo` (JPEG or PNG, at most 1 MB, tenant scope) and add
`UploadInfo(ctx context.Context, upload value.ID) (UploadInfo, error)` to `document.Service`, returning
`UploadInfo{ContentType string, Bytes int64, Width, Height int32}` for a completed, unclaimed upload of the current
unit, or `ErrUploadNotFound` / `ErrUploadInvalid`. It reads the stored object's header only and never returns its
content or key.

#### Release v0.4.0, for 0024

**Admission authority and evidence.** `AdmissionAuthority(ctx context.Context, tx pgx.Tx, unit UnitID, schoolYear value.ID) (AdmissionAuthority, error)`
returns verified education stream/ownership, registry keys, cooperation and authority versions, local
eligibility/capacity/ranking terms, approved results origin and documented applicability exceptions.
`AdmissionEvidence(ctx context.Context, tx pgx.Tx, grant AdmissionEvidenceGrant) (AdmissionEvidence, error)`
verifies an immutable object version, current application/grant/purpose and scan state before proof is
consumed. The grant carries unit, application, upload ID and request permission. Register
`admission.evidence` with the 5 MiB policy and special scoped presign/claim, private quarantine, per-grant
short-lived audited access and deletion evidence. Add
`OpenAdmissionEvidence(ctx context.Context, grant AdmissionEvidenceGrant) (EvidenceAccess, error)`
implementing up to five-minute download. It shares stored file ownership with 0004 and refuses personal
keys from the caller. The regular 15-minute `DownloadURL` stays unchanged.

#### Release v0.5.0, for 0028

**Rollover stream.** `RolloverStream(ctx context.Context, tx pgx.Tx, id UnitID) (RolloverStream, error)` returns the approved registry
route (`sekolah`, `madrasah`, `pesantren`), institutional identifier references, registered track eligibility and
revision. NSPP is optional issued text, never inferred or constrained by an unverified issuer format. The owner
verifies classification independently of shared campus data.

## Data

The complete Pilot organisation layout includes the existing hierarchy and the profile additions.

```sql
CREATE TABLE org.foundation (
    id uuid PRIMARY KEY,
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    created_at timestamptz NOT NULL DEFAULT now(),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE org.institution (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL REFERENCES org.foundation (id),
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    created_at timestamptz NOT NULL DEFAULT now(),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX institution_foundation_idx ON org.institution (foundation_id);
CREATE TABLE org.unit (
    id uuid PRIMARY KEY,
    institution_id uuid NOT NULL REFERENCES org.institution (id),
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    level text NOT NULL CHECK (level IN ('tk','ra','sd','mi','smp','mts','sma','ma','smk','pesantren')),
    npsn text UNIQUE CHECK (npsn ~ '^[0-9A-Z]{8}$'),
    nsm text UNIQUE CHECK (nsm ~ '^[0-9]{12}$'),
    time_zone text NOT NULL DEFAULT 'Asia/Jakarta'
        CHECK (time_zone IN ('Asia/Jakarta','Asia/Makassar','Asia/Jayapura')),
    address jsonb CHECK (jsonb_typeof(address) = 'object'),
    phone text CHECK (phone ~ '^\+62[1-9][0-9]{7,11}$'),
    email text CHECK (length(email) <= 254),
    website text CHECK (website ~ '^https://' AND length(website) <= 200),
    letterhead_tagline text CHECK (length(letterhead_tagline) <= 200),
    logo_key text CHECK (length(logo_key) <= 300),
    logo_type text CHECK (logo_type IN ('image/png','image/jpeg')),
    created_at timestamptz NOT NULL DEFAULT now(),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (npsn IS NOT NULL OR nsm IS NOT NULL),
    CHECK ((logo_type IS NULL) = (logo_key IS NULL))
);
CREATE INDEX unit_institution_idx ON org.unit (institution_id);
```

Enable and force RLS on all three tables. Unit reads require the caller’s current or readable unit IDs.
Unit writes to the profile use `id = tenancy.current_unit()`. The institution and foundation read policies follow
the same-schema ancestry of a visible unit. The `cendekia_app` role has SELECT on all three tables and UPDATE on the
unit profile. The console pool's group role
`cendekia_console` gets `SELECT, INSERT, UPDATE` on `foundation`, `institution` and `unit` through policies
`TO cendekia_console USING (true)`; it gets nothing on any table holding personal data.

`org.official_appointment`: tenant table.

| Column            | Type          | Constraints                                                      |
| ----------------- | ------------- | ---------------------------------------------------------------- |
| `id`              | `uuid`        | PK                                                               |
| `unit_id`         | `uuid`        | NOT NULL DEFAULT `tenancy.current_unit()`, references `org.unit` |
| `position`        | `text`        | NOT NULL, `CHECK IN ('principal','treasurer')`                   |
| `name`            | `text`        | NOT NULL, `length BETWEEN 1 AND 200`                             |
| `staff_id`        | `uuid`        | NULL                                                             |
| `identifier_kind` | `text`        | NULL, `CHECK IN ('nip','nuptk','niy')`                           |
| `identifier`      | `text`        | NULL; NOT NULL exactly when `identifier_kind` is                 |
| `effective_from`  | `date`        | NOT NULL                                                         |
| `status`          | `text`        | NOT NULL DEFAULT `'active'`, `CHECK IN ('active','cancelled')`   |
| `version`         | `integer`     | NOT NULL DEFAULT 1                                               |
| `created_at`      | `timestamptz` | NOT NULL DEFAULT `now()`                                         |

Unique partial index `(unit_id, position, effective_from) WHERE status = 'active'` (BR-005); index
`(unit_id, position, effective_from DESC, id)`. RLS ENABLE and FORCE with the tenancy policy; grants `SELECT, INSERT,
UPDATE` to `cendekia_app` (no DELETE). `effectiveTo` is computed in the query, never stored.

`document.upload`: tenant table: `id uuid PK`, `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`, `purpose text
NOT NULL CHECK IN ('unit_logo','importer.import','privacy.consent_form','finance.regional_check','billing.activation_evidence','finance.opening_balances','people.photo')` (`people.photo` from v0.4.0), `declared_type text NOT NULL`, `declared_size integer NOT NULL CHECK (declared_size
BETWEEN 1 AND 10485760)`, `object_key text NOT NULL UNIQUE`, `status text NOT NULL DEFAULT 'pending' CHECK IN
('pending','claimed','expired')`, `created_by uuid NOT NULL`, `expires_at timestamptz NOT NULL`, `claimed_at
timestamptz NULL`, `created_at timestamptz NOT NULL DEFAULT now()`. RLS ENABLE and FORCE, tenancy policy (current unit
only, never read across units), grants `SELECT, INSERT, UPDATE` to `cendekia_app`. The console role has
`SELECT, INSERT, UPDATE` only for the two console purposes through role-bound policies that also check console scope. Index `(status, expires_at)`. Object keys are
`uploads/{unitId}/{uploadId}` while pending and `units/{unitId}/{purpose}/{uploadId}` once claimed.

```sql
CREATE TABLE org.unit_identifier_history (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit() REFERENCES org.unit (id),
    namespace text NOT NULL CHECK (namespace IN ('npsn','nsm')),
    previous_value text,
    current_value text,
    reviewed_unit_type text NOT NULL CHECK (length(reviewed_unit_type) BETWEEN 1 AND 40),
    checked_on date NOT NULL,
    actor uuid NOT NULL,
    evidence_ref uuid NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    CHECK (previous_value IS DISTINCT FROM current_value),
    CHECK (namespace <> 'npsn' OR
        ((previous_value IS NULL OR previous_value ~ '^[0-9A-Z]{8}$')
        AND (current_value IS NULL OR current_value ~ '^[0-9A-Z]{8}$'))),
    CHECK (namespace <> 'nsm' OR
        ((previous_value IS NULL OR previous_value ~ '^[0-9]{12}$')
        AND (current_value IS NULL OR current_value ~ '^[0-9]{12}$')))
);
CREATE INDEX unit_identifier_history_lookup
    ON org.unit_identifier_history (unit_id, namespace, recorded_at DESC, id DESC);
ALTER TABLE org.unit_identifier_history ENABLE ROW LEVEL SECURITY;
ALTER TABLE org.unit_identifier_history FORCE ROW LEVEL SECURITY;
CREATE POLICY unit_identifier_history_console ON org.unit_identifier_history
    TO cendekia_console USING (tenancy.console_scope()) WITH CHECK (tenancy.console_scope());
GRANT SELECT, INSERT ON org.unit_identifier_history TO cendekia_console;
```

Append history in the unit identity transaction. Issuer evidence is restricted to the console role.
Disable updates, deletes and truncation with the append-only trigger. Historical documents retain their issued
identity. `org.official_appointment.identifier_evidence_ref` is a nullable `uuid`, required when
`identifier_kind` is `nip` or `nuptk`. The authority of the evidence reference is checked by the appointment
operation. The appointment’s unit policy is unchanged.

## Behaviour

- Logo: client calls `createUpload`, sends the file to `uploadUrl` with the given headers, then `updateUnitProfile`
  with `logoUploadId`. `ClaimUpload` reads the object's size and first bytes (PNG `89 50 4E 47 0D 0A 1A 0A`, JPEG
  `FF D8 FF`), copies it to the permanent key and marks the upload claimed, in the profile's transaction. The
  replaced logo object is kept, so earlier audit entries still point to a real file.
- Officials: the previous appointment's end is derived, so appointing never updates the previous row; cancelling a
  future appointment flips its status and the previous one becomes open again by the same derivation.
- Unit switching (web): the active unit lives in `?unit=`; the last used unit is stored per account in the device's
  local storage; on switch the query cache of the old unit is cleared before the new unit's requests start.
- Foundation scope: the kernel middleware calls `ResolveFoundation`; `access` returns the caller's member units in
  that foundation (memberships carry `foundation_id`, [spec 0005](0005-roles-and-permissions.md)); none → 403
  `no-membership`.
- Step `document.purge_uploads`: a registered step of 0002's `reconcile` job (00:30 Asia/Jakarta); marks pending
  uploads past `expires_at` plus 24 hours as expired and deletes their objects. A claim checks `expires_at` on read,
  so an expired upload is refused whether or not the step has run.

## Threat model

Assets: the tenant boundary itself; unit identity (NPSN/NSM) that documents and government exports rely on; the
letterhead and officials printed on money documents.

| Abuse case                                                                                        | Control                                                                                                    |
| ------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| A staff member forges `X-Unit-ID` to read or write another unit                                   | Membership check before any operation, same 403 for unknown and foreign units (FR-021); RLS on every table |
| A board member writes through a read-only membership                                              | Middleware refuses non-GET; scope leaves `app.unit_id` unset so RLS refuses the insert (FR-022, BR-006)    |
| A foundation-scope request reads a unit the caller has no membership in                           | Scope units are the caller's own memberships in that foundation only (FR-023)                              |
| A school operator renames the unit or changes its NPSN to impersonate another school on documents | Identity fields are console-only (BR-007); profile update has no identity fields                           |
| A forged official is printed on receipts to make a fake document look valid                       | Appointments audited with old → new, never deleted (BR-005), preview visible to the principal              |
| An uploaded file is an executable or script disguised as a logo                                   | Type from content signature, not the client; size limit; stored only under a generated key (FR-011)        |
| An upload ID of another unit is claimed                                                           | Upload table is current-unit only; `ClaimUpload` returns not found                                         |
| Console staff read a school's personal data through the console pool                              | `cendekia_console` has grants on organisation tables only                                                  |

## Acceptance Criteria

### AC-001: C1 happy path: console staff create the Pilot tree

Covers: FR-001, FR-002, FR-003, BR-001
Given console staff, when they create a foundation, one institution and three units (TK with NPSN, MI and MTs with
NPSN and NSM), then each is returned with version 1, `listConsoleUnits` for the foundation returns three units,
and `org.unit_created` is in the outbox three times.

### AC-002: C2 validation: invalid school numbers and levels are refused

Covers: FR-004, BR-003
Given console staff, when they create a unit with NPSN `1234567`, NSM `12345678901`, level `kampus`, or neither
number, then each response is 422 `validation-failed` naming the field and no unit is stored.

### AC-003: C2 validation: duplicate school numbers are refused

Covers: FR-005, BR-003
Given a unit with NPSN `20212345`, when console staff create or update another unit with that NPSN (or an NSM held
by another unit), then the response is 409 `school-number-taken`.

### AC-004: C1 happy path: a unit moves within its foundation (Release v0.3.0)

Covers: FR-006, BR-002
Given two institutions of one foundation, when console staff move the MTs to the second, then its `institutionId`
changes, its version increases and `org.unit_moved` is published; moving it to an institution of another foundation
returns 422 `unit-move-across-foundation` and nothing changes.

### AC-005: C5 concurrency: stale console edits are refused

Covers: FR-007, BR-004
Given a unit at version 3, when console staff patch its name with `If-Match: "2"`, then the response is 412
`version-conflict`; without `If-Match` it is 428; a body containing `level` is 422 `validation-failed`.

### AC-006: C3 permission: only console staff change the structure

Covers: FR-008, BR-007
Given an operator and a principal of the MTs, when they call `createUnit` or `updateUnitIdentity`, then
each response is 403 `forbidden`.

### AC-007: C1 happy path: an operator edits the unit profile

Covers: FR-009, FR-010
Given an operator of the MTs, when they patch the address, phone `0231 123456` normalised to `+62231123456`, and
tagline with the current version, then `getUnitProfile` returns the new values with the version increased.

### AC-008: C3 permission: a homeroom teacher cannot edit the profile

Covers: FR-010
Given a homeroom teacher of the MTs, when they call `updateUnitProfile`, then the response is 403 `forbidden`, and
the profile page shows no edit controls to them.

### AC-009: C2 validation: a logo over 1 MB or not PNG or JPEG is refused

Covers: FR-011, FR-012, NFR-001, NFR-002
Given an operator, when they request an upload of 1,048,577 bytes or of `image/gif`, then the response is 422
`upload-too-large` or `upload-type-not-allowed`; given an upload declared `image/png` whose stored bytes are a PDF,
or 2 MB, or claimed after expiry, when the profile is patched with it, then the response is 422 `logo-invalid` with
reason `wrong_type`, `too_large` or `expired`, and the old logo stays.

### AC-010: C1 happy path: officials keep their effective dates

Covers: FR-013, FR-017, BR-005
Given principal A appointed from 2026-07-01, when the operator appoints principal B from 2027-01-04, then
`listOfficialAppointments?on=2027-01-03` returns A, `?on=2027-01-04` returns B, A's `effectiveTo` is 2027-01-03, and
`LetterheadOn(2027-01-03)` lists A.

### AC-011: C2 validation: out-of-order and in-effect changes are refused

Covers: FR-014, FR-015, FR-016
Given principal B in effect since 2027-01-04 (today 2027-01-10), when the operator appoints C from 2027-01-04, moves
B's effective date, or cancels B, then the responses are 422 `appointment-out-of-order`, 409 `appointment-in-effect`
and 409 `appointment-in-effect`; correcting B's name succeeds with the version increased; cancelling a future
appointment D succeeds and B is open-ended again.

### AC-012: C1 happy path: the letterhead appears on generated PDFs

Covers: FR-017, FR-018, NFR-003
Given the MTs with logo, address and principal B, when the principal opens the letterhead preview, then a one-page
PDF is returned within 2 seconds containing the foundation name, unit name, NPSN, NSM, address, the logo and B's name
with the personal signatory number omitted.

### AC-013: C1 happy path: the switcher lists only my units

Covers: FR-019, FR-020, NFR-004
Given a teacher who is homeroom teacher in the MI and teller in the TK, when they call `listMyUnits`, then exactly
those two units are returned with their roles; when they open the app without `?unit=`, the last unit used on that
device opens; after the operator removes the TK membership, the TK disappears from the list within 60 seconds.

### AC-014: C4 tenancy: a forged unit header reads nothing

Covers: FR-021
Given a treasurer of the MTs only, when they call `getUnitProfile` with `X-Unit-ID` of the TK, and with a random
UUID, then both responses are 403 with the same body, and no operation handler ran.

### AC-015: C4 tenancy: appointments and uploads of another unit are not found

Covers: FR-013, FR-012
Given an appointment and a pending upload in the TK, when an operator of the MTs updates that appointment or patches
the MTs profile with that upload ID, then the responses are 404 `not-found` and 422 `logo-invalid` with reason
`missing`.

### AC-016: C4 tenancy: the board reads every unit and writes nothing

Covers: FR-022, FR-023, FR-024, BR-006
Given a board member of the Pilot foundation, when they call `listFoundationUnits` with `X-Foundation-ID`, then the
TK, MI and MTs are returned; `updateUnitProfile` with any unit's header is 403; a direct insert into
`org.official_appointment` under their read-only scope fails row-level security; `X-Foundation-ID` of another
foundation returns 403 `no-membership`.

### AC-017: C4 tenancy: foundation scope is limited to my member units

Covers: FR-023
Given a principal of the MI only, when they call `listFoundationUnits` for the Pilot foundation, then only the MI is
returned.

### AC-018: C7 audit: structure, profile and officials are audited

Covers: FR-025
Given the actions in AC-001, AC-004, AC-007, AC-009 (accepted logo) and AC-010, when each commits, then each has one
audit entry with actor, role, unit, source and old → new values, and console actions carry the console staff member
as actor.

### AC-019: C12 usability: the current unit is always visible

Covers: FR-019, FR-020
Given a 360 px wide screen and a screen reader, when a staff member with two units uses any page, then the header
shows the current unit's level label and name, the switcher is reachable by keyboard and announced as
"Ganti unit, saat ini {unit}", and switching clears the old unit's data before showing the new.
Shows: UX-001, UX-002, UX-003

### AC-020: C1 happy path: levels come from org

Covers: BR-004
Given any signed-in account, when it calls `listUnitLevels`, then it receives ten items in display order with code,
label and ministry (`mts`, `MTs`, `kemenag`).

### AC-021: C2 validation: issuer verification is separate from unit number syntax

Covers: FR-027
Given valid-looking NPSN and NSM whose issuer records identify different schools, when console staff submit the unit, then the operation refuses it. When matching evidence is supplied for both namespaces and an official number changes, the unit keeps its internal ID and its earlier identifier remains attributable to historical documents.

## Stories

| Story    | Title                                                                                                      | Delivers                                      | Depends on                                   | Release | Size |
| -------- | ---------------------------------------------------------------------------------------------------------- | --------------------------------------------- | -------------------------------------------- | ------- | ---- |
| ST-03.0  | Contract: org and document operations as 501 stubs, generated clients                                      | Contract                                      | —                                            | v0.1.0  | M    |
| ST-03.1  | Backend: console foundations, institutions and units                                                       | AC-001–AC-003, AC-005, AC-006, AC-020, AC-021 | ST-03.0, 0002 ST-10.8                        | v0.1.0  | L    |
| ST-03.2  | Backend: unit profile and logo claim                                                                       | AC-007, AC-008, AC-009                        | ST-03.0, ST-03.5                             | v0.1.0  | M    |
| ST-03.3  | Backend: `listMyUnits` and membership check coverage for forged headers                                    | AC-013 (API), AC-014                          | ST-03.0, 0005 ST-04.4                        | v0.1.0  | S    |
| ST-03.4  | Backend: official appointments and `Letterhead`/`LetterheadOn`                                             | AC-010, AC-011, AC-015                        | ST-03.0                                      | v0.1.0  | M    |
| ST-03.5  | Backend: document uploads, `ClaimUpload`, purge job                                                        | AC-009 (upload part), AC-015                  | ST-03.0                                      | v0.1.0  | M    |
| ST-03.6  | Backend: `RenderPDF` with the letterhead header component, letterhead preview PDF                          | AC-012                                        | ST-03.4                                      | v0.1.0  | S    |
| ST-03.7  | Backend: audit entries for every org write                                                                 | AC-018                                        | ST-03.1, ST-03.2, ST-03.4, 0009 audit writer | v0.1.0  | S    |
| ST-03.8  | Web: unit switcher and current-unit header                                                                 | AC-013 (UI), AC-019                           | ST-03.0                                      | v0.1.0  | M    |
| ST-03.9  | Web: unit profile, logo upload and officials screens                                                       | AC-007–AC-012 (UI), UX-004–UX-006             | ST-03.0                                      | v0.1.0  | M    |
| ST-03.10 | Backend: `tenancy.Resolver.ResolveFoundation` and foundation scope in the kernel and `listFoundationUnits` | AC-016, AC-017                                | ST-03.0, 0005 ST-04.4                        | v0.1.0  | M    |
| ST-03.11 | Web: console foundation, institution and unit screens (admin app)                                          | AC-001 (UI), UX-007                           | ST-03.0                                      | v0.1.0  | M    |
| ST-03.12 | Backend and web: `moveUnit` in the console (later release)                                                 | AC-004                                        | ST-03.1                                      | v0.3.0  | S    |

## Rollout

- No flag: organisation data is the base of every module. Console operations need the console pool from
  [spec 0002](0002-core-platform-for-the-pilot.md).
- Migrations are additive; existing rows (none in production) get `time_zone` Asia/Jakarta and version 1. The new
  `CHECK (npsn IS NOT NULL OR nsm IS NOT NULL)` is added `NOT VALID` and validated in the same migration, which is
  safe while the table is empty or small.
- Pilot: console staff create the tree and units before the first invitations ([spec 0003](0003-identity-and-sign-in.md)).
- Roll back: revert the release; the added columns are unused by the old code.

## Open Questions

- [NON-BLOCKING] OQ-1: Retention of unclaimed uploads (NFR-002). Default assumed: deleted 24 hours after the URL expires.
- [NON-BLOCKING] OQ-2: A unit created with the wrong level (BR-004). Default assumed: console staff create a new unit
  before any data is entered; no level change operation.
- [NON-BLOCKING] OQ-3: Positions beyond principal and treasurer (foundation chair, committee chair) on Pilot documents.
  Default assumed: not needed until a report asks for them; the enum grows without a break.
- [NON-BLOCKING] OQ-4: Should school days follow the unit's time zone instead of Asia/Jakarta for WITA and WIT units?
  Default assumed: the Pilot is in WIB; time zone is display-only until a non-WIB school signs up.

- [NON-BLOCKING] OQ-5: Confirm the accepted reference and evidence format with the education and Kemenag registries. NSPP and its issuer-confirmed length are reserved for v1.0.0. Programme eligibility, government reporting acceptance and relevant cycle rules belong to EP-30 (v0.4.0) and EP-50 (v0.7.0).

- [NON-BLOCKING] Release v0.3.0, for 0017. The organisation claims, provisioning and evidence contracts are built with spec 0017.
- [NON-BLOCKING] Release v0.3.0, for 0019. The fee authority contracts are built with spec 0019.
- [NON-BLOCKING] Release v0.3.0, for 0020. The verified machine collection scope contracts are built with spec 0020.
- [NON-BLOCKING] Release v0.3.0, for 0021. The historical exit scope and original documents contracts are built with spec 0021.
- [NON-BLOCKING] Release v0.4.0, for 0024. The admission authority and evidence contracts are built with spec 0024.
- [NON-BLOCKING] Release v0.5.0, for 0028. The rollover stream contracts are built with spec 0028.

## Changes

- 2026-12-05: first draft from roadmap EP-03 (ST-03.1–ST-03.3) and spec 0002 R3, R5 (organisation part), R6 and R20.

- 5 December 2026: aligned with specs 0001, 0002, 0005, 0008, 0009 and 0016 (foundation scope and upload purposes).

- 5 December 2026: closed real-world gaps from external-systems (issuer verification and history for institutional numbers and restricted signatory identifiers).

- 5 December 2026: declared full data layouts (organisation hierarchy, issuer history and signatory evidence).

- 6 December 2026: declared contracts requested by later specs (0017, 0019, 0020, 0021, 0024, 0028).

- 2026-12-07: Pilot cut: `moveUnit` (FR-006, AC-004, `org.unit_moved`) moves to Release v0.3.0 in new story ST-03.12.
- 2026-12-07: upload purpose `finance.opening_balances` (XLSX, 5 MiB, claimed by `finance.opening_balance.create`) added for 0016's opening-balance import.
- 2026-12-07: the `getLetterheadPreview` path cell holds only the method and path; ST-03.6 builds the letterhead header component itself instead of waiting for 0014.
- 2026-12-07: [ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Scheduler jobs: upload purge is a step of 0002's `reconcile` job plus a check on claim.
- 2026-12-07: ADR 0020 Depends on: Depends on lists 0002 and 0003; 0005 and 0009 moved to Integrates with. ADR 0020 Event payloads: event payloads in snake_case.
- 2026-12-07: Summary for approval, numbered open questions and the stories' Release column added.
- 2026-12-07: declared the v0.4.0 upload purpose `people.photo` and `document.UploadInfo` that 0026 needs.
- 2026-12-07: the `document.upload` purpose CHECK lists `finance.opening_balances` and `people.photo` (v0.4.0), matching the purpose table.

# 0026. Digital cards

Status: First slice adopted for build under Fariz's delegation, 2026-12-24; awaiting his review. The rest is a draft
Owner: Fariz
Lane: 3
Release: v0.4.0
Epics: EP-32
Modules: people (cards, student photo), document (card PDFs, uploads), finance (0001 card operations become a facade), apps/frontend/web
Depends on: 0001 (student card QR, BR-008), 0004 (unit profile, logo), 0005 (permissions), 0006 (entitlement, flags), 0007 (students, staff, roster), 0009 (audit, sensitive reads)
Updated: 2026-12-24

## First slice

What is built, behind the flag `people.cards`, which stays off for every real unit until this spec is approved. Where it
differs from the draft below, this section applies.

- S-001: `people.card` holds one working card per student or staff member, with the code, the reason it was blocked and
  the card it replaces (FR-001, BR-001 to BR-005).
- S-002: `issueIdentityCards` gives up to 100 holders who have no working card a new one and returns every working card
  with its code, to print. Repeating it changes nothing. Somebody who left the unit is left out (FR-002, FR-003, FR-016).
- S-003: `blockIdentityCard` and `replaceIdentityCard` take the reason `lost`, `damaged` or `misuse` (FR-004, FR-005).
- S-004: A card stops working on the day its holder is no longer active in the unit. That is read from the student or the
  staff assignment on each use and never stored, so no event has to arrive for it (instead of FR-006). A student who is
  reinstated can use the same card again.
- S-005: `listIdentityCards` gives the state of each holder's newest card and never a code. Only an operator or a
  treasurer reads codes, and each such read is in the sensitive-read log with the purpose `print` (FR-022).
- S-006: A teller who scans an identity card opens the student's savings account through `lookupSavingsCard`. The deposit
  then names the account and no card. A blocked card is shown as blocked (FR-020, UX-005).
- S-007: The browser prints ten cards of 85.6 by 54 mm on an A4 sheet. The card shows the school's name and logo, the
  holder's name, the NIS or NIP and the QR. It names no class, so it lasts until the holder leaves (BR-006).
- S-008: The page `Kartu` lists a class or the staff with the state of each card.

Not built: templates, photos, print jobs on the server, card events, and moving the savings cards of 0001 into `people`
(FR-008 to FR-015, FR-017 to FR-019). A savings card issued under 0001 keeps working next to an identity card and is
blocked on its own.

A homeroom teacher no longer reads cards (0005), because nothing in this slice needs it.

## Objective

Every active student and staff member of a unit can carry one printed card that identifies them by a QR code, and a
lost card stops working the moment it is blocked. An operator designs the unit's card once from a template, prints a
whole class or the whole staff room in one PDF, and blocks and replaces a single card at the desk in under a minute.
The card that 0001 introduced for savings becomes this card: one card per holder, owned by `people`, read by
`finance` at the teller and by `attendance` at check-in. Success: at the first unit that turns the flag on, every
active student holds exactly one active card, no holder has two active cards (checked by query), and the teller's
scan of a card printed under this spec opens the savings account exactly as a 0001 card did (AC-012).

## Evidence and assumptions

- Evidence: 0001 issues one active savings card per account with a random 26-character base32 code, blocks the
  previous card on reissue, prints a class sheet, and refuses a teller deposit naming a blocked card with
  `card-blocked` (0001/FR-006–FR-008, BR-008; ROADMAP ST-12.4 C1, C2).
- Evidence: 0001 Non-Goals defer "digital cards with photos" to this spec; 0007 Non-Goals defer student cards here.
- Evidence: the roadmap scopes EP-32 as "student and staff cards with QR, bulk print" with stories "card templates;
  bulk print; block and replace a card" (ROADMAP v0.4.0, stories to refine).
- Evidence: ID-1 is the card size 85.60 × 53.98 mm used by bank and identity cards (ISO/IEC 7810:2019, clause 5.1).
- Evidence: attendance check-in by QR arrives in the same release (ROADMAP EP-28); it needs a holder from a scanned
  code, for students and staff alike.
- Assumption: schools print on A4 card stock with an office printer and cut, or on a PVC card printer that takes one
  ID-1 page per card. If wrong: another sheet layout is an enum value added to `CardSheetLayout`.
- Assumption: a photo on the card is optional per template, and a unit without photos can still print cards. If
  wrong: the template field `showPhoto` becomes required at the first unit's request; no contract change.
- Assumption: the 0001 cards in production at go-live are few (one Pilot foundation) and all belong to active savings
  accounts. If wrong: the backfill (Data) still copies every row; blocked rows keep their reason.

## Non-Goals

- NFC, RFID or magnetic cards and card readers: physical devices, EP-62 (v0.8.0). The QR code is the only machine
  element here.
- Paying with the card at a canteen or shop: EP-58 (v0.8.0). A card never authorizes money leaving an account
  (0001 threat model).
- Cards in the mobile app (a digital card on the guardian's phone): spec 0025 may show the QR later; out of scope
  here.
- Guardian cards and visitor passes: not planned before v1.0.0.
- Attendance check-in by scanning: spec 0022 consumes `people.ResolveCard`; this spec only supplies it.
- Changing 0001's card operations' paths or schemas: they stay as they are and call this spec's contract.

## Requirements

### Card model

- FR-001: The system shall hold every card in one `people` card record with a holder (a student or a staff member of
  the unit), a 26-character code, a status `active` or `blocked`, the template version it was last printed with and
  its issue time.
- FR-002: When an operator issues a card for an active holder, the system shall create a card with a new random code,
  block any previous active card with reason `replaced` in the same transaction, and publish `people.card_issued`.
  Eligible holders are active students and staff with an active assignment in the unit.
- FR-003: If the holder is inactive on the request day, then the system shall refuse issuance with `holder-not-active`.
  This covers students whose status is other than `active` and staff without an active assignment in the unit.
- FR-004: When an operator or treasurer blocks an active card with a valid reason, the system shall set it to `blocked`,
  record the reason, time and actor, and publish `people.card_blocked`. Valid reasons are `lost`, `damaged`,
  `misuse` and `replaced`.
- FR-005: When an operator replaces a card with a reason, the system shall block the active card with that reason and
  issue a new card for the same holder in one transaction, and return both.
- FR-006: When a holder leaves the unit, the system shall block their active card in that unit with reason
  `holder_left`, once per event. A student leaves when they transfer out, graduate or withdraw from `active` status.
  A staff member leaves when their last assignment in the unit ends.
- FR-007: When a user with `people.card.read` resolves a scanned code, the system shall return the card's status and
  holder summary (kind, ID, name, NIS for students, class group on the request day); a code of another unit or an
  unknown code shall return `card-not-found`.

### Templates

- FR-008: When an operator creates a card template, the system shall store it as version 1 in status `draft`, with
  the supplied holder kind, layout, colours, fields to show and back-side text.
- FR-009: When an operator updates a template with its current version, the system shall save the change as a new
  version; a card printed earlier keeps the version it was printed with.
- FR-010: When an operator activates a template, the system shall make it the unit's active template for its holder
  kind and set the previous active template of that kind to `retired`.
- FR-011: If a print job names no template and the unit has no active one for that holder kind, the system shall
  use the built-in default for the kind. It shows the holder's name, class or position, unit name and logo, and QR code.
- FR-012: When an operator asks for a template preview, the system shall return a one-card PDF rendered with
  synthetic holder data (name "Nama Siswa Contoh"), never a real holder.

### Photos

- FR-013: When an operator sets a student's or staff member's photo from a completed upload, the system shall check
  that it is JPEG or PNG, at most 1 MB and at least 300 × 400 pixels, store the upload ID on the person and record the
  change in the audit log.
- FR-014: When an operator removes a photo, the system shall clear it from the person; cards printed afterwards show
  no photo.

### Bulk print

- FR-015: When an operator starts a print job, the system shall return `202` with a job and render one PDF with one
  card per holder with an active card, in the requested sheet layout. The request selects a class group, all active
  holders of a kind, or a list of up to 1,000 holders.
- FR-016: When a print job has `issueMissing` set, the system shall first issue a card (FR-002) for each listed holder
  without an active card, in the job's transaction, and include it.
- FR-017: When a print job finishes, the system shall report the counts of cards printed, cards issued and holders
  skipped with each reason (`not_active`, `no_card`), and offer the PDF through a result URL valid 15 minutes.
- FR-018: When a single card is reprinted, the system shall return a one-card PDF synchronously.

### 0001 compatibility

- FR-019: When `issueSavingsCard`, `blockSavingsCard` or `getSavingsCardSheet` (0001) is called, the system shall
  carry it out through this spec's card contract for the account's student, keep the 0001 request and response
  schemas, and return the same codes.
- FR-020: When a teller uses a card to identify a savings account, the system shall resolve it through
  `people.ResolveCard` for `lookupSavingsCard` and `createTellerDeposit` with `cardId` (0001).
  A card issued, printed or blocked under this spec behaves as a 0001 card.

### Cross-cutting

- FR-021: When any write of this spec commits, the system shall record an audit entry in the same transaction with
  actor, role, unit, permission, target and old → new values; codes appear in the audit only as their last four
  characters.
- FR-022: When a response or PDF holds photos or names of 1 or more holders, the system shall record a sensitive read
  (purpose `print` for PDFs, `view` for resolve) before returning it.
- FR-023: If the unit's `core` entitlement is not active, then the system shall refuse every operation with
  `module-not-active`; card operations need no paid module.

### User experience requirements

- UX-001: "Kartu" page (operator): tabs "Siswa" and "Staf"; a list with holder name, class or position, card status
  ("Aktif", "Diblokir: hilang", "Belum ada kartu") and actions "Terbitkan", "Blokir", "Ganti kartu", "Cetak ulang".
- UX-002: The template editor shows a live preview of the front and back at real ID-1 proportions, a field checklist
  (Foto, NIS, Kelas, Jabatan, Tahun ajaran, Masa berlaku) and two colour pickers limited to colours whose contrast
  with the text colour is at least 4.5:1.
- UX-003: Blocking asks for the reason and confirms with "Kartu {nama} akan diblokir dan tidak bisa dipakai lagi.";
  replacing ends on "Kartu baru siap dicetak" with a "Cetak" button.
- UX-004: A print job shows progress "Menyiapkan {n} dari {total} kartu", then the counts and "Unduh PDF"; skipped
  holders are listed with "Tidak aktif" or "Belum ada kartu".
- UX-005: A resolved blocked card shows "Kartu diblokir. Saldo tetap aman." at the teller (0001 UX-003) and
  "Kartu diblokir" elsewhere, never the code itself.

## Business Rules

- BR-001: A holder has at most one `active` card in a unit at any time.
- BR-002: A card code is 26 random base32 characters (130 bits) from a cryptographic random source, never derived
  from NISN, NIS, NIK, NIP or a name; the QR code holds `CDK1:` followed by the code and nothing else (0001/BR-008).
- BR-003: A blocked card never becomes active again; a found card is replaced, not unblocked.
- BR-004: A card identifies its holder only: no operation moves money or grants access because a card was scanned.
- BR-005: Cards and their codes are never deleted; a card row stays for audit after its holder leaves.
- BR-006: A card's printed face never shows NIK, NISN, birth date, address or a guardian's data.

## Quality Requirements

- NFR-001: Resolve latency: `resolveCard` answers in at most 300 ms at the 95th percentile on production (set by:
  0001 objective "open the right account in a second", leaving the rest for the camera).
- NFR-002: Print job duration: 1,000 cards in at most 120 seconds from `queued` to `succeeded` on production (set by:
  Fariz in this draft, from the 1,000-student foundation of 0002/R14).
- NFR-003: Single-card reprint renders in at most 2 seconds at the 95th percentile (set by: conventions, synchronous
  PDF rule).
- NFR-004: QR legibility: the printed QR module is at least 0.5 mm and error correction level M, so a phone camera at
  10–25 cm reads it; threshold: unset for a measured read rate on low-end phones (Open Questions).

## Contract

Written to [the conventions](conventions.md#how-a-spec-writes-its-contract). All operations take `X-Unit-ID`.

### Operations (`people`)

| Operation                | Method and path                              | Permission                               | Idempotency | Success | Errors (codes)                              | Covers                         |
| ------------------------ | -------------------------------------------- | ---------------------------------------- | ----------- | ------- | ------------------------------------------- | ------------------------------ |
| `listCards`              | `GET /cards`                                 | `people.card.read` (homeroom: own class) | —           | 200     | —                                           | FR-001, UX-001                 |
| `getCard`                | `GET /cards/{cardId}`                        | `people.card.read` (homeroom: own class) | —           | 200     | —                                           | FR-001                         |
| `issueCard`              | `POST /cards`                                | `people.card.create`                     | key         | 201     | `holder-not-active`                         | FR-002, FR-003, BR-001, BR-002 |
| `blockCard`              | `POST /cards/{cardId}/block`                 | `people.card.block`                      | If-Match    | 200     | `card-already-blocked`                      | FR-004, BR-003                 |
| `replaceCard`            | `POST /cards/{cardId}/replace`               | `people.card.replace`                    | key         | 201     | `card-already-blocked`, `holder-not-active` | FR-005, BR-001                 |
| `resolveCard`            | `POST /cards/resolve`                        | `people.card.read` (homeroom: own class) | —           | 200     | `card-not-found`                            | FR-007, FR-022, NFR-001        |
| `getCardPrint`           | `GET /cards/{cardId}/print`                  | `people.card_print.read`                 | —           | 200 PDF | `card-already-blocked`                      | FR-018, FR-022, NFR-003        |
| `createCardPrintJob`     | `POST /card-print-jobs`                      | `people.card_print_job.create`           | key         | 202     | `too-many-holders`, `template-not-found`    | FR-015, FR-016, FR-011         |
| `getCardPrintJob`        | `GET /card-print-jobs/{jobId}`               | `people.card_print_job.read`             | —           | 200     | —                                           | FR-017                         |
| `listCardTemplates`      | `GET /card-templates`                        | `people.card_template.read`              | —           | 200     | —                                           | FR-008                         |
| `createCardTemplate`     | `POST /card-templates`                       | `people.card_template.create`            | key         | 201     | —                                           | FR-008                         |
| `updateCardTemplate`     | `PATCH /card-templates/{templateId}`         | `people.card_template.update`            | If-Match    | 200     | `template-retired`                          | FR-009                         |
| `activateCardTemplate`   | `POST /card-templates/{templateId}/activate` | `people.card_template.activate`          | If-Match    | 200     | `template-retired`                          | FR-010                         |
| `getCardTemplatePreview` | `GET /card-templates/{templateId}/preview`   | `people.card_template.read`              | —           | 200 PDF | —                                           | FR-012                         |
| `setPersonPhoto`         | `PUT /photos/{holderKind}/{holderId}`        | `people.photo.update`                    | If-Match    | 200     | `upload-invalid`, `holder-not-active`       | FR-013                         |
| `deletePersonPhoto`      | `DELETE /photos/{holderKind}/{holderId}`     | `people.photo.delete`                    | If-Match    | 200     | —                                           | FR-014                         |

Notes:

- `resolveCard` takes the code in the body, never in a path or query, so request logs never hold it.
- `listCards`: filters `holderKind` (required), `classGroupId`, `status`, `holderId`, `q` (holder name, min 2); order
  holder `nameKey`, then `id`. Rows for holders without a card come from `listStudents`/`listStaff` (0007), not here.
- `listCardTemplates`: filters `holderKind` and `status`; order by holder kind, then template ID ascending.
  Both lists take `limit` (default 50, maximum 200) and `cursor`.
- `setPersonPhoto` and `deletePersonPhoto` carry the person's `version` in `If-Match` (the student or staff record).
  Photo uploads use `document.PresignUpload` with purpose `people.photo` (JPEG or PNG, at most 1 MB).
- `getCardPrint` and `getCardTemplatePreview` answer only `Accept: application/pdf`.

Role grants for 0005. Sync the card replacement, printing, template and photo permission rows with the draft matrix
when seeding these grants:

| Permission                      | op  | tre | tel | hrt | pri | brd | con | Relation and notes                           |
| ------------------------------- | --- | --- | --- | --- | --- | --- | --- | -------------------------------------------- |
| `people.card.read`              | Y   | Y   | Y   | own | Y   | —   | sR  | hrt: class (students of own class groups)    |
| `people.card.create`            | Y   | Y   | —   | —   | —   | —   | —   | treasurer through 0001's facade and directly |
| `people.card.replace`           | Y   | Y   | —   | —   | —   | —   | —   | same role grants as card issuance            |
| `people.card.block`             | Y   | Y   | Y   | —   | Y   | —   | —   | teller blocks a reported lost card at desk   |
| `people.card_print.read`        | Y   | Y   | —   | —   | —   | —   | —   |                                              |
| `people.card_print_job.create`  | Y   | Y   | —   | —   | —   | —   | —   |                                              |
| `people.card_print_job.read`    | Y   | Y   | —   | —   | —   | —   | —   |                                              |
| `people.card_template.read`     | Y   | Y   | —   | —   | Y   | —   | sR  |                                              |
| `people.card_template.create`   | Y   | —   | —   | —   | —   | —   | sW  |                                              |
| `people.card_template.update`   | Y   | —   | —   | —   | —   | —   | sW  |                                              |
| `people.card_template.activate` | Y   | —   | —   | —   | —   | —   | sW  |                                              |
| `people.photo.update`           | Y   | —   | —   | —   | —   | —   | —   |                                              |
| `people.photo.delete`           | Y   | —   | —   | —   | —   | —   | —   |                                              |

0005 names `finance.card.read` and `finance.card.block` for 0001 while 0001's operations declare
`finance.savings_card.create` and `finance.savings_card.block`; the facade keeps 0001's declared permissions and
0005 is reconciled to them (Open Questions).

### Schemas

```yaml
components:
  schemas:
    Id: { type: string, format: uuid, maxLength: 36 }
    Version: { type: integer, format: int32, minimum: 1 }
    Instant: { type: string, format: date-time }
    HolderKind: { type: string, enum: [student, staff] }
    CardStatus: { type: string, enum: [active, blocked] }
    CardBlockReason: { type: string, enum: [lost, damaged, misuse, replaced, holder_left] }
    CardCode: { type: string, minLength: 26, maxLength: 26, pattern: "^[A-Z2-7]{26}$" }
    ScannedCode:
      type: string
      description: The QR payload as scanned. `CDK1:` plus the code, or the bare code typed by hand.
      minLength: 26
      maxLength: 31
      pattern: "^(CDK1:)?[A-Z2-7]{26}$"
    CardHolder:
      type: object
      additionalProperties: false
      required: [kind, id, fullName]
      properties:
        kind: { $ref: "#/components/schemas/HolderKind" }
        id: { $ref: "#/components/schemas/Id" }
        fullName: { type: string, maxLength: 150 }
        nis: { type: string, maxLength: 20, description: Students only, when present. }
        classGroupName:
          { type: string, maxLength: 60, description: Students only, on the request day. }
        positions:
          {
            type: array,
            maxItems: 10,
            items: { type: string, maxLength: 60 },
            description: Staff only.,
          }
        hasPhoto: { type: boolean }
    Card:
      type: object
      additionalProperties: false
      required: [id, holder, codeLast4, status, issuedAt, printCount, version]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        holder: { $ref: "#/components/schemas/CardHolder" }
        code:
          $ref: "#/components/schemas/CardCode"
          description: Only in the responses of issueCard and replaceCard; never in lists.
        codeLast4: { type: string, minLength: 4, maxLength: 4, pattern: "^[A-Z2-7]{4}$" }
        status: { $ref: "#/components/schemas/CardStatus" }
        blockedReason: { $ref: "#/components/schemas/CardBlockReason" }
        blockedAt: { $ref: "#/components/schemas/Instant" }
        issuedAt: { $ref: "#/components/schemas/Instant" }
        replacesCardId: { $ref: "#/components/schemas/Id" }
        lastPrintedAt: { $ref: "#/components/schemas/Instant" }
        lastTemplateVersionId: { $ref: "#/components/schemas/Id" }
        printCount: { type: integer, format: int32, minimum: 0 }
        version: { $ref: "#/components/schemas/Version" }
    CardList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/Card" } }
        nextCursor: { type: string, maxLength: 200, pattern: "^[A-Za-z0-9_-]+$" }
    IssueCardRequest:
      type: object
      additionalProperties: false
      required: [holderKind, holderId]
      properties:
        holderKind: { $ref: "#/components/schemas/HolderKind" }
        holderId: { $ref: "#/components/schemas/Id" }
    BlockCardRequest:
      type: object
      additionalProperties: false
      required: [reason]
      properties:
        reason: { type: string, enum: [lost, damaged, misuse, replaced] }
        note: { type: string, maxLength: 200, pattern: "^[^\\x00-\\x1f]*$" }
    ReplaceCardRequest:
      type: object
      additionalProperties: false
      required: [reason]
      properties:
        reason: { type: string, enum: [lost, damaged, misuse] }
        note: { type: string, maxLength: 200, pattern: "^[^\\x00-\\x1f]*$" }
    ReplaceCardResult:
      type: object
      additionalProperties: false
      required: [blocked, issued]
      properties:
        blocked: { $ref: "#/components/schemas/Card" }
        issued: { $ref: "#/components/schemas/Card" }
    ResolveCardRequest:
      type: object
      additionalProperties: false
      required: [code]
      properties:
        code: { $ref: "#/components/schemas/ScannedCode" }
    ResolvedCard:
      type: object
      additionalProperties: false
      required: [cardId, status, holder]
      properties:
        cardId: { $ref: "#/components/schemas/Id" }
        status: { $ref: "#/components/schemas/CardStatus" }
        blockedReason: { $ref: "#/components/schemas/CardBlockReason" }
        holder: { $ref: "#/components/schemas/CardHolder" }
    CardLayout: { type: string, enum: [id1_portrait, id1_landscape] }
    CardSheetLayout:
      type: string
      enum: [a4_10up, id1_single]
      description: a4_10up is 2 columns by 5 rows on A4 with cut marks; id1_single is one ID-1 page per card.
    HexColour: { type: string, pattern: "^#[0-9A-F]{6}$", minLength: 7, maxLength: 7 }
    CardField: { type: string, enum: [photo, nis, class_group, position, school_year, valid_until] }
    CardTemplateStatus: { type: string, enum: [draft, active, retired] }
    CardTemplate:
      type: object
      additionalProperties: false
      required:
        [
          id,
          holderKind,
          name,
          layout,
          primaryColour,
          textColour,
          fields,
          status,
          versionId,
          version,
        ]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        holderKind: { $ref: "#/components/schemas/HolderKind" }
        name: { type: string, minLength: 3, maxLength: 60, pattern: "^[^\\x00-\\x1f]*$" }
        layout: { $ref: "#/components/schemas/CardLayout" }
        primaryColour: { $ref: "#/components/schemas/HexColour" }
        textColour: { $ref: "#/components/schemas/HexColour" }
        fields:
          type: array
          uniqueItems: true
          maxItems: 6
          items: { $ref: "#/components/schemas/CardField" }
        validUntil:
          { type: string, format: date, description: Printed when fields has valid_until. }
        backText:
          {
            type: string,
            maxLength: 300,
            pattern: "^[^\\x00-\\x1f]*$",
            example: "Jika menemukan kartu ini, mohon kembalikan ke sekolah.",
          }
        status: { $ref: "#/components/schemas/CardTemplateStatus" }
        versionId:
          {
            $ref: "#/components/schemas/Id",
            description: The immutable template version printed cards refer to.,
          }
        version: { $ref: "#/components/schemas/Version" }
    CreateCardTemplateRequest:
      type: object
      additionalProperties: false
      required: [holderKind, name, layout, primaryColour, textColour, fields]
      properties:
        holderKind: { $ref: "#/components/schemas/HolderKind" }
        name: { type: string, minLength: 3, maxLength: 60, pattern: "^[^\\x00-\\x1f]*$" }
        layout: { $ref: "#/components/schemas/CardLayout" }
        primaryColour: { $ref: "#/components/schemas/HexColour" }
        textColour: { $ref: "#/components/schemas/HexColour" }
        fields:
          {
            type: array,
            uniqueItems: true,
            maxItems: 6,
            items: { $ref: "#/components/schemas/CardField" },
          }
        validUntil: { type: string, format: date }
        backText: { type: string, maxLength: 300, pattern: "^[^\\x00-\\x1f]*$" }
    UpdateCardTemplateRequest:
      type: object
      additionalProperties: false
      minProperties: 1
      description: Any field of CreateCardTemplateRequest except holderKind.
      properties:
        name: { type: string, minLength: 3, maxLength: 60, pattern: "^[^\\x00-\\x1f]*$" }
        layout: { $ref: "#/components/schemas/CardLayout" }
        primaryColour: { $ref: "#/components/schemas/HexColour" }
        textColour: { $ref: "#/components/schemas/HexColour" }
        fields:
          {
            type: array,
            uniqueItems: true,
            maxItems: 6,
            items: { $ref: "#/components/schemas/CardField" },
          }
        validUntil: { type: string, format: date }
        backText: { type: string, maxLength: 300, pattern: "^[^\\x00-\\x1f]*$" }
    CardTemplateList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/CardTemplate" } }
        nextCursor: { type: string, maxLength: 200, pattern: "^[A-Za-z0-9_-]+$" }
    CreateCardPrintJobRequest:
      type: object
      additionalProperties: false
      required: [holderKind, sheetLayout]
      description: At most one of classGroupId and holderIds; neither means every active holder of the kind.
      not: { required: [classGroupId, holderIds] }
      properties:
        holderKind: { $ref: "#/components/schemas/HolderKind" }
        classGroupId: { $ref: "#/components/schemas/Id", description: Students only. }
        holderIds:
          {
            type: array,
            minItems: 1,
            maxItems: 1000,
            uniqueItems: true,
            items: { $ref: "#/components/schemas/Id" },
          }
        templateId:
          {
            $ref: "#/components/schemas/Id",
            description: Absent means the active template,
            else the default.,
          }
        sheetLayout: { $ref: "#/components/schemas/CardSheetLayout" }
        issueMissing: { type: boolean, default: false }
    SkippedHolder:
      type: object
      additionalProperties: false
      required: [holderId, reason]
      properties:
        holderId: { $ref: "#/components/schemas/Id" }
        reason: { type: string, enum: [not_active, no_card] }
    CardPrintJob:
      type: object
      additionalProperties: false
      required: [id, status, progress, requestedAt]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        status: { type: string, enum: [queued, running, succeeded, failed] }
        progress: { type: integer, format: int32, minimum: 0, maximum: 100 }
        printedCount: { type: integer, format: int32, minimum: 0, maximum: 1000 }
        issuedCount: { type: integer, format: int32, minimum: 0, maximum: 1000 }
        skipped:
          { type: array, maxItems: 1000, items: { $ref: "#/components/schemas/SkippedHolder" } }
        resultUrl:
          {
            type: string,
            format: uri,
            maxLength: 2000,
            description: Presigned URL valid 15 minutes from this response.,
          }
        requestedAt: { $ref: "#/components/schemas/Instant" }
        finishedAt: { $ref: "#/components/schemas/Instant" }
    SetPersonPhotoRequest:
      type: object
      additionalProperties: false
      required: [uploadId]
      properties:
        uploadId: { $ref: "#/components/schemas/Id" }
    PersonPhotoState:
      type: object
      additionalProperties: false
      required: [holderKind, holderId, hasPhoto, version]
      properties:
        holderKind: { $ref: "#/components/schemas/HolderKind" }
        holderId: { $ref: "#/components/schemas/Id" }
        hasPhoto: { type: boolean }
        version:
          {
            $ref: "#/components/schemas/Version",
            description: The person record's version after the change.,
          }
```

### Errors

| Code                   | Status | Title (shown to users)                      | When                                                                  |
| ---------------------- | ------ | ------------------------------------------- | --------------------------------------------------------------------- |
| `holder-not-active`    | 422    | Siswa atau staf ini tidak aktif di unit ini | FR-003; photo of a person who left                                    |
| `card-already-blocked` | 409    | Kartu sudah diblokir                        | Block, replace or reprint of a blocked card (BR-003)                  |
| `card-not-found`       | 404    | Kartu tidak dikenal                         | Resolve of an unknown code or a code of another unit (FR-007)         |
| `too-many-holders`     | 422    | Maksimal 1.000 kartu per cetak              | A print job whose holder set exceeds 1,000                            |
| `template-not-found`   | 404    | Desain kartu tidak ditemukan                | `templateId` unknown, of another holder kind, or of another unit      |
| `template-retired`     | 409    | Desain kartu ini sudah tidak dipakai        | Update or activate of a `retired` template                            |
| `upload-invalid`       | 422    | Foto harus JPG atau PNG, maksimal 1 MB      | FR-013 type, size or dimension check fails, or the upload is not done |

0001's `card-blocked` (teller deposit) and `invalid-status` stay owned by 0001 and are returned by the facade.

### Events

| Event                 | Published when                            | Payload         | Consumers                                                       |
| --------------------- | ----------------------------------------- | --------------- | --------------------------------------------------------------- |
| `people.card_issued`  | A card is issued (FR-002, FR-005, FR-016) | `CardIssuedV1`  | none required; 0022 may cache resolvable codes                  |
| `people.card_blocked` | A card is blocked (FR-002, FR-004–FR-006) | `CardBlockedV1` | 0022 (drop a cached code); notify (0015): operators on `misuse` |

```yaml
components:
  schemas:
    CardIssuedV1:
      type: object
      required: [schema_version, unit_id, card_id, holder_kind, holder_id, issued_at]
      properties:
        schema_version: { type: integer, const: 1 }
        unit_id: { type: string, format: uuid }
        card_id: { type: string, format: uuid }
        holder_kind: { type: string, enum: [student, staff] }
        holder_id: { type: string, format: uuid }
        replaces_card_id: { type: string, format: uuid }
        issued_at: { type: string, format: date-time }
    CardBlockedV1:
      type: object
      required: [schema_version, unit_id, card_id, holder_kind, holder_id, reason, blocked_at]
      properties:
        schema_version: { type: integer, const: 1 }
        unit_id: { type: string, format: uuid }
        card_id: { type: string, format: uuid }
        holder_kind: { type: string, enum: [student, staff] }
        holder_id: { type: string, format: uuid }
        reason: { type: string, enum: [lost, damaged, misuse, replaced, holder_left] }
        blocked_at: { type: string, format: date-time }
```

Declare these payload types in `people/events.go` and publish through the outbox in the card transaction.
Payloads never carry the code. Consumers process each event with `event.Once`.

Consumed from [0007](0007-school-structure-and-people.md#events) for FR-006:

| Event                           | Owner payload            | Apply when                                                         |
| ------------------------------- | ------------------------ | ------------------------------------------------------------------ |
| `people.student_status_changed` | `StudentStatusChangedV1` | `fromStatus` is `active` and `event` is `graduated` or `withdrawn` |
| `people.student_transferred`    | `StudentTransferredV1`   | Transfer direction is `out`                                        |
| `people.staff_assignment_ended` | `StaffAssignmentEndedV1` | `activeAssignmentsLeft` is 0                                       |

Handle each event in its unit and record `event.Once` in the transaction that blocks the card.

### Module contracts

`people/contract.go` adds:

```go
type CardID value.ID
type HolderKind string // "student", "staff"

var (
	ErrCardNotFound    = errors.New("people: card not found")     // unknown code or another unit's
	ErrCardBlocked     = errors.New("people: card blocked")
	ErrHolderNotActive = errors.New("people: holder not active")
)

type CardInfo struct {
	ID         CardID
	HolderKind HolderKind
	HolderID   value.ID // StudentID or StaffID
	Status     string   // active | blocked
	Reason     string   // block reason when blocked
	Code       string   // set only in the result of IssueCard
	IssuedAt   time.Time
	Version    int32
}

type CardService interface {
	// ResolveCard accepts the scanned payload with or without the CDK1: prefix, in the ctx unit.
	ResolveCard(ctx context.Context, code string) (CardInfo, error)
	ActiveCardOf(ctx context.Context, kind HolderKind, holder value.ID) (CardInfo, error) // ErrCardNotFound when none
	CardByID(ctx context.Context, id CardID) (CardInfo, error)
	// IssueCard runs in the caller's transaction (the 0001 facade's), blocking the previous active card.
	IssueCard(ctx context.Context, tx pgx.Tx, kind HolderKind, holder value.ID) (CardInfo, error)
	BlockCard(ctx context.Context, tx pgx.Tx, id CardID, version int32, reason string) (CardInfo, error)
	// RenderCards returns one PDF for the active cards of the holders, for the 0001 class sheet.
	RenderCards(ctx context.Context, kind HolderKind, holders []value.ID, layout string) ([]byte, error) // at most 60
}
```

Needs from `finance` (0001, a change to its implementation only): `issueSavingsCard`, `blockSavingsCard`,
`getSavingsCardSheet`, `lookupSavingsCard` and `createTellerDeposit` call `people.CardService`; the
`SavingsCard.id` returned is the people card ID and `accountId` the account of the card's student; `savings_card`
stops taking writes (Data). 0001 gets a Changes entry.

Consumed: `access.Can`, `access.Filter` (0005); `roster.ClassGroupOf`, `roster.StudentsIn` (0007);
`people.Staff`/`StaffAssignable` (own module); `org.Unit`, `org.Letterhead` for the logo and unit name (0004);
`document.PresignUpload`, `document.UploadInfo(ctx, uploadID) (UploadInfo{ContentType, Bytes, Width, Height}, error)`
(needs from document: width and height of an image upload), `document.RenderPDF` with templates
`people.card_sheet` and `people.card_single`; `audit.Record`, `audit.RecordRead` (0009); `entitlement.Check(ctx,
"core", write)` (0006); `kernel/job` for print jobs.

## Data

Schema `people`. Every table: `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`, `ENABLE` and `FORCE ROW LEVEL
SECURITY`, the tenancy policy (USING current or readable unit, WITH CHECK current unit), grants to `cendekia_app` as
listed, an isolation test.

```sql
CREATE TABLE card (id uuid PRIMARY KEY, unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
  holder_kind text NOT NULL CHECK (holder_kind IN ('student','staff')), holder_id uuid NOT NULL,
  code text NOT NULL CHECK (code ~ '^[A-Z2-7]{26}$'),
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','blocked')),
  blocked_reason text CHECK (blocked_reason IN ('lost','damaged','misuse','replaced','holder_left')),
  blocked_at timestamptz, blocked_by uuid, block_note text CHECK (length(block_note) <= 200),
  replaces_card_id uuid REFERENCES card (id), issued_at timestamptz NOT NULL, issued_by uuid NOT NULL,
  last_template_version_id uuid, last_printed_at timestamptz, print_count integer NOT NULL DEFAULT 0,
  source_savings_card_id uuid UNIQUE,                      -- backfill trace to finance.savings_card
  version integer NOT NULL DEFAULT 1,
  CHECK ((status = 'blocked') = (blocked_reason IS NOT NULL AND blocked_at IS NOT NULL)));
CREATE UNIQUE INDEX card_code ON card (code);                                     -- global: a code resolves once
CREATE UNIQUE INDEX card_one_active ON card (unit_id, holder_kind, holder_id) WHERE status = 'active'; -- BR-001
CREATE INDEX card_holder ON card (unit_id, holder_kind, holder_id, issued_at DESC);
-- Trigger: refuses UPDATE of code, holder_kind, holder_id, issued_at, and status 'blocked' -> 'active' (BR-003).
-- Grants: SELECT, INSERT, UPDATE (no DELETE, BR-005).

CREATE TABLE card_template (id uuid PRIMARY KEY, unit_id ...,
  holder_kind text NOT NULL CHECK (holder_kind IN ('student','staff')),
  status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','active','retired')),
  current_version_id uuid NOT NULL, version integer NOT NULL DEFAULT 1);
CREATE UNIQUE INDEX card_template_active ON card_template (unit_id, holder_kind) WHERE status = 'active';
-- Grants: SELECT, INSERT, UPDATE.

CREATE TABLE card_template_version (id uuid PRIMARY KEY, unit_id ..., template_id uuid NOT NULL REFERENCES card_template (id),
  name text NOT NULL CHECK (length(name) BETWEEN 3 AND 60), layout text NOT NULL CHECK (layout IN ('id1_portrait','id1_landscape')),
  primary_colour text NOT NULL CHECK (primary_colour ~ '^#[0-9A-F]{6}$'), text_colour text NOT NULL CHECK (text_colour ~ '^#[0-9A-F]{6}$'),
  fields text[] NOT NULL CHECK (cardinality(fields) <= 6), valid_until date, back_text text CHECK (length(back_text) <= 300),
  created_by uuid NOT NULL, created_at timestamptz NOT NULL DEFAULT now());
-- Append-only: SELECT, INSERT and the refuse-change trigger.

CREATE TABLE card_print_job (id uuid PRIMARY KEY, unit_id ..., requested_by uuid NOT NULL, request jsonb NOT NULL,
  status text NOT NULL CHECK (status IN ('queued','running','succeeded','failed')), progress smallint NOT NULL DEFAULT 0,
  printed_count integer, issued_count integer, skipped jsonb, object_key text, error text,
  requested_at timestamptz NOT NULL DEFAULT now(), finished_at timestamptz);
-- request holds IDs only, never names. Grants: SELECT, INSERT, UPDATE (job columns).
```

`student` and `staff` (0007) each gain `photo_upload_id uuid` (NULL). Migrations: `people/0005_cards.sql` (tables
above, columns), then `people/0006_cards_backfill.sql`: in each unit's write scope, copy every
`finance.savings_card` row into `people.card` (holder = the account's student, same code, status, reason, times,
`source_savings_card_id` = the old ID, `issued_by` the system account). The finance migration revokes `INSERT,
UPDATE` on `finance.savings_card` from `cendekia_app` in the same release; the table is dropped one release later
(expand–contract). A unique code across both tables is guaranteed because codes are copied, not generated.

## Behaviour

Card states:

```mermaid
stateDiagram-v2
    [*] --> active: issueCard / replaceCard / print job with issueMissing / 0001 issueSavingsCard
    active --> blocked: blockCard (lost, damaged, misuse) / reissue (replaced) / holder leaves (holder_left)
    blocked --> [*]
```

Template states: `draft` → `active` (activate) → `retired` (another template of the kind is activated). A draft can
be printed only by naming it in a job (test prints); its versions are immutable.

Print job (`people.card_print`, `kernel/job`, one job per request in the requester's unit scope):

1. Resolve the holder set: class group students on the request day (`roster.StudentsIn`), every active holder of the
   kind, or `holderIds`; refuse over 1,000 at the API (`too-many-holders`).
2. With `issueMissing`, issue cards for holders without one in batches of 200, one transaction per batch.
3. Render in chunks of 100 cards into one PDF, updating `progress`; store the PDF under the unit's object prefix with a
   24-hour lifecycle; record the sensitive read (purpose `print`, target count) before setting `succeeded`.
4. On failure set `failed` with an error code; issued cards stay issued (they are valid cards).

Holder leaving (FR-006): handlers in `people` for the 0007 events block the active card in the event's unit.

## Threat model

Assets: the card code (it opens a student's savings account at the teller and identifies a student at check-in);
children's names and photos on cards and in print PDFs; the guarantee that one holder has one active card.

| Abuse case                                                  | Control                                                                                                                            |
| ----------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| A found or copied card is used to take money                | Cards never authorize money out (BR-004); withdrawals and deductions need the guardian (0013)                                      |
| A lost card is used for attendance check-in by someone else | Block at once by teller, operator or principal (FR-004); a blocked card resolves as blocked (FR-007)                               |
| Guessing codes through `resolveCard`                        | 130-bit random codes (BR-002); unknown and other-unit codes answer the same `card-not-found`; per-subject rate limit of the kernel |
| QR reveals identity numbers                                 | QR holds only `CDK1:` and the random code (BR-002); the face never shows NIK, NISN or birth date (BR-006)                          |
| Print PDFs with children's photos leak                      | Presigned URL 15 minutes, object deleted after 24 hours, sensitive read logged (FR-022), operator-only print                       |
| Unit B resolves unit A's card with a forged `X-Unit-ID`     | Scope resolver and RLS; `card-not-found`                                                                                           |
| Two active cards after concurrent issues                    | Partial unique index (BR-001); the second transaction fails and retries the block-then-insert                                      |
| Codes in logs                                               | Code only in request bodies; audit keeps the last four characters (FR-021)                                                         |
| A blocked card silently reactivated                         | Trigger refuses `blocked` → `active` (BR-003)                                                                                      |

## Acceptance Criteria

### AC-001: C1 happy path: issue a student card

Covers: FR-001, FR-002, BR-002
Given an active student without a card, when an operator issues a card, then `201` returns a card with a 26-character
`code` matching `^[A-Z2-7]{26}$` that equals no NISN, NIS, NIK or name of the student, `people.card_issued` is in the
outbox, and `listCards` afterwards shows the card with `codeLast4` and no `code`.

### AC-002: C1 happy path: reissue blocks the previous card

Covers: FR-002, BR-001
Given a student with an active card A, when an operator issues a card, then card B is `active`, card A is `blocked`
with reason `replaced`, and a query finds exactly one active card for the student.

### AC-003: C2 validation: inactive holders are refused

Covers: FR-003
Given a graduated student and a staff member whose assignment ended yesterday, when an operator issues a card for
each, then both answer `422 holder-not-active` and no card row is written.

### AC-004: C1 happy path: block a lost card at the desk

Covers: FR-004, UX-005
Given an active card, when a teller blocks it with reason `lost`, then it is `blocked` with reason, time and actor,
`people.card_blocked` is in the outbox, and resolving its code returns `status: blocked`, which the teller screen
shows as "Kartu diblokir. Saldo tetap aman.".

### AC-005: C2 validation: a blocked card stays blocked

Covers: BR-003
Given a blocked card, when an operator blocks, replaces or reprints it, then each answers `409 card-already-blocked`;
when a direct SQL update sets its status to `active`, then the trigger refuses it.

### AC-006: C1 happy path: replace in one step

Covers: FR-005
Given an active card, when an operator replaces it with reason `damaged`, then the response holds the blocked old
card and the new active card with its `code`, both written in one transaction (a failure injected after the block
leaves the old card active).

### AC-007: C1 happy path: leaving blocks the card once

Covers: FR-006
Given a student with an active card, when `people.student_status_changed` to `graduated` is delivered twice, then the
card is `blocked` with reason `holder_left` and one audit entry exists.

### AC-008: C4 tenancy: another unit's card is unknown

Covers: FR-007
Given a card of unit A, when a teller of unit B resolves its code with `X-Unit-ID` B, and again with a forged
`X-Unit-ID` A, then the first answers `404 card-not-found` and the second `403 no-membership`, and neither returns a
holder.

### AC-009: C1 happy path: templates are versioned

Covers: FR-008, FR-009, FR-010
Given a draft student template, when the operator updates its colours, activates it, and later activates a second
template, then the first update creates a new `versionId`, the first template becomes `active` then `retired`, and a
card printed before the update still refers to the earlier `versionId`.

### AC-010: C2 validation: template and photo input

Covers: FR-008, FR-013
Given the template form, when an operator sends `primaryColour` `#ff00zz`, seven `fields`, or a 301-character
`backText`, then each answers `422 validation-failed` naming the field; when an operator sets a photo from a 2 MB
JPEG or a GIF, then `422 upload-invalid` and the person keeps no photo.

### AC-011: C1 happy path: default template and preview

Covers: FR-011, FR-012
Given a unit with no active staff template, when an operator prints staff cards without `templateId`, then the PDF
uses the default staff layout with name, position, unit name, logo and QR; when the operator previews a template,
then the PDF shows "Nama Siswa Contoh" and no real student's name.

### AC-012: C1 happy path: a 0001 card keeps working after the backfill

Covers: FR-019, FR-020
Given an account with a 0001 card issued before the migration and an account whose card was issued through
`issueSavingsCard` after it, when a teller lists accounts by each `cardCode` and deposits naming each `cardId`, then
both accounts return with `card.status` `active`, both deposits post, and blocking one through `blockSavingsCard`
makes the next deposit answer `409 card-blocked` with the balance unchanged.

### AC-013: C1 happy path: bulk print a class

Covers: FR-015, FR-016, FR-017
Given class 7A with 30 active students, 28 with cards, when an operator starts a job with `sheetLayout` `a4_10up` and
`issueMissing` true, then the job reaches `succeeded` with `printedCount` 30, `issuedCount` 2, a 3-page PDF whose 30
QR codes decode to `CDK1:` plus each card's code, and a `resultUrl` that fails after 15 minutes.

### AC-014: C2 validation: print job limits and skips

Covers: FR-015, FR-017
Given 1,001 holder IDs, when an operator starts a job, then `422 too-many-holders`; given a list with one graduated
student and one active student without a card and `issueMissing` false, when the job runs, then `skipped` lists them
with `not_active` and `no_card`.

### AC-015: C10 weak network: print job survives a dropped connection

Covers: FR-017, NFR-002
Given a job for 1,000 synthetic students, when the browser loses its connection after starting it and polls again
5 minutes later, then the job is `succeeded`, it took at most 120 seconds from `queued`, and starting it again with
the same `Idempotency-Key` returns the same job.

### AC-016: C1 happy path: single reprint

Covers: FR-018, NFR-003
Given an active card, when an operator reprints it 50 times on staging, then each returns a one-card PDF, the 95th
percentile is at most 2 seconds, and `printCount` is 50.

### AC-017: C3 permission: roles and relations

Covers: FR-004, FR-007
Given a homeroom teacher of 7A, when they resolve a card of a 7A student and of an 8B student, then the first returns
the holder and the second `404 card-not-found`; when they call `issueCard`, `blockCard` or `createCardPrintJob`, then
each answers `403 forbidden`, and the "Kartu" menu is not rendered for them.

### AC-018: C7 audit: writes and reads are recorded

Covers: FR-021, FR-022
Given issue, block, replace, template update, photo change and a print job, when each commits, then an audit entry
holds actor, role, unit, permission, target and old → new values with any code reduced to its last four characters,
and the print job and each resolve have a sensitive read entry.

### AC-019: C5 concurrency: two issues at once

Covers: BR-001
Given an active student, when two operators issue a card for them at the same instant, then both calls succeed in
order, exactly one card is active afterwards and the other is `blocked` with reason `replaced`.

### AC-020: C9 entitlement: cards need only core

Covers: FR-023
Given a unit whose `finance` module is off and `core` is active, when an operator issues and prints cards, then both
succeed; given a unit whose `core` entitlement is not active, then each card operation answers `403
module-not-active`.

### AC-021: C10 weak network: resolve latency

Covers: NFR-001
Given 1,000 cards in a unit on staging, when 500 resolves run, then the 95th percentile is at most 300 ms.

### AC-022: C11 reports: printed cards match the spec

Covers: BR-006, NFR-004
Given a printed `a4_10up` sheet with every template field on, when its PDF text and images are inspected, then it
contains no NIK, NISN, birth date, address or guardian data, each card measures 85.60 × 53.98 mm, and each QR module
is at least 0.5 mm with error correction M.

### AC-023: C12 usability: cards page on a small screen

Covers: UX-001, UX-002, UX-003, UX-004
Given a 360 px screen with a screen reader, when an operator issues, blocks, replaces and prints, then every action
is reachable by keyboard, labelled in Indonesian, statuses are not shown by colour alone, and the colour pickers
refuse a pair with contrast below 4.5:1.

### AC-024: C2 validation: photo removal

Covers: FR-014
Given a student with a photo, when an operator removes it with the current version, then `hasPhoto` is false, the
next printed card shows no photo, and a stale version answers `412 version-conflict`.

### AC-025: C6 money and limits: scanning a card confers no authority

Covers: BR-004
Given an active card, a savings account with a positive balance and a teller authorised to resolve the card and
operate the withdrawal desk, when the teller resolves the code and submits a withdrawal approval (0013) with the
card data as the only credential, then the scan identifies the holder and the approval is refused. No journal or receipt
is created and the savings and custody balances are unchanged. Given a caller without card read permission, when
they submit the same valid code, then the resolve returns `403 forbidden` and no holder details.

### AC-026: C7 audit: cards survive a holder's departure

Covers: BR-005
Given a student with an active replacement card and a blocked predecessor, when the student graduates and the
leaving event is handled, then both rows retain their original IDs and codes, the replacement is blocked with
reason `holder_left`, and the issue and block audit history still refers to those IDs. When a delete of either row
is attempted in the unit's scope as `cendekia_app`, then the database denies it and both rows remain.

## Stories

| Story   | Title                                                                      | Delivers                                      | Depends on       | Size |
| ------- | -------------------------------------------------------------------------- | --------------------------------------------- | ---------------- | ---- |
| ST-32.0 | Contract: people card, template, print and photo stubs; events; `pnpm gen` | Contract                                      | —                | S    |
| ST-32.1 | Backend: card table, issue, block, replace, resolve, `CardService`         | AC-001–AC-008, AC-017, AC-019, AC-021, AC-026 | ST-32.0          | M    |
| ST-32.2 | Backend: backfill from `savings_card` and the 0001 facade                  | AC-012, AC-025                                | ST-32.1          | M    |
| ST-32.3 | Backend: templates with versions, preview, photos                          | AC-009, AC-010, AC-011, AC-024                | ST-32.0          | M    |
| ST-32.4 | Backend: print job and single reprint with PDF templates                   | AC-013–AC-016, AC-022                         | ST-32.1, ST-32.3 | L    |
| ST-32.5 | Backend: audit, sensitive reads, entitlement checks                        | AC-018, AC-020                                | ST-32.1          | S    |
| ST-32.6 | Web: cards page with issue, block, replace, reprint                        | AC-004, AC-023                                | ST-32.0          | M    |
| ST-32.7 | Web: template editor with live preview and photo upload                    | AC-009, AC-023                                | ST-32.0          | M    |
| ST-32.8 | Web: print job screen with progress and skips                              | AC-013, AC-014, AC-023                        | ST-32.0          | S    |
| ST-32.9 | Docs: operator guide "Kartu siswa dan staf"                                | UX-001                                        | ST-32.6          | S    |

## Rollout

- Flag `people.cards` for the new operations and screens. The 0001 facade (ST-32.2) ships without a flag, because the
  backfill and the write revoke must happen together; it is proven on a staging copy of the Pilot's cards before
  production.
- Entitlement: `core` (free); no paid module.
- Order: staging with synthetic cards → backfill on a copy of production data with a count check (rows in
  `savings_card` = rows in `people.card` with `source_savings_card_id`) → production.
- Rollback: turning the flag off hides the new screens; the facade stays, because 0001 cards now live in `people`.
  Rolling back the facade means restoring `savings_card` writes from the backfill trace, rehearsed once on staging.

## Open Questions

- [NON-BLOCKING] 0005's matrix names `finance.card.read` and `finance.card.block`, while 0001's operations declare
  `finance.savings_card.create` and `finance.savings_card.block`. Default assumed: 0001's names stand. Reconcile
  those rows in 0005 when syncing the grants for this spec.
- [NON-BLOCKING] Do schools want photos on student cards, and do they need guardian consent for printing them?
  Default assumed: photos optional per template; a consent purpose `card_photo` (0009) is checked before printing a
  photo once the foundation creates that purpose.
- [NON-BLOCKING] QR read rate on the low-end phones the Pilot's tellers use (NFR-004). Default assumed: 0.5 mm module
  and level M, measured on two Pilot phones before the flag turns on.
- [NON-BLOCKING] Should a card carry a printed expiry (`valid_until`) per school year? Default assumed: optional
  template field; codes do not expire.
- [NON-BLOCKING] Should the mobile app (0025) show the child's card QR? Default assumed: no in v0.4.0, since a screen
  QR could be shown by anyone holding the phone.

## Changes

- 2026-12-05: first draft from ROADMAP EP-32 and 0001/FR-006–FR-008; cards move from `finance` to `people`.
- 6 December 2026: closed requirement coverage and EARS gaps; aligned with conventions
- 24 December 2026: added the first slice; cards of people who left stop working without an event.

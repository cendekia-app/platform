# 0081. Room inventory and consumables

Status: Adopted for build under Fariz's delegation, 2026-12-26; awaiting his review
Owner: Fariz
Lane: 3
Release: v1.0.0
Epics: EP-70
Modules: procurement, access, audit, org, people, apps/frontend/web
Updated: 2026-12-26

## Objective

A facilities officer can find the school's projector in July, identify its borrower and show when it was last seen. The supply cupboard can be restocked before a class runs out of paper.

## Evidence and assumptions

Sources opened on 2026-12-26. None states a school year.

- [MAN Jeneponto's lending form](https://manjeneponto.sch.id/ptsp/layanan-terpadu/persetujuan-peminjaman-sarpras) pairs condition with dates of issue and return. [Maluku's room card example](https://rsudhaulussy.malukuprov.go.id/artikel/AbdRYGPYJ8) discusses the 2026 public inventory context, including changes of room and the custodian's checks. It describes a hospital. Use the room workflow without claiming a school complies with government reporting.
- [England's school guidance](https://www.gov.uk/guidance/buying-procedures-and-procurement-law-for-schools/how-to-manage-your-fixed-assets), updated 2026-01-28, leaves asset limits to the school. [Snipe-IT](https://snipe-it.readme.io/docs/snipe-it-mobile) looks up labels and audits on a phone. [Sortly](https://help.sortly.com/how-do-i-set-min-levels-on-items) filters at or below minimum. [ERPNext](https://docs.frappe.io/erpnext/purchase-receipt) links received stock to its order. Form and product publication dates unconfirmed.
- EP-70 assumes the school has room sheets and paper loans that disagree after a move. A shared record by code lets the officer print a current room list and see equipment still out.

## Non-Goals

Property titles, depreciation, replacing official government forms, permitting disposal by itself or lending to children. Register only staff responsibility.

## Requirements

- FR-001. When an operator registers a unique school code, item, year, condition, funding, room and active staff custodian, procurement shall show it on the asset and room views. Optional purchase line links only to accepted, unallocated pieces here. Record moves and new custody.
- FR-002. When lending one serviceable item, the officer shall choose an active staff borrower and due date. Only one loan may be open. Return records the condition. No disposal or move during a loan.
- FR-003. When scanning a code or typing it, the officer shall see the same record and may count it. Keep the day of each observation and any reason for a difference. Flag absent assets for investigation. Consumables use physical counts or explained increases and decreases. Show supplies at or below their minimum.
- FR-004. When the principal records disposal of equipment, the school shall retain the official record number, date and reason and a printable record. Retired codes never return to circulation.
- BR-001. Equipment represents one item. Supplies never go negative. Stale or repeated actions never double count. No name, location or personal identifier on a QR label.
- NFR-001. Each action and list read is audited and each result page has at most 50 rows.

## User experience

- UX-001. Walking a room with a phone, the operator asks what remains unchecked this year. Scan or enter a code, confirm the condition and quantity, then return to the room list. A missing item stays visible. At the counter see borrower and due date before accepting a return.
- UX-002. At a desk the principal reviews by room and prints a disposal record. The treasurer can search and export without edit controls. An empty school can register a donated item even when purchasing is off.

## Contract

Under `/api/v1/procurement`. All writes require an Idempotency-Key. Existing records require If-Match, including "0" for initial rules. Writes return the saved ID and version. GET accepts a UUID cursor and returns up to 50 records in descending ID order, with nextCursor if more remain.

| Operation             | Method and path           | Permission                  | Request or GET result | Success | Covers |
| --------------------- | ------------------------- | --------------------------- | --------------------- | ------- | ------ |
| `listSchoolGoods`     | `GET /goods`              | `procurement.goods.read`    | GoodsRegister         | 200     | FR-001 |
| `registerSchoolGoods` | `POST /goods`             | `procurement.goods.create`  | GoodsRegistration     | 201     | FR-001 |
| `moveSchoolGoods`     | `POST /goods/{id}/move`   | `procurement.goods.update`  | GoodsLocation         | 201     | FR-001 |
| `lendSchoolGoods`     | `POST /goods/{id}/lend`   | `procurement.loan.create`   | GoodsLoan             | 201     | FR-002 |
| `returnSchoolGoods`   | `POST /goods/{id}/return` | `procurement.loan.return`   | GoodsReturn           | 201     | FR-002 |
| `countSchoolGoods`    | `POST /goods/{id}/count`  | `procurement.count.create`  | GoodsCount            | 201     | FR-003 |
| `adjustSchoolSupply`  | `POST /goods/{id}/adjust` | `procurement.supply.update` | GoodsAdjustment       | 201     | FR-003 |
| `retireSchoolGoods`   | `POST /goods/{id}/retire` | `procurement.goods.retire`  | GoodsRetirement       | 201     | FR-004 |

```yaml
components:
  schemas:
    GoodsLocation:
      type: object
      required: [room, custodianId]
      properties:
        room: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]+$' }
        custodianId: { type: string, format: uuid, maxLength: 36 }
    GoodsRegistration:
      type: object
      required:
        [code, item, room, custodianId, source, year, condition, consumable, quantity, minimum]
      properties:
        code: { type: string, maxLength: 40, pattern: "^[A-Z0-9][A-Z0-9./_-]{0,39}$" }
        item: { type: string, minLength: 1, maxLength: 120, pattern: '^[^\x00-\x1f]+$' }
        room: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]+$' }
        custodianId: { type: string, format: uuid, maxLength: 36 }
        source: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]+$' }
        year: { type: integer, format: int32, minimum: 1900, maximum: 2200 }
        condition: { type: string, enum: [good, repair, broken] }
        consumable: { type: boolean }
        quantity: { type: integer, format: int32, minimum: 0, maximum: 100000 }
        minimum: { type: integer, format: int32, minimum: 0, maximum: 100000 }
        purchaseId: { type: string, format: uuid, maxLength: 36 }
        line: { type: integer, format: int32, minimum: 1, maximum: 30 }
    GoodsLoan:
      type: object
      required: [borrowerId, dueOn]
      properties:
        borrowerId: { type: string, format: uuid, maxLength: 36 }
        dueOn: { type: string, format: date, maxLength: 10 }
    GoodsReturn:
      type: object
      required: [condition]
      properties:
        condition: { type: string, enum: [good, repair, broken] }
    GoodsCount:
      type: object
      required: [quantity, condition]
      properties:
        quantity: { type: integer, format: int32, minimum: 0, maximum: 100000 }
        condition: { type: string, enum: [good, repair, broken] }
        reason: { type: string, minLength: 1, maxLength: 300, pattern: '^[^\x00-\x1f]+$' }
    GoodsAdjustment:
      type: object
      required: [incoming, quantity, reason]
      properties:
        incoming: { type: boolean }
        quantity: { type: integer, format: int32, minimum: 1, maximum: 100000 }
        reason: { type: string, minLength: 1, maxLength: 300, pattern: '^[^\x00-\x1f]+$' }
    GoodsRetirement:
      type: object
      required: [reference, reason]
      properties:
        reference: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]+$' }
        reason: { type: string, minLength: 1, maxLength: 300, pattern: '^[^\x00-\x1f]+$' }
```

| Problem          | HTTP | Title                                              | When                                      |
| ---------------- | ---- | -------------------------------------------------- | ----------------------------------------- |
| operations-off   | 403  | Fitur ini belum dibuka untuk sekolah Anda          | Flag off                                  |
| operations-state | 409  | Status sudah berubah. Muat ulang untuk melanjutkan | Out of order                              |
| operations-staff | 409  | Akun Anda belum terhubung ke data pegawai          | No staff link                             |
| goods-code       | 409  | Kode barang sudah dipakai. Pilih kode lain         | Duplicate code                            |
| goods-quantity   | 422  | Periksa jumlah barang dan sisa stok                | Negative or excessive balance             |
| goods-staff      | 422  | Pilih pegawai yang masih bertugas                  | Unknown or inactive custodian or borrower |
| goods-source     | 422  | Periksa barang yang sudah diterima dari pesanan    | Unknown or exhausted line                 |

GoodsRegister carries the day, active staff choices, items and nextCursor. Items return ID, version, registration, current quantity, condition, loan, last observation and disposal if present. No events. Consume org.Unit, people.StaffOn, access.CurrentStaff, audit.Record and the unit entitlement gate.

## Data and threat model

Procurement owns the register and immutable activity. Use the same unit transaction and replay checks as 0080. Each asset code is unique per unit. A forged scan only searches the authorised register. Staff names come from the unit directory. Forced RLS, no family grants and an independent procurement.inventory flag keep the register private. The school copy includes records and activity.

## Acceptance Criteria

### AC-001 C1 and C2 • Issue and return

Given an accepted projector or a gift, when registered, moved, lent and returned, then the room list shows the new condition. Another loan, duplicate code, cross-unit employee or excess receipt allocation fails. Covers: FR-001, FR-002, BR-001, UX-001.

### AC-002 C6 and C12 • Count a room

Given a label or typed code, when the operator counts an absent item then the record remains, and a later count can locate it. A supply at its minimum is visible and no issue makes it negative. Covers: FR-003, BR-001, UX-001.

### AC-003 C4 and C5 • Disposal

Given equipment on loan, when a principal tries to retire it then nothing changes. After return a documented retirement is final. Another role, unit or family cannot retire it. Stale, conflicting, repeated, disabled and lapsed writes cannot add activity. Covers: FR-004, BR-001, NFR-001, UX-002.

## Stories

ST-70.0 registers contracts. ST-70.3 records inventory and loans. ST-70.4 proves labels, counts and disposal in the browser.

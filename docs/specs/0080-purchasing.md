# 0080. Purchasing for a school

Status: Adopted for build under Fariz's delegation, 2026-12-26; awaiting his review
Owner: Fariz
Lane: 3
Release: v1.0.0
Epics: EP-70
Modules: procurement, access, audit, org, people, apps/frontend/web
Updated: 2026-12-26

## Objective

A teacher can tell whether the projector they requested arrived. The office can match each delivery with the approved order. A treasurer can show which external payment settled the invoice.

## Evidence and assumptions

Sources checked 2026-12-26. The regulations cover the 2026 budget year. Forms and products below have no specified school year.

- [Permendikdasmen 8/2026](https://peraturan.bpk.go.id/Details/345734/permendikdasmen-no-8-tahun-2026) took effect on 6 February. The [ministry announcement of 1 March](https://www.kemendikdasmen.go.id/siaran-pers/14835-permendikdasmen-nomor-82026-tekankan-afirmasi-sekolah-terpencil-dan-tata-kelola-digital-transparan) identifies ARKAS as the planning and reporting system. [Its 8 July implementation note](https://pusatinformasi.rumahpendidikan.kemendikdasmen.go.id/hc/id/articles/55390563223065-Implementasi-Permendikdasmen-No-8-2026-Juknis-BOSP-2026-dalam-Penggunaan-Dana-BOSP-Reguler?sort_by=created_at) includes private schools. Ownership alone cannot decide the funding workflow.
- SIPLah's [handover form](https://pusatinformasi.rumahpendidikan.kemendikdasmen.go.id/hc/id/articles/52430991053465-1-Proses-Pemeriksaan-Berita-Acara-Serah-Terima-Barang-Jasa-BAST-oleh-Satuan-Pendidikan) distinguishes usable pieces and discrepancies. The [document guide](https://pusatinformasi.rumahpendidikan.kemendikdasmen.go.id/hc/id/articles/52430810989593-6-Dokumen-Belanja-Satuan-Pendidikan-yang-Terstandardisasi) shows evidence from negotiation through payment. [Comparison guidance](https://pusatinformasi.rumahpendidikan.kemendikdasmen.go.id/hc/id/articles/52430816512665-Mengapa-Harus-Menggunakan-SIPLah) dated 2025-12-01 describes a marketplace rule. An internal limit cannot override it.
- [Skidmore's requisition](https://www.skidmore.edu/purchasing/forms/new_purchase_order.pdf) has a budget account and priced rows. [Nebo district policy](https://kb.nebo.edu/policy/djb), 2023-05-10, ties quotes and approval to the budget holder. [ERPNext](https://docs.frappe.io/erpnext/purchase-receipt) separates receipt from invoicing. The dates of the form, receipt documentation and SIPLah handover examples were unconfirmed.
- The working assumption from EP-70 is that a message and a detached receipt leave the requester guessing and the principal unable to check past decisions. Start with one supplier and one invoice per order. Revisit when a school needs to split an awarded order.

## Non-Goals

Submitting to marketplaces or government systems, prescribing public purchasing law, keeping vendors' bank details, creating a payable or moving cash. The treasurer records evidence of an existing payment in the school's books. No balance changes here.

## Requirements

- FR-001. When staff submit priced lines with a reason and budget code, procurement shall calculate their sum and show the request to its maker, office, principal and treasury. Cap the total at Rp 1 trillion to keep arithmetic exact across the clients.
- FR-002. When the principal records a policy reference, the school shall set each threshold separately or explicitly leave it unused. Until then no request can start. Freeze these rules on submission. The principal decides first. Above the foundation limit an independent office worker must also record the foundation's signed decision number before ordering. A rejection ends the request and needs a reason or the decision reference.
- FR-003. When ordering, the office shall record the chosen offer first, supplier totals, rationale, order document and optional SIPLah and ARKAS references. Above the comparison threshold require at least two distinct offers. Keep the award within the approved estimate. When inspecting a delivery record the line, document, accepted, damaged and missing quantities. Only accepted items reduce the amount outstanding. Replacements use a new receipt.
- FR-004. Once all quantities arrive, the office shall enter one invoice matching the award. Only the treasurer records payment evidence and its actual day. To correct it they submit a reason. Independent principal approval adds a reversal against the original record, reopening the invoice. Declining preserves payment.
- BR-001. The maker and checker differ by both account and staff. A second reviewer differs from the first. Never rewrite evidence. A retry returns the first ID and version, a changed retry fails. A stale write cannot advance the request.
- NFR-001. Each write appends its audit entry in the same transaction. Register reads must commit a read log before responding (audit.RecordRead, spec 0009). Store no free text in audit fields. Each page has at most 50 entries.

## User experience

- UX-001. A teacher on a phone between lessons sees their requests and the next decision. The entry form shows the estimate as lines change. An empty register offers a first request.
- UX-002. A principal at a desk compares reason, budget, estimate and required checks before deciding. The office files the foundation decision, compares suppliers and checks off partial deliveries from a phone. The register keeps shortages visible.
- UX-003. The treasurer checks the supplier, order, invoice and amount together. Confirmation records a receipt already in hand. Read-only roles retain search and export. Failure keeps the form and retry key.

## Contract

Under `/api/v1/procurement`. All writes require an Idempotency-Key. Existing records require If-Match, including "0" for initial rules. Writes return the saved ID and version. GET accepts a UUID cursor and returns up to 50 records in descending ID order, with nextCursor if more remain.

| Operation                  | Method and path                  | Permission                      | Request or GET result | Success | Covers |
| -------------------------- | -------------------------------- | ------------------------------- | --------------------- | ------- | ------ |
| `listPurchases`            | `GET /requests`                  | `procurement.request.read`      | PurchaseRegister      | 200     | FR-001 |
| `setPurchaseRules`         | `PUT /rules`                     | `procurement.rules.update`      | PurchaseRules         | 201     | FR-002 |
| `requestPurchase`          | `POST /requests`                 | `procurement.request.create`    | PurchaseRequest       | 201     | FR-001 |
| `decidePurchase`           | `POST /requests/{id}/decide`     | `procurement.request.approve`   | PurchaseDecision      | 201     | FR-002 |
| `recordFoundationDecision` | `POST /requests/{id}/foundation` | `procurement.foundation.record` | FoundationDecision    | 201     | FR-002 |
| `orderPurchase`            | `POST /requests/{id}/order`      | `procurement.order.create`      | PurchaseOrder         | 201     | FR-003 |
| `receivePurchase`          | `POST /requests/{id}/receive`    | `procurement.delivery.create`   | PurchaseDelivery      | 201     | FR-003 |
| `invoicePurchase`          | `POST /requests/{id}/invoice`    | `procurement.invoice.create`    | PurchaseInvoice       | 201     | FR-004 |
| `recordPurchasePayment`    | `POST /requests/{id}/pay`        | `procurement.payment.create`    | PurchasePayment       | 201     | FR-004 |
| `correctPurchasePayment`   | `POST /requests/{id}/correct`    | `procurement.payment.correct`   | PurchaseCorrection    | 201     | FR-004 |
| `reviewPurchaseCorrection` | `POST /requests/{id}/review`     | `procurement.payment.approve`   | PurchaseDecision      | 201     | FR-004 |

```yaml
components:
  schemas:
    PurchaseRules:
      type: object
      required: [reference]
      properties:
        reference: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]+$' }
        foundationAbove: { type: integer, format: int64, minimum: 1, maximum: 1000000000000 }
        compareAbove: { type: integer, format: int64, minimum: 1, maximum: 1000000000000 }
    PurchaseLine:
      type: object
      required: [item, quantity, unitAmount]
      properties:
        item: { type: string, minLength: 1, maxLength: 120, pattern: '^[^\x00-\x1f]+$' }
        quantity: { type: integer, format: int32, minimum: 1, maximum: 100000 }
        unitAmount: { type: integer, format: int64, minimum: 1, maximum: 1000000000000 }
    PurchaseRequest:
      type: object
      required: [budget, reason, lines]
      properties:
        budget: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]+$' }
        reason: { type: string, minLength: 1, maxLength: 300, pattern: '^[^\x00-\x1f]+$' }
        lines:
          {
            type: array,
            minItems: 1,
            maxItems: 30,
            items: { $ref: "#/components/schemas/PurchaseLine" },
          }
    PurchaseDecision:
      type: object
      required: [approve]
      properties:
        approve: { type: boolean }
        reason: { type: string, minLength: 1, maxLength: 300, pattern: '^[^\x00-\x1f]+$' }
    FoundationDecision:
      type: object
      required: [approve, reference]
      properties:
        approve: { type: boolean }
        reference: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]+$' }
    PurchaseQuote:
      type: object
      required: [supplier, amount]
      properties:
        supplier: { type: string, minLength: 1, maxLength: 120, pattern: '^[^\x00-\x1f]+$' }
        amount: { type: integer, format: int64, minimum: 1, maximum: 1000000000000 }
    PurchaseOrder:
      type: object
      required: [reference, quotes, reason]
      properties:
        reference: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]+$' }
        siplah: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]+$' }
        arkas: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]+$' }
        quotes:
          {
            type: array,
            minItems: 1,
            maxItems: 6,
            items: { $ref: "#/components/schemas/PurchaseQuote" },
          }
        reason: { type: string, minLength: 1, maxLength: 300, pattern: '^[^\x00-\x1f]+$' }
    PurchaseDelivery:
      type: object
      required: [line, accepted, damaged, missing, reference]
      properties:
        line: { type: integer, format: int32, minimum: 1, maximum: 30 }
        accepted: { type: integer, format: int32, minimum: 0, maximum: 100000 }
        damaged: { type: integer, format: int32, minimum: 0, maximum: 100000 }
        missing: { type: integer, format: int32, minimum: 0, maximum: 100000 }
        reference: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]+$' }
    PurchaseInvoice:
      type: object
      required: [reference, amount]
      properties:
        reference: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]+$' }
        amount: { type: integer, format: int64, minimum: 1, maximum: 1000000000000 }
    PurchasePayment:
      type: object
      required: [reference, paidOn]
      properties:
        reference: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]+$' }
        paidOn: { type: string, format: date, maxLength: 10 }
    PurchaseCorrection:
      type: object
      required: [reason]
      properties:
        reason: { type: string, minLength: 1, maxLength: 300, pattern: '^[^\x00-\x1f]+$' }
```

| Problem           | HTTP | Title                                               | When                        |
| ----------------- | ---- | --------------------------------------------------- | --------------------------- |
| operations-off    | 403  | Fitur ini belum dibuka untuk sekolah Anda           | Flag off                    |
| operations-state  | 409  | Status sudah berubah. Muat ulang untuk melanjutkan  | Out of order                |
| operations-staff  | 409  | Akun Anda belum terhubung ke data pegawai           | No staff link               |
| own-request       | 403  | Orang lain yang harus menyetujui                    | Same maker or checker       |
| purchase-policy   | 409  | Kepala sekolah perlu mencatat aturan pengadaan dulu | Missing rules               |
| purchase-total    | 422  | Periksa jumlah dan harga barang                     | Bad sum, award or invoice   |
| purchase-quotes   | 422  | Periksa penawaran dari pemasok yang berbeda         | Missing or duplicate quotes |
| purchase-delivery | 422  | Periksa jumlah barang yang belum diterima           | Wrong line or excess        |
| evidence-used     | 409  | Bukti ini sudah dicatat. Periksa nomor dokumen      | Duplicate payment           |

PurchaseRegister contains the current rules and version, caller staff ID, school day, items and nextCursor. Each item has its ID, version, request, requester, estimate, state, checks required, decisions, order, receipts by line, invoice, payment and correction trail. A missing optional field has no value.
No events. Consume access.CurrentStaff and Filter, org.Unit for dates, audit.Record and entitlement through the unit route.

## Data and threat model

Procurement owns policy, orders and their immutable changes, including the payment evidence. Each revision has a unit, target, version, actor, time and key bound to the actor and command. Whole rupiah totals use bigint. Export through the school copy. Keep procurement.purchasing off by default.
Forced RLS and unit-scoped IDs prevent guessing another school's order. Teacher reads use custody. A foundation-wide reader cannot act as a unit officer. No family access. A second tab cannot change a signed-off order. A forged paper reference still needs the school's independent review. The system cannot authenticate paper.

## Acceptance Criteria

### AC-001 C1 and C2 • A purchase reaches treasury

Given a configured school, when a teacher submits two lines and the principal agrees, then the frozen limits determine the second approval and quotes. Equal amounts do not cross a limit. Missing evidence, duplicate suppliers or a higher award fail. Covers: FR-001, FR-002, FR-003, UX-001, UX-002.

### AC-002 C3 and C6 • No premature invoice or duplicate settlement

Given a short or damaged delivery, when the office retries and replaces it, then only accepted goods count. A mismatch blocks billing. After payment only a reviewed correction reopens it. Covers: FR-003, FR-004, BR-001, UX-003.

### AC-003 C4 and C5 • Restrict access and races

Given a second school, teacher or family, when they ask for another maker's request then they see nothing. A self-decision, stale version, simultaneous loser, reused key or disabled write changes nothing. A lapsed school can read only. Covers: FR-001, FR-002, BR-001, NFR-001.

## Stories

ST-70.0 registers contracts. ST-70.1 stores policy and purchase revisions. ST-70.2 delivers the role journeys and live proof.

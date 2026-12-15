# 0032. Plans and prepaid credits

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.2.0
Epics: EP-75 (#546)
Modules: billing, apps/frontend/web (Settings), apps/frontend/admin (console)
Depends on: 0002 (console scope, ST-10.8), 0004 (a unit's foundation), 0005 (permissions), 0006 (the agreement that
names the plan), 0009 (audit)
Updated: 2026-12-15

## Objective

A foundation sees, under Settings, the plan its agreement is on, its period, quota and modules, and one prepaid
balance of service credits (AI, WhatsApp, SMS) sold at cost. A school asks for a top-up and pays by bank transfer;
Cendekia staff record the top-up in the console only after the transfer is verified in the bank account, so the
balance never rises on a promise. Every rupiah in or out of the balance is an append-only entry with its source.
Success for the Pilot: the console records a verified top-up for the foundation with no database access, the
foundation's operator sees the balance and the entry within one page load, a reservation beyond the available balance
is refused, and the property test proves the balance always equals the sum of its entries.

## Evidence and assumptions

- Evidence: PRD Price: "Extras (WhatsApp, SMS, AI) are prepaid credits at cost." The Pilot price is Rp2,500 per
  student per month.
- Evidence: Fariz, 2026-12-15: the Pilot release includes subscription settings (plans, prepaid AI/WhatsApp/SMS
  credits per the PRD); top-ups are recorded by console staff after a bank transfer is verified, with no payment
  gateway.
- Evidence: spec 0018 (v0.3.0) owns contracts, invoices, metering, tax and collection; its FR-031 funds a dedicated
  prepaid extras balance from verified money with idempotent supplier references. This spec is the Pilot-size subset of
  that balance and keeps its rules, so 0018 extends these tables instead of replacing them.
- Evidence: the backend audit (`audit/backend/SCHEMA.sql`, decision 12) proposes `billing.plan`,
  `billing.credit_tariff`, `billing.credit_wallet` and `billing.credit_entry`, with balance kept by a trigger owned by
  a NOLOGIN role, like the ledger. This spec adopts that design and adds top-up requests.
- Evidence: spec 0006 makes the agreement (foundation, quota, dates) the subscription and its activations the module
  switches. The plan is named on the agreement (`planCode`), owned by `entitlement`.
- Assumption: one rupiah balance per foundation, not one per service, because the foundation pays once and services
  are priced per unit of use. If wrong: a `feature` column on the wallet and three wallets; entries keep their shape.
- Assumption: no consumer spends credits in v0.2.0 (WhatsApp and AI ship in v0.4.0 and later). The consumption
  contract ships tested so those modules plug in without a new review of the balance rules. If wrong: nothing changes
  here; the consumer's own spec cites this contract.
- Assumption: bank account details are not shown in the app. The Cendekia team sends payment instructions through its
  official channel; the app shows the amount and the request reference. If wrong: a console-maintained transfer
  account with a second approver, added by an amendment (see Threat model, T2).

## Non-Goals

- Invoices, tax invoices, metering of active students, dunning and receipts: spec 0018 (v0.3.0).
- Paying through a gateway, virtual account or QRIS: spec 0020 and 0018.
- Creating agreements, activating modules, the quota and the guard: spec 0006 (`entitlement`).
- Sending WhatsApp, SMS or AI requests: their owning modules (0023, EP-53). This spec only funds and debits the balance.
- Refunds of unused credits to the school's bank account: a later amendment; console records an adjustment today.
- Self-serve plan changes and the price calculator: spec 0017.

## Requirements

### Plans and tariffs

- FR-001: When console staff create a plan, the system shall store its code, name, term, rate per student per month
  per module, term multiplier, unit floor per month and onboarding fee at version 1.
- FR-002: When console staff change a plan with `If-Match`, the system shall apply the change and add 1 to the
  version; if any field other than `name` and `active` changes on a plan that an agreement names, then the system
  shall refuse with 409 `plan-in-use` (create a new plan instead).
- FR-003: When console staff add a credit tariff, the system shall store the service, unit, unit price in rupiah and
  effective date; if the date is today or earlier in Asia/Jakarta, then the system shall refuse with 422
  `effective-date-passed`; if the service already has a tariff on that date, then 409 `tariff-exists`.
- FR-004: The system shall treat a service's current tariff on day D as the tariff with the latest effective date on
  or before D, and a service with no such tariff as unavailable.
- FR-005: When `entitlement` asks for a plan by code, the system shall return it or `ErrPlanNotFound`.

### Balance and entries

- FR-006: The system shall keep one balance per foundation, created at zero on the first top-up or top-up request,
  with `balance` (funded minus consumed) and `reserved` (held by open reservations) and `available = balance -
  reserved`.
- FR-007: The system shall change `balance` and `reserved` only through appended entries: `topup` and `adjustment`
  change `balance`, `reserve` raises `reserved`, `consume` lowers `reserved` by its reservation and `balance` by the
  consumed amount, `release` lowers `reserved` by its reservation.
- FR-008: If an entry would make `reserved` negative or `available` negative, then the system shall refuse it and
  record nothing (`ErrInsufficientCredit` for a reservation, 422 `adjustment-exceeds-available` for an adjustment).
- FR-009: When a module reserves credit for a service with a source and source reference, the system shall price the
  quantity at the current tariff, append a `reserve` entry for the requesting unit and return the reservation; a
  second call with the same source and reference shall return the first reservation without a new entry.
- FR-010: When a module consumes a reservation with the quantity used, the system shall append one `consume` entry
  priced at the reservation's tariff; if the quantity used exceeds the reserved quantity, then the system shall refuse
  with `ErrOverConsume`; a reservation has at most one `consume` or `release` entry.
- FR-011: When a module releases a reservation, the system shall append one `release` entry; a consumed or released
  reservation shall be refused with `ErrReservationSettled`.
- FR-012: If a service has no current tariff, then the system shall refuse a reservation with `ErrServiceUnavailable`.

### Top-ups

- FR-013: When an operator or principal asks for a top-up of an amount, the system shall record a `pending` request
  for the unit's foundation with a unique reference, change no balance, and return the request.
- FR-014: If a foundation already has 3 pending requests, then the system shall refuse a new one with 409
  `too-many-pending-topups`.
- FR-015: When the requester's school cancels a pending request, the system shall mark it `cancelled`; a request that
  is not pending shall be refused with 409 `topup-already-decided`.
- FR-016: When console staff verify a pending request with the amount received, the bank reference and the day the
  transfer arrived, the system shall, in one transaction, mark it `verified` and append one `topup` entry for the
  amount received with source `console.topup` and the request reference.
- FR-017: When console staff reject a pending request with a reason of 10 to 500 characters, the system shall mark it
  `rejected` and change no balance.
- FR-018: When console staff record a top-up without a request (a transfer that arrived first), the system shall
  require the bank reference and the arrival day and append one `topup` entry; the same bank reference shall never fund
  the same foundation twice (409 `bank-reference-used`).
- FR-019: When console staff correct a balance, the system shall append one `adjustment` entry, positive or negative,
  with a reason of 10 to 500 characters.
- FR-020: When the available balance falls below the foundation's alert threshold after an entry, the system shall
  publish `billing.credit_low` once per crossing; after a top-up lifts it back to or above the threshold, the next
  crossing publishes again.

### Reads and audit

- FR-021: When a member of a unit asks for the credit balance, the system shall return the foundation's balance,
  reserved, available, alert threshold and whether available is below it; a foundation with no balance yet reads as
  zero.
- FR-022: When a member asks for credit entries, the system shall return the foundation's entries newest first,
  filtered by service, kind and day range.
- FR-023: When a member asks for credit usage of a month, the system shall return per service the quantity and
  rupiah consumed, in total and per unit of the foundation the member may read.
- FR-024: When a member asks for the current tariffs, the system shall return each service with its current tariff or
  no tariff, and the next dated tariff when one is set.
- FR-025: When a member asks for a plan by code, the system shall return its public fields.
- FR-026: When a top-up, adjustment, request decision, plan or tariff is written, the system shall record an audit
  entry in the same transaction with the actor, the permission as action, the target and old → new values; console
  entries go to the platform chain.

## Business Rules

- BR-001: A credit entry is never updated or deleted; a correction is a new `adjustment`.
- BR-002: `balance` and `reserved` are written only by the entry trigger, owned by the NOLOGIN role `cendekia_wallet`;
  `cendekia_app` and `cendekia_console` cannot `UPDATE` them.
- BR-003: Schools only spend (`reserve`, `consume`, `release`); only console staff fund (`topup`, `adjustment`).
- BR-004: Money is integer rupiah. A top-up request is between Rp10.000 and Rp50.000.000.
- BR-005: A balance belongs to one foundation; a unit reads and spends only its own foundation's balance, and an entry
  names the unit that spent it.
- BR-006: A tariff is append-only; a price change is a new dated tariff, and a reservation keeps the tariff it was
  priced at.
- BR-007: The person who verifies a top-up is a console staff member, never a member of the paying foundation.

## Quality Requirements

- NFR-001: Reservation latency: p95 under 50 ms with 20 concurrent reservations on one balance (set by: this spec,
  0015's send path budget).
- NFR-002: Concurrency: 100 concurrent reservations that together exceed the available balance never drive it below
  zero (set by: BR-002).
- NFR-003: The nightly check finds `balance = Σ funded − Σ consumed` and `reserved = Σ open reservations` for every
  wallet (set by: this spec; runs with 0011's reconciliation job).

## User Experience

- UX-001: Settings shows a "Langganan" page to operators, principals and foundation board members, in the Settings
  group of the sidebar, as a bento grid: plan card (plan name, term, rate "Rp2.500 / siswa / bulan"), period card
  (start and end date, days left), quota card (latest active count / quota with a meter and the time it was counted),
  and a modules card listing each module with its state ("Aktif", "Hanya baca", "Belum aktif") and dates. With no
  agreement it shows "Belum ada langganan aktif. Hubungi tim Cendekia." and no empty cards.
  The agreement fields come from `getCurrentAgreement` (0006, `GET /api/v1/entitlement/agreement`, 404 `no-agreement`,
  permission `entitlement.agreement.read`), the modules from `listUnitEntitlements` and the plan from `getPlan`. A module
  that is not active is shown as "Belum aktif" here; its own pages answer 404 as 0006 says.
- UX-002: Settings shows a "Kredit layanan" page to the same roles: available balance as the headline figure, reserved
  and alert threshold beside it, this month's usage per service (WhatsApp, SMS, AI) with quantity and rupiah, the
  current tariff per service ("Belum tersedia" without one), pending top-up requests, and the entry history table with
  service, kind and date filters. Below the threshold it shows "Saldo kredit hampir habis. Ajukan isi ulang agar
  layanan tidak berhenti."
- UX-003: "Ajukan isi ulang" opens a form for the amount (Rp10.000 to Rp50.000.000). On success it shows the request
  reference and "Tim Cendekia akan mengirim petunjuk pembayaran. Saldo bertambah setelah transfer diverifikasi." The
  request appears as "Menunggu verifikasi" with a "Batalkan" action until it is decided. Only operators and principals
  see the action; board members read only.
- UX-004: Every amount uses the rupiah format of `@cendekia/i18n`; every figure on a card shows its loading skeleton,
  an error state with "Coba lagi", and never a zero while loading.
- UX-005: The console lists pending top-up requests oldest first with foundation, amount, reference and age; verify
  asks for amount received, bank reference and arrival day; reject asks for a reason. It also lists plans, tariffs and
  each foundation's balance with its entries and an adjustment form that needs a reason.

## Contract

Base path `/api/v1/billing`. Tenant operations take `X-Unit-ID`; the foundation is the unit's. Console operations live
under `/console/...`, need `console_staff`, take no unit header and run in the console scope (0002 ST-10.8).

### Operations (`billing`, tenant)

| Operation            | Method and path                                         | Permission             | Idempotency | Success | Errors (codes)            | Covers                 |
| -------------------- | ------------------------------------------------------- | ---------------------- | ----------- | ------- | ------------------------- | ---------------------- |
| `getPlan`            | `GET /plans/{planCode}`                                 | `billing.plan.read`    | —           | 200     | —                         | FR-025, UX-001         |
| `getCreditBalance`   | `GET /credits/balance`                                  | `billing.credit.read`  | —           | 200     | —                         | FR-021, UX-002         |
| `listCreditEntries`  | `GET /credits/entries`                                  | `billing.credit.read`  | —           | 200     | —                         | FR-022, UX-002         |
| `getCreditUsage`     | `GET /credits/usage`                                    | `billing.credit.read`  | —           | 200     | `invalid-month`           | FR-023, UX-002         |
| `listCreditTariffs`  | `GET /credits/tariffs`                                  | `billing.credit.read`  | —           | 200     | —                         | FR-024, UX-002         |
| `listTopUpRequests`  | `GET /credits/top-up-requests`                          | `billing.credit.read`  | —           | 200     | —                         | FR-013, UX-003         |
| `createTopUpRequest` | `POST /credits/top-up-requests`                         | `billing.topup.create` | key         | 201     | `too-many-pending-topups` | FR-013, FR-014, BR-004 |
| `cancelTopUpRequest` | `POST /credits/top-up-requests/{topUpRequestId}/cancel` | `billing.topup.create` | —           | 200     | `topup-already-decided`   | FR-015                 |

Roles: `operator`, `principal` and `foundation_board` hold `billing.plan.read` and `billing.credit.read`;
`operator` and `principal` hold `billing.topup.create`. `listCreditEntries` orders by `createdAt desc, id`, default
50, maximum 200, filters `feature`, `kind`, `from`, `to` (dates). `listTopUpRequests` orders by `requestedAt desc, id`,
filter `status`. `getCreditUsage` takes `month` (`YYYY-MM`, required).

### Operations (`billing`, console)

| Operation                  | Method and path                                           | Permission              | Idempotency | Success | Errors (codes)                                 | Covers                 |
| -------------------------- | --------------------------------------------------------- | ----------------------- | ----------- | ------- | ---------------------------------------------- | ---------------------- |
| `listPlans`                | `GET /console/plans`                                      | `billing.plan.read`     | —           | 200     | —                                              | FR-001, UX-005         |
| `createPlan`               | `POST /console/plans`                                     | `billing.plan.create`   | key         | 201     | `plan-exists`                                  | FR-001, FR-026         |
| `updatePlan`               | `PATCH /console/plans/{planCode}`                         | `billing.plan.update`   | If-Match    | 200     | `plan-in-use`                                  | FR-002, FR-026         |
| `listCreditTariffHistory`  | `GET /console/tariffs`                                    | `billing.tariff.read`   | —           | 200     | —                                              | FR-004, UX-005         |
| `createCreditTariff`       | `POST /console/tariffs`                                   | `billing.tariff.create` | key         | 201     | `effective-date-passed`, `tariff-exists`       | FR-003, FR-026, BR-006 |
| `listConsoleTopUpRequests` | `GET /console/top-up-requests`                            | `billing.topup.verify`  | —           | 200     | —                                              | UX-005                 |
| `verifyTopUpRequest`       | `POST /console/top-up-requests/{topUpRequestId}/verify`   | `billing.topup.verify`  | key         | 200     | `topup-already-decided`, `bank-reference-used` | FR-016, FR-020, FR-026 |
| `rejectTopUpRequest`       | `POST /console/top-up-requests/{topUpRequestId}/reject`   | `billing.topup.verify`  | —           | 200     | `topup-already-decided`                        | FR-017, FR-026         |
| `createTopUp`              | `POST /console/foundations/{foundationId}/top-ups`        | `billing.topup.verify`  | key         | 201     | `bank-reference-used`, `foundation-not-found`  | FR-018, FR-026         |
| `createCreditAdjustment`   | `POST /console/foundations/{foundationId}/adjustments`    | `billing.credit.adjust` | key         | 201     | `adjustment-exceeds-available`                 | FR-019, FR-026, BR-001 |
| `getConsoleCreditBalance`  | `GET /console/foundations/{foundationId}/credits`         | `billing.credit.adjust` | —           | 200     | —                                              | FR-021, UX-005         |
| `listConsoleCreditEntries` | `GET /console/foundations/{foundationId}/credits/entries` | `billing.credit.adjust` | —           | 200     | —                                              | FR-022, UX-005         |
| `updateCreditAlert`        | `PATCH /console/foundations/{foundationId}/credits`       | `billing.credit.adjust` | If-Match    | 200     | —                                              | FR-020                 |

Only `console_staff` holds the console permissions. `listConsoleTopUpRequests` orders by `requestedAt, id` (oldest
first), filters `status` (default `pending`), `foundationId`.

### Schemas

```yaml
components:
  schemas:
    Plan:
      type: object
      required:
        [
          code,
          name,
          term,
          ratePerStudentMonth,
          termMultiplierBp,
          unitFloorMonth,
          onboardingFee,
          active,
          version,
        ]
      properties:
        code: { type: string, pattern: "^[a-z0-9_]{2,40}$" }
        name: { type: string, minLength: 1, maxLength: 100 }
        term: { type: string, enum: [pilot, semester, one_year, two_years] }
        ratePerStudentMonth: { type: integer, format: int64, minimum: 0 } # rupiah, per module
        termMultiplierBp: { type: integer, format: int32, minimum: 1, maximum: 100000 } # 9000 = x0.9
        unitFloorMonth: { type: integer, format: int64, minimum: 0 }
        onboardingFee: { type: integer, format: int64, minimum: 0 }
        active: { type: boolean }
        version: { type: integer, format: int32, minimum: 1 }
    CreditFeature: { type: string, enum: [ai, whatsapp, sms] }
    CreditTariff:
      type: object
      required: [id, feature, unitLabel, unitPrice, effectiveFrom]
      properties:
        id: { type: string, format: uuid }
        feature: { $ref: "#/components/schemas/CreditFeature" }
        unitLabel: { type: string, enum: [message, segment, 1k_tokens] }
        unitPrice: { type: integer, format: int64, minimum: 1 }
        effectiveFrom: { type: string, format: date }
    ServiceTariff:
      type: object
      required: [feature]
      properties:
        feature: { $ref: "#/components/schemas/CreditFeature" }
        current: { $ref: "#/components/schemas/CreditTariff" }
        next: { $ref: "#/components/schemas/CreditTariff" }
    CreditBalance:
      type: object
      required: [balance, reserved, available, lowBalanceAlert, low, version]
      properties:
        balance: { type: integer, format: int64, minimum: 0 }
        reserved: { type: integer, format: int64, minimum: 0 }
        available: { type: integer, format: int64, minimum: 0 }
        lowBalanceAlert: { type: integer, format: int64, minimum: 0 }
        low: { type: boolean }
        version: { type: integer, format: int32, minimum: 1 }
    CreditEntry:
      type: object
      required: [id, kind, amount, source, createdAt]
      properties:
        id: { type: string, format: uuid }
        kind: { type: string, enum: [topup, adjustment, reserve, consume, release] }
        feature: { $ref: "#/components/schemas/CreditFeature" }
        unitId: { type: string, format: uuid }
        quantity: { type: integer, format: int32, minimum: 0 }
        amount: { type: integer, format: int64 } # signed only for adjustment
        reservationId: { type: string, format: uuid }
        source: { type: string, maxLength: 40 }
        sourceRef: { type: string, maxLength: 100 }
        reason: { type: string, maxLength: 500 }
        createdAt: { type: string, format: date-time }
    CreditUsage:
      type: object
      required: [month, services]
      properties:
        month: { type: string, pattern: "^[0-9]{4}-(0[1-9]|1[0-2])$" }
        services:
          type: array
          maxItems: 3
          items:
            type: object
            required: [feature, quantity, amount, units]
            properties:
              feature: { $ref: "#/components/schemas/CreditFeature" }
              quantity: { type: integer, format: int64, minimum: 0 }
              amount: { type: integer, format: int64, minimum: 0 }
              units:
                type: array
                maxItems: 200
                items:
                  type: object
                  required: [unitId, quantity, amount]
                  properties:
                    unitId: { type: string, format: uuid }
                    quantity: { type: integer, format: int64, minimum: 0 }
                    amount: { type: integer, format: int64, minimum: 0 }
    TopUpRequest:
      type: object
      required: [id, reference, amount, status, requestedAt, version]
      properties:
        id: { type: string, format: uuid }
        reference: { type: string, pattern: "^KRD-[0-9A-Z]{8}$" }
        amount: { type: integer, format: int64, minimum: 10000, maximum: 50000000 }
        status: { type: string, enum: [pending, verified, rejected, cancelled] }
        requestedAt: { type: string, format: date-time }
        decidedAt: { type: string, format: date-time }
        receivedAmount: { type: integer, format: int64, minimum: 1 }
        receivedOn: { type: string, format: date }
        rejectReason: { type: string, maxLength: 500 }
        version: { type: integer, format: int32, minimum: 1 }
    CreateTopUpRequest:
      type: object
      required: [amount]
      properties:
        amount: { type: integer, format: int64, minimum: 10000, maximum: 50000000 }
    VerifyTopUpRequest:
      type: object
      required: [receivedAmount, bankReference, receivedOn]
      properties:
        receivedAmount: { type: integer, format: int64, minimum: 1, maximum: 1000000000 }
        bankReference:
          { type: string, minLength: 3, maxLength: 100, pattern: "^[A-Za-z0-9 ./_-]+$" }
        receivedOn: { type: string, format: date }
    CreateCreditAdjustment:
      type: object
      required: [amount, reason]
      properties:
        amount:
          {
            type: integer,
            format: int64,
            minimum: -1000000000,
            maximum: 1000000000,
            not: { const: 0 },
          }
        reason: { type: string, minLength: 10, maxLength: 500 }
```

The console top-up (`createTopUp`) takes `VerifyTopUpRequest`'s fields. `receivedOn` may not be after today in
Asia/Jakarta (422 `validation-failed`).

### Errors

| Code                           | Status | Title (shown to users)                                   | When                   |
| ------------------------------ | ------ | -------------------------------------------------------- | ---------------------- |
| `plan-exists`                  | 409    | Kode paket sudah dipakai                                 | FR-001                 |
| `plan-in-use`                  | 409    | Paket sudah dipakai langganan; buat paket baru           | FR-002                 |
| `effective-date-passed`        | 422    | Tanggal berlaku harus setelah hari ini                   | FR-003                 |
| `tariff-exists`                | 409    | Tarif layanan ini untuk tanggal tersebut sudah ada       | FR-003                 |
| `too-many-pending-topups`      | 409    | Masih ada 3 pengajuan isi ulang yang menunggu verifikasi | FR-014                 |
| `topup-already-decided`        | 409    | Pengajuan ini sudah diproses                             | FR-015, FR-016, FR-017 |
| `bank-reference-used`          | 409    | Referensi transfer ini sudah dicatat                     | FR-018                 |
| `adjustment-exceeds-available` | 422    | Koreksi melebihi saldo yang tersedia                     | FR-008, FR-019         |
| `invalid-month`                | 422    | Bulan tidak valid                                        | FR-023                 |
| `foundation-not-found`         | 404    | Yayasan tidak ditemukan                                  | FR-018                 |

### Events

| Event                      | Published when                                 | Payload                                                               | Consumers            |
| -------------------------- | ---------------------------------------------- | --------------------------------------------------------------------- | -------------------- |
| `billing.credit_topped_up` | A `topup` entry is appended (FR-016, FR-018)   | `CreditToppedUpV1 { foundation_id, entry_id, amount, balance_after }` | notify (0015, later) |
| `billing.credit_low`       | Available crosses below the threshold (FR-020) | `CreditLowV1 { foundation_id, available, threshold }`                 | notify (0015, later) |

### Module contracts

`modules/billing/contract.go`:

```go
package billing

var (
	ErrPlanNotFound        = errors.New("billing: plan not found")
	ErrInsufficientCredit  = errors.New("billing: insufficient credit")
	ErrServiceUnavailable  = errors.New("billing: service has no current tariff")
	ErrOverConsume         = errors.New("billing: consumed quantity exceeds reservation")
	ErrReservationSettled  = errors.New("billing: reservation already consumed or released")
)

type Feature string // "ai", "whatsapp", "sms"

type Plan struct {
	Code                string
	Name                string
	Term                string
	RatePerStudentMonth value.Rupiah
	TermMultiplierBP    int32
	UnitFloorMonth      value.Rupiah
	OnboardingFee       value.Rupiah
	Active              bool
}

// Plans is consumed by entitlement to validate an agreement's plan code (0006).
type Plans interface {
	Plan(ctx context.Context, code string) (Plan, error) // ErrPlanNotFound
}

type Reservation struct {
	ID       value.ID
	Feature  Feature
	Quantity int32
	Amount   value.Rupiah
}

// Credits is consumed by modules that deliver a paid service. The unit and foundation come from ctx's tenancy scope.
// source is "<module>.<what>" (e.g. "notify.whatsapp"); sourceRef is the caller's stable reference, so a retry
// returns the first reservation.
type Credits interface {
	Reserve(ctx context.Context, f Feature, source, sourceRef string, quantity int32) (Reservation, error)
	Consume(ctx context.Context, reservation value.ID, quantityUsed int32) error
	Release(ctx context.Context, reservation value.ID) error
}
```

Consumed: `org` (0004) for a unit's foundation and to validate `foundationId`; `audit.Record` (0009). Kernel: the
console scope and pool (0002 ST-10.8) and `tenancy.current_foundation()`, set from the scope's unit (the audit schema's
helper; whichever story builds it first, the other uses it unchanged). Manifest: `Requires: [org, audit]`.

## Data

Schema `billing`, migration `0001_init.sql`, following `audit/backend/SCHEMA.sql` (billing section) with these tables:

- `plan` (code PK, name, term, rate_per_student_month bigint, term_multiplier_bp int, unit_floor_month bigint,
  onboarding_fee bigint, active, version, created_by, created_at, updated_at). Configuration, readable by every
  tenant; written only by `cendekia_console`.
- `credit_tariff` (id, feature, unit_label, unit_price bigint > 0, effective_from date, created_by, created_at;
  UNIQUE (feature, effective_from)); append-only.
- `credit_wallet` (id, foundation_id UNIQUE, balance, reserved, low_balance_alert, low_alerted bool, version;
  CHECK reserved ≥ 0 AND balance ≥ reserved); balance and reserved written only by the trigger (BR-002).
- `credit_entry` (id, foundation_id, wallet_id, unit_id, kind, feature, tariff_id, quantity, amount, reservation_id,
  source, source_ref, reason, created_by, created_at; UNIQUE (wallet_id, kind, source, source_ref); one terminal entry
  per reservation; kind-specific CHECK as in the audit schema); append-only; statement trigger
  `apply_credit_entries` owned by NOLOGIN `cendekia_wallet`.
- `topup_request` (id, foundation_id, unit_id, reference UNIQUE, amount, status, requested_by, requested_at,
  decided_by, decided_at, received_amount, bank_reference, received_on, reject_reason, topup_entry_id, version;
  UNIQUE (foundation_id, bank_reference) WHERE bank_reference IS NOT NULL).

Row-level security: `cendekia_app` reads wallet, entries and requests of `tenancy.current_foundation()`; inserts
entries only of kinds `reserve`, `consume`, `release` for its own unit; inserts `pending` requests for its own unit;
updates a request only from `pending` to `cancelled`. `cendekia_console` writes under `tenancy.console_scope()`.
Every table has `ENABLE` and `FORCE ROW LEVEL SECURITY`. Down migration drops the schema (no data in production yet).

## Behaviour

```mermaid
stateDiagram-v2
  [*] --> pending: createTopUpRequest
  pending --> verified: verifyTopUpRequest (topup entry)
  pending --> rejected: rejectTopUpRequest
  pending --> cancelled: cancelTopUpRequest
```

A reservation is `open` from its `reserve` entry until its single `consume` or `release` entry. Reserve, consume and
release each run in one transaction; the trigger locks the wallet row (`FOR NO KEY UPDATE`) and the wallet CHECK
refuses an over-reservation, which the adapter maps to `ErrInsufficientCredit`. The low-balance event is decided
inside the same transaction from `low_alerted` and written to the outbox.

## Threat model

| #   | Abuse case                                                           | Control                                                                                                                                     |
| --- | -------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| T1  | A school raises its own balance through the API or SQL               | BR-002, BR-003: app role cannot insert `topup`/`adjustment` nor update balances; RLS + grants test                                          |
| T2  | Someone sends the school fake bank details to steal a top-up payment | No bank details in the app; instructions only through Cendekia's official channel; UX-003 copy                                              |
| T3  | One transfer is credited twice (double click, two staff)             | Idempotency key; `bank-reference-used`; request state machine with version                                                                  |
| T4  | Concurrent sends overspend the balance                               | Wallet row lock in the trigger and CHECK; NFR-002 concurrency test                                                                          |
| T5  | A unit reads another foundation's balance or usage                   | RLS on `current_foundation()`; tenancy isolation test                                                                                       |
| T6  | A consumer charges more than it reserved                             | `ErrOverConsume`; trigger refuses consume above its reservation                                                                             |
| T7  | Console staff credits money that never arrived                       | Audit entry with actor and bank reference; nightly reconciliation against the bank statement by finance (manual, documented in the runbook) |

## Acceptance Criteria

### AC-001: C1 happy path: console verifies a top-up request

Covers: FR-006, FR-013, FR-016, FR-021
Given a foundation with no balance and an operator who asks for Rp500.000, when console staff verify it with
Rp500.000 received, then the request is `verified`, one `topup` entry of Rp500.000 exists, and `getCreditBalance`
returns balance 500000, reserved 0, available 500000.

### AC-002: C2 validation: top-up amounts and pending limit

Covers: FR-014, BR-004
Given a foundation, when an operator asks for Rp9.999 or Rp50.000.001, then 422 `validation-failed`; with 3 pending
requests, a fourth is 409 `too-many-pending-topups`.

### AC-003: C3 permission: only operators and principals ask; only console funds

Covers: FR-013, BR-003, BR-007
Given a foundation board member, a treasurer and a teller, when they call `createTopUpRequest`, then 403 `forbidden`;
given an operator, when they call any `/console/...` operation, then 403 `forbidden`.

### AC-004: C4 tenancy: another foundation's balance is invisible

Covers: BR-005, FR-021, FR-022
Given foundations A and B with balances, when a unit of A reads balance, entries, usage and requests, then only A's
rows return, and a direct SQL insert of a `topup` entry as `cendekia_app` is refused.

### AC-005: C5 concurrency: reservations never overspend

Covers: FR-008, FR-009, NFR-002
Given available Rp10.000 and a tariff of Rp1.000 per message, when 100 concurrent reservations of 1 message run, then
exactly 10 succeed, the rest return `ErrInsufficientCredit`, and available is 0.

### AC-006: C6 money and limits: balance equals its entries

Covers: FR-007, FR-010, FR-011, BR-001, NFR-003
Given any random sequence of top-ups, adjustments, reservations, consumptions and releases (`rapid`), then balance =
Σ topup + Σ adjustment − Σ consume, reserved = Σ open reservations, available ≥ 0, and no entry was updated.

### AC-007: C2 validation: settling a reservation

Covers: FR-010, FR-011, FR-012
Given a reservation of 5 messages, when consumed with 6, then `ErrOverConsume`; consumed with 3, then balance drops
by 3 × tariff and reserved by 5 × tariff; a second consume or a release then returns `ErrReservationSettled`; with no
current tariff, a reservation returns `ErrServiceUnavailable`.

### AC-008: C5 concurrency: idempotent reservations and top-ups

Covers: FR-009, FR-016, FR-018
Given a reservation with source `notify.whatsapp` and reference R, when it is called again with R, then the same
reservation returns and one entry exists; when two console staff verify one request at once, then one succeeds and
the other gets 409 `topup-already-decided`; a second top-up with the same bank reference is 409 `bank-reference-used`.

### AC-009: C2 validation: plans and tariffs

Covers: FR-001, FR-002, FR-003, FR-004
Given a plan named by an agreement, when its rate changes, then 409 `plan-in-use` and its name still changes; a tariff
dated today is 422 `effective-date-passed`; with tariffs dated D−10 and D+5, the current tariff on D is the first and
`listCreditTariffs` returns the second as `next`.

### AC-010: C8 notice: the low-balance event fires once per crossing

Covers: FR-020
Given threshold Rp50.000 and available Rp60.000, when consumption takes it to Rp40.000 and then Rp30.000, then one
`billing.credit_low` is in the outbox; after a top-up to Rp100.000 and consumption to Rp45.000, a second one is.

### AC-011: C7 audit: funding writes are audited

Covers: FR-026
Given a verify, a console top-up, an adjustment, a rejection, a plan change and a tariff, then each has one audit entry
in the platform chain with the console actor, the permission and old → new values.

### AC-012: C11 reports: monthly usage per service and unit

Covers: FR-023
Given consumption in two units in March and one in April, when `getCreditUsage` reads `2027-03`, then it returns per
service the March totals and per-unit rows, and `2027-13` is 422 `invalid-month`.

### AC-013: C12 usability: Langganan page

Covers: UX-001, UX-004
Given an agreement with plan, quota and modules, when an operator opens Settings > Langganan at 1440, 768 and 390 px,
then the four cards fill the bento grid with the plan, period, quota meter and module states; with no agreement it
shows the empty message; loading shows skeletons, never zeros.

### AC-014: C12 usability: Kredit layanan page and top-up request

Covers: UX-002, UX-003, UX-004
Given a balance below its threshold, when an operator opens Settings > Kredit layanan, then the warning, usage per
service, tariffs, pending requests and entries show; asking for Rp200.000 shows the reference and the request as
"Menunggu verifikasi"; a board member sees no request action.

### AC-015: C12 usability: console verification

Covers: UX-005
Given two pending requests, when console staff open the queue, then the older is first; verifying records the top-up
and removes it from the queue; rejecting needs a reason of at least 10 characters.

## Stories

| Story   | Title                                                                              | Delivers                                                    | Depends on                           | Size |
| ------- | ---------------------------------------------------------------------------------- | ----------------------------------------------------------- | ------------------------------------ | ---- |
| ST-75.1 | Docs: spec 0032 and its roadmap entry                                              | Spec                                                        | —                                    | S    |
| ST-75.0 | Contract: billing tenant and console operations (501 stubs), generated clients     | Contract                                                    | ST-75.1                              | S    |
| ST-75.2 | Backend: billing schema, wallet trigger and credit consumption contract            | AC-004 (SQL), AC-005, AC-006, AC-007, AC-008 (reservations) | ST-75.0                              | L    |
| ST-75.3 | Backend: plans and tariffs in the console, `Plans` contract                        | AC-009, AC-011 (plans, tariffs)                             | ST-75.2, 0002 ST-10.8                | M    |
| ST-75.4 | Backend: top-up requests, console verification, top-ups and adjustments            | AC-001, AC-002, AC-003, AC-008 (top-ups), AC-010, AC-011    | ST-75.2, 0002 ST-10.8, 0009 ST-08.1  | L    |
| ST-75.5 | Backend: tenant credit reads (balance, entries, usage, tariffs, plan)              | AC-004, AC-012                                              | ST-75.2                              | M    |
| ST-75.6 | Web: Settings > Langganan                                                          | AC-013                                                      | ST-75.0, 0006 ST-05.0, 0031 ST-73.12 | M    |
| ST-75.7 | Web: Settings > Kredit layanan with top-up requests                                | AC-014                                                      | ST-75.0, 0031 ST-73.12               | M    |
| ST-75.8 | Console: plans, tariffs, top-up verification and adjustments (apps/frontend/admin) | AC-015                                                      | ST-75.0                              | M    |

## Rollout

- No flag: billing is a platform module and its screens appear once their reads succeed. Until a foundation has an
  agreement, Langganan shows its empty state; until a top-up, Kredit layanan shows a zero balance.
- Data: none to migrate. Staging seeds the demo foundation's plan, three tariffs and one verified top-up through the
  demo seeder.
- Rollback: redeploy the previous image; the migration is additive (new schema) and its down migration drops it while
  production holds no credits.

## Open Questions

- [NON-BLOCKING] One balance for all services or one per service? Default assumed: one rupiah balance per foundation.
- [NON-BLOCKING] Show Cendekia's bank account in the app? Default assumed: no; instructions come through the official
  channel (T2).
- [NON-BLOCKING] Top-up limits Rp10.000 to Rp50.000.000 and at most 3 pending requests? Default assumed: yes.
- [NON-BLOCKING] Who sets the low-balance threshold? Default assumed: console staff, on the school's request.
- [NON-BLOCKING] Refund of unused credit at the end of an agreement? Default assumed: console adjustment and a manual
  transfer, until spec 0018 adds credit notes.

## Changes

- 2026-12-15: first draft.

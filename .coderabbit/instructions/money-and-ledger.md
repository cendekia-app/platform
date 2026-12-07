---
id: money-and-ledger
name: Money and ledger
paths:
  - "apps/backend/engines/ledger/**"
  - "apps/backend/modules/finance/**"
  - "apps/backend/modules/accounting/**"
  - "apps/backend/modules/billing/**"
  - "apps/backend/modules/payroll/**"
  - "apps/backend/kernel/value/**"
  - "packages/i18n/**"
exclude:
  - "**/*_gen.go"
---

This code moves real money that schools hold for children. Review it as if a wrong line costs a family their savings.

- Amounts are `value.Rupiah` in Go and `bigint` in SQL: whole rupiah, never floats, never `float64` arithmetic or
  `strconv.ParseFloat` on an amount, never JavaScript `number` arithmetic on amounts beyond display.
- Ledger entries are never updated or deleted. A correction is a reversing journal plus a new entry, approved by a
  second person (ADR 0020, Corrections). Every journal balances: debits equal credits.
- Writes that move money are idempotent: a retried request with the same idempotency key posts once.
- Maker-checker: the person who requests an approval can never approve it; refusal is `422 same-person-refused`
  (docs/specs/0005).
- Caps and rules come from the owning spec (docs/specs/0001, 0011–0014): per-transaction caps, frozen accounts,
  posting dates, the receipt numbering from 0010. Check the code against the spec's acceptance criteria.
- Invariants have `pgregory.net/rapid` property tests; edge cases include zero, negative, the cap, the cap plus one,
  and duplicates.
- Display formatting uses the `packages/i18n` rupiah helpers (`Rp1.250.000`), never ad hoc string building.

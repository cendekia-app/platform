# 0007. Append-only double-entry ledger in integer rupiah

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

Schools hold money for students (savings, canteen, fees). Balances must be provable and corrections auditable.

## Decision

- `engines/ledger` validates every entry: at least two non-zero postings that sum to exactly zero.
- Money is `value.Rupiah` (`int64` whole rupiah) everywhere, and integers on the wire. No floats.
- One posting is bounded at Rp1.000.000.000.000.000 and an entry at 9,000 postings, so a sum can never overflow and
  wrap to zero. A property test checks `Validate` against exact arithmetic.
- Entries are never updated or deleted; mistakes are fixed with reversing entries. The database enforces it for every
  role, the table owner included: a trigger refuses `UPDATE`, `DELETE` and `TRUNCATE` on entry tables, and an entry's
  foreign key includes `unit_id`, so it can only reference an account of its own unit.
- Every money-moving request requires an `Idempotency-Key`, stored in the same transaction as the entry.

## Consequences

- A retried request cannot double-post, and any balance can be recomputed from its entries.
- Modules that use the ledger store entries in their own schema; the engine owns no tables.

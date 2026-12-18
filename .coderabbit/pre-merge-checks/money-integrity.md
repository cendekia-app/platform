---
id: money-integrity
name: Money integrity
mode: error
paths:
  - "apps/backend/**"
  - "packages/i18n/**"
  - "apps/frontend/**"
exclude:
  - "**/*_gen.go"
---

Check every changed line that handles a money amount (names such as amount, balance, total, fee, price, nominal,
saldo, setoran, rupiah, or the types value.Rupiah and bigint money columns).

Fail if any of these is true, and name the file and line:

- An amount is stored, computed or parsed as a float: float32, float64, strconv.ParseFloat, math on a float, SQL
  real, double precision or numeric with a scale, or JavaScript number arithmetic on an amount other than formatting
  it for display.
- A SQL column that holds an amount is not `bigint` (an `integer` column overflows above Rp 2,147,483,647).
- SQL or Go code updates or deletes a ledger entry or journal row (UPDATE or DELETE against a ledger table, or a
  repository method that does so).
- A correction changes a posted amount in place instead of posting a reversing entry plus a new entry.
- An endpoint or use case that moves money does not follow the replay contract in docs/specs/conventions.md: it
  takes `Idempotency-Key`; the same key with the same body returns the first response with `Idempotent-Replayed:
  true`; the same key with a different body is refused with `422 idempotency-key-reused`, never answered with the
  first result.

Pass only if none of the conditions above is true.

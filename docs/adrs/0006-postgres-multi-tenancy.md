# 0006. PostgreSQL multi-tenancy: the unit is the tenant, isolated with row-level security

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

Many schools share one database. A leak of one school's student or financial data to another is the worst possible
failure. Indonesian schools are organised as foundation (yayasan) → institution (lembaga) → unit (satuan pendidikan:
one TK, MI or MTs with its own NPSN). The Pilot runs three units under one foundation: each unit collects savings
its own way, and the foundation needs to read across all three without being able to change their books.

## Decision

- **The tenant is the unit.** Every tenant row carries `unit_id`. `org` owns the tree (`foundation`, `institution`,
  `unit` with `level` and a unique `npsn`).
- **One database, row-level security on every tenant table** (`ENABLE` and `FORCE`). Migrations run as the owner and
  grant to the `cendekia_app` group role; the api logs in as a member of it that owns nothing and has no `BYPASSRLS`.
- **Writes go to one unit, reads may span several.** The kernel's `tenancy` schema (`kernel/tenancy/migrations`) defines
  `tenancy.current_unit()` (from `app.unit_id`) and `tenancy.readable_units()` (from `app.unit_ids`). A tenant policy
  is:
  `USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))`
  `WITH CHECK (unit_id = (SELECT tenancy.current_unit()))`.
  The scalar subqueries make Postgres evaluate the functions once per statement, not once per row. Tables that are
  never read across units (`idempotency`, `outbox`) use the current unit only. Foundations and institutions are
  visible when one of their units is.
- **The tenant is set per transaction, never per session**, because pooled connections are shared.
  `kernel/db.InTenantBatch` sends the request's scope (`set_config` of `app.unit_id` and `app.unit_ids`, local to the
  transaction) in the same pipelined batch as the work, so scoping costs no extra network round trip, and Postgres runs
  the batch as one transaction.
- **`unit_id` comes from the scope.** Tenant tables declare `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`, so
  queries never pass a unit and cannot pass the wrong one; without a writing scope the insert fails on `NOT NULL`.
- **Requests name their unit, and membership decides what they may do.** `kernel/tenancy` owns the `X-Unit-ID` header
  and the request's `Scope` (subject, unit, write or read-only). For modules with `Routes.Tenant`, a middleware asks a
  `tenancy.Resolver`, provided by `access` from its `membership` table, before the request reaches an operation:
  no header is 400 ("Unit belum dipilih"); an unknown unit and a unit the caller does not belong to are the same 403
  ("Anda tidak memiliki akses ke unit ini"), so unit IDs cannot be probed; a read-only member (a foundation board
  member) may only read, and its scope leaves `app.unit_id` unset so the database refuses its writes too. Answers are
  cached for one minute per person and unit, so a removed member loses access within a minute. The server does not
  start without a resolver. With `APP_ENV=local` and sign-in off, the local subject may act on every unit.

## Consequences

- Isolation holds even if a query forgets its `WHERE unit_id = ...`, and a foundation report is one query over its units
  rather than three.
- `tests/integration/tenancy_test.go` checks the policies in SQL (cross-unit reads allowed only when listed, every write
  path blocked, no unit means no rows, entries append-only); `tenant_isolation_test.go`, `tenant_scope_test.go` (forged
  header, unknown unit, read-only member) and `tests/e2e` check isolation over HTTP.
- Every new tenant table needs a policy, a grant to `cendekia_app` and an isolation test; `pnpm new:migration --table`
  writes all three, and the pull request checklist asks for them.

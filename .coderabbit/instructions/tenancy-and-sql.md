---
id: tenancy-and-sql
name: Tenant isolation and SQL
paths:
  - "apps/backend/**/migrations/**"
  - "apps/backend/**/*.sql"
  - "apps/backend/kernel/db/**"
  - "apps/backend/kernel/tenancy/**"
  - "apps/backend/**/adapters/postgres/**"
exclude:
  - "**/*_gen.go"
---

Every school's data is isolated by Postgres row-level security. A missed policy leaks one school's children's data
to another, so treat each finding here as Critical.

- A table that holds tenant data has `unit_id ... DEFAULT tenancy.current_unit()`, `ENABLE` and `FORCE ROW LEVEL
  SECURITY`, the tenancy policy, a grant to `cendekia_app`, and an isolation test. Compare with what
  `pnpm new:migration --table` writes.
- Queries run inside `db.InTenantBatch` (or the tenant transaction helpers). Code never passes a unit ID as a query
  parameter and never filters by unit by hand. The one exception is the membership lookup that establishes the scope
  (`modules/access/internal/adapters/postgres/membership.go`): it runs before any unit is in scope, so it takes the
  unit as a parameter under the subject policy. Anything else that does this is a finding.
- No query joins across module schemas. Data from another module comes through its `contract.go`. This rule applies to
  application code and migrations; the query-parameter rule above applies to application code, not to migration
  policy or function predicates. In a disposable test database, test code (`*_test.go`, `apps/backend/tests/**`) may
  use the owner connection only to create or alter synthetic state across module schemas and to read audit tables for
  assertions. Outside those operations both rules still apply to test code, including the ban on filtering tenant
  rows by unit by hand to narrow an RLS assertion.
- Migrations follow expand and contract: a release never drops, renames or narrows a column or table that the
  previous release still reads. Indexes on tables that hold data are created `CONCURRENTLY` in their own migration.
- Ledger tables are append-only: no `UPDATE` or `DELETE` of ledger entries, ever. A correction is a reversing entry.
- Money columns are `bigint` rupiah. Never `numeric` with a scale, `real` or `double precision`.
- Changing the design of a table that already holds data needs to be raised with the maintainer before merge. Say
  so when you see it.

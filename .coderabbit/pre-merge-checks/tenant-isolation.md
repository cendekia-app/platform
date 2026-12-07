---
id: tenant-isolation
name: Tenant isolation
mode: error
paths:
  - "apps/backend/**"
exclude:
  - "**/*_gen.go"
---

Fail if any of these is true, and name the file and line:

- A migration creates a table that holds per-school data without all of: unit_id with DEFAULT
  tenancy.current_unit(), ALTER TABLE ... ENABLE ROW LEVEL SECURITY, ALTER TABLE ... FORCE ROW LEVEL SECURITY, a
  tenancy policy, and a grant to cendekia_app.
- A migration disables or drops row-level security or a tenancy policy, or broadens one: a policy whose USING or
  WITH CHECK no longer limits rows to `tenancy.current_unit()` (for example `USING (true)`), a new permissive policy
  that adds access to other units' rows, a role with BYPASSRLS, or a SECURITY DEFINER function that reads tenant
  tables without the unit condition.
- Go code passes a unit ID as a SQL parameter or filters rows by unit by hand instead of running inside
  db.InTenantBatch or the tenant transaction helper.
- SQL names another module's schema (a cross-module join or read).
- A new tenant table has no isolation test.

Pass only if none of the conditions above is true. Tables that are
deliberately global (for example a catalogue shared by every school) pass when the migration says so in a comment.

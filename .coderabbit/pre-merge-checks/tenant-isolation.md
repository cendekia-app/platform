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
- A migration disables or drops row-level security or a tenancy policy.
- Go code passes a unit ID as a SQL parameter or filters rows by unit by hand instead of running inside
  db.InTenantBatch or the tenant transaction helper.
- SQL names another module's schema (a cross-module join or read).
- A new tenant table has no isolation test.

Pass if the pull request adds no tables and no SQL, or every addition meets the rules above. Tables that are
deliberately global (for example a catalogue shared by every school) pass when the migration says so in a comment.

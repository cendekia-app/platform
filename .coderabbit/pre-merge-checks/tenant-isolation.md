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
- A migration disables or drops row-level security or a tenancy policy, or broadens one: a policy for
  `cendekia_app`, or for a login role that is a member of it (such as the API login), whose USING or WITH CHECK no longer limits rows to `tenancy.current_unit()` (reads may also allow
  `tenancy.readable_units()`, as the existing policies do), for example `USING (true)`; a role with BYPASSRLS; or a
  SECURITY DEFINER function that reads tenant tables without the unit condition. The outbox relay policy for
  `cendekia_relay` (all units, with grants limited to reading the outbox and setting `published_at`) is the one
  allowed exception; a relay policy with wider grants fails, and so does granting `cendekia_relay` membership to
  any role other than the worker login. The worker login may hold both `cendekia_relay` and `cendekia_app`,
  because it relays the outbox and reads its own inbox.
- Application Go code passes a unit ID as a SQL parameter or filters rows by unit by hand instead of running inside
  db.InTenantBatch or the tenant transaction helper. This rule still applies to test code outside the owner-connection
  fixture and audit-assertion operations below, including filtering tenant rows by unit by hand to narrow an RLS
  assertion.
- SQL in application code or a migration names another module's schema (a cross-module join or read). Test code is
  exempt only for the owner-connection fixture and audit-assertion operations below.
- A new tenant table has no isolation test.

In a disposable test database, test code (`*_test.go`, `apps/backend/tests/**`) may use the owner connection only to
create or alter synthetic state across module schemas and to read audit tables for assertions. Tests must still drive
the application through its real role and tenant transaction and keep their cross-tenant denial checks. Every
production condition above stays unchanged: migrations, RLS, tenancy policies, grants, application code, and isolation
tests for new tenant tables.

Pass only if none of the conditions above is true. Tables that are
deliberately global (for example a catalogue shared by every school) pass when the migration says so in a comment.

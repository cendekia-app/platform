---
id: migration-safety
name: Migration safety
mode: error
paths:
  - "apps/backend/**/migrations/**"
---

Fail if a migration in this pull request, against a table that may already hold data:

- drops or renames a column or table, or narrows a type, while code in the previous release may still read it
  (expand and contract: add first, migrate, remove in a later release);
- adds a NOT NULL column without a default, or tightens a column or constraint (SET NOT NULL, a new CHECK, UNIQUE
  or foreign key) that existing rows, or writes the previous release's code still makes, may violate. The previous
  release keeps running during a deploy, so it must stop writing the disallowed value in an earlier release, and
  existing rows need a backfill first;
- creates an index without CONCURRENTLY outside a migration that only creates a new, empty table;
- has no down migration, or a down migration that does not reverse the up.

Name the migration file and the statement. Pass otherwise.

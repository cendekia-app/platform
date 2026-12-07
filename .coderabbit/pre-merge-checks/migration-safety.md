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
- adds a NOT NULL column without a default, or a constraint that existing rows may violate, without a backfill;
- creates an index without CONCURRENTLY outside a migration that only creates a new, empty table;
- has no down migration, or a down migration that does not reverse the up.

Name the migration file and the statement. Pass otherwise.

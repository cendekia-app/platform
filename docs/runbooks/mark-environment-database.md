# Mark a provisioned environment database

- Purpose: Set the database-level `cendekia.environment` marker so `job seed` permits seeding non-production databases and refuses production or mismatched databases.
- When to use: Once when provisioning a new `development` or `staging` Neon database (never on `production`).
- Environments: development | staging
- Owner: Fariz
- Last tested: not yet run against Neon

## Impact

Metadata update only (`ALTER DATABASE`). No table locks, no downtime, and existing connections see the catalog setting immediately for seeder verification (`pg_db_role_setting`).

## Before you start

- Access needed: Database owner role (`cendekia_owner` in Neon, from `infra/database.tf`). Never run as `cendekia_app`.
- Tools needed: `psql` (PostgreSQL 18 client).
- Confirm the connection string targets the `cendekia-development` or `cendekia-staging` Neon project, **never** `cendekia-production`.

## Steps

1. Set `cendekia.environment` to match the target environment (`development` or `staging`):

   ```sh
   psql "<OWNER_DATABASE_URL>" -v ON_ERROR_STOP=1 -c "ALTER DATABASE cendekia SET cendekia.environment = '<development|staging>';"
   ```

   Check: `psql` prints `ALTER DATABASE` and exits `0`.

## Verify

Query the database catalog setting directly (matching the check in `apps/backend/cmd/job/seed_env.go`):

```sh
psql "<OWNER_DATABASE_URL>" -c "SELECT d.datname, s.setconfig FROM pg_db_role_setting s JOIN pg_database d ON d.oid = s.setdatabase WHERE d.datname = current_database() AND s.setrole = 0;"
```

Confirm `setconfig` contains `cendekia.environment=development` or `cendekia.environment=staging`.

## Roll back

Remove the marker if a non-production database must stop accepting seeds:

```sh
psql "<OWNER_DATABASE_URL>" -v ON_ERROR_STOP=1 -c "ALTER DATABASE cendekia RESET cendekia.environment;"
```

## Escalation

If `ALTER DATABASE` fails with a permission error, verify you are connecting as the Neon database owner (`cendekia_owner`) and check the Neon project settings with the platform owner.

## References

- [Spec 0031: Web design system and app shell](../specs/0031-web-design-system-and-app-shell.md#data)
- [Infra database definition](../../infra/database.tf)

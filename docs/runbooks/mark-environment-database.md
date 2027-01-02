# Mark a provisioned environment database

- Purpose: Set the database's `cendekia.environment` marker, its database comment, so `job seed` permits seeding non-production databases and refuses production or mismatched databases.
- When to use: Once when provisioning a new `development` or `staging` Neon database (never on `production`).
- Environments: development | staging
- Owner: Fariz
- Last tested: not yet tested against Neon staging (local Postgres catalog verification covered by e2e tests; requires owner approval before staging execution)

## Impact

Metadata update only (`COMMENT ON DATABASE`). No table locks and no downtime. It replaces any comment the database already has. A custom database setting is not used: setting one needs superuser rights, which a Neon owner does not have.

## Before you start

- Access needed: Database owner role (`cendekia_owner` in Neon, from `infra/database.tf`). Never run as `cendekia_app`.
- Tools needed: `psql` (PostgreSQL 18 client).
- Confirm the connection string targets the `cendekia-development` or `cendekia-staging` Neon project, **never** `cendekia-production`.

## Steps

1. For `staging`, obtain explicit owner approval from Fariz before modifying the database (required by Spec 0031 and #505). Skip this step for `development`.

2. Set `cendekia.environment` to match the target environment (`development` or `staging`):

   ```sh
   psql "<OWNER_DATABASE_URL>" -v ON_ERROR_STOP=1 -c "COMMENT ON DATABASE cendekia IS 'cendekia.environment=<development|staging>';"
   ```

   Check: `psql` prints `COMMENT` and exits `0`.

## Verify

Query the catalog directly (matching the check in `apps/backend/cmd/job/seed_env.go`):

```sh
psql "<OWNER_DATABASE_URL>" -c "SELECT datname, shobj_description(oid, 'pg_database') FROM pg_database WHERE datname = current_database();"
```

Confirm the comment is an exact match for the intended target environment:

- `cendekia.environment=development` for `development`
- `cendekia.environment=staging` for `staging`

Do not proceed if the displayed marker belongs to another environment.

## Roll back

Remove the marker if a non-production database must stop accepting seeds:

```sh
psql "<OWNER_DATABASE_URL>" -v ON_ERROR_STOP=1 -c "COMMENT ON DATABASE cendekia IS NULL;"
```

## Escalation

If `COMMENT ON DATABASE` fails with a permission error, verify you are connecting as the Neon database owner (`cendekia_owner`) and check the Neon project settings with the platform owner.

## References

- [Spec 0031: Web design system and app shell](../specs/0031-web-design-system-and-app-shell.md#data)
- [Infra database definition](../../infra/database.tf)

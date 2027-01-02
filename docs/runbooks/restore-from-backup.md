# Restore from backup

- Owner is Fariz, the release owner.
- Use this in production for `backup-missing` or suspected data loss.
- Last tested on staging — pending. Use synthetic data in a separate rehearsal. Production archives stay in the production project.

## Check the last recovery point

1. Open the [incident procedure](respond-to-an-incident.md). Record the detection time in WIB, affected services and the last known good transaction time. For a missed heartbeat, check the 01:00 WIB execution before changing anything.

   ```sh
   gcloud run jobs executions list --job=backup --project=<production-project> --region=<region> --limit=3
   gcloud logging read 'resource.type="cloud_run_job" AND resource.labels.job_name="backup" AND jsonPayload.msg="backup-complete"' --project=<production-project> --freshness=48h --limit=3
   ```

2. Check the direct Neon endpoint, database comment `cendekia.environment=production`, backup role, public recipient, image digest and R2 access in the job configuration. Keep secrets in Secret Manager. If the database is healthy, correct the configuration and retry once.

   ```sh
   gcloud run jobs execute backup --project=<production-project> --region=<region> --wait
   ```

   Check the heartbeat, the encrypted object and `daily/YYYY-MM-DD.json` in the production backup bucket. On day 1 also check `monthly/`. The date is WIB. A dump without its manifest is incomplete. A retry may leave an unreferenced object.

Both archive jobs require a direct URL with `sslmode=verify-full` and the system trust store. Configure the expected
`SERVING_DATABASE`, `MAINTENANCE_DATABASE`, `BACKUP_LOGIN` and `DRILL_LOGIN` separately from the URLs. Use distinct
database names and distinct non-owner logins. The backup login needs BYPASSRLS and only the inherited
`pg_read_all_data` role, with no write grants. The drill login needs BYPASSRLS and CREATEDB with no memberships.
Revoke PUBLIC CONNECT on the serving database after granting CONNECT explicitly to approved service and backup
logins. Confirm the drill login cannot connect. Both databases must carry the production marker, set by each database's owner
with `COMMENT ON DATABASE <name> IS 'cendekia.environment=production';`. A setting made with `ALTER DATABASE` is no
longer read.

Fariz owns updates to the pinned PostgreSQL image in `apps/backend/Dockerfile`. Verify each client and library
against `/usr/share/cendekia/postgres-clients.tsv` in the final image. Its columns are path, package, version and
SHA-256. The upstream binaries and libpq use the PostgreSQL source version. Scan the pinned Alpine client stage
separately and check PostgreSQL security releases before deployment. The final Debian scan alone lacks the Alpine
package database. The extra CI step awaits approval.

## Recover data

1. For actual data loss, stop writes and outbound deliveries with the incident lead. Preserve the live database and the evidence. Record the recovery point Fariz approved. Prefer a new Neon point-in-time branch when the required point is available. Otherwise choose the last good manifest before the incident. Escalate if loss exceeds 24 hours, or 6 hours inside the point-in-time window.
2. Run only in an isolated production recovery session approved by Fariz. Use the offline key through a protected file descriptor or a memory-backed secret mount. Use PostgreSQL 18 clients, a compatible age CLI, jq and a bucket-scoped S3 profile. Set `DAY` to the selected date, `PREFIX` to daily or monthly and `BUCKET` and `ENDPOINT` to the production backup bucket and R2 endpoint. Work in an empty private directory.

   ```bash
   set -euo pipefail
   umask 077
   aws --endpoint-url "$ENDPOINT" s3 cp "s3://$BUCKET/$PREFIX/$DAY.json" manifest.json
   hash=$(jq -er '.sha256 | select(test("^[a-f0-9]{64}$"))' manifest.json)
   aws --endpoint-url "$ENDPOINT" s3 cp "s3://$BUCKET/$PREFIX/$DAY-$hash.age" dump.age
   printf '%s  dump.age\n' "$hash" | sha256sum --check
   test "$(wc -c < dump.age)" -eq "$(jq -er .sizeBytes manifest.json)"
   age -d -i "$IDENTITY_FILE" dump.age >/dev/null
   ```

3. Confirm the host is the direct production endpoint. Supply credentials through a protected libpq service. Use a fresh database isolated from service logins and the approved migration owner. Stop if creation fails. Preserve grants and ownership for a real recovery. Never point this at a serving database.

   ```bash
   target="recovery_$(date -u +%Y%m%d%H%M%S)"
   export PGSSLMODE=verify-full PGSSLROOTCERT=system
   psql -X -v ON_ERROR_STOP=1 -d "$MAINTENANCE_DATABASE" -v target="$target" <<'SQL'
   CREATE DATABASE :"target" TEMPLATE template0 ALLOW_CONNECTIONS false;
   REVOKE CONNECT ON DATABASE :"target" FROM PUBLIC;
   COMMENT ON DATABASE :"target" IS 'cendekia.environment=production';
   SELECT 1 / (EXISTS (
     SELECT FROM pg_database d WHERE d.datname=:'target' AND NOT datallowconn
       AND datdba=current_user::regrole
       AND has_database_privilege(current_user,d.oid,'CONNECT')
       AND NOT EXISTS (
         SELECT FROM pg_roles r WHERE r.rolcanlogin AND NOT r.rolsuper AND r.oid<>d.datdba
           AND has_database_privilege(r.oid,d.oid,'CONNECT')
       )
   ))::int AS only_owner_can_connect;
   ALTER DATABASE :"target" ALLOW_CONNECTIONS true;
   SQL
   age -d -i "$IDENTITY_FILE" dump.age | pg_restore --exit-on-error --dbname="$target"
   psql -X -d "$target" -c 'SELECT current_database(), current_user'
   psql -X -v ON_ERROR_STOP=1 -d "$target" -c "SELECT shobj_description(oid, 'pg_database') FROM pg_database WHERE datname = current_database()"
   ```

4. Require the marker to read `cendekia.environment=production`. Check the database comment again before switching traffic. Compare each table count and goose version with the manifest before running ledger checks. Confirm zero reconciliation differences and no failed units. Check ownership, RLS and tenant isolation, reapply [identifier purges](purge-identifiers.md) and erasures since the recovery point, and review queued notifications and outbox replays before enabling any delivery. Escalate a mismatch to Fariz. Keep the restored database isolated.

## Verify and roll back

Only Fariz authorizes switching the service connections. Verify health, version, read access for two synthetic units and reconciled balances before reopening writes. Record elapsed time, recovery point and approval in the incident register. Remove the encrypted working files and unmount the key.

Before new writes, revert the connection change to the preserved database if safe. After writes resume, freeze them again and reconcile both histories with Fariz. Never discard new records. Escalate storage or database failures to Cloudflare or Neon with execution IDs only. See [spec 0002](../specs/0002-core-platform-for-the-pilot.md).

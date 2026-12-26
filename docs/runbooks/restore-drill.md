# Run the monthly restore drill

- Owner is Fariz. The production schedule is 02:00 WIB on day 2.
- Last tested on staging — pending. Use a separate synthetic rehearsal. The deployed job refuses nonproduction environments.

## Before starting

Check the production Cloud Run execution history and the [backup manifest](restore-from-backup.md). Check the [role and transport requirements](restore-from-backup.md). Confirm the maintenance database is marked production, the direct login can create databases and bypass RLS, and the job alone has the private identity from Secret Manager. Verify space for the encrypted download and a full temporary database. Expect additional database load. No traffic moves.

## Run and verify

1. Check the scheduled execution.

   ```sh
   gcloud run jobs executions list --job=restore-drill --project=<production-project> --region=<region> --limit=3
   ```

   Only for a retry that Fariz approved: first preserve the failed result in the restricted incident record, because the retry replaces the same month's result and adds load to production.

   ```sh
   gcloud run jobs execute restore-drill --project=<production-project> --region=<region> --wait
   ```

2. Check `drills/YYYY-MM.json` in R2. Require the expected backup key, `passed`, zero reconciliation differences and a measured duration. Record the duration and execution ID. The job compares row counts before reconciliation writes its rows.
3. Confirm cleanup through the production maintenance connection. Investigate any match before closing the drill.

   ```sql
   SELECT datname FROM pg_database WHERE datname ~ '^drill_[a-f0-9]{32}$';
   ```

## Failure and rollback

Open a major incident using [Respond to an incident](respond-to-an-incident.md) for `restore-drill-failed`, a nonzero exit, missing result or leftover scratch database. Record the failed step and time. Preserve the original encrypted object and manifest.

- For `download`, check bucket access and the 48-hour limit. For `checksum`, isolate the object and verify the independent copy. Never bypass the check.
- For `decrypt`, check key versions with Fariz. For `restore`, check the production marker, database privileges and client version.
- For `row_counts` or `reconcile`, keep service connections unchanged and follow [ledger differences](ledger-difference.md).
- For `cleanup` or a hard process termination, confirm the execution stopped. Find the `scratch planned` log for this execution. Have Fariz compare its generated database name and execution ID with the stopped job, the maintenance marker and the OID and owner in `pg_database`. Treat a missing OID, including a lost CREATE acknowledgement, as ambiguous. Remove only a verified scratch database from the maintenance connection. Never drop by pattern. Repeat the query above. Escalate ambiguous ownership to Neon support.
- If the result could not be written, preserve the job failure log and repair bucket access.

Retry after correction. Require one passing result per calendar month. No service rollback is needed because the drill never changes serving connections.

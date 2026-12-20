# Purge superseded identifiers

- Owner: People module maintainers
- Environments: development, staging and production
- Last tested: staging pending

## Impact

When enabled, nightly reconciliation clears encrypted values and key versions from superseded, reviewed candidates after
[90 days](../specs/0007-school-structure-and-people.md). Current values, pending reviews and issuer decisions
stay available. The operation needs no downtime. Cleared values cannot be recovered from the live database.

## Before you start

The purge is off by default. The job logs `identifier purge disabled` and continues reconciliation and other
retention work. Only Fariz enables `PEOPLE_IDENTIFIER_PURGE_ENABLED=true` on the reconcile job after approving
[D10](../plans/decisions.md#d10), confirming data-owner sign-off and verifying both R2 lifecycle rules below.

Use the target environment’s
reconcile job identity and its existing database secret. Never copy a connection string into a command or log.
Use a read-only operations session for the checks below. Inspect counts only.

## Steps

1. After a failed nightly run or an isolated restore, check the number of eligible rows in the affected unit.
   Run this query under that unit's existing scope.

   ```sql
   SELECT count(*) FROM people.identifier_candidate c
   WHERE c.unit_id = tenancy.current_unit() AND c.key_version IS NOT NULL
     AND EXISTS (SELECT 1 FROM people.identifier_check d
                 WHERE d.unit_id = c.unit_id AND d.candidate_id = c.id)
     AND EXISTS (SELECT 1 FROM people.identifier_candidate n
                 WHERE (n.unit_id, n.entity_kind, n.entity_id, n.namespace)
                     = (c.unit_id, c.entity_kind, c.entity_id, c.namespace)
                   AND n.version > c.version AND n.created_at <= now() - interval '2160 hours');
   ```

2. Retry the scheduled job in the affected environment. This also reruns ledger reconciliation and the other
   retention tasks. On restore, use the isolated job and database before reopening access.

   ```sh
   gcloud run jobs execute <reconcile-job> --project <project> --region <region> --wait
   ```

3. Confirm the execution succeeded and repeat the count. Expect zero. If rows remain, check the migration version
   and reconcile role membership. Escalate persistent failures to the module owner without attaching row data.

## Backup expiry

[Spec 0002 FR-024](../specs/0002-core-platform-for-the-pilot.md#requirements) requires R2 lifecycle expiry
35 days after creation for daily backups and 12 months after creation for first-of-month backups. A purge
does not rewrite old backups. Verify both lifecycle rules before rollout and record the last pre-purge backup's
expiry for each class. Run retention again on any restored copy before serving traffic.

## Rollback

Set `PEOPLE_IDENTIFIER_PURGE_ENABLED=false` on the reconcile job to stop further purges. Verify the revision before the next scheduled run.
Keep the migration in place. Do not restore deleted identifiers to reverse a purge.

# Roll back a release

- Purpose: return traffic to the last version that worked
- When to use: a release breaks sign-in, deposits, handover or daily close, raises the error rate, or exposes data
- Environments: staging, production
- Owner: the release owner
- Last tested: not yet

## Impact

Traffic moves within seconds. Requests in flight may fail once; a deposit sent again with the same key is not recorded
twice. The database is **not** rolled back.

## Before you start

- Access to the Google Cloud project: `cendekia-dev` for staging, `cendekia-prod` for production.
- Tell the incident lead. Production needs the owner's approval, except to stop an ongoing leak or wrong money
  recording: then act and tell them at once.
- Check the release's migrations. If one removed or renamed something the old version reads, stop: do not roll back;
  ship a fix instead.

  ```sh
  git diff --name-only v<previous>..v<current> -- 'apps/backend/modules/*/migrations/*.sql' 'apps/backend/kernel/**/*.sql'
  ```

  Check: read each file listed. No list means the schema did not change.

- **Attendance 0006:** once any correction request or voided revision exists, **roll forward only**. Stop before
  moving traffic to the previous version: it cannot handle requests and can count cancelled marks again. If you
  cannot establish whether either exists, stop and escalate to the incident lead. **Never run migration 0006 Down
  in production.** Down is for compatible disposable databases only. Its preflight refuses recorded requests,
  voided revisions or incompatible reasons before reversing the schema. Keep the database
  intact, ship a forward fix and verify that request history remains readable and voided marks are excluded.

## Steps

1. Pause affected Cloud Tasks queues, scheduler triggers and polling consumers. Let active jobs and handlers finish
   or stop them under the incident lead. Check for a live scratch restore before interrupting any drill. Compare
   schema and pending event versions with the old API, worker and jobs. Keep incompatible consumers paused and
   escalate to Fariz for a forward fix. Find the revision that served before.

   ```sh
   gcloud run revisions list --service cendekia-<environment>-api --region asia-southeast1 --project <project>
   ```

   Check: it matches the revision written in the release PR.

2. Move all traffic to it.

   ```sh
   gcloud run services update-traffic cendekia-<environment>-api \
     --to-revisions <previous-revision>=100 --region asia-southeast1 --project <project>
   ```

   Repeat the traffic change for the worker using its own previous revision. For each affected Cloud Run job, restore
   the recorded immutable image digest and command. Verify both service revisions and every job against the release
   record before resuming previously enabled consumers. Leave any pre-existing pauses in place.

   Check: `/version` returns the previous version.

   ```sh
   curl -fsS https://<api>/version
   ```

3. Redeploy the web app and console from the previous tag, so screens and API match. The deploy workflow for this does
   not exist yet; in Cloudflare, choose the previous deployment and restore it.

   Check: a fresh page shows the previous version in its footer. An open tab keeps the old screens until reloaded.

4. Stop the next deploy: say in the release PR that the version is withdrawn. Leave the tag; never move or reuse it.

## Verify

- `/health` returns 200, and the error rate is back to its level before the release.
- The flow that failed works again.
- Worker deliveries drain the backlog without new dead letters. Each resumed scheduled job runs its recorded digest
  successfully at the next scheduled time. Check the heartbeat and stale outbox count.
- If money was recorded on the bad version, run reconcile for the affected units and require zero differences. Correct
  wrong entries with reversing entries.

## Roll back

To go forward again, repeat step 2 with the newer revision. While traffic is pinned to a named revision, a new revision
does not serve by itself: the next release must move traffic explicitly.

## Escalation

If the previous revision fails too, the cause is probably the database, a secret or a vendor. Open a `critical`
incident with [Respond to an incident](respond-to-an-incident.md).

## References

[Release a version](release-a-version.md) · [Delivery rules](../specs/0002-core-platform-for-the-pilot.md) (FR-008 to FR-011)

# Release a version

- Purpose: move a tested version from `develop` to staging, then to production
- When to use: a milestone is complete, or a fix has to reach schools
- Environments: staging, then production
- Owner: the release owner
- Last tested: not yet

**Status: the deploy workflow does not exist yet and the infrastructure is not applied.** Steps 1, 2 and 6 work today.
Steps marked "after the deploy workflow" describe required behaviour and must be rehearsed before the first release.

## Impact

None expected: the new revision takes traffic only after its smoke tests pass. Avoid 06.30–08.00 and 13.00–15.00 WIB
on school days, when classes deposit and tellers close.

## Before you start

- Only the owner approves production.
- Every issue in the milestone is closed or moved, with no open `critical` incident.
- Migrations only add, or remove what no running version uses, so the previous version still works on the new schema.
  If not, split the release: a rollback would fail.
- The version is fast enough for a full school. On a computer that runs nothing else, with Docker started and 4 GB of
  memory free, from `apps/backend`:

  ```sh
  CDK_LIVE=test go test -tags e2e ./tests/live -run 'TestLiveSchoolDay$' -parallel=20 -count=1 -v -timeout 20m
  CDK_SIZE=1 go test -tags integration ./tests/integration -run 'TestAuditTrailAtSize$' -count=1 -v -timeout 30m
  ```

  The first plays a morning of 1,000 pupils and opens the reports of a foundation with 20 schools. The second searches
  and exports a million audit entries. Each fails when a figure passes its budget in specs
  [0030](../specs/0030-scale-and-help-centre.md) and [0009](../specs/0009-audit-and-privacy.md). Copy the figures and the `machine:` line into the release
  issue. After a failure, close other programs and run it once more; a second failure blocks the release.

- Production only: the latest backup succeeded and is under 24 hours old. **There is no backup job yet, so there is no
  production release yet.**

## Steps

1. Open the staging release.

   ```sh
   gh pr create --base staging --head develop --title "chore: release v<version> to staging"
   gh pr checks <number> --watch
   ```

   Check: the required `ci` check passes. Merge with a merge commit, never a squash.

2. Record what is serving, so a rollback has a target.

   ```sh
   gcloud run services describe cendekia-<environment>-api --region asia-southeast1 --project <project> \
     --format 'value(status.traffic)'
   ```

   Record both API and worker revisions and resolved image digests, plus the image digest, command and schedule of each
   deployed job (including migrate, backup, reconcile and restore-drill). Use the Cloud Run revision and job details.
   Record queue and scheduler pause states. Check that the old worker can consume any new event payloads and that the
   old jobs can run against the migrated schema. Block release if rollback would require an incompatible consumer.

   Check: write these rollback targets in the release PR. The project is `cendekia-dev` for staging and `cendekia-prod` for
   production.

3. After the deploy workflow: the merge deploys staging. It runs `/job migrate` first, creates the revision without
   traffic, tests it, then moves traffic.

   Check that the run is green and the API, worker and jobs use the intended release digests. Verify a synthetic
   outbox event reaches the worker and the last executions of enabled scheduled jobs succeeded.

   ```sh
   curl -fsS https://<staging-api>/health
   curl -fsS https://<staging-api>/version
   ```

4. Walk through staging with synthetic data, at phone and desktop width: sign in, record a class deposit, hand it over,
   close the day, open a guardian's balance, and open the console.

   Check: each finishes, and the reconcile job for that unit reports zero differences.

5. Open the production release from `staging` to `main`, with the staging result and the rollback revision in its body.
   The owner approves and merges it with a merge commit.

6. Tag the merge commit of the approved pull request, never the tip of `main`: another merge may have moved it. A tag is a production release request; do not create it before the owner has approved.

   ```sh
   merge=$(gh pr view <release PR> --json mergeCommit --jq .mergeCommit.oid)
   git fetch origin main
   git show --no-patch --oneline "$merge"
   git tag -a v<version> "$merge" -m "v<version>"
   git push origin v<version>
   ```

   Check: `git ls-remote --tags origin v<version>` lists it.

7. After the deploy workflow: the owner approves the production job. The same image digest goes to production; it is
   never rebuilt.

   Check: `/version` in production shows the tag, and the footer of both apps says "Versi v<version>".

## Verify

Watch error rate and latency for 30 minutes. Confirm one real deposit and one sign-in finished on the new version, from
metrics, without opening anyone's record. Then tell schools about visible changes in plain Indonesian.

## Roll back

[Roll back a release](roll-back-a-release.md). Decide within 10 minutes of a problem that stops work; investigate
afterwards. After a migration that removes something, going back is no longer possible.

## Escalation

A failed migration or smoke test leaves the old revision serving: do not retry blindly, read the job log first. If both
versions fail, open a `critical` incident with [Respond to an incident](respond-to-an-incident.md).

## References

[Delivery rules](../specs/0002-core-platform-for-the-pilot.md) (FR-005 to FR-017) · [Releases](../../CONTRIBUTING.md#releases) ·
[Infrastructure](../../infra/README.md)

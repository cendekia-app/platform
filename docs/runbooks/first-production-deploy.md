# First production deploy

- Purpose: bring up production (`cendekia-prod`) for the first time and rehearse it with made-up data before the
  first school's real data arrives
- When to use: once, before the Darul Hikam uji coba (20 January 2027). Later releases use
  [Release a version](release-a-version.md) and `infra/scripts/deploy.sh`.
- Environments: production
- Owner: Fariz
- Last tested: not yet. The image build, `/job migrate` on a non-superuser owner, `infra/sql/login-roles.sql` and the
  api's start-up in `APP_ENV=staging` were rehearsed against local Postgres 18 on 28 December 2026. Nothing has run
  on Google Cloud, Neon or Cloudflare.

The first deploy goes straight to production, with no staging, because no school uses Cendekia yet. Production stays
a rehearsal until step 12 empties it; only then may real data arrive.

## Impact

None: nobody uses production yet.

## Before you start

Only the owner can do these, and each takes time to come through. Do them first.

- [ ] Google Cloud: billing linked to `cendekia-prod`; Cloud Run, Artifact Registry and Secret Manager APIs enabled;
      the state bucket `cendekia-prod-tofu-state` created with versioning (infra/README.md).
- [ ] Neon: an API key (`NEON_API_KEY`). Production on Neon Free has a 6-hour restore window and no SLA (ADR 0009).
- [ ] Cloudflare: an API token with R2 and Pages rights (`CLOUDFLARE_API_TOKEN`), the account ID, and an R2 access
      key pair for the files bucket.
- [ ] DNS: `cendekia.app` is at Name.com. Point its nameservers at Cloudflare, which serves the web app and fronts the
      api.
- [ ] Clerk: a production instance for `cendekia.app` (its DNS records verified). The backend refuses an `sk_test_`
      key in production, and the web build needs the matching `pk_live_` key.
- [ ] A state passphrase of at least 16 characters (`TF_VAR_state_passphrase`), kept in your password manager.

Two rules from [Release a version](release-a-version.md) still hold before real data, not before the rehearsal:
a backup job that has succeeded (today `/job backup` returns "not built yet"), and the FR-032 record of controller,
processor and data locations in spec 0002.

## Steps

1. Create the foundations without the api or the migrate job, which need an image and secrets first.

   ```sh
   cd infra
   export NEON_API_KEY=... CLOUDFLARE_API_TOKEN=... TF_VAR_state_passphrase=...
   gcloud auth application-default login
   cp environments/production.tfvars.example environments/production.tfvars   # set cloudflare_account_id
   tofu init -reconfigure -backend-config=environments/production.gcs.tfbackend
   tofu apply -var-file=environments/production.tfvars \
     -target=google_artifact_registry_repository.backend -target=neon_project.main \
     -target=cloudflare_r2_bucket.files -target=cloudflare_r2_bucket.backup \
     -target=google_secret_manager_secret.api -target=google_secret_manager_secret.owner_database_url \
     -target=google_secret_manager_secret.database_url \
     -target=google_secret_manager_secret_iam_member.backend_reads_api \
     -target=google_secret_manager_secret_iam_member.backend_reads_database_url \
     -target=google_secret_manager_secret_iam_member.migrate_reads_api \
     -target=google_secret_manager_secret_iam_member.migrate_reads_owner_database_url
   ```

   Check: `tofu output neon_project_id` prints an ID.

2. Fill the secrets. Generate each key once and never reuse it in another environment. The owner URL comes from the
   Neon console (role `cendekia_owner`, **direct** endpoint, the host
   without `-pooler`, `sslmode=require`). Use direct hosts for every database URL: the backend sends `search_path` at
   connect, which Neon's pooler refuses. Replace any pooled URL already stored.

   ```sh
   p=cendekia-production
   add() { printf '%s' "$2" | gcloud secrets versions add "$p-$1" --project cendekia-prod --data-file=-; }
   add owner-database-url '<owner URL from Neon>'
   add clerk-secret-key '<sk_live_ key>'
   add people-digest-key "$(openssl rand -base64 32)"
   add people-encryption-key-v1 "$(openssl rand -base64 32)"
   add people-pin-pepper-v1 "$(openssl rand -base64 32)"
   add importer-digest-key "$(openssl rand -base64 32)"
   add r2-access-key-id '<R2 access key ID>'
   add r2-secret-access-key '<R2 secret>'
   ```

   Check: `gcloud secrets list --project cendekia-prod` lists each with a version. Losing the people keys makes stored
   NIK and phone numbers unreadable, so copy them to your password manager too.

3. Build and push the first image from a clean checkout of the commit to release.

   ```sh
   commit=$(git rev-parse HEAD)
   image=asia-southeast1-docker.pkg.dev/cendekia-prod/cendekia-production/backend:$commit
   gcloud auth configure-docker asia-southeast1-docker.pkg.dev
   docker buildx build --platform linux/amd64 -f apps/backend/Dockerfile --build-arg COMMIT=$commit -t $image --push .
   ```

   Check: `gcloud artifacts docker images list asia-southeast1-docker.pkg.dev/cendekia-prod/cendekia-production` lists it.

4. Create and run the migrate job.

   ```sh
   tofu apply -var-file=environments/production.tfvars -var image_tag=$commit -target=google_cloud_run_v2_job.migrate
   gcloud run jobs execute cendekia-production-migrate --project cendekia-prod --region asia-southeast1 --wait
   ```

   Check: the execution succeeds. If it fails, read its log in Cloud Run before anything else.

5. Create the login roles with SQL, as the owner. Never create them in the Neon console or OpenTofu: those roles
   join `neon_superuser` and bypass row-level security.

   ```sh
   api_pw=$(openssl rand -hex 24); console_pw=$(openssl rand -hex 24)
   psql '<owner URL>' -v ON_ERROR_STOP=1 -v api_password=$api_pw -v console_password=$console_pw -f sql/login-roles.sql
   add database-url "postgres://cendekia_api:$api_pw@<direct host>/cendekia?sslmode=require"
   add console-database-url "postgres://cendekia_console_login:$console_pw@<direct host>/cendekia?sslmode=require"
   ```

   Check: `psql '<owner URL>' -c "select rolname, rolbypassrls from pg_roles where rolname like 'cendekia\_%login' or rolname='cendekia_api'"`
   shows both roles with `rolbypassrls` false.

   Before real data: each module pools up to 4 connections per api instance and the api may run 5, which could pass
   Neon's direct limit (112 on a 0.25 CU compute). Load test, and size the compute or the pools.

6. Create the api service.

   ```sh
   tofu apply -var-file=environments/production.tfvars -var image_tag=$commit
   ```

   Check: `curl -fsS "$(tofu output -raw api_url)/health"` returns `{"status":"ok","unit":"api"}`.

7. From now on every backend release, including this first one's version stamp, goes through the script.

   ```sh
   infra/scripts/deploy.sh production v0.1.0
   ```

   Check: it ends with `Done:` and the digest it pushed.

8. Point `api.cendekia.app` at the service (Cloud Run domain mapping, or a proxied Cloudflare record to the
   `run.app` URL). Check: `curl -fsS https://api.cendekia.app/version` shows `v0.1.0`.

9. Build and publish the web app to Cloudflare Pages from the same commit.

   ```sh
   VITE_APP_ENV=production VITE_API_URL=https://api.cendekia.app VITE_CLERK_PUBLISHABLE_KEY='<pk_live_ key>' \
     VITE_APP_VERSION=v0.1.0 pnpm nx run web:build
   npx wrangler pages deploy apps/frontend/web/dist --project-name cendekia-production-web --branch main
   ```

   Add `cendekia.app` as the Pages project's custom domain. Check: `https://cendekia.app` opens the sign-in page and
   its footer says "Versi v0.1.0". The console (`console.cendekia.app`, behind Cloudflare Access) follows the same
   pattern from `apps/frontend/admin`.

10. Give yourself console access with [Seed console membership](seed-console-membership.md), then create a made-up
    foundation with one unit in the console. Never use Darul Hikam's real names or data here.

11. Run the smoke test below. Fix and redeploy until every line passes.

12. Before real data: empty the rehearsal. Reset the Neon `main` branch (or recreate the Neon project), then repeat
    steps 4 and 5. Check: the foundation list in the console is empty. This deletes every rehearsal row and cannot be
    undone.

## Smoke test

Run at phone width and desktop width. Each line passes or the release does not go to schools.

- [ ] `GET https://api.cendekia.app/health` returns 200 with `status: ok` within 30 seconds of a cold start.
- [ ] `GET https://api.cendekia.app/version` shows the release version and the full commit SHA.
- [ ] A protected endpoint signed out returns 401 (`/api/v1/finance/collection-refunds`).
- [ ] `https://cendekia.app` loads with no console errors, and the footer shows the version.
- [ ] Sign in with Clerk as a made-up staff member invited from the console.
- [ ] Open a class, add two made-up students, and import a small made-up spreadsheet (proves R2 and the importer key).
- [ ] Record a class deposit, hand it over, and close the day.
- [ ] Open a guardian's balance and see the deposit.
- [ ] Open the console behind Cloudflare Access and see the made-up foundation.
- [ ] Sign out; reopening a protected page sends you back to sign-in.

## Verify

Cloud Run shows one api revision at 100% with no 5xx in its logs for the walk-through. Neon shows the
`cendekia_api` role in active connections, never `cendekia_owner`.

## Roll back

Before real data, nothing needs to be kept: redeploy an earlier commit with the script, or tear down with
`tofu destroy` after turning off `deletion_protection`. After real data, use
[Roll back a release](roll-back-a-release.md).

## Escalation

A migrate failure leaves nothing serving the new version: read the job log, fix on a branch, and deploy again. If the
api fails its start-up probe, its log names the missing setting (`kernel/config/env.go`).

## References

[Infrastructure](../../infra/README.md) · [Release a version](release-a-version.md) ·
[Delivery rules](../specs/0002-core-platform-for-the-pilot.md) · [ADR 0011](../adrs/0011-environments.md)

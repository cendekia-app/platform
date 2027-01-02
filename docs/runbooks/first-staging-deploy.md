# First staging deploy

- Purpose: bring up staging (`cendekia-staging-*` in `cendekia-dev`) for the first time, with made-up data only
- When to use: once, before the first release candidate goes to staging. Later candidates use
  `infra/scripts/deploy.sh staging <version>`.
- Environments: staging
- Owner: Fariz
- Last tested: not on Google Cloud, Neon or Cloudflare. The image build, `/job migrate`, `infra/sql/login-roles.sql`
  and the api's start-up with the variables in `infra/run.tf` were rehearsed on 2 January 2027 against local Postgres 18
  with an owner that has `BYPASSRLS`, as on Neon. The Cloud Build steps, the domain mapping and the Pages and Access
  steps have not been run.

## Impact

Nobody uses staging yet. It creates billable resources in Google Cloud, Neon and Cloudflare, and a public api URL.
It also adds records to the `cendekia.app` DNS zone.

## Before you start

- [ ] Fariz approves creating and changing cloud resources.
- [ ] Google Cloud: billing linked to `cendekia-dev`; Cloud Run, Cloud Build, Cloud Storage, Artifact Registry,
      Secret Manager and IAM APIs enabled; the state bucket `cendekia-dev-tofu-state` exists with versioning. No
      organisation policy forbids a public Cloud Run service. Your account can submit builds and act as the build
      service account (a project owner can).
- [ ] Neon: an API key (`NEON_API_KEY`).
- [ ] Cloudflare: an API token with R2 and Pages rights (`CLOUDFLARE_API_TOKEN`) and the account ID.
- [ ] Clerk: a staging instance of its own (`sk_test_`, `pk_test_`). The backend refuses `sk_live_` outside production.
- [ ] A state passphrase of at least 16 characters (`TF_VAR_state_passphrase`), in your password manager.
- [ ] Tools: `gcloud`, OpenTofu (version in `.tool-versions`), `psql`, and Node, pnpm and Go (versions in `.tool-versions`; the
      web build generates its API client from the Go code). Cloud Shell works; nothing is pushed with Docker.
- [ ] A clean checkout of a pushed commit whose CI is green.

## Limits of this environment

- No worker service and no Cloud Tasks queue yet, so outbox events stay undelivered: anything one module does in
  reaction to another's event does not happen.
- No email provider exists outside `local`, so invitation and notification emails are never sent.
- The scheduled jobs (backup, reconcile, restore drill) are not created.
- **Nobody can see school data after signing in.** These steps create no account for a Clerk user, invitations are not
  emailed, and the console is not deployed. This deploy proves the services run and reach each other, not the product.
- Cloudflare Access protects the web app's hostnames, not the api. `api-staging.cendekia.app` and the api's `run.app`
  URL are public. The api's own sign-in and permissions are what guard it.
- Cloud Run domain mapping, used for the api's domain, is a Google preview feature with limited availability.

## Steps

Use Neon's **direct** connection strings everywhere (the host without `-pooler`). Neon recommends them for migrations,
and lists `search_path`, which every backend pool sends at connect, as unsupported on pooled connections. Each module
has its own pool of up to 4 connections per api instance, opened when first used, so heavy use could pass Neon's limit
(112 on a 0.25 CU compute). A rehearsal by one person stays far below it; load test before relying on more.

1. Create the foundations, without the api or the job.

   ```sh
   cd infra
   export NEON_API_KEY=... CLOUDFLARE_API_TOKEN=... TF_VAR_state_passphrase=...
   gcloud auth application-default login
   cp environments/staging.tfvars.example environments/staging.tfvars   # set cloudflare_account_id
   tofu init -reconfigure -backend-config=environments/staging.gcs.tfbackend
   tofu apply -var-file=environments/staging.tfvars \
     -target=google_artifact_registry_repository.backend -target=neon_project.main \
     -target=cloudflare_r2_bucket.files -target=cloudflare_r2_bucket_cors.files -target=cloudflare_r2_bucket.backup \
     -target=google_secret_manager_secret.api -target=google_secret_manager_secret.owner_database_url \
     -target=google_secret_manager_secret.database_url \
     -target=google_secret_manager_secret_iam_member.backend_reads_api \
     -target=google_secret_manager_secret_iam_member.backend_reads_database_url \
     -target=google_secret_manager_secret_iam_member.migrate_reads_api \
     -target=google_secret_manager_secret_iam_member.migrate_reads_owner_database_url \
     -target=google_storage_bucket_iam_member.build_reads_source \
     -target=google_artifact_registry_repository_iam_member.build_writes_images
   ```

   If the apply says the `cendekia-staging-build` account or bucket already exists (created by hand), import it and
   apply again:

   ```sh
   tofu import -var-file=environments/staging.tfvars 'google_service_account.build[0]' \
     projects/cendekia-dev/serviceAccounts/cendekia-staging-build@cendekia-dev.iam.gserviceaccount.com
   tofu import -var-file=environments/staging.tfvars 'google_storage_bucket.build[0]' \
     cendekia-dev/cendekia-staging-build
   ```

   Check: `tofu output neon_project_id` prints an ID. The build account has no project-wide role, so this prints
   nothing; if it prints a role, someone granted it by hand and it should be removed:

   ```sh
   gcloud projects get-iam-policy cendekia-dev --flatten='bindings[].members' \
     --filter='bindings.members:cendekia-staging-build@' --format='value(bindings.role)'
   ```

2. In Cloudflare, create an R2 access key limited to `cendekia-staging-files`. Then fill the secrets. Generate each key
   here and never reuse one from another environment. The owner URL is the `cendekia_owner` direct string from the
   Neon console, with `sslmode=require`.

   ```sh
   add() { printf '%s' "$2" | gcloud secrets versions add "cendekia-staging-$1" --project cendekia-dev --data-file=-; }
   add owner-database-url '<owner URL from Neon>'
   add clerk-secret-key '<sk_test_ key>'
   add people-digest-key "$(openssl rand -base64 32)"
   add people-encryption-key-v1 "$(openssl rand -base64 32)"
   add people-pin-pepper-v1 "$(openssl rand -base64 32)"
   add importer-digest-key "$(openssl rand -base64 32)"
   add r2-access-key-id '<R2 access key ID>'
   add r2-secret-access-key '<R2 secret>'
   ```

   Check: `gcloud secrets list --project cendekia-dev` lists them, and each has a version.

3. Check that the owner can pass row-level security, which the migrations need.

   ```sh
   psql '<owner URL>' -tAc "select rolbypassrls from pg_roles where rolname = current_user"
   ```

   Check: prints `t`. If it prints `f`, stop: `/job migrate` would fail in `auth`.

4. Build the image with Cloud Build.

   ```sh
   cd ..
   commit=$(git rev-parse HEAD)
   infra/scripts/build-image.sh "$commit"
   ```

   Check: it prints the image as `.../backend@sha256:...`. A second run says the image exists and prints the same
   digest. The build keeps no logs; if it fails, see why with
   `docker build -f apps/backend/Dockerfile --build-arg COMMIT=$commit .` on the same commit, which builds without
   pushing. A first build that fails on permissions right after step 1 may only be IAM still propagating; wait a few
   minutes and run it again.

5. Create and run the migrate job.

   ```sh
   cd infra
   tofu apply -var-file=environments/staging.tfvars -var image_tag=$commit -target=google_cloud_run_v2_job.migrate
   gcloud run jobs execute cendekia-staging-migrate --project cendekia-dev --region asia-southeast1 --wait
   ```

   Check: the execution succeeds. If it fails, read its log in Cloud Run.

   - `unsupported startup parameter in options: search_path`: the `owner-database-url` secret uses the pooled host. Add
     a new version of it with the host without `-pooler`, then run the job again.
   - `the connection ignored search_path`: something between the job and Postgres dropped the `options` parameter that
     carries `search_path`. No migration ran in the schema it names, though the empty schema may now exist and a later
     run reuses it. Keep the log and stop. (Neon's proxy drops a `search_path` parameter sent on its own, direct hosts
     included, which is why the backend sends it in `options`.)
   - To run a fixed commit, build it (step 4), then point the existing job at the image. OpenTofu does not change the
     image of a job that already exists:

     ```sh
     commit=$(git rev-parse HEAD)   # on the fixed, pushed commit
     image=$("$(git rev-parse --show-toplevel)"/infra/scripts/build-image.sh "$commit")
     gcloud run jobs update cendekia-staging-migrate --project cendekia-dev --region asia-southeast1 --image "$image"
     gcloud run jobs execute cendekia-staging-migrate --project cendekia-dev --region asia-southeast1 --wait
     ```

6. Create the login roles with SQL, never in the Neon console, and store their URLs (direct host).

   ```sh
   api_pw=$(openssl rand -hex 24); console_pw=$(openssl rand -hex 24)
   psql '<owner URL>' -v ON_ERROR_STOP=1 -v api_password=$api_pw -v console_password=$console_pw -f sql/login-roles.sql
   add database-url "postgres://cendekia_api:$api_pw@<direct host>/cendekia?sslmode=require"
   add console-database-url "postgres://cendekia_console_login:$console_pw@<direct host>/cendekia?sslmode=require"
   ```

   Check: `psql '<owner URL>' -c "select rolname, rolbypassrls from pg_roles where rolname in ('cendekia_api','cendekia_console_login')"`
   shows both with `f`.

7. Mark the database as `staging`, as the owner ([details](mark-environment-database.md)). The marker is the database
   comment; the seed job refuses to run without it.

   ```sh
   psql '<owner URL>' -v ON_ERROR_STOP=1 -c "COMMENT ON DATABASE cendekia IS 'cendekia.environment=staging';"
   ```

   Check: psql prints `COMMENT`.

8. Create the api service.

   ```sh
   tofu apply -var-file=environments/staging.tfvars -var image_tag=$commit
   ```

   Check: `curl -fsS "$(tofu output -raw api_url)/health"` returns `{"status":"ok","unit":"api"}`.

9. Deploy the release candidate through the script, which stamps the version and smoke tests it.

   ```sh
   cd ..
   infra/scripts/deploy.sh staging <version, for example v0.2.0-rc.1>
   ```

   Check: it ends with `Done:`.

10. Give the api its domain. `cendekia.app` must be a verified domain of your Google account
    (`gcloud domains list-user-verified`; if it is missing, run `gcloud domains verify cendekia.app`).

    ```sh
    gcloud beta run domain-mappings create --service cendekia-staging-api --domain api-staging.cendekia.app \
      --project cendekia-dev --region asia-southeast1
    ```

    In Cloudflare DNS, add the record the command prints: a `CNAME` from `api-staging` to `ghs.googlehosted.com`, set
    to **DNS only**. The certificate usually takes about 15 minutes and can take up to 24 hours.

    Check: `curl -fsS https://api-staging.cendekia.app/health` returns `{"status":"ok","unit":"api"}`.

11. Create the web app's Pages project. Do this before the first publish, so that its name and production branch are
    chosen on purpose.

    ```sh
    export CLOUDFLARE_ACCOUNT_ID=<account ID>
    npx wrangler pages project create cendekia-staging-web --production-branch main
    ```

    Then protect its `pages.dev` addresses, which are public otherwise: in the project, **Settings**, **Enable access
    policy**; manage that policy's application and remove the `*` from its subdomain; then enable the access policy
    again so that previews are covered too
    ([Cloudflare's steps](https://developers.cloudflare.com/pages/platform/known-issues/#enable-access-on-your-pagesdev-domain)).

    Check: `npx wrangler pages project list` shows `cendekia-staging-web`, and Zero Trust lists two Access
    applications for it.

12. Publish the web app from the same commit.

    ```sh
    pnpm install --frozen-lockfile
    VITE_APP_ENV=staging VITE_API_URL=https://api-staging.cendekia.app VITE_CLERK_PUBLISHABLE_KEY='<pk_test_ key>' \
      VITE_APP_VERSION='<version>' pnpm nx run web:build --skip-nx-cache
    npx wrangler pages deploy apps/frontend/web/dist --project-name cendekia-staging-web --branch main
    ```

    `--skip-nx-cache` matters: the `VITE_*` values are not part of Nx's cache key, so without it an earlier build with
    other values is reused.

    Check: `grep -l api-staging.cendekia.app apps/frontend/web/dist/assets/*.js` lists a file, and the project's
    `pages.dev` address shows the Access page.

13. Add `staging.cendekia.app` as the Pages project's custom domain. When it is active, add a self-hosted Access
    application for that hostname. Add them in this order: Pages refuses a domain that already has an Access policy.

    Check: in a private window, `https://staging.cendekia.app` shows the Access page, then the sign-in page. School data
    does not load (see [Limits](#limits-of-this-environment)).

## Verify

`https://api-staging.cendekia.app/version` shows the candidate and the full commit SHA, `/api/v1/finance/collection-refunds` answers 401 when
signed out, and Cloud Run shows one revision at 100% with no 5xx in its logs.

## Roll back

Nothing here holds real data. Redeploy an earlier commit with the script, or remove everything with
`tofu destroy -var-file=environments/staging.tfvars` from `infra/`. Destroying deletes the Neon project and its data
and cannot be undone. The domain mapping, DNS records, Pages project and Access applications were made by hand;
remove them by hand.

## Escalation

A migrate failure leaves nothing serving: read the job log. If the api fails its start-up probe, its log names the
missing or invalid setting (`apps/backend/kernel/config/env.go`).

## References

[Infrastructure](../../infra/README.md) · [First production deploy](first-production-deploy.md) ·
[ADR 0011](../adrs/0011-environments.md) · [Cloud Run domain mapping](https://docs.cloud.google.com/run/docs/mapping-custom-domains) ·
[Neon connection pooling](https://neon.com/docs/connect/connection-pooling)

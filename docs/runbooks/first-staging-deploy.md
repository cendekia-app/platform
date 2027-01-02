# First staging deploy

- Purpose: bring up staging (`cendekia-staging-*` in `cendekia-dev`) for the first time, with made-up data only
- When to use: once, before the first release candidate goes to staging. Later candidates use
  `infra/scripts/deploy.sh staging <version>`.
- Environments: staging
- Owner: Fariz
- Last tested: not on Google Cloud, Neon or Cloudflare. The image build, `/job migrate`, `infra/sql/login-roles.sql`
  and the api's start-up with the variables in `infra/run.tf` were rehearsed on 2 January 2027 against local Postgres 18
  with an owner that has `BYPASSRLS`, as on Neon.

## Impact

Nobody uses staging yet. It creates billable resources in Google Cloud, Neon and Cloudflare, and a public api URL.

## Before you start

- [ ] Fariz approves creating and changing cloud resources.
- [ ] Google Cloud: billing linked to `cendekia-dev`; Cloud Run, Artifact Registry, Secret Manager and IAM APIs enabled;
      the state bucket `cendekia-dev-tofu-state` exists with versioning. No organisation policy forbids a public
      Cloud Run service.
- [ ] Neon: an API key (`NEON_API_KEY`).
- [ ] Cloudflare: an API token with R2 and Pages rights (`CLOUDFLARE_API_TOKEN`) and the account ID.
- [ ] Clerk: a staging instance of its own (`sk_test_`, `pk_test_`). The backend refuses `sk_live_` outside production.
- [ ] A state passphrase of at least 16 characters (`TF_VAR_state_passphrase`), in your password manager.
- [ ] Tools: `gcloud`, OpenTofu (version in `.tool-versions`), `docker` with buildx, `psql`, Node and pnpm.
- [ ] A clean checkout of a pushed commit whose CI is green.

## Limits of this environment

- No worker service and no Cloud Tasks queue yet, so outbox events stay undelivered: anything one module does in
  reaction to another's event does not happen.
- No email provider exists outside `local`, so invitation and notification emails are never sent.
- The scheduled jobs (backup, reconcile, restore drill) are not created.
- Cloudflare Access protects the web app's hostname, not the api's `run.app` URL, which is public. The api's own
  sign-in and permissions are what guard it.

## Steps

Use Neon's **direct** connection strings everywhere (the host without `-pooler`). Neon recommends them for migrations,
and lists `search_path`, which every backend pool sends at connect, as unsupported on pooled connections. Staging's
two api instances stay well within the direct connection limit.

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
     -target=google_secret_manager_secret_iam_member.migrate_reads_owner_database_url
   ```

   Check: `tofu output neon_project_id` prints an ID.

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

4. Build and push the image.

   ```sh
   cd ..
   commit=$(git rev-parse HEAD)
   image=asia-southeast1-docker.pkg.dev/cendekia-dev/cendekia-staging/backend:$commit
   gcloud auth configure-docker asia-southeast1-docker.pkg.dev
   docker buildx build --platform linux/amd64 -f apps/backend/Dockerfile --build-arg COMMIT=$commit -t $image --push .
   ```

   Check: `gcloud artifacts docker images list asia-southeast1-docker.pkg.dev/cendekia-dev/cendekia-staging` lists it.

5. Create and run the migrate job.

   ```sh
   cd infra
   tofu apply -var-file=environments/staging.tfvars -var image_tag=$commit -target=google_cloud_run_v2_job.migrate
   gcloud run jobs execute cendekia-staging-migrate --project cendekia-dev --region asia-southeast1 --wait
   ```

   Check: the execution succeeds. If it fails, read its log in Cloud Run.

6. Create the login roles with SQL, never in the Neon console, and store their URLs (direct host).

   ```sh
   api_pw=$(openssl rand -hex 24); console_pw=$(openssl rand -hex 24)
   psql '<owner URL>' -v ON_ERROR_STOP=1 -v api_password=$api_pw -v console_password=$console_pw -f sql/login-roles.sql
   add database-url "postgres://cendekia_api:$api_pw@<direct host>/cendekia?sslmode=require"
   add console-database-url "postgres://cendekia_console_login:$console_pw@<direct host>/cendekia?sslmode=require"
   ```

   Check: `psql '<owner URL>' -c "select rolname, rolbypassrls from pg_roles where rolname in ('cendekia_api','cendekia_console_login')"`
   shows both with `f`.

7. [Mark the environment database](mark-environment-database.md) as `staging`.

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

10. Publish the web app from the same commit, then add `staging.cendekia.app` to the Pages project and put a
    Cloudflare Access policy in front of it.

    ```sh
    VITE_APP_ENV=staging VITE_API_URL='<api_url from step 8>' VITE_CLERK_PUBLISHABLE_KEY='<pk_test_ key>' \
      VITE_APP_VERSION='<version>' pnpm nx run web:build
    npx wrangler pages deploy apps/frontend/web/dist --project-name cendekia-staging-web --branch main
    ```

    Check: `https://staging.cendekia.app` shows the Access page, then the sign-in page.

## Verify

The api's `/version` shows the candidate and the full commit SHA, `/api/v1/finance/collection-refunds` answers 401 when
signed out, and Cloud Run shows one revision at 100% with no 5xx in its logs.

## Roll back

Nothing here holds real data. Redeploy an earlier commit with the script, or remove everything with
`tofu destroy -var-file=environments/staging.tfvars` from `infra/`. Destroying deletes the Neon project and its data
and cannot be undone.

## Escalation

A migrate failure leaves nothing serving: read the job log. If the api fails its start-up probe, its log names the
missing or invalid setting (`apps/backend/kernel/config/env.go`).

## References

[Infrastructure](../../infra/README.md) · [First production deploy](first-production-deploy.md) ·
[ADR 0011](../adrs/0011-environments.md) · [Neon connection pooling](https://neon.com/docs/connect/connection-pooling)

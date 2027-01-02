# infra

Infrastructure as code with **OpenTofu**: Cloud Run (Singapore) for the backend, Neon for Postgres, Cloudflare R2
for files and backups. Status: **not applied yet**; no resources have been created from this configuration.

## Environments

| Environment   | Runs where                                                 | Google Cloud project | Neon project              | Deployed when                      |
| ------------- | ---------------------------------------------------------- | -------------------- | ------------------------- | ---------------------------------- |
| `local`       | Developer machine (compose)                                | none                 | none (Postgres in Docker) | `pnpm dev`                         |
| `development` | Cloud Run `cendekia-development-api`                       | `cendekia-dev`       | `cendekia-development`    | Every merge to `main`              |
| `staging`     | Cloud Run `cendekia-staging-api`, behind Cloudflare Access | `cendekia-dev`       | `cendekia-staging`        | A release candidate tag            |
| `production`  | Cloud Run `cendekia-production-api`                        | `cendekia-prod`      | `cendekia-production`     | Manual approval of that same image |

- The environment picks the Google Cloud project (`local.gcp_projects` in `main.tf`), so production cannot be applied
  into `cendekia-dev` by a wrong variable.
- Every environment has its own state (`environments/<env>.gcs.tfbackend`), Neon project, R2 buckets, Artifact
  Registry repository, service account and secrets. Nothing is shared between production and the other two.
- The backend reads `APP_ENV` and refuses to start in a deployed environment without `DATABASE_URL`,
  `CLERK_SECRET_KEY` and `CORS_ORIGINS`, with a database on localhost, or with a Clerk key from the wrong instance
  (`sk_test_` in production, `sk_live_` elsewhere). Each environment uses its own Clerk instance.
- The target is one image per commit, promoted by digest from development to staging to production
  ([ADR 0011](../docs/adrs/0011-environments.md)). **Promotion between environments is not built yet.** Within staging,
  a commit is built once and reused by digest; `deploy.sh` still builds separately for development and production, so
  their images are not the one staging tested.
- Cloud Scheduler is free for 3 jobs per billing account. If both projects share a billing account, only production
  gets the scheduled jobs; development and staging run them on demand.

| File              | Contents                                                                             |
| ----------------- | ------------------------------------------------------------------------------------ |
| `versions.tf`     | OpenTofu and provider versions, GCS state backend, state encryption                  |
| `main.tf`         | Project per environment, Artifact Registry, service account, Secret Manager          |
| `build.tf`        | Staging only: Cloud Build's service account and source bucket                        |
| `cloudbuild.yaml` | Staging's image build, submitted by `scripts/build-image.sh`                         |
| `run.tf`          | The `api` Cloud Run service and the `migrate` job (scheduled jobs come later)        |
| `database.tf`     | Neon project (Postgres 18)                                                           |
| `storage.tf`      | R2 buckets for files and backups                                                     |
| `environments/`   | Per-environment backend config (committed) and variables (`*.tfvars`, not committed) |
| `sql/`            | Login roles, created with SQL after the first migration (never in Neon or OpenTofu)  |
| `scripts/`        | `deploy.sh`: build, migrate, revision without traffic, smoke test, switch            |
|                   | `build-image.sh`: build staging's image with Cloud Build, once per commit            |

## Usage

```sh
export NEON_API_KEY=... CLOUDFLARE_API_TOKEN=... TF_VAR_state_passphrase=...
gcloud auth application-default login
cp environments/staging.tfvars.example environments/staging.tfvars
tofu init -reconfigure -backend-config=environments/staging.gcs.tfbackend
tofu plan -var-file=environments/staging.tfvars
```

The state buckets (`cendekia-dev-tofu-state`, `cendekia-prod-tofu-state`) are created once by hand, with versioning
on, before the first `init`.

Staging's first deploy, in order, is [first-staging-deploy.md](../docs/runbooks/first-staging-deploy.md).
The first production deploy, in order, is [docs/runbooks/first-production-deploy.md](../docs/runbooks/first-production-deploy.md).
Secrets are created empty by OpenTofu and filled with `gcloud secrets versions add`, so no secret value is in the state.

Not included yet (added when needed): Cloudflare DNS, Cloud Tasks and Cloud Scheduler, Workload Identity Federation
for GitHub Actions, Grafana dashboards and alerts, and the static frontend deploy.

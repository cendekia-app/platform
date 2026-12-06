# 0011. Separate local, development, staging and production environments

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

The Google Cloud projects `cendekia-dev` and `cendekia-prod` already exist. Real student data must never be
reachable from a place where experiments happen, and a wrong variable must not deploy into the wrong project.

## Decision

| Environment   | Where                                                      | Google Cloud project | Deployed when         |
| ------------- | ---------------------------------------------------------- | -------------------- | --------------------- |
| `local`       | Developer machine, Postgres in compose                     | none                 | by hand               |
| `development` | Cloud Run `cendekia-development-api`                       | `cendekia-dev`       | every merge to `main` |
| `staging`     | Cloud Run `cendekia-staging-api`, behind Cloudflare Access | `cendekia-dev`       | a release candidate   |
| `production`  | Cloud Run `cendekia-production-api`                        | `cendekia-prod`      | manual approval       |

- The environment name selects the project in OpenTofu (`infra/main.tf`); it is not a free variable.
- Each environment has its own state, Neon project, R2 buckets, Artifact Registry repository, service account,
  secrets and Clerk instance. Production shares nothing with the others.
- One image per commit, promoted by digest from development to staging to production; never rebuilt.
- `APP_ENV` (backend) and `VITE_APP_ENV` (web) name the environment. Outside `local` the backend refuses to start
  without a database URL, Clerk key and CORS origins, with a localhost database, or with a Clerk key from the wrong
  instance; the web build applies the same rules to its API URL and Clerk key.
- Production data is never copied to development or staging.

## Consequences

- Development and staging scale to zero, so they cost close to nothing.
- If both projects share a billing account, only production gets the scheduled jobs inside the free quota.

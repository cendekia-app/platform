# 0016. One billing-aware CI job, and monthly grouped Dependabot updates

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

CI must protect `main` on a budget of GitHub Free's 2,000 minutes a month (shared by the organization's private
repositories) plus a USD 20 credit, across thousands of pull requests. GitHub bills each job rounded up to a whole
minute (Linux 2-core: USD 0.006 a minute in 2026), so eight parallel jobs cost at least eight minutes even when each
finishes in seconds. Dependency updates must not become noise or a supply-chain risk, and every Dependabot pull
request costs a CI run.

## Decision

- **One job, `ci`, is the only check a merge waits for.** Its checks are steps, and each step runs only when its inputs
  changed: `.github/scripts/changes.sh` maps changed paths to the backend, image and infra areas (table-tested in
  `changes_test.sh`), and `nx affected` selects the web projects. A change to CI itself, the setup action or the tool
  versions selects everything.
- **When it runs:** pull requests that are ready for review (drafts are skipped), a weekly run on the default branch
  (`develop`), and by hand. The weekly and manual runs check everything and warm the caches for later pull requests. Merges are not
  re-checked: a pull request is merged only when `ci` is green and the branch is up to date with its base, so
  the last pull request run already checked the merged tree.
- **Enforcement:** GitHub offers branch protection and rulesets for private repositories only on paid plans (Team,
  USD 4 per user a month, which also raises the included minutes from 2,000 to 3,000). On the Free plan the rule above
  is a merge discipline, not a setting. With Team, protect `develop`, `staging` and `main` with the required check `ci`, "require branches to
  be up to date" and no force-pushes.
- **Local first:** `lefthook` runs format, lint and secret checks before a commit and `nx affected` lint, typecheck
  and test before a push, so most failures never reach a billed run.
- **Caches:** pnpm store (setup-node), Go modules and build cache (setup-go), golangci-lint, Docker layers, the mise
  linters, and `.nx/cache` (actions/cache). No remote Nx cache service.
- Every third-party action is pinned to a commit SHA with its version in a comment; permissions default to read.
- `pr-labels` runs when a pull request opens or leaves draft, not on every push.
- **Dependabot**, not Renovate: every ecosystem monthly against `develop`; per ecosystem one grouped pull request for
  minor and patch updates and one for majors, a 7-day cooldown, and a rebase when `develop` moves under an open pull
  request so its lockfile never goes stale. Majors that follow a decision (`@types/node` with Node, the Postgres image
  with the database) are ignored. Security updates ignore the schedule.

### When each check runs

| Check                                                  | Pull request                                                                   | Weekly and manual    |
| ------------------------------------------------------ | ------------------------------------------------------------------------------ | -------------------- |
| Node and Go versions match `.tool-versions`            | always                                                                         | yes                  |
| gitleaks                                               | the pull request's commits                                                     | full history         |
| actionlint, zizmor, shellcheck, `changes_test.sh`      | always                                                                         | yes                  |
| hadolint, typos                                        | always                                                                         | yes                  |
| commitlint (title and commits)                         | always                                                                         | no (no pull request) |
| TypeScript codegen, oxfmt, oxlint, knip                | always                                                                         | yes                  |
| Web typecheck, unit tests, build                       | affected projects (`nx affected`)                                              | every project        |
| Web e2e (Playwright)                                   | when a project with an `e2e` target is affected                                | yes                  |
| `pnpm audit --audit-level low` (was `audit.yml`)       | no                                                                             | yes                  |
| Go codegen up to date, golangci-lint, modcheck, vacuum | backend area                                                                   | yes                  |
| Go unit, property, integration and e2e tests (`-race`) | backend area                                                                   | yes                  |
| govulncheck, backend build                             | backend area                                                                   | yes                  |
| Image build and Trivy                                  | `Dockerfile`, `Dockerfile.dockerignore`, the root `go.mod` or `go.sum` changed | yes                  |
| OpenTofu fmt and validate                              | infra area                                                                     | yes                  |

The backend area is `apps/backend/**`, `tools/modcheck/**` and `tools/openapi/**`; the infra area is `infra/**`.

## Consequences

- A docs-only pull request costs about two billed minutes (install, commitlint, format), against at least eight
  before. Backend pull requests are bounded below by a cold Postgres container and `go test -race`.
- One status check to require, however the steps change.
- On the Free plan nothing stops a red or stale merge; the weekly run is the backstop until the branches are protected.
- A new vulnerability in an unchanged dependency surfaces in the weekly run, not on the next pull request.
- Labels added at open time are not updated when a later push touches new paths.
- Security updates still arrive immediately; everything else comes in a few predictable pull requests a month.

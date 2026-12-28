# 0016. One required CI check over parallel jobs, and monthly grouped Dependabot updates

- Status: Proposed
- Date: 2026-12-04
- Deciders: Fariz

## Context

CI must protect `main` on a budget of GitHub Free's 2,000 minutes a month (shared by the organization's private
repositories) plus a USD 20 credit, across thousands of pull requests. GitHub bills each job rounded up to a whole
minute (Linux 2-core: USD 0.006 a minute in 2026), so eight parallel jobs cost at least eight minutes even when each
finishes in seconds. Dependency updates must not become noise or a supply-chain risk, and every Dependabot pull
request costs a CI run.

Since then the repository became public, where standard runners cost nothing and the limit is 20 jobs at a time on the
Free plan. What a slow run costs now is waiting: on 2026-12-28 a change to the backend and the web took 18.6 minutes, of
which the backend tests alone took 15.

## Decision

- **One check, `ci`, is the only one a merge waits for.** Behind it, quality, web, web tests, browser tests, backend,
  backend tests, image and infra run as parallel jobs, each only when its inputs changed. `.github/scripts/changes.sh` selects the gate and
  maps changed paths to checks. Changes to `ci.yml`, the setup action, CI scripts or tool versions
  select the whole tree; other files under `.github/` (other workflows, Dependabot, labels, issue forms)
  run only the workflow linters. A change to the shared Go kernel or engines runs every backend check, and reaches
  the web only through a changed `openapi.yaml`. Markdown selects nothing, except the two documents tests read
  (`DESIGN.md` and spec 0005); the quality job tests the generators and their templates on every run. A pull request reruns on a new commit, a new title, or a new base of `staging`
  or `main`; a body edit or a retarget between story bases (a stacked pull request moving to `develop`) does not. Nx uses the pull request base and proposed merge to identify affected web projects.
- **When it runs:** ready pull requests into `develop` check changed inputs. Release pull requests into
  `staging` check the whole tree and run the scans and browser tests selected by the release diff. Pull
  requests into `main` add full-history secret scanning, every npm advisory, unconditional Go and image
  vulnerability scans, unconditional browser tests, and a fresh run of every Go test.
  Weekly runs on `develop` and manual runs use the `main` gate. Manual runs on `develop` also warm its caches.
  Merges rely on the green result for a pull request up to date with its base.
- **Enforcement:** GitHub offers branch protection and rulesets for private repositories only on paid plans (Team,
  USD 4 per user a month, which also raises the included minutes from 2,000 to 3,000). On the Free plan the rule above
  is a merge discipline, not a setting. With Team, protect `develop`, `staging` and `main` with the required check `ci`, "require branches to
  be up to date" and no force-pushes.
- **Local first, but not twice:** `lefthook` runs format, lint and secret checks before a commit, and the frozen
  lockfile check, knip and `nx affected` lint and typecheck before a push. The push runs no tests: they took up to 12
  minutes on one machine and CI repeats all of them on many. `pnpm check` runs them on demand.
- **Split what is long** (measured 2026-12-28): the backend tests run on five runners, dealt out by
  `.github/scripts/go-test-shard.sh`, with a check that the shards add up to every test; the web app's unit tests on
  three and the other projects' on a fourth; the browser tests on six. With the other jobs that is the 20 GitHub runs
  at a time, so more shards would only queue.
- **Do nothing twice:** the TypeScript jobs generate from the committed `openapi.yaml` files instead of compiling the
  Go backend, which the backend job proves equal to the code. That took 95 seconds in each of four jobs. golangci-lint
  keeps its cache with the Go cache.
- **Throwaway databases:** the test server (`tests/testpg`) does not wait for the disk (`fsync=off`).
- **Tests cost what they need** (measured 2026-12-23, when a web and backend change took 14 minutes):
  - Browser tests run in their own job, next to the unit tests instead of after them, with one
    browser per core. Every test still runs at desktop and phone size.
  - Web unit tests are split by what they need: `*.test.ts` runs in Node, `*.test.tsx` and `*.dom.test.ts` get jsdom
    and the API mocks. The 3,000 generated messages and the icon packages load as single modules.
  - A story pull request runs only the web unit tests that import a changed file
    (`VITEST_CHANGED_FROM`). Changes to messages, contracts, API mocks, the lockfile or test settings run them all.
    A merge into `develop` runs every test of each affected project, and the release gates run every project.
  - Go database tests migrate once per package into a template database and copy it for each test
    (`testpg.Server.Migrate`). A test of an upgrade still runs the real migrations over its own rows. Tests that
    measure latency do not run in parallel.
  - Go keeps passed results per package and reruns only packages whose inputs changed, locally too. The `main` gate
    ignores those results.
- **Prebuilt tools:** sqlc and vacuum run as checksum-verified release binaries installed by mise, at the versions
  `go.mod` pins for `go tool`; compiling them on a runner took over twelve minutes.
- **Caches:** pull requests restore caches populated by runs on `develop` (merges, weekly, manual). These runs
  save the pnpm store, Go module and build caches, Go unit and property test results, Nx outputs,
  browser binaries, and Docker layers. Nx uses a local cache. Go build results a run did not use are dropped before
  saving, so the cache does not grow with every merge.
- Every third-party action is pinned to a commit SHA with its version in a comment; permissions default to read.
- `pr-labels` runs when a pull request opens or leaves draft, not on every push.
- **Dependabot**, not Renovate: every ecosystem monthly against `develop`; per ecosystem one grouped pull request for
  minor and patch updates and one for majors, a 7-day cooldown, and a rebase when `develop` moves under an open pull
  request so its lockfile never goes stale. Majors that follow a decision (`@types/node` with Node, the Postgres image
  with the database) are ignored. Security updates ignore the schedule.

### When each check runs

| Check                                                            | `develop` PR                                      | `staging` PR             | `main`, weekly and manual                |
| ---------------------------------------------------------------- | ------------------------------------------------- | ------------------------ | ---------------------------------------- |
| Tool version alignment, oxfmt, typos                             | Always                                            | Always                   | Always                                   |
| Commitlint                                                       | PR title and commits                              | PR title and commits     | PR title and commits, when there is a PR |
| Gitleaks                                                         | PR commits                                        | PR commits               | Full history                             |
| Actionlint, zizmor, shellcheck, path selection tests             | CI and shared inputs                              | Whole tree               | Whole tree                               |
| Hadolint                                                         | Dockerfile and shared inputs                      | Yes                      | Yes                                      |
| TypeScript generation, oxlint, knip                              | TypeScript workspace and API contract inputs      | Whole tree               | Whole tree                               |
| Web typecheck, unit tests, build                                 | Affected projects, unit tests by changed file     | Whole tree               | Whole tree                               |
| Playwright                                                       | Web app or its inputs                             | Selected by release diff | Always                                   |
| Every npm advisory                                               |                                                   |                          | Always                                   |
| Go lint (including gosec), modcheck, build                       | Backend inputs                                    | Whole tree               | Whole tree                               |
| Go unit, property, integration and e2e tests with race detection | Backend inputs                                    | Whole tree               | Whole tree, with test caching disabled   |
| sqlc and Go OpenAPI drift                                        | Changes to generator inputs or checked-in outputs | Whole tree               | Whole tree                               |
| Vacuum OpenAPI rules                                             | Contracts, rules or Go dependencies               | All contracts            | All contracts                            |
| Govulncheck                                                      | Backend inputs                                    | Selected by release diff | Always                                   |
| Image build and Trivy                                            | Image inputs                                      | Selected by release diff | Always                                   |
| OpenTofu fmt and validate                                        | Infra inputs                                      | Whole tree               | Whole tree                               |

## Consequences

- Docs-only pull requests take about a minute. Every shard repeats its own checkout, install and cache restore, so a
  full run uses more runner minutes than one long job did, in exchange for a shorter wait. If the repository becomes
  private again, those minutes are billed: lower the shard counts first.
- Each backend shard keeps its own Go cache, about six per merge, and GitHub drops the oldest beyond 10 GB.
- One status check to require, however the steps change.
- On the Free plan nothing stops a red or stale merge; the weekly run is the backstop until the branches are protected.
- Main release PRs and the weekly run can discover new advisories in unchanged dependencies.
- Labels added at open time are not updated when a later push touches new paths.
- Security updates still arrive immediately; everything else comes in a few predictable pull requests a month.

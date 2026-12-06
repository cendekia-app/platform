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

- **One job, `ci`, is the only check a merge waits for.** `.github/scripts/changes.sh` selects the gate and
  maps changed paths to checks. Changes to workflows, the setup action, CI scripts, tool versions, the shared
  Go kernel or Go engines select the whole tree; other files under `.github/` (Dependabot, labels, issue forms)
  run only the workflow linters. A pull request reruns on a new commit, a new title, or a new base of `staging`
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
- **Local first:** `lefthook` runs format, lint and secret checks before a commit, and the frozen lockfile check,
  knip and `nx affected` lint, typecheck and test before a push, so most failures never reach a billed run.
- **Prebuilt tools:** sqlc and vacuum run as checksum-verified release binaries installed by mise, at the versions
  `go.mod` pins for `go tool`; compiling them on a runner took over twelve minutes.
- **Caches:** pull requests restore caches populated by the weekly or manual runs on `develop`. These runs
  save the pnpm store, Go module and build caches, Go unit and property test results, Nx outputs,
  browser binaries, and Docker layers. Nx uses a local cache.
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
| Web typecheck, unit tests, build                                 | Affected projects                                 | Whole tree               | Whole tree                               |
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

- Docs-only pull requests target one billed minute. Backend pull requests also pay for Go cache restoration,
  a real Postgres container, race tests and the image checks when the production image inputs change.
- One status check to require, however the steps change.
- On the Free plan nothing stops a red or stale merge; the weekly run is the backstop until the branches are protected.
- Main release PRs and the weekly run can discover new advisories in unchanged dependencies.
- Labels added at open time are not updated when a later push touches new paths.
- Security updates still arrive immediately; everything else comes in a few predictable pull requests a month.

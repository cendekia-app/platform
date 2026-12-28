# Contributing

## Workflow

1. Pick a Ready story from the delivery project and start its branch from the issue, so the branch, the pull request and the issue stay linked: `gh issue develop <number> --base develop --name feat/finance-collective-deposit --checkout` (or "Create a branch" on the issue). Branch off `develop`, the default branch, with a kind prefix: `feat/`, `fix/`, `sec/`, `debt/`, `chore/`, `docs/`. The prefix and the changed paths label the pull request automatically (`.github/labeler.yml`).
2. Make small, logical commits. The `pre-commit` hook formats and lints staged files and scans them for secrets, typos, and workflow or Dockerfile problems (install the tools with `mise install`).
3. Push. The `pre-push` hook checks the lockfile with a frozen install, unused code with knip, and lint and types of the affected projects. It runs no tests: CI runs all of them in parallel. Run the tests of what you changed, and `pnpm check` before you call it done.
4. Open a PR against `develop`, as a draft while you iterate: drafts are not checked. Mark it ready for review to start CI. The PR title follows Conventional Commits because it becomes the commit message on squash merge. Name every issue the PR finishes with a closing keyword, one per issue: `Closes #12, closes #13`. Keep one story per PR where you can; a PR may close several small stories of the same epic. For work that builds on an unmerged PR, stack the branch on it and open the PR against that branch, then merge the stack bottom first, changing each next PR's base to `develop` before merging it: closing keywords act only on merges into `develop`.
5. CI must be green. The [GitHub Actions workflow](.github/workflows/ci.yml) selects the jobs affected by a story PR. The required `ci` check reports their combined result. Merge only when `ci` is green and the branch is up to date with its base. CI checks the proposed merge in the PR. GitHub requires `ci` for non-admins on `develop`. The team enforces the same rule for admins and for release PRs into `staging` and `main`.

## What happens automatically

- Merging a PR into `develop` closes every issue it names with `Closes #n`; the delivery project moves the PR's
  issues to In review when the PR is linked and to Done when they close.
- When the last sub-issue of an epic closes, the `close-parent` workflow closes the epic, and the project marks it
  Done. New sub-issues join the project by themselves.
- Area and kind labels are added to the PR from its paths and branch name.
- A merged PR's branch is deleted. The `keep-release-branches` workflow puts `develop` or `staging` back when a
  release PR merges.

## Releases

`develop` holds merged work, `staging` what runs on staging, and `main` what runs in production.

- Squash story PRs into `develop` after CI checks their changed inputs.
- Open a release PR from `develop` to `staging`. CI runs the whole-tree checks and runs the image scan,
  Go vulnerability scan, and browser tests when the release diff calls for them. Merge with a merge commit.
- Open a release PR from `staging` to `main`. CI runs the whole-tree checks, all scans, the browser tests, and
  a fresh run of every Go test. Merge with a merge commit and tag `vX.Y.Z` on `main`.

The weekly and manual runs use the `main` gate. Select `develop` when running CI by hand to warm its shared
caches. A hotfix branches from `main`, goes through the `main` gate, and is then merged into `develop`.

## Issues and labels

Open issues from the forms: Bug report, Feature, Task, Technical debt, or Security issue (team only). Vulnerabilities
from outside the team go through a private security advisory (`SECURITY.md`). Labels are defined in
`.github/labels.yml` and synced by the `labels` workflow; add or rename a label there, never in the GitHub UI.

## Language

Everything in the repository is written in English: code, identifiers, comments, commit messages, docs, ADRs, test names, and CI output. Indonesian is used only for product content that users see, such as UI copy, message catalogs, and API problem titles.

## Commit messages

Use [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <lowercase subject>

<optional body: why, not what>
```

| Type       | For                                |
| ---------- | ---------------------------------- |
| `feat`     | A new feature                      |
| `fix`      | A bug fix                          |
| `refactor` | A code change that keeps behavior  |
| `perf`     | A performance improvement          |
| `test`     | Adding or fixing tests             |
| `docs`     | Documentation                      |
| `build`    | Build system, dependencies, Docker |
| `ci`       | CI configuration                   |
| `chore`    | Other routine work                 |
| `style`    | Formatting with no logic change    |
| `revert`   | Reverting a commit                 |

Scope: an Nx project name (`backend`, `web`, `admin`, `ui`, `api-client`, `contracts`, `i18n`, `core`, `observability`, `config`, `tools`), a backend module name (`finance`, `org`, `auth`, ...), or a repo area (`infra`, `ci`, `deps`, `docs`, `repo`). Mark breaking changes with `!` (`feat(backend)!: ...`) and explain them in a `BREAKING CHANGE:` footer.

## Adding a backend module

```sh
pnpm new:module attendance --description="owns daily attendance records and their corrections"
```

The generator writes `module.go` (with its manifest: `--kind=platform|foundation|daily|pack`, default daily) and adds
the module to `apps/backend/modules/catalog.go`; nothing else exists until it is needed. Other modules call it only
through `contract.go` and `events.go`. Add resources with `pnpm new:resource <name> --module=attendance` and tables with
`pnpm new:migration "<what>" --module=attendance --table=<table>`. `pnpm nx run backend:lint` runs `modcheck` to verify the
module shape and import boundaries.

## Changing an API

1. Change the Huma operation and its request and response types in `internal/adapters/http/` of
   `apps/backend/modules/<module>/`.
2. `pnpm gen` regenerates the sqlc queries, each module's `openapi.yaml` and the TypeScript client (orval).
3. Fix what no longer type-checks in the web app; the generated hooks (`api-client`) and zod schemas (`contracts`) follow the Go types.
4. `openapi.yaml` and `*_gen.go` are committed; CI fails when they differ from what the code generates.

## Changing the database

- Add a migration in the module's `migrations/NNNN_description.sql`, with `-- +goose Up` and `-- +goose Down`.
- Every table holding tenant data has a `unit_id` column, `ENABLE` and `FORCE ROW LEVEL SECURITY`, a tenant policy calling `tenancy.current_unit()` (see ADR 0006) and a grant to `cendekia_app`.
- No foreign keys or joins across schemas. Read another module's data through its `contract.go` or its events; `modcheck` rejects SQL that names another module's schema.

## UI copy

All UI copy is plain, direct Indonesian with no decorative filler. Messages live in `packages/i18n/src/locales/<locale>/<namespace>.json` (Paraglide), with `id` as the base locale.

## Architecture decisions

Record new decisions as ADRs in `docs/adrs/` using the template. Submit ADRs with status Proposed. Only the repository owner changes them to Accepted.

#!/usr/bin/env bash
# Read NUL-delimited changed paths and write GitHub Actions outputs. Release gates
# expand the ordinary checks, while expensive scans keep their diff triggers until main.
set -euo pipefail

case "${1:-}:${2:-}" in
  pull_request:main | schedule:* | workflow_dispatch:*) stage=3 ;;
  pull_request:staging) stage=2 ;;
  pull_request:?*) stage=1 ;; # Stacked pull requests use the story gate.
  push:develop) stage=1 ;; # A merge into develop checks its own diff and warms the shared caches.
  *) echo "Expected an event and, for a pull request, its base branch" >&2; exit 2 ;;
esac

full=false backend=false image=false image_src=false infra=false web=false web_all=false
workflow=false dockerfile=false sqlc=false api=false openapi=false
while IFS= read -r -d '' path; do
  # Prose builds nothing. Two documents are the source a test compares the code with, and modcheck reads a module's files.
  case "$path" in
    DESIGN.md) web=true ;;
    docs/specs/0005-*.md) backend=true ;;
    .github/*.md | apps/backend/modules/*.md) ;;
    *.md) continue ;;
  esac

  case "$path" in
    .github/workflows/ci.yml | .github/actions/* | .github/scripts/* | \
    .tool-versions | .nvmrc)
      full=true ;;
    .github/*)
      # Other workflows, Dependabot, labels, issue forms and the PR template build nothing; the workflow linters read them.
      workflow=true ;;
    apps/backend/* | tools/modcheck/* | tools/openapi/* | .golangci.* | go.mod | go.sum | */go.mod | */go.sum)
      backend=true ;;
  esac

  case "$path" in
    apps/backend/Dockerfile | apps/backend/Dockerfile.dockerignore | .dockerignore | .hadolint.*)
      dockerfile=true image=true ;;
    go.mod | go.sum | trivy.yaml | trivy.yml | .trivyignore*) image=true ;;
    apps/backend/tests/* | apps/backend/*_test.go | apps/backend/*.md | apps/backend/project.json) ;;
    # Backend source alone rebuilds the image only on release gates; story PRs scan when the base or Go deps change.
    apps/backend/*) image_src=true ;;
  esac

  case "$path" in
    apps/backend/*.sql | apps/backend/sqlc.yaml | apps/backend/*_gen.go | go.mod | go.sum)
      sqlc=true ;;
  esac
  case "$path" in
    apps/backend/*_test.go) ;;
    apps/backend/*.go | apps/backend/modules/*/openapi.yaml | go.mod | go.sum)
      # Go types and registrations can change the contract outside the HTTP adapter.
      api=true ;;
  esac
  case "$path" in
    apps/backend/modules/*/openapi.yaml | tools/openapi/* | go.mod | go.sum)
      openapi=true ;;
  esac

  case "$path" in
    infra/*) infra=true ;;
  esac
  # Files a test on the other side reads straight from disk, which the project graph cannot show.
  case "$path" in
    docs/onboarding/templates/*) backend=true ;; # the importer's kit test
    apps/backend/modules/org/internal/domain/level.go) web=true web_all=true ;; # packages/core repeats these levels
  esac
  case "$path" in
    pnpm-lock.yaml | pnpm-workspace.yaml | .npmrc | nx.json | .nxignore | .gitignore | package.json | apps/frontend/web/tsr.config.json)
      web=true web_all=true ;;
    apps/backend/modules/*/openapi.yaml)
      # The generators read these files directly, outside Nx project dependencies.
      web=true web_all=true ;;
    apps/frontend/* | packages/* | tools/generators/* | *.js | *.mjs | *.cjs | *.ts | *.tsx | *.jsx)
      web=true ;;
    apps/backend/* | tools/modcheck/* | tools/openapi/* | infra/* | .github/* | \
    .tool-versions | .nvmrc | \
    .golangci.* | go.mod | go.sum | */go.mod | */go.sum | .dockerignore | .hadolint.* | trivy.yaml | trivy.yml | .trivyignore*)
      ;;
    docs/* | *.md | *.mdx | LICENSE | .gitleaks.toml | typos.toml | .typos.toml) ;;
    *) web=true web_all=true ;; # Root and new workspace inputs can affect the project graph.
  esac
done

vuln=$backend
if [ "$full" = true ] || [ "$stage" = 3 ]; then
  image=true vuln=true
fi
if [ "$stage" -ge 2 ] && [ "$image_src" = true ]; then image=true; fi
if [ "$full" = true ] || [ "$stage" -ge 2 ]; then
  backend=true infra=true web=true workflow=true dockerfile=true
  sqlc=true api=true openapi=true
fi

printf 'stage=%s\nfull=%s\nbackend=%s\nimage=%s\ninfra=%s\n' "$stage" "$full" "$backend" "$image" "$infra"
printf 'web=%s\nweb_all=%s\nworkflow=%s\ndockerfile=%s\n' "$web" "$web_all" "$workflow" "$dockerfile"
printf 'sqlc=%s\napi=%s\nopenapi=%s\nvuln=%s\n' "$sqlc" "$api" "$openapi" "$vuln"

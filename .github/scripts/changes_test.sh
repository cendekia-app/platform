#!/usr/bin/env bash
# Check the complete set of selected checks for each event and path.
set -euo pipefail
cd "$(dirname "$0")"

fail=0
check() {
  local name="$1" event="$2" base="$3" stage="$4" want="$5" got output
  shift 5
  local -a outputs=()
  if (( $# )); then
    output="$(printf '%s\0' "$@" | ./changes.sh "$event" "$base")"
  else
    output="$(./changes.sh "$event" "$base" </dev/null)"
  fi
  mapfile -t outputs <<< "$output"
  got="${outputs[0]}"
  local flag
  for flag in "${outputs[@]:1}"; do
    if [[ "$flag" == *=true ]]; then got+=" ${flag%=true}"; fi
  done
  if [[ "$got" != "stage=$stage${want:+ $want}" ]]; then
    echo "FAIL $name: got '$got', want 'stage=$stage${want:+ $want}'"
    fail=1
  fi
  if (( ${#outputs[@]} != 13 )); then
    echo "FAIL $name: expected all 13 outputs"
    fail=1
  fi
}

story() { check "$1" pull_request develop 1 "${@:2}"; }

all='full backend image infra web workflow dockerfile sqlc api openapi vuln'
tree='backend infra web workflow dockerfile sqlc api openapi'
heavy='backend image infra web workflow dockerfile sqlc api openapi vuln'
story "nothing" ''
story "repo config under .github" 'workflow' .github/zizmor.yml .github/dependabot.yml .github/labels.yml .github/ISSUE_TEMPLATE/bug.yml .github/pull_request_template.md
story "workflow that checks no code" 'workflow' .github/workflows/labels.yml
story "composite action" "$all" .github/actions/setup/action.yml
story "docs only" '' README.md docs/specs/0001-student-savings.md docs/architecture/diagram.png
story "docs mixed with infra" 'infra' README.md infra/main.tf
story "web source" 'web' apps/frontend/web/src/main.tsx packages/ui/src/components/button.tsx
story "generator" 'web' tools/generators/feature/index.ts
story "JS outside a project" 'web' stray.ts
story "dependency lockfile" 'web web_all' pnpm-lock.yaml
story "workspace config" 'web web_all' pnpm-workspace.yaml
story "Nx config" 'web web_all' nx.json
story "route generator config" 'web web_all' apps/frontend/web/tsr.config.json
story "new root input" 'web web_all' config.json
story "backend module and API types" 'backend api vuln' apps/backend/modules/finance/contract.go
story "operation file" 'backend api vuln' apps/backend/modules/finance/internal/adapters/http/operations.go
story "backend unit test" 'backend vuln' apps/backend/modules/finance/internal/domain/deposit_test.go
story "backend e2e harness" 'backend vuln' apps/backend/tests/e2e/main_test.go
story "module markdown" 'backend vuln' apps/backend/modules/finance/README.md
story "readme of an app or package" '' apps/backend/README.md apps/frontend/web/README.md packages/ui/README.md infra/README.md
story "design rules a UI test reads" 'web' DESIGN.md
story "permission table an access test reads" 'backend vuln' docs/specs/0005-roles-and-permissions.md
story "import template a Go test reads" 'backend vuln' docs/onboarding/templates/murid.csv
story "school levels a TypeScript test reads" 'backend web web_all api vuln' apps/backend/modules/org/internal/domain/level.go
story "Go kernel, whose contract changes reach the web as openapi.yaml" 'backend api vuln' apps/backend/kernel/value/clock.go
story "Go engine" 'backend api vuln' apps/backend/engines/ledger/post.go
story "backend project metadata" 'backend vuln' apps/backend/project.json
story "OpenAPI contract" 'backend web web_all api openapi vuln' apps/backend/modules/finance/openapi.yaml
story "OpenAPI rules" 'backend openapi vuln' tools/openapi/ruleset.yaml
story "modcheck tool" 'backend vuln' tools/modcheck/check.go
story "Go linter config" 'backend vuln' .golangci.yml
story "Go dependencies" 'backend image sqlc api openapi vuln' go.sum
story "nested Go dependencies" 'backend vuln' tools/future/go.sum
story "SQL query" 'backend sqlc vuln' apps/backend/modules/finance/internal/adapters/postgres/queries.sql
story "sqlc config" 'backend sqlc vuln' apps/backend/sqlc.yaml
story "checked-in sqlc output" 'backend sqlc api vuln' apps/backend/modules/finance/internal/adapters/postgres/db_gen.go
story "Dockerfile" 'backend image dockerfile vuln' apps/backend/Dockerfile
story "Docker context" 'backend image dockerfile vuln' apps/backend/Dockerfile.dockerignore
story "root Docker context" 'image dockerfile' .dockerignore
story "Trivy config" 'image' trivy.yaml
story "Trivy ignore rules" 'image' .trivyignore
story "hadolint config" 'image dockerfile' .hadolint.yaml
story "NUL-delimited filename" 'web' $'apps/frontend/web/src/hello\nworld.ts'
story "multiple inputs" 'backend infra web api vuln' README.md infra/main.tf apps/backend/cmd/api/main.go packages/ui/src/a.ts
for shared in .github/workflows/ci.yml .github/actions/setup/action.yml \
  .github/scripts/changes.sh .tool-versions .nvmrc; do
  story "$shared selects everything" "$all" "$shared"
done

check "stacked story" pull_request feat/base 1 web apps/frontend/web/src/main.tsx
check "staging full tree" pull_request staging 2 "$tree" README.md
check "staging preserves image and Go scans" pull_request staging 2 "$heavy" apps/backend/cmd/api/main.go
check "staging preserves global web selection" pull_request staging 2 'backend infra web web_all workflow dockerfile sqlc api openapi' pnpm-lock.yaml
check "staging shared input" pull_request staging 2 "$all" .github/workflows/ci.yml
check "merge into develop" push develop 1 web apps/frontend/web/src/main.tsx
check "main full gate" pull_request main 3 "$heavy" README.md
check "weekly full gate" schedule '' 3 "$heavy"
check "manual full gate" workflow_dispatch '' 3 "$heavy"

if ./changes.sh pull_request '' </dev/null 2>/dev/null || ./changes.sh push '' </dev/null 2>/dev/null; then
  echo "FAIL invalid event or missing base"
  fail=1
fi

[ "$fail" = 0 ] && echo "changes.sh: all cases pass"
exit "$fail"

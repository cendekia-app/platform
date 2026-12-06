#!/usr/bin/env bash
# Table test for changes.sh: each case is the changed paths and the exact output expected.
set -euo pipefail
cd "$(dirname "$0")"

fail=0
check() {
  local name="$1" paths="$2" want="$3" got
  got="$(printf '%b' "$paths" | ./changes.sh | tr '\n' ' ')"
  if [ "$got" != "$want " ]; then
    echo "FAIL $name: got '$got', want '$want '"
    fail=1
  fi
}

none='backend=false image=false infra=false full=false'
check "docs only" 'README.md\ndocs/specs/0001-student-savings.md\n' "$none"
check "nothing" '' "$none"
check "frontend only" 'apps/frontend/web/src/main.tsx\npackages/ui/src/components/button.tsx\n' "$none"
check "backend module" 'apps/backend/modules/finance/internal/savings/service.go\n' \
  'backend=true image=false infra=false full=false'
check "openapi contract" 'apps/backend/modules/finance/openapi.yaml\n' 'backend=true image=false infra=false full=false'
check "modcheck tool" 'tools/modcheck/check.go\n' 'backend=true image=false infra=false full=false'
check "go dependencies" 'go.sum\n' 'backend=true image=true infra=false full=false'
check "dockerfile" 'apps/backend/Dockerfile\n' 'backend=true image=true infra=false full=false'
check "infra" 'infra/main.tf\n' 'backend=false image=false infra=true full=false'
check "ci workflow" '.github/workflows/ci.yml\n' 'backend=true image=true infra=true full=true'
check "setup action" '.github/actions/setup/action.yml\n' 'backend=true image=true infra=true full=true'
check "tool versions" '.tool-versions\n' 'backend=true image=true infra=true full=true'
check "other workflow" '.github/workflows/labels.yml\n' "$none"
check "mixed" 'docs/README.md\ninfra/x.tf\napps/backend/main.go\n' 'backend=true image=false infra=true full=false'

[ "$fail" = 0 ] && echo "changes.sh: all cases pass"
exit "$fail"

#!/usr/bin/env bash
# Reads changed paths on stdin, one per line, and prints the CI areas they touch as key=value lines for
# $GITHUB_OUTPUT. The web projects are not listed here: `nx affected` selects them from the same diff.
# A change to CI itself or to the tool versions selects every area, so a shared input can never skip a check.
set -euo pipefail

backend=false image=false infra=false full=false
while IFS= read -r path; do
  case "$path" in
    .github/workflows/ci.yml | .github/actions/* | .github/scripts/* | .tool-versions | .nvmrc) full=true ;;
    apps/backend/Dockerfile | apps/backend/Dockerfile.dockerignore | go.mod | go.sum)
      backend=true image=true
      ;;
    apps/backend/* | tools/modcheck/* | tools/openapi/* | .golangci.yml) backend=true ;;
    infra/*) infra=true ;;
  esac
done

if [ "$full" = true ]; then backend=true image=true infra=true; fi
printf 'backend=%s\nimage=%s\ninfra=%s\nfull=%s\n' "$backend" "$image" "$infra" "$full"

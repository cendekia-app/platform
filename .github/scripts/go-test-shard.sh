#!/usr/bin/env bash
# Run one shard of the backend tests: go-test-shard.sh <shard> <shards> [go test flags...]
#
# Two packages hold most of the run time, so their tests are dealt out by name; every other package goes whole to one
# shard. The names come from the test files and not from a list, so a new test always lands in exactly one shard.
# With LIST=1 the script prints what it would run, one item a line, and runs nothing.
set -euo pipefail

shard="${1:?shard}" shards="${2:?number of shards}"
shift 2
if ! [[ "$shard" =~ ^[0-9]+$ && "$shards" =~ ^[0-9]+$ ]] || ((shard < 1 || shard > shards)); then
  echo "Expected a shard from 1 to $shards, got $shard" >&2
  exit 2
fi
cd "$(dirname "$0")/../.."

tags=integration,e2e
split=(apps/backend/tests/integration apps/backend/modules/finance/internal/adapters/postgres)

# Every shards-th line, starting at this shard's own.
deal() { awk -v shard="$shard" -v shards="$shards" 'NR % shards == shard % shards'; }

mapfile -t tests < <(
  find "${split[@]}" -maxdepth 1 -name '*_test.go' -exec \
    sed -nE 's/^func ((Test|Example|Fuzz)[A-Za-z0-9_]*)\(.*/\1/p' {} + | grep -vx TestMain | LC_ALL=C sort -u | deal
)
packages="$(go list -tags="$tags" ./...)"
mapfile -t whole < <(
  grep -vE "/($(IFS='|'; echo "${split[*]}"))\$" <<< "$packages" | LC_ALL=C sort | deal
)
((${#tests[@]} && ${#whole[@]})) || { echo "Shard $shard of $shards has no tests to run" >&2; exit 1; }

if [ "${LIST:-}" = 1 ]; then
  printf '%s\n' "${tests[@]}" "${whole[@]}"
  exit 0
fi

echo "Shard $shard of $shards: ${#tests[@]} tests of the split packages, ${#whole[@]} whole packages"
status=0
go test -race -timeout=20m -tags="$tags" "$@" -run "^($(IFS='|'; echo "${tests[*]}"))\$" "${split[@]/#/./}" || status=$?
go test -race -timeout=20m -tags="$tags" "$@" "${whole[@]}" || status=$?
exit "$status"

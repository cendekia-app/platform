#!/usr/bin/env bash
# The shards together run every backend test exactly once.
set -euo pipefail
cd "$(dirname "$0")/../.."

shards="${1:?number of shards}"
script=.github/scripts/go-test-shard.sh
all="$(for ((i = 1; i <= shards; i++)); do LIST=1 "$script" "$i" "$shards"; done | LC_ALL=C sort)"
one="$(LIST=1 "$script" 1 1 | LC_ALL=C sort)"
diff <(echo "$one") <(echo "$all") || { echo "FAIL the $shards shards do not add up to the whole"; exit 1; }

# What the whole must hold, counted without the script.
packages="$(go list -tags=integration,e2e ./... | wc -l)"
names="$(grep -hE '^func (Test|Example|Fuzz)' apps/backend/tests/integration/*_test.go \
  apps/backend/modules/finance/internal/adapters/postgres/*_test.go | grep -v '^func TestMain(' |
  sed 's/^func //; s/(.*//' | sort -u | wc -l)"
got="$(wc -l <<< "$one")"
((got == packages - 2 + names)) || { echo "FAIL $got items, want $((packages - 2)) packages and $names tests"; exit 1; }
if "$script" 0 "$shards" 2> /dev/null; then echo "FAIL shard 0 was accepted"; exit 1; fi
echo "$shards shards: $names tests and $((packages - 2)) packages, each once"

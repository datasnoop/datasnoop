#!/usr/bin/env bash
set -euo pipefail

script="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/result.sh"
failures=0

# expect <pass|fail> <line>...
expect() {
  local want="$1" got=fail
  shift
  if printf '%s\n' "$@" | bash "$script" >/dev/null 2>&1; then got=pass; fi
  if [[ "$got" != "$want" ]]; then
    echo "FAIL [$*]: got $got, want $want" >&2
    failures=$((failures + 1))
  fi
}

expect pass "changes success" "go success go=true" "lounge skipped lounge=false"
expect pass "changes success" "design success design=false figma=true"
expect pass "changes success" "design skipped design=false figma=false"
expect fail "changes success" "go failure go=true"
expect fail "changes success" "go cancelled go=true"
expect fail "changes success" "go skipped go=true"
expect fail "changes success" "design skipped design=true figma=false"
expect fail "changes failure" "go skipped go="
expect fail "changes success" "go skipped go="
expect fail "changes success" "design skipped design=false figma="
expect fail "changes cancelled"
expect fail "changes skipped"
expect fail "changes"
expect fail ""

if [[ "$failures" -ne 0 ]]; then
  echo "$failures aggregate result checks failed" >&2
  exit 1
fi
echo "aggregate result checks passed"

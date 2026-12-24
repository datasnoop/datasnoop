#!/usr/bin/env bash
set -euo pipefail

compiler="$(go env CC)"
race=()
if command -v "${compiler%% *}" >/dev/null 2>&1; then
  race=(-race)
  export CGO_ENABLED=1
elif [[ "${CI:-}" == "true" ]]; then
  echo "missing prerequisite: the race detector needs the C compiler '$compiler', which is not installed" >&2
  exit 1
else
  echo "warning: C compiler '$compiler' not found; running Go tests without the race detector" >&2
fi

# Database suites run only through verify-persistence.sh, each against its own fresh database.
unset DATASNOOP_TEST_DATABASE_URL
go test "${race[@]}" ./apps/api/... ./sdk/go/...

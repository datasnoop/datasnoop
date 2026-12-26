#!/usr/bin/env bash
set -euo pipefail

# A project name and port of its own let this run beside the other database
# checks and in several worktrees at once.
project="datasnoop-e2e-$$"
export DATASNOOP_DATABASE_PORT=0
work_directory="$(mktemp -d)"

compose() { docker compose -p "$project" -f infra/postgres/compose.yaml "$@"; }
cleanup() {
  compose down --volumes --remove-orphans
  rm -rf "$work_directory"
}
trap cleanup EXIT
compose up --wait

address="$(compose port database 5432)"
export DATASNOOP_TEST_DATABASE_URL="postgres://datasnoop:datasnoop@127.0.0.1:${address##*:}/datasnoop_test?sslmode=disable"

go build -o "$work_directory/datasnoop" ./apps/api/cmd/datasnoop
go build -o "$work_directory/demo" ./sdk/go/cmd/single-service-demo
DATASNOOP_E2E_SERVER="$work_directory/datasnoop" DATASNOOP_E2E_DEMO="$work_directory/demo" go test -count=1 -tags e2e ./apps/api/e2e

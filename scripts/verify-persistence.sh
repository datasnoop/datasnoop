#!/usr/bin/env bash
set -euo pipefail

# Runs every test in *_integration_test.go files, package by package, each against a fresh database.

files="$(find apps/api sdk/go -name '*_integration_test.go' | sort)"
if [[ -z "$files" ]]; then
  echo "no *_integration_test.go suites found" >&2
  exit 1
fi
mapfile -t packages < <(xargs -n 1 dirname <<<"$files" | sort -u)

compose_file="infra/postgres/compose.yaml"
cleanup() { docker compose -f "$compose_file" down --volumes --remove-orphans; }
trap cleanup EXIT
cleanup
docker compose -f "$compose_file" up --wait

sql() {
  docker compose -f "$compose_file" exec -T database psql -q -v ON_ERROR_STOP=1 -U datasnoop -d "$1"
}

for index in "${!packages[@]}"; do
  package="${packages[$index]}"
  database="datasnoop_suite_$index"
  echo "== $package"

  tests="$(sed -nE 's/^func (Test[A-Za-z0-9_]*)\(.*/\1/p' "$package"/*_integration_test.go)"
  if [[ -z "$tests" ]]; then
    echo "$package has an integration test file without tests" >&2
    exit 1
  fi

  sql datasnoop_test <<<"CREATE DATABASE $database"
  for migration in apps/api/migrations/*.up.sql; do sql "$database" < "$migration"; done

  # -count=1: a cached result would prove nothing about this database.
  status=0
  output="$(DATASNOOP_TEST_DATABASE_URL="postgres://datasnoop:datasnoop@127.0.0.1:54329/$database?sslmode=disable" \
    go test -count=1 -v -run "^($(paste -sd '|' <<<"$tests"))\$" "./$package" 2>&1)" || status=$?
  echo "$output"
  if [[ "$status" -ne 0 ]]; then exit "$status"; fi

  if grep -Eq '^[[:space:]]*--- SKIP' <<<"$output"; then
    echo "missing prerequisite: $package skipped a database test; it needs DATASNOOP_TEST_DATABASE_URL" >&2
    exit 1
  fi
  while read -r test; do
    if ! grep -q "^--- PASS: $test " <<<"$output"; then
      echo "$package: $test did not run" >&2
      exit 1
    fi
  done <<<"$tests"
done

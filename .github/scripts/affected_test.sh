#!/usr/bin/env bash
set -euo pipefail

scripts="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
all="go database lounge design figma specs"
failures=0

selected() { sed -n 's/=true$//p' | paste -sd ' '; }

check() {
  local name="$1" want="$2" got="$3"
  if [[ "$got" != "$want" ]]; then
    echo "FAIL $name: selected [$got], want [$want]" >&2
    failures=$((failures + 1))
  fi
}

# expect <areas> <path>...: classifies all paths as one change.
expect() {
  local want="$1"
  shift
  check "$*" "$want" "$(printf '%s\n' "$@" | bash "$scripts/affected.sh" | selected)"
}

expect "go database" apps/api/internal/live/sse.go
expect "go database" apps/api/README.md
expect "go database" sdk/go/http.go
expect "go database" go.work
expect "go database" go.work.sum
expect "database" infra/postgres/compose.yaml
expect "lounge" apps/lounge/src/App.tsx
expect "lounge" apps/lounge/README.md
expect "go database" tools/insomnia/datasnoop.yaml
expect "go database" tools/insomnia/proto/VERSION
expect "figma" tools/figma-plugin/src/sync.js
expect "figma" tools/figma-plugin/README.md
expect "design figma" design/tokens/tokens.css
expect "design figma" design/tokens/README.md
expect "design" DESIGN.md
expect "specs" openspec/specs/design-system/spec.md

expect "" docs/roadmap/current.md
expect "" README.md
expect "" AGENTS.md
expect "" design/logo/final/favicon.svg
expect "" .claude/skills/example/SKILL.md
expect "" .agent/workflows/example.md
expect "" .agents/skills/example/SKILL.md
expect "" .gemini/commands/example.toml
expect "" .opencode/commands/example.md
expect "" .github/ISSUE_TEMPLATE/bug_report.yml
expect "" .github/pull_request_template.md
expect "" commitlint.config.mjs

expect "$all" Makefile
expect "$all" scripts/verify-race.sh
expect "$all" .github/workflows/ci.yml
expect "$all" .github/scripts/affected.sh
expect "$all" .gitignore

# Unknown paths, including lookalikes of known ones.
expect "$all" LICENSE
expect "$all" apps/new-app/main.go
expect "$all" design/new/DESIGN.md
expect "$all" tools/README.md
expect "$all" docs
expect "$all" '"docs/quoted\303\251.md"'

expect "database lounge" docs/roadmap/current.md infra/postgres/compose.yaml apps/lounge/index.html
expect "$all" docs/roadmap/current.md LICENSE

check "empty input" "$all" "$(bash "$scripts/affected.sh" </dev/null | selected)"
check "--all" "$all" "$(bash "$scripts/affected.sh" --all | selected)"

# Real diffs: a rename counts for both paths, and commits only on the base branch do not count.
repository="$(mktemp -d)"
cd "$repository"
git init --quiet --initial-branch=main
git config user.name test
git config user.email test@example.invalid
mkdir -p docs apps/lounge
seq 1 50 > apps/lounge/moved.ts
git add .
git commit --quiet --message base
git switch --quiet --create change
git mv apps/lounge/moved.ts docs/moved.md
git commit --quiet --message rename
git switch --quiet main
echo change > Makefile
git add .
git commit --quiet --message "base only"
check "rename" "lounge" "$(bash "$scripts/affected.sh" --diff main change | selected)"
check "no changes" "$all" "$(bash "$scripts/affected.sh" --diff main main | selected)"
if bash "$scripts/affected.sh" --diff missing change >/dev/null 2>&1; then
  echo "FAIL unknown base: expected a non-zero exit" >&2
  failures=$((failures + 1))
fi

if [[ "$failures" -ne 0 ]]; then
  echo "$failures classification checks failed" >&2
  exit 1
fi
echo "classification checks passed"

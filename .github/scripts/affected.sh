#!/usr/bin/env bash
# Prints one "<area>=true|false" line per CI area.
#
#   affected.sh --all                 select every area
#   affected.sh --diff <base> <head>  classify what <head> changed since its merge base with <base>
#   affected.sh < paths               classify changed paths, one per line
#
# A path that no rule below classifies selects every area, and so does an empty list.
set -euo pipefail

areas=(go database lounge design figma specs)
declare -A selected=()

select_areas() {
  local area
  for area in "$@"; do selected[$area]=true; done
}

# The first match wins, so specific rules come before general ones.
classify() {
  case "$1" in
    apps/api/* | sdk/go/*) select_areas go database ;;
    infra/*) select_areas database ;;
    apps/lounge/*) select_areas lounge ;;
    tools/insomnia/*) select_areas go database ;;
    tools/figma-plugin/*) select_areas figma ;;
    design/tokens/*) select_areas design figma ;;
    openspec/*) select_areas specs ;;
    docs/* | design/logo/* | .claude/* | .agent/* | .agents/* | .gemini/* | .opencode/*) ;;
    .github/ISSUE_TEMPLATE/* | .github/pull_request_template.md) ;;
    */*) select_areas "${areas[@]}" ;;
    # Only files at the repository root reach the rules below.
    go.work*) select_areas go database ;;
    DESIGN.md) select_areas design ;;
    *.md | commitlint.config.mjs) ;;
    *) select_areas "${areas[@]}" ;;
  esac
}

case "${1:-}" in
  --all)
    select_areas "${areas[@]}"
    paths=""
    ;;
  --diff)
    # Without rename detection, a moved file is listed under both its old and its new path.
    paths="$(git diff --no-renames --name-only "$2...$3")"
    ;;
  "")
    paths="$(cat)"
    ;;
  *)
    echo "unknown argument: $1" >&2
    exit 2
    ;;
esac

# An empty list yields one empty path, which no rule classifies.
while IFS= read -r path; do
  classify "$path"
done <<<"$paths"

for area in "${areas[@]}"; do
  echo "$area=${selected[$area]:-false}"
done

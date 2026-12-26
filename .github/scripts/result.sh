#!/usr/bin/env bash
# Decides the aggregate CI result from lines of "<job> <job result> [<area>=<selected>...]" on stdin.
#
# A job without areas must succeed. A job with areas must succeed when any of them is selected and must
# be skipped otherwise. A selection that is neither true nor false fails, so a lost output cannot pass.
set -euo pipefail

failed=0
seen=0
while read -r job result selections; do
  if [[ -z "$job" ]]; then continue; fi
  seen=1
  want=success
  if [[ -n "$selections" ]]; then
    want=skipped
    for selection in $selections; do
      case "$selection" in
        ?*=true) want=success ;;
        ?*=false) ;;
        *)
          echo "$job: invalid selection '$selection'" >&2
          failed=1
          ;;
      esac
    done
  fi
  if [[ "$result" == "$want" ]]; then
    echo "$job: $result"
  else
    echo "$job: got '$result', want '$want'" >&2
    failed=1
  fi
done

if [[ "$seen" -eq 0 ]]; then
  echo "no job results given" >&2
  exit 1
fi
exit "$failed"

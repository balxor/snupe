#!/usr/bin/env bash
# Unit tests for every Go module under pkg/ and services/, with the race
# detector and a per-package coverage floor (docs/08-engineering/definition-of-done.md).
#   scripts/unit-test.sh            # all modules
#   COVERAGE_MIN=80 scripts/unit-test.sh pkg/natsx
# Packages under cmd/ (wiring only) are exempt from the floor. Tests that need
# the local stack skip themselves when its variables are not set.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
MIN="${COVERAGE_MIN:-80}"

if [ $# -gt 0 ]; then
  MODULES=("$@")
else
  MODULES=()
  for f in "$ROOT"/pkg/*/go.mod "$ROOT"/services/*/go.mod; do
    [ -f "$f" ] && MODULES+=("$(dirname "${f#"$ROOT"/}")")
  done
fi
if [ ${#MODULES[@]} -eq 0 ]; then
  echo "no Go modules"
  exit 0
fi

low=()
for m in "${MODULES[@]}"; do
  echo "== $m"
  out="$(cd "$ROOT/$m" && go test -race -count=1 -cover ./... 2>&1)" || { echo "$out"; exit 1; }
  echo "$out"
  while read -r pkg pct; do
    case "$pkg" in */cmd/*) continue ;; esac
    awk -v p="$pct" -v m="$MIN" 'BEGIN { exit !(p + 0 < m + 0) }' && low+=("$pkg $pct%")
  done < <(echo "$out" | awk '/^ok/ && /coverage:/ { for (i = 1; i <= NF; i++) if ($i == "coverage:") { sub("%", "", $(i+1)); print $2, $(i+1) } }')
done

if [ ${#low[@]} -gt 0 ]; then
  echo "coverage below ${MIN}%:"
  printf '  %s\n' "${low[@]}"
  exit 1
fi
echo "unit tests passed, coverage at least ${MIN}% per package"

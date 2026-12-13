#!/usr/bin/env bash
# Compare findings of one rule (or all rules) between the current rules and the
# last release on the regression corpus. See .agents/skills/write-opengrep-rule.
#
# Usage: scripts/rules-regression.sh <rule-id|all> [corpus-dir]
#   corpus-dir defaults to tests/corpus (one cloned repository per subdirectory)
# Output: counts of added and removed findings per rule; exit 1 if a rule adds
# more than RULES_REGRESSION_MAX (default 20) findings.
set -euo pipefail

usage() { sed -n '2,9p' "$0" | sed 's/^# \{0,1\}//'; }
[ $# -ge 1 ] || { usage; exit 2; }

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
RULE="$1"; CORPUS="${2:-$ROOT/tests/corpus}"; MAX="${RULES_REGRESSION_MAX:-20}"
OG="$ROOT/bin/opengrep"
[ -x "$OG" ] || { echo "opengrep missing; run: make bootstrap"; exit 2; }
[ -d "$CORPUS" ] && [ -n "$(ls -A "$CORPUS" 2>/dev/null)" ] || { echo "corpus not found or empty: $CORPUS"; exit 2; }
BASE_REF="$(git -C "$ROOT" describe --tags --abbrev=0 --match 'rules-v*' 2>/dev/null || echo origin/main)"

WORK="$(mktemp -d)"; trap 'rm -rf "$WORK"' EXIT
git -C "$ROOT" worktree add -q "$WORK/base" "$BASE_REF"
run() { # rules-dir out
  local cfg="$1/rules"; [ "$RULE" = all ] || cfg="$(grep -rl "id: $RULE\$" "$1/rules" | head -1)"
  [ -n "$cfg" ] && [ -e "$cfg" ] || { echo '{"results":[]}' > "$2"; return; }
  "$OG" scan --config "$cfg" --json --quiet -o "$2" "$CORPUS" || true
}
run "$WORK/base" "$WORK/old.json"; run "$ROOT" "$WORK/new.json"
git -C "$ROOT" worktree remove --force "$WORK/base"

key='.results[] | "\(.check_id)|\(.path)|\(.start.line)"'
jq -r "$key" "$WORK/old.json" | sort -u > "$WORK/old"
jq -r "$key" "$WORK/new.json" | sort -u > "$WORK/new"
comm -13 "$WORK/old" "$WORK/new" > "$WORK/added"
comm -23 "$WORK/old" "$WORK/new" > "$WORK/removed"

echo "base: $BASE_REF"
printf "%-60s %8s %8s\n" rule added removed
cut -d'|' -f1 "$WORK/added" "$WORK/removed" | sort -u | while read -r r; do
  printf "%-60s %8s %8s\n" "$r" "$(grep -c "^$r|" "$WORK/added" || true)" "$(grep -c "^$r|" "$WORK/removed" || true)"
done
OVER=$(cut -d'|' -f1 "$WORK/added" | sort | uniq -c | awk -v m="$MAX" '$1>m {print $2}')
[ -z "$OVER" ] || { echo "rules over $MAX added findings, second reviewer required:"; echo "$OVER"; exit 1; }

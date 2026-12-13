#!/usr/bin/env bash
# Validate contracts. With no arguments: specs/api/openapi.yaml,
# specs/events/asyncapi.yaml and every specs/llm/*.schema.json.
# With arguments: validate only the given files (type taken from name/content).
# Exit code is non-zero if any file is invalid.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
NB="$ROOT/bin/node/node_modules/.bin"
[ -x "$NB/redocly" ] || { echo "contract tools missing; run: make bootstrap"; exit 2; }
cd "$ROOT"

if [ $# -eq 0 ]; then
  set -- specs/api/openapi.yaml specs/events/asyncapi.yaml specs/llm/*.schema.json
fi

FAIL=0
for f in "$@"; do
  [ -f "$f" ] || { echo "FAIL  $f (not found)"; FAIL=1; continue; }
  if [[ "$f" == *.schema.json ]]; then
    cmd=("$NB/ajv" compile --spec=draft2020 -c ajv-formats --strict=false -s "$f")
  elif grep -q '^asyncapi:' "$f"; then
    cmd=("$NB/asyncapi" validate "$f" --fail-severity=error)
  elif grep -q '^openapi:' "$f"; then
    cmd=("$NB/redocly" lint "$f" --format=stylish)
  else
    echo "FAIL  $f (unknown contract type)"; FAIL=1; continue
  fi
  if out="$(ASYNCAPI_TELEMETRY=false REDOCLY_TELEMETRY=off "${cmd[@]}" 2>&1)"; then
    echo "ok    $f"
  else
    echo "FAIL  $f"; echo "$out" | tail -20 | sed 's/^/      /'; FAIL=1
  fi
done
exit $FAIL

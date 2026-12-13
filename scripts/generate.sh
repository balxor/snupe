#!/usr/bin/env bash
# Generate code from specs for every service that has a generator config:
#   services/<name>/oapi-codegen.yaml  -> bin/oapi-codegen -config ... specs/api/openapi.yaml
#   services/<name>/sqlc.yaml          -> bin/sqlc generate
# No-op when no service has a config.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

n=0
for cfg in services/*/oapi-codegen.yaml; do
  [ -e "$cfg" ] || continue
  d="$(dirname "$cfg")"; echo "oapi-codegen  $d"
  (cd "$d" && "$ROOT/bin/oapi-codegen" -config oapi-codegen.yaml "$ROOT/specs/api/openapi.yaml"); n=$((n+1))
done
for cfg in services/*/sqlc.yaml; do
  [ -e "$cfg" ] || continue
  d="$(dirname "$cfg")"; echo "sqlc          $d"
  (cd "$d" && "$ROOT/bin/sqlc" generate); n=$((n+1))
done
[ $n -gt 0 ] || echo "no generator configs found, nothing to generate"

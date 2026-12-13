#!/usr/bin/env bash
# Run integration tests (Go packages under tests/integration, tests/isolation and
# per-service tests tagged `integration`). Requires `make dev-up` for most tests.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

PKGS=()
for d in tests/integration tests/isolation; do
  [ -d "$d" ] && find "$d" -name '*_test.go' -print -quit | grep -q . && PKGS+=("./$d/...")
done
SVC_TAGGED=$(grep -rl --include='*_test.go' '^//go:build integration' services 2>/dev/null || true)

if [ ${#PKGS[@]} -eq 0 ] && [ -z "$SVC_TAGGED" ]; then
  echo "no integration tests"
  exit 0
fi
[ ${#PKGS[@]} -gt 0 ] && go test -count=1 -race "${PKGS[@]}"
for s in services/*/; do
  grep -rlq --include='*_test.go' '^//go:build integration' "$s" 2>/dev/null && (cd "$s" && go test -count=1 -race -tags=integration ./...)
done
echo "integration tests passed"

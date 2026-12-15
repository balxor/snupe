#!/usr/bin/env bash
# Acceptance tests for T-1.1.01 (repo scaffold and verify scripts).
# Run after `make bootstrap`. Exit code 0 when all checks pass.
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"
PASS=0; FAIL=0
check() { local name="$1"; shift; if "$@" >/tmp/snupe-test.out 2>&1; then echo "PASS  $name"; PASS=$((PASS+1)); else echo "FAIL  $name"; tail -5 /tmp/snupe-test.out | sed 's/^/      /'; FAIL=$((FAIL+1)); fi; }
fails() { ! "$@"; }

# AC1: tools present at pinned versions (Opengrep may be skipped on restricted networks)
for t in golangci-lint gitleaks goose oapi-codegen sqlc trivy; do
  check "AC1 $t installed" test -x "bin/$t" -o -x "bin/$t.exe"
done
check "AC1 golangci-lint version" bash -c "bin/golangci-lint version 2>&1 | grep -q \"\${GOLANGCI_VERSION#v}\""
check "AC1 contract tools installed" test -x bin/node/node_modules/.bin/redocly

# AC2: second run installs nothing
check "AC2 bootstrap idempotent" bash -c "make -s bootstrap BOOTSTRAP_SKIP='${BOOTSTRAP_SKIP:-}' | grep -v '^ok \|^skip \|^bootstrap complete' | grep -q . && exit 1 || exit 0"

# AC3: contract tests pass on specs, fail on broken fixtures
check "AC3 specs valid" ./scripts/contract-test.sh
check "AC3 broken openapi rejected" fails ./scripts/contract-test.sh tests/fixtures/specs/broken-openapi.yaml
check "AC3 broken asyncapi rejected" fails ./scripts/contract-test.sh tests/fixtures/specs/broken-asyncapi.yaml
check "AC3 broken json schema rejected" fails ./scripts/contract-test.sh tests/fixtures/specs/broken.schema.json

# AC4
# Run a copy of the script in an empty tree: the repository now has tests.
check "AC4 integration-test with none" bash -c 'd=$(mktemp -d) && mkdir -p "$d/scripts" && cp scripts/integration-test.sh "$d/scripts/" && "$d/scripts/integration-test.sh" | grep -q "no integration tests"; r=$?; rm -rf "$d"; exit $r'

# AC5
check "AC5 rules-regression usage" bash -c "./scripts/rules-regression.sh; test \$? -eq 2"
check "AC5 rules-regression prints usage" bash -c "./scripts/rules-regression.sh 2>&1 | grep -q 'Usage:'"

# AC6
check "AC6 make generate no-op" bash -c "make -s generate | grep -q 'nothing to generate'"

# AC7
check "AC7 make help lists targets" bash -c "make -s help | grep -q bootstrap && make -s help | grep -q task-verify && make -s help | grep -q generate"

# AC8
check "AC8 mcp configs in sync" ./scripts/check-mcp-sync.sh
check "AC8 mcp drift detected" fails ./scripts/check-mcp-sync.sh tests/fixtures/mcp/a.json tests/fixtures/mcp/b.json

echo "passed: $PASS, failed: $FAIL"
[ $FAIL -eq 0 ]

#!/usr/bin/env bash
# Runs the "Verify" command block from a task file plus common gates.
set -euo pipefail

ID="$1"
FILE=$(ls tasks/phase-*/"${ID}"-*.md 2>/dev/null | head -n1 || true)
if [[ -z "${FILE}" ]]; then
  echo "task file for ${ID} not found"; exit 2
fi

echo "== task: ${FILE}"

# 1. Allowed paths check against merge base with main
ALLOWED=$(awk '/^- Allowed paths:/{sub(/^- Allowed paths: */,""); print}' "${FILE}" | tr ',' '\n' | sed 's/^ *//; s/`//g')
BASE=$(git merge-base HEAD origin/main 2>/dev/null || git rev-list --max-parents=0 HEAD)
CHANGED=$(git diff --name-only "${BASE}"...HEAD)
FAIL=0
for f in ${CHANGED}; do
  case "$f" in tasks/*|progress/*) continue;; esac
  ok=0
  for pat in ${ALLOWED}; do
    # shellcheck disable=SC2053
    [[ "$f" == ${pat} ]] && ok=1 && break
  done
  if [[ $ok -eq 0 ]]; then echo "outside allowed paths: $f"; FAIL=1; fi
done
[[ $FAIL -eq 0 ]] || exit 3

# 2. Task-specific verify block (first fenced block after "## Verify")
CMD=$(awk '/^## Verify/{f=1;next} f&&/^```/{c++; if(c==2) exit; next} f&&c==1{print}' "${FILE}")
echo "== verify block:"; echo "${CMD}"
bash -euo pipefail -c "${CMD}"

# 3. Common gates
make lint
make scan-self
echo "== ${ID}: verify passed"

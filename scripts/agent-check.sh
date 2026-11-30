#!/usr/bin/env bash
# Report differences between the pinned DSH plugins and the installed profile.
# Exit 0 when in sync, 1 when not.
set -euo pipefail

LOCK=".dsh/profile/plugins.lock.json"
PATCH=".dsh/profile/cordis.patch.yml"
DSH_HOME="${DSH_HOME:-$HOME/.dsh}"
PROFILE=$(jq -r .profile "$LOCK")
PROFILE_DIR="$DSH_HOME/profiles/$PROFILE"
PJ="$PROFILE_DIR/package.json"
FAIL=0

if [[ ! -f "$PJ" ]]; then
  echo "profile '$PROFILE' not found at $PROFILE_DIR; run: make agent-setup"
  exit 1
fi

while read -r pkg ver; do
  have=$(jq -r --arg p "$pkg" '.dependencies[$p] // ""' "$PJ" | sed 's/^[\^~]//')
  if [[ "$have" != "$ver" ]]; then
    echo "mismatch $pkg: want $ver, have ${have:-none}"; FAIL=1
  fi
done < <(jq -r '.plugins[] | "\(.package) \(.version)"' "$LOCK")

# Plugins installed in the profile but not in the lock file (besides DSH core bundles)
while read -r pkg; do
  case "$pkg" in @deepseek-ai/*) continue;; esac
  if ! jq -e --arg p "$pkg" '.plugins[] | select(.package == $p)' "$LOCK" >/dev/null; then
    echo "extra    $pkg is installed but not in $LOCK"; FAIL=1
  fi
done < <(jq -r '.dependencies // {} | keys[]' "$PJ")

cmp -s "$PATCH" "$PROFILE_DIR/cordis.patch.yml" || { echo "patch    $PROFILE_DIR/cordis.patch.yml differs from $PATCH"; FAIL=1; }
[[ -f .dsh/.env ]] || { echo "env      .dsh/.env missing"; FAIL=1; }

[[ $FAIL -eq 0 ]] && echo "agent profile '$PROFILE' in sync"
exit $FAIL

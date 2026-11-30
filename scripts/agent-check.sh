#!/usr/bin/env bash
# Report differences between the pinned DSH plugins and the installed profile.
# Read-only. Exit 0 when in sync, 1 when not. Runs on Linux, macOS and Windows (Git Bash).
set -euo pipefail

LOCK=".dsh/profile/plugins.lock.json"
PATCH=".dsh/profile/cordis.patch.yml"
FAIL=0

[[ -f .dsh/.env ]] || { echo "env      .dsh/.env missing; run: make agent-setup"; FAIL=1; }

# shellcheck source=lib/dsh-env.sh
source "$(dirname "$0")/lib/dsh-env.sh"

PROFILE_DIR="$DSH_HOME/profiles/$DSH_PROFILE"
PJ="$PROFILE_DIR/package.json"

if [[ ! -f "$PJ" ]]; then
  echo "profile '$DSH_PROFILE' not found at $PROFILE_DIR; run: make agent-setup"
  exit 1
fi

while read -r pkg ver; do
  have=$(jq -r --arg p "$pkg" '.dependencies[$p] // ""' "$PJ" | tr -d '\r' | sed 's/^[\^~]//')
  if [[ "$have" != "$ver" ]]; then
    echo "mismatch $pkg: want $ver, have ${have:-none}"; FAIL=1
  fi
done < <(jq -r '.plugins[] | "\(.package) \(.version)"' "$LOCK" | tr -d '\r')

while read -r pkg; do
  case "$pkg" in @deepseek-ai/*) continue;; esac
  if ! jq -e --arg p "$pkg" '.plugins[] | select(.package == $p)' "$LOCK" >/dev/null; then
    echo "extra    $pkg is installed but not in $LOCK"; FAIL=1
  fi
done < <(jq -r '.dependencies // {} | keys[]' "$PJ" | tr -d '\r')

# The desktop profile patch is managed in the app; only compare for CLI-managed profiles.
if [[ "$DSH_PROFILE" != "desktop" ]]; then
  cmp -s "$PATCH" "$PROFILE_DIR/cordis.patch.yml" || { echo "patch    $PROFILE_DIR/cordis.patch.yml differs from $PATCH"; FAIL=1; }
fi

[[ $FAIL -eq 0 ]] && echo "agent profile '$DSH_PROFILE' in sync"
exit $FAIL

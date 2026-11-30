#!/usr/bin/env bash
# Install the DeepSeek Harness plugins pinned in .dsh/profile/plugins.lock.json
# into a dedicated profile and copy the profile patch layer. Idempotent.
set -euo pipefail

LOCK=".dsh/profile/plugins.lock.json"
PATCH=".dsh/profile/cordis.patch.yml"
DSH_HOME="${DSH_HOME:-$HOME/.dsh}"   # [VERIFY] default DSH_HOME location per OS

command -v jq >/dev/null || { echo "jq is required"; exit 2; }

PROFILE=$(jq -r .profile "$LOCK")
CLI_PKG=$(jq -r .dsh_cli "$LOCK")
if command -v dsh >/dev/null; then DSH=(dsh); else DSH=(npx -y "$CLI_PKG"); fi

PROFILE_DIR="$DSH_HOME/profiles/$PROFILE"
installed_version() {
  local pkg="$1" pj="$PROFILE_DIR/package.json"
  [[ -f "$pj" ]] || { echo ""; return; }
  jq -r --arg p "$pkg" '.dependencies[$p] // ""' "$pj" | sed 's/^[\^~]//'
}

jq -c '.plugins[]' "$LOCK" | while read -r row; do
  pkg=$(jq -r .package <<<"$row")
  ver=$(jq -r .version <<<"$row")
  have=$(installed_version "$pkg")
  if [[ "$have" == "$ver" ]]; then
    echo "ok       $pkg@$ver"
  else
    echo "install  $pkg@$ver (have: ${have:-none})"
    "${DSH[@]}" plugin --profile "$PROFILE" add --save-exact "$pkg@$ver"
  fi
done

mkdir -p "$PROFILE_DIR"
if ! cmp -s "$PATCH" "$PROFILE_DIR/cordis.patch.yml" 2>/dev/null; then
  cp "$PATCH" "$PROFILE_DIR/cordis.patch.yml"
  echo "patch    copied to $PROFILE_DIR/cordis.patch.yml"
fi

if [[ ! -f .dsh/.env ]]; then
  cp .dsh/.env.example .dsh/.env
  echo "env      created .dsh/.env; fill in GITHUB_TOKEN"
fi

echo "done. In DeepSeek Harness Desktop, switch the work profile to '$PROFILE' before opening a session."

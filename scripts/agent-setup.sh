#!/usr/bin/env bash
# Install the DeepSeek Harness plugins pinned in .dsh/profile/plugins.lock.json
# into the resolved DSH profile and copy the profile patch layer. Idempotent.
# Runs on Linux, macOS and Windows (Git Bash).
set -euo pipefail

command -v jq >/dev/null || { echo "jq is required (Windows: winget install jqlang.jq)"; exit 2; }

LOCK=".dsh/profile/plugins.lock.json"
PATCH=".dsh/profile/cordis.patch.yml"

if [[ ! -f .dsh/.env ]]; then
  cp .dsh/.env.example .dsh/.env
  echo "env      created .dsh/.env; fill in GITHUB_TOKEN (and DSH_HOME / DSH_PROFILE if needed)"
fi

# shellcheck source=lib/dsh-env.sh
source "$(dirname "$0")/lib/dsh-env.sh"

PROFILE_DIR="$DSH_HOME/profiles/$DSH_PROFILE"

# The Desktop app owns profiles/desktop exclusively; the CLI cannot change it.
if [[ "$DSH_PROFILE" == "desktop" ]]; then
  echo
  echo "Profile 'desktop' is managed by DeepSeek Harness Desktop and cannot be changed from the CLI."
  echo "Install these plugins from the Desktop plugin marketplace, at exactly these versions:"
  jq -r '.plugins[] | "  - \(.package)@\(.version)   (\(.purpose))"' "$LOCK"
  echo "Then add the rows of $PATCH through the Desktop plugin configuration."
  echo "Run 'make agent-check' afterwards."
  exit 0
fi

CLI_PKG=$(jq -r .dsh_cli "$LOCK")
if command -v dsh >/dev/null; then DSH=(dsh); else DSH=(npx -y "$CLI_PKG"); fi

installed_version() {
  local pkg="$1" pj="$PROFILE_DIR/package.json"
  [[ -f "$pj" ]] || { echo ""; return; }
  jq -r --arg p "$pkg" '.dependencies[$p] // ""' "$pj" | tr -d '\r' | sed 's/^[\^~]//'
}

while read -r row; do
  pkg=$(jq -r .package <<<"$row")
  ver=$(jq -r .version <<<"$row")
  have=$(installed_version "$pkg")
  if [[ "$have" == "$ver" ]]; then
    echo "ok       $pkg@$ver"
  else
    echo "install  $pkg@$ver (have: ${have:-none})"
    "${DSH[@]}" plugin --profile "$DSH_PROFILE" add --save-exact "$pkg@$ver"
  fi
done < <(jq -c '.plugins[]' "$LOCK" | tr -d '\r')

mkdir -p "$PROFILE_DIR"
if ! cmp -s "$PATCH" "$PROFILE_DIR/cordis.patch.yml" 2>/dev/null; then
  cp "$PATCH" "$PROFILE_DIR/cordis.patch.yml"
  echo "patch    copied to $PROFILE_DIR/cordis.patch.yml"
fi

echo "done. In DeepSeek Harness Desktop, open profile '$DSH_PROFILE' before starting a session."

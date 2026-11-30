#!/usr/bin/env bash
# Resolve DSH_HOME and DSH_PROFILE for agent-setup.sh and agent-check.sh.
# Sourced, not executed. Sets: DSH_HOME, DSH_HOME_SOURCE, DSH_PROFILE, DSH_PROFILE_SOURCE, OS_KIND.
#
# DSH_HOME precedence (highest first), matching DSH's own resolver ($DSH_HOME, then ~/.dsh):
#   1. DSH_HOME from the environment or make argument (make agent-setup DSH_HOME=...)
#   2. DSH_HOME in .dsh/.env (per machine, git-ignored)
#   3. OS default: %USERPROFILE%\.dsh on Windows, ~/.dsh elsewhere
# DSH_PROFILE precedence: environment, .dsh/.env, "profile" in .dsh/profile/plugins.lock.json

case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*) OS_KIND=windows ;;
  Darwin*)              OS_KIND=macos ;;
  *)                    OS_KIND=linux ;;
esac

read_env_file() {
  # read_env_file KEY -> value from .dsh/.env, empty if absent
  local key="$1" file=".dsh/.env"
  [[ -f "$file" ]] || return 0
  sed -n -E "s/^[[:space:]]*${key}[[:space:]]*=[[:space:]]*\"?([^\"]*)\"?[[:space:]]*$/\1/p" "$file" | tr -d '\r' | tail -n1
}

to_posix_path() {
  # Convert C:\Users\me\.dsh or C:/Users/me/.dsh to /c/Users/me/.dsh in Git Bash
  local p="$1"
  if [[ "$OS_KIND" == windows ]] && command -v cygpath >/dev/null; then cygpath -u "$p"; else echo "$p"; fi
}

if [[ -n "${DSH_HOME:-}" ]]; then
  DSH_HOME_SOURCE="environment"
elif v=$(read_env_file DSH_HOME) && [[ -n "$v" ]]; then
  DSH_HOME="$v"; DSH_HOME_SOURCE=".dsh/.env"
elif [[ "$OS_KIND" == windows ]]; then
  DSH_HOME="${USERPROFILE:-$HOME}/.dsh"; DSH_HOME_SOURCE="OS default (Windows)"
else
  DSH_HOME="$HOME/.dsh"; DSH_HOME_SOURCE="OS default"
fi
DSH_HOME=$(to_posix_path "$DSH_HOME")

if [[ -n "${DSH_PROFILE:-}" ]]; then
  DSH_PROFILE_SOURCE="environment"
elif v=$(read_env_file DSH_PROFILE) && [[ -n "$v" ]]; then
  DSH_PROFILE="$v"; DSH_PROFILE_SOURCE=".dsh/.env"
else
  DSH_PROFILE=$(jq -r .profile .dsh/profile/plugins.lock.json); DSH_PROFILE_SOURCE="plugins.lock.json"
fi

export DSH_HOME DSH_PROFILE
echo "using DSH_HOME=$DSH_HOME (from $DSH_HOME_SOURCE)"
echo "using DSH_PROFILE=$DSH_PROFILE (from $DSH_PROFILE_SOURCE)"

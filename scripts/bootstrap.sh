#!/usr/bin/env bash
# Install the pinned development toolchain into ./bin. Idempotent.
#
# Go tools: `go install module@version`. Integrity is checked by the Go module
#   checksum database (sum.golang.org), which verifies SHA-256 hashes of every module.
# Node tools: `npm install --save-exact` into ./bin/node; npm verifies registry integrity.
# Opengrep: release binary from GitHub, verified against scripts/tool-checksums.txt.
#
# Versions come from the Makefile (exported). Run through `make bootstrap`.
# Prerequisites: go >= GO_MIN_VERSION, node >= 20 with npm, curl, sha256sum or shasum, jq.
# Optional: BOOTSTRAP_SKIP="opengrep trivy" skips listed tools (for restricted networks).
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="$ROOT/bin"
STAMP="$BIN/.versions"
SKIP=" ${BOOTSTRAP_SKIP:-} "
mkdir -p "$BIN"
touch "$STAMP"

need() { command -v "$1" >/dev/null || { echo "missing prerequisite: $1"; exit 2; }; }
need go; need node; need npm; need curl; need jq
if command -v sha256sum >/dev/null; then SHA=(sha256sum); else need shasum; SHA=(shasum -a 256); fi

ver_ge() { [ "$(printf '%s\n%s\n' "$2" "$1" | sort -V | head -n1)" = "$2" ]; }
GO_HAVE="$(go env GOVERSION | sed 's/^go//')"
ver_ge "$GO_HAVE" "$GO_MIN_VERSION" || { echo "go $GO_MIN_VERSION or newer required, found $GO_HAVE"; exit 2; }
# Build Go tools with the toolchain pinned in go.work, so golangci-lint can
# analyse code written for that Go version (go install otherwise picks the
# lowest toolchain the tool allows).
GO_TOOLCHAIN="$(awk '$1=="toolchain" {print $2}' "$ROOT/go.work" 2>/dev/null)"
GO_TOOLCHAIN="${GO_TOOLCHAIN:-auto}"

case "$(uname -s)" in
  Linux*) OS=linux; EXE="" ;;
  Darwin*) OS=darwin; EXE="" ;;
  MINGW*|MSYS*|CYGWIN*) OS=windows; EXE=".exe" ;;
  *) echo "unsupported OS: $(uname -s)"; exit 2 ;;
esac
case "$(uname -m)" in
  x86_64|amd64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) echo "unsupported architecture: $(uname -m)"; exit 2 ;;
esac

installed() { grep -qx "$1=$2" "$STAMP" && [ -e "$BIN/$1$EXE" -o -e "$BIN/$1" ]; }
record() { grep -v "^$1=" "$STAMP" > "$STAMP.tmp" || true; echo "$1=$2" >> "$STAMP.tmp"; mv "$STAMP.tmp" "$STAMP"; }
skipped() { [[ "$SKIP" == *" $1 "* ]]; }

go_tool() { # name module version [cgo]
  local name="$1" mod="$2" ver="$3" cgo="${4:-0}" stamp="$3"
  # golangci-lint must be built with the project toolchain: rebuild when it changes.
  [ "$name" = golangci-lint ] && stamp="$ver+$GO_TOOLCHAIN"
  if skipped "$name"; then echo "skip     $name (BOOTSTRAP_SKIP)"; return; fi
  if installed "$name" "$stamp"; then echo "ok       $name $ver"; return; fi
  echo "install  $name $ver"
  GOBIN="$BIN" CGO_ENABLED="$cgo" GOFLAGS=-mod=mod GOTOOLCHAIN="$GO_TOOLCHAIN" go install "$mod@$ver"
  record "$name" "$stamp"
}

go_tool golangci-lint github.com/golangci/golangci-lint/v2/cmd/golangci-lint "$GOLANGCI_VERSION"
go_tool gitleaks      github.com/zricethezav/gitleaks/v8                     "$GITLEAKS_VERSION"
go_tool goose         github.com/pressly/goose/v3/cmd/goose                  "$GOOSE_VERSION"
go_tool oapi-codegen  github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen "$OAPI_CODEGEN_VERSION"
go_tool sqlc          github.com/sqlc-dev/sqlc/cmd/sqlc                      "$SQLC_VERSION" 1
go_tool helm          helm.sh/helm/v4/cmd/helm                               "$HELM_VERSION"
go_tool kubeconform   github.com/yannh/kubeconform/cmd/kubeconform           "$KUBECONFORM_VERSION"
go_tool trivy         github.com/aquasecurity/trivy/cmd/trivy                "$TRIVY_VERSION"

# Node tools (contract tests)
NODE_TOOLS="@redocly/cli@$REDOCLY_VERSION @asyncapi/cli@$ASYNCAPI_VERSION ajv-cli@$AJV_CLI_VERSION ajv-formats@3.0.1"
if installed node-tools "$REDOCLY_VERSION-$ASYNCAPI_VERSION-$AJV_CLI_VERSION"; then
  echo "ok       node tools"
else
  echo "install  node tools ($NODE_TOOLS)"
  mkdir -p "$BIN/node"
  [ -f "$BIN/node/package.json" ] || echo '{"private":true}' > "$BIN/node/package.json"
  npm install --prefix "$BIN/node" --save-exact --no-audit --no-fund --loglevel=error $NODE_TOOLS
  : > "$BIN/node-tools"
  record node-tools "$REDOCLY_VERSION-$ASYNCAPI_VERSION-$AJV_CLI_VERSION"
fi

# Opengrep release binary
if skipped opengrep; then
  echo "skip     opengrep (BOOTSTRAP_SKIP)"
elif installed opengrep "$OPENGREP_VERSION"; then
  echo "ok       opengrep $OPENGREP_VERSION"
else
  case "$OS-$ARCH" in
    linux-amd64) ASSET=opengrep_manylinux_x86 ;;
    linux-arm64) ASSET=opengrep_manylinux_aarch64 ;;
    darwin-arm64) ASSET=opengrep_osx_arm64 ;;
    darwin-amd64) ASSET=opengrep_osx_x86 ;;
    windows-amd64) ASSET=opengrep_windows_x86.exe ;;
    *) echo "no Opengrep binary for $OS-$ARCH"; exit 2 ;;
  esac
  WANT="$(awk -v v="$OPENGREP_VERSION" -v a="$ASSET" '$1=="opengrep" && $2==v && $3==a {print $4}' "$ROOT/scripts/tool-checksums.txt")"
  URL="https://github.com/opengrep/opengrep/releases/download/$OPENGREP_VERSION/$ASSET"
  TMP="$(mktemp)"
  echo "install  opengrep $OPENGREP_VERSION ($ASSET)"
  curl -fsSL --retry 2 -o "$TMP" "$URL" || { rm -f "$TMP"; echo "download failed: $URL (set BOOTSTRAP_SKIP=opengrep on restricted networks)"; exit 3; }
  GOT="$("${SHA[@]}" "$TMP" | awk '{print $1}')"
  if [ -z "$WANT" ]; then
    rm -f "$TMP"
    echo "no pinned checksum for opengrep $OPENGREP_VERSION $ASSET in scripts/tool-checksums.txt"
    echo "downloaded file sha256: $GOT"
    echo "verify it against the release page, then add: opengrep $OPENGREP_VERSION $ASSET $GOT"
    exit 4
  fi
  [ "$GOT" = "$WANT" ] || { rm -f "$TMP"; echo "checksum mismatch for $ASSET: got $GOT want $WANT"; exit 5; }
  mv "$TMP" "$BIN/opengrep$EXE"; chmod +x "$BIN/opengrep$EXE"
  record opengrep "$OPENGREP_VERSION"
fi

echo "bootstrap complete: $BIN"

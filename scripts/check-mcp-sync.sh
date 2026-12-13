#!/usr/bin/env bash
# .dsh/mcp.json is the source; .mcp.json must declare the same mcpServers.
# Optional arguments: two files to compare (used by tests).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
A="${1:-$ROOT/.dsh/mcp.json}"; B="${2:-$ROOT/.mcp.json}"
for f in "$A" "$B"; do [ -f "$f" ] || { echo "missing $f"; exit 1; }; done
if diff <(jq -S '.mcpServers' "$A") <(jq -S '.mcpServers' "$B") >/dev/null; then
  echo "mcp config in sync"
else
  echo "mcpServers differ between .dsh/mcp.json and .mcp.json:"
  diff <(jq -S '.mcpServers' "$A") <(jq -S '.mcpServers' "$B") || true
  exit 1
fi

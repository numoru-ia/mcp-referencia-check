#!/usr/bin/env bash
# End-to-end demo over fictitious MCP client configs. Reads files only:
# it runs no MCP server and makes no network call.
set -euo pipefail
cd "$(dirname "$0")/.."
BIN=${BIN:-bin}
OUT=$(mktemp)
trap 'rm -f "$OUT"' EXIT

"$BIN/mcp-referencia-check" -catalog
echo
"$BIN/mcp-referencia-check" -installed mcp-server-fetch=2026.12.5 \
  examples/configs/desktop.json examples/configs/project.mcp.json | tee "$OUT"

grep -q "server-filesystem .*2026.8.31 .*date-versioned" "$OUT"
grep -q "mcp-server-git .*2026.11.27 .*vulnerable" "$OUT"
grep -q "server-memory .*2.2.3 .*ok" "$OUT"
grep -q "mcp-server-fetch .*2026.12.5 .*vulnerable" "$OUT"
grep -q "mcp-server-time .*no-advisory" "$OUT"
if grep -q "internal-tools" "$OUT"; then echo "non-reference server should be ignored"; exit 1; fi

set +e
"$BIN/mcp-referencia-check" -ci examples/configs/desktop.json >/dev/null
code=$?
set -e
if [ "$code" != 2 ]; then echo "expected exit 2 in -ci mode, got $code"; exit 1; fi

echo
echo "demo OK: date-versioned filesystem and old git flagged, -ci exits 2"

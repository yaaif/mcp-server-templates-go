#!/usr/bin/env bash
# Rename this Go MCP template to a concrete YAAIF service.
#
# Usage (from repo root):
#   ./scripts/rename-service.sh attendance
#
# Produces names:
#   service folder / compose: attendance-mcp-service
#   binary / cmd:             attendance-mcp-server
#   go module:                github.com/yaaif/attendance-mcp-service
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if [[ $# -ne 1 ]]; then
  echo "usage: $0 <kebab-name-without-mcp-service-suffix>" >&2
  echo "example: $0 attendance" >&2
  exit 1
fi

RAW="$(echo "$1" | tr '[:upper:]' '[:lower:]' | sed -E 's/[^a-z0-9]+/-/g; s/^-+//; s/-+$//')"
RAW="${RAW%-mcp-service}"
RAW="${RAW%-mcp-server}"
if [[ -z "$RAW" ]]; then
  echo "error: empty service name after normalization" >&2
  exit 1
fi

SERVICE="${RAW}-mcp-service"
BINARY="${RAW}-mcp-server"
MODULE="github.com/yaaif/${SERVICE}"
OLD_MODULE="github.com/yaaif/mcp-server-templates-go"

echo "Renaming template ->"
echo "  service: $SERVICE"
echo "  binary:  $BINARY"
echo "  module:  $MODULE"

if [[ ! -d "cmd/template-mcp-server" ]]; then
  echo "error: cmd/template-mcp-server not found (already renamed?)" >&2
  exit 1
fi

# Move cmd directory first so path-based replaces stay consistent.
mv "cmd/template-mcp-server" "cmd/${BINARY}"

# Text module path and template identifiers across text files.
while IFS= read -r -d '' file; do
  case "$file" in
    */.git/*|*/.idea/*|*/scripts/rename-service.sh) continue ;;
  esac
  if grep -qE 'template-mcp-server|template-mcp-service|mcp-server-templates-go' "$file" 2>/dev/null; then
    perl -pi -e \
      "s#\Q${OLD_MODULE}\E#${MODULE}#g; s/template-mcp-server/${BINARY}/g; s/template-mcp-service/${SERVICE}/g" \
      "$file"
  fi
done < <(find . -type f \
  ! -path './.git/*' \
  ! -path './.idea/*' \
  ! -name '*.sum' \
  -print0)

# go.sum may reference the old module path via replace; refresh modules.
if command -v go >/dev/null 2>&1; then
  go mod tidy || true
fi

echo "Done. Next steps:"
echo "  1. Review go.mod, Dockerfile, .env.example, AGENTS.md"
echo "  2. cp .env.example .env && go test ./..."
echo "  3. Place under yaaif-platform/mcp-servers/${SERVICE}/"
echo "  4. Add compose block from docs/yaaif-compose.snippet.yml"
echo "Note: default container port 8095 collides with platform doc-service; remap host port when integrating."

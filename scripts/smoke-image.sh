#!/usr/bin/env bash
# Run an image the way a YAA\F MCP deployment does (uid 65534, read-only root
# filesystem, no capabilities) and check that it serves both transports.
#
# Usage: scripts/smoke-image.sh <image> <container-port>
set -euo pipefail

image="${1:?image}"
port="${2:?container port}"
container="$(docker run --rm -d --user 65534:65534 --read-only --tmpfs /tmp --cap-drop ALL \
  --security-opt no-new-privileges -e MCP_AUTH_BEARER_TOKEN=smoke -p "127.0.0.1::${port}" "$image")"

finish() {
  status=$?
  if [[ $status -ne 0 ]]; then docker logs --tail 20 "$container" || true; fi
  docker stop -t 8 "$container" >/dev/null || true
  exit "$status"
}
trap finish EXIT

address="$(docker port "$container" "${port}/tcp" | head -1)"
for _ in $(seq 1 40); do
  if curl -fsS "http://${address}/healthz" >/dev/null 2>&1; then break; fi
  sleep 0.25
done
curl -fsS "http://${address}/healthz"
echo

body='{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"smoke","version":"1"}}}'
post() {
  curl -sS --max-time 10 -H 'Content-Type: application/json' \
    -H 'Accept: application/json, text/event-stream' -d "$body" "$@" "http://${address}/mcp"
}

code="$(post -o /dev/null -w '%{http_code}')"
if [[ "$code" != 401 ]]; then
  echo "a request without the bearer token returned $code, expected 401" >&2
  exit 1
fi
reply="$(post -H 'Authorization: Bearer smoke')"
if [[ "$reply" != *'"serverInfo"'* ]]; then
  echo "unexpected initialize reply: $reply" >&2
  exit 1
fi
# The stream stays open, so curl always ends with a timeout here.
stream="$(curl -sS -N --max-time 2 -H 'Authorization: Bearer smoke' "http://${address}/sse" 2>/dev/null || true)"
if [[ "$stream" != *'event: endpoint'* ]]; then
  echo "unexpected SSE stream: $stream" >&2
  exit 1
fi
echo "smoke test passed: $image"

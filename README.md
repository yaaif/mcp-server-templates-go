# YAAIF MCP Server Template (Go)

Reusable scaffold for creating new MCP servers on the [YAAIF platform](https://github.com/yaaif/yaaif-platform).

Clone this repository when starting a new Go MCP service, then rename the module, binary, and tool registry for your domain.

## What this template includes

- Streamable HTTP MCP endpoint (`/mcp`)
- Health endpoint (`/healthz`)
- Optional bearer auth for inbound MCP calls
- Agent context propagation (`X-Tenant-ID`, `X-User-*`, `X-Session-ID`, `Authorization`)
- Optional platform OAuth2 client credentials for outbound HTTP (`mcpoauth/`)
- Request logging + panic recovery middleware
- Optional Kafka service heartbeat publisher
- OpenTelemetry tracing hooks
- Extended tool argument parsers (`object`, `float`, string slices)
- Sample outbound HTTP client (`internal/adapters/httpclient`)
- Sample tools (`template_ping`, `template_echo`)

## Project layout

```text
cmd/template-mcp-server/main.go
mcpoauth/                       # bundled platform OAuth helper
internal/adapters/httpclient/
internal/config/                # scaffold for service-specific keys
internal/domain/tools/
internal/platform/
```

## Quick start

```bash
git clone https://github.com/yaaif/mcp-server-templates-go.git my-mcp-service
cd my-mcp-service
cp .env.example .env
GOCACHE=/tmp/go-build go run ./cmd/template-mcp-server
```

Default address: `:8095`, MCP endpoint: `POST/GET /mcp`

## Tests

```bash
go test ./...
```

## Create a new service

1. Copy or clone this repo to your service name.
2. Rename the module in `go.mod` (for example `github.com/yaaif/my-mcp-service`).
3. Rename `cmd/template-mcp-server` to `cmd/<service>-mcp-server`.
4. Replace sample tools in `internal/domain/tools/registry.go` and wire clients via `tools.Deps`.
5. Add domain config under `internal/config` (see `attendance-mcp-service` in yaaif-platform for a full example).
6. Update `.env.example`, `Dockerfile`, and CI as needed.

## Context headers from agent-service

| Header | Context accessor |
|--------|------------------|
| `X-Tenant-ID` | `contextprop.TenantIDFromContext` |
| `X-User-Email` / `X-User-ID` | `contextprop.UserIDFromContext` |
| `X-Session-ID` | `contextprop.SessionIDFromContext` |
| `Authorization` | `contextprop.AuthTokenFromContext` |

Set `DEFAULT_TENANT_ID` for local testing without agent-service.

## Docker

```bash
docker build -t template-mcp-service:local .
docker run --rm -p 8095:8095 --env-file ./.env template-mcp-service:local
```

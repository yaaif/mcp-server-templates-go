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

```bash
./scripts/rename-service.sh my-domain
```

Or rename manually (module, `cmd/`, Dockerfile, `.env.example`), then:

1. Replace sample tools in `internal/domain/tools/registry.go` and wire clients via `tools.Deps`.
2. Extend domain config under `internal/config` (see `attendance-mcp-service` in yaaif-platform).
3. Remap host port when adding to `docker-compose.mcp.yml` — default `8095` collides with platform `doc-service`.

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

## AI / IDE guidance

Coding agents should load these files automatically:

| File | Audience |
|------|----------|
| [`AGENTS.md`](AGENTS.md) | Codex, Cursor, Gemini (canonical) |
| [`CLAUDE.md`](CLAUDE.md) | Claude Code |
| [`GEMINI.md`](GEMINI.md) | Gemini CLI |
| [`.cursor/rules/mcp-template.mdc`](.cursor/rules/mcp-template.mdc) | Cursor project rules |

They cover project layout, naming conventions, coding standards, Docker, and how to wire the service into yaaif-platform (`docker-compose.mcp.yml`). Compose stub: [`docs/yaaif-compose.snippet.yml`](docs/yaaif-compose.snippet.yml).

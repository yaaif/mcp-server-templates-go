# AGENTS.md — YAAIF Go MCP Server Template

Canonical instructions for coding agents (Codex, Cursor, Gemini, Claude via `CLAUDE.md`).

This repository is a reusable scaffold for Streamable HTTP MCP servers on the [YAAIF platform](https://github.com/yaaif/yaaif-platform). Clone it, rename it, replace sample tools, then integrate into `yaaif-platform`.

## Overview

- MCP endpoint: Streamable HTTP at `MCP_PATH` (default `/mcp`)
- Health: `GET /healthz`
- Default listen: `:8095`
- Sample tools: `template_ping`, `template_echo`
- Platform features: optional bearer auth, agent context headers, Kafka heartbeat, OpenTelemetry, outbound `mcpoauth`, HTTP client adapter

## Layout map

| Path | Role | Edit? |
|------|------|-------|
| `cmd/template-mcp-server/main.go` | Process bootstrap and wiring | Yes (wiring only) |
| `internal/domain/tools/` | Tool definitions, schemas, handlers | **Primary edit surface** |
| `internal/config/` | Service-specific config scaffold | Yes |
| `internal/adapters/` | Outbound clients (HTTP, etc.) | Yes when needed |
| `internal/platform/` | Shared platform plumbing | Only for shared bugfixes |
| `mcpoauth/` | Bundled S2S OAuth helper | Only for shared bugfixes |
| `.env.example` | Env contract for local + compose | Yes |
| `Dockerfile` | Multi-stage build → distroless | Yes when renaming binary |
| `docs/yaaif-compose.snippet.yml` | Copy-paste compose stub for platform | Reference when integrating |
| `README.md` | Human quick start | Keep aligned with this file |

**Do not** dump business logic into `main.go`. Keep handlers in `internal/domain/tools` and inject clients via `tools.Deps`.

## Naming conventions

| Concern | Convention | Example |
|---------|------------|---------|
| Repo / folder / compose service | kebab-case, suffix `-mcp-service` | `attendance-mcp-service` |
| Binary | kebab-case, suffix `-mcp-server` | `attendance-mcp-server` |
| Go module (`go.mod`) | `github.com/yaaif/<service-folder>` | `github.com/yaaif/attendance-mcp-service` |
| Cmd path | `cmd/<binary>/main.go` | `cmd/attendance-mcp-server/main.go` |
| MCP tool names | `snake_case`, prefer `<domain>_<verb>` | `attendance_list_records` |
| Tool JSON args (primary) | `snake_case` | `include_timestamp`, `tenant_id` |
| Tool JSON arg aliases | optional camelCase when useful | `includeTimestamp` |
| Env vars | `SCREAMING_SNAKE_CASE` | `SERVICE_NAME`, `UPSTREAM_BASE_URL` |
| Compose host port env | `<SERVICE_SNAKE>_HOST_PORT` | `ATTENDANCE_MCP_HOST_PORT` |
| Docker image tag (local) | `<service-folder>:local` | `attendance-mcp-service:local` |
| Log / OTEL fields | snake_case keys | `component=tool_registry`, `mcp.tool.name` |
| Structured response keys | snake_case | `tenant_id`, `timestamp` |

**Do not invent:** PascalCase or spaced tool names; ad-hoc env shapes that collide with platform core keys.

## Coding standards

### Shared platform behavior

- Keep `/mcp` and `/healthz`; do not change path semantics casually
- Respect agent context headers: `X-Tenant-ID`, `X-User-*`, `X-Session-ID`, `Authorization` (see `internal/platform/contextprop`)
- Tool descriptions must be clear and action-oriented
- Input schemas: `type: object`, property descriptions, `required` when needed; prefer explicit types
- Prefer structured results: text summary + JSON payload (`map[string]any`)
- Never commit `.env`, secrets, or local binaries
- Add/adjust tests when adding tools or changing auth/config
- Domain env keys use adapter prefixes: `*_BASE_URL`, `*_ALLOWED_HOSTS`, `*_AUTH_BEARER_TOKEN`

### Go-specific

- Idiomatic Go: clear export rules; return errors up the stack; log at boundaries with `slog` structured fields
- Prefer editing: `internal/domain/tools/`, `internal/config/`, `cmd/<service>/main.go`, `internal/adapters/*`
- Treat `internal/platform/*` and `mcpoauth/` as shared plumbing
- Wire domain clients through `tools.Deps`
- Parse args with `internal/platform/toolruntime` (support snake_case + camelCase aliases like the samples)
- Tool handlers return `(message string, payload map[string]any, err error)`
- Keep `Required` aligned with schema `required`; set `"additionalProperties"` intentionally (match samples)
- No business logic in `main.go` beyond wiring

## Customization checklist

When creating a new service from this template:

1. Clone/copy the repo, then run `./scripts/rename-service.sh <kebab-name>` (e.g. `attendance`) **or** rename manually:
   - module in `go.mod` → `github.com/yaaif/<name>-mcp-service`
   - `cmd/template-mcp-server` → `cmd/<name>-mcp-server`
   - `Dockerfile` binary path / `ENTRYPOINT`
   - `.env.example` `SERVICE_NAME`, `MCP_SERVER_NAME`, `KAFKA_CLIENT_ID`, `OTEL_SERVICE_NAME`
2. Replace sample tools in `internal/domain/tools/registry.go`; inject clients via `tools.Deps`
3. Extend `internal/config` for domain keys (see `attendance-mcp-service` in yaaif-platform)
4. Wire outbound clients in `cmd/.../main.go` (template already wires optional `UPSTREAM_*` + `mcpoauth` into `tools.Deps.Upstream`)
5. Add tests for new tool schemas/handlers
6. Update `README.md` title/examples

## Runtime / env contract

Core keys (see `.env.example`):

- HTTP: `HTTP_ADDR`, `PORT` (default `8095`)
- Identity: `SERVICE_NAME`, `SERVICE_VERSION`, `PLATFORM_VERSION`, `MCP_SERVER_NAME`, `MCP_SERVER_VERSION`
- MCP: `MCP_PATH`, `MCP_AUTH_BEARER_TOKEN`
- Context: `DEFAULT_TENANT_ID` (local without agent-service)
- Logging: `LOG_LEVEL`, `LOG_FORMAT`, `LOG_ADD_SOURCE`
- Kafka heartbeat: `SERVICE_HEARTBEAT_*`, `KAFKA_*` (needs `KAFKA_ENABLED` + heartbeat enabled)
- OTEL: `OTEL_*`
- OAuth outbound: `YAAIF_PLATFORM_S2S_OAUTH_*`, `AUTH_JWT_AUDIENCE`
- Example upstream: `UPSTREAM_BASE_URL`, `UPSTREAM_AUTH_TOKEN`
- Shutdown: `SHUTDOWN_GRACE_TIMEOUT`

`.env.example` is consumed by yaaif-platform `docker-compose.mcp.yml` via `env_file:` after the service is placed under `mcp-servers/`.

## Docker

```bash
docker build -t template-mcp-service:local .
docker run --rm -p 8095:8095 --env-file ./.env template-mcp-service:local
```

Notes:

- Builder uses `CGO_ENABLED=1` (confluent-kafka-go)
- Runtime image is distroless (`gcr.io/distroless/base-debian12`)
- Exposes `8095`; rename binary path in `Dockerfile` when renaming the service
- **Port collision:** template default `8095` is also used by yaaif-platform `doc-service`. Always remap the **host** port in `docker-compose.mcp.yml` (keep container `8095` or change both service `PORT` and compose mapping). Prefer unused host ports in the 8090–8102 range.

## YAAIF platform integration

Compose, Helm, and Admin UI registration live in [yaaif-platform](https://github.com/yaaif/yaaif-platform), not in this template.

1. Place the service under `yaaif-platform/mcp-servers/<name>-mcp-service/`
2. Copy `.env.example` → `.env` in that folder
3. Add a service block to `docker-compose.mcp.yml` (see [`docs/yaaif-compose.snippet.yml`](docs/yaaif-compose.snippet.yml))
4. Choose an unused host port; expose via `<SERVICE_SNAKE>_HOST_PORT`
5. Rebuild with `scripts/mcp/rebuild-servers.sh` when applicable
6. Register/deploy via Admin UI **Deploy MCP Server** (image + tools)
7. Reference implementation: `mcp-servers/attendance-mcp-service` for full domain config + tools

Official pointers: `mcp-servers/README-TEMPLATES.md` in yaaif-platform.

## Working rules

- Prefer targeted changes inside domain tools/config/adapters
- Do not fork or duplicate platform middleware into `main`
- Do not commit `.env` or secrets
- Keep IDE instruction files (`AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `.cursor/rules`) aligned when changing conventions

## Validation commands

```bash
cp .env.example .env
GOCACHE=/tmp/go-build go run ./cmd/template-mcp-server
go test ./...
go build -o /tmp/template-mcp-server ./cmd/template-mcp-server
docker build -t template-mcp-service:local .
```

After rename, substitute the new `cmd/<binary>` path and image tag.

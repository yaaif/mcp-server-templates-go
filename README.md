# YAA\F MCP server template (Go)

A starting point for MCP servers that YAA\F agents call over HTTP. It serves the
same tools over Streamable HTTP (`/mcp`) and SSE (`/sse`).

Other templates: [Python](https://github.com/yaaif/mcp-server-templates-py) for HTTP
servers, and
[desktop](https://github.com/yaaif/mcp-server-templates-desktop) for stdio tools that
run on a user's computer.

## Start a new service

You need Go 1.26 and, for the image, Docker.

```bash
git clone https://github.com/yaaif/mcp-server-templates-go.git my-domain-mcp-service
cd my-domain-mcp-service
./scripts/rename-service.sh my-domain
cp .env.example .env
go run ./cmd/my-domain-mcp-server
```

The server listens on port 8095. Try it with the MCP Inspector:

```bash
npx @modelcontextprotocol/inspector --cli http://localhost:8095/mcp --transport http --method tools/list
```

## Write a tool

Tools live in `internal/domain/tools`. A tool is a typed function; its input and
output schemas come from the structs, and arguments are validated before it runs.

```go
type getOrderInput struct {
	OrderID string `json:"order_id" jsonschema:"order number, for example 4500012345"`
}

func getOrder(store OrderStore) toolkit.Handler[getOrderInput, Order] {
	return func(ctx context.Context, in getOrderInput) (string, Order, error) {
		order, err := store.Get(ctx, contextprop.CallerFrom(ctx).TenantID, in.OrderID)
		if errors.Is(err, ErrNoOrder) {
			return "", Order{}, toolkit.Errorf(toolkit.CodeNotFound, "order %s does not exist", in.OrderID)
		}
		return "Order " + in.OrderID, order, err
	}
}
```

Add it in `Register` with a name, a description and annotations. `toolkit` gives every
tool a deadline, panic recovery, a log line and a trace span.

- **Errors:** the model sees the message of a `toolkit.Errorf` error. Any other error
  is logged in full and shown as `INTERNAL_ERROR`, so internals do not leak.
- **Writes:** set `DestructiveHint`, and accept an idempotency key where a repeated
  call would do damage. Models and networks both retry.
- **Lists:** return pages, like `template_list_items`. Large results cost tokens.

## What the platform sends

`contextprop.CallerFrom(ctx)` returns the values of the current request:

| Header | Field |
|---|---|
| `X-Tenant-ID` | `TenantID` |
| `X-User-ID`, `X-User-Email` | `UserID`, `UserEmail` |
| `X-Session-ID`, `X-Session-Channel` | `SessionID`, `SessionChannel` |
| `X-Agent-ID`, `X-Skill-ID` | `AgentID`, `SkillID` |
| `X-Request-ID`, `X-Tool-Call-ID` | `RequestID`, `ToolCallID` |
| `X-Upstream-Authorization` | `UserToken` (empty in ambient runs) |
| `X-YAAIF-Platform-Key` | `PlatformKey` |

Trust them only when `MCP_AUTH_BEARER_TOKEN` is set. The inbound `Authorization` header
is checked and then dropped; it is never sent to another service.

## Layout

| Path | Purpose |
|---|---|
| `internal/domain/tools` | Your tools. Most work happens here |
| `internal/adapters` | Clients for the systems your tools call |
| `internal/config` | Your service's settings |
| `cmd/template-mcp-server` | Startup and shutdown |
| `internal/server` | Transports, authentication, routes |
| `internal/platform` | Shared plumbing: tool wrapper, caller, config, logs, tracing, heartbeat |

## Check and deploy

```bash
make lint test
make image && scripts/smoke-image.sh template-mcp-service:local 8095
```

[docs/deploy.md](docs/deploy.md) covers deployment settings and credentials.
`.env.example` documents every setting. Coding agents read [AGENTS.md](AGENTS.md).

## Upgrading from the first version of this template

- Tools are typed functions registered with `toolkit.Add`; the map-based registry and
  `toolruntime` parsers are gone.
- `mcpoauth` and `YAAIF_PLATFORM_S2S_*` are gone. Use a tenant API key
  (`YAAIF_MCP_PLATFORM_API_KEY`).
- `UPSTREAM_AUTH_TOKEN` is used only with `UPSTREAM_AUTH_MODE=static`.
- The inbound `Authorization` header is no longer forwarded upstream.
- `MCP_STATELESS` defaults to `true`.

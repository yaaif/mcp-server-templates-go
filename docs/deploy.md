# Deploy on YAA\F

YAA\F runs HTTP MCP servers as Kubernetes deployments. Build an image, push it to
a registry the platform can pull from, then create the deployment in the Admin UI
(**Deploy MCP Server**) or with the YAA\F IDE plugin.

## Build and check the image

```bash
docker build -t registry.example.com/my-mcp-service:0.1.0 .
scripts/smoke-image.sh registry.example.com/my-mcp-service:0.1.0 8095
docker push registry.example.com/my-mcp-service:0.1.0
```

The smoke test runs the image under the platform's restrictions: user 65534, a
read-only root filesystem with a writable `/tmp`, and no Linux capabilities. Use an
explicit tag; the platform refuses images without one.

## Deployment settings

| Setting | Value |
|---|---|
| Transport | `STREAMABLE_HTTP` (recommended) or `SSE` |
| MCP path | `/mcp` for Streamable HTTP, `/sse` for SSE |
| Container port | `8095` |
| Health path | `/healthz` |
| `env` | plain settings from `.env.example` |
| `secret_env` | anything secret. Names containing `TOKEN`, `KEY`, `SECRET` or `PASSWORD` are refused under `env` |

With the IDE plugin: `yaaif_mcp_deployment_create`, `yaaif_mcp_deployment_deploy`,
then poll `yaaif_mcp_deployment_status`.

## Credentials

**Inbound.** Set `MCP_AUTH_BEARER_TOKEN` through `secret_env`, and map the same
platform credential to the `Authorization` header (prefix `Bearer `) of the MCP server
entry. Without it, anything that can reach the pod can call tools and claim any tenant.

**YAA\F platform APIs.** Create a tenant API key with the fewest scopes that work,
bind it to the deployment (`yaaif_api_key_bind_deployment` sets
`YAAIF_MCP_PLATFORM_API_KEY`), and set `UPSTREAM_AUTH_MODE=platform`. Do not give an
MCP server the platform's own service-to-service (`YAAIF_PLATFORM_S2S_*`) credentials.

**External systems.** Use `UPSTREAM_AUTH_MODE=static` with `UPSTREAM_AUTH_TOKEN` in
`secret_env`.

## Choosing a transport

Streamable HTTP is the current MCP transport, and tool results still stream as
server-sent events. The older HTTP+SSE transport at `/sse` keeps its session in the
memory of one pod, so an open stream ends when that pod restarts, and more than one
replica needs session affinity. Set `MCP_SSE_ENABLED=false` when no client uses it.

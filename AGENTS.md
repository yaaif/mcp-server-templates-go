# AGENTS.md

Instructions for coding agents. This repository is a template for Go MCP servers that
run on YAA\F. [README.md](README.md) explains tools and headers;
[docs/deploy.md](docs/deploy.md) explains deployment.

## Where to change what

- Tools: `internal/domain/tools`. Clients: `internal/adapters`. Settings: `internal/config`
  and `.env.example` together.
- `cmd/*/main.go` only wires things up.
- Change `internal/platform` and `internal/server` only to fix something every tool needs.

For a new service, run `./scripts/rename-service.sh <kebab-name>` first, then replace the
`template_*` tools and the sample item store.

## Names

| Thing | Form | Example |
|---|---|---|
| Folder, image | `<name>-mcp-service` | `attendance-mcp-service` |
| Binary | `<name>-mcp-server` | `attendance-mcp-server` |
| Tool | `<domain>_<verb>_<noun>`, snake_case | `attendance_list_records` |
| Arguments and result keys | snake_case | `next_cursor` |

Skills refer to tools by name, so renaming a published tool breaks them.

## Rules

- Register tools with `toolkit.Add`. Do not call `mcp.AddTool` directly: you would lose the
  deadline, panic recovery and safe errors.
- Every tool needs a description that says when to use it, a `jsonschema` tag on each
  argument, and annotations that match what it does.
- Return `toolkit.Errorf` for failures the model can act on. Never put upstream bodies,
  stack traces or credentials in the message.
- Read identity from `contextprop.CallerFrom(ctx)`, never from a tool argument.
- Do not log arguments, results or tokens.
- Never forward the inbound `Authorization` header, and never use `YAAIF_PLATFORM_S2S_*`.
- Pass `ctx` to every call that can block.
- Write files only under `/tmp`; the root filesystem is read-only when deployed.
- Keep domain data in YAA\F's context store, not in a local database.
- Do not commit `.env` or secrets.

## Before you finish

```bash
make lint test
```

Test tools through a real client, as `internal/server/server_test.go` does. If you changed
the Dockerfile or startup, also run `make image` and `scripts/smoke-image.sh`.

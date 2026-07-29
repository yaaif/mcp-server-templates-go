# CLAUDE.md — YAAIF Go MCP Server Template

@AGENTS.md

Follow `AGENTS.md` for layout, naming conventions, coding standards, Docker, and yaaif-platform integration.

Quick reminders for Claude Code:

- Primary edit surface: `internal/domain/tools/`, then `internal/config/` and `internal/adapters/`
- Leave `internal/platform/` and `mcpoauth/` alone unless fixing shared bugs
- Tool names: `snake_case` `<domain>_<verb>`; args primary `snake_case`
- Validate with `go test ./...` before finishing tool or config changes

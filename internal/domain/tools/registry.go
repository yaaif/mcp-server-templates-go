package tools

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/yaaif/mcp-server-templates-go/internal/adapters/httpclient"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/contextprop"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/toolruntime"
)

type Handler func(ctx context.Context, args map[string]any) (string, map[string]any, error)

type Definition struct {
	Name        string
	Description string
	Required    []string
	InputSchema map[string]any
	Handler     Handler
}

// Deps holds outbound clients injected into tool handlers.
// Add service-specific clients here when creating a new MCP server.
type Deps struct {
	Upstream *httpclient.Client
	Logger   *slog.Logger
}

type Registry struct {
	logger      *slog.Logger
	deps        Deps
	definitions []Definition
}

func NewRegistry(logger *slog.Logger, deps Deps) *Registry {
	if logger == nil {
		logger = slog.Default()
	}
	if deps.Logger == nil {
		deps.Logger = logger
	}
	return &Registry{
		logger:      logger.With("component", "tool_registry"),
		deps:        deps,
		definitions: defaultDefinitions(deps),
	}
}

func (r *Registry) Definitions() []Definition {
	if r == nil {
		return nil
	}
	out := make([]Definition, len(r.definitions))
	copy(out, r.definitions)
	return out
}

func (r *Registry) ToolNames() []string {
	defs := r.Definitions()
	out := make([]string, 0, len(defs))
	for _, def := range defs {
		out = append(out, def.Name)
	}
	return out
}

func defaultDefinitions(deps Deps) []Definition {
	return []Definition{
		{
			Name:        "template_ping",
			Description: "Basic connectivity and heartbeat-style check.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"message": map[string]any{
						"type":        "string",
						"description": "Optional custom message to return.",
					},
					"include_timestamp": map[string]any{
						"type":        "boolean",
						"description": "When true, include RFC3339 timestamp.",
					},
					"includeTimestamp": map[string]any{
						"type":        "boolean",
						"description": "Alias for include_timestamp.",
					},
				},
				"additionalProperties": true,
			},
			Handler: func(ctx context.Context, args map[string]any) (string, map[string]any, error) {
				message, _, err := toolruntime.GetOptionalString(args, "message")
				if err != nil {
					return "", nil, err
				}
				includeTimestamp, _, err := toolruntime.GetOptionalBool(args, "include_timestamp", "includeTimestamp")
				if err != nil {
					return "", nil, err
				}

				if strings.TrimSpace(message) == "" {
					message = "pong"
				}
				payload := map[string]any{
					"message":             message,
					"upstream_configured": deps.Upstream != nil,
				}
				if tenantID := contextprop.TenantIDFromContext(ctx); tenantID != "" {
					payload["tenant_id"] = tenantID
				}
				if includeTimestamp {
					payload["timestamp"] = time.Now().UTC().Format(time.RFC3339)
				}
				return fmt.Sprintf("Ping result: %s", message), payload, nil
			},
		},
		{
			Name:        "template_echo",
			Description: "Echo back provided text. Use this to model argument parsing and shaped responses.",
			Required:    []string{"text"},
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"text": map[string]any{
						"type":        "string",
						"description": "Text to echo.",
					},
				},
				"required":             []string{"text"},
				"additionalProperties": true,
			},
			Handler: func(_ context.Context, args map[string]any) (string, map[string]any, error) {
				text, err := toolruntime.GetRequiredString(args, "text")
				if err != nil {
					return "", nil, err
				}
				return "Echo completed.", map[string]any{
					"text":   text,
					"length": len([]rune(text)),
				}, nil
			},
		},
	}
}

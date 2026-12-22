// Package contextprop carries the identity and correlation headers that YAA\F
// attaches to every MCP request, so tools can read them without extra arguments.
package contextprop

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
)

// Caller describes who is behind one tool call.
//
// These values are only as trustworthy as the connection: any client that can
// reach the endpoint can send them. Set MCP_AUTH_BEARER_TOKEN before using
// TenantID or UserID for an access decision.
type Caller struct {
	TenantID       string
	UserID         string
	UserEmail      string
	SessionID      string
	SessionChannel string
	AgentID        string
	SkillID        string
	RequestID      string
	ToolCallID     string

	// UserToken is the end user's own bearer token (X-Upstream-Authorization).
	// It is empty for ambient and scheduled runs, which have no signed-in user.
	UserToken string
	// PlatformKey is a tenant API key (ymp-) bound to this MCP server.
	PlatformKey string
}

// LogValue keeps UserToken and PlatformKey out of logs.
func (c Caller) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("tenant_id", c.TenantID),
		slog.String("user_id", c.UserID),
		slog.String("session_id", c.SessionID),
		slog.String("agent_id", c.AgentID),
		slog.String("request_id", c.RequestID),
		slog.String("tool_call_id", c.ToolCallID),
	)
}

// CallerFromHeader reads the caller from request headers. The Authorization
// header is deliberately ignored: it authenticates the client to this server
// and must never be passed on to another service.
func CallerFromHeader(h http.Header) Caller {
	get := func(key string) string { return strings.TrimSpace(h.Get(key)) }
	return Caller{
		TenantID:       get("X-Tenant-ID"),
		UserID:         get("X-User-ID"),
		UserEmail:      get("X-User-Email"),
		SessionID:      get("X-Session-ID"),
		SessionChannel: get("X-Session-Channel"),
		AgentID:        get("X-Agent-ID"),
		SkillID:        get("X-Skill-ID"),
		RequestID:      get("X-Request-ID"),
		ToolCallID:     get("X-Tool-Call-ID"),
		UserToken:      BearerToken(h.Get("X-Upstream-Authorization")),
		PlatformKey:    get("X-YAAIF-Platform-Key"),
	}
}

// BearerToken returns the token of a "Bearer <token>" value, or "".
func BearerToken(value string) string {
	scheme, token, ok := strings.Cut(strings.TrimSpace(value), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}

type callerKey struct{}

// WithCaller returns a context that carries caller.
func WithCaller(ctx context.Context, caller Caller) context.Context {
	return context.WithValue(ctx, callerKey{}, caller)
}

// CallerFrom returns the caller of the current tool call, or a zero Caller.
func CallerFrom(ctx context.Context) Caller {
	caller, _ := ctx.Value(callerKey{}).(Caller)
	return caller
}

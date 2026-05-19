// Package mcpoauth provides optional OAuth2 client-credentials for MCP servers calling
// platform HTTP APIs. It is self-contained (no dependency on repository-wide auth packages).
package mcpoauth

import (
	"context"
	"strings"
)

type outboundBearerKey struct{}

// ContextWithOutboundBearer returns a child context that carries a token for downstream
// Authorization: Bearer headers. Empty token is a no-op.
func ContextWithOutboundBearer(ctx context.Context, token string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	t := strings.TrimSpace(token)
	if t == "" {
		return ctx
	}
	return context.WithValue(ctx, outboundBearerKey{}, t)
}

// OutboundBearerFromContext returns the bearer attached with ContextWithOutboundBearer, if any.
func OutboundBearerFromContext(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	v, ok := ctx.Value(outboundBearerKey{}).(string)
	if !ok {
		return "", false
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return "", false
	}
	return v, true
}

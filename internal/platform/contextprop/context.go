package contextprop

import (
	"context"
	"strings"
)

type contextKey string

const (
	tenantKey    contextKey = "tenant_id"
	userKey      contextKey = "user_id"
	sessionKey   contextKey = "session_id"
	authTokenKey contextKey = "auth_token"
)

func ContextWithTenantID(ctx context.Context, tenantID string) context.Context {
	if v := strings.TrimSpace(tenantID); v != "" {
		return context.WithValue(ctx, tenantKey, v)
	}
	return ctx
}

func TenantIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	v, _ := ctx.Value(tenantKey).(string)
	return strings.TrimSpace(v)
}

func ContextWithUserID(ctx context.Context, userID string) context.Context {
	if v := strings.TrimSpace(userID); v != "" {
		return context.WithValue(ctx, userKey, v)
	}
	return ctx
}

func UserIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	v, _ := ctx.Value(userKey).(string)
	return strings.TrimSpace(v)
}

func ContextWithSessionID(ctx context.Context, sessionID string) context.Context {
	if v := strings.TrimSpace(sessionID); v != "" {
		return context.WithValue(ctx, sessionKey, v)
	}
	return ctx
}

func SessionIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	v, _ := ctx.Value(sessionKey).(string)
	return strings.TrimSpace(v)
}

func ContextWithAuthToken(ctx context.Context, token string) context.Context {
	if v := strings.TrimSpace(token); v != "" {
		return context.WithValue(ctx, authTokenKey, v)
	}
	return ctx
}

func AuthTokenFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	v, _ := ctx.Value(authTokenKey).(string)
	return strings.TrimSpace(v)
}

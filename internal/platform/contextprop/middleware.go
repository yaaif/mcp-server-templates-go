package contextprop

import (
	"net/http"
	"strings"
)

// WithForwardedContext extracts execution context headers set by agent-service
// (X-Tenant-ID, X-User-ID, X-Session-ID, Authorization) and injects them into
// the Go context so tool handlers can access them without requiring args.
func WithForwardedContext(next http.Handler, defaultTenantID string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		tenantID := strings.TrimSpace(r.Header.Get("X-Tenant-ID"))
		if tenantID == "" {
			tenantID = strings.TrimSpace(defaultTenantID)
		}
		ctx = ContextWithTenantID(ctx, tenantID)

		userID := firstNonEmpty(
			strings.TrimSpace(r.Header.Get("X-User-Email")),
			strings.TrimSpace(r.Header.Get("X-User-ID")),
		)
		ctx = ContextWithUserID(ctx, userID)

		sessionID := strings.TrimSpace(r.Header.Get("X-Session-ID"))
		ctx = ContextWithSessionID(ctx, sessionID)

		authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
		if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			token := strings.TrimSpace(authHeader[7:])
			ctx = ContextWithAuthToken(ctx, token)
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

package contextprop

import (
	"context"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// HTTPMiddleware stores the caller of an HTTP request in its context. The SSE
// transport needs this: its tool calls inherit the context of the GET request
// that opened the stream.
func HTTPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(WithCaller(r.Context(), CallerFromHeader(r.Header))))
	})
}

// MCPMiddleware sets the caller for each MCP message. Streamable HTTP exposes
// the headers of the exact request that carried the message, so two callers
// that share a session never see each other's identity.
func MCPMiddleware(defaultTenantID string) mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			caller := CallerFrom(ctx)
			if extra := req.GetExtra(); extra != nil && extra.Header != nil {
				caller = CallerFromHeader(extra.Header)
			}
			if caller.TenantID == "" {
				caller.TenantID = defaultTenantID
			}
			return next(WithCaller(ctx, caller), method, req)
		}
	}
}

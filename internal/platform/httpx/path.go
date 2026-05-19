package httpx

import (
	"net/http"
	"strings"
)

func RegisterPath(mux *http.ServeMux, path string, handler http.Handler) string {
	normalized := normalizePath(path)
	mux.Handle(normalized, handler)
	if normalized != "/" {
		mux.Handle(normalized+"/", handler)
	}
	return normalized
}

func normalizePath(path string) string {
	normalized := strings.TrimSpace(path)
	if normalized == "" {
		normalized = "/mcp"
	}
	if !strings.HasPrefix(normalized, "/") {
		normalized = "/" + normalized
	}
	if normalized != "/" {
		normalized = strings.TrimSuffix(normalized, "/")
	}
	return normalized
}

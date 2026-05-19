package httpx

import (
	"fmt"
	"net/http"
	"strings"
)

func NewHealthHandler(serviceName, serviceVersion, platformVersion string) http.Handler {
	name := strings.TrimSpace(serviceName)
	if name == "" {
		name = "template-mcp-service"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(
			w,
			`{"status":"ok","service":"%s","service_version":"%s","platform_version":"%s"}`,
			name,
			strings.TrimSpace(serviceVersion),
			strings.TrimSpace(platformVersion),
		)
	})
}

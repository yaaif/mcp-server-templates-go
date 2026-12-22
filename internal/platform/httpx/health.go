package httpx

import (
	"encoding/json"
	"net/http"
)

// NewHealthHandler answers liveness and readiness probes. It does not check
// the upstream service: a slow upstream must not make Kubernetes restart the pod.
func NewHealthHandler(serviceName, serviceVersion, platformVersion string) http.Handler {
	body, _ := json.Marshal(map[string]string{
		"status":           "ok",
		"service":          serviceName,
		"service_version":  serviceVersion,
		"platform_version": platformVersion,
	})
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	})
}

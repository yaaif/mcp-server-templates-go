package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterPathNormalizesValue(t *testing.T) {
	mux := http.NewServeMux()
	path := RegisterPath(mux, "mcp", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	if path != "/mcp" {
		t.Fatalf("normalized path mismatch: got %q", path)
	}

	req := httptest.NewRequest(http.MethodGet, "/mcp/", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status %d got %d", http.StatusNoContent, rec.Code)
	}
}

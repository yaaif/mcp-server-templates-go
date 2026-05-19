package httpx

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWithBearerAuth(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	baseHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	handler := WithBearerAuth(baseHandler, "top-secret", "test-service", logger)

	missing := httptest.NewRecorder()
	handler.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/mcp", nil))
	if missing.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d got %d", http.StatusUnauthorized, missing.Code)
	}

	invalidReq := httptest.NewRequest(http.MethodGet, "/mcp", nil)
	invalidReq.Header.Set("Authorization", "Bearer wrong")
	invalid := httptest.NewRecorder()
	handler.ServeHTTP(invalid, invalidReq)
	if invalid.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d got %d", http.StatusUnauthorized, invalid.Code)
	}

	validReq := httptest.NewRequest(http.MethodGet, "/mcp", nil)
	validReq.Header.Set("Authorization", "Bearer top-secret")
	valid := httptest.NewRecorder()
	handler.ServeHTTP(valid, validReq)
	if valid.Code != http.StatusNoContent {
		t.Fatalf("expected status %d got %d", http.StatusNoContent, valid.Code)
	}
}

func TestWithRequestLoggingInjectsRequestID(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	var requestID string
	handler := WithRequestLogging(logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID = RequestIDFromContext(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("unexpected status: %d", rec.Code)
	}
	if requestID == "" {
		t.Fatalf("request id should be set in context")
	}
}

package httpx

import (
	"context"
	"crypto/subtle"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"sync/atomic"
	"time"
)

type requestIDContextKey struct{}

var requestCounter atomic.Uint64

func WithBearerAuth(next http.Handler, bearerToken string, serviceName string, logger *slog.Logger) http.Handler {
	trimmedToken := strings.TrimSpace(bearerToken)
	if trimmedToken == "" {
		return next
	}

	name := strings.TrimSpace(serviceName)
	if name == "" {
		name = "mcp-service"
	}
	if logger == nil {
		logger = slog.Default()
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := RequestIDFromContext(r.Context())
		if requestID == "" {
			requestID = requestIDFromHeaders(r)
		}

		authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
		if authHeader == "" {
			logger.Warn("request rejected missing authorization header", "request_id", requestID, "path", r.URL.Path, "method", r.Method)
			writeUnauthorized(w, name)
			return
		}

		parts := strings.Fields(authHeader)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			logger.Warn("request rejected invalid authorization header", "request_id", requestID, "path", r.URL.Path, "method", r.Method)
			writeUnauthorized(w, name)
			return
		}

		provided := strings.TrimSpace(parts[1])
		if subtle.ConstantTimeCompare([]byte(provided), []byte(trimmedToken)) != 1 {
			logger.Warn("request rejected invalid bearer token", "request_id", requestID, "path", r.URL.Path, "method", r.Method)
			writeUnauthorized(w, name)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func WithRequestLogging(logger *slog.Logger, next http.Handler) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := requestIDFromHeaders(r)
		if requestID == "" {
			requestID = nextRequestID()
		}
		ctx := context.WithValue(r.Context(), requestIDContextKey{}, requestID)
		r = r.WithContext(ctx)

		start := time.Now()
		recorder := &statusResponseWriter{ResponseWriter: w}
		next.ServeHTTP(recorder, r)

		status := recorder.status
		if status == 0 {
			status = http.StatusOK
		}
		level := slog.LevelInfo
		if r.URL.Path == "/healthz" {
			level = slog.LevelDebug
		}
		if status >= http.StatusBadRequest {
			level = slog.LevelWarn
		}

		logger.Log(
			r.Context(),
			level,
			"http request completed",
			"request_id", requestID,
			"method", r.Method,
			"path", r.URL.Path,
			"status", status,
			"response_bytes", recorder.bytes,
			"duration_ms", time.Since(start).Milliseconds(),
			"remote_addr", r.RemoteAddr,
			"user_agent", r.UserAgent(),
		)
	})
}

func WithRecovery(logger *slog.Logger, next http.Handler) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}

			logger.Error(
				"panic recovered",
				"request_id", RequestIDFromContext(r.Context()),
				"method", r.Method,
				"path", r.URL.Path,
				"panic", recovered,
				"stack", string(debug.Stack()),
			)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		}()
		next.ServeHTTP(w, r)
	})
}

func RequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	value := ctx.Value(requestIDContextKey{})
	requestID, _ := value.(string)
	return strings.TrimSpace(requestID)
}

type statusResponseWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *statusResponseWriter) WriteHeader(statusCode int) {
	w.status = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *statusResponseWriter) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	written, err := w.ResponseWriter.Write(data)
	w.bytes += written
	return written, err
}

// Unwrap lets http.ResponseController reach Flush, which both SSE streams need.
func (w *statusResponseWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// Flush supports code that asserts http.Flusher directly.
func (w *statusResponseWriter) Flush() { _ = http.NewResponseController(w.ResponseWriter).Flush() }

func nextRequestID() string {
	return fmt.Sprintf("req-%d", requestCounter.Add(1))
}

func requestIDFromHeaders(r *http.Request) string {
	for _, key := range []string{"X-Request-ID", "X-Correlation-ID"} {
		value := strings.TrimSpace(r.Header.Get(key))
		if value != "" {
			return value
		}
	}
	return ""
}

func writeUnauthorized(w http.ResponseWriter, serviceName string) {
	w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Bearer realm="%s"`, strings.TrimSpace(serviceName)))
	http.Error(w, "unauthorized", http.StatusUnauthorized)
}

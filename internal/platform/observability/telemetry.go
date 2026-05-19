package observability

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
)

type TracingConfig struct {
	ServiceName    string
	ServiceVersion string
}

var (
	tracingInitMu sync.Mutex
	tracerSetup   bool
)

func EnabledFromEnv() bool {
	return envBool("OTEL_ENABLED", false) || envBool("ENABLE_TRACING", false)
}

func SetupTracing(ctx context.Context, cfg TracingConfig) (func(context.Context) error, error) {
	serviceName := strings.TrimSpace(cfg.ServiceName)
	if serviceName == "" {
		serviceName = strings.TrimSpace(os.Getenv("OTEL_SERVICE_NAME"))
	}
	if serviceName == "" {
		serviceName = strings.TrimSpace(os.Getenv("SERVICE_NAME"))
	}
	if serviceName == "" {
		serviceName = "unknown-service"
	}

	serviceVersion := strings.TrimSpace(cfg.ServiceVersion)
	if serviceVersion == "" {
		serviceVersion = strings.TrimSpace(os.Getenv("OTEL_SERVICE_VERSION"))
	}
	if serviceVersion == "" {
		serviceVersion = strings.TrimSpace(os.Getenv("SERVICE_VERSION"))
	}

	exporter, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("create OTLP trace exporter: %w", err)
	}

	attrs := []attribute.KeyValue{semconv.ServiceName(serviceName)}
	if serviceVersion != "" {
		attrs = append(attrs, semconv.ServiceVersion(serviceVersion))
	}

	res, err := resource.Merge(
		resource.Default(),
		resource.NewSchemaless(attrs...),
	)
	if err != nil {
		return nil, fmt.Errorf("build tracing resource: %w", err)
	}

	tracerProvider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)

	tracingInitMu.Lock()
	defer tracingInitMu.Unlock()

	otel.SetTracerProvider(tracerProvider)
	otel.SetTextMapPropagator(
		propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		),
	)

	if !tracerSetup {
		http.DefaultTransport = otelhttp.NewTransport(http.DefaultTransport)
		tracerSetup = true
	}

	return tracerProvider.Shutdown, nil
}

func WrapHTTPHandler(handler http.Handler, operation string) http.Handler {
	if handler == nil {
		return nil
	}
	op := strings.TrimSpace(operation)
	if op == "" {
		op = "http.server"
	}
	return otelhttp.NewHandler(handler, op)
}

func envBool(key string, fallback bool) bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch value {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

// Command template-mcp-server runs the MCP server over HTTP.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yaaif/mcp-server-templates-go/internal/adapters/httpclient"
	serviceconfig "github.com/yaaif/mcp-server-templates-go/internal/config"
	"github.com/yaaif/mcp-server-templates-go/internal/domain/tools"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/config"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/heartbeat"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/kafka"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/logging"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/observability"
	"github.com/yaaif/mcp-server-templates-go/internal/server"
)

func main() {
	cfg := config.Load()
	logger := logging.Configure(logging.Options{
		ServiceName: cfg.ServiceName,
		Level:       cfg.LogLevel,
		Format:      cfg.LogFormat,
		AddSource:   cfg.LogAddSource,
	})
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, cfg, logger); err != nil {
		logger.Error("server stopped with an error", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cfg *config.Config, logger *slog.Logger) error {
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}
	if cfg.MCPAuthBearerToken == "" {
		logger.Warn("MCP_AUTH_BEARER_TOKEN is empty: any client that can reach this server can call its tools")
	}
	deps, err := newDeps(serviceconfig.Load(), logger)
	if err != nil {
		return err
	}

	if observability.EnabledFromEnv() {
		shutdown, err := observability.SetupTracing(ctx, observability.TracingConfig{
			ServiceName:    cfg.ServiceName,
			ServiceVersion: cfg.ServiceVersion,
		})
		if err != nil {
			return fmt.Errorf("set up tracing: %w", err)
		}
		defer func() {
			flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := shutdown(flushCtx); err != nil {
				logger.Warn("traces were not flushed", "error", err)
			}
		}()
	}

	srv := server.New(cfg, logger, deps)

	if cfg.KafkaEnabled && cfg.ServiceHeartbeatEnabled {
		closeHeartbeat, err := startHeartbeat(ctx, cfg, logger, srv.ToolNames)
		if err != nil {
			return err
		}
		defer closeHeartbeat()
	}

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           srv.Handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		// No WriteTimeout: it would cut SSE streams and long tool calls.
	}
	httpServer.RegisterOnShutdown(srv.CloseStreams)

	serveErr := make(chan error, 1)
	go func() { serveErr <- httpServer.ListenAndServe() }()
	logger.Info("mcp server listening", "http_addr", cfg.HTTPAddr, "mcp_path", cfg.MCPPath,
		"sse_enabled", cfg.MCPSSEEnabled, "sse_path", cfg.MCPSSEPath, "stateless", cfg.MCPStateless, "tools", srv.ToolNames)

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}
	logger.Info("shutdown requested")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownGraceTimeout)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	logger.Info("server stopped")
	return nil
}

// newDeps builds the clients used by the tools.
func newDeps(cfg serviceconfig.ServiceConfig, logger *slog.Logger) (tools.Deps, error) {
	if cfg.Upstream.BaseURL == "" {
		logger.Info("UPSTREAM_BASE_URL is empty: template_list_items serves sample data")
		return tools.Deps{Items: tools.SampleItems()}, nil
	}
	client, err := httpclient.New(cfg.Upstream)
	if err != nil {
		return tools.Deps{}, fmt.Errorf("upstream client: %w", err)
	}
	return tools.Deps{Items: tools.HTTPItemStore{Client: client}}, nil
}

func startHeartbeat(ctx context.Context, cfg *config.Config, logger *slog.Logger, toolNames []string) (func(), error) {
	producer, err := kafka.NewProducer(kafka.ProducerConfig{
		Brokers:               cfg.KafkaBrokers,
		ClientID:              cfg.KafkaClientID,
		ServiceHeartbeatTopic: cfg.KafkaHeartbeatTopic,
		SecurityProtocol:      cfg.KafkaSecurityProtocol,
		SASLMechanism:         cfg.KafkaSASLMechanism,
		SASLUsername:          cfg.KafkaSASLUsername,
		SASLPassword:          cfg.KafkaSASLPassword,
		SSLCAFile:             cfg.KafkaSSLCAFile,
	})
	if err != nil {
		return nil, fmt.Errorf("kafka producer: %w", err)
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		heartbeat.RunLoop(ctx, producer, cfg.ServiceName, cfg.ServiceVersion, cfg.PlatformVersion,
			heartbeat.ResolveServiceInstanceID(), toolNames, cfg.ServiceHeartbeatInterval, logger)
	}()
	return func() {
		cancel()
		<-done // never publish on a closed producer
		if err := producer.Close(); err != nil {
			logger.Warn("kafka producer did not close cleanly", "error", err)
		}
	}, nil
}

package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/yaaif/mcp-server-templates-go/internal/adapters/httpclient"
	serviceconfig "github.com/yaaif/mcp-server-templates-go/internal/config"
	"github.com/yaaif/mcp-server-templates-go/internal/domain/tools"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/config"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/contextprop"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/heartbeat"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/httpx"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/kafka"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/logging"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/observability"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"yaaif/mcpoauth"
)

func main() {
	cfg := config.Load()
	serviceCfg := serviceconfig.Load()

	logger := logging.Configure(logging.Options{
		ServiceName: cfg.ServiceName,
		Level:       cfg.LogLevel,
		Format:      cfg.LogFormat,
		AddSource:   cfg.LogAddSource,
	})

	platformOAuth, oauthErr := mcpoauth.OptionalPlatformOAuthTokenSource(
		os.Getenv,
		strings.TrimSpace(os.Getenv("AUTH_JWT_AUDIENCE")),
		nil,
	)
	if oauthErr != nil {
		logger.Error("invalid platform OAuth client-credentials configuration", "error", oauthErr)
		os.Exit(1)
	}
	if platformOAuth != nil {
		logger.Info("platform OAuth2 client credentials enabled for outbound HTTP")
	}

	var upstream *httpclient.Client
	if serviceCfg.UpstreamBaseURL != "" {
		upstream = httpclient.New(httpclient.Config{
			BaseURL:          serviceCfg.UpstreamBaseURL,
			DefaultTenantID:  cfg.DefaultTenantID,
			StaticAuthToken:  serviceCfg.UpstreamAuthToken,
			OAuthTokenSource: platformOAuth,
		})
		logger.Info("upstream HTTP client enabled", "base_url", serviceCfg.UpstreamBaseURL)
	}

	registry := tools.NewRegistry(logger, tools.Deps{
		Upstream: upstream,
		Logger:   logger,
	})

	if observability.EnabledFromEnv() {
		shutdownTracing, traceErr := observability.SetupTracing(
			context.Background(),
			observability.TracingConfig{
				ServiceName:    cfg.ServiceName,
				ServiceVersion: cfg.ServiceVersion,
			},
		)
		if traceErr != nil {
			logger.Error("failed to initialize tracing", "error", traceErr)
			os.Exit(1)
		}
		defer func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := shutdownTracing(shutdownCtx); err != nil {
				logger.Warn("failed to shutdown tracing provider", "error", err)
			}
		}()
		logger.Info("opentelemetry tracing enabled", "service_name", cfg.ServiceName)
	}

	var kafkaProducer *kafka.Producer
	if cfg.KafkaEnabled {
		if len(cfg.KafkaBrokers) == 0 {
			logger.Error("kafka enabled but KAFKA_BROKERS is empty")
			os.Exit(1)
		}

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
			logger.Error("failed to initialize kafka producer", "error", err)
			os.Exit(1)
		}
		kafkaProducer = producer
		defer func() {
			if closeErr := kafkaProducer.Close(); closeErr != nil {
				logger.Warn("failed to close kafka producer", "error", closeErr)
			}
		}()
		logger.Info("kafka producer enabled", "brokers", cfg.KafkaBrokers)
	}

	if cfg.ServiceHeartbeatEnabled && kafkaProducer != nil {
		interval := cfg.ServiceHeartbeatInterval
		if interval <= 0 {
			interval = 15 * time.Second
		}
		heartbeatCtx, heartbeatCancel := context.WithCancel(context.Background())
		defer heartbeatCancel()

		go heartbeat.RunLoop(
			heartbeatCtx,
			kafkaProducer,
			cfg.ServiceName,
			cfg.ServiceVersion,
			cfg.PlatformVersion,
			heartbeat.ResolveServiceInstanceID(),
			registry.ToolNames(),
			interval,
			logger,
		)

		logger.Info(
			"service heartbeat enabled",
			"topic", cfg.KafkaHeartbeatTopic,
			"interval_seconds", int(interval.Seconds()),
			"tools", registry.ToolNames(),
		)
	}

	mcpHandler := newMCPHandler(cfg, logger, registry)

	mux := http.NewServeMux()
	mux.Handle("/healthz", httpx.NewHealthHandler(cfg.ServiceName, cfg.ServiceVersion, cfg.PlatformVersion))
	mcpPath := httpx.RegisterPath(
		mux,
		cfg.MCPPath,
		contextprop.WithForwardedContext(
			httpx.WithBearerAuth(mcpHandler, cfg.MCPAuthBearerToken, cfg.ServiceName, logger),
			cfg.DefaultTenantID,
		),
	)

	server := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: observability.WrapHTTPHandler(
			httpx.WithRequestLogging(
				logger,
				httpx.WithRecovery(logger, mux),
			),
			"template-mcp-service.http",
		),
	}

	logger.Info(
		"mcp template service listening",
		"http_addr", cfg.HTTPAddr,
		"mcp_path", mcpPath,
		"tool_count", len(registry.ToolNames()),
		"tools", registry.ToolNames(),
	)

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe()
	}()

	signalCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case <-signalCtx.Done():
		timeout := cfg.ShutdownGraceTimeout
		if timeout <= 0 {
			timeout = 10 * time.Second
		}
		shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()

		logger.Info("shutdown requested")
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("graceful shutdown failed", "error", err)
			os.Exit(1)
		}
		logger.Info("server stopped")
	case err := <-serverErr:
		if err != nil && err != http.ErrServerClosed {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}
}

func newMCPHandler(cfg *config.Config, logger *slog.Logger, registry *tools.Registry) http.Handler {
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    strings.TrimSpace(cfg.MCPServerName),
			Version: strings.TrimSpace(cfg.MCPServerVersion),
		},
		&mcp.ServerOptions{Logger: logger},
	)

	for _, definition := range registry.Definitions() {
		def := definition
		mcp.AddTool(server, &mcp.Tool{
			Name:        def.Name,
			Description: def.Description,
			InputSchema: def.InputSchema,
		}, func(ctx context.Context, _ *mcp.CallToolRequest, args map[string]any) (*mcp.CallToolResult, map[string]any, error) {
			start := time.Now()
			toolLogger := logger.With(
				"tool", def.Name,
				"request_id", httpx.RequestIDFromContext(ctx),
				"tenant_id", contextprop.TenantIDFromContext(ctx),
				"user_id", contextprop.UserIDFromContext(ctx),
				"session_id", contextprop.SessionIDFromContext(ctx),
			)
			toolLogger.Info("tool call started")

			summary, payload, err := def.Handler(ctx, args)
			if err != nil {
				toolLogger.Error("tool call failed", "error", err, "duration_ms", time.Since(start).Milliseconds())
				return nil, nil, err
			}
			if strings.TrimSpace(summary) == "" {
				summary = fmt.Sprintf("Executed %s.", def.Name)
			}
			if payload == nil {
				payload = map[string]any{}
			}

			now := time.Now()
			payload["_server_date"] = now.Format("2006-01-02")
			payload["_server_weekday"] = now.Weekday().String()

			toolLogger.Info("tool call completed", "duration_ms", time.Since(start).Milliseconds())
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: summary},
				},
			}, payload, nil
		})
	}

	return mcp.NewStreamableHTTPHandler(func(_ *http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{
		Logger: logger,
	})
}

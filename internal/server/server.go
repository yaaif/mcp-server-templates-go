// Package server assembles the MCP server and its HTTP endpoints.
package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/yaaif/mcp-server-templates-go/internal/domain/tools"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/config"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/contextprop"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/httpx"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/observability"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/toolkit"
)

const idleSessionTimeout = 30 * time.Minute

// Server is the HTTP side of the MCP server.
type Server struct {
	Handler   http.Handler
	ToolNames []string

	closeStreams context.CancelFunc
}

// CloseStreams ends open SSE streams. They never finish by themselves, so
// without this call a graceful shutdown would always run into its timeout.
func (s *Server) CloseStreams() { s.closeStreams() }

// New builds the server from its configuration and tool dependencies.
func New(cfg *config.Config, logger *slog.Logger, deps tools.Deps) *Server {
	mcpServer := mcp.NewServer(
		&mcp.Implementation{Name: cfg.MCPServerName, Version: cfg.MCPServerVersion},
		&mcp.ServerOptions{Logger: logger, Instructions: tools.Instructions},
	)
	mcpServer.AddReceivingMiddleware(contextprop.MCPMiddleware(cfg.DefaultTenantID))
	registrar := toolkit.NewRegistrar(mcpServer, logger, cfg.MCPToolTimeout)
	tools.Register(registrar, deps)
	getServer := func(*http.Request) *mcp.Server { return mcpServer }

	// protect applies the checks both transports need.
	protect := func(next http.Handler) http.Handler {
		next = contextprop.HTTPMiddleware(next)
		next = httpx.WithBearerAuth(next, cfg.MCPAuthBearerToken, cfg.ServiceName, logger)
		return http.NewCrossOriginProtection().Handler(next) // refuses POSTs from other websites
	}

	mux := http.NewServeMux()
	mux.Handle("GET /healthz", httpx.NewHealthHandler(cfg.ServiceName, cfg.ServiceVersion, cfg.PlatformVersion))
	handle := func(path string, handler http.Handler) {
		mux.Handle(path, handler)
		mux.Handle(path+"/{$}", handler) // no redirect: some clients drop the POST body
	}

	options := &mcp.StreamableHTTPOptions{Logger: logger, Stateless: cfg.MCPStateless}
	if !cfg.MCPStateless {
		options.SessionTimeout = idleSessionTimeout
	}
	handle(cfg.MCPPath, protect(mcp.NewStreamableHTTPHandler(getServer, options)))

	streams, closeStreams := context.WithCancel(context.Background())
	if cfg.MCPSSEEnabled {
		handle(cfg.MCPSSEPath, protect(endWith(streams, mcp.NewSSEHandler(getServer, nil))))
	}

	return &Server{
		Handler: observability.WrapHTTPHandler(
			httpx.WithRequestLogging(logger, httpx.WithRecovery(logger, mux)),
			cfg.ServiceName+".http",
		),
		ToolNames:    registrar.Names(),
		closeStreams: closeStreams,
	}
}

// endWith cancels a request when done is cancelled.
func endWith(done context.Context, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()
		defer context.AfterFunc(done, cancel)()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Package toolkit registers typed MCP tools with the behavior every tool needs:
// a deadline, panic recovery, structured logs, a trace span and safe errors.
package toolkit

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"

	"github.com/yaaif/mcp-server-templates-go/internal/platform/contextprop"
)

// Error codes shown to the model. Keep them stable: skills may refer to them.
const (
	CodeInvalidInput = "INVALID_INPUT"
	CodeNotFound     = "NOT_FOUND"
	CodeDenied       = "DENIED"
	CodeUpstream     = "UPSTREAM_ERROR"
	CodeTimeout      = "TIMEOUT"
	CodeInternal     = "INTERNAL_ERROR"
)

// Error is a failure whose message is written for the model. Every other error
// type is logged in full and reported as a generic INTERNAL_ERROR.
type Error struct {
	Code    string
	Message string
	Err     error
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }
func (e *Error) Unwrap() error { return e.Err }

// Errorf builds an Error. A %w operand is kept for logs through Unwrap, and its
// text becomes part of the message, so wrap only errors that are safe to show.
func Errorf(code, format string, args ...any) error {
	wrapped := fmt.Errorf(format, args...)
	return &Error{Code: code, Message: wrapped.Error(), Err: errors.Unwrap(wrapped)}
}

// Registrar adds tools to one MCP server.
type Registrar struct {
	server  *mcp.Server
	logger  *slog.Logger
	timeout time.Duration
	names   []string
}

// NewRegistrar returns a Registrar whose tools run for at most timeout.
func NewRegistrar(server *mcp.Server, logger *slog.Logger, timeout time.Duration) *Registrar {
	return &Registrar{server: server, logger: logger, timeout: timeout}
}

// Names lists the registered tools in registration order.
func (r *Registrar) Names() []string { return append([]string(nil), r.names...) }

// Handler implements a tool. The string is a one-line summary for the model;
// Out becomes the structured result.
type Handler[In, Out any] func(ctx context.Context, in In) (string, Out, error)

// Add registers a tool. Input and output schemas are derived from In and Out,
// and the SDK validates arguments before the handler runs.
func Add[In, Out any](r *Registrar, tool *mcp.Tool, handler Handler[In, Out]) {
	r.names = append(r.names, tool.Name)
	mcp.AddTool(r.server, tool, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
		summary, out, err := run(ctx, r, tool.Name, in, handler)
		if err != nil {
			var zero Out
			return nil, zero, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: summary}}}, out, nil
	})
}

func run[In, Out any](ctx context.Context, r *Registrar, name string, in In, handler Handler[In, Out]) (summary string, out Out, err error) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	ctx, span := otel.Tracer("mcp.toolkit").Start(ctx, "mcp.tool "+name)
	span.SetAttributes(attribute.String("mcp.tool.name", name))
	defer span.End()

	// Tools run on their own goroutine, outside the HTTP recovery middleware.
	// Without this recover, one panicking tool would stop the whole process.
	defer func() {
		cause := err
		if recovered := recover(); recovered != nil {
			cause = fmt.Errorf("panic: %v\n%s", recovered, debug.Stack())
		}
		// Arguments and results are not logged: they can hold customer data.
		logger := r.logger.With("tool", name, "caller", contextprop.CallerFrom(ctx), "duration_ms", time.Since(start).Milliseconds())
		if cause == nil {
			logger.Info("tool call completed")
			return
		}
		public := publicError(ctx, cause)
		err = public
		span.SetStatus(codes.Error, public.Code)
		level := slog.LevelWarn
		if public.Code == CodeInternal {
			level = slog.LevelError
		}
		logger.Log(ctx, level, "tool call failed", "code", public.Code, "error", cause, "cause", errors.Unwrap(cause))
	}()
	return handler(ctx, in)
}

func publicError(ctx context.Context, err error) *Error {
	var known *Error
	if errors.As(err, &known) {
		return known
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return &Error{Code: CodeTimeout, Message: "the tool did not finish in time", Err: err}
	}
	message := "the tool failed unexpectedly"
	if id := contextprop.CallerFrom(ctx).RequestID; id != "" {
		message += " (request_id " + id + ")"
	}
	return &Error{Code: CodeInternal, Message: message, Err: err}
}

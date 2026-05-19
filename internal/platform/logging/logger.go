package logging

import (
	"log/slog"
	"os"
	"strings"
)

type Options struct {
	ServiceName string
	Level       string
	Format      string
	AddSource   bool
}

func Configure(opts Options) *slog.Logger {
	handlerOptions := &slog.HandlerOptions{
		Level:     parseLevel(opts.Level),
		AddSource: opts.AddSource,
	}

	var handler slog.Handler
	switch strings.ToLower(strings.TrimSpace(opts.Format)) {
	case "text":
		handler = slog.NewTextHandler(os.Stdout, handlerOptions)
	default:
		handler = slog.NewJSONHandler(os.Stdout, handlerOptions)
	}

	logger := slog.New(handler)
	if serviceName := strings.TrimSpace(opts.ServiceName); serviceName != "" {
		logger = logger.With("service", serviceName)
	}

	slog.SetDefault(logger)
	return logger
}

func parseLevel(raw string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

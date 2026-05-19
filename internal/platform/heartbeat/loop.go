package heartbeat

import (
	"context"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/yaaif/mcp-server-templates-go/internal/platform/kafka"
)

func RunLoop(
	ctx context.Context,
	producer *kafka.Producer,
	serviceName string,
	serviceVersion string,
	platformVersion string,
	serviceInstanceID string,
	toolNames []string,
	interval time.Duration,
	logger interface{ Warn(string, ...any) },
) {
	if producer == nil {
		return
	}
	if interval <= 0 {
		interval = 15 * time.Second
	}

	publish := func() {
		err := producer.PublishServiceHeartbeat(ctx, kafka.ServiceHeartbeatMessage{
			ServiceName:       strings.TrimSpace(serviceName),
			ServiceInstanceID: strings.TrimSpace(serviceInstanceID),
			Status:            "up",
			OccurredAt:        time.Now().UTC(),
			Metadata: map[string]any{
				"service_version":  strings.TrimSpace(serviceVersion),
				"platform_version": strings.TrimSpace(platformVersion),
				"tools":            toolNames,
			},
		})
		if err != nil && logger != nil {
			logger.Warn("failed to publish service heartbeat", "error", err)
		}
	}

	publish()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			publish()
		}
	}
}

func ResolveServiceInstanceID() string {
	if value := strings.TrimSpace(os.Getenv("SERVICE_INSTANCE_ID")); value != "" {
		return value
	}
	host, err := os.Hostname()
	if err != nil || strings.TrimSpace(host) == "" {
		host = "unknown-host"
	}
	return strings.TrimSpace(host) + ":" + strconv.Itoa(os.Getpid())
}

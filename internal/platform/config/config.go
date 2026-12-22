package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPAddr                 string
	Port                     string
	ServiceName              string
	ServiceVersion           string
	PlatformVersion          string
	ServiceHeartbeatEnabled  bool
	ServiceHeartbeatInterval time.Duration
	MCPPath                  string
	MCPStateless             bool
	MCPSSEEnabled            bool
	MCPSSEPath               string
	MCPToolTimeout           time.Duration
	MCPServerName            string
	MCPServerVersion         string
	MCPAuthBearerToken       string
	DefaultTenantID          string
	LogLevel                 string
	LogFormat                string
	LogAddSource             bool
	KafkaEnabled             bool
	KafkaBrokers             []string
	KafkaClientID            string
	KafkaHeartbeatTopic      string
	KafkaSecurityProtocol    string
	KafkaSASLMechanism       string
	KafkaSASLUsername        string
	KafkaSASLPassword        string
	KafkaSSLCAFile           string
	ShutdownGraceTimeout     time.Duration
}

func Load() *Config {
	_ = godotenv.Load(".env") // optional; real environment variables win

	httpAddr := strings.TrimSpace(os.Getenv("HTTP_ADDR"))
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" && httpAddr != "" {
		port = extractPort(httpAddr)
	}
	if port == "" {
		port = "8095"
	}
	if httpAddr == "" {
		httpAddr = ":" + port
	}

	serviceName := getEnvWithDefault("SERVICE_NAME", "template-mcp-service")
	mcpServerVersion := getEnvWithDefault("MCP_SERVER_VERSION", "0.1.0")
	serviceVersion := getEnvWithDefault("SERVICE_VERSION", mcpServerVersion)
	platformVersion := getEnvWithDefault("PLATFORM_VERSION", serviceVersion)

	return &Config{
		HTTPAddr:                 httpAddr,
		Port:                     port,
		ServiceName:              serviceName,
		ServiceVersion:           serviceVersion,
		PlatformVersion:          platformVersion,
		ServiceHeartbeatEnabled:  getEnvBoolWithDefault("SERVICE_HEARTBEAT_ENABLED", true),
		ServiceHeartbeatInterval: getEnvDurationWithDefault("SERVICE_HEARTBEAT_INTERVAL", 15*time.Second),
		MCPPath:                  normalizePath(getEnvWithDefault("MCP_PATH", "/mcp")),
		MCPStateless:             getEnvBoolWithDefault("MCP_STATELESS", true),
		MCPSSEEnabled:            getEnvBoolWithDefault("MCP_SSE_ENABLED", true),
		MCPSSEPath:               normalizePath(getEnvWithDefault("MCP_SSE_PATH", "/sse")),
		MCPToolTimeout:           getEnvDurationWithDefault("MCP_TOOL_TIMEOUT", 60*time.Second),
		MCPServerName:            getEnvWithDefault("MCP_SERVER_NAME", serviceName),
		MCPServerVersion:         mcpServerVersion,
		MCPAuthBearerToken:       strings.TrimSpace(getEnvWithDefault("MCP_AUTH_BEARER_TOKEN", "")),
		DefaultTenantID:          getEnvWithDefault("DEFAULT_TENANT_ID", ""),
		LogLevel:                 getEnvWithDefault("LOG_LEVEL", "info"),
		LogFormat:                getEnvWithDefault("LOG_FORMAT", "json"),
		LogAddSource:             getEnvBoolWithDefault("LOG_ADD_SOURCE", false),
		KafkaEnabled:             getEnvBoolWithDefault("KAFKA_ENABLED", false),
		KafkaBrokers:             splitCSV(getEnvWithDefault("KAFKA_BROKERS", "")),
		KafkaClientID:            getEnvWithDefault("KAFKA_CLIENT_ID", serviceName),
		KafkaHeartbeatTopic:      getEnvWithDefault("KAFKA_SERVICE_HEARTBEAT_TOPIC", "service-heartbeat"),
		KafkaSecurityProtocol:    getEnvWithDefault("KAFKA_SECURITY_PROTOCOL", ""),
		KafkaSASLMechanism:       getEnvWithDefault("KAFKA_SASL_MECHANISM", ""),
		KafkaSASLUsername:        getEnvWithDefault("KAFKA_SASL_USERNAME", ""),
		KafkaSASLPassword:        getEnvWithDefault("KAFKA_SASL_PASSWORD", ""),
		KafkaSSLCAFile:           getEnvWithDefault("KAFKA_SSL_CA_FILE", ""),
		ShutdownGraceTimeout:     getEnvDurationWithDefault("SHUTDOWN_GRACE_TIMEOUT", 10*time.Second),
	}
}

// Validate reports settings that cannot work, so the process fails at startup
// instead of on the first request.
func (c *Config) Validate() error {
	if c.MCPSSEEnabled && c.MCPSSEPath == c.MCPPath {
		return fmt.Errorf("MCP_PATH and MCP_SSE_PATH must differ, both are %q", c.MCPPath)
	}
	for _, path := range []string{c.MCPPath, c.MCPSSEPath} {
		if path == "/" || path == "/healthz" {
			return fmt.Errorf("MCP path %q is reserved", path)
		}
	}
	if c.MCPToolTimeout <= 0 {
		return fmt.Errorf("MCP_TOOL_TIMEOUT must be positive")
	}
	if c.KafkaEnabled && len(c.KafkaBrokers) == 0 {
		return fmt.Errorf("KAFKA_ENABLED needs KAFKA_BROKERS")
	}
	return nil
}

func normalizePath(path string) string {
	return "/" + strings.Trim(strings.TrimSpace(path), "/")
}

func getEnvWithDefault(key, defaultValue string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return defaultValue
}

func getEnvDurationWithDefault(key string, defaultValue time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return defaultValue
	}
	if parsed, err := time.ParseDuration(value); err == nil {
		return parsed
	}
	if seconds, err := strconv.Atoi(value); err == nil {
		return time.Duration(seconds) * time.Second
	}
	return defaultValue
}

func getEnvBoolWithDefault(key string, defaultValue bool) bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch value {
	case "1", "true", "yes":
		return true
	case "0", "false", "no":
		return false
	default:
		return defaultValue
	}
}

func splitCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		out = append(out, trimmed)
	}
	return out
}

func extractPort(addr string) string {
	trimmed := strings.TrimSpace(addr)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, ":") {
		return strings.TrimPrefix(trimmed, ":")
	}
	if idx := strings.LastIndex(trimmed, ":"); idx != -1 {
		return trimmed[idx+1:]
	}
	return trimmed
}

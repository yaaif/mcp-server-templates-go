package config

import (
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
	_ = godotenv.Load(".env", "../.env")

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

	mcpPath := getEnvWithDefault("MCP_PATH", "/mcp")
	if !strings.HasPrefix(mcpPath, "/") {
		mcpPath = "/" + mcpPath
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
		MCPPath:                  mcpPath,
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

package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("PORT", "")
	t.Setenv("SERVICE_NAME", "")
	t.Setenv("SERVICE_VERSION", "")
	t.Setenv("PLATFORM_VERSION", "")
	t.Setenv("SERVICE_HEARTBEAT_ENABLED", "")
	t.Setenv("SERVICE_HEARTBEAT_INTERVAL", "")
	t.Setenv("MCP_PATH", "")
	t.Setenv("MCP_SERVER_NAME", "")
	t.Setenv("MCP_SERVER_VERSION", "")
	t.Setenv("MCP_AUTH_BEARER_TOKEN", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("LOG_FORMAT", "")
	t.Setenv("LOG_ADD_SOURCE", "")
	t.Setenv("KAFKA_ENABLED", "")
	t.Setenv("KAFKA_BROKERS", "")
	t.Setenv("KAFKA_CLIENT_ID", "")
	t.Setenv("KAFKA_SERVICE_HEARTBEAT_TOPIC", "")
	t.Setenv("KAFKA_SECURITY_PROTOCOL", "")
	t.Setenv("KAFKA_SASL_MECHANISM", "")
	t.Setenv("KAFKA_SASL_USERNAME", "")
	t.Setenv("KAFKA_SASL_PASSWORD", "")
	t.Setenv("KAFKA_SSL_CA_FILE", "")
	t.Setenv("SHUTDOWN_GRACE_TIMEOUT", "")

	cfg := Load()

	if cfg.HTTPAddr != ":8095" {
		t.Fatalf("HTTPAddr mismatch: got %q want %q", cfg.HTTPAddr, ":8095")
	}
	if cfg.MCPPath != "/mcp" {
		t.Fatalf("MCPPath mismatch: got %q", cfg.MCPPath)
	}
	if cfg.MCPSSEPath != "/sse" || !cfg.MCPSSEEnabled || !cfg.MCPStateless {
		t.Fatalf("transport defaults mismatch: %+v", cfg)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("defaults must be valid: %v", err)
	}
	if cfg.ServiceName != "template-mcp-service" {
		t.Fatalf("ServiceName mismatch: got %q", cfg.ServiceName)
	}
	if !cfg.ServiceHeartbeatEnabled {
		t.Fatalf("ServiceHeartbeatEnabled should default to true")
	}
	if cfg.ServiceHeartbeatInterval != 15*time.Second {
		t.Fatalf("ServiceHeartbeatInterval mismatch: got %s", cfg.ServiceHeartbeatInterval)
	}
	if cfg.ShutdownGraceTimeout != 10*time.Second {
		t.Fatalf("ShutdownGraceTimeout mismatch: got %s", cfg.ShutdownGraceTimeout)
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("HTTP_ADDR", ":9001")
	t.Setenv("PORT", "9001")
	t.Setenv("SERVICE_NAME", "custom-service")
	t.Setenv("SERVICE_VERSION", "1.2.3")
	t.Setenv("PLATFORM_VERSION", "9.9.9")
	t.Setenv("SERVICE_HEARTBEAT_ENABLED", "false")
	t.Setenv("SERVICE_HEARTBEAT_INTERVAL", "20s")
	t.Setenv("MCP_PATH", "custom-mcp")
	t.Setenv("MCP_SERVER_NAME", "custom-mcp-server")
	t.Setenv("MCP_SERVER_VERSION", "2.0.0")
	t.Setenv("MCP_AUTH_BEARER_TOKEN", "secret")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("LOG_FORMAT", "text")
	t.Setenv("LOG_ADD_SOURCE", "true")
	t.Setenv("KAFKA_ENABLED", "true")
	t.Setenv("KAFKA_BROKERS", "kafka:29092,localhost:9092")
	t.Setenv("KAFKA_CLIENT_ID", "custom-client")
	t.Setenv("KAFKA_SERVICE_HEARTBEAT_TOPIC", "custom-heartbeat")
	t.Setenv("KAFKA_SECURITY_PROTOCOL", "SASL_SSL")
	t.Setenv("KAFKA_SASL_MECHANISM", "PLAIN")
	t.Setenv("KAFKA_SASL_USERNAME", "user")
	t.Setenv("KAFKA_SASL_PASSWORD", "pass")
	t.Setenv("KAFKA_SSL_CA_FILE", "/tmp/ca.pem")
	t.Setenv("SHUTDOWN_GRACE_TIMEOUT", "17s")

	cfg := Load()

	if cfg.HTTPAddr != ":9001" {
		t.Fatalf("HTTPAddr mismatch: got %q", cfg.HTTPAddr)
	}
	if cfg.MCPPath != "/custom-mcp" {
		t.Fatalf("MCPPath mismatch: got %q", cfg.MCPPath)
	}
	if cfg.MCPServerName != "custom-mcp-server" {
		t.Fatalf("MCPServerName mismatch: got %q", cfg.MCPServerName)
	}
	if cfg.MCPAuthBearerToken != "secret" {
		t.Fatalf("MCPAuthBearerToken mismatch")
	}
	if !cfg.KafkaEnabled {
		t.Fatalf("KafkaEnabled should be true")
	}
	if len(cfg.KafkaBrokers) != 2 {
		t.Fatalf("KafkaBrokers count mismatch: got %d", len(cfg.KafkaBrokers))
	}
	if cfg.ServiceHeartbeatEnabled {
		t.Fatalf("ServiceHeartbeatEnabled should be false")
	}
	if cfg.ShutdownGraceTimeout != 17*time.Second {
		t.Fatalf("ShutdownGraceTimeout mismatch: got %s", cfg.ShutdownGraceTimeout)
	}
}

func TestValidateRejectsSharedTransportPath(t *testing.T) {
	t.Setenv("MCP_PATH", "/mcp")
	t.Setenv("MCP_SSE_PATH", "mcp/")
	if err := Load().Validate(); err == nil {
		t.Fatal("expected an error when both transports use one path")
	}
}

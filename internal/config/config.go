// Package config is a scaffold for service-specific configuration.
//
// New MCP servers keep platform settings in internal/platform/config and add
// domain keys in a service-local config package (see attendance-mcp-service).
package config

// ServiceConfig holds example domain settings. Copy and extend when creating
// a new MCP server from this template.
type ServiceConfig struct {
	UpstreamBaseURL   string
	UpstreamAuthToken string
}

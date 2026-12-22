// Package config holds this service's own settings. Settings shared by every
// MCP server are in internal/platform/config.
package config

import (
	"os"
	"strings"

	"github.com/yaaif/mcp-server-templates-go/internal/adapters/httpclient"
)

// ServiceConfig holds the settings of the sample upstream. Replace it with yours.
type ServiceConfig struct {
	Upstream httpclient.Config
}

// Load reads the settings from the environment.
func Load() ServiceConfig {
	get := func(key string) string { return strings.TrimSpace(os.Getenv(key)) }

	upstream := httpclient.Config{
		BaseURL: get("UPSTREAM_BASE_URL"),
		Auth:    httpclient.AuthMode(strings.ToLower(get("UPSTREAM_AUTH_MODE"))),
	}
	if upstream.Auth == "" {
		upstream.Auth = httpclient.AuthNone
	}
	switch upstream.Auth {
	case httpclient.AuthStatic:
		upstream.Token = get("UPSTREAM_AUTH_TOKEN")
	case httpclient.AuthPlatform:
		upstream.Token = get("YAAIF_MCP_PLATFORM_API_KEY")
	}
	return ServiceConfig{Upstream: upstream}
}

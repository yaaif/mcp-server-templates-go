package mcpoauth

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

const (
	EnvPlatformS2SOAuthTokenURL     = "YAAIF_PLATFORM_S2S_OAUTH_TOKEN_URL"
	EnvPlatformS2SOAuthClientID     = "YAAIF_PLATFORM_S2S_OAUTH_CLIENT_ID"
	EnvPlatformS2SOAuthClientSecret = "YAAIF_PLATFORM_S2S_OAUTH_CLIENT_SECRET"
)

// PlatformOAuthConfig holds OAuth 2.0 client-credentials settings for outbound HTTP.
type PlatformOAuthConfig struct {
	TokenURL     string
	ClientID     string
	ClientSecret string
	Scopes       []string
}

// Getenv is the minimal env lookup used by LoadPlatformOAuthFromEnv (usually os.Getenv).
type Getenv func(key string) string

// LoadPlatformOAuthFromEnv reads required platform OAuth client-credentials env vars.
// jwtAudience is usually AUTH_JWT_AUDIENCE and becomes the OAuth scope list.
func LoadPlatformOAuthFromEnv(getenv Getenv, jwtAudience string) (PlatformOAuthConfig, error) {
	if getenv == nil {
		return PlatformOAuthConfig{}, fmt.Errorf("getenv is nil")
	}
	cfg := PlatformOAuthConfig{
		TokenURL:     strings.TrimSpace(getenv(EnvPlatformS2SOAuthTokenURL)),
		ClientID:     strings.TrimSpace(getenv(EnvPlatformS2SOAuthClientID)),
		ClientSecret: strings.TrimSpace(getenv(EnvPlatformS2SOAuthClientSecret)),
		Scopes:       scopesFromJWTAudience(jwtAudience),
	}
	var missing []string
	if cfg.TokenURL == "" {
		missing = append(missing, EnvPlatformS2SOAuthTokenURL)
	}
	if cfg.ClientID == "" {
		missing = append(missing, EnvPlatformS2SOAuthClientID)
	}
	if cfg.ClientSecret == "" {
		missing = append(missing, EnvPlatformS2SOAuthClientSecret)
	}
	if len(cfg.Scopes) == 0 {
		missing = append(missing, "AUTH_JWT_AUDIENCE (non-empty OAuth scope required)")
	}
	if len(missing) > 0 {
		return PlatformOAuthConfig{}, fmt.Errorf("platform OAuth client credentials not fully configured: %s", strings.Join(missing, ", "))
	}
	return cfg, nil
}

func scopesFromJWTAudience(jwtAudience string) []string {
	parts := splitAudienceListForOAuth(jwtAudience)
	if len(parts) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(parts))
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		s := normalizeOAuthScopeFromAudience(part)
		if s == "" {
			continue
		}
		key := strings.ToLower(s)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, s)
	}
	return out
}

func splitAudienceListForOAuth(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	parts := strings.FieldsFunc(trimmed, func(r rune) bool {
		return r == ',' || r == ';'
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func normalizeOAuthScopeFromAudience(aud string) string {
	s := strings.TrimSpace(aud)
	if s == "" {
		return ""
	}
	if isUUIDJWT(s) {
		return "api://" + strings.ToLower(s) + "/.default"
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "api://") {
		s = strings.TrimRight(s, "/")
		lower = strings.ToLower(s)
		if strings.HasSuffix(lower, "/.default") {
			return s
		}
		return s + "/.default"
	}
	return s
}

func isUUIDJWT(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) != 36 {
		return false
	}
	for idx, ch := range value {
		switch idx {
		case 8, 13, 18, 23:
			if ch != '-' {
				return false
			}
		default:
			if (ch < '0' || ch > '9') && (ch < 'a' || ch > 'f') && (ch < 'A' || ch > 'F') {
				return false
			}
		}
	}
	return true
}

// OptionalPlatformOAuthTokenSource returns a client-credentials token source when
// YAAIF_PLATFORM_S2S_OAUTH_TOKEN_URL is set; otherwise (nil, nil).
func OptionalPlatformOAuthTokenSource(getenv Getenv, jwtAudience string, hc *http.Client) (oauth2.TokenSource, error) {
	if getenv == nil {
		return nil, fmt.Errorf("getenv is nil")
	}
	if strings.TrimSpace(getenv(EnvPlatformS2SOAuthTokenURL)) == "" {
		return nil, nil
	}
	cfg, err := LoadPlatformOAuthFromEnv(getenv, jwtAudience)
	if err != nil {
		return nil, err
	}
	return NewPlatformOAuthTokenSource(cfg, hc), nil
}

// NewPlatformOAuthTokenSource returns a cached oauth2.TokenSource for client credentials.
func NewPlatformOAuthTokenSource(cfg PlatformOAuthConfig, hc *http.Client) oauth2.TokenSource {
	if strings.TrimSpace(cfg.TokenURL) == "" {
		return nil
	}
	cc := clientcredentials.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		TokenURL:     cfg.TokenURL,
		Scopes:       cfg.Scopes,
	}
	tokenCtx := context.Background()
	if hc != nil {
		tokenCtx = context.WithValue(tokenCtx, oauth2.HTTPClient, hc)
	}
	return cc.TokenSource(tokenCtx)
}

// ResolveOutboundBearer returns the bearer string for Authorization: Bearer.
// Order: non-empty token from ctx (ContextWithOutboundBearer), then OAuth access token from oauthTS.
func ResolveOutboundBearer(ctx context.Context, oauthTS oauth2.TokenSource) (string, error) {
	if ctx != nil {
		if tok, ok := OutboundBearerFromContext(ctx); ok {
			return tok, nil
		}
	}
	if oauthTS == nil {
		return "", fmt.Errorf("platform OAuth token source is not configured")
	}
	tok, err := oauthTS.Token()
	if err != nil {
		return "", err
	}
	if tok == nil {
		return "", fmt.Errorf("platform OAuth token is nil")
	}
	if at := strings.TrimSpace(tok.AccessToken); at != "" {
		return at, nil
	}
	return "", fmt.Errorf("platform OAuth access token is empty")
}

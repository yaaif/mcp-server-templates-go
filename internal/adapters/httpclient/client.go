package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/yaaif/mcp-server-templates-go/internal/platform/contextprop"

	"golang.org/x/oauth2"
	"yaaif/mcpoauth"
)

// Config holds outbound HTTP client settings for YAAIF core services.
type Config struct {
	BaseURL          string
	DefaultTenantID  string
	StaticAuthToken  string
	OAuthTokenSource oauth2.TokenSource
	RequireAuth      bool
	Timeout          time.Duration
}

// Client is a minimal JSON HTTP client with tenant and auth propagation.
type Client struct {
	baseURL         string
	defaultTenantID string
	staticAuthToken string
	oauthTS         oauth2.TokenSource
	requireAuth     bool
	httpClient      *http.Client
}

func New(cfg Config) *Client {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 20 * time.Second
	}

	return &Client{
		baseURL:         strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/"),
		defaultTenantID: strings.TrimSpace(cfg.DefaultTenantID),
		staticAuthToken: normalizeBearerToken(cfg.StaticAuthToken),
		oauthTS:         cfg.OAuthTokenSource,
		requireAuth:     cfg.RequireAuth,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) GetJSON(ctx context.Context, path string, tenantID string, query map[string]string) (any, error) {
	return c.requestJSON(ctx, http.MethodGet, path, tenantID, query, nil)
}

func (c *Client) PostJSON(ctx context.Context, path string, tenantID string, payload any) (any, error) {
	return c.requestJSON(ctx, http.MethodPost, path, tenantID, nil, payload)
}

func (c *Client) requestJSON(
	ctx context.Context,
	method string,
	path string,
	tenantID string,
	query map[string]string,
	payload any,
) (any, error) {
	endpoint, err := c.endpoint(path)
	if err != nil {
		return nil, err
	}

	if len(query) > 0 {
		q := endpoint.Query()
		for key, value := range query {
			if strings.TrimSpace(value) == "" {
				continue
			}
			q.Set(key, value)
		}
		endpoint.RawQuery = q.Encode()
	}

	var requestBody []byte
	if payload != nil {
		requestBody, err = json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("encode request payload: %w", err)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint.String(), bytes.NewReader(requestBody))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	if err := c.InjectHeaders(ctx, req, tenantID); err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("upstream request failed: %w", err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("upstream returned %d: %s", resp.StatusCode, strings.TrimSpace(string(responseBody)))
	}

	if len(bytes.TrimSpace(responseBody)) == 0 {
		return map[string]any{"statusCode": resp.StatusCode}, nil
	}

	var responsePayload any
	if err := json.Unmarshal(responseBody, &responsePayload); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return responsePayload, nil
}

func (c *Client) InjectHeaders(ctx context.Context, req *http.Request, tenantID string) error {
	if req == nil {
		return fmt.Errorf("request is required")
	}

	resolvedTenant := c.resolveTenantID(ctx, tenantID)
	if resolvedTenant != "" {
		req.Header.Set("X-Tenant-ID", resolvedTenant)
	}

	token := normalizeBearerToken(contextprop.AuthTokenFromContext(ctx))
	if token == "" {
		token = c.staticAuthToken
	}
	if token == "" && c.oauthTS != nil {
		oauthTok, err := mcpoauth.ResolveOutboundBearer(ctx, c.oauthTS)
		if err != nil {
			return fmt.Errorf("platform OAuth token: %w", err)
		}
		token = normalizeBearerToken(oauthTok)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	} else if c.requireAuth {
		return fmt.Errorf("missing bearer token for upstream request")
	}

	return nil
}

func (c *Client) resolveTenantID(ctx context.Context, tenantID string) string {
	resolvedTenant := strings.TrimSpace(tenantID)
	if resolvedTenant == "" {
		resolvedTenant = contextprop.TenantIDFromContext(ctx)
	}
	if resolvedTenant == "" {
		resolvedTenant = c.defaultTenantID
	}
	return strings.TrimSpace(resolvedTenant)
}

func (c *Client) endpoint(path string) (*url.URL, error) {
	if c.baseURL == "" {
		return nil, fmt.Errorf("upstream base url is required")
	}

	endpoint, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid upstream url: %w", err)
	}

	path = strings.TrimSpace(path)
	if path == "" {
		path = "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	endpoint.Path = path
	return endpoint, nil
}

func normalizeBearerToken(token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(token), "bearer ") {
		return strings.TrimSpace(token[7:])
	}
	return token
}

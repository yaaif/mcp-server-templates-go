// Package httpclient is a small JSON client for the service your tools call.
package httpclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/yaaif/mcp-server-templates-go/internal/platform/contextprop"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/toolkit"
)

const (
	maxResponseBytes = 8 << 20
	maxAttempts      = 3
)

// AuthMode selects the credential sent to the upstream service.
type AuthMode string

const (
	// AuthNone sends no credential.
	AuthNone AuthMode = "none"
	// AuthStatic sends Config.Token: a service credential for an external system.
	AuthStatic AuthMode = "static"
	// AuthPlatform sends the tenant API key (ymp-) bound to the request, or
	// Config.Token. Use it for YAA\F platform APIs.
	AuthPlatform AuthMode = "platform"
	// AuthUser sends the end user's own token. Use it only for a service that
	// accepts tokens issued for YAA\F; calls without a signed-in user fail.
	AuthUser AuthMode = "user"
)

// Config holds the client settings.
type Config struct {
	BaseURL string
	Auth    AuthMode
	Token   string
	Timeout time.Duration
}

// Client calls one upstream service.
type Client struct {
	base  *url.URL
	auth  AuthMode
	token string
	http  *http.Client
}

// New validates cfg and returns a Client.
func New(cfg Config) (*Client, error) {
	base, err := url.Parse(cfg.BaseURL)
	if err != nil || base.Host == "" || (base.Scheme != "http" && base.Scheme != "https") {
		return nil, fmt.Errorf("upstream base URL %q must be an absolute http(s) URL", cfg.BaseURL)
	}
	switch cfg.Auth {
	case AuthNone, AuthPlatform, AuthUser:
	case AuthStatic:
		if cfg.Token == "" {
			return nil, errors.New("static upstream auth needs a token")
		}
	default:
		return nil, fmt.Errorf("unknown upstream auth mode %q", cfg.Auth)
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 20 * time.Second
	}
	return &Client{
		base:  base,
		auth:  cfg.Auth,
		token: cfg.Token,
		http: &http.Client{
			Timeout: cfg.Timeout,
			// A redirect could carry the credential to another host.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

// GetJSON reads path below the base URL into out. Temporary failures are
// retried, because a GET is safe to repeat. Do not copy that to writes unless
// the upstream accepts an idempotency key.
func (c *Client) GetJSON(ctx context.Context, path string, query url.Values, out any) error {
	endpoint := c.base.JoinPath(path)
	endpoint.RawQuery = query.Encode()

	for attempt := 1; ; attempt++ {
		retry, err := c.getOnce(ctx, endpoint.String(), out)
		if err == nil || !retry || attempt == maxAttempts {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt) * 200 * time.Millisecond):
		}
	}
}

func (c *Client) getOnce(ctx context.Context, endpoint string, out any) (retry bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Accept", "application/json")
	if err := c.authorize(ctx, req); err != nil {
		return false, err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		return true, upstreamError("the upstream service could not be reached", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return true, upstreamError("the upstream response could not be read", err)
	}

	switch {
	case resp.StatusCode == http.StatusNotFound:
		return false, toolkit.Errorf(toolkit.CodeNotFound, "the requested record does not exist")
	case resp.StatusCode == http.StatusUnauthorized, resp.StatusCode == http.StatusForbidden:
		return false, toolkit.Errorf(toolkit.CodeDenied, "the upstream service refused access")
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		retry = resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
		// The body goes to the log only: it may hold internal details.
		return retry, upstreamError(fmt.Sprintf("the upstream service returned HTTP %d", resp.StatusCode), fmt.Errorf("body: %.500s", body))
	case len(body) > maxResponseBytes:
		return false, toolkit.Errorf(toolkit.CodeUpstream, "the upstream response is too large; narrow the request")
	}
	if err := json.Unmarshal(body, out); err != nil {
		return false, upstreamError("the upstream service returned invalid JSON", err)
	}
	return false, nil
}

func (c *Client) authorize(ctx context.Context, req *http.Request) error {
	caller := contextprop.CallerFrom(ctx)
	token := ""
	switch c.auth {
	case AuthStatic:
		token = c.token
	case AuthPlatform:
		if token = caller.PlatformKey; token == "" {
			token = c.token
		}
		if token == "" {
			return toolkit.Errorf(toolkit.CodeDenied, "no platform API key is bound to this MCP server")
		}
		req.Header.Set("X-Tenant-ID", caller.TenantID)
	case AuthUser:
		if token = caller.UserToken; token == "" {
			return toolkit.Errorf(toolkit.CodeDenied, "this tool needs a signed-in user")
		}
		req.Header.Set("X-Tenant-ID", caller.TenantID)
	}
	if token = strings.TrimSpace(token); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return nil
}

func upstreamError(message string, cause error) error {
	return &toolkit.Error{Code: toolkit.CodeUpstream, Message: message, Err: cause}
}

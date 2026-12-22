package server

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/yaaif/mcp-server-templates-go/internal/domain/tools"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/config"
)

const testToken = "inbound-secret"

// headers is a transport whose headers can change between requests.
type headers map[string]string

func (h headers) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	for key, value := range h {
		req.Header.Set(key, value)
	}
	return http.DefaultTransport.RoundTrip(req)
}

func testConfig() *config.Config {
	return &config.Config{
		ServiceName: "test", MCPServerName: "test", MCPServerVersion: "1.0.0",
		MCPPath: "/mcp", MCPStateless: true, MCPSSEEnabled: true, MCPSSEPath: "/sse",
		MCPToolTimeout: 5 * time.Second, MCPAuthBearerToken: testToken,
	}
}

func start(t *testing.T, cfg *config.Config, deps tools.Deps) (*httptest.Server, *Server) {
	t.Helper()
	srv := New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), deps)
	httpServer := httptest.NewServer(srv.Handler)
	t.Cleanup(func() {
		srv.CloseStreams()
		httpServer.Close()
	})
	return httpServer, srv
}

func connect(t *testing.T, transport mcp.Transport) *mcp.ClientSession {
	t.Helper()
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1"}, nil).Connect(t.Context(), transport, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func call(t *testing.T, session *mcp.ClientSession, name string, args any) (*mcp.CallToolResult, map[string]any) {
	t.Helper()
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}
	structured := map[string]any{}
	if result.StructuredContent != nil {
		raw, _ := json.Marshal(result.StructuredContent)
		if err := json.Unmarshal(raw, &structured); err != nil {
			t.Fatalf("structured content: %v", err)
		}
	}
	return result, structured
}

func text(result *mcp.CallToolResult) string {
	var parts []string
	for _, content := range result.Content {
		if item, ok := content.(*mcp.TextContent); ok {
			parts = append(parts, item.Text)
		}
	}
	return strings.Join(parts, "\n")
}

func TestBothTransportsServeTools(t *testing.T) {
	httpServer, srv := start(t, testConfig(), tools.Deps{Items: tools.SampleItems()})
	client := &http.Client{Transport: headers{"Authorization": "Bearer " + testToken, "X-Tenant-ID": "acme"}}

	for name, transport := range map[string]mcp.Transport{
		"streamable http":                &mcp.StreamableClientTransport{Endpoint: httpServer.URL + "/mcp", HTTPClient: client},
		"streamable http trailing slash": &mcp.StreamableClientTransport{Endpoint: httpServer.URL + "/mcp/", HTTPClient: client},
		"sse":                            &mcp.SSEClientTransport{Endpoint: httpServer.URL + "/sse", HTTPClient: client},
	} {
		t.Run(name, func(t *testing.T) {
			session := connect(t, transport)
			listed, err := session.ListTools(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(listed.Tools) != len(srv.ToolNames) {
				t.Fatalf("listed %d tools, registered %v", len(listed.Tools), srv.ToolNames)
			}
			for _, tool := range listed.Tools {
				if tool.Description == "" || tool.Annotations == nil || tool.OutputSchema == nil {
					t.Errorf("%s needs a description, annotations and an output schema", tool.Name)
				}
			}

			_, pong := call(t, session, "template_ping", nil)
			if pong["message"] != "pong" || pong["tenant_id"] != "acme" {
				t.Errorf("ping = %v", pong)
			}
			_, page := call(t, session, "template_list_items", map[string]any{"query": "g", "limit": 2})
			if items := page["items"].([]any); len(items) != 2 || page["next_cursor"] == nil {
				t.Errorf("first page = %v", page)
			}
			if result, _ := call(t, session, "template_echo", map[string]any{"text": ""}); !result.IsError || !strings.Contains(text(result), "INVALID_INPUT") {
				t.Errorf("empty echo = %q", text(result))
			}
			if result, _ := call(t, session, "template_echo", map[string]any{}); !result.IsError {
				t.Error("a missing required argument must be a tool error")
			}
		})
	}
}

// One session can carry calls for different tenants, so identity must come
// from each request and not from the request that opened the session.
func TestIdentityIsReadPerRequest(t *testing.T) {
	cfg := testConfig()
	cfg.MCPStateless = false
	httpServer, _ := start(t, cfg, tools.Deps{Items: tools.SampleItems()})
	sent := headers{"Authorization": "Bearer " + testToken, "X-Tenant-ID": "first"}
	session := connect(t, &mcp.StreamableClientTransport{
		Endpoint: httpServer.URL + "/mcp", HTTPClient: &http.Client{Transport: sent}, DisableStandaloneSSE: true,
	})
	if _, out := call(t, session, "template_ping", nil); out["tenant_id"] != "first" {
		t.Fatalf("tenant = %v", out["tenant_id"])
	}
	sent["X-Tenant-ID"] = "second"
	if _, out := call(t, session, "template_ping", nil); out["tenant_id"] != "second" {
		t.Fatalf("tenant = %v, want the tenant of this request", out["tenant_id"])
	}
}

func TestEndpointsRequireTheBearerToken(t *testing.T) {
	httpServer, _ := start(t, testConfig(), tools.Deps{})
	for _, path := range []string{"/mcp", "/mcp/", "/sse", "/sse/"} {
		resp, err := http.Get(httpServer.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s returned %d", path, resp.StatusCode)
		}
	}
	resp, err := http.Get(httpServer.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("/healthz returned %d", resp.StatusCode)
	}
}

type panickingStore struct{}

func (panickingStore) List(context.Context, string, string, int) (tools.ItemPage, error) {
	panic("database password is hunter2")
}

func TestPanicBecomesASafeToolError(t *testing.T) {
	httpServer, _ := start(t, testConfig(), tools.Deps{Items: panickingStore{}})
	client := &http.Client{Transport: headers{"Authorization": "Bearer " + testToken, "X-Request-ID": "req-42"}}
	session := connect(t, &mcp.StreamableClientTransport{Endpoint: httpServer.URL + "/mcp", HTTPClient: client})

	result, _ := call(t, session, "template_list_items", nil)
	if got := text(result); !result.IsError || !strings.Contains(got, "INTERNAL_ERROR") || !strings.Contains(got, "req-42") || strings.Contains(got, "hunter2") {
		t.Fatalf("result = %q", got)
	}
	if _, out := call(t, session, "template_ping", nil); out["message"] != "pong" {
		t.Fatal("the server must keep working after a panic")
	}
}

func TestCloseStreamsEndsSSE(t *testing.T) {
	httpServer, srv := start(t, testConfig(), tools.Deps{})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, httpServer.URL+"/sse", nil)
	req.Header.Set("Authorization", "Bearer "+testToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	reader := bufio.NewReader(resp.Body)
	if line, err := reader.ReadString('\n'); err != nil || !strings.HasPrefix(line, "event: endpoint") {
		t.Fatalf("first line %q, %v", line, err)
	}
	srv.CloseStreams()
	_, _ = io.Copy(io.Discard, reader)
	if ctx.Err() != nil {
		t.Fatal("the stream stayed open after CloseStreams")
	}
}

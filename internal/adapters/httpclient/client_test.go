package httpclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yaaif/mcp-server-templates-go/internal/platform/contextprop"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/toolkit"
)

func newClient(t *testing.T, auth AuthMode, token string, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := New(Config{BaseURL: server.URL + "/base", Auth: auth, Token: token})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestCredentialPerAuthMode(t *testing.T) {
	inbound := http.Header{}
	inbound.Set("Authorization", "Bearer inbound-secret")
	inbound.Set("X-Upstream-Authorization", "Bearer user-token")
	inbound.Set("X-YAAIF-Platform-Key", "ymp-bound")
	inbound.Set("X-Tenant-ID", "acme")
	ctx := contextprop.WithCaller(context.Background(), contextprop.CallerFromHeader(inbound))

	for _, test := range []struct {
		mode               AuthMode
		wantAuth, wantTent string
	}{
		{AuthNone, "", ""},
		{AuthStatic, "Bearer service-token", ""},
		{AuthPlatform, "Bearer ymp-bound", "acme"},
		{AuthUser, "Bearer user-token", "acme"},
	} {
		t.Run(string(test.mode), func(t *testing.T) {
			client := newClient(t, test.mode, "service-token", func(w http.ResponseWriter, r *http.Request) {
				if got := r.Header.Get("Authorization"); got != test.wantAuth {
					t.Errorf("Authorization = %q, want %q", got, test.wantAuth)
				}
				if got := r.Header.Get("X-Tenant-ID"); got != test.wantTent {
					t.Errorf("X-Tenant-ID = %q, want %q", got, test.wantTent)
				}
				if r.URL.Path != "/base/items" {
					t.Errorf("path = %q", r.URL.Path)
				}
				_, _ = w.Write([]byte(`{}`))
			})
			if err := client.GetJSON(ctx, "/items", nil, &struct{}{}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestUserModeNeedsAUser(t *testing.T) {
	client := newClient(t, AuthUser, "", func(http.ResponseWriter, *http.Request) { t.Error("the upstream must not be called") })
	var toolErr *toolkit.Error
	if err := client.GetJSON(context.Background(), "/items", nil, nil); !errors.As(err, &toolErr) || toolErr.Code != toolkit.CodeDenied {
		t.Fatalf("err = %v", err)
	}
}

func TestTemporaryFailureIsRetried(t *testing.T) {
	calls := 0
	client := newClient(t, AuthNone, "", func(w http.ResponseWriter, _ *http.Request) {
		if calls++; calls == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	var out struct{ OK bool }
	if err := client.GetJSON(context.Background(), "/items", nil, &out); err != nil || !out.OK || calls != 2 {
		t.Fatalf("err=%v out=%v calls=%d", err, out, calls)
	}
}

func TestUpstreamBodyIsNotShownToTheModel(t *testing.T) {
	client := newClient(t, AuthNone, "", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "stack trace with secrets", http.StatusBadRequest)
	})
	err := client.GetJSON(context.Background(), "/items", nil, nil)
	if err == nil || strings.Contains(err.Error(), "secrets") || !strings.Contains(err.Error(), "HTTP 400") {
		t.Fatalf("err = %v", err)
	}
	if cause := errors.Unwrap(err); cause == nil || !strings.Contains(cause.Error(), "secrets") {
		t.Fatalf("the log cause is missing: %v", cause)
	}
}

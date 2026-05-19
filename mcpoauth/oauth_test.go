package mcpoauth

import (
	"strings"
	"testing"
)

func TestOptionalPlatformOAuthTokenSource_disabledWhenTokenURLMissing(t *testing.T) {
	t.Parallel()
	ts, err := OptionalPlatformOAuthTokenSource(func(string) string { return "" }, "api://app/.default", nil)
	if err != nil {
		t.Fatal(err)
	}
	if ts != nil {
		t.Fatal("expected nil token source")
	}
}

func TestLoadPlatformOAuthFromEnv_ok(t *testing.T) {
	t.Parallel()
	env := map[string]string{
		EnvPlatformS2SOAuthTokenURL:     "https://idp.example/token",
		EnvPlatformS2SOAuthClientID:     "cid",
		EnvPlatformS2SOAuthClientSecret: "sec",
	}
	cfg, err := LoadPlatformOAuthFromEnv(func(k string) string { return env[k] }, "api://app/.default")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TokenURL == "" || cfg.ClientID == "" || len(cfg.Scopes) != 1 || cfg.Scopes[0] != "api://app/.default" {
		t.Fatalf("unexpected cfg: %+v", cfg)
	}
}

func TestOptionalPlatformOAuthTokenSource_errorsWhenPartial(t *testing.T) {
	t.Parallel()
	env := map[string]string{
		EnvPlatformS2SOAuthTokenURL: "https://idp.example/token",
		EnvPlatformS2SOAuthClientID: "cid",
	}
	_, err := OptionalPlatformOAuthTokenSource(func(k string) string { return env[k] }, "api://app/.default", nil)
	if err == nil || !strings.Contains(err.Error(), EnvPlatformS2SOAuthClientSecret) {
		t.Fatalf("expected error about client secret, got %v", err)
	}
}

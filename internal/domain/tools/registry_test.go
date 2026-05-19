package tools

import (
	"context"
	"testing"
)

func TestRegistrySchemasContainRequiredProperties(t *testing.T) {
	registry := NewRegistry(nil, Deps{})

	for _, def := range registry.Definitions() {
		rawProps, ok := def.InputSchema["properties"]
		if !ok {
			t.Fatalf("tool %q missing properties", def.Name)
		}
		props, ok := rawProps.(map[string]any)
		if !ok {
			t.Fatalf("tool %q properties has unexpected type %T", def.Name, rawProps)
		}

		for _, req := range def.Required {
			if _, exists := props[req]; !exists {
				t.Fatalf("tool %q schema missing required property %q", def.Name, req)
			}
		}
	}
}

func TestTemplateEchoHandler(t *testing.T) {
	registry := NewRegistry(nil, Deps{})

	var echo Definition
	found := false
	for _, def := range registry.Definitions() {
		if def.Name == "template_echo" {
			echo = def
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("template_echo definition not found")
	}

	summary, payload, err := echo.Handler(context.Background(), map[string]any{"text": "hello"})
	if err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if summary == "" {
		t.Fatalf("summary should not be empty")
	}
	if payload["text"] != "hello" {
		t.Fatalf("payload text mismatch: got %v", payload["text"])
	}
	if payload["length"] != 5 {
		t.Fatalf("payload length mismatch: got %v", payload["length"])
	}
}

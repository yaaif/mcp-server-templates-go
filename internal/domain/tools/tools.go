// Package tools holds this server's MCP tools. Replace the samples with your own.
package tools

import (
	"context"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/yaaif/mcp-server-templates-go/internal/platform/contextprop"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/toolkit"
)

// Instructions tell the model when to use this server.
const Instructions = "Sample YAA\\F MCP server. Use template_list_items to look up catalog items."

// Deps holds the clients the tools need. Add yours here and set them in main.
type Deps struct {
	Items ItemStore
}

// Register adds every tool to the server.
func Register(r *toolkit.Registrar, deps Deps) {
	toolkit.Add(r, &mcp.Tool{
		Name:        "template_ping",
		Title:       "Ping",
		Description: "Check that this MCP server is reachable. Returns the tenant the call was made for.",
		Annotations: readOnly(),
	}, ping)
	toolkit.Add(r, &mcp.Tool{
		Name:        "template_echo",
		Title:       "Echo text",
		Description: "Return the given text and its length in characters.",
		Annotations: readOnly(),
	}, echo)
	toolkit.Add(r, &mcp.Tool{
		Name:  "template_list_items",
		Title: "List catalog items",
		Description: "List catalog items, optionally filtered by name. Returns one page; " +
			"pass next_cursor back as cursor to read the next page.",
		Annotations: readOnly(),
	}, listItems(deps.Items))
}

// readOnly marks tools that change nothing. A tool that writes must say so:
// set DestructiveHint, and IdempotentHint when repeating a call is safe.
func readOnly() *mcp.ToolAnnotations {
	closedWorld := false
	return &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &closedWorld}
}

type pingInput struct {
	Message string `json:"message,omitempty" jsonschema:"text to return instead of pong"`
}

type pingOutput struct {
	Message   string    `json:"message"`
	TenantID  string    `json:"tenant_id,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

func ping(ctx context.Context, in pingInput) (string, pingOutput, error) {
	if in.Message == "" {
		in.Message = "pong"
	}
	out := pingOutput{
		Message:   in.Message,
		TenantID:  contextprop.CallerFrom(ctx).TenantID,
		Timestamp: time.Now().UTC(),
	}
	return "Ping result: " + in.Message, out, nil
}

type echoInput struct {
	Text string `json:"text" jsonschema:"text to return"`
}

type echoOutput struct {
	Text   string `json:"text"`
	Length int    `json:"length" jsonschema:"number of characters"`
}

func echo(_ context.Context, in echoInput) (string, echoOutput, error) {
	if in.Text == "" {
		return "", echoOutput{}, toolkit.Errorf(toolkit.CodeInvalidInput, "text must not be empty")
	}
	return "Echo completed.", echoOutput{Text: in.Text, Length: len([]rune(in.Text))}, nil
}

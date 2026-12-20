// Package mcp is devkit's MCP server: a second delivery adapter over the same
// use cases as the CLI. Each tool returns the JSON that the matching
// `--json` command prints.
package mcp

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/kevintherm/devkit/core/usecase"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type Deps struct {
	Inventory usecase.Inventory
	Services  usecase.Services
	Sites     usecase.Sites
	FTP       usecase.FTP
	Podman    usecase.Podman
}

// New builds a server with every devkit tool registered.
func New(d Deps, version string) *sdk.Server {
	server := sdk.NewServer(&sdk.Implementation{Name: "devkit", Title: "devkit", Version: version}, &sdk.ServerOptions{
		Instructions: "devkit manages local web servers, runtimes, databases and supporting services. " +
			"Read tools are safe; service, site, config and container tools change local state.",
	})
	addReadTools(server, d)
	addWriteTools(server, d)
	return server
}

// reply renders a use case result as `--json` text. A batch that failed part
// way still returns its per-item outcomes, flagged as an error.
func reply(value any, err error) (*sdk.CallToolResult, any, error) {
	if value == nil && err != nil {
		return nil, nil, err
	}
	data, marshalErr := json.MarshalIndent(value, "", "  ")
	if marshalErr != nil {
		return nil, nil, errors.Join(err, marshalErr)
	}
	result := &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: string(data)}}}
	if err != nil {
		result.IsError = true
		result.Content = append(result.Content, &sdk.TextContent{Text: err.Error()})
	}
	return result, nil, nil
}

// done is the reply for actions without a result value.
func done(err error) (*sdk.CallToolResult, any, error) {
	return reply(map[string]bool{"ok": err == nil}, err)
}

var readOnly = &sdk.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true}

func changes(destructive bool) *sdk.ToolAnnotations {
	return &sdk.ToolAnnotations{DestructiveHint: &destructive}
}

// handler adapts a typed use case call to the SDK's handler shape.
func handler[In any](call func(context.Context, In) (any, error)) sdk.ToolHandlerFor[In, any] {
	return func(ctx context.Context, _ *sdk.CallToolRequest, in In) (*sdk.CallToolResult, any, error) {
		value, err := call(ctx, in)
		if value == nil {
			return done(err)
		}
		return reply(value, err)
	}
}

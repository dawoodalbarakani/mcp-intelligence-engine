package mcpserver

import (
	"context"
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/dawoodalbarakani/mcp-intelligence-engine/internal/domain/capability"
)

type CapabilitySummary struct {
	Name        string `json:"name" jsonschema:"capability name"`
	Version     string `json:"version" jsonschema:"published capability version"`
	SourceID    string `json:"source_id" jsonschema:"registered source identifier"`
	Description string `json:"description" jsonschema:"capability description"`
}

type SearchInput struct {
	Query string `json:"query,omitempty" jsonschema:"optional case-insensitive search across capability name and description"`
	Limit int `json:"limit,omitempty" jsonschema:"maximum number of results; defaults to 20 and cannot exceed 100"`
}

type SearchOutput struct {
	Capabilities []CapabilitySummary `json:"capabilities"`
	Count        int                 `json:"count"`
}

type InspectInput struct {
	Name    string `json:"name" jsonschema:"exact capability name"`
	Version string `json:"version" jsonschema:"exact published version"`
}

type InspectOutput struct {
	Capability CapabilitySummary `json:"capability"`
}

func NewServer(registry *capability.Registry) (*mcp.Server, error) {
	if registry == nil {
		return nil, errors.New("capability registry is required")
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "momken-mcp-intelligence-engine",
		Version: "0.2.0",
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "capability.search",
		Description: "Search registered MCP capabilities. Discovery does not grant permission to execute a capability.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, input SearchInput) (*mcp.CallToolResult, SearchOutput, error) {
		limit := input.Limit
		if limit == 0 {
			limit = 20
		}
		if limit < 1 || limit > 100 {
			return nil, SearchOutput{}, fmt.Errorf("limit must be between 1 and 100")
		}

		matches := registry.Search(input.Query)
		if len(matches) > limit {
			matches = matches[:limit]
		}
		output := SearchOutput{Capabilities: make([]CapabilitySummary, 0, len(matches))}
		for _, item := range matches {
			output.Capabilities = append(output.Capabilities, summarize(item))
		}
		output.Count = len(output.Capabilities)
		return nil, output, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "capability.inspect",
		Description: "Inspect one exact registered capability version. This is read-only and does not authorize execution.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, input InspectInput) (*mcp.CallToolResult, InspectOutput, error) {
		item, ok := registry.Inspect(input.Name, input.Version)
		if !ok {
			return nil, InspectOutput{}, fmt.Errorf("capability %q version %q not found", input.Name, input.Version)
		}
		return nil, InspectOutput{Capability: summarize(item)}, nil
	})

	return server, nil
}

func summarize(item capability.Capability) CapabilitySummary {
	return CapabilitySummary{
		Name:        item.Name(),
		Version:     item.Version(),
		SourceID:    item.SourceID(),
		Description: item.Description(),
	}
}

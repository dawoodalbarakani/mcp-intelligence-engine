package main

import (
	"context"
	"log"

	domain "github.com/dawoodalbarakani/mcp-intelligence-engine/internal/domain/capability"
	mcpserver "github.com/dawoodalbarakani/mcp-intelligence-engine/internal/interfaces/mcpserver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	registry := domain.NewRegistry()
	server, err := mcpserver.NewServer(registry)
	if err != nil {
		log.Fatal(err)
	}
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}

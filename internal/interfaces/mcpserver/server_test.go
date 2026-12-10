package mcpserver

import (
	"testing"

	"github.com/dawoodalbarakani/mcp-intelligence-engine/internal/domain/capability"
)

func TestNewServerRejectsNilRegistry(t *testing.T) {
	if _, err := NewServer(nil); err == nil {
		t.Fatal("expected nil registry to be rejected")
	}
}

func TestNewServerBuildsMCPServer(t *testing.T) {
	server, err := NewServer(capability.NewRegistry())
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	if server == nil {
		t.Fatal("NewServer() returned a nil server")
	}
}

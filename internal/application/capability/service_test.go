package capability

import (
	"context"
	"testing"
	domain "github.com/dawoodalbarakani/mcp-intelligence-engine/internal/domain/capability"
)

type memoryRepository struct { items []domain.Capability }
func (r *memoryRepository) Save(_ context.Context, item domain.Capability) error { r.items = append(r.items, item); return nil }
func (r *memoryRepository) List(_ context.Context) ([]domain.Capability, error) { return append([]domain.Capability(nil), r.items...), nil }

func TestRegisterPersistsValidatedCapability(t *testing.T) {
	repo := &memoryRepository{}
	svc := NewService(repo)
	err := svc.Register(context.Background(), domain.Input{Name: "tasks.create", Version: "1.0.0", SourceID: "local-provider"})
	if err != nil { t.Fatalf("Register() error = %v", err) }
	if len(repo.items) != 1 { t.Fatalf("persisted %d capabilities, want 1", len(repo.items)) }
}

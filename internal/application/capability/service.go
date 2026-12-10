package capability

import (
	"context"
	domain "github.com/dawoodalbarakani/mcp-intelligence-engine/internal/domain/capability"
)

type Repository interface {
	Save(context.Context, domain.Capability) error
	List(context.Context) ([]domain.Capability, error)
}

type Service struct { repository Repository }
func NewService(repository Repository) *Service { return &Service{repository: repository} }
func (s *Service) Register(ctx context.Context, input domain.Input) error {
	item, err := domain.New(input)
	if err != nil { return err }
	return s.repository.Save(ctx, item)
}
func (s *Service) List(ctx context.Context) ([]domain.Capability, error) { return s.repository.List(ctx) }

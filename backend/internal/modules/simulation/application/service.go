package application

import (
	"context"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/domain"
)

type UseCases interface {
	Advance(ctx context.Context, input AdvanceInput) (*LifeState, error)
}

type Service struct {
	life LifeProvider
}

var _ UseCases = (*Service)(nil)

func NewService(life LifeProvider) *Service {
	return &Service{
		life: life,
	}
}

func (s *Service) Advance(ctx context.Context, input AdvanceInput) (*LifeState, error) {
	if input.CharacterID == "" {
		return nil, domain.ErrInvalidCharacterID
	}

	return s.life.AdvanceTurn(ctx, input.CharacterID)
}

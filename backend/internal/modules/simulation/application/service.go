package application

import (
	"context"
	"errors"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/domain"
)

var (
	ErrLifeNotFound = errors.New("life not found")
	ErrNoTurnSteps  = errors.New("no turn steps configured")
	ErrTurnConflict = errors.New("turn conflict")
)

type UseCases interface {
	Advance(ctx context.Context, input AdvanceInput) (*LifeState, error)
}

type Service struct {
	steps []TurnStep
}

var _ UseCases = (*Service)(nil)

func NewService(steps ...TurnStep) *Service {
	return &Service{
		steps: steps,
	}
}

func (s *Service) Advance(ctx context.Context, input AdvanceInput) (*LifeState, error) {
	if input.CharacterID == "" {
		return nil, domain.ErrInvalidCharacterID
	}

	if len(s.steps) == 0 {
		return nil, ErrNoTurnSteps
	}

	state := &TurnState{
		CharacterID:  input.CharacterID,
		ExpectedTurn: input.ExpectedTurn,
	}

	for _, step := range s.steps {
		if err := step.Execute(ctx, state); err != nil {
			return nil, err
		}
	}

	if state.Life == nil {
		return nil, ErrLifeNotFound
	}

	return state.Life, nil
}

package application

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/domain"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/clock"
)

var (
	ErrLifeNotFound  = errors.New("life not found")
	ErrNoTurnSteps   = errors.New("no turn steps configured")
	ErrTurnConflict  = errors.New("turn conflict")
)

type UseCases interface {
	Advance(ctx context.Context, input AdvanceInput) (*LifeState, error)
}

type Service struct {
	executions ExecutionRepository
	clock      clock.Clock
	steps      []TurnStep
}

var _ UseCases = (*Service)(nil)

func NewService(
	executions ExecutionRepository,
	clock clock.Clock,
	steps ...TurnStep,
) *Service {
	return &Service{
		executions: executions,
		clock:      clock,
		steps:      steps,
	}
}

func (s *Service) Advance(
	ctx context.Context,
	input AdvanceInput,
) (*LifeState, error) {
	if input.CharacterID == "" {
		return nil, domain.ErrInvalidCharacterID
	}

	if len(s.steps) == 0 {
		return nil, ErrNoTurnSteps
	}

	targetTurn := input.ExpectedTurn + 1
	now := s.clock.Now()

	execution := domain.NewTurnExecution(
		newExecutionID(),
		input.CharacterID,
		targetTurn,
		len(s.steps),
		now,
	)

	if err := s.executions.Create(ctx, execution); err != nil {
		if errors.Is(err, domain.ErrExecutionExists) {
			return nil, ErrTurnConflict
		}
		return nil, err
	}

	execution.Start(s.clock.Now())

	if err := s.executions.Save(ctx, execution); err != nil {
		return nil, err
	}

	state := &TurnState{
		CharacterID:  input.CharacterID,
		ExpectedTurn: input.ExpectedTurn,
	}

	for i, step := range s.steps {
		if err := step.Execute(ctx, state); err != nil {
			execution.Fail(s.clock.Now())

			if saveErr := s.executions.Save(ctx, execution); saveErr != nil {
				return nil, fmt.Errorf(
					"step failed: %w; saving execution status failed: %v",
					err,
					saveErr,
				)
			}

			return nil, err
		}

		execution.CurrentStep = i + 1
		execution.UpdatedAt = s.clock.Now()

		if err := s.executions.Save(ctx, execution); err != nil {
			return nil, err
		}
	}

	if state.Life == nil {
		execution.Fail(s.clock.Now())
		_ = s.executions.Save(ctx, execution)
		return nil, ErrLifeNotFound
	}

	execution.Complete(s.clock.Now())

	if err := s.executions.Save(ctx, execution); err != nil {
		return nil, err
	}

	return state.Life, nil
}

func newExecutionID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
package application

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/domain"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/clock"
)

var (
	ErrLifeNotFound = errors.New("life not found")
	ErrNoTurnSteps  = errors.New("no turn steps configured")
	ErrTurnConflict = errors.New("turn conflict")
)

const executionLeaseDuration = 2 * time.Minute

type UseCases interface {
	Advance(ctx context.Context, input AdvanceInput) (*LifeState, error)
}

type Service struct {
	executions ExecutionRepository
	clock      clock.Clock
	steps      []TurnStep
}

var _ UseCases = (*Service)(nil)

func NewService(executions ExecutionRepository, clock clock.Clock, steps ...TurnStep) *Service {
	return &Service{
		executions: executions,
		clock:      clock,
		steps:      steps,
	}
}

func (s *Service) Advance(ctx context.Context, input AdvanceInput) (*LifeState, error) {
	if input.CharacterID == "" {
		return nil, domain.ErrInvalidCharacterID
	}

	if input.ExpectedTurn == ^uint64(0) {
		return nil, domain.ErrInvalidTurn
	}

	if len(s.steps) == 0 {
		return nil, ErrNoTurnSteps
	}

	targetTurn := input.ExpectedTurn + 1

	execution, err := s.getOrCreateExecution(ctx, input.CharacterID, targetTurn)
	if err != nil {
		return nil, err
	}

	if execution.Status == domain.ExecutionCompleted {
		return toLifeState(execution.Result)
	}

	if execution.TotalSteps != len(s.steps) {
		return nil, fmt.Errorf(
			"execution step count mismatch: stored=%d configured=%d",
			execution.TotalSteps,
			len(s.steps),
		)
	}

	ownerID, err := newExecutionID()
	if err != nil {
		return nil, fmt.Errorf("generate execution owner id: %w", err)
	}

	now := s.clock.Now()
	leaseUntil := now.Add(executionLeaseDuration)

	claimed, err := s.executions.Claim(
		ctx,
		execution.ID,
		ownerID,
		now,
		leaseUntil,
	)
	if err != nil {
		return nil, err
	}

	if !claimed {
		return nil, ErrTurnConflict
	}

	execution.Start(ownerID, now, leaseUntil)

	state := &TurnState{
		CharacterID:  input.CharacterID,
		ExpectedTurn: input.ExpectedTurn,
		ExecutionID:  execution.ID,
	}

	if execution.CurrentStep < 0 ||
		execution.CurrentStep > len(s.steps) {
		return nil, fmt.Errorf(
			"invalid execution step: current=%d total=%d",
			execution.CurrentStep,
			len(s.steps),
		)
	}

	for i := execution.CurrentStep; i < len(s.steps); i++ {
		if err := ctx.Err(); err != nil {
			return nil, s.failExecution(ctx, execution.ID, ownerID, err)
		}

		if err := s.steps[i].Execute(ctx, state); err != nil {
			return nil, s.failExecution(ctx, execution.ID, ownerID, err)
		}

		now = s.clock.Now()
		leaseUntil = now.Add(executionLeaseDuration)

		if err := s.executions.SaveProgress(
			ctx,
			execution.ID,
			ownerID,
			i,
			i+1,
			now,
			leaseUntil,
		); err != nil {
			return nil, err
		}

		execution.CurrentStep = i + 1
		execution.UpdatedAt = now
		execution.LeaseUntil = &leaseUntil
	}

	if state.Life == nil {
		return nil, s.failExecution(ctx, execution.ID, ownerID, ErrLifeNotFound)
	}

	result := &domain.TurnResult{
		CharacterID: state.Life.CharacterID,
		Age:         state.Life.Age,
		Turn:        state.Life.Turn,
		Year:        state.Life.Year,
		Month:       state.Life.Month,
		Day:         state.Life.Day,
	}

	now = s.clock.Now()

	if err := s.executions.Complete(
		ctx,
		execution.ID,
		ownerID,
		result,
		now,
	); err != nil {
		return nil, err
	}

	execution.Complete(result, now)

	return toLifeState(result)
}

func (s *Service) getOrCreateExecution(ctx context.Context, characterID string, targetTurn uint64) (*domain.TurnExecution, error) {
	execution, err := s.executions.GetByCharacterAndTargetTurn(
		ctx,
		characterID,
		targetTurn,
	)
	if err != nil {
		return nil, err
	}

	if execution != nil {
		return execution, nil
	}

	id, err := newExecutionID()
	if err != nil {
		return nil, fmt.Errorf("generate execution id: %w", err)
	}

	execution = domain.NewTurnExecution(
		id,
		characterID,
		targetTurn,
		len(s.steps),
		s.clock.Now(),
	)

	if err := s.executions.Create(ctx, execution); err != nil {
		if !errors.Is(err, domain.ErrExecutionExists) {
			return nil, err
		}

		// Another request created this execution concurrently.
		execution, err = s.executions.GetByCharacterAndTargetTurn(
			ctx,
			characterID,
			targetTurn,
		)
		if err != nil {
			return nil, err
		}
		if execution == nil {
			return nil, ErrTurnConflict
		}
	}

	return execution, nil
}

func (s *Service) failExecution(ctx context.Context, executionID string, ownerID string, cause error) error {
	failCtx := ctx

	if ctx.Err() != nil {
		var cancel context.CancelFunc
		failCtx, cancel = context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()
	}

	if err := s.executions.Fail(
		failCtx,
		executionID,
		ownerID,
		s.clock.Now(),
	); err != nil {
		return fmt.Errorf(
			"execution failed: %w; saving failure status failed: %v",
			cause,
			err,
		)
	}

	return cause
}

func toLifeState(result *domain.TurnResult) (*LifeState, error) {
	if result == nil {
		return nil, ErrLifeNotFound
	}

	return &LifeState{
		CharacterID: result.CharacterID,
		Age:         result.Age,
		Turn:        result.Turn,
		Year:        result.Year,
		Month:       result.Month,
		Day:         result.Day,
	}, nil
}

func newExecutionID() (string, error) {
	b := make([]byte, 16)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}

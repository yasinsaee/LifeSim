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
	ErrLifeNotFound        = errors.New("life not found")
	ErrNoTurnSteps         = errors.New("no turn steps configured")
	ErrTurnConflict        = errors.New("turn conflict")
	ErrChoiceNotSelected   = errors.New("event choice not selected")
	ErrExecutionNotWaiting = errors.New("execution is not waiting for choices")
)

const executionLeaseDuration = 2 * time.Minute

type UseCases interface {
	Advance(ctx context.Context, input AdvanceInput) (*TurnResponse, error)
	Resume(ctx context.Context, input ResumeInput) (*TurnResponse, error)
}

type Service struct {
	executions ExecutionRepository
	choices    ChoiceProvider
	events     EventProvider
	clock      clock.Clock
	steps      []TurnStep
}

func NewService(
	executions ExecutionRepository,
	choiceProvider ChoiceProvider,
	eventProvider EventProvider,
	systemClock clock.Clock,
	steps ...TurnStep,
) *Service {
	return &Service{
		executions: executions,
		choices:    choiceProvider,
		events:     eventProvider,
		clock:      systemClock,
		steps:      steps,
	}
}

var _ UseCases = (*Service)(nil)

func (s *Service) Advance(
	ctx context.Context,
	input AdvanceInput,
) (*TurnResponse, error) {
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
		return completedResponse(execution.Result), nil
	}

	if execution.Status == domain.ExecutionWaitingForChoices {
		return s.waitingResponse(ctx, execution.State)
	}

	if execution.TotalSteps != len(s.steps) {
		return nil, fmt.Errorf(
			"execution step count mismatch: stored=%d configured=%d",
			execution.TotalSteps,
			len(s.steps),
		)
	}

	return s.run(ctx, execution, input.ExpectedTurn, nil)
}

func (s *Service) Resume(
	ctx context.Context,
	input ResumeInput,
) (*TurnResponse, error) {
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

	execution, err := s.executions.GetByCharacterAndTargetTurn(
		ctx,
		input.CharacterID,
		targetTurn,
	)
	if err != nil {
		return nil, err
	}

	if execution == nil {
		return nil, ErrExecutionNotWaiting
	}

	if execution.Status == domain.ExecutionCompleted {
		return completedResponse(execution.Result), nil
	}

	if execution.Status != domain.ExecutionWaitingForChoices {
		return nil, ErrTurnConflict
	}

	if execution.State == nil || execution.State.PendingEvent == nil {
		return nil, ErrExecutionNotWaiting
	}

	if execution.State.Life == nil {
		return nil, ErrLifeNotFound
	}

	pending := execution.State.PendingEvent

	selected, err := s.choices.GetSelectedChoice(
		ctx,
		execution.State.Life.ID,
		pending.EventID,
		pending.Turn,
	)
	if err != nil {
		return nil, err
	}

	if selected == nil {
		return s.waitingResponse(ctx, execution.State)
	}

	return s.run(ctx, execution, input.ExpectedTurn, selected)
}

func (s *Service) run(
	ctx context.Context,
	execution *domain.TurnExecution,
	expectedTurn uint64,
	selectedChoice *SelectedChoice,
) (*TurnResponse, error) {
	if execution.CurrentStep < 0 ||
		execution.CurrentStep > len(s.steps) {
		return nil, fmt.Errorf(
			"invalid execution step: current=%d total=%d",
			execution.CurrentStep,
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

	state := restoreTurnState(execution, expectedTurn)
	state.SelectedChoice = selectedChoice
	for i := execution.CurrentStep; i < len(s.steps); i++ {
		if err := ctx.Err(); err != nil {
			return nil, s.failExecution(ctx, execution.ID, ownerID, err)
		}

		if err := s.steps[i].Execute(ctx, state); err != nil {
			return nil, s.failExecution(ctx, execution.ID, ownerID, err)
		}

		now = s.clock.Now()
		leaseUntil = now.Add(executionLeaseDuration)

		persistedState := toExecutionState(state)

		if err := s.executions.SaveProgress(
			ctx,
			execution.ID,
			ownerID,
			i,
			i+1,
			persistedState,
			now,
			leaseUntil,
		); err != nil {
			return nil, err
		}

		execution.CurrentStep = i + 1
		execution.State = persistedState
		execution.UpdatedAt = now
		execution.LeaseUntil = &leaseUntil

		if state.PendingEvent != nil && state.SelectedChoice == nil {
			if err := s.executions.WaitForChoices(
				ctx,
				execution.ID,
				ownerID,
				toExecutionState(state),
				now,
			); err != nil {
				return nil, err
			}

			execution.WaitForChoices(now)

			return s.waitingResponse(ctx, toExecutionState(state))
		}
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

	return completedResponse(result), nil
}

func restoreTurnState(
	execution *domain.TurnExecution,
	expectedTurn uint64,
) *TurnState {
	state := &TurnState{
		CharacterID:  execution.CharacterID,
		ExpectedTurn: expectedTurn,
		ExecutionID:  execution.ID,
	}

	if execution.State == nil {
		return state
	}

	if execution.State.Life != nil {
		life := execution.State.Life

		state.Life = &LifeState{
			ID:          execution.State.Life.ID,
			CharacterID: life.CharacterID,
			Age:         life.Age,
			Turn:        life.Turn,
			Year:        life.Year,
			Month:       life.Month,
			Day:         life.Day,
		}
	}

	if execution.State.PendingEvent != nil {
		event := execution.State.PendingEvent

		state.PendingEvent = &PendingEvent{
			EventID: event.EventID,
			Turn:    event.Turn,
		}
	}

	return state
}

func toExecutionState(state *TurnState) *domain.ExecutionState {
	result := &domain.ExecutionState{}

	if state.Life != nil {
		result.Life = &domain.LifeState{
			ID:          state.Life.ID,
			CharacterID: state.Life.CharacterID,
			Age:         state.Life.Age,
			Turn:        state.Life.Turn,
			Year:        state.Life.Year,
			Month:       state.Life.Month,
			Day:         state.Life.Day,
		}
	}

	if state.PendingEvent != nil {
		result.PendingEvent = &domain.PendingEvent{
			EventID: state.PendingEvent.EventID,
			Turn:    state.PendingEvent.Turn,
		}
	}

	return result
}

func (s *Service) getOrCreateExecution(
	ctx context.Context,
	characterID string,
	targetTurn uint64,
) (*domain.TurnExecution, error) {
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

func (s *Service) failExecution(
	ctx context.Context,
	executionID string,
	ownerID string,
	cause error,
) error {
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

func completedResponse(result *domain.TurnResult) *TurnResponse {
	if result == nil {
		return nil
	}

	return &TurnResponse{
		Status: TurnStatusCompleted,
		Life: &LifeState{
			CharacterID: result.CharacterID,
			Age:         result.Age,
			Turn:        result.Turn,
			Year:        result.Year,
			Month:       result.Month,
			Day:         result.Day,
		},
	}
}

func (s *Service) waitingResponse(
	ctx context.Context,
	state *domain.ExecutionState,
) (*TurnResponse, error) {
	if state == nil || state.Life == nil || state.PendingEvent == nil {
		return nil, ErrExecutionNotWaiting
	}

	event, err := s.events.GetEventDetails(ctx, state.PendingEvent.EventID)
	if err != nil {
		return nil, err
	}

	if event == nil {
		return nil, ErrExecutionNotWaiting
	}

	return &TurnResponse{
		Status: TurnStatusWaitingForChoices,
		Life: &LifeState{
			ID:          state.Life.ID,
			CharacterID: state.Life.CharacterID,
			Age:         state.Life.Age,
			Turn:        state.Life.Turn,
			Year:        state.Life.Year,
			Month:       state.Life.Month,
			Day:         state.Life.Day,
		},
		PendingEvent: event,
	}, nil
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
	value := make([]byte, 16)

	if _, err := rand.Read(value); err != nil {
		return "", err
	}

	return hex.EncodeToString(value), nil
}

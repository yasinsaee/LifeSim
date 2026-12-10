package application

import (
	"context"
	"time"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/domain"
)

type TurnStep interface {
	Execute(ctx context.Context, state *TurnState) error
}

type ExecutionRepository interface {
	Create(ctx context.Context, execution *domain.TurnExecution) error

	GetByCharacterAndTargetTurn(
		ctx context.Context,
		characterID string,
		targetTurn uint64,
	) (*domain.TurnExecution, error)

	Claim(
		ctx context.Context,
		executionID string,
		ownerID string,
		now time.Time,
		leaseUntil time.Time,
	) (bool, error)

	SaveProgress(
		ctx context.Context,
		executionID string,
		ownerID string,
		expectedStep int,
		nextStep int,
		state *domain.ExecutionState,
		now time.Time,
		leaseUntil time.Time,
	) error

	WaitForChoices(
		ctx context.Context,
		executionID string,
		ownerID string,
		state *domain.ExecutionState,
		now time.Time,
	) error

	Fail(
		ctx context.Context,
		executionID string,
		ownerID string,
		now time.Time,
	) error

	Complete(
		ctx context.Context,
		executionID string,
		ownerID string,
		result *domain.TurnResult,
		now time.Time,
	) error
}

type EventProvider interface {
	SelectEligibleEvent(
		ctx context.Context,
		executionID string,
		age uint16,
	) (*PendingEvent, error)

	GetEventDetails(
		ctx context.Context,
		eventID string,
	) (*EventDetails, error)
}

type ChoiceProvider interface {
	GetSelectedChoice(
		ctx context.Context,
		lifeID string,
		eventID string,
		turn uint64,
	) (*SelectedChoice, error)
}

type EffectProvider interface {
	Apply(
		ctx context.Context,
		input EffectInput,
	) error
}

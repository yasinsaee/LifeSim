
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
		now time.Time,
		leaseUntil time.Time,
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

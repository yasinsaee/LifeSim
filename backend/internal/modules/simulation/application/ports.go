package application

import (
	"context"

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
	Save(ctx context.Context, execution *domain.TurnExecution) error
}


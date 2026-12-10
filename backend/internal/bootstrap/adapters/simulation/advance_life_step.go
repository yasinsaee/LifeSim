package simulationadapter

import (
	"context"
	"errors"

	lifeapp "github.com/yasinsaee/LifeSim/backend/internal/modules/life/application"
	simulationapp "github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/application"
)

type AdvanceLifeStep struct {
	life lifeapp.UseCases
}

func NewAdvanceLifeStep(life lifeapp.UseCases) *AdvanceLifeStep {
	return &AdvanceLifeStep{
		life: life,
	}
}

func (s *AdvanceLifeStep) Execute(
	ctx context.Context,
	state *simulationapp.TurnState,
) error {
	life, err := s.life.AdvanceTurn(
		ctx,
		lifeapp.AdvanceTurnInput{
			CharacterID:  state.CharacterID,
			ExpectedTurn: state.ExpectedTurn,
			ExecutionID:  state.ExecutionID,
		},
	)

	if err != nil {
		if errors.Is(err, lifeapp.ErrTurnConflict) {
			return simulationapp.ErrTurnConflict
		}

		return err
	}

	if life == nil {
		return simulationapp.ErrLifeNotFound
	}

	state.Life = &simulationapp.LifeState{
		ID:          life.ID,
		CharacterID: life.CharacterID,
		Age:         life.Age,
		Turn:        life.Turn,
		Year:        life.CurrentDate.Year,
		Month:       life.CurrentDate.Month,
		Day:         life.CurrentDate.Day,
	}

	return nil
}

var _ simulationapp.TurnStep = (*AdvanceLifeStep)(nil)
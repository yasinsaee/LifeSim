package lifeadapter

import (
	"context"

	lifeapp "github.com/yasinsaee/LifeSim/backend/internal/modules/life/application"
	simulationapp "github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/application"
)

type SimulationProvider struct {
	life lifeapp.UseCases
}

func NewSimulationProvider(life lifeapp.UseCases) *SimulationProvider {
	return &SimulationProvider{
		life: life,
	}
}

func (a *SimulationProvider) AdvanceTurn(ctx context.Context, characterID string) (*simulationapp.LifeState, error) {
	life, err := a.life.AdvanceTurn(
		ctx,
		lifeapp.AdvanceTurnInput{
			CharacterID: characterID,
		},
	)
	if err != nil {
		return nil, err
	}

	if life == nil {
		return nil, nil
	}

	return &simulationapp.LifeState{
		CharacterID: life.CharacterID,
		Age:         life.Age,
		Turn:        life.Turn,
		Year:        life.CurrentDate.Year,
		Month:       life.CurrentDate.Month,
		Day:         life.CurrentDate.Day,
	}, nil
}

var _ simulationapp.LifeProvider = (*SimulationProvider)(nil)

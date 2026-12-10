package simulationadapter

import (
	"context"
	"errors"

	lifeapp "github.com/yasinsaee/LifeSim/backend/internal/modules/life/application"
	lifedomain "github.com/yasinsaee/LifeSim/backend/internal/modules/life/domain"
	simulationapp "github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/application"
)

type EffectProvider struct {
	life lifeapp.UseCases
}

func NewEffectProvider(life lifeapp.UseCases) *EffectProvider {
	return &EffectProvider{
		life: life,
	}
}

func (p *EffectProvider) Apply(
	ctx context.Context,
	input simulationapp.EffectInput,
) error {
	_, err := p.life.ApplyEffect(
		ctx,
		lifeapp.ApplyEffectInput{
			CharacterID:  input.CharacterID,
			ExpectedTurn: input.ExpectedTurn,
			EffectID:     input.EffectID,
			Delta: lifedomain.Delta{
				Health:    input.Effect.Health,
				Happiness: input.Effect.Happiness,
				Smarts:    input.Effect.Smarts,
				Looks:     input.Effect.Looks,
			},
			Money: input.Effect.Money,
			Note:  input.Note,
		},
	)

	if errors.Is(err, lifeapp.ErrTurnConflict) {
		return simulationapp.ErrTurnConflict
	}

	if errors.Is(err, lifeapp.ErrLifeNotFound) {
		return simulationapp.ErrLifeNotFound
	}

	return err
}

var _ simulationapp.EffectProvider = (*EffectProvider)(nil)
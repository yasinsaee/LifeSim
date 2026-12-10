package playerchoiceadapter

import (
	"context"
	"errors"

	lifeapp "github.com/yasinsaee/LifeSim/backend/internal/modules/life/application"
	playerchoiceapp "github.com/yasinsaee/LifeSim/backend/internal/modules/playerchoice/application"
)

type LifeProvider struct {
	lives lifeapp.UseCases
}

func NewLifeProvider(lives lifeapp.UseCases) *LifeProvider {
	return &LifeProvider{
		lives: lives,
	}
}

func (p *LifeProvider) GetInfo(ctx context.Context, characterID string) (*playerchoiceapp.LifeInfo, error) {
	life, err := p.lives.Get(ctx, characterID)
	if err != nil {
		if errors.Is(err, lifeapp.ErrLifeNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &playerchoiceapp.LifeInfo{
		ID:          life.ID,
		CharacterID: life.CharacterID,
		Age:         life.Age,
		Turn:        life.Turn,
	}, nil
}

var _ playerchoiceapp.LifeProvider = (*LifeProvider)(nil)

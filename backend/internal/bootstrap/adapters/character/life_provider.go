package characteradapter

import (
	"context"

	characterapp "github.com/yasinsaee/LifeSim/backend/internal/modules/character/application"
	lifeapp "github.com/yasinsaee/LifeSim/backend/internal/modules/life/application"
)

type LifeProvider struct {
	characters characterapp.UseCases
}

func NewLifeProvider(characters characterapp.UseCases) *LifeProvider {
	return &LifeProvider{
		characters: characters,
	}
}

func (a *LifeProvider) GetInfo(ctx context.Context, characterID string) (*lifeapp.CharacterInfo, error) {
	character, err := a.characters.Get(ctx, characterID)
	if err != nil {
		return nil, err
	}

	if character == nil {
		return nil, nil
	}

	return &lifeapp.CharacterInfo{
		ID:        character.ID,
		BirthDate: character.BirthDate,
	}, nil
}

var _ lifeapp.CharacterProvider = (*LifeProvider)(nil)

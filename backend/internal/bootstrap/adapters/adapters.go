package adapters

import (
	characteradapter "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/adapters/character"
	characterapp "github.com/yasinsaee/LifeSim/backend/internal/modules/character/application"
	lifeapp "github.com/yasinsaee/LifeSim/backend/internal/modules/life/application"
)

func NewCharacterProvider(characters characterapp.UseCases) lifeapp.CharacterProvider {
	return characteradapter.NewLifeProvider(characters)
}

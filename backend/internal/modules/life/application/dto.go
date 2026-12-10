package application

import "github.com/yasinsaee/LifeSim/backend/internal/modules/life/domain"

type CreateLifeInput struct {
	ID          string
	CharacterID string
}

type AdvanceTurnInput struct {
	CharacterID  string
	ExpectedTurn uint64
	ExecutionID  string
}

type EndLifeInput struct {
	CharacterID string
}

type ApplyEffectInput struct {
	CharacterID  string
	ExpectedTurn uint64
	EffectID     string
	Delta        domain.Delta
	Money        int64
	Note         string
}

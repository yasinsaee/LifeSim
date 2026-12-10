package application

import "github.com/yasinsaee/LifeSim/backend/internal/modules/life/domain"

type CreateLifeInput struct {
	ID          string
	CharacterID string
	CurrentDate domain.Date
}

type AdvanceTurnInput struct {
	CharacterID string
}

type EndLifeInput struct {
	CharacterID string
}

package application

type CreateLifeInput struct {
	ID          string
	CharacterID string
}

type AdvanceTurnInput struct {
	CharacterID string
}

type EndLifeInput struct {
	CharacterID string
}

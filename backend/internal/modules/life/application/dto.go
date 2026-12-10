package application

type CreateLifeInput struct {
	ID          string
	CharacterID string
}

type AdvanceTurnInput struct {
	CharacterID  string
	ExpectedTurn uint64
}

type EndLifeInput struct {
	CharacterID string
}

package application

type LifeState struct {
	CharacterID string
	Age         uint16
	Turn        uint64
	Year        int
	Month       int
	Day         int
}

type TurnState struct {
	CharacterID string
	Life        *LifeState
}

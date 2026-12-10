
package application

type AdvanceInput struct {
	CharacterID  string
	ExpectedTurn uint64
}

type TurnState struct {
	CharacterID  string
	ExpectedTurn uint64
	ExecutionID  string
	Life         *LifeState
}

type LifeState struct {
	CharacterID string
	Age         uint16
	Turn        uint64
	Year        int
	Month       int
	Day         int
}

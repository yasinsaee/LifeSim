package application

import "context"

type TurnStep interface {
	Execute(ctx context.Context, state *TurnState) error
}

type AdvanceInput struct {
	CharacterID  string
	ExpectedTurn uint64
}

type TurnState struct {
	CharacterID  string
	ExpectedTurn uint64
	Life         *LifeState
}
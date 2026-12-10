package application

import "context"

type TurnStep interface {
	Execute(ctx context.Context, state *TurnState) error
}

type AdvanceInput struct {
	CharacterID string
}

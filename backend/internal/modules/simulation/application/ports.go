package application

import (
	"context"
)

type LifeState struct {
	CharacterID string
	Age         uint16
	Turn        uint64
	Year        int
	Month       int
	Day         int
}

type LifeProvider interface {
	AdvanceTurn(ctx context.Context, characterID string) (*LifeState, error)
}

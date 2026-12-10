package application

import (
	"context"

	evdomain "github.com/yasinsaee/LifeSim/backend/internal/modules/event/domain"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/playerchoice/domain"
)

type Repository interface {
	Create(ctx context.Context, choice *domain.PlayerChoice) error
	GetByLifeEventTurn(
		ctx context.Context,
		lifeID string,
		eventID string,
		turn uint64,
	) (*domain.PlayerChoice, error)
}

type EventProvider interface {
	GetByID(ctx context.Context, id string) (*evdomain.Event, error)
}

type LifeInfo struct {
	ID          string
	CharacterID string
	Age         uint16
	Turn        uint64
}

type LifeProvider interface {
	GetInfo(ctx context.Context, characterID string) (*LifeInfo, error)
}

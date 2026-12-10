package application

import (
	"context"
	"time"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/life/domain"
)

type Repository interface {
	Create(ctx context.Context, life *domain.Life) error
	GetByCharacterID(ctx context.Context, characterID string) (*domain.Life, error)
	Save(ctx context.Context, life *domain.Life) error
	SaveIfStateMatches(ctx context.Context, life *domain.Life, expectedTurn uint64, expectedStatus domain.Status) error
}
type CharacterInfo struct {
	ID        string
	BirthDate time.Time
}

type CharacterProvider interface {
	GetInfo(ctx context.Context, characterID string) (*CharacterInfo, error)
}

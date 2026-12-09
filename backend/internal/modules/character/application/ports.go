package application

import (
	"context"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/character/domain"
)

type Repository interface {
	Create(ctx context.Context, c *domain.Character) error
	Get(ctx context.Context, id string) (*domain.Character, error)
	Save(ctx context.Context, c *domain.Character) error
}

type UseCases interface {
	Create(ctx context.Context, in CreateInput) (*domain.Character, error)
	Get(ctx context.Context, id string) (*domain.Character, error)
	AgeUp(ctx context.Context, id string) (*domain.Character, error)
	ApplyEffect(ctx context.Context, id string, in EffectInput) (*domain.Character, error)
}

type CreateInput struct {
	Name   string
	Gender string
}

type EffectInput struct {
	Delta domain.Delta
	Money int
	Note  string
}

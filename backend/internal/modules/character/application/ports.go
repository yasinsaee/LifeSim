
package application

import (
	"context"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/character/domain"
)

type Repository interface {
	Create(ctx context.Context, character *domain.Character) error
	Get(ctx context.Context, id string) (*domain.Character, error)
}

type UseCases interface {
	Create(ctx context.Context, input CreateInput) (*domain.Character, error)
	Get(ctx context.Context, id string) (*domain.Character, error)
}

type CreateInput struct {
	Name   string
	Gender string
}

package application

import (
	"context"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/event/domain"
)

type Repository interface {
	Create(ctx context.Context, event *domain.Event) error
	GetByID(ctx context.Context, id string) (*domain.Event, error)
	GetByCode(ctx context.Context, code string) (*domain.Event, error)
	List(ctx context.Context, filter ListFilter) ([]*domain.Event, error)
	Update(ctx context.Context, event *domain.Event) error
	Delete(ctx context.Context, id string) error
}

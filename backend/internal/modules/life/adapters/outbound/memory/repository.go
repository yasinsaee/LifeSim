package memory

import (
	"context"
	"sync"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/life/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/life/domain"
)

type Repository struct {
	mu    sync.RWMutex
	lives map[string]domain.Life
}

var _ application.Repository = (*Repository)(nil)

func NewRepository() *Repository {
	return &Repository{
		lives: make(map[string]domain.Life),
	}
}

func (r *Repository) Create(ctx context.Context, life *domain.Life) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.lives[life.CharacterID]; exists {
		return application.ErrLifeExists
	}

	r.lives[life.CharacterID] = *life
	return nil
}

func (r *Repository) GetByCharacterID(ctx context.Context, characterID string) (*domain.Life, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	life, exists := r.lives[characterID]
	if !exists {
		return nil, nil
	}

	copy := life
	return &copy, nil
}

func (r *Repository) Save(ctx context.Context, life *domain.Life) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.lives[life.CharacterID]; !exists {
		return application.ErrLifeNotFound
	}

	r.lives[life.CharacterID] = *life
	return nil
}

func (r *Repository) SaveIfStateMatches(ctx context.Context, life *domain.Life, expectedTurn uint64, expectedStatus domain.Status) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	current, exists := r.lives[life.CharacterID]
	if !exists {
		return application.ErrLifeNotFound
	}

	if current.Turn != expectedTurn || current.Status != expectedStatus {
		return application.ErrTurnConflict
	}

	r.lives[life.CharacterID] = *life
	return nil
}

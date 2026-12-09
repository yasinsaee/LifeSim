// Package memory is an in-memory application.Repository for tests and for
// running the game without any database. Data is lost on restart.
package memory

import (
	"context"
	"slices"
	"sync"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/character/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/character/domain"
)

type Repository struct {
	mu sync.RWMutex
	m  map[string]domain.Character
}

var _ application.Repository = (*Repository)(nil)

func NewRepository() *Repository {
	return &Repository{m: map[string]domain.Character{}}
}

func (r *Repository) Create(_ context.Context, c *domain.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[c.ID] = clone(c)
	return nil
}

func (r *Repository) Get(_ context.Context, id string) (*domain.Character, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	stored, ok := r.m[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	c := clone(&stored)
	return &c, nil
}

func (r *Repository) Save(_ context.Context, c *domain.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cur, ok := r.m[c.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if cur.Version != c.Version {
		return domain.ErrConflict
	}
	c.Version++
	r.m[c.ID] = clone(c)
	return nil
}

// clone copies the slice so callers can't mutate stored data.
func clone(c *domain.Character) domain.Character {
	cp := *c
	cp.History = slices.Clone(c.History)
	return cp
}

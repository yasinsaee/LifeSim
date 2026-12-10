package application

import (
	"context"
	crand "crypto/rand"
	"encoding/hex"
	"math/rand/v2"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/character/domain"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/clock"
)

type Service struct {
	repo  Repository
	clock clock.Clock
	newID func() string
	dice  domain.Dice
}

var _ UseCases = (*Service)(nil)

type Option func(*Service)

func WithIDGenerator(f func() string) Option { return func(s *Service) { s.newID = f } }
func WithDice(d domain.Dice) Option          { return func(s *Service) { s.dice = d } }

func NewService(repo Repository, clock clock.Clock, opts ...Option) *Service {
	s := &Service{
		repo:  repo,
		clock: clock,
		newID: randomID,
		dice:  stdDice{},
	}

	for _, opt := range opts {
		opt(s)
	}

	return s
}

func (s *Service) Create(ctx context.Context, in CreateInput) (*domain.Character, error) {
	gender, err := domain.ParseGender(in.Gender)
	if err != nil {
		return nil, err
	}
	c, err := domain.New(s.newID(), in.Name, gender, domain.RandomAttributes(s.dice), s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) Get(ctx context.Context, id string) (*domain.Character, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) AgeUp(ctx context.Context, id string) (*domain.Character, error) {
	return s.update(ctx, id, func(c *domain.Character) error {
		return c.AgeUp(s.dice)
	})
}

func (s *Service) ApplyEffect(ctx context.Context, id string, in EffectInput) (*domain.Character, error) {
	return s.update(ctx, id, func(c *domain.Character) error {
		return c.ApplyEffect(in.Delta, in.Money, in.Note)
	})
}

func (s *Service) update(ctx context.Context, id string, fn func(*domain.Character) error) (*domain.Character, error) {
	c, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := fn(c); err != nil {
		return nil, err
	}
	c.UpdatedAt = s.clock.Now()
	if err := s.repo.Save(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

type stdDice struct{}

func (stdDice) IntN(n int) int { return rand.IntN(n) }

func randomID() string {
	b := make([]byte, 16)
	_, _ = crand.Read(b)
	return hex.EncodeToString(b)
}

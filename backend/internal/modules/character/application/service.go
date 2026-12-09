package application

import (
	"context"
	crand "crypto/rand"
	"encoding/hex"
	"math/rand/v2"
	"time"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/character/domain"
)

type Service struct {
	repo  Repository
	now   func() time.Time
	newID func() string
	dice  domain.Dice
}

var _ UseCases = (*Service)(nil)

type Option func(*Service)

func WithClock(now func() time.Time) Option  { return func(s *Service) { s.now = now } }
func WithIDGenerator(f func() string) Option { return func(s *Service) { s.newID = f } }
func WithDice(d domain.Dice) Option          { return func(s *Service) { s.dice = d } }

func NewService(repo Repository, opts ...Option) *Service {
	s := &Service{
		repo:  repo,
		now:   func() time.Time { return time.Now().UTC() },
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
	c, err := domain.New(s.newID(), in.Name, gender, domain.RandomAttributes(s.dice), s.now())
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
	c.UpdatedAt = s.now()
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

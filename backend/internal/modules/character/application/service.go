
package application

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/character/domain"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/clock"
)

type Service struct {
	repo  Repository
	clock clock.Clock
	newID func() (string, error)
}

var _ UseCases = (*Service)(nil)

type Option func(*Service)

func WithIDGenerator(generator func() (string, error)) Option {
	return func(s *Service) {
		s.newID = generator
	}
}

func NewService(
	repo Repository,
	systemClock clock.Clock,
	opts ...Option,
) *Service {
	service := &Service{
		repo:  repo,
		clock: systemClock,
		newID: randomID,
	}

	for _, option := range opts {
		option(service)
	}

	return service
}

func (s *Service) Create(
	ctx context.Context,
	input CreateInput,
) (*domain.Character, error) {
	gender, err := domain.ParseGender(input.Gender)
	if err != nil {
		return nil, err
	}

	id, err := s.newID()
	if err != nil {
		return nil, err
	}

	now := s.clock.Now()

	character, err := domain.New(
		id,
		input.Name,
		gender,
		now,
	)
	if err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, character); err != nil {
		return nil, err
	}

	return character, nil
}

func (s *Service) Get(
	ctx context.Context,
	id string,
) (*domain.Character, error) {
	if id == "" {
		return nil, domain.ErrInvalidID
	}

	return s.repo.Get(ctx, id)
}

func randomID() (string, error) {
	value := make([]byte, 16)

	if _, err := rand.Read(value); err != nil {
		return "", errors.New("generate character id: " + err.Error())
	}

	return hex.EncodeToString(value), nil
}

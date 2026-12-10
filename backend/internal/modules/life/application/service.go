package application

import (
	"context"
	"errors"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/life/domain"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/clock"
)

var (
	ErrLifeNotFound      = errors.New("life not found")
	ErrLifeExists        = errors.New("life already exists")
	ErrCharacterNotFound = errors.New("character not found")
	ErrTurnConflict      = errors.New("turn conflict")
)

type UseCases interface {
	Create(ctx context.Context, input CreateLifeInput) (*domain.Life, error)
	Get(ctx context.Context, characterID string) (*domain.Life, error)
	AdvanceTurn(ctx context.Context, input AdvanceTurnInput) (*domain.Life, error)
	End(ctx context.Context, input EndLifeInput) (*domain.Life, error)
}

type Service struct {
	repo       Repository
	characters CharacterProvider
	clock      clock.Clock
}

func NewService(repo Repository, characters CharacterProvider, clock clock.Clock) *Service {
	return &Service{
		repo:       repo,
		characters: characters,
		clock:      clock,
	}
}

func (s *Service) Create(ctx context.Context, input CreateLifeInput) (*domain.Life, error) {
	character, err := s.characters.GetInfo(ctx, input.CharacterID)
	if err != nil {
		return nil, err
	}
	if character == nil {
		return nil, ErrCharacterNotFound
	}

	existing, err := s.repo.GetByCharacterID(ctx, input.CharacterID)
	if err != nil {
		return nil, err
	}

	if existing != nil {
		return nil, ErrLifeExists
	}

	birthDate := character.BirthDate.UTC()

	lifeBirthDate := domain.Date{
		Year:  birthDate.Year(),
		Month: int(birthDate.Month()),
		Day:   birthDate.Day(),
	}
	now := s.clock.Now()

	currentDate := domain.Date{
		Year:  now.Year(),
		Month: int(now.Month()),
		Day:   now.Day(),
	}

	life, err := domain.NewLife(
		input.ID,
		input.CharacterID,
		lifeBirthDate,
		currentDate,
	)

	if err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, life); err != nil {
		return nil, err
	}

	return life, nil
}

func (s *Service) Get(
	ctx context.Context,
	characterID string,
) (*domain.Life, error) {
	life, err := s.repo.GetByCharacterID(ctx, characterID)
	if err != nil {
		return nil, err
	}

	if life == nil {
		return nil, ErrLifeNotFound
	}

	return life, nil
}

func (s *Service) AdvanceTurn(ctx context.Context, input AdvanceTurnInput) (*domain.Life, error) {
	if input.ExecutionID == "" {
		return nil, domain.ErrInvalidExecutionID
	}

	if input.ExpectedTurn == ^uint64(0) {
		return nil, domain.ErrInvalidTurn
	}

	life, err := s.Get(ctx, input.CharacterID)
	if err != nil {
		return nil, err
	}

	if life.Turn == input.ExpectedTurn+1 &&
		life.LastExecutionID == input.ExecutionID {
		return life, nil
	}

	if life.Turn != input.ExpectedTurn {
		return nil, ErrTurnConflict
	}

	expectedTurn := life.Turn
	expectedStatus := life.Status

	if err := life.AdvanceTurn(); err != nil {
		return nil, err
	}

	life.LastExecutionID = input.ExecutionID

	if err := s.repo.SaveIfStateMatches(
		ctx,
		life,
		expectedTurn,
		expectedStatus,
	); err != nil {
		return nil, err
	}

	return life, nil
}

func (s *Service) End(ctx context.Context, input EndLifeInput) (*domain.Life, error) {
	life, err := s.Get(ctx, input.CharacterID)
	if err != nil {
		return nil, err
	}

	expectedTurn := life.Turn
	expectedStatus := life.Status

	if err := life.End(); err != nil {
		return nil, err
	}

	if err := s.repo.SaveIfStateMatches(ctx, life, expectedTurn, expectedStatus); err != nil {
		return nil, err
	}

	return life, nil
}

package application

import (
	"context"
	"errors"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/life/domain"
)

var (
	ErrLifeNotFound      = errors.New("life not found")
	ErrLifeExists        = errors.New("life already exists")
	ErrCharacterNotFound = errors.New("character not found")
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
}

func NewService(repo Repository, characters CharacterProvider) *Service {
	return &Service{
		repo:       repo,
		characters: characters,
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

	birthDate := domain.Date{
		Year:  character.BirthDate.Year(),
		Month: int(character.BirthDate.Month()),
		Day:   character.BirthDate.Day(),
	}

	life, err := domain.NewLife(
		input.ID,
		input.CharacterID,
		birthDate,
		input.CurrentDate,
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
	life, err := s.Get(ctx, input.CharacterID)
	if err != nil {
		return nil, err
	}

	if err := life.AdvanceTurn(); err != nil {
		return nil, err
	}

	if err := s.repo.Save(ctx, life); err != nil {
		return nil, err
	}

	return life, nil
}

func (s *Service) End(ctx context.Context, input EndLifeInput) (*domain.Life, error) {
	life, err := s.Get(ctx, input.CharacterID)
	if err != nil {
		return nil, err
	}

	if err := life.End(); err != nil {
		return nil, err
	}

	if err := s.repo.Save(ctx, life); err != nil {
		return nil, err
	}

	return life, nil
}

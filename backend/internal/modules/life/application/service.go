package application

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"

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
	AdvanceTurn(
		ctx context.Context,
		input AdvanceTurnInput,
	) (*domain.Life, error)
	End(
		ctx context.Context,
		input EndLifeInput,
	) (*domain.Life, error)
	ApplyEffect(
		ctx context.Context,
		input ApplyEffectInput,
	) (*domain.Life, error)
}

type Service struct {
	repo       Repository
	characters CharacterProvider
	clock      clock.Clock
	dice       domain.Dice
	newID      func() (string, error)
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
	characters CharacterProvider,
	systemClock clock.Clock,
	dice domain.Dice,
	opts ...Option,
) *Service {
	service := &Service{
		repo:       repo,
		characters: characters,
		clock:      systemClock,
		dice:       dice,
		newID:      randomID,
	}

	for _, option := range opts {
		option(service)
	}

	return service
}

func (s *Service) Create(
	ctx context.Context,
	input CreateLifeInput,
) (*domain.Life, error) {
	if input.CharacterID == "" {
		return nil, domain.ErrInvalidCharacterID
	}

	character, err := s.characters.GetInfo(ctx, input.CharacterID)
	if err != nil {
		return nil, err
	}

	if character == nil {
		return nil, ErrCharacterNotFound
	}

	if character.BirthDate.IsZero() {
		return nil, domain.ErrInvalidDate
	}

	existing, err := s.repo.GetByCharacterID(ctx, input.CharacterID)
	if err != nil {
		return nil, err
	}

	if existing != nil {
		return nil, ErrLifeExists
	}

	id := input.ID
	if id == "" {
		id, err = s.newID()
		if err != nil {
			return nil, fmt.Errorf("generate life id: %w", err)
		}
	}

	now := s.clock.Now().UTC()
	birthDate := character.BirthDate.UTC()

	lifeBirthDate := domain.Date{
		Year:  birthDate.Year(),
		Month: int(birthDate.Month()),
		Day:   birthDate.Day(),
	}

	currentDate := domain.Date{
		Year:  now.Year(),
		Month: int(now.Month()),
		Day:   now.Day(),
	}

	life, err := domain.NewLife(
		id,
		input.CharacterID,
		lifeBirthDate,
		currentDate,
		s.dice,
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
	if characterID == "" {
		return nil, domain.ErrInvalidCharacterID
	}

	life, err := s.repo.GetByCharacterID(ctx, characterID)
	if err != nil {
		return nil, err
	}

	if life == nil {
		return nil, ErrLifeNotFound
	}

	return life, nil
}

func (s *Service) AdvanceTurn(
	ctx context.Context,
	input AdvanceTurnInput,
) (*domain.Life, error) {
	if input.CharacterID == "" {
		return nil, domain.ErrInvalidCharacterID
	}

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
	expectedRevision := life.Revision

	if err := life.AdvanceTurn(); err != nil {
		return nil, err
	}
	life.LastExecutionID = input.ExecutionID

	if err := incrementRevision(life); err != nil {
		return nil, err
	}

	if err := s.repo.SaveIfRevisionMatches(
		ctx,
		life,
		expectedRevision,
	); err != nil {
		return nil, err
	}

	return life, nil
}

func (s *Service) End(
	ctx context.Context,
	input EndLifeInput,
) (*domain.Life, error) {
	if input.CharacterID == "" {
		return nil, domain.ErrInvalidCharacterID
	}

	life, err := s.Get(ctx, input.CharacterID)
	if err != nil {
		return nil, err
	}

	expectedRevision := life.Revision

	if err := life.End(); err != nil {
		return nil, err
	}

	if err := incrementRevision(life); err != nil {
		return nil, err
	}

	if err := s.repo.SaveIfRevisionMatches(
		ctx,
		life,
		expectedRevision,
	); err != nil {
		return nil, err
	}

	return life, nil
}

func (s *Service) ApplyEffect(ctx context.Context, input ApplyEffectInput) (*domain.Life, error) {
	if input.CharacterID == "" {
		return nil, domain.ErrInvalidCharacterID
	}

	if input.EffectID == "" {
		return nil, domain.ErrInvalidEffectID
	}

	life, err := s.Get(ctx, input.CharacterID)
	if err != nil {
		return nil, err
	}

	if life.HasAppliedEffect(input.EffectID) {
		return life, nil
	}

	if life.Turn != input.ExpectedTurn {
		return nil, ErrTurnConflict
	}

	expectedRevision := life.Revision

	if err := life.ApplyEffect(
		input.EffectID,
		input.Delta,
		input.Money,
		input.Note,
	); err != nil {
		return nil, err
	}

	if err := incrementRevision(life); err != nil {
		return nil, err
	}

	if err := s.repo.SaveIfRevisionMatches(
		ctx,
		life,
		expectedRevision,
	); err != nil {
		return nil, err
	}

	return life, nil
}

func incrementRevision(life *domain.Life) error {
	if life.Revision == ^uint64(0) {
		return domain.ErrRevisionOverflow
	}

	life.Revision++
	return nil
}

func randomID() (string, error) {
	value := make([]byte, 16)

	if _, err := rand.Read(value); err != nil {
		return "", err
	}

	return hex.EncodeToString(value), nil
}

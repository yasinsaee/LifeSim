package application

import (
	"context"
	"errors"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/playerchoice/domain"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/clock"
)

var (
	ErrLifeNotFound   = errors.New("life not found")
	ErrEventNotFound  = errors.New("event not found")
	ErrChoiceNotFound = errors.New("choice not found")
	ErrTurnMismatch   = errors.New("turn mismatch")
	ErrLifeMismatch   = errors.New("life does not belong to character")
)

type UseCases interface {
	Select(ctx context.Context, input SelectChoiceInput) (*domain.PlayerChoice, error)
	GetSelectedChoice(
		ctx context.Context,
		lifeID string,
		eventID string,
		turn uint64,
	) (*domain.PlayerChoice, error)
}

type Service struct {
	repo   Repository
	events EventProvider
	lives  LifeProvider
	clock  clock.Clock
	newID  func() (string, error)
}

var _ UseCases = (*Service)(nil)

func NewService(repo Repository, events EventProvider, lives LifeProvider, systemClock clock.Clock, newID func() (string, error)) *Service {
	return &Service{
		repo:   repo,
		events: events,
		lives:  lives,
		clock:  systemClock,
		newID:  newID,
	}
}

func (s *Service) Select(ctx context.Context, input SelectChoiceInput) (*domain.PlayerChoice, error) {
	if input.LifeID == "" || input.CharacterID == "" {
		return nil, domain.ErrInvalidLifeID
	}
	if input.EventID == "" {
		return nil, domain.ErrInvalidEventID
	}
	if input.ChoiceID == "" {
		return nil, domain.ErrInvalidChoiceID
	}
	if input.Turn == 0 {
		return nil, domain.ErrInvalidTurn
	}

	life, err := s.lives.GetInfo(ctx, input.CharacterID)
	if err != nil {
		return nil, err
	}
	if life == nil {
		return nil, ErrLifeNotFound
	}
	if life.ID != input.LifeID || life.CharacterID != input.CharacterID {
		return nil, ErrLifeMismatch
	}
	if life.Turn != input.Turn {
		return nil, ErrTurnMismatch
	}

	event, err := s.events.GetByID(ctx, input.EventID)
	if err != nil {
		return nil, err
	}
	if event == nil {
		return nil, ErrEventNotFound
	}
	if !event.IsEligible(life.Age) {
		return nil, ErrEventNotFound
	}

	choiceExists := false
	for _, choice := range event.Choices {
		if choice.ID == input.ChoiceID {
			choiceExists = true
			break
		}
	}
	if !choiceExists {
		return nil, ErrChoiceNotFound
	}

	existing, err := s.repo.GetByLifeEventTurn(
		ctx,
		input.LifeID,
		input.EventID,
		input.Turn,
	)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, domain.ErrChoiceAlreadyExists
	}

	id, err := s.newID()
	if err != nil {
		return nil, err
	}

	selected, err := domain.NewPlayerChoice(
		id,
		input.LifeID,
		input.CharacterID,
		input.EventID,
		input.ChoiceID,
		input.Turn,
		s.clock.Now(),
	)
	if err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, selected); err != nil {
		return nil, err
	}

	return selected, nil
}

func (s *Service) GetSelectedChoice(
	ctx context.Context,
	lifeID string,
	eventID string,
	turn uint64,
) (*domain.PlayerChoice, error) {
	return s.repo.GetByLifeEventTurn(
		ctx,
		lifeID,
		eventID,
		turn,
	)
}

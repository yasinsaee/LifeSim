package application

import (
	"context"
	"errors"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/event/domain"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/clock"
)

var (
	ErrEventNotFound = errors.New("event not found")
	ErrEventExists   = errors.New("event already exists")
)

type UseCases interface {
	Create(ctx context.Context, input CreateEventInput) (*domain.Event, error)
	GetByID(ctx context.Context, id string) (*domain.Event, error)
	GetByCode(ctx context.Context, code string) (*domain.Event, error)
	List(ctx context.Context, filter ListFilter) ([]*domain.Event, error)
	Update(ctx context.Context, input UpdateEventInput) (*domain.Event, error)
	Activate(ctx context.Context, id string) (*domain.Event, error)
	Deactivate(ctx context.Context, id string) (*domain.Event, error)
	Delete(ctx context.Context, id string) error
}

type Service struct {
	repo  Repository
	clock clock.Clock
	newID func() (string, error)
}

var _ UseCases = (*Service)(nil)

func NewService(
	repo Repository,
	clock clock.Clock,
	newID func() (string, error),
) *Service {
	return &Service{
		repo:  repo,
		clock: clock,
		newID: newID,
	}
}

func (s *Service) Create(ctx context.Context, input CreateEventInput) (*domain.Event, error) {
	id, err := s.newID()
	if err != nil {
		return nil, err
	}

	now := s.clock.Now()

	event, err := domain.NewEvent(
		id,
		input.Code,
		input.Title,
		input.Description,
		input.Category,
		input.Weight,
		input.AgeRange,
		input.Choices,
		now,
	)
	if err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, event); err != nil {
		if errors.Is(err, domain.ErrEventExists) {
			return nil, ErrEventExists
		}
		return nil, err
	}

	return event, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*domain.Event, error) {
	if id == "" {
		return nil, domain.ErrInvalidEventID
	}

	event, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if event == nil {
		return nil, ErrEventNotFound
	}

	return event, nil
}

func (s *Service) GetByCode(ctx context.Context, code string) (*domain.Event, error) {
	if code == "" {
		return nil, domain.ErrInvalidEventCode
	}

	event, err := s.repo.GetByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	if event == nil {
		return nil, ErrEventNotFound
	}

	return event, nil
}

func (s *Service) List(ctx context.Context, filter ListFilter) ([]*domain.Event, error) {
	if filter.Limit <= 0 {
		filter.Limit = 20
	}

	if filter.Limit > 100 {
		filter.Limit = 100
	}

	if filter.Offset < 0 {
		filter.Offset = 0
	}

	if filter.Category != "" && !filter.Category.IsValid() {
		return nil, domain.ErrInvalidEventCategory
	}

	if filter.Status != "" && !filter.Status.IsValid() {
		return nil, domain.ErrInvalidEventStatus
	}

	return s.repo.List(ctx, filter)
}

func (s *Service) Update(ctx context.Context, input UpdateEventInput) (*domain.Event, error) {
	event, err := s.GetByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	event.Title = input.Title
	event.Description = input.Description
	event.Category = input.Category
	event.Weight = input.Weight
	event.AgeRange = input.AgeRange
	event.Choices = input.Choices

	if err := event.Validate(); err != nil {
		return nil, err
	}

	event.UpdatedAt = s.clock.Now()

	if err := s.repo.Update(ctx, event); err != nil {
		return nil, err
	}

	return event, nil
}

func (s *Service) Activate(ctx context.Context, id string) (*domain.Event, error) {
	event, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	event.Activate(s.clock.Now())

	if err := s.repo.Update(ctx, event); err != nil {
		return nil, err
	}

	return event, nil
}

func (s *Service) Deactivate(ctx context.Context, id string) (*domain.Event, error) {
	event, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	event.Deactivate(s.clock.Now())

	if err := s.repo.Update(ctx, event); err != nil {
		return nil, err
	}

	return event, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	event, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}

	return s.repo.Delete(ctx, event.ID)
}

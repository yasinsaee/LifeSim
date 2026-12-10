package simulationadapter

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"math/rand/v2"
	"sort"

	eventapp "github.com/yasinsaee/LifeSim/backend/internal/modules/event/application"
	eventdomain "github.com/yasinsaee/LifeSim/backend/internal/modules/event/domain"
	simulationapp "github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/application"
)

type EventProvider struct {
	events eventapp.UseCases
}

func NewEventProvider(events eventapp.UseCases) *EventProvider {
	return &EventProvider{events: events}
}

func (p *EventProvider) SelectEligibleEvent(
	ctx context.Context,
	executionID string,
	age uint16,
) (*simulationapp.PendingEvent, error) {
	events, err := p.events.List(ctx, eventapp.ListFilter{
		Status: eventdomain.EventActive,
		Limit:  100,
	})
	if err != nil {
		return nil, err
	}

	var eligible []*eventdomain.Event
	var totalWeight uint64
	sort.Slice(eligible, func(i, j int) bool {
		return eligible[i].ID < eligible[j].ID
	})
	for _, event := range events {
		if event == nil || !event.IsEligible(age) || event.Weight == 0 {
			continue
		}

		eligible = append(eligible, event)
		totalWeight += uint64(event.Weight)
	}

	if totalWeight == 0 {
		return nil, nil
	}

	seed := sha256.Sum256([]byte(executionID))

	rng := rand.New(rand.NewPCG(
		binary.LittleEndian.Uint64(seed[:8]),
		binary.LittleEndian.Uint64(seed[8:16]),
	))

	randomWeight := rng.Uint64N(totalWeight)

	for _, event := range eligible {
		weight := uint64(event.Weight)

		if randomWeight < weight {
			return &simulationapp.PendingEvent{
				EventID: event.ID,
			}, nil
		}

		randomWeight -= weight
	}

	return nil, nil
}

func (p *EventProvider) GetEventDetails(ctx context.Context, eventID string) (*simulationapp.EventDetails, error) {
	event, err := p.events.GetByID(ctx, eventID)
	if err != nil {
		return nil, err
	}

	if event == nil {
		return nil, nil
	}

	result := &simulationapp.EventDetails{
		ID:          event.ID,
		Code:        event.Code,
		Title:       event.Title,
		Description: event.Description,
		Choices:     make([]simulationapp.EventChoice, 0, len(event.Choices)),
	}

	for _, choice := range event.Choices {
		result.Choices = append(result.Choices, simulationapp.EventChoice{
			ID:          choice.ID,
			Text:        choice.Text,
			Description: choice.Description,
			Effect: simulationapp.EventEffect{
				Health:    choice.Effect.Health,
				Happiness: choice.Effect.Happiness,
				Smarts:    choice.Effect.Smarts,
				Looks:     choice.Effect.Looks,
				Money:     choice.Effect.Money,
			},
		})
	}

	return result, nil
}

var _ simulationapp.EventProvider = (*EventProvider)(nil)

package steps

import (
	"context"
	"errors"

	simulationapp "github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/application"
)

var ErrInvalidTurnState = errors.New("invalid turn state")

type GenerateEventStep struct {
	events simulationapp.EventProvider
}

func NewGenerateEventStep(events simulationapp.EventProvider) *GenerateEventStep {
	return &GenerateEventStep{
		events: events,
	}
}

func (s *GenerateEventStep) Execute(ctx context.Context, state *simulationapp.TurnState) error {
	if state == nil || state.Life == nil {
		return ErrInvalidTurnState
	}

	if state.PendingEvent != nil {
		return nil
	}

	event, err := s.events.SelectEligibleEvent(
		ctx,
		state.ExecutionID,
		state.Life.Age,
	)
	if err != nil {
		return err
	}

	if event == nil {
		return nil
	}

	event.Turn = state.Life.Turn
	state.PendingEvent = event

	return nil
}

var _ simulationapp.TurnStep = (*GenerateEventStep)(nil)

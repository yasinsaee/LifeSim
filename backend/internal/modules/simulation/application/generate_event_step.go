package application

import (
	"context"
	"errors"
)

var ErrInvalidTurnState = errors.New("invalid turn state")

type GenerateEventStep struct {
	events EventProvider
}

func NewGenerateEventStep(events EventProvider) *GenerateEventStep {
	return &GenerateEventStep{
		events: events,
	}
}

func (s *GenerateEventStep) Execute(
	ctx context.Context,
	state *TurnState,
) error {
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

var _ TurnStep = (*GenerateEventStep)(nil)
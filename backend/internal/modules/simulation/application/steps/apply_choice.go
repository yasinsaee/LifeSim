package steps

import (
	"context"
	"errors"
	"fmt"

	simulationapp "github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/application"
)

var (
	ErrMissingPendingEvent   = errors.New("missing pending event")
	ErrMissingSelectedChoice = errors.New("missing selected choice")
	ErrChoiceNotFound        = errors.New("choice not found in event")
	ErrInvalidChoiceState    = errors.New("invalid choice state")
)

type ApplyChoiceStep struct {
	events  simulationapp.EventProvider
	effects simulationapp.EffectProvider
}

func NewApplyChoiceStep(
	events simulationapp.EventProvider,
	effects simulationapp.EffectProvider,
) *ApplyChoiceStep {
	return &ApplyChoiceStep{
		events:  events,
		effects: effects,
	}
}

func (s *ApplyChoiceStep) Execute(
	ctx context.Context,
	state *simulationapp.TurnState,
) error {
	if state == nil || state.Life == nil {
		return ErrInvalidTurnState
	}

	if state.PendingEvent == nil {
		return nil
	}

	if state.SelectedChoice == nil {
		return ErrMissingSelectedChoice
	}

	selected := state.SelectedChoice
	pending := state.PendingEvent

	if selected.LifeID != state.Life.ID ||
		selected.EventID != pending.EventID ||
		selected.Turn != pending.Turn ||
		pending.Turn != state.Life.Turn {
		return ErrInvalidChoiceState
	}

	event, err := s.events.GetEventDetails(ctx, pending.EventID)
	if err != nil {
		return err
	}

	if event == nil {
		return ErrChoiceNotFound
	}

	var selectedEventChoice *simulationapp.EventChoice

	for i := range event.Choices {
		if event.Choices[i].ID == selected.ChoiceID {
			selectedEventChoice = &event.Choices[i]
			break
		}
	}

	if selectedEventChoice == nil {
		return ErrChoiceNotFound
	}

	effectID := fmt.Sprintf(
		"%s:%s:%s",
		state.ExecutionID,
		pending.EventID,
		selected.ChoiceID,
	)

	return s.effects.Apply(ctx, simulationapp.EffectInput{
		CharacterID:  state.CharacterID,
		ExpectedTurn: state.Life.Turn,
		EffectID:     effectID,
		Effect:       selectedEventChoice.Effect,
		Note:         selectedEventChoice.Text,
	})
}

var _ simulationapp.TurnStep = (*ApplyChoiceStep)(nil)

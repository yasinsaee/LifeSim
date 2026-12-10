package simulationadapter

import (
	"context"

	playerchoiceapp "github.com/yasinsaee/LifeSim/backend/internal/modules/playerchoice/application"
	simulationapp "github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/application"
)

type ChoiceProvider struct {
	choices playerchoiceapp.UseCases
}

func NewChoiceProvider(
	choices playerchoiceapp.UseCases,
) *ChoiceProvider {
	return &ChoiceProvider{
		choices: choices,
	}
}

func (p *ChoiceProvider) GetSelectedChoice(
	ctx context.Context,
	lifeID string,
	eventID string,
	turn uint64,
) (*simulationapp.SelectedChoice, error) {
	choice, err := p.choices.GetSelectedChoice(
		ctx,
		lifeID,
		eventID,
		turn,
	)
	if err != nil {
		return nil, err
	}

	if choice == nil {
		return nil, nil
	}

	return &simulationapp.SelectedChoice{
		LifeID:   choice.LifeID,
		EventID:  choice.EventID,
		ChoiceID: choice.ChoiceID,
		Turn:     choice.Turn,
	}, nil
}

var _ simulationapp.ChoiceProvider = (*ChoiceProvider)(nil)
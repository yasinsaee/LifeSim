package bootstrap

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	"go.mongodb.org/mongo-driver/v2/mongo"

	characteradapter "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/adapters/character"
	playerchoiceadapter "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/adapters/playerchoice"
	simulationadapter "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/adapters/simulation"
	bootstrapmodules "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/modules"
	simulationapp "github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/application"
	simulationsteps "github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/application/steps"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/clock"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/random"
)

type Modules struct {
	Character    *bootstrapmodules.CharacterModule
	World        *bootstrapmodules.WorldModule
	Life         *bootstrapmodules.LifeModule
	Simulation   *bootstrapmodules.SimulationModule
	Event        *bootstrapmodules.EventModule
	PlayerChoice *bootstrapmodules.PlayerChoiceModule
}

func NewModules(ctx context.Context, db *mongo.Database) (*Modules, error) {
	systemClock := clock.NewSystemClock()
	systemDice := random.NewDice()

	character := bootstrapmodules.NewCharacterModule(db, systemClock)
	world := bootstrapmodules.NewWorldModule(db)

	characterProvider := characteradapter.NewLifeProvider(character.Service)

	life := bootstrapmodules.NewLifeModule(
		db,
		characterProvider,
		systemClock,
		*systemDice,
	)

	event, err := bootstrapmodules.NewEventModule(
		ctx,
		db,
		systemClock,
		newEventID,
	)
	if err != nil {
		return nil, err
	}

	playerChoiceProviderEvent := playerchoiceadapter.NewEventProvider(event.Service)
	playerChoiceProviderLife := playerchoiceadapter.NewLifeProvider(life.Service)

	playerChoice, err := bootstrapmodules.NewPlayerChoiceModule(
		ctx,
		db,
		systemClock,
		playerChoiceProviderEvent,
		playerChoiceProviderLife,
		newEventID,
	)
	if err != nil {
		return nil, err
	}

	eventProvider := simulationadapter.NewEventProvider(event.Service)
	choiceProvider := simulationadapter.NewChoiceProvider(playerChoice.Service)
	effectProvider := simulationadapter.NewEffectProvider(life.Service)

	steps := []simulationapp.TurnStep{
		simulationadapter.NewAdvanceLifeStep(life.Service),
		simulationsteps.NewGenerateEventStep(eventProvider),
		simulationsteps.NewApplyChoiceStep(
			eventProvider,
			effectProvider,
		),
	}

	simulation, err := bootstrapmodules.NewSimulationModule(
		ctx,
		db,
		systemClock,
		choiceProvider,
		eventProvider,
		steps...,
	)
	if err != nil {
		return nil, err
	}

	return &Modules{
		Character:    character,
		World:        world,
		Life:         life,
		Simulation:   simulation,
		Event:        event,
		PlayerChoice: playerChoice,
	}, nil
}

func newEventID() (string, error) {
	value := make([]byte, 16)

	if _, err := rand.Read(value); err != nil {
		return "", err
	}

	return hex.EncodeToString(value), nil
}

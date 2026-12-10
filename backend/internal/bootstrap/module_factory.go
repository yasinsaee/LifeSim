package bootstrap

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	"go.mongodb.org/mongo-driver/v2/mongo"

	characteradapter "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/adapters/character"
	lifeadapter "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/adapters/life"
	playerchoiceadapter "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/adapters/playerchoice"
	bootstrapmodules "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/modules"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/clock"
)

type Modules struct {
	Character    *bootstrapmodules.CharacterModule
	World        *bootstrapmodules.WorldModule
	Life         *bootstrapmodules.LifeModule
	Simulation   *bootstrapmodules.SimulationModule
	Event        *bootstrapmodules.EventModule
	PlayerChoise *bootstrapmodules.PlayerChoiceModule
}

func NewModules(ctx context.Context, db *mongo.Database) (*Modules, error) {
	systemClock := clock.NewSystemClock()

	// Core modules.
	character := bootstrapmodules.NewCharacterModule(db, systemClock)
	world := bootstrapmodules.NewWorldModule(db)

	// Life depends on Character.
	characterProvider := characteradapter.NewLifeProvider(character.Service)
	life := bootstrapmodules.NewLifeModule(db, characterProvider, systemClock)

	// Simulation advances Life through a turn step.
	advanceLifeStep := lifeadapter.NewAdvanceLifeStep(life.Service)
	simulation, err := bootstrapmodules.NewSimulationModule(
		ctx,
		db,
		systemClock,
		advanceLifeStep,
	)
	if err != nil {
		return nil, err
	}

	// Event module.
	event, err := bootstrapmodules.NewEventModule(
		ctx,
		db,
		systemClock,
		newEventID,
	)
	if err != nil {
		return nil, err
	}

	// PlayerChoice module.
	playerChoiseProviderEvent := playerchoiceadapter.NewEventProvider(event.Service)
	playerChoiseProviderLife := playerchoiceadapter.NewLifeProvider(life.Service)
	playerChoise, err := bootstrapmodules.NewPlayerChoiceModule(
		ctx,
		db,
		systemClock,
		playerChoiseProviderEvent,
		playerChoiseProviderLife,
		newEventID,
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
		PlayerChoise: playerChoise,
	}, nil
}

func newEventID() (string, error) {
	value := make([]byte, 16)

	if _, err := rand.Read(value); err != nil {
		return "", err
	}

	return hex.EncodeToString(value), nil
}

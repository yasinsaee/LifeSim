package bootstrap

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"

	characteradapter "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/adapters/character"
	lifeadapter "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/adapters/life"
	bootstrapmodules "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/modules"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/clock"
)

type Modules struct {
	Character  *bootstrapmodules.CharacterModule
	World      *bootstrapmodules.WorldModule
	Life       *bootstrapmodules.LifeModule
	Simulation *bootstrapmodules.SimulationModule
}

func NewModules(ctx context.Context, db *mongo.Database) (*Modules, error) {
	// Shared dependencies.
	systemClock := clock.NewSystemClock()

	// Core modules.
	character := bootstrapmodules.NewCharacterModule(db, systemClock)
	world := bootstrapmodules.NewWorldModule(db)

	// Life depends on Character.
	characterProvider := characteradapter.NewLifeProvider(character.Service)
	life := bootstrapmodules.NewLifeModule(db, characterProvider, systemClock)

	// Simulation advances Life through a turn step.
	advanceLifeStep := lifeadapter.NewAdvanceLifeStep(life.Service)
	simulation, err := bootstrapmodules.NewSimulationModule(ctx, db, systemClock, advanceLifeStep)

	if err != nil {
		return nil, err
	}

	return &Modules{
		Character:  character,
		World:      world,
		Life:       life,
		Simulation: simulation,
	}, nil
}

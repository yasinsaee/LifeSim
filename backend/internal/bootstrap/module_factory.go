package bootstrap

import (
	"go.mongodb.org/mongo-driver/v2/mongo"

	characteradapter "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/adapters/character"
	lifeadapter "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/adapters/life"
	bootstrapmodules "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/modules"
)

type Modules struct {
	Character  *bootstrapmodules.CharacterModule
	World      *bootstrapmodules.WorldModule
	Life       *bootstrapmodules.LifeModule
	Simulation *bootstrapmodules.SimulationModule
}

func NewModules(db *mongo.Database) *Modules {
	character := bootstrapmodules.NewCharacterModule(db)
	world := bootstrapmodules.NewWorldModule(db)

	characterProvider := characteradapter.NewLifeProvider(
		character.Service,
	)

	life := bootstrapmodules.NewLifeModule(
		db,
		characterProvider,
	)

	lifeProvider := lifeadapter.NewSimulationProvider(
		life.Service,
	)

	simulation := bootstrapmodules.NewSimulationModule(
		lifeProvider,
	)

	return &Modules{
		Character:  character,
		World:      world,
		Life:       life,
		Simulation: simulation,
	}
}

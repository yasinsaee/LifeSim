package modules

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/labstack/echo/v4"
	simulationrest "github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/adapters/inbound/rest"
	simulationmongo "github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/adapters/outbound/mongodb"
	simulationapp "github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/application"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/clock"
)

type SimulationModule struct {
	Service *simulationapp.Service
}

func NewSimulationModule(
	ctx context.Context,
	db *mongo.Database,
	systemClock clock.Clock,
	choiceProvider simulationapp.ChoiceProvider,
	eventProvider simulationapp.EventProvider,
	steps ...simulationapp.TurnStep,
) (*SimulationModule, error) {
	repository := simulationmongo.NewRepository(db)

	if err := repository.EnsureIndexes(ctx); err != nil {
		return nil, err
	}

	service := simulationapp.NewService(
		repository,
		choiceProvider,
		eventProvider,
		systemClock,
		steps...,
	)

	return &SimulationModule{Service: service}, nil
}

func (m *SimulationModule) RegisterRoutes(api *echo.Group) {
	simulationrest.RegisterRoutes(api.Group("/simulations"), m.Service)
}

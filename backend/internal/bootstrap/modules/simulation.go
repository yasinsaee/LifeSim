package modules

import (
	"github.com/labstack/echo/v4"

	simulationrest "github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/adapters/inbound/rest"
	simulationapp "github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/application"
)

type SimulationModule struct {
	Service *simulationapp.Service
}

func NewSimulationModule(
	life simulationapp.LifeProvider,
) *SimulationModule {
	service := simulationapp.NewService(life)

	return &SimulationModule{
		Service: service,
	}
}

func (m *SimulationModule) RegisterRoutes(api *echo.Group) {
	simulationrest.RegisterRoutes(
		api.Group("/simulations"),
		m.Service,
	)
}
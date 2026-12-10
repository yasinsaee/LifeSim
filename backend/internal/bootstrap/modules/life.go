package modules

import (
	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/v2/mongo"

	liferest "github.com/yasinsaee/LifeSim/backend/internal/modules/life/adapters/inbound/rest"
	lifemongo "github.com/yasinsaee/LifeSim/backend/internal/modules/life/adapters/outbound/mongodb"
	lifeapp "github.com/yasinsaee/LifeSim/backend/internal/modules/life/application"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/clock"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/random"
)

type LifeModule struct {
	Service *lifeapp.Service
}

func NewLifeModule(db *mongo.Database, characters lifeapp.CharacterProvider, systemClock clock.Clock, systemDice random.Dice) *LifeModule {
	repository := lifemongo.NewRepository(db)
	service := lifeapp.NewService(repository, characters, systemClock, &systemDice)

	return &LifeModule{
		Service: service,
	}
}

func (m *LifeModule) RegisterRoutes(api *echo.Group) {
	liferest.RegisterRoutes(api.Group("/lives"), m.Service)
}

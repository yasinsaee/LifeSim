package modules

import (
	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/v2/mongo"

	characterrest "github.com/yasinsaee/LifeSim/backend/internal/modules/character/adapters/inbound/rest"
	charactermongo "github.com/yasinsaee/LifeSim/backend/internal/modules/character/adapters/outbound/mongodb"
	characterapp "github.com/yasinsaee/LifeSim/backend/internal/modules/character/application"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/clock"
)

type CharacterModule struct {
	Service *characterapp.Service
}

func NewCharacterModule(db *mongo.Database, systemClock clock.Clock) *CharacterModule {

	repository := charactermongo.NewRepository(db)
	service := characterapp.NewService(repository, systemClock)

	return &CharacterModule{
		Service: service,
	}
}

func (m *CharacterModule) RegisterRoutes(api *echo.Group) {
	characterrest.RegisterRoutes(api, m.Service)
}

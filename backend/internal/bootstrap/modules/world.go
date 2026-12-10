package modules

import (
	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/v2/mongo"

	worldrest "github.com/yasinsaee/LifeSim/backend/internal/modules/world/adapters/inbound/rest"
	worldmongo "github.com/yasinsaee/LifeSim/backend/internal/modules/world/adapters/outbound/mongodb"
	worldapp "github.com/yasinsaee/LifeSim/backend/internal/modules/world/application"
)

type WorldModule struct {
	Service *worldapp.Service
}

func NewWorldModule(db *mongo.Database) *WorldModule {
	countryRepo := worldmongo.NewCountryRepository(db)
	regionRepo := worldmongo.NewRegionRepository(db)
	cityRepo := worldmongo.NewCityRepository(db)

	service := worldapp.NewService(
		countryRepo,
		regionRepo,
		cityRepo,
	)

	return &WorldModule{
		Service: service,
	}
}

func (w *WorldModule) RegisterRoutes(api *echo.Group) {
	worldrest.RegisterRoutes(api, w.Service)
}

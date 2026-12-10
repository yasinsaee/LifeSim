package modules

import (
	"context"

	"github.com/labstack/echo/v4"
	eventrest "github.com/yasinsaee/LifeSim/backend/internal/modules/event/adapters/inbound/rest"
	eventmongo "github.com/yasinsaee/LifeSim/backend/internal/modules/event/adapters/outbound/mongodb"
	eventapp "github.com/yasinsaee/LifeSim/backend/internal/modules/event/application"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/clock"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type EventModule struct {
	Repository *eventmongo.Repository
	Service    *eventapp.Service
}

func NewEventModule(ctx context.Context, db *mongo.Database, systemClock clock.Clock, newID func() (string, error)) (*EventModule, error) {
	repository := eventmongo.NewRepository(db)

	if err := repository.EnsureIndexes(ctx); err != nil {
		return nil, err
	}

	service := eventapp.NewService(
		repository,
		systemClock,
		newID,
	)

	return &EventModule{
		Repository: repository,
		Service:    service,
	}, nil
}

func (e *EventModule) RegisterRoutes(api *echo.Group) {
	eventrest.RegisterRoutes(api.Group("/event"), e.Service)
}

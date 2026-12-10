package modules

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/labstack/echo/v4"
	playerchoicerest "github.com/yasinsaee/LifeSim/backend/internal/modules/playerchoice/adapters/inbound/rest"
	playerchoicemongo "github.com/yasinsaee/LifeSim/backend/internal/modules/playerchoice/adapters/outbound/mongodb"
	playerchoiceapp "github.com/yasinsaee/LifeSim/backend/internal/modules/playerchoice/application"

	"github.com/yasinsaee/LifeSim/backend/internal/platforms/clock"
)

type PlayerChoiceModule struct {
	Repository *playerchoicemongo.Repository
	Service    *playerchoiceapp.Service
}

func NewPlayerChoiceModule(ctx context.Context, db *mongo.Database, systemClock clock.Clock, events playerchoiceapp.EventProvider, lives playerchoiceapp.LifeProvider, newID func() (string, error)) (*PlayerChoiceModule, error) {
	repository := playerchoicemongo.NewRepository(db)

	if err := repository.EnsureIndexes(ctx); err != nil {
		return nil, err
	}

	service := playerchoiceapp.NewService(
		repository,
		events,
		lives,
		systemClock,
		newID,
	)

	return &PlayerChoiceModule{
		Repository: repository,
		Service:    service,
	}, nil
}

func (p *PlayerChoiceModule) RegisterRoutes(api *echo.Group) {
	playerchoicerest.RegisterRoutes(api.Group("/player-choice"), p.Service)
}

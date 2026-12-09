package bootstrap

import (
	bootstrapmodules "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/modules"
)

func (a *App) registerModules() error {
	api := a.echo.Group("/api/v1")
	db := a.mongo.Database()

	character := bootstrapmodules.NewCharacterModule(db)

	character.RegisterRoutes(api)

	return nil
}

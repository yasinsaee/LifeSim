package bootstrap

import (
    "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/adapters"
    bootstrapmodules "github.com/yasinsaee/LifeSim/backend/internal/bootstrap/modules"
)

func (a *App) registerModules() error {
    api := a.echo.Group("/api/v1")
    db := a.mongo.Database()

    characterModule := bootstrapmodules.NewCharacterModule(db)
    worldModule := bootstrapmodules.NewWorldModule(db)

    characterProvider := adapters.NewCharacterProvider(
        characterModule.Service,
    )

    lifeModule := bootstrapmodules.NewLifeModule(
        db,
        characterProvider,
    )

    characterModule.RegisterRoutes(api)
    worldModule.RegisterRoutes(api)
    lifeModule.RegisterRoutes(api)

    return nil
}
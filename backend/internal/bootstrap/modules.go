package bootstrap

import "context"

func (a *App) registerModules(ctx context.Context) error {
	api := a.echo.Group("/api/v1")

	modules, err := NewModules(ctx, a.mongo.Database())
	if err != nil {
		return err
	}
	modules.Character.RegisterRoutes(api)
	modules.World.RegisterRoutes(api)
	modules.Life.RegisterRoutes(api)
	modules.Simulation.RegisterRoutes(api)
	modules.Event.RegisterRoutes(api)
	modules.PlayerChoise.RegisterRoutes(api)

	return nil
}

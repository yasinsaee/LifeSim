package bootstrap

func (a *App) registerModules() error {
	api := a.echo.Group("/api/v1")

	modules := NewModules(a.mongo.Database())

	modules.Character.RegisterRoutes(api)
	modules.World.RegisterRoutes(api)
	modules.Life.RegisterRoutes(api)
	modules.Simulation.RegisterRoutes(api)

	return nil
}

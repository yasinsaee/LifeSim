package bootstrap

func (a *App) registerModules() error {
	api := a.echo.Group("/api/v1")

	modules, err := NewModules(a.mongo.Database())
	if err != nil {
		return err
	}
	modules.Character.RegisterRoutes(api)
	modules.World.RegisterRoutes(api)
	modules.Life.RegisterRoutes(api)
	modules.Simulation.RegisterRoutes(api)

	return nil
}

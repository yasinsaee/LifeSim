package rest

import (
	"github.com/labstack/echo/v4"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/application"
)

func RegisterRoutes(g *echo.Group, service application.UseCases) {
	handler := NewHandler(service)

	g.POST("/:characterID/advance", handler.Advance)
	g.POST("/:characterID/resume", handler.Resume)
}

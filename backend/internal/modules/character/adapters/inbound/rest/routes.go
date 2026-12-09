package rest

import (
	"github.com/labstack/echo/v4"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/character/application"
)

func RegisterRoutes(g *echo.Group, uc application.UseCases) {
	h := NewHandler(uc)

	g.POST("/characters", h.Create)
	g.GET("/characters/:id", h.Get)
	g.POST("/characters/:id/age-up", h.AgeUp)
}

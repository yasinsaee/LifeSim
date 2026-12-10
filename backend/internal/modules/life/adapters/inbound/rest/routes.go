package rest

import (
	"github.com/labstack/echo/v4"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/life/application"
)

func RegisterRoutes(g *echo.Group, uc application.UseCases) {
	h := NewHandler(uc)

	g.POST("", h.Create)
	g.GET("/:characterID", h.Get)
	g.POST("/:characterID/advance", h.AdvanceTurn)
	g.POST("/:characterID/end", h.End)
}

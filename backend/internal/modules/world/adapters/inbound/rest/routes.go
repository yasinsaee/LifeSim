
package rest

import (
	"github.com/labstack/echo/v4"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/world/application"
)

func RegisterRoutes(g *echo.Group, uc *application.Service) {
	h := NewHandler(uc)

	g.POST("/countries", h.CreateCountry)
	g.GET("/countries/:id", h.GetCountry)

	g.POST("/regions", h.CreateRegion)
	g.POST("/cities", h.CreateCity)
}

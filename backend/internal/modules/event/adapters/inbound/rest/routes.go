package rest

import (
	"github.com/labstack/echo/v4"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/event/application"
)

func RegisterRoutes(api *echo.Group, uc application.UseCases) {
	handler := NewHandler(uc)
	events := api.Group("/events")

	events.POST("", handler.Create)
	events.GET("", handler.List)
	events.GET("/:id", handler.GetByID)
	events.PUT("/:id", handler.Update)
	events.PATCH("/:id/activate", handler.Activate)
	events.PATCH("/:id/deactivate", handler.Deactivate)
	events.DELETE("/:id", handler.Delete)
}

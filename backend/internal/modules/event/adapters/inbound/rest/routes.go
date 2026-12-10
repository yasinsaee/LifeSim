package rest

import (
	"github.com/labstack/echo/v4"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/event/application"
)

func RegisterRoutes(api *echo.Group, uc application.UseCases) {
	handler := NewHandler(uc)

	api.POST("", handler.Create)
	api.GET("", handler.List)
	api.GET("/:id", handler.GetByID)
	api.PUT("/:id", handler.Update)
	api.PATCH("/:id/activate", handler.Activate)
	api.PATCH("/:id/deactivate", handler.Deactivate)
	api.DELETE("/:id", handler.Delete)
}

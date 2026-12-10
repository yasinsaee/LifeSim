package rest

import (
	"github.com/labstack/echo/v4"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/playerchoice/application"
)

func RegisterRoutes(api *echo.Group, uc *application.Service) {
	handler := NewHandler(uc)

	api.POST("", handler.Select)
}

package rest

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/domain"
)

type Handler struct {
	service application.UseCases
}

func NewHandler(service application.UseCases) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Advance(c echo.Context) error {
	state, err := h.service.Advance(
		c.Request().Context(),
		application.AdvanceInput{
			CharacterID: c.Param("characterID"),
		},
	)
	if err != nil {
		return handleError(err)
	}

	return c.JSON(http.StatusOK, toAdvanceResponse(state))
}

func handleError(err error) error {
	switch {
	case err == domain.ErrInvalidCharacterID:
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	default:
		return echo.NewHTTPError(http.StatusInternalServerError, "simulation failed")
	}
}
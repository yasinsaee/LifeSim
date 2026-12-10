package rest

import (
	"errors"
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
	var req AdvanceRequest

	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.ExpectedTurn == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "expected_turn is required")
	}

	state, err := h.service.Advance(
		c.Request().Context(),
		application.AdvanceInput{
			CharacterID:  c.Param("characterID"),
			ExpectedTurn: *req.ExpectedTurn,
		},
	)
	if err != nil {
		return handleError(err)
	}

	return c.JSON(http.StatusOK, toAdvanceResponse(state))
}

func (h *Handler) Resume(c echo.Context) error {
	var req ResumeRequest

	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.ExpectedTurn == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "expected_turn is required")
	}

	state, err := h.service.Resume(
		c.Request().Context(),
		application.ResumeInput{
			CharacterID:  c.Param("characterID"),
			ExpectedTurn: *req.ExpectedTurn,
		},
	)
	if err != nil {
		return handleError(err)
	}

	return c.JSON(http.StatusOK, toAdvanceResponse(state))
}

func handleError(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidCharacterID):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())

	case errors.Is(err, application.ErrTurnConflict),
		errors.Is(err, application.ErrExecutionNotWaiting):
		return echo.NewHTTPError(http.StatusConflict, err.Error())

	case errors.Is(err, application.ErrChoiceNotSelected):
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err.Error())

	case errors.Is(err, application.ErrLifeNotFound):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())

	default:
		return echo.NewHTTPError(http.StatusInternalServerError, "simulation failed")
	}
}
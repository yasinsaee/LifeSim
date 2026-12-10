
package rest

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	playerchoiceapp "github.com/yasinsaee/LifeSim/backend/internal/modules/playerchoice/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/playerchoice/domain"
)

type Handler struct {
	service playerchoiceapp.UseCases
}

func NewHandler(service playerchoiceapp.UseCases) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Select(c echo.Context) error {
	var request SelectChoiceRequest

	if err := c.Bind(&request); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Authentication is not implemented yet.
	// CharacterID is temporarily supplied by the request.
	characterID := c.Request().Header.Get("X-Character-ID")
	if characterID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "character id is required")
	}

	selected, err := h.service.Select(
		c.Request().Context(),
		request.ToInput(characterID),
	)
	if err != nil {
		return handleError(err)
	}

	return c.JSON(http.StatusCreated, toPlayerChoiceResponse(selected))
}

func handleError(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidPlayerChoiceID),
		errors.Is(err, domain.ErrInvalidLifeID),
		errors.Is(err, domain.ErrInvalidCharacterID),
		errors.Is(err, domain.ErrInvalidEventID),
		errors.Is(err, domain.ErrInvalidChoiceID),
		errors.Is(err, domain.ErrInvalidTurn):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())

	case errors.Is(err, domain.ErrChoiceAlreadyExists):
		return echo.NewHTTPError(http.StatusConflict, err.Error())

	case errors.Is(err, playerchoiceapp.ErrLifeNotFound),
		errors.Is(err, playerchoiceapp.ErrEventNotFound),
		errors.Is(err, playerchoiceapp.ErrChoiceNotFound):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())

	case errors.Is(err, playerchoiceapp.ErrTurnMismatch),
		errors.Is(err, playerchoiceapp.ErrLifeMismatch):
		return echo.NewHTTPError(http.StatusConflict, err.Error())

	default:
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}
}

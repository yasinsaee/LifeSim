package rest

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/character/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/character/domain"
)

type Handler struct {
	uc application.UseCases
}

func NewHandler(uc application.UseCases) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) Create(c echo.Context) error {
	req := new(CreateRequest)

	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	character, err := h.uc.Create(
		c.Request().Context(),
		application.CreateInput{
			Name:   req.Name,
			Gender: req.Gender,
		},
	)
	if err != nil {
		return handleError(err)
	}

	return c.JSON(http.StatusCreated, toResponse(character))
}

func (h *Handler) Get(c echo.Context) error {
	character, err := h.uc.Get(
		c.Request().Context(),
		c.Param("id"),
	)
	if err != nil {
		return handleError(err)
	}

	return c.JSON(http.StatusOK, toResponse(character))
}

func (h *Handler) AgeUp(c echo.Context) error {
	character, err := h.uc.AgeUp(
		c.Request().Context(),
		c.Param("id"),
	)
	if err != nil {
		return handleError(err)
	}

	return c.JSON(http.StatusOK, toResponse(character))
}

func handleError(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidName),
		errors.Is(err, domain.ErrInvalidGender):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())

	case errors.Is(err, domain.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())

	case errors.Is(err, domain.ErrDead),
		errors.Is(err, domain.ErrConflict):
		return echo.NewHTTPError(http.StatusConflict, err.Error())

	default:
		slog.Error("character request failed", "err", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
}

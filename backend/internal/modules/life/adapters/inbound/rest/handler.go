package rest

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/life/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/life/domain"
)

type Handler struct {
	uc application.UseCases
}

func NewHandler(uc application.UseCases) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) Create(c echo.Context) error {
	var req CreateLifeRequest

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	id, err := newID()
	if err != nil {
		return handleError(c, err)
	}

	input, err := req.toInput(id)
	if err != nil {
		return handleError(c, err)
	}

	life, err := h.uc.Create(c.Request().Context(), input)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(http.StatusCreated, toLifeResponse(life))
}

func (h *Handler) Get(c echo.Context) error {
	life, err := h.uc.Get(c.Request().Context(), c.Param("characterID"))
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(http.StatusOK, toLifeResponse(life))
}

func (h *Handler) AdvanceTurn(c echo.Context) error {
	life, err := h.uc.AdvanceTurn(c.Request().Context(), application.AdvanceTurnInput{
		CharacterID: c.Param("characterID"),
	})
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(http.StatusOK, toLifeResponse(life))
}

func (h *Handler) End(c echo.Context) error {
	life, err := h.uc.End(c.Request().Context(), application.EndLifeInput{
		CharacterID: c.Param("characterID"),
	})
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(http.StatusOK, toLifeResponse(life))
}

func parseDate(value string) (domain.Date, error) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return domain.Date{}, domain.ErrInvalidDate
	}

	return domain.NewDate(parsed.Year(), int(parsed.Month()), parsed.Day())
}

func newID() (string, error) {
	bytes := make([]byte, 16)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return hex.EncodeToString(bytes), nil
}

func handleError(c echo.Context, err error) error {
	switch {
	case errors.Is(err, application.ErrLifeNotFound):
		return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})

	case errors.Is(err, application.ErrLifeExists),
		errors.Is(err, domain.ErrInvalidID),
		errors.Is(err, domain.ErrInvalidCharacterID),
		errors.Is(err, domain.ErrInvalidDate),
		errors.Is(err, domain.ErrBirthDateInFuture),
		errors.Is(err, domain.ErrLifeAlreadyEnded):
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})

	default:
		slog.Error("life module error", "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}
}
package rest

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/event/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/event/domain"
)

type Handler struct {
	service application.UseCases
}

func NewHandler(service application.UseCases) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Create(c echo.Context) error {
	var request CreateEventRequest

	if err := c.Bind(&request); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	event, err := h.service.Create(c.Request().Context(), request.ToInput())
	if err != nil {
		return h.handleError(err)
	}

	return c.JSON(http.StatusCreated, toEventResponse(event))
}

func (h *Handler) GetByID(c echo.Context) error {
	event, err := h.service.GetByID(
		c.Request().Context(),
		c.Param("id"),
	)
	if err != nil {
		return h.handleError(err)
	}

	return c.JSON(http.StatusOK, toEventResponse(event))
}

func (h *Handler) List(c echo.Context) error {
	filter := application.ListFilter{
		Category: domain.EventCategory(c.QueryParam("category")),
		Status:   domain.EventStatus(c.QueryParam("status")),
		Limit:    20,
		Offset:   0,
	}

	if value := c.QueryParam("limit"); value != "" {
		limit, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid limit")
		}
		filter.Limit = limit
	}

	if value := c.QueryParam("offset"); value != "" {
		offset, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid offset")
		}
		filter.Offset = offset
	}

	events, err := h.service.List(c.Request().Context(), filter)
	if err != nil {
		return h.handleError(err)
	}

	return c.JSON(http.StatusOK, toEventResponses(events))
}

func (h *Handler) Update(c echo.Context) error {
	var request UpdateEventRequest

	if err := c.Bind(&request); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	event, err := h.service.Update(
		c.Request().Context(),
		request.ToInput(c.Param("id")),
	)
	if err != nil {
		return h.handleError(err)
	}

	return c.JSON(http.StatusOK, toEventResponse(event))
}

func (h *Handler) Activate(c echo.Context) error {
	event, err := h.service.Activate(
		c.Request().Context(),
		c.Param("id"),
	)
	if err != nil {
		return h.handleError(err)
	}

	return c.JSON(http.StatusOK, toEventResponse(event))
}

func (h *Handler) Deactivate(c echo.Context) error {
	event, err := h.service.Deactivate(
		c.Request().Context(),
		c.Param("id"),
	)
	if err != nil {
		return h.handleError(err)
	}

	return c.JSON(http.StatusOK, toEventResponse(event))
}

func (h *Handler) Delete(c echo.Context) error {
	if err := h.service.Delete(
		c.Request().Context(),
		c.Param("id"),
	); err != nil {
		return h.handleError(err)
	}

	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) handleError(err error) error {
	switch {
	case errors.Is(err, application.ErrEventExists):
		return echo.NewHTTPError(http.StatusConflict, err.Error())

	case errors.Is(err, domain.ErrInvalidEventID),
		errors.Is(err, domain.ErrInvalidEventCode),
		errors.Is(err, domain.ErrInvalidEventTitle),
		errors.Is(err, domain.ErrInvalidEventCategory),
		errors.Is(err, domain.ErrInvalidEventStatus),
		errors.Is(err, domain.ErrInvalidEventWeight),
		errors.Is(err, domain.ErrInvalidEventAgeRange),
		errors.Is(err, domain.ErrNoEventChoices),
		errors.Is(err, domain.ErrDuplicateChoiceID),
		errors.Is(err, domain.ErrInvalidChoiceID),
		errors.Is(err, domain.ErrInvalidChoiceText):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())

	default:
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}
}

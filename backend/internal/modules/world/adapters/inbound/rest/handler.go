
package rest

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/world/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/world/domain"
)

type Handler struct {
	uc *application.Service
}

func NewHandler(uc *application.Service) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) CreateCountry(c echo.Context) error {
	req := new(CreateCountryRequest)

	if err := c.Bind(req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	id, err := newID()
	if err != nil {
		return handleError(err)
	}

	languages := make([]application.LanguageInput, 0, len(req.OfficialLanguages))

	for _, language := range req.OfficialLanguages {
		languages = append(languages, application.LanguageInput{
			Code: language.Code,
			Name: language.Name,
		})
	}

	country, err := h.uc.CreateCountry(
		c.Request().Context(),
		application.CreateCountryInput{
			ID:        id,
			Name:      req.Name,
			ISO2:      req.ISO2,
			ISO3:      req.ISO3,
			Continent: req.Continent,
			Currency: application.CurrencyInput{
				Code:   req.Currency.Code,
				Name:   req.Currency.Name,
				Symbol: req.Currency.Symbol,
			},
			OfficialLanguages: languages,
			TimeZone:          req.TimeZone,
		},
	)
	if err != nil {
		return handleError(err)
	}

	return c.JSON(http.StatusCreated, toCountryResponse(country))
}

func (h *Handler) GetCountry(c echo.Context) error {
	country, err := h.uc.GetCountry(
		c.Request().Context(),
		c.Param("id"),
	)
	if err != nil {
		return handleError(err)
	}

	return c.JSON(http.StatusOK, toCountryResponse(country))
}

func (h *Handler) CreateRegion(c echo.Context) error {
	req := new(CreateRegionRequest)

	if err := c.Bind(req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	id, err := newID()
	if err != nil {
		return handleError(err)
	}

	region, err := h.uc.CreateRegion(
		c.Request().Context(),
		application.CreateRegionInput{
			ID:        id,
			CountryID: req.CountryID,
			ParentID:  req.ParentID,
			Name:      req.Name,
			Code:      req.Code,
			Type:      req.Type,
		},
	)
	if err != nil {
		return handleError(err)
	}

	return c.JSON(http.StatusCreated, toRegionResponse(region))
}

func (h *Handler) CreateCity(c echo.Context) error {
	req := new(CreateCityRequest)

	if err := c.Bind(req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	id, err := newID()
	if err != nil {
		return handleError(err)
	}

	city, err := h.uc.CreateCity(
		c.Request().Context(),
		application.CreateCityInput{
			ID:         id,
			CountryID:  req.CountryID,
			RegionID:   req.RegionID,
			Name:       req.Name,
			Latitude:   req.Latitude,
			Longitude:  req.Longitude,
			Population: req.Population,
			TimeZone:   req.TimeZone,
			IsCapital:  req.IsCapital,
		},
	)
	if err != nil {
		return handleError(err)
	}

	return c.JSON(http.StatusCreated, toCityResponse(city))
}

func newID() (string, error) {
	var id [16]byte

	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}

	return hex.EncodeToString(id[:]), nil
}

func handleError(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidID),
		errors.Is(err, domain.ErrInvalidName),
		errors.Is(err, domain.ErrInvalidCode),
		errors.Is(err, domain.ErrInvalidContinent),
		errors.Is(err, domain.ErrInvalidCurrency),
		errors.Is(err, domain.ErrInvalidLanguage),
		errors.Is(err, domain.ErrInvalidTimeZone),
		errors.Is(err, domain.ErrInvalidCoordinates),
		errors.Is(err, domain.ErrInvalidRegionType),
		errors.Is(err, domain.ErrInvalidParent):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())

	case errors.Is(err, application.ErrCountryNotFound),
		errors.Is(err, application.ErrRegionNotFound),
		errors.Is(err, application.ErrCityNotFound):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())

	default:
		slog.Error("world request failed", "err", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
}

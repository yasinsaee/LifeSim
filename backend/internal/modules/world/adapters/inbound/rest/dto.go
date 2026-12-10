
package rest

import (
	"github.com/yasinsaee/LifeSim/backend/internal/modules/world/domain"
)

type CreateCountryRequest struct {
	Name              string            `json:"name"`
	ISO2              string            `json:"iso2"`
	ISO3              string            `json:"iso3"`
	Continent         string            `json:"continent"`
	Currency          CurrencyRequest   `json:"currency"`
	OfficialLanguages []LanguageRequest `json:"official_languages"`
	TimeZone          string            `json:"time_zone"`
}

type CurrencyRequest struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}

type LanguageRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type CreateRegionRequest struct {
	CountryID string `json:"country_id"`
	ParentID  string `json:"parent_id"`
	Name      string `json:"name"`
	Code      string `json:"code"`
	Type      string `json:"type"`
}

type CreateCityRequest struct {
	CountryID  string  `json:"country_id"`
	RegionID   string  `json:"region_id"`
	Name       string  `json:"name"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	Population uint64  `json:"population"`
	TimeZone   string  `json:"time_zone"`
	IsCapital  bool    `json:"is_capital"`
}

type CountryResponse struct {
	ID                string            `json:"id"`
	Name              string            `json:"name"`
	ISO2              string            `json:"iso2"`
	ISO3              string            `json:"iso3"`
	Continent         string            `json:"continent"`
	Currency          CurrencyResponse  `json:"currency"`
	OfficialLanguages []LanguageResponse `json:"official_languages"`
	TimeZone          string            `json:"time_zone"`
}

type CurrencyResponse struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}

type LanguageResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type RegionResponse struct {
	ID        string `json:"id"`
	CountryID string `json:"country_id"`
	ParentID  string `json:"parent_id,omitempty"`
	Name      string `json:"name"`
	Code      string `json:"code,omitempty"`
	Type      string `json:"type"`
}

type CityResponse struct {
	ID          string  `json:"id"`
	CountryID   string  `json:"country_id"`
	RegionID    string  `json:"region_id,omitempty"`
	Name        string  `json:"name"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Population  uint64  `json:"population"`
	TimeZone    string  `json:"time_zone"`
	IsCapital   bool    `json:"is_capital"`
}

func toCountryResponse(c *domain.Country) CountryResponse {
	languages := make([]LanguageResponse, 0, len(c.OfficialLanguages))

	for _, language := range c.OfficialLanguages {
		languages = append(languages, LanguageResponse{
			Code: language.Code,
			Name: language.Name,
		})
	}

	return CountryResponse{
		ID:        c.ID,
		Name:      c.Name,
		ISO2:      c.ISO2,
		ISO3:      c.ISO3,
		Continent: string(c.Continent),
		Currency: CurrencyResponse{
			Code:   c.Currency.Code,
			Name:   c.Currency.Name,
			Symbol: c.Currency.Symbol,
		},
		OfficialLanguages: languages,
		TimeZone:          c.TimeZone,
	}
}

func toRegionResponse(r *domain.Region) RegionResponse {
	return RegionResponse{
		ID:        r.ID,
		CountryID: r.CountryID,
		ParentID:  r.ParentID,
		Name:      r.Name,
		Code:      r.Code,
		Type:      string(r.Type),
	}
}

func toCityResponse(c *domain.City) CityResponse {
	return CityResponse{
		ID:         c.ID,
		CountryID:  c.CountryID,
		RegionID:   c.RegionID,
		Name:       c.Name,
		Latitude:   c.Coordinates.Latitude,
		Longitude:  c.Coordinates.Longitude,
		Population: c.Population.Total,
		TimeZone:   c.TimeZone,
		IsCapital:  c.IsCapital,
	}
}


package domain

import (
	"strings"
	"time"
)

type Country struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	ISO2            string     `json:"iso2"`
	ISO3            string     `json:"iso3"`
	Continent       Continent  `json:"continent"`
	Currency        Currency   `json:"currency"`
	OfficialLanguages []Language `json:"official_languages"`
	TimeZone        string     `json:"time_zone"`
}

func NewCountry(
	id string,
	name string,
	iso2 string,
	iso3 string,
	continent Continent,
	currency Currency,
	languages []Language,
	timeZone string,
) (*Country, error) {
	c := &Country{
		ID:                strings.TrimSpace(id),
		Name:              strings.TrimSpace(name),
		ISO2:              strings.ToUpper(strings.TrimSpace(iso2)),
		ISO3:              strings.ToUpper(strings.TrimSpace(iso3)),
		Continent:         continent,
		Currency:          currency,
		OfficialLanguages: languages,
		TimeZone:          strings.TrimSpace(timeZone),
	}

	if err := c.Validate(); err != nil {
		return nil, err
	}

	return c, nil
}

func (c *Country) Validate() error {
	if c.ID == "" {
		return ErrInvalidID
	}

	if c.Name == "" {
		return ErrInvalidName
	}

	if len(c.ISO2) != 2 || len(c.ISO3) != 3 {
		return ErrInvalidCode
	}

	if !c.Continent.IsValid() {
		return ErrInvalidContinent
	}

	if _, err := NewCurrency(
		c.Currency.Code,
		c.Currency.Name,
		c.Currency.Symbol,
	); err != nil {
		return err
	}

	if len(c.OfficialLanguages) == 0 {
		return ErrInvalidLanguage
	}

	for _, language := range c.OfficialLanguages {
		if language.Code == "" || language.Name == "" {
			return ErrInvalidLanguage
		}
	}

	if _, err := time.LoadLocation(c.TimeZone); err != nil {
		return ErrInvalidTimeZone
	}

	return nil
}


package domain

import "strings"

type City struct {
	ID          string      `json:"id"`
	CountryID   string      `json:"country_id"`
	RegionID    string      `json:"region_id,omitempty"`
	Name        string      `json:"name"`
	Coordinates Coordinates `json:"coordinates"`
	Population  Population  `json:"population"`
	TimeZone    string      `json:"time_zone"`
	IsCapital   bool        `json:"is_capital"`
}

func NewCity(
	id string,
	countryID string,
	regionID string,
	name string,
	coordinates Coordinates,
	population Population,
	timeZone string,
	isCapital bool,
) (*City, error) {
	c := &City{
		ID:          strings.TrimSpace(id),
		CountryID:   strings.TrimSpace(countryID),
		RegionID:    strings.TrimSpace(regionID),
		Name:        strings.TrimSpace(name),
		Coordinates: coordinates,
		Population:  population,
		TimeZone:    strings.TrimSpace(timeZone),
		IsCapital:   isCapital,
	}

	if err := c.Validate(); err != nil {
		return nil, err
	}

	return c, nil
}

func (c *City) Validate() error {
	if c.ID == "" {
		return ErrInvalidID
	}

	if c.CountryID == "" {
		return ErrCountryIDRequired
	}

	if c.Name == "" {
		return ErrInvalidName
	}

	if _, err := NewCoordinates(
		c.Coordinates.Latitude,
		c.Coordinates.Longitude,
	); err != nil {
		return err
	}

	if _, err := NewPopulation(c.Population.Total); err != nil {
		return err
	}

	if c.TimeZone != "" {
		if err := validateTimeZone(c.TimeZone); err != nil {
			return err
		}
	}

	return nil
}

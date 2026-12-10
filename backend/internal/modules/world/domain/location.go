package domain

import "strings"

type LocationType string

const (
	LocationTypeResidential LocationType = "residential"
	LocationTypeEducation   LocationType = "education"
	LocationTypeHealthcare  LocationType = "healthcare"
	LocationTypeWorkplace   LocationType = "workplace"
	LocationTypeCommercial  LocationType = "commercial"
	LocationTypeOther       LocationType = "other"
)

type Location struct {
	ID          string       `json:"id"`
	CityID      string       `json:"city_id"`
	Name        string       `json:"name"`
	Type        LocationType `json:"type"`
	Coordinates *Coordinates `json:"coordinates,omitempty"`
}

func NewLocation(
	id string,
	cityID string,
	name string,
	locationType LocationType,
	coordinates *Coordinates,
) (*Location, error) {
	location := &Location{
		ID:          strings.TrimSpace(id),
		CityID:      strings.TrimSpace(cityID),
		Name:        strings.TrimSpace(name),
		Type:        locationType,
		Coordinates: coordinates,
	}

	if err := location.Validate(); err != nil {
		return nil, err
	}

	return location, nil
}

func (l *Location) Validate() error {
	if l.ID == "" {
		return ErrInvalidID
	}

	if l.CityID == "" {
		return ErrCityIDRequired
	}

	if l.Name == "" {
		return ErrInvalidName
	}

	switch l.Type {
	case LocationTypeResidential,
		LocationTypeEducation,
		LocationTypeHealthcare,
		LocationTypeWorkplace,
		LocationTypeCommercial,
		LocationTypeOther:
	default:
		return ErrInvalidLocationType
	}

	if l.Coordinates != nil {
		if l.Coordinates.Latitude < -90 ||
			l.Coordinates.Latitude > 90 ||
			l.Coordinates.Longitude < -180 ||
			l.Coordinates.Longitude > 180 {
			return ErrInvalidCoordinates
		}
	}

	return nil
}

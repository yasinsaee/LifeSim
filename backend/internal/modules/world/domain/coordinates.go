package domain

type Coordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func NewCoordinates(latitude, longitude float64) (Coordinates, error) {
	c := Coordinates{
		Latitude:  latitude,
		Longitude: longitude,
	}

	if latitude < -90 || latitude > 90 ||
		longitude < -180 || longitude > 180 {
		return Coordinates{}, ErrInvalidCoordinates
	}

	return c, nil
}

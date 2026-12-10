package domain

import "errors"

var (
	ErrInvalidID           = errors.New("invalid id")
	ErrInvalidName         = errors.New("invalid name")
	ErrInvalidCode         = errors.New("invalid code")
	ErrInvalidContinent    = errors.New("invalid continent")
	ErrInvalidCurrency     = errors.New("invalid currency")
	ErrInvalidLanguage     = errors.New("invalid language")
	ErrInvalidCoordinates  = errors.New("invalid coordinates")
	ErrInvalidTimeZone     = errors.New("invalid time zone")
	ErrInvalidRegionType   = errors.New("invalid region type")
	ErrInvalidParent       = errors.New("invalid parent")
	ErrCountryIDRequired   = errors.New("country id is required")
	ErrCityIDRequired      = errors.New("city id is required")
	ErrInvalidLocationType = errors.New("invalid location type")
)

package domain

import "errors"

var (
	ErrInvalidEventID       = errors.New("invalid event id")
	ErrInvalidEventCode     = errors.New("invalid event code")
	ErrInvalidEventTitle    = errors.New("invalid event title")
	ErrInvalidEventCategory = errors.New("invalid event category")
	ErrInvalidEventWeight   = errors.New("invalid event weight")
	ErrInvalidEventAgeRange = errors.New("invalid event age range")
	ErrNoEventChoices       = errors.New("event must have at least one choice")
	ErrDuplicateChoiceID    = errors.New("duplicate choice id")
	ErrInvalidEventStatus   = errors.New("invalid event status")
	ErrEventExists          = errors.New("event already exists")
)

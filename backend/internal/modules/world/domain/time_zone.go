package domain

import "time"

type TimeZone string

func NewTimeZone(name string) (TimeZone, error) {
	if _, err := time.LoadLocation(name); err != nil {
		return "", ErrInvalidTimeZone
	}

	return TimeZone(name), nil
}

func validateTimeZone(name string) error {
	_, err := NewTimeZone(name)
	return err
}

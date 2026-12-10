
package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

const maxNameLen = 40

type Character struct {
	ID        string
	Name      string
	Gender    Gender
	BirthDate time.Time
	CreatedAt time.Time
}

func New(
	id string,
	name string,
	gender Gender,
	now time.Time,
) (*Character, error) {
	name = strings.TrimSpace(name)

	if id == "" {
		return nil, ErrInvalidID
	}

	if n := utf8.RuneCountInString(name); n == 0 || n > maxNameLen {
		return nil, ErrInvalidName
	}

	if !gender.Valid() {
		return nil, ErrInvalidGender
	}

	return &Character{
		ID:        id,
		Name:      name,
		Gender:    gender,
		BirthDate: now,
		CreatedAt: now,
	}, nil
}

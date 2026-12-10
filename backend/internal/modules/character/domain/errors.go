package domain

import "errors"

var (
	ErrNotFound      = errors.New("character not found")
	ErrConflict      = errors.New("character was changed by another request, retry")
	ErrDead          = errors.New("character is dead")
	ErrInvalidName   = errors.New("name must be 1-40 characters")
	ErrInvalidGender = errors.New("gender must be male, female or non_binary")
	ErrInvalidID     = errors.New("invalid id")
)

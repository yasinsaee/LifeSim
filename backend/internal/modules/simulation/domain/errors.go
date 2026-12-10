package domain

import "errors"

var (
	ErrInvalidCharacterID = errors.New("invalid character id")
	ErrExecutionExists    = errors.New("turn execution already exists")
)

package domain

import "errors"

var (
	ErrInvalidCharacterID     = errors.New("invalid character id")
	ErrExecutionExists        = errors.New("turn execution already exists")
	ErrInvalidTurn            = errors.New("turn is invalid")
	ErrExecutionOwnershipLost = errors.New("execution ownership lost")
)

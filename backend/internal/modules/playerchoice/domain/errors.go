
package domain

import "errors"

var (
	ErrInvalidPlayerChoiceID = errors.New("invalid player choice id")
	ErrInvalidLifeID         = errors.New("invalid life id")
	ErrInvalidCharacterID    = errors.New("invalid character id")
	ErrInvalidEventID        = errors.New("invalid event id")
	ErrInvalidChoiceID       = errors.New("invalid choice id")
	ErrInvalidTurn           = errors.New("invalid turn")
	ErrChoiceAlreadyExists   = errors.New("choice already exists")
)

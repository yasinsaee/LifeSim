package domain

import "errors"

var (
	ErrInvalidID           = errors.New("invalid id")
	ErrInvalidCharacterID  = errors.New("invalid character id")
	ErrInvalidDate         = errors.New("invalid date")
	ErrBirthDateInFuture   = errors.New("birth date cannot be in the future")
	ErrInvalidStatus       = errors.New("invalid life status")
	ErrLifeAlreadyEnded    = errors.New("life has already ended")
	ErrLifeNotStarted      = errors.New("life has not started")
	ErrInvalidTurn         = errors.New("invalid turn")
	ErrInvalidExecutionID  = errors.New("invalid execution id")
	ErrInvalidAttributes   = errors.New("invalid attributes")
	ErrInvalidMoney        = errors.New("invalid money")
	ErrInvalidHistoryEntry = errors.New("invalid history entry")
	ErrRevisionOverflow    = errors.New("life revision overflow")
	ErrInvalidDice         = errors.New("invalid dice")
	ErrInvalidEffectID     = errors.New("invalid effect id")
)

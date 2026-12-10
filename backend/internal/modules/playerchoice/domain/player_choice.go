package domain

import "time"

type PlayerChoice struct {
	ID          string
	LifeID      string
	CharacterID string
	EventID     string
	ChoiceID    string
	Turn        uint64
	CreatedAt   time.Time
}

func NewPlayerChoice(id string, lifeID string, characterID string, eventID string, choiceID string,
	turn uint64, now time.Time) (*PlayerChoice, error) {
	choice := &PlayerChoice{
		ID:          id,
		LifeID:      lifeID,
		CharacterID: characterID,
		EventID:     eventID,
		ChoiceID:    choiceID,
		Turn:        turn,
		CreatedAt:   now.UTC(),
	}

	if err := choice.Validate(); err != nil {
		return nil, err
	}

	return choice, nil
}

func (c *PlayerChoice) Validate() error {
	if c.ID == "" {
		return ErrInvalidPlayerChoiceID
	}

	if c.LifeID == "" {
		return ErrInvalidLifeID
	}

	if c.CharacterID == "" {
		return ErrInvalidCharacterID
	}

	if c.EventID == "" {
		return ErrInvalidEventID
	}

	if c.ChoiceID == "" {
		return ErrInvalidChoiceID
	}

	if c.Turn == 0 {
		return ErrInvalidTurn
	}

	return nil
}

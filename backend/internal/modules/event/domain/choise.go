package domain

import "errors"

var (
	ErrInvalidChoiceID   = errors.New("invalid choice id")
	ErrInvalidChoiceText = errors.New("invalid choice text")
)

type Choice struct {
	ID          string
	Text        string
	Description string
}

func NewChoice(id, text, description string) (*Choice, error) {
	choice := &Choice{
		ID:          id,
		Text:        text,
		Description: description,
	}

	if err := choice.Validate(); err != nil {
		return nil, err
	}

	return choice, nil
}

func (c *Choice) Validate() error {
	if c.ID == "" {
		return ErrInvalidChoiceID
	}

	if c.Text == "" {
		return ErrInvalidChoiceText
	}

	return nil
}

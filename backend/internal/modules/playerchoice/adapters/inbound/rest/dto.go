
package rest

import (
	"time"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/playerchoice/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/playerchoice/domain"
)

type SelectChoiceRequest struct {
	LifeID  string `json:"life_id"`
	EventID string `json:"event_id"`
	ChoiceID string `json:"choice_id"`
	Turn    uint64 `json:"turn"`
}

func (r SelectChoiceRequest) ToInput(characterID string) application.SelectChoiceInput {
	return application.SelectChoiceInput{
		LifeID:      r.LifeID,
		CharacterID: characterID,
		EventID:     r.EventID,
		ChoiceID:    r.ChoiceID,
		Turn:        r.Turn,
	}
}

type PlayerChoiceResponse struct {
	ID          string    `json:"id"`
	LifeID      string    `json:"life_id"`
	CharacterID string    `json:"character_id"`
	EventID     string    `json:"event_id"`
	ChoiceID    string    `json:"choice_id"`
	Turn        uint64    `json:"turn"`
	CreatedAt   time.Time `json:"created_at"`
}

func toPlayerChoiceResponse(choice *domain.PlayerChoice) *PlayerChoiceResponse {
	if choice == nil {
		return nil
	}

	return &PlayerChoiceResponse{
		ID:          choice.ID,
		LifeID:      choice.LifeID,
		CharacterID: choice.CharacterID,
		EventID:     choice.EventID,
		ChoiceID:    choice.ChoiceID,
		Turn:        choice.Turn,
		CreatedAt:   choice.CreatedAt,
	}
}

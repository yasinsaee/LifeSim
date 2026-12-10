package mongodb

import (
	"time"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/playerchoice/domain"
)

type PlayerChoiceRecord struct {
	ID          string    `bson:"_id"`
	LifeID      string    `bson:"life_id"`
	CharacterID string    `bson:"character_id"`
	EventID     string    `bson:"event_id"`
	ChoiceID    string    `bson:"choice_id"`
	Turn        uint64    `bson:"turn"`
	CreatedAt   time.Time `bson:"created_at"`
}

func toRecord(choice *domain.PlayerChoice) *PlayerChoiceRecord {
	return &PlayerChoiceRecord{
		ID:          choice.ID,
		LifeID:      choice.LifeID,
		CharacterID: choice.CharacterID,
		EventID:     choice.EventID,
		ChoiceID:    choice.ChoiceID,
		Turn:        choice.Turn,
		CreatedAt:   choice.CreatedAt,
	}
}

func (r *PlayerChoiceRecord) toDomain() *domain.PlayerChoice {
	return &domain.PlayerChoice{
		ID:          r.ID,
		LifeID:      r.LifeID,
		CharacterID: r.CharacterID,
		EventID:     r.EventID,
		ChoiceID:    r.ChoiceID,
		Turn:        r.Turn,
		CreatedAt:   r.CreatedAt,
	}
}
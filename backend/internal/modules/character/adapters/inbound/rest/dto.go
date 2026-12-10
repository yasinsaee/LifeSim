
package rest

import (
	"time"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/character/domain"
)

type CreateRequest struct {
	Name   string `json:"name"`
	Gender string `json:"gender"`
}

type CharacterResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Gender    string    `json:"gender"`
	BirthDate time.Time `json:"birth_date"`
	CreatedAt time.Time `json:"created_at"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func toResponse(character *domain.Character) CharacterResponse {
	return CharacterResponse{
		ID:        character.ID,
		Name:      character.Name,
		Gender:    string(character.Gender),
		BirthDate: character.BirthDate,
		CreatedAt: character.CreatedAt,
	}
}

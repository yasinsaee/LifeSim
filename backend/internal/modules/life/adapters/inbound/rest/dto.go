package rest

import (
	"github.com/yasinsaee/LifeSim/backend/internal/modules/life/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/life/domain"
)

type CreateLifeRequest struct {
	CharacterID string `json:"character_id"`
	BirthDate   string `json:"birth_date"`
	CurrentDate string `json:"current_date"`
}

type LifeResponse struct {
	ID          string        `json:"id"`
	CharacterID string        `json:"character_id"`
	BirthDate   string        `json:"birth_date"`
	CurrentDate string        `json:"current_date"`
	Age         uint16        `json:"age"`
	Turn        uint64        `json:"turn"`
	Status      domain.Status `json:"status"`
}

func toLifeResponse(life *domain.Life) LifeResponse {
	return LifeResponse{
		ID:          life.ID,
		CharacterID: life.CharacterID,
		BirthDate:   life.BirthDate.String(),
		CurrentDate: life.CurrentDate.String(),
		Age:         life.Age,
		Turn:        life.Turn,
		Status:      life.Status,
	}
}

func (r CreateLifeRequest) toInput(id string) (application.CreateLifeInput, error) {
	var input application.CreateLifeInput

	currentDate, err := parseDate(r.CurrentDate)
	if err != nil {
		return input, err
	}

	input = application.CreateLifeInput{
		ID:          id,
		CharacterID: r.CharacterID,
		CurrentDate: currentDate,
	}

	return input, nil
}

package rest

import "github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/application"

type AdvanceRequest struct {
	ExpectedTurn *uint64 `json:"expected_turn"`
}

type AdvanceResponse struct {
	Status       string                `json:"status"`
	Life         *LifeResponse         `json:"life,omitempty"`
	PendingEvent *EventResponse        `json:"event,omitempty"`
}

type LifeResponse struct {
	CharacterID string `json:"character_id"`
	Age         uint16 `json:"age"`
	Turn        uint64 `json:"turn"`
	Year        int    `json:"year"`
	Month       int    `json:"month"`
	Day         int    `json:"day"`
}

type EventResponse struct {
	ID          string               `json:"id"`
	Code        string               `json:"code"`
	Title       string               `json:"title"`
	Description string               `json:"description"`
	Choices     []EventChoiceResponse `json:"choices"`
}

type EventChoiceResponse struct {
	ID          string `json:"id"`
	Text        string `json:"text"`
	Description string `json:"description,omitempty"`
}

type ResumeRequest struct {
	ExpectedTurn *uint64 `json:"expected_turn"`
}

func toAdvanceResponse(result *application.TurnResponse) *AdvanceResponse {
	if result == nil {
		return nil
	}

	response := &AdvanceResponse{
		Status: string(result.Status),
	}

	if result.Life != nil {
		response.Life = &LifeResponse{
			CharacterID: result.Life.CharacterID,
			Age:         result.Life.Age,
			Turn:        result.Life.Turn,
			Year:        result.Life.Year,
			Month:       result.Life.Month,
			Day:         result.Life.Day,
		}
	}

	if result.PendingEvent != nil {
		event := result.PendingEvent

		response.PendingEvent = &EventResponse{
			ID:          event.ID,
			Code:        event.Code,
			Title:       event.Title,
			Description: event.Description,
			Choices:     make([]EventChoiceResponse, 0, len(event.Choices)),
		}

		for _, choice := range event.Choices {
			response.PendingEvent.Choices = append(
				response.PendingEvent.Choices,
				EventChoiceResponse{
					ID:          choice.ID,
					Text:        choice.Text,
					Description: choice.Description,
				},
			)
		}
	}

	return response
}
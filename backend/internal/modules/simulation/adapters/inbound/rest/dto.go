package rest

import "github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/application"

type AdvanceResponse struct {
	CharacterID string `json:"character_id"`
	Age         uint16 `json:"age"`
	Turn        uint64 `json:"turn"`
	Year        int    `json:"year"`
	Month       int    `json:"month"`
	Day         int    `json:"day"`
}

type AdvanceRequest struct {
	ExpectedTurn *uint64 `json:"expected_turn"`
}

func toAdvanceResponse(state *application.LifeState) *AdvanceResponse {
	if state == nil {
		return nil
	}

	return &AdvanceResponse{
		CharacterID: state.CharacterID,
		Age:         state.Age,
		Turn:        state.Turn,
		Year:        state.Year,
		Month:       state.Month,
		Day:         state.Day,
	}
}
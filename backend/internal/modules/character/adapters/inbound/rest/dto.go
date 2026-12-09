// Package rest is the inbound HTTP adapter of the character module.
package rest

import (
	"time"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/character/domain"
)

// CreateRequest is the body of POST /api/characters.
type CreateRequest struct {
	Name   string `json:"name"`
	Gender string `json:"gender"` // male | female | non_binary
}

type AttributesResponse struct {
	Health    int `json:"health"`
	Happiness int `json:"happiness"`
	Smarts    int `json:"smarts"`
	Looks     int `json:"looks"`
}

type HistoryEntryResponse struct {
	Age  int    `json:"age"`
	Text string `json:"text"`
}

type CharacterResponse struct {
	ID         string                 `json:"id"`
	Name       string                 `json:"name"`
	Gender     string                 `json:"gender"`
	Age        int                    `json:"age"`
	Stage      string                 `json:"stage"`
	Status     string                 `json:"status"`
	Attributes AttributesResponse     `json:"attributes"`
	Money      int                    `json:"money"`
	History    []HistoryEntryResponse `json:"history"`
	CreatedAt  time.Time              `json:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func toResponse(c *domain.Character) CharacterResponse {
	history := make([]HistoryEntryResponse, 0, len(c.History))
	for _, h := range c.History {
		history = append(history, HistoryEntryResponse{Age: h.Age, Text: h.Text})
	}
	return CharacterResponse{
		ID:     c.ID,
		Name:   c.Name,
		Gender: string(c.Gender),
		Age:    c.Age,
		Stage:  string(c.Stage()),
		Status: string(c.Status),
		Attributes: AttributesResponse{
			Health:    c.Attributes.Health,
			Happiness: c.Attributes.Happiness,
			Smarts:    c.Attributes.Smarts,
			Looks:     c.Attributes.Looks,
		},
		Money:     c.Money,
		History:   history,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

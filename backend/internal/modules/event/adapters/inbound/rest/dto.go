package rest

import (
	"time"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/event/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/event/domain"
)

type CreateEventRequest struct {
	Code        string               `json:"code"`
	Title       string               `json:"title"`
	Description string               `json:"description"`
	Category    domain.EventCategory `json:"category"`
	Weight      uint32               `json:"weight"`
	AgeRange    AgeRangeRequest      `json:"age_range"`
	Choices     []ChoiceRequest      `json:"choices"`
}

type UpdateEventRequest struct {
	Title       string               `json:"title"`
	Description string               `json:"description"`
	Category    domain.EventCategory `json:"category"`
	Weight      uint32               `json:"weight"`
	AgeRange    AgeRangeRequest      `json:"age_range"`
	Choices     []ChoiceRequest      `json:"choices"`
}

type AgeRangeRequest struct {
	Min *uint16 `json:"min"`
	Max *uint16 `json:"max"`
}

type ChoiceRequest struct {
	ID          string `json:"id"`
	Text        string `json:"text"`
	Description string `json:"description"`
}

type EventResponse struct {
	ID          string               `json:"id"`
	Code        string               `json:"code"`
	Title       string               `json:"title"`
	Description string               `json:"description"`
	Category    domain.EventCategory `json:"category"`
	Status      domain.EventStatus   `json:"status"`
	Weight      uint32               `json:"weight"`
	AgeRange    AgeRangeResponse     `json:"age_range"`
	Choices     []ChoiceResponse     `json:"choices"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
}

type AgeRangeResponse struct {
	Min *uint16 `json:"min"`
	Max *uint16 `json:"max"`
}

type ChoiceResponse struct {
	ID          string `json:"id"`
	Text        string `json:"text"`
	Description string `json:"description"`
}

func (r CreateEventRequest) ToInput() application.CreateEventInput {
	return application.CreateEventInput{
		Code:        r.Code,
		Title:       r.Title,
		Description: r.Description,
		Category:    r.Category,
		Weight:      r.Weight,
		AgeRange: domain.AgeRange{
			Min: r.AgeRange.Min,
			Max: r.AgeRange.Max,
		},
		Choices: choicesToDomain(r.Choices),
	}
}

func (r UpdateEventRequest) ToInput(id string) application.UpdateEventInput {
	return application.UpdateEventInput{
		ID:          id,
		Title:       r.Title,
		Description: r.Description,
		Category:    r.Category,
		Weight:      r.Weight,
		AgeRange: domain.AgeRange{
			Min: r.AgeRange.Min,
			Max: r.AgeRange.Max,
		},
		Choices: choicesToDomain(r.Choices),
	}
}

func choicesToDomain(choices []ChoiceRequest) []domain.Choice {
	result := make([]domain.Choice, 0, len(choices))

	for _, choice := range choices {
		result = append(result, domain.Choice{
			ID:          choice.ID,
			Text:        choice.Text,
			Description: choice.Description,
		})
	}

	return result
}

func toEventResponse(event *domain.Event) EventResponse {
	response := EventResponse{
		ID:          event.ID,
		Code:        event.Code,
		Title:       event.Title,
		Description: event.Description,
		Category:    event.Category,
		Status:      event.Status,
		Weight:      event.Weight,
		AgeRange: AgeRangeResponse{
			Min: event.AgeRange.Min,
			Max: event.AgeRange.Max,
		},
		Choices:   make([]ChoiceResponse, 0, len(event.Choices)),
		CreatedAt: event.CreatedAt,
		UpdatedAt: event.UpdatedAt,
	}

	for _, choice := range event.Choices {
		response.Choices = append(response.Choices, ChoiceResponse{
			ID:          choice.ID,
			Text:        choice.Text,
			Description: choice.Description,
		})
	}

	return response
}

func toEventResponses(events []*domain.Event) []EventResponse {
	responses := make([]EventResponse, 0, len(events))

	for _, event := range events {
		responses = append(responses, toEventResponse(event))
	}

	return responses
}
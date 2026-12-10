package application

import (
	"github.com/yasinsaee/LifeSim/backend/internal/modules/event/domain"
)

type CreateEventInput struct {
	Code        string
	Title       string
	Description string
	Category    domain.EventCategory
	Weight      uint32
	AgeRange    domain.AgeRange
	Choices     []domain.Choice
}

type UpdateEventInput struct {
	ID          string
	Title       string
	Description string
	Category    domain.EventCategory
	Weight      uint32
	AgeRange    domain.AgeRange
	Choices     []domain.Choice
}

type ListFilter struct {
	Category domain.EventCategory
	Status   domain.EventStatus
	Limit    int64
	Offset   int64
}

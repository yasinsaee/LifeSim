package mongodb

import (
	"time"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/event/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type AgeRangeRecord struct {
	Min *uint16 `bson:"min,omitempty"`
	Max *uint16 `bson:"max,omitempty"`
}

type ChoiceRecord struct {
	ID          string        `bson:"id"`
	Text        string        `bson:"text"`
	Description string        `bson:"description,omitempty"`
	Effect      domain.Effect `bson:"effect"`
}

type EventRecord struct {
	ID          bson.ObjectID        `bson:"_id,omitempty"`
	Code        string               `bson:"code"`
	Title       string               `bson:"title"`
	Description string               `bson:"description,omitempty"`
	Category    domain.EventCategory `bson:"category"`
	Status      domain.EventStatus   `bson:"status"`
	Weight      uint32               `bson:"weight"`
	AgeRange    AgeRangeRecord       `bson:"age_range"`
	Choices     []ChoiceRecord       `bson:"choices"`
	CreatedAt   time.Time            `bson:"created_at"`
	UpdatedAt   time.Time            `bson:"updated_at"`
}

func toRecord(event *domain.Event) *EventRecord {
	objectID, err := bson.ObjectIDFromHex(event.ID)
	if err != nil {
		objectID = bson.NewObjectID()
	}

	record := &EventRecord{
		ID:          objectID,
		Code:        event.Code,
		Title:       event.Title,
		Description: event.Description,
		Category:    event.Category,
		Status:      event.Status,
		Weight:      event.Weight,
		AgeRange: AgeRangeRecord{
			Min: event.AgeRange.Min,
			Max: event.AgeRange.Max,
		},
		Choices:   make([]ChoiceRecord, 0, len(event.Choices)),
		CreatedAt: event.CreatedAt,
		UpdatedAt: event.UpdatedAt,
	}

	for _, choice := range event.Choices {
		record.Choices = append(record.Choices, ChoiceRecord{
			ID:          choice.ID,
			Text:        choice.Text,
			Description: choice.Description,
			Effect:      choice.Effect,
		})
	}

	return record
}

func toDomain(record *EventRecord) *domain.Event {
	event := &domain.Event{
		ID:          record.ID.Hex(),
		Code:        record.Code,
		Title:       record.Title,
		Description: record.Description,
		Category:    record.Category,
		Status:      record.Status,
		Weight:      record.Weight,
		AgeRange: domain.AgeRange{
			Min: record.AgeRange.Min,
			Max: record.AgeRange.Max,
		},
		Choices:   make([]domain.Choice, 0, len(record.Choices)),
		CreatedAt: record.CreatedAt,
		UpdatedAt: record.UpdatedAt,
	}

	for _, choice := range record.Choices {
		event.Choices = append(event.Choices, domain.Choice{
			ID:          choice.ID,
			Text:        choice.Text,
			Description: choice.Description,
			Effect:      choice.Effect,
		})
	}

	return event
}
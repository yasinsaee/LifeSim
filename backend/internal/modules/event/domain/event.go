package domain

import "time"

type EventStatus string

const (
	EventActive   EventStatus = "active"
	EventInactive EventStatus = "inactive"
)

type EventCategory string

const (
	EventCategoryEducation EventCategory = "education"
	EventCategoryCareer    EventCategory = "career"
	EventCategoryFamily    EventCategory = "family"
	EventCategoryHealth    EventCategory = "health"
	EventCategorySocial    EventCategory = "social"
	EventCategoryFinance   EventCategory = "finance"
	EventCategoryCrime     EventCategory = "crime"
	EventCategoryRandom    EventCategory = "random"
)

type AgeRange struct {
	Min *uint16
	Max *uint16
}

type Event struct {
	ID          string
	Code        string
	Title       string
	Description string
	Category    EventCategory
	Status      EventStatus
	Weight      uint32
	AgeRange    AgeRange
	Choices     []Choice
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewEvent(
	id string,
	code string,
	title string,
	description string,
	category EventCategory,
	weight uint32,
	ageRange AgeRange,
	choices []Choice,
	now time.Time,
) (*Event, error) {
	event := &Event{
		ID:          id,
		Code:        code,
		Title:       title,
		Description: description,
		Category:    category,
		Status:      EventActive,
		Weight:      weight,
		AgeRange:    ageRange,
		Choices:     choices,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := event.Validate(); err != nil {
		return nil, err
	}

	return event, nil
}

func (e *Event) Validate() error {
	if e.ID == "" {
		return ErrInvalidEventID
	}

	if e.Code == "" {
		return ErrInvalidEventCode
	}

	if e.Title == "" {
		return ErrInvalidEventTitle
	}

	if !e.Category.IsValid() {
		return ErrInvalidEventCategory
	}

	if !e.Status.IsValid() {
		return ErrInvalidEventStatus
	}

	if e.Weight == 0 {
		return ErrInvalidEventWeight
	}

	if e.AgeRange.Min != nil &&
		e.AgeRange.Max != nil &&
		*e.AgeRange.Min > *e.AgeRange.Max {
		return ErrInvalidEventAgeRange
	}

	if len(e.Choices) == 0 {
		return ErrNoEventChoices
	}

	seen := make(map[string]struct{}, len(e.Choices))

	for i := range e.Choices {
		if err := e.Choices[i].Validate(); err != nil {
			return err
		}

		if _, exists := seen[e.Choices[i].ID]; exists {
			return ErrDuplicateChoiceID
		}

		seen[e.Choices[i].ID] = struct{}{}
	}

	return nil
}

func (c EventCategory) IsValid() bool {
	switch c {
	case EventCategoryEducation,
		EventCategoryCareer,
		EventCategoryFamily,
		EventCategoryHealth,
		EventCategorySocial,
		EventCategoryFinance,
		EventCategoryCrime,
		EventCategoryRandom:
		return true
	default:
		return false
	}
}

func (s EventStatus) IsValid() bool {
	return s == EventActive || s == EventInactive
}

func (e *Event) IsEligible(age uint16) bool {
	if e.Status != EventActive {
		return false
	}

	if e.AgeRange.Min != nil && age < *e.AgeRange.Min {
		return false
	}

	if e.AgeRange.Max != nil && age > *e.AgeRange.Max {
		return false
	}

	return true
}

func (e *Event) Activate(now time.Time) {
	e.Status = EventActive
	e.UpdatedAt = now
}

func (e *Event) Deactivate(now time.Time) {
	e.Status = EventInactive
	e.UpdatedAt = now
}

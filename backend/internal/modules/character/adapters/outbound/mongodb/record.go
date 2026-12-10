// Package mongodb is the MongoDB implementation of application.Repository.
package mongodb

import (
	"time"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/character/domain"
)

type record struct {
	ID         string           `bson:"_id"`
	Name       string           `bson:"name"`
	Gender     string           `bson:"gender"`
	Age        int              `bson:"age"`
	Status     string           `bson:"status"`
	Attributes attributesRecord `bson:"attributes"`
	Money      int              `bson:"money"`
	History    []historyRecord  `bson:"history"`
	Version    int64            `bson:"version"`
	BirthDate  time.Time        `bson:"birth_date"`
	CreatedAt  time.Time        `bson:"created_at"`
	UpdatedAt  time.Time        `bson:"updated_at"`
}

type attributesRecord struct {
	Health    int `bson:"health"`
	Happiness int `bson:"happiness"`
	Smarts    int `bson:"smarts"`
	Looks     int `bson:"looks"`
}

type historyRecord struct {
	Age  int    `bson:"age"`
	Text string `bson:"text"`
}

func toRecord(c *domain.Character) record {
	history := make([]historyRecord, len(c.History))
	for i, h := range c.History {
		history[i] = historyRecord{Age: h.Age, Text: h.Text}
	}
	return record{
		ID:     c.ID,
		Name:   c.Name,
		Gender: string(c.Gender),
		Age:    c.Age,
		Status: string(c.Status),
		Attributes: attributesRecord{
			Health:    c.Attributes.Health,
			Happiness: c.Attributes.Happiness,
			Smarts:    c.Attributes.Smarts,
			Looks:     c.Attributes.Looks,
		},
		Money:     c.Money,
		History:   history,
		Version:   c.Version,
		BirthDate: c.BirthDate,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

func (r record) toDomain() *domain.Character {
	history := make([]domain.HistoryEntry, len(r.History))
	for i, h := range r.History {
		history[i] = domain.HistoryEntry{Age: h.Age, Text: h.Text}
	}
	return &domain.Character{
		ID:     r.ID,
		Name:   r.Name,
		Gender: domain.Gender(r.Gender),
		Age:    r.Age,
		Status: domain.Status(r.Status),
		Attributes: domain.Attributes{
			Health:    r.Attributes.Health,
			Happiness: r.Attributes.Happiness,
			Smarts:    r.Attributes.Smarts,
			Looks:     r.Attributes.Looks,
		},
		Money:     r.Money,
		History:   history,
		Version:   r.Version,
		BirthDate: r.BirthDate,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
}

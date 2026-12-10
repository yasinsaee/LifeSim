package mongodb

import "github.com/yasinsaee/LifeSim/backend/internal/modules/life/domain"

type LifeRecord struct {
	ID              string                `bson:"_id"`
	CharacterID     string                `bson:"character_id"`
	BirthDate       domain.Date           `bson:"birth_date"`
	CurrentDate     domain.Date           `bson:"current_date"`
	Age             uint16                `bson:"age"`
	Turn            uint64                `bson:"turn"`
	Status          domain.Status         `bson:"status"`
	Attributes      domain.Attributes     `bson:"attributes"`
	Money           int64                 `bson:"money"`
	History         []domain.HistoryEntry `bson:"history"`
	LastExecutionID string                `bson:"last_execution_id"`
	Revision        uint64                `bson:"revision"`
}

func toRecord(life *domain.Life) *LifeRecord {
	return &LifeRecord{
		ID:              life.ID,
		CharacterID:     life.CharacterID,
		BirthDate:       life.BirthDate,
		CurrentDate:     life.CurrentDate,
		Age:             life.Age,
		Turn:            life.Turn,
		Status:          life.Status,
		Attributes:      life.Attributes,
		Money:           life.Money,
		History:         life.History,
		LastExecutionID: life.LastExecutionID,
		Revision:        life.Revision,
	}
}

func toDomain(record *LifeRecord) *domain.Life {
	history := make([]domain.HistoryEntry, len(record.History))
	copy(history, record.History)

	return &domain.Life{
		ID:              record.ID,
		CharacterID:     record.CharacterID,
		BirthDate:       record.BirthDate,
		CurrentDate:     record.CurrentDate,
		Age:             record.Age,
		Turn:            record.Turn,
		Status:          record.Status,
		Attributes:      record.Attributes,
		Money:           record.Money,
		History:         history,
		LastExecutionID: record.LastExecutionID,
		Revision:        record.Revision,
	}
}
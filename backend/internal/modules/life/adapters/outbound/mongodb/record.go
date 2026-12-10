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
	AppliedEffects  []string              `bson:"applied_effects"`
	LastExecutionID string                `bson:"last_execution_id"`
	Revision        uint64                `bson:"revision"`
}

func toRecord(life *domain.Life) *LifeRecord {
	history := make([]domain.HistoryEntry, len(life.History))
	copy(history, life.History)

	appliedEffects := make([]string, len(life.AppliedEffects))
	copy(appliedEffects, life.AppliedEffects)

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
		History:         history,
		AppliedEffects:  appliedEffects,
		LastExecutionID: life.LastExecutionID,
		Revision:        life.Revision,
	}
}

func toDomain(record *LifeRecord) *domain.Life {
	history := make([]domain.HistoryEntry, len(record.History))
	copy(history, record.History)

	appliedEffects := make([]string, len(record.AppliedEffects))
	copy(appliedEffects, record.AppliedEffects)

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
		AppliedEffects:  appliedEffects,
		LastExecutionID: record.LastExecutionID,
		Revision:        record.Revision,
	}
}
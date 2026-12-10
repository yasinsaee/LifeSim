package mongodb

import "github.com/yasinsaee/LifeSim/backend/internal/modules/life/domain"

type LifeRecord struct {
	ID          string        `bson:"_id"`
	CharacterID string        `bson:"character_id"`
	BirthDate   domain.Date   `bson:"birth_date"`
	CurrentDate domain.Date   `bson:"current_date"`
	Age         uint16        `bson:"age"`
	Turn        uint64        `bson:"turn"`
	Status      domain.Status `bson:"status"`
}

func toRecord(life *domain.Life) *LifeRecord {
	return &LifeRecord{
		ID:          life.ID,
		CharacterID: life.CharacterID,
		BirthDate:   life.BirthDate,
		CurrentDate: life.CurrentDate,
		Age:         life.Age,
		Turn:        life.Turn,
		Status:      life.Status,
	}
}

func toDomain(record *LifeRecord) *domain.Life {
	return &domain.Life{
		ID:          record.ID,
		CharacterID: record.CharacterID,
		BirthDate:   record.BirthDate,
		CurrentDate: record.CurrentDate,
		Age:         record.Age,
		Turn:        record.Turn,
		Status:      record.Status,
	}
}

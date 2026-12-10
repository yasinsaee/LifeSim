
package mongodb

import (
	"time"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/character/domain"
)

type record struct {
	ID        string    `bson:"_id"`
	Name      string    `bson:"name"`
	Gender    string    `bson:"gender"`
	BirthDate time.Time `bson:"birth_date"`
	CreatedAt time.Time `bson:"created_at"`
}

func toRecord(character *domain.Character) record {
	return record{
		ID:        character.ID,
		Name:      character.Name,
		Gender:    string(character.Gender),
		BirthDate: character.BirthDate,
		CreatedAt: character.CreatedAt,
	}
}

func (r record) toDomain() *domain.Character {
	return &domain.Character{
		ID:        r.ID,
		Name:      r.Name,
		Gender:    domain.Gender(r.Gender),
		BirthDate: r.BirthDate,
		CreatedAt: r.CreatedAt,
	}
}

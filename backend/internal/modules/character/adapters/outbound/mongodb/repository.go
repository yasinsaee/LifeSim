
package mongodb

import (
	"context"
	"errors"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/character/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/character/domain"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Repository struct {
	col *mongo.Collection
}

var _ application.Repository = (*Repository)(nil)

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{
		col: db.Collection("characters"),
	}
}

func (r *Repository) Create(
	ctx context.Context,
	character *domain.Character,
) error {
	_, err := r.col.InsertOne(ctx, toRecord(character))
	return err
}

func (r *Repository) Get(
	ctx context.Context,
	id string,
) (*domain.Character, error) {
	var rec record

	err := r.col.FindOne(ctx, bson.M{
		"_id": id,
	}).Decode(&rec)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, domain.ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return rec.toDomain(), nil
}

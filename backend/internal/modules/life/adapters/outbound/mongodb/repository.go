package mongodb

import (
	"context"
	"errors"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/life/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/life/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const collectionName = "life_states"

type Repository struct {
	collection *mongo.Collection
}

var _ application.Repository = (*Repository)(nil)

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{
		collection: db.Collection(collectionName),
	}
}

func (r *Repository) Create(
	ctx context.Context,
	life *domain.Life,
) error {
	_, err := r.collection.InsertOne(ctx, toRecord(life))
	if err == nil {
		return nil
	}

	var mongoErr mongo.WriteException
	if errors.As(err, &mongoErr) {
		for _, writeErr := range mongoErr.WriteErrors {
			if writeErr.Code == 11000 {
				return application.ErrLifeExists
			}
		}
	}

	return err
}

func (r *Repository) GetByCharacterID(
	ctx context.Context,
	characterID string,
) (*domain.Life, error) {
	var record LifeRecord

	err := r.collection.FindOne(
		ctx,
		bson.M{"character_id": characterID},
	).Decode(&record)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return toDomain(&record), nil
}

func (r *Repository) SaveIfRevisionMatches(
	ctx context.Context,
	life *domain.Life,
	expectedRevision uint64,
) error {
	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{
			"_id":      life.ID,
			"revision": expectedRevision,
		},
		bson.M{
			"$set": bson.M{
				"character_id":      life.CharacterID,
				"birth_date":        life.BirthDate,
				"current_date":      life.CurrentDate,
				"age":               life.Age,
				"turn":              life.Turn,
				"status":            life.Status,
				"attributes":        life.Attributes,
				"money":             life.Money,
				"history":           life.History,
				"last_execution_id": life.LastExecutionID,
				"revision":          life.Revision,
				"applied_effects":   life.AppliedEffects,
			},
		},
	)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return application.ErrTurnConflict
	}

	return nil
}

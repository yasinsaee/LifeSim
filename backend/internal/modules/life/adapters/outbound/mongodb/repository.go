package mongodb

import (
	"context"
	"errors"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/life/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/life/domain"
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

func (r *Repository) Create(ctx context.Context, life *domain.Life) error {
	_, err := r.collection.InsertOne(ctx, toRecord(life))
	if err != nil {
		var mongoErr mongo.WriteException
		if errors.As(err, &mongoErr) {
			for _, writeErr := range mongoErr.WriteErrors {
				if writeErr.Code == 11000 {
					return application.ErrLifeExists
				}
			}
		}
	}

	return err
}

func (r *Repository) GetByCharacterID(ctx context.Context, characterID string) (*domain.Life, error) {
	var record LifeRecord

	err := r.collection.FindOne(ctx, map[string]any{
		"character_id": characterID,
	}).Decode(&record)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return toDomain(&record), nil
}

func (r *Repository) Save(ctx context.Context, life *domain.Life) error {
	_, err := r.collection.UpdateOne(
		ctx,
		map[string]any{"_id": life.ID},
		map[string]any{
			"$set": map[string]any{
				"character_id":      life.CharacterID,
				"birth_date":        life.BirthDate,
				"current_date":      life.CurrentDate,
				"age":               life.Age,
				"turn":              life.Turn,
				"status":            life.Status,
				"last_execution_id": life.LastExecutionID,
			},
		},
	)

	return err
}

func (r *Repository) SaveIfStateMatches(ctx context.Context, life *domain.Life, expectedTurn uint64, expectedStatus domain.Status) error {
	result, err := r.collection.UpdateOne(
		ctx,
		map[string]any{
			"_id":    life.ID,
			"turn":   expectedTurn,
			"status": expectedStatus,
		},
		map[string]any{
			"$set": map[string]any{
				"current_date":      life.CurrentDate,
				"age":               life.Age,
				"turn":              life.Turn,
				"status":            life.Status,
				"last_execution_id": life.LastExecutionID,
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

package mongodb

import (
	"context"
	"errors"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/domain"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const collectionName = "turn_executions"

type Repository struct {
	collection *mongo.Collection
}

var _ application.ExecutionRepository = (*Repository)(nil)

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{
		collection: db.Collection(collectionName),
	}
}

func (r *Repository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateOne(
		ctx,
		mongo.IndexModel{
			Keys: map[string]int{
				"character_id": 1,
				"target_turn":  1,
			},
			Options: options.Index().SetUnique(true),
		},
	)
	return err
}

func (r *Repository) Create(
	ctx context.Context,
	execution *domain.TurnExecution,
) error {
	_, err := r.collection.InsertOne(ctx, toRecord(execution))
	if err != nil {
		var writeErr mongo.WriteException
		if errors.As(err, &writeErr) {
			for _, item := range writeErr.WriteErrors {
				if item.Code == 11000 {
					return domain.ErrExecutionExists
				}
			}
		}
	}
	return err
}

func (r *Repository) GetByCharacterAndTargetTurn(
	ctx context.Context,
	characterID string,
	targetTurn uint64,
) (*domain.TurnExecution, error) {
	var record ExecutionRecord

	err := r.collection.FindOne(ctx, map[string]any{
		"character_id": characterID,
		"target_turn":  targetTurn,
	}).Decode(&record)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return toDomain(&record), nil
}

func (r *Repository) Save(
	ctx context.Context,
	execution *domain.TurnExecution,
) error {
	_, err := r.collection.UpdateOne(
		ctx,
		map[string]any{"_id": execution.ID},
		map[string]any{
			"$set": map[string]any{
				"status":       execution.Status,
				"current_step": execution.CurrentStep,
				"total_steps":  execution.TotalSteps,
				"started_at":   execution.StartedAt,
				"completed_at": execution.CompletedAt,
				"updated_at":   execution.UpdatedAt,
			},
		},
	)
	return err
}
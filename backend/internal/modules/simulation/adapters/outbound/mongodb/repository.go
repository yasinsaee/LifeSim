package mongodb

import (
	"context"
	"errors"
	"time"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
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
			Keys: bson.D{
				{Key: "character_id", Value: 1},
				{Key: "target_turn", Value: 1},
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

func (r *Repository) Claim(
	ctx context.Context,
	executionID string,
	ownerID string,
	now time.Time,
	leaseUntil time.Time,
) (bool, error) {
	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{
			"_id": executionID,
			"$or": bson.A{
				bson.M{"status": domain.ExecutionPending},
				bson.M{"status": domain.ExecutionFailed},
				bson.M{"status": domain.ExecutionWaitingForChoices},
				bson.M{
					"status":      domain.ExecutionRunning,
					"lease_until": bson.M{"$lte": now},
				},
			},
		},
		bson.M{
			"$set": bson.M{
				"status":      domain.ExecutionRunning,
				"owner_id":    ownerID,
				"lease_until": leaseUntil,
				"updated_at":  now,
			},
		},
	)

	if err != nil {
		return false, err
	}

	return result.MatchedCount == 1, nil
}

func (r *Repository) SaveProgress(
	ctx context.Context,
	executionID string,
	ownerID string,
	expectedStep int,
	nextStep int,
	state *domain.ExecutionState,
	now time.Time,
	leaseUntil time.Time,
) error {
	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{
			"_id":          executionID,
			"status":       domain.ExecutionRunning,
			"owner_id":     ownerID,
			"current_step": expectedStep,
			"lease_until":  bson.M{"$gt": now},
		},
		bson.M{
			"$set": bson.M{
				"current_step": nextStep,
				"state":        toRecord(&domain.TurnExecution{State: state}).State,
				"lease_until":  leaseUntil,
				"updated_at":   now,
			},
		},
	)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return domain.ErrExecutionOwnershipLost
	}

	return nil
}

func (r *Repository) Fail(
	ctx context.Context,
	executionID string,
	ownerID string,
	now time.Time,
) error {
	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{
			"_id":         executionID,
			"status":      domain.ExecutionRunning,
			"owner_id":    ownerID,
			"lease_until": bson.M{"$gt": now},
		},
		bson.M{
			"$set": bson.M{
				"status":     domain.ExecutionFailed,
				"updated_at": now,
			},
			"$unset": bson.M{
				"owner_id":    "",
				"lease_until": "",
			},
		},
	)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return domain.ErrExecutionOwnershipLost
	}

	return nil
}

func (r *Repository) Complete(
	ctx context.Context,
	executionID string,
	ownerID string,
	result *domain.TurnResult,
	now time.Time,
) error {
	resultRecord := &TurnResultRecord{
		CharacterID: result.CharacterID,
		Age:         result.Age,
		Turn:        result.Turn,
		Year:        result.Year,
		Month:       result.Month,
		Day:         result.Day,
	}

	updateResult, err := r.collection.UpdateOne(
		ctx,
		bson.M{
			"_id":         executionID,
			"status":      domain.ExecutionRunning,
			"owner_id":    ownerID,
			"lease_until": bson.M{"$gt": now},
		},
		bson.M{
			"$set": bson.M{
				"status":       domain.ExecutionCompleted,
				"result":       resultRecord,
				"completed_at": now,
				"updated_at":   now,
			},
			"$unset": bson.M{
				"owner_id":    "",
				"lease_until": "",
			},
		},
	)
	if err != nil {
		return err
	}

	if updateResult.MatchedCount == 0 {
		return domain.ErrExecutionOwnershipLost
	}

	return nil
}

func (r *Repository) WaitForChoices(
	ctx context.Context,
	executionID string,
	ownerID string,
	state *domain.ExecutionState,
	now time.Time,
) error {
	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{
			"_id":         executionID,
			"status":      domain.ExecutionRunning,
			"owner_id":    ownerID,
			"lease_until": bson.M{"$gt": now},
		},
		bson.M{
			"$set": bson.M{
				"status":     domain.ExecutionWaitingForChoices,
				"state":      toRecord(&domain.TurnExecution{State: state}).State,
				"updated_at": now,
			},
			"$unset": bson.M{
				"owner_id":    "",
				"lease_until": "",
			},
		},
	)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return domain.ErrExecutionOwnershipLost
	}

	return nil
}

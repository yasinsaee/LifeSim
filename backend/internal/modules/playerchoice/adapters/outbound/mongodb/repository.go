package mongodb

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/playerchoice/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/playerchoice/domain"
)

const collectionName = "player_choices"

type Repository struct {
	collection *mongo.Collection
}

var _ application.Repository = (*Repository)(nil)

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{
		collection: db.Collection(collectionName),
	}
}

func (r *Repository) EnsureIndexes(ctx context.Context) error {
	model := mongo.IndexModel{
		Keys: bson.D{
			{Key: "life_id", Value: 1},
			{Key: "event_id", Value: 1},
			{Key: "turn", Value: 1},
		},
		Options: options.Index().
			SetUnique(true).
			SetName("unique_life_event_turn"),
	}

	_, err := r.collection.Indexes().CreateOne(ctx, model)
	return err
}

func (r *Repository) Create(ctx context.Context, choice *domain.PlayerChoice) error {
	_, err := r.collection.InsertOne(ctx, toRecord(choice))
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return domain.ErrChoiceAlreadyExists
		}
		return err
	}

	return nil
}

func (r *Repository) GetByLifeEventTurn(ctx context.Context, lifeID string, eventID string, turn uint64) (*domain.PlayerChoice, error) {
	filter := bson.D{
		{Key: "life_id", Value: lifeID},
		{Key: "event_id", Value: eventID},
		{Key: "turn", Value: turn},
	}

	var record PlayerChoiceRecord

	err := r.collection.FindOne(ctx, filter).Decode(&record)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}

	return record.toDomain(), nil
}

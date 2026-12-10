package mongodb

import (
	"context"
	"errors"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/event/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/event/domain"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const collectionName = "events"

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
	models := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "code", Value: 1},
			},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{
				{Key: "category", Value: 1},
				{Key: "status", Value: 1},
			},
		},
		{
			Keys: bson.D{
				{Key: "status", Value: 1},
				{Key: "weight", Value: -1},
			},
		},
	}

	_, err := r.collection.Indexes().CreateMany(ctx, models)
	return err
}

func (r *Repository) Create(
	ctx context.Context,
	event *domain.Event,
) error {
	_, err := r.collection.InsertOne(ctx, toRecord(event))
	if err == nil {
		return nil
	}

	if mongo.IsDuplicateKeyError(err) {
		return domain.ErrEventExists
	}

	return err
}

func (r *Repository) GetByID(
	ctx context.Context,
	id string,
) (*domain.Event, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, domain.ErrInvalidEventID
	}

	var record EventRecord

	err = r.collection.FindOne(ctx, bson.M{
		"_id": objectID,
	}).Decode(&record)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return toDomain(&record), nil
}

func (r *Repository) GetByCode(
	ctx context.Context,
	code string,
) (*domain.Event, error) {
	var record EventRecord

	err := r.collection.FindOne(ctx, bson.M{
		"code": code,
	}).Decode(&record)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return toDomain(&record), nil
}

func (r *Repository) List(
	ctx context.Context,
	filter application.ListFilter,
) ([]*domain.Event, error) {
	query := bson.M{}

	if filter.Category != "" {
		query["category"] = filter.Category
	}

	if filter.Status != "" {
		query["status"] = filter.Status
	}

	opts := options.Find().
		SetSkip(filter.Offset).
		SetLimit(filter.Limit).
		SetSort(bson.D{
			{Key: "created_at", Value: -1},
		})

	cursor, err := r.collection.Find(ctx, query, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	events := make([]*domain.Event, 0)

	for cursor.Next(ctx) {
		var record EventRecord

		if err := cursor.Decode(&record); err != nil {
			return nil, err
		}

		events = append(events, toDomain(&record))
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return events, nil
}

func (r *Repository) Update(
	ctx context.Context,
	event *domain.Event,
) error {
	result, err := r.collection.ReplaceOne(
		ctx,
		bson.M{"_id": event.ID},
		toRecord(event),
	)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return domain.ErrEventExists
		}
		return err
	}

	if result.MatchedCount == 0 {
		return nil
	}

	return nil
}

func (r *Repository) Delete(
	ctx context.Context,
	id string,
) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{
		"_id": id,
	})

	return err
}

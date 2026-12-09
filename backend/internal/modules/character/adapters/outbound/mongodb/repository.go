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
	return &Repository{col: db.Collection("characters")}
}

func (r *Repository) Create(ctx context.Context, c *domain.Character) error {
	_, err := r.col.InsertOne(ctx, toRecord(c))
	return err
}

func (r *Repository) Get(ctx context.Context, id string) (*domain.Character, error) {
	var rec record
	err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&rec)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return rec.toDomain(), nil
}

func (r *Repository) Save(ctx context.Context, c *domain.Character) error {
	rec := toRecord(c)
	rec.Version = c.Version + 1
	res, err := r.col.ReplaceOne(ctx, bson.M{"_id": c.ID, "version": c.Version}, rec)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return domain.ErrConflict
	}
	c.Version = rec.Version
	return nil
}

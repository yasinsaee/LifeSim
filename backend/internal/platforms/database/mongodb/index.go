package mongodb

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type IndexSpec struct {
	Collection string
	Indexes    []mongo.IndexModel
}

func (c *Client) EnsureIndexes(ctx context.Context, specs ...IndexSpec) error {
	for _, spec := range specs {
		if len(spec.Indexes) == 0 {
			continue
		}
		names, err := c.db.Collection(spec.Collection).Indexes().CreateMany(ctx, spec.Indexes)
		if err != nil {
			return fmt.Errorf("mongodb: ensure indexes on %q: %w", spec.Collection, Translate(err))
		}
		c.logger.Debug("mongodb indexes ensured",
			slog.String("collection", spec.Collection),
			slog.Any("indexes", names),
		)
	}
	return nil
}

func UniqueIndex(name string, keys bson.D) mongo.IndexModel {
	return mongo.IndexModel{
		Keys:    keys,
		Options: options.Index().SetName(name).SetUnique(true),
	}
}

func Index(name string, keys bson.D) mongo.IndexModel {
	return mongo.IndexModel{
		Keys:    keys,
		Options: options.Index().SetName(name),
	}
}

func TTLIndex(name, field string, ttl time.Duration) mongo.IndexModel {
	return mongo.IndexModel{
		Keys:    bson.D{{Key: field, Value: 1}},
		Options: options.Index().SetName(name).SetExpireAfterSeconds(int32(ttl / time.Second)),
	}
}

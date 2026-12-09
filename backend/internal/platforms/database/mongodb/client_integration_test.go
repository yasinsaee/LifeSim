package mongodb_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/yasinsaee/LifeSim/backend/internal/platforms/database/mongodb"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func newTestClient(t *testing.T) *mongodb.Client {
	t.Helper()
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		t.Skip("MONGODB_URI not set")
	}
	cfg := mongodb.DefaultConfig()
	cfg.URI = uri
	cfg.Database = "lifesim_it_" + time.Now().Format("150405")
	cfg.ConnectRetries = 0

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	c, err := mongodb.New(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = c.Database().Drop(context.Background())
		_ = c.Close(context.Background())
	})
	return c
}

func TestHealth(t *testing.T) {
	c := newTestClient(t)
	if st := c.Health(context.Background(), time.Second); !st.Healthy {
		t.Fatalf("unhealthy: %+v", st)
	}
}

func TestEnsureIndexesAndDuplicate(t *testing.T) {
	c := newTestClient(t)
	ctx := context.Background()

	err := c.EnsureIndexes(ctx, mongodb.IndexSpec{
		Collection: "characters",
		Indexes:    []mongo.IndexModel{mongodb.UniqueIndex("uniq_name", bson.D{{Key: "name", Value: 1}})},
	})
	if err != nil {
		t.Fatal(err)
	}
	// idempotent
	if err := c.EnsureIndexes(ctx, mongodb.IndexSpec{
		Collection: "characters",
		Indexes:    []mongo.IndexModel{mongodb.UniqueIndex("uniq_name", bson.D{{Key: "name", Value: 1}})},
	}); err != nil {
		t.Fatal(err)
	}

	col := c.Collection("characters")
	if _, err := col.InsertOne(ctx, bson.M{"name": "a"}); err != nil {
		t.Fatal(err)
	}
	_, err = col.InsertOne(ctx, bson.M{"name": "a"})
	if !mongodb.IsDuplicateKey(mongodb.Translate(err)) {
		t.Fatalf("expected duplicate key, got %v", err)
	}
}

func TestWithTransactionRollback(t *testing.T) {
	c := newTestClient(t)
	ctx := context.Background()
	col := c.Collection("tx")

	_ = c.Database().CreateCollection(ctx, "tx") // collections must exist before use in a tx

	errBoom := context.Canceled
	err := c.WithTransaction(ctx, func(ctx context.Context) error {
		if _, err := col.InsertOne(ctx, bson.M{"k": 1}); err != nil {
			return err
		}
		return errBoom
	})
	if err == nil {
		t.Fatal("expected error")
	}
	n, _ := col.CountDocuments(ctx, bson.M{})
	if n != 0 {
		t.Fatalf("transaction was not rolled back, %d docs", n)
	}
}

package mongodb

import (
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

func TestTranslate(t *testing.T) {
	dup := mongo.WriteException{WriteErrors: mongo.WriteErrors{{Code: 11000, Message: "E11000 duplicate key"}}}

	if Translate(nil) != nil {
		t.Fatal("nil must stay nil")
	}

	err := Translate(mongo.ErrNoDocuments)
	if !errors.Is(err, ErrNotFound) || !errors.Is(err, mongo.ErrNoDocuments) || !IsNotFound(err) {
		t.Fatalf("not-found mapping broken: %v", err)
	}

	err = Translate(dup)
	if !errors.Is(err, ErrDuplicateKey) || !IsDuplicateKey(err) {
		t.Fatalf("duplicate mapping broken: %v", err)
	}

	other := errors.New("boom")
	if got := Translate(other); got != other {
		t.Fatalf("unknown errors must pass through, got %v", got)
	}
}
